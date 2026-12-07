// SPDX-License-Identifier: MIT

package assistant

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/adamtait/reviewer/internal/codetools"
	"github.com/adamtait/reviewer/internal/gateway"
	"github.com/adamtait/reviewer/internal/workspace/navigation"
)

// What each of this package's own tools returns at most. Line numbers in
// arguments and results count from 1, as a person reads a file. The limits of
// read_file, search_text and read_description are in codetools.
const (
	maxTargets    = 5
	targetContext = 2 // lines shown either side of a target
	maxReferences = 30
)

// Tools returns the six tools, each bound to the subject's commit, and, when
// the question names a stack, the stack's two more (see stack.go).
func Tools(subject Subject) []gateway.Tool {
	tools := sixTools(subject)
	if subject.Stack != nil {
		return stackTools(subject, tools)
	}
	return tools
}

func sixTools(subject Subject) []gateway.Tool {
	return []gateway.Tool{
		codetools.SearchText(subject.Commit),
		codetools.ReadFile(subject.Commit),
		{
			Spec: codetools.Spec("find_definition",
				"Find where a symbol is defined. Give the file and line where the symbol is used and the symbol's own text. "+
					"The result says where it came from: the CI-built index, a text search, or a package outside the repository.",
				positionSchema),
			Run: subject.findDefinition,
		},
		{
			Spec: codetools.Spec("find_references",
				"Find where a symbol is used. Give a file and line where the symbol appears and the symbol's own text. "+
					"Returns the references the CI-built index lists and how many lines a text search finds.",
				positionSchema),
			Run: subject.findReferences,
		},
		{
			Spec: codetools.Spec("list_changed_files", "List the files the pull request changes, each with how it changed.", `{"type":"object","properties":{}}`),
			Run:  subject.listChangedFiles,
		},
		codetools.ReadDescription(subject.Pull.text()),
	}
}

const positionSchema = `{"type":"object","properties":{
	"path":{"type":"string","description":"The file's path from the repository root."},
	"line":{"type":"integer","description":"The line the symbol is on, counted from 1."},
	"name":{"type":"string","description":"The symbol's text, exactly as it appears on that line."}
},"required":["path","line","name"]}`

// textOf returns a file's lines, or the error a tool reports for a path that
// is not a readable file of the commit.
func (s Subject) textOf(path string) ([]string, error) {
	return codetools.TextOf(s.Commit, path)
}

// position finds the character a named symbol starts at on a line, counted in
// UTF-16 units as the index counts them.
func (s Subject) position(raw string) (path string, line, character int, name string, err error) {
	var args struct {
		Path string `json:"path"`
		Line int    `json:"line"`
		Name string `json:"name"`
	}
	if err := codetools.Arguments(raw, &args); err != nil {
		return "", 0, 0, "", err
	}
	lines, err := s.textOf(args.Path)
	if err != nil {
		return "", 0, 0, "", err
	}
	if args.Line < 1 || args.Line > len(lines) {
		return "", 0, 0, "", fmt.Errorf("%s has %d lines; there is no line %d", args.Path, len(lines), args.Line)
	}
	if strings.TrimSpace(args.Name) == "" {
		return "", 0, 0, "", errors.New("give the symbol's text as name")
	}
	text := lines[args.Line-1]
	at := strings.Index(text, args.Name)
	if at < 0 {
		return "", 0, 0, "", fmt.Errorf("line %d of %s does not contain %q; read the file to find the right line", args.Line, args.Path, args.Name)
	}
	units := 0
	for _, r := range text[:at] {
		if r >= 0x10000 {
			units += 2
		} else {
			units++
		}
	}
	return args.Path, args.Line - 1, units, args.Name, nil
}

// around returns the lines either side of a location, numbered.
func (s Subject) around(at navigation.Location) (gateway.Segment, bool) {
	lines, err := s.textOf(at.Path)
	if err != nil || len(lines) == 0 {
		return gateway.Segment{}, false
	}
	start, end := at.Line+1-targetContext, at.Line+1+targetContext
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if start > end {
		return gateway.Segment{}, false
	}
	return gateway.Segment{
		Path: at.Path, StartLine: start, EndLine: end,
		Text: fmt.Sprintf("%s, line %d:\n%s", at.Path, at.Line+1, codetools.Numbered(lines, start, end)),
	}, true
}

