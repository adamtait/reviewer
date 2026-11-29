// SPDX-License-Identifier: MIT

// Command recordstack records a GitHub stack as a test fixture
// (docs/designs/pr-stacks.md, S1 item 7). It reads the stack and the trunk's
// tip, runs the stack planner, fetches every compare the planner asks for,
// then each open pull request with its files and the compare GitHub's own diff
// uses, and writes GitHub's responses, indented. Last it writes labels.json
// from the planner and the label composer, for a person to check once by hand.
//
// Compares and file lists are trimmed to the fields the code reads (see trim),
// and only the planner's own compares keep their patches: the others are
// checked for their merge base and file list alone. Untrimmed, a ten-layer
// stack's fixture is larger than the rest of the repository.
//
// It needs the network, a token in GH_TOKEN and the API's base URL in
// GITHUB_API_URL or -api, and is not run by make check:
//
//	go run ./tools/recordstack -repo adamtait/reviewer -stack 38 -out internal/workspace/stacks/testdata/adamtait-reviewer-38
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/stacks"
)

func main() {
	repo := flag.String("repo", "", "owner/name")
	number := flag.Int("stack", 0, "the stack's number")
	out := flag.String("out", "", "the fixture directory to create; it must not exist or be empty")
	// No default: the repository names no host in its Go source, so the base
	// comes from the flag or from GITHUB_API_URL, as in GitHub Actions.
	api := flag.String("api", os.Getenv("GITHUB_API_URL"), "the GitHub API's base URL (default $GITHUB_API_URL)")
	flag.Parse()
	if err := run(*api, *repo, *number, *out); err != nil {
		fmt.Fprintln(os.Stderr, "recordstack:", err)
		os.Exit(1)
	}
}

func run(api, repo string, number int, out string) error {
	if !regexp.MustCompile(`^[\w.-]+/[\w.-]+$`).MatchString(repo) || number <= 0 || out == "" || api == "" {
		return errors.New("usage: recordstack -repo owner/name -stack N -out DIR [-api URL], with -api or GITHUB_API_URL set")
	}
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		return errors.New("GH_TOKEN is not set")
	}
	// A fixture is one moment: refuse to mix a new recording into an old one.
	if entries, err := os.ReadDir(out); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s is not empty", out)
	}
	r := &recorder{api: strings.TrimSuffix(api, "/"), repo: repo, token: token, out: out,
		client: &http.Client{Timeout: time.Minute}}
	ctx := context.Background()

	raw, err := r.fetchTrimmed(ctx, fmt.Sprintf("/stacks/%d", number), stacks.FixtureStack, trimStack)
	if err != nil {
		return err
	}
	var stack ghclient.StackResource
	if err := json.Unmarshal(raw, &stack); err != nil {
		return err
	}
	raw, err = r.fetch(ctx, "/git/ref/heads/"+escapeBranch(stack.Base.Ref), stacks.FixtureTrunk)
	if err != nil {
		return err
	}
	var trunk struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := json.Unmarshal(raw, &trunk); err != nil {
		return err
	}

	p := stackmap.NewPlanner(stacks.StackInput(stack, trunk.Object.SHA))
	for need := p.Next(); len(need) > 0; need = p.Next() {
		for _, c := range need {
			p.Give(c, stacks.CompareInput(r.compare(ctx, c.Base, c.Head, stacks.FixtureCompare(c), true)))
		}
	}
	snap, err := p.Snapshot()
	if err != nil {
		return err
	}

	for _, sp := range stack.PullRequests {
		if sp.State != "open" {
			continue // only an open layer's diff is checked against GitHub's
		}
		if _, err := r.fetchTrimmed(ctx, fmt.Sprintf("/pulls/%d", sp.Number), stacks.FixturePull(sp.Number), trimPull); err != nil {
			return err
		}
		if err := r.fetchPages(ctx, fmt.Sprintf("/pulls/%d/files?per_page=100", sp.Number), stacks.FixturePullFiles(sp.Number)); err != nil {
			return err
		}
		// GitHub's own diff: the base branch, by name, against the head. A
		// failure here is recorded by its absence; the test then skips it.
		if _, err := r.compare(ctx, sp.Base.Ref, sp.Head.SHA, stacks.FixtureGitHubDiff(sp.Base.Ref, sp.Head.SHA), false); err != nil {
			fmt.Fprintf(os.Stderr, "recordstack: #%d's GitHub diff: %v\n", sp.Number, err)
		}
	}

	labels, err := stacks.EncodeLabels(snap, stackmap.Compose(snap, p.Results()))
	if err != nil {
		return err
	}
	if err := r.write(stacks.FixtureLabels, labels); err != nil {
		return err
	}
	fmt.Printf("recorded stack %d of %s in %s: %d layers, %d compares\n", number, repo, out, len(snap.Layers), len(snap.Compares))
	return nil
}

