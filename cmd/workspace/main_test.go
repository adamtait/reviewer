// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

const testCookieKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" // 32 zero bytes

func noEnv(string) string { return "" }

// standInScanner puts a program that answers "version" where the service looks
// for the secrets scanner, so that a configuration with an assistant can start
// on a machine that has no scanner installed. Nothing in these tests asks a
// question, so nothing is ever scanned by it.
func standInScanner(t *testing.T) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scanner")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho stand-in\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	scannerBinary = path
	t.Cleanup(func() { scannerBinary = "" })
}

func TestVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run(context.Background(), []string{"version"}, &stdout, &stderr, noEnv); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(stdout.String()) != version {
		t.Errorf("printed %q, want %q", stdout.String(), version)
	}
}

func TestAMistypedCommandLineIsAUsageError(t *testing.T) {
	for _, args := range [][]string{{}, {"frobnicate"}, {"serve"}, {"serve", "--no-such-flag"}} {
		var stdout, stderr bytes.Buffer
		err := run(context.Background(), args, &stdout, &stderr, noEnv)
		var usageErr errUsage
		if !errors.As(err, &usageErr) {
			t.Errorf("args %v: want a usage error, got %v", args, err)
		}
	}
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A service that starts with half a configuration is worse than one that does
// not start. And the operator is told everything that is wrong, at once.
func TestServeRefusesABadConfigurationAndSaysEverythingWrong(t *testing.T) {
	path := writeConfig(t, "listen: \":0\"\nrepositories:\n  - owner: o\n    name: r\n")
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"serve", "--config", path}, &stdout, &stderr, noEnv)
	if err == nil {
		t.Fatal("want serve to refuse a configuration with no limits and no cookie key")
	}
	for _, want := range []string{"publicUrl", "limits.cacheBytes", "sessionDays", "WORKSPACE_COOKIE_KEY is not set"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error should mention %q:\n%v", want, err)
		}
	}
	var usageErr errUsage
	if errors.As(err, &usageErr) {
		t.Error("a bad configuration is a failure to start, not a usage error")
	}
}

const validConfig = `
listen: "127.0.0.1:0"
publicUrl: "http://localhost:8080"
github:
  apiBaseUrl: "http://127.0.0.1:1"
  webBaseUrl: "http://127.0.0.1:1"
indexWorkflowFile: "review-index.yml"
indexArtifactName: "review-index"
sessionDays: 30
accessCacheSeconds: 300
limits:
  archiveBytes: 1000
  fileBytes: 100
  indexBytes: 1000
  cacheBytes: 10000
  fetchSeconds: 5
  modelCalls: 2
  questionTokens: 1000
  answerTokens: 100
  callSeconds: 5
  waitSeconds: 1
repositories:
  - owner: example-owner
    name: example-repo
    provider: gemini
    model: a-model
    baseUrl: "http://127.0.0.1:1"
    apiKeyEnv: TEST_MODEL_KEY
`

// The whole lifecycle: start, answer the health address, stop when told, and
// never write a secret to the log on the way.
func TestServeAnswersHealthAndStopsWhenTold(t *testing.T) {
	const providerKey = "a-provider-value-that-must-stay-out-of-the-log"
	getenv := func(name string) string {
		switch name {
		case "WORKSPACE_COOKIE_KEY":
			return testCookieKey
		case "TEST_MODEL_KEY":
			return providerKey
		}
		return ""
	}

	standInScanner(t)
	listening := make(chan string, 1)
	onListen = func(addr string) { listening <- addr }
	t.Cleanup(func() { onListen = nil })

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var stdout, stderr bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{"serve", "--config", writeConfig(t, validConfig)}, &stdout, &stderr, getenv)
	}()

	var addr string
	select {
	case addr = <-listening:
	case err := <-done:
		t.Fatalf("serve returned before listening: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not start listening")
	}

	resp, err := http.Get("http://" + addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("health status = %d, want 200", resp.StatusCode)
	}

	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("want a clean stop, got %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not stop when its context was cancelled")
	}

	log := stdout.String()
	if strings.Contains(log, providerKey) || strings.Contains(log, testCookieKey) {
		t.Errorf("a secret reached the log:\n%s", log)
	}
	for _, want := range []string{`"msg":"listening"`, `"route":"health"`, `"msg":"stopped"`} {
		if !strings.Contains(log, want) {
			t.Errorf("the log should contain %s:\n%s", want, log)
		}
	}
}

