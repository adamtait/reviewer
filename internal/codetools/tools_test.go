// SPDX-License-Identifier: MIT

package codetools

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/adamtait/reviewer/internal/gateway"
	"github.com/adamtait/reviewer/internal/source"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

func commit(t *testing.T, files map[string]string) *source.Commit {
	t.Helper()
	c, err := source.Unpack(bytes.NewReader(testgithub.Archive(t, files)), source.Limits{ArchiveBytes: 1 << 22, FileBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func run(t *testing.T, tools []gateway.Tool, name, args string) ([]gateway.Segment, error) {
	t.Helper()
	for _, tool := range tools {
		if tool.Spec.Name == name {
			return tool.Run(context.Background(), args)
		}
	}
	t.Fatalf("no tool named %s", name)
	return nil, nil
}

// New gives the three tools, in a fixed order, each with a schema the model can
// read.
func TestNewGivesTheThreeTools(t *testing.T) {
	tools := New(commit(t, map[string]string{"a.txt": "x\n"}), nil)
	var names []string
	for _, tool := range tools {
		names = append(names, tool.Spec.Name)
		if !strings.Contains(tool.Spec.SchemaJSON, `"type":"object"`) || tool.Spec.Description == "" {
			t.Errorf("%s: want a description and an object schema, got %+v", tool.Spec.Name, tool.Spec)
		}
	}
	if got := strings.Join(names, " "); got != "search_text read_file read_description" {
		t.Errorf("tools = %s", got)
	}
}

// The tools read the commit they were bound to, tie each line to its file so
// the gateway can withhold by file, and read the pull request's text as given.
func TestTheToolsReadWhatTheyAreBoundTo(t *testing.T) {
	tools := New(
		commit(t, map[string]string{"src/a.ts": "export const total = 1;\nexport const tax = 2;\n", "src/b.ts": "import { total } from './a';\n"}),
		&PullText{Number: 7, Title: "Add tax", Description: "Adds a tax constant."})

	segments, err := run(t, tools, "read_file", `{"path":"src/a.ts","start_line":2}`)
	if err != nil || len(segments) != 1 || segments[0].Path != "src/a.ts" || segments[0].StartLine != 2 || !strings.Contains(segments[0].Text, "2  export const tax = 2;") {
		t.Errorf("read_file: %+v, %v", segments, err)
	}

	segments, err = run(t, tools, "search_text", `{"query":"TOTAL"}`)
	if err != nil || len(segments) != 2 || segments[0].Path == "" || segments[1].Path == "" {
		t.Errorf("search_text: want one segment per matching line, each with its path: %+v, %v", segments, err)
	}

	segments, err = run(t, tools, "read_description", ``)
	if err != nil || len(segments) != 1 || segments[0].Name != DescriptionLabel || segments[0].Path != "" ||
		!strings.Contains(segments[0].Text, "Pull request #7\nTitle: Add tax") || !strings.Contains(segments[0].Text, "Adds a tax constant.") {
		t.Errorf("read_description: %+v, %v", segments, err)
	}
}

func TestTheToolsRefuseWhatTheyCannotDo(t *testing.T) {
	tools := New(commit(t, map[string]string{"a.txt": "x\n"}), nil)
	for _, tc := range []struct{ name, args, want string }{
		{"read_file", `{"path":"missing.txt"}`, "there is no file"},
		{"read_file", `not json`, "could not be read"},
		{"read_file", `{"path":"a.txt","start_line":5}`, "past its end"},
		{"search_text", `{"query":"x"}`, "at least 2 characters"},
		{"read_description", ``, "no"},
	} {
		_, err := run(t, tools, tc.name, tc.args)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %s: err = %v, want %q", tc.name, tc.args, err, tc.want)
		}
	}
	if _, err := run(t, tools, "read_description", ``); !errors.Is(err, ErrNoPull) {
		t.Errorf("read_description with no pull request: err = %v, want ErrNoPull", err)
	}
}

func TestSplitLines(t *testing.T) {
	for text, want := range map[string]int{"": 0, "a": 1, "a\n": 1, "a\nb": 2, "a\n\n": 2} {
		if got := len(SplitLines(text)); got != want {
			t.Errorf("SplitLines(%q) has %d lines, want %d", text, got, want)
		}
	}
}