type recorder struct {
	api, repo, token, out string
	client                *http.Client
}

// compare fetches and records a compare, as ghclient.CompareFiles asks for it,
// and returns it decoded. A compare GitHub refuses is not written, so the
// fixture answers it as a failure, as GitHub did.
func (r *recorder) compare(ctx context.Context, base, head, rel string, patches bool) (ghclient.CompareResult, error) {
	raw, _, err := r.get(ctx, r.api+"/repos/"+r.repo+fmt.Sprintf("/compare/%s...%s?per_page=1", escapeBranch(base), url.PathEscape(head)))
	if err != nil {
		return ghclient.CompareResult{}, err
	}
	decoded, err := stacks.DecodeCompare(raw)
	if err != nil {
		return ghclient.CompareResult{}, err
	}
	trimmed, err := trimCompare(raw, patches)
	if err != nil {
		return ghclient.CompareResult{}, err
	}
	return decoded, r.write(rel, trimmed)
}

// fetch GETs a path under the repository and writes the response to rel.
func (r *recorder) fetch(ctx context.Context, path, rel string) ([]byte, error) {
	raw, _, err := r.get(ctx, r.api+"/repos/"+r.repo+path)
	if err != nil {
		return nil, err
	}
	return raw, r.write(rel, raw)
}

// The fields kept. A compare keeps what ghclient.CompareFiles reads, plus the
// commit counts a person checking the fixture wants; a file keeps its name,
// status and counts, and its patch only where asked. A pull request and a
// stack keep what ghclient and the stand-in GitHub read: GitHub's own objects
// embed the whole repository twice, about 19 KB a pull request.
var (
	compareFields = []string{"status", "ahead_by", "behind_by", "total_commits", "merge_base_commit", "base_commit", "files"}
	fileFields    = []string{"filename", "previous_filename", "status", "additions", "deletions", "changes"}
	pullFields    = []string{"number", "title", "state", "draft", "merged", "merged_at", "head", "base", "stack",
		"changed_files", "user", "body", "html_url", "created_at", "updated_at"}
	stackFields     = []string{"number", "open", "base", "pull_requests"}
	stackPullFields = []string{"number", "title", "state", "draft", "merged_at", "head", "base"}
	refFields       = []string{"ref", "sha"}
)

// keep returns raw with only the named fields, and those of its refs (head,
// base) trimmed to ref and sha.
func keep(raw json.RawMessage, fields []string) (map[string]json.RawMessage, error) {
	var in map[string]json.RawMessage
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	out := map[string]json.RawMessage{}
	for _, k := range fields {
		v, ok := in[k]
		if !ok {
			continue
		}
		if k == "head" || k == "base" {
			ref, err := keep(v, refFields)
			if err != nil {
				return nil, err
			}
			if v, err = json.Marshal(ref); err != nil {
				return nil, err
			}
		}
		if k == "user" {
			user, err := keep(v, []string{"login"})
			if err != nil {
				return nil, err
			}
			if v, err = json.Marshal(user); err != nil {
				return nil, err
			}
		}
		out[k] = v
	}
	return out, nil
}

