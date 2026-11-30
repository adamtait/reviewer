// SPDX-License-Identifier: MIT

// Package codetools holds the read-only tools a model is given to read a commit
// and a pull request's text: read_file, search_text and read_description.
//
// The workspace's assistant offers them beside its navigation tools, and the
// judge offers them beside its own, so both read a commit the same way. They
// cannot write, post, or reach the network: they read files already in memory
// and text already fetched. Text inside what they return can contain
// instructions aimed at the model; nothing a tool can do changes anything,
// whatever the model is told.
package codetools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/adamtait/reviewer/internal/gateway"
	"github.com/adamtait/reviewer/internal/model"
	"github.com/adamtait/reviewer/internal/source"
)

// What each tool returns at most. Line numbers in arguments and results count
// from 1, as a person reads a file.
const (
	MaxSearchLines   = 50
	MaxReadLines     = 400
	MaxDescription   = 20_000
	MaxLineShown     = 400 // characters of one line
	DescriptionLabel = "the pull request's title and description"
)

// PullText is what read_description reads: a pull request's number, title and
// description, as its author wrote them.
type PullText struct {
	Number             int
	Title, Description string
}

// ErrNoPull is what a tool that reads the pull request reports when there is
// none.
var ErrNoPull = errors.New("this question was not asked from a pull request, so there is none to read")

// New returns search_text and read_file bound to commit, and read_description
// bound to pull, in that order. A nil pull gives a read_description that says
// there is none.
func New(commit *source.Commit, pull *PullText) []gateway.Tool {
	return []gateway.Tool{SearchText(commit), ReadFile(commit), ReadDescription(pull)}
}

// SearchText is the search_text tool, bound to commit.
func SearchText(commit *source.Commit) gateway.Tool {
	return gateway.Tool{
		Spec: Spec("search_text",
			"Search every text file of the commit for a literal string, ignoring case. Returns matching lines as path:line: text, at most "+
				fmt.Sprint(MaxSearchLines)+" of them.",
			`{"type":"object","properties":{
					"query":{"type":"string","description":"The text to find, matched exactly. At least 2 characters."},
					"path_prefix":{"type":"string","description":"Only search paths that begin with this, such as src/."}
				},"required":["query"]}`),
		Run: func(ctx context.Context, raw string) ([]gateway.Segment, error) { return searchText(commit, raw) },
	}
}

// ReadFile is the read_file tool, bound to commit.
func ReadFile(commit *source.Commit) gateway.Tool {
	return gateway.Tool{
		Spec: Spec("read_file",
			"Read lines of one file at the commit, numbered. At most "+fmt.Sprint(MaxReadLines)+" lines in one call; ask again for more.",
			`{"type":"object","properties":{
					"path":{"type":"string","description":"The file's path from the repository root."},
					"start_line":{"type":"integer","description":"The first line to read, counted from 1. Defaults to 1."},
					"end_line":{"type":"integer","description":"The last line to read. Defaults to as far as one call allows."}
				},"required":["path"]}`),
		Run: func(ctx context.Context, raw string) ([]gateway.Segment, error) { return readFile(commit, raw) },
	}
}

// ReadDescription is the read_description tool, bound to pull.
func ReadDescription(pull *PullText) gateway.Tool {
	return gateway.Tool{
		Spec: Spec("read_description", "Read the pull request's title and description, as its author wrote them.", `{"type":"object","properties":{}}`),
		Run:  func(context.Context, string) ([]gateway.Segment, error) { return readDescription(pull) },
	}
}

// Spec describes a tool to the model.
func Spec(name, description, schema string) model.ToolSpec {
	return model.ToolSpec{Name: name, Description: description, SchemaJSON: schema}
}

// Arguments reads a tool's arguments. An unreadable set is an error the model
// is told about, so it can ask again.
func Arguments(raw string, into any) error {
	if strings.TrimSpace(raw) == "" {
		raw = "{}"
	}
	if err := json.Unmarshal([]byte(raw), into); err != nil {
		return errors.New("the arguments could not be read: they must be a JSON object matching the tool's schema")
	}
	return nil
}

// SplitLines splits a file's text into its lines. A final newline ends the
// last line and does not start an empty one.
func SplitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// TextOf returns a file's lines, or the error a tool reports for a path that
// is not a readable file of the commit.
func TextOf(commit *source.Commit, path string) ([]string, error) {
	if path == "" {
		return nil, errors.New("give the file's path")
	}
	kind, found := commit.Kind(path)
	switch {
	case !found:
		return nil, fmt.Errorf("there is no file at %q in this commit; use search_text to find the right path", path)
	case kind != source.KindText:
		return nil, fmt.Errorf("%s is not readable text in this commit (%s)", path, kind)
	}
	text, _ := commit.Text(path)
	return SplitLines(text), nil
}