func (s Subject) findDefinition(_ context.Context, raw string) ([]gateway.Segment, error) {
	path, line, character, name, err := s.position(raw)
	if err != nil {
		return nil, err
	}
	found := navigation.FindDefinition(s.Index, s.Commit, path, line, character)
	note := func(text string) gateway.Segment { return gateway.Segment{Name: "a lookup result", Text: text} }

	switch found.Label {
	case navigation.LabelIndex:
		out := []gateway.Segment{note(fmt.Sprintf(
			"Definition of %q, from the CI-built index (%d found). The index is built by the repository's CI and is not checked.",
			name, len(found.Targets)))}
		for i, target := range found.Targets {
			if i == maxTargets {
				out = append(out, note(fmt.Sprintf("(Only the first %d are shown.)", maxTargets)))
				break
			}
			if segment, ok := s.around(target); ok {
				out = append(out, segment)
			}
		}
		return out, nil
	case navigation.LabelExternal:
		return []gateway.Segment{note(fmt.Sprintf(
			"The CI-built index places %q in the package %s, version %s, which is not part of this repository. There is nothing to read here.",
			name, found.Package, orUnknown(found.Version)))}, nil
	case navigation.LabelTextSearch:
		out := []gateway.Segment{note(fmt.Sprintf(
			"The index has no definition for %q. From text search: these lines contain the word. They are not known to define it.", name))}
		for i, m := range found.Matches {
			if i == codetools.MaxSearchLines {
				break
			}
			out = append(out, gateway.Segment{
				Path: m.Path, StartLine: m.Line + 1, EndLine: m.Line + 1,
				Text: fmt.Sprintf("%s:%d: %s", m.Path, m.Line+1, codetools.Shown(m.Text)),
			})
		}
		return out, nil
	default:
		return []gateway.Segment{note(fmt.Sprintf("Nothing was found for %q, in the index or by text search.", name))}, nil
	}
}

func orUnknown(text string) string {
	if text == "" {
		return "unknown"
	}
	return text
}

func (s Subject) findReferences(_ context.Context, raw string) ([]gateway.Segment, error) {
	path, line, character, name, err := s.position(raw)
	if err != nil {
		return nil, err
	}
	found := navigation.FindReferences(s.Index, s.Commit, path, line, character)
	note := func(text string) gateway.Segment { return gateway.Segment{Name: "a lookup result", Text: text} }

	var out []gateway.Segment
	if len(found.References) == 0 {
		out = append(out, note(fmt.Sprintf(
			"The CI-built index lists no references to %q. An index can cover only part of a repository, so this does not mean there are none.", name)))
	} else {
		out = append(out, note(fmt.Sprintf(
			"References to %q from the CI-built index (%d%s). The index is built by the repository's CI and is not checked.",
			name, len(found.References), more(found.Truncated))))
		for i, ref := range found.References {
			if i == maxReferences {
				out = append(out, note(fmt.Sprintf("(Only the first %d are shown.)", maxReferences)))
				break
			}
			text := ""
			if lines, err := s.textOf(ref.Path); err == nil && ref.Line < len(lines) {
				text = codetools.Shown(lines[ref.Line])
			}
			out = append(out, gateway.Segment{
				Path: ref.Path, StartLine: ref.Line + 1, EndLine: ref.Line + 1,
				Text: fmt.Sprintf("%s:%d: %s", ref.Path, ref.Line+1, text),
			})
		}
	}
	out = append(out, note(fmt.Sprintf(
		"A text search finds %d%s lines that contain the word %q. Use search_text to see them.",
		len(found.Matches), more(found.MatchesTruncated), name)))
	return out, nil
}

func more(truncated bool) string {
	if truncated {
		return " or more"
	}
	return ""
}

// text is what read_description reads of the pull request, or nil for none.
func (p *Pull) text() *codetools.PullText {
	if p == nil {
		return nil
	}
	return &codetools.PullText{Number: p.Number, Title: p.Title, Description: p.Description}
}

func (s Subject) listChangedFiles(context.Context, string) ([]gateway.Segment, error) {
	if s.Pull == nil {
		return nil, codetools.ErrNoPull
	}
	if len(s.Pull.Files) == 0 {
		return []gateway.Segment{{Name: "the list of changed files", Text: "The pull request changes no files."}}, nil
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Pull request #%d changes %d files:\n", s.Pull.Number, len(s.Pull.Files))
	for _, f := range s.Pull.Files {
		if f.Status == "renamed" && f.PreviousPath != "" {
			fmt.Fprintf(&out, "%s  %s (was %s)\n", f.Status, f.Path, f.PreviousPath)
			continue
		}
		fmt.Fprintf(&out, "%s  %s\n", f.Status, f.Path)
	}
	// Paths are not content from a file, and so are not withheld by file.
	return []gateway.Segment{{Name: "the list of changed files", Text: strings.TrimRight(out.String(), "\n")}}, nil
}