// trimStack keeps a stack's fields and each of its pull requests'.
func trimStack(raw []byte) ([]byte, error) {
	stack, err := keep(raw, stackFields)
	if err != nil {
		return nil, err
	}
	var pulls []json.RawMessage
	if err := json.Unmarshal(stack["pull_requests"], &pulls); err != nil {
		return nil, err
	}
	kept := make([]map[string]json.RawMessage, 0, len(pulls))
	for _, p := range pulls {
		k, err := keep(p, stackPullFields)
		if err != nil {
			return nil, err
		}
		kept = append(kept, k)
	}
	if stack["pull_requests"], err = json.Marshal(kept); err != nil {
		return nil, err
	}
	return json.Marshal(stack)
}

// trimPull keeps a pull request's fields.
func trimPull(raw []byte) ([]byte, error) {
	pull, err := keep(raw, pullFields)
	if err != nil {
		return nil, err
	}
	return json.Marshal(pull)
}

func trimCompare(raw []byte, patches bool) ([]byte, error) {
	var in map[string]json.RawMessage
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, k := range compareFields {
		v, ok := in[k]
		if !ok {
			continue
		}
		switch k {
		case "merge_base_commit", "base_commit":
			var c struct {
				SHA string `json:"sha"`
			}
			if err := json.Unmarshal(v, &c); err != nil {
				return nil, err
			}
			out[k] = c
		case "files":
			files, err := trimFiles(v, patches)
			if err != nil {
				return nil, err
			}
			out[k] = files
		default:
			out[k] = v
		}
	}
	return json.Marshal(out)
}

func trimFiles(raw []byte, patches bool) ([]map[string]json.RawMessage, error) {
	var in []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, err
	}
	keep := fileFields
	if patches {
		keep = append(keep[:len(keep):len(keep)], "patch")
	}
	out := make([]map[string]json.RawMessage, 0, len(in))
	for _, f := range in {
		t := map[string]json.RawMessage{}
		for _, k := range keep {
			if v, ok := f[k]; ok {
				t[k] = v
			}
		}
		out = append(out, t)
	}
	return out, nil
}

// fetchTrimmed GETs a path under the repository and writes the response,
// trimmed, to rel. It returns the response as GitHub sent it.
func (r *recorder) fetchTrimmed(ctx context.Context, path, rel string, trim func([]byte) ([]byte, error)) ([]byte, error) {
	raw, _, err := r.get(ctx, r.api+"/repos/"+r.repo+path)
	if err != nil {
		return nil, err
	}
	trimmed, err := trim(raw)
	if err != nil {
		return nil, err
	}
	return raw, r.write(rel, trimmed)
}

// fetchPages GETs every page of a file list and writes them, trimmed, as one
// list.
func (r *recorder) fetchPages(ctx context.Context, path, rel string) error {
	var all []json.RawMessage
	for next := r.api + "/repos/" + r.repo + path; next != ""; {
		raw, link, err := r.get(ctx, next)
		if err != nil {
			return err
		}
		page, err := trimFiles(raw, false)
		if err != nil {
			return err
		}
		for _, f := range page {
			b, err := json.Marshal(f)
			if err != nil {
				return err
			}
			all = append(all, b)
		}
		next = nextLink(link)
	}
	if all == nil {
		all = []json.RawMessage{}
	}
	raw, err := json.Marshal(all)
	if err != nil {
		return err
	}
	return r.write(rel, raw)
}

func (r *recorder) get(ctx context.Context, target string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Authorization", "Bearer "+r.token)
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("GET %s: %s", strings.TrimPrefix(target, r.api), resp.Status)
	}
	return raw, resp.Header.Get("Link"), nil
}

func (r *recorder) write(rel string, raw []byte) error {
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	buf.WriteByte('\n')
	path := filepath.Join(r.out, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// escapeBranch escapes each segment of a branch name and keeps its slashes, as
// ghclient.GetBranchTip does.
func escapeBranch(b string) string {
	parts := strings.Split(b, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

var nextRe = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

func nextLink(header string) string {
	if m := nextRe.FindStringSubmatch(header); m != nil {
		return m[1]
	}
	return ""
}