// Shown is a line as a tool shows it: without a carriage return, and cut at
// MaxLineShown bytes on a character boundary.
func Shown(line string) string {
	line = strings.TrimRight(line, "\r")
	if len(line) <= MaxLineShown {
		return line
	}
	cut := MaxLineShown
	for cut > 0 && !utf8.RuneStart(line[cut]) {
		cut--
	}
	return line[:cut] + "…"
}

// Numbered writes lines start to end, each with its number.
func Numbered(lines []string, start, end int) string {
	var out strings.Builder
	for n := start; n <= end; n++ {
		fmt.Fprintf(&out, "%5d  %s\n", n, Shown(lines[n-1]))
	}
	return strings.TrimRight(out.String(), "\n")
}

func searchText(commit *source.Commit, raw string) ([]gateway.Segment, error) {
	var args struct {
		Query      string `json:"query"`
		PathPrefix string `json:"path_prefix"`
	}
	if err := Arguments(raw, &args); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(args.Query) < 2 {
		return nil, errors.New("the query must be at least 2 characters")
	}
	matches, truncated := commit.Search(source.Query{Text: args.Query, PathPrefix: args.PathPrefix})
	if len(matches) == 0 {
		return []gateway.Segment{{Name: "a search result", Text: fmt.Sprintf("No line contains %q.", args.Query)}}, nil
	}
	if len(matches) > MaxSearchLines {
		matches, truncated = matches[:MaxSearchLines], true
	}
	// One segment for each line, so that each is tied to its file: a file the
	// secrets scan flags is then withheld, and the rest are not.
	out := make([]gateway.Segment, 0, len(matches)+1)
	for _, m := range matches {
		out = append(out, gateway.Segment{
			Path: m.Path, StartLine: m.Line + 1, EndLine: m.Line + 1,
			Text: fmt.Sprintf("%s:%d: %s", m.Path, m.Line+1, Shown(m.Text)),
		})
	}
	if truncated {
		out = append(out, gateway.Segment{Name: "a search result",
			Text: fmt.Sprintf("(Only the first %d matching lines are shown. Narrow the search with path_prefix or a longer query.)", len(matches))})
	}
	return out, nil
}

func readFile(commit *source.Commit, raw string) ([]gateway.Segment, error) {
	var args struct {
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}
	if err := Arguments(raw, &args); err != nil {
		return nil, err
	}
	lines, err := TextOf(commit, args.Path)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return []gateway.Segment{{Path: args.Path, Text: args.Path + " is empty."}}, nil
	}
	start, end := args.StartLine, args.EndLine
	if start < 1 {
		start = 1
	}
	if start > len(lines) {
		return nil, fmt.Errorf("%s has %d lines; line %d is past its end", args.Path, len(lines), start)
	}
	if end < start || end > len(lines) {
		end = len(lines)
	}
	note := ""
	if end-start+1 > MaxReadLines {
		end = start + MaxReadLines - 1
		note = fmt.Sprintf("\n(%s has %d lines. Lines %d to %d are shown; ask for the rest with start_line.)", args.Path, len(lines), start, end)
	}
	return []gateway.Segment{{
		Path: args.Path, StartLine: start, EndLine: end,
		Text: fmt.Sprintf("%s, lines %d to %d of %d:\n%s%s", args.Path, start, end, len(lines), Numbered(lines, start, end), note),
	}}, nil
}

func readDescription(pull *PullText) ([]gateway.Segment, error) {
	if pull == nil {
		return nil, ErrNoPull
	}
	description := pull.Description
	note := ""
	if len(description) > MaxDescription {
		cut := MaxDescription
		for cut > 0 && !utf8.RuneStart(description[cut]) {
			cut--
		}
		description, note = description[:cut], "\n(The description is longer than this and was cut here.)"
	}
	if strings.TrimSpace(description) == "" {
		description = "(The pull request has no description.)"
	}
	return []gateway.Segment{{
		Name: DescriptionLabel,
		Text: fmt.Sprintf("Pull request #%d\nTitle: %s\n\nDescription:\n%s%s", pull.Number, pull.Title, description, note),
	}}, nil
}