// The wiring, end to end: a configuration naming a stand-in GitHub, a real
// listener, a sign-in over HTTP, and the list of repositories that comes back.
// The unit tests cover each part; only this shows the parts are joined up.
func TestSignInThroughTheRunningService(t *testing.T) {
	gh := testgithub.New(t)
	gh.SetRepo("example", "private-repo", testgithub.Repo{Private: true, Readers: []string{"alice"}})
	gh.SetRepo("example", "other-repo", testgithub.Repo{Private: true, Readers: []string{"someone-else"}})
	token := gh.AddUser("alice")

	config := fmt.Sprintf(`
listen: "127.0.0.1:0"
publicUrl: "http://localhost:8080"
github:
  apiBaseUrl: %q
  webBaseUrl: %q
indexWorkflowFile: "review-index.yml"
indexArtifactName: "review-index"
sessionDays: 30
accessCacheSeconds: 300
limits: {archiveBytes: 1000, fileBytes: 100, indexBytes: 1000, cacheBytes: 10000, fetchSeconds: 5,
  modelCalls: 2, questionTokens: 1000, answerTokens: 100, callSeconds: 5, waitSeconds: 1}
repositories:
  - {owner: example, name: private-repo}
  - {owner: example, name: other-repo}
`, gh.URL, gh.URL)

	listening := make(chan string, 1)
	onListen = func(addr string) { listening <- addr }
	t.Cleanup(func() { onListen = nil })
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var stdout, stderr bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{"serve", "--config", writeConfig(t, config)}, &stdout, &stderr,
			func(name string) string {
				if name == "WORKSPACE_COOKIE_KEY" {
					return testCookieKey
				}
				return ""
			})
	}()
	var base string
	select {
	case addr := <-listening:
		base = "http://" + addr
	case err := <-done:
		t.Fatalf("serve returned before listening: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not start listening")
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar}

	// Before sign-in there is no session.
	resp, err := client.Get(base + "/api/v1/me")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me before sign-in: status %d, want 401", resp.StatusCode)
	}

	body, _ := json.Marshal(map[string]string{"token": token})
	req, _ := http.NewRequest(http.MethodPost, base+"/auth/token", bytes.NewReader(body))
	req.Header.Set("X-Workspace-Request", "1")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("sign-in: status %d, want 204", resp.StatusCode)
	}

	resp, err = client.Get(base + "/api/v1/me")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var me struct {
		Login        string
		Repositories []struct{ Owner, Name string }
	}
	if err := json.Unmarshal(raw, &me); err != nil {
		t.Fatalf("me: %v: %s", err, raw)
	}
	if me.Login != "alice" || len(me.Repositories) != 1 || me.Repositories[0].Name != "private-repo" {
		t.Errorf("want alice with the one repository she can read, got %s", raw)
	}

	stop()
	if err := <-done; err != nil {
		t.Errorf("want a clean stop, got %v", err)
	}
	if strings.Contains(stdout.String(), token) {
		t.Errorf("the user's token reached the log:\n%s", stdout.String())
	}
	if !strings.Contains(stdout.String(), `"user":"alice"`) {
		t.Errorf("the log should name the signed-in user:\n%s", stdout.String())
	}
}

// Everything sent to a model provider is scanned first. A service that has an
// assistant configured and cannot run the scanner could answer no question, so
// it does not start, and says what to do.
func TestServeRefusesAnAssistantItCannotGuard(t *testing.T) {
	scannerBinary = filepath.Join(t.TempDir(), "no-scanner-here")
	t.Cleanup(func() { scannerBinary = "" })
	getenv := func(name string) string {
		switch name {
		case "WORKSPACE_COOKIE_KEY":
			return testCookieKey
		case "TEST_MODEL_KEY":
			return "a-provider-value"
		}
		return ""
	}
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"serve", "--config", writeConfig(t, validConfig)}, &stdout, &stderr, getenv)
	if err == nil {
		t.Fatal("the service started with an assistant and no scanner")
	}
	for _, want := range []string{"secrets scanner", "cannot be run", "Install gitleaks"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not say %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "a-provider-value") {
		t.Error("the refusal carries the provider key")
	}
}

// serveAndStop starts the service on a configuration, stops it once it is
// listening, and returns its log.
func serveAndStop(t *testing.T, config string) string {
	t.Helper()
	getenv := func(name string) string {
		switch name {
		case "WORKSPACE_COOKIE_KEY":
			return testCookieKey
		case "TEST_MODEL_KEY":
			return "a-provider-value"
		}
		return ""
	}
	standInScanner(t)
	listening := make(chan string, 1)
	onListen = func(addr string) { listening <- addr }
	t.Cleanup(func() { onListen = nil })
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var stdout, stderr bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{"serve", "--config", writeConfig(t, config)}, &stdout, &stderr, getenv)
	}()
	select {
	case <-listening:
	case err := <-done:
		t.Fatalf("serve returned before listening: %v: %s", err, stderr.String())
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not start listening")
	}
	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	return stdout.String()
}

// The stacks block: absent, nothing said; present with room, on; present with
// too small a cache, off, and the start-up log says why.
func TestServeTurnsStackSupportOnOnlyWithTheBlockAndRoomForIt(t *testing.T) {
	if log := serveAndStop(t, validConfig); strings.Contains(log, "stacks_") {
		t.Errorf("no stacks block, and the log speaks of stacks:\n%s", log)
	}
	on := validConfig + "stacks:\n  maxLayers: 50\n"
	if log := serveAndStop(t, on); !strings.Contains(log, `"msg":"stacks_enabled"`) {
		t.Errorf("want stacks_enabled:\n%s", log)
	}
	small := strings.Replace(on, "cacheBytes: 10000", "cacheBytes: 4000", 1)
	log := serveAndStop(t, small)
	if !strings.Contains(log, `"msg":"stacks_disabled"`) || !strings.Contains(log, "cacheBytes") {
		t.Errorf("want stacks_disabled with the reason:\n%s", log)
	}
}
