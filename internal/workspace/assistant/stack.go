// SPDX-License-Identifier: MIT

package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/adamtait/reviewer/internal/codetools"
	"github.com/adamtait/reviewer/internal/gateway"
	"github.com/adamtait/reviewer/internal/source"
	"github.com/adamtait/reviewer/internal/workspace/navigation"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// StackSubject is the stack a question's pull request is an open layer of
// (docs/designs/pr-stacks.md, "The assistant"). The question is still about
// its layer; the tools can also read the stack's tip.
type StackSubject struct {
	Snapshot stackmap.Snapshot
	Labels   *stackmap.Labels
	// TipFiles is the top open layer's own change, for list_changed_files at
	// the tip.
	TipFiles []ChangedFile

	load func(ctx context.Context) (*source.Commit, *navigation.Index, error)
	once sync.Once
	tip  *source.Commit
	ix   *navigation.Index
	err  error
	mu   sync.Mutex
	done bool
}

// NewStackSubject returns a stack subject whose tip is read with load, once,
// on the first tool that asks for it.
func NewStackSubject(snap stackmap.Snapshot, labels *stackmap.Labels, tipFiles []ChangedFile,
	load func(ctx context.Context) (*source.Commit, *navigation.Index, error)) *StackSubject {
	return &StackSubject{Snapshot: snap, Labels: labels, TipFiles: tipFiles, load: load}
}

// Tip reads the tip's files and index, once; later calls get the same.
func (st *StackSubject) Tip(ctx context.Context) (*source.Commit, *navigation.Index, error) {
	st.once.Do(func() {
		tip, ix, err := st.load(ctx)
		st.mu.Lock()
		st.tip, st.ix, st.err, st.done = tip, ix, err, true
		st.mu.Unlock()
	})
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.tip, st.ix, st.err
}

// loaded is the tip's files if a tool has read them. It never reads them.
func (st *StackSubject) loaded() (*source.Commit, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.tip, st.done && st.err == nil && st.tip != nil
}

// position is a layer's place in the stack, counted from 1 at the bottom.
func (st *StackSubject) position(number int) int {
	for i, l := range st.Snapshot.Layers {
		if l.Number == number {
			return i + 1
		}
	}
	return 0
}

// file is the gateway's view of the files the question holds: its own
// commit, and the stack's tip once a tool has read it. It never fetches.
func (s Subject) file(sha, path string) (string, bool) {
	if sha == "" || sha == s.SHA {
		return s.Commit.Text(path)
	}
	if s.Stack != nil && sha == s.Stack.Snapshot.Tip {
		if tip, ok := s.Stack.loaded(); ok {
			return tip.Text(path)
		}
	}
	return "", false
}

// layerArg is the argument the stack adds to four tools.
const layerArg = `{"type":"string","enum":["this","tip"],` +
	`"description":"Which commit to read: \"this\", the layer the reader has open (the default), or \"tip\", the top of the stack, which holds every layer's changes."}`

// withLayer adds the layer argument to a tool's schema.
func withLayer(schema string) string {
	var parsed map[string]json.RawMessage
	if json.Unmarshal([]byte(schema), &parsed) != nil {
		return schema
	}
	props := map[string]json.RawMessage{}
	if raw, ok := parsed["properties"]; ok {
		_ = json.Unmarshal(raw, &props)
	}
	props["layer"] = json.RawMessage(layerArg)
	parsed["properties"], _ = json.Marshal(props)
	out, _ := json.Marshal(parsed)
	return string(out)
}

// at returns the subject as the layer argument asks: this layer, or the tip,
// whose segments name the tip's commit.
func (s Subject) at(ctx context.Context, raw string) (Subject, string, error) {
	var args struct {
		Layer string `json:"layer"`
	}
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &args)
	}
	switch args.Layer {
	case "", "this":
		return s, "", nil
	case "tip":
		if s.Stack.Snapshot.Tip == s.SHA {
			return s, "", nil // this layer is the tip
		}
		tip, ix, err := s.Stack.Tip(ctx)
		if err != nil {
			return s, "", errors.New("the stack's tip could not be read; try again, or read this layer")
		}
		at := s
		at.Commit, at.Index, at.SHA = tip, ix, s.Stack.Snapshot.Tip
		at.Pull = nil
		return at, s.Stack.Snapshot.Tip, nil
	default:
		return s, "", fmt.Errorf(`layer must be "this" or "tip", not %q`, args.Layer)
	}
}

// stamped marks every segment that quotes a file with the commit it is from.
func stamped(segments []gateway.Segment, sha string) []gateway.Segment {
	if sha == "" {
		return segments
	}
	for i := range segments {
		if segments[i].Path != "" {
			segments[i].SHA = sha
		}
	}
	return segments
}

// stackTools is the six with a layer argument on four, and two more.
func stackTools(subject Subject, six []gateway.Tool) []gateway.Tool {
	var out []gateway.Tool
	for _, tool := range six {
		tool := tool
		switch tool.Spec.Name {
		case "read_file", "search_text", "find_references":
			name := tool.Spec.Name
			tool.Spec.SchemaJSON = withLayer(tool.Spec.SchemaJSON)
			tool.Spec.Description += ` With layer "tip", at the stack's tip.`
			tool.Run = func(ctx context.Context, raw string) ([]gateway.Segment, error) {
				at, sha, err := subject.at(ctx, raw)
				if err != nil {
					return nil, err
				}
				var segments []gateway.Segment
				switch name {
				case "read_file":
					segments, err = codetools.ReadFile(at.Commit).Run(ctx, raw)
				case "search_text":
					segments, err = codetools.SearchText(at.Commit).Run(ctx, raw)
				default:
					segments, err = at.findReferences(ctx, raw)
				}
				return stamped(segments, sha), err
			}
		case "list_changed_files":
			tool.Spec.SchemaJSON = withLayer(tool.Spec.SchemaJSON)
			tool.Spec.Description += ` With layer "tip", the top layer's own change.`
			tool.Run = subject.listChangedFilesAt
		}
		out = append(out, tool)
	}
	return append(out,
		gateway.Tool{
			Spec: codetools.Spec("stack_outline",
				"List every layer of the stack, bottom to top: number, title, state, whether it is out of date or needs a rebase, and how many files it changes. "+
					"Not their descriptions.",
				`{"type":"object","properties":{}}`),
			Run: subject.stackOutline,
		},
		gateway.Tool{
			Spec: codetools.Spec("layer_of",
				"Say which layer of the stack each of a range of lines came from: a layer, a layer already merged, the trunk, or unknown with the reason.",
				`{"type":"object","properties":{
					"path":{"type":"string","description":"The file's path from the repository root."},
					"start_line":{"type":"integer","description":"The first line, counted from 1."},
					"end_line":{"type":"integer","description":"The last line, counted from 1."},
					"layer":`+layerArg+`
				},"required":["path","start_line","end_line"]}`),
			Run: subject.layerOf,
		},
	)
}

func (s Subject) listChangedFilesAt(ctx context.Context, raw string) ([]gateway.Segment, error) {
	at, _, err := s.at(ctx, raw)
	if err != nil {
		return nil, err
	}
	if at.SHA == s.SHA {
		return s.listChangedFiles(ctx, raw)
	}
	top := s.Stack.Snapshot.Layers[len(s.Stack.Snapshot.Layers)-1]
	for i := len(s.Stack.Snapshot.Layers) - 1; i >= 0; i-- {
		if l := s.Stack.Snapshot.Layers[i]; l.Head == s.Stack.Snapshot.Tip {
			top = l
			break
		}
	}
	tipPull := Subject{Pull: &Pull{Number: top.Number, Title: top.Title, Files: s.Stack.TipFiles}}
	return tipPull.listChangedFiles(ctx, raw)
}

func (s Subject) stackOutline(context.Context, string) ([]gateway.Segment, error) {
	snap := s.Stack.Snapshot
	var out strings.Builder
	fmt.Fprintf(&out, "Stack %d, into %s, %d layers, bottom to top:\n", snap.Number, snap.Trunk, len(snap.Layers))
	for _, l := range snap.Layers {
		state := l.State
		if l.Merged {
			state = "merged"
		}
		var notes []string
		if l.Draft {
			notes = append(notes, "draft")
		}
		if l.State == "open" && l.Readable && !l.UpToDate {
			notes = append(notes, "out of date")
		}
		if l.NeedsRebase {
			notes = append(notes, "needs a rebase")
		}
		if s.Pull != nil && l.Number == s.Pull.Number {
			notes = append(notes, "the reader has this one open")
		}
		extra := ""
		if len(notes) > 0 {
			extra = ", " + strings.Join(notes, ", ")
		}
		fmt.Fprintf(&out, "#%d %s — %s%s — %d files\n", l.Number, codetools.Shown(l.Title), state, extra, l.ChangedFiles)
	}
	// Titles are the authors' text, not a file's: they are scanned like any
	// segment, and withheld by name if flagged.
	return []gateway.Segment{{Name: "the stack's outline", Text: strings.TrimRight(out.String(), "\n")}}, nil
}

func (s Subject) layerOf(ctx context.Context, raw string) ([]gateway.Segment, error) {
	var args struct {
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}
	if err := codetools.Arguments(raw, &args); err != nil {
		return nil, err
	}
	at, sha, err := s.at(ctx, raw)
	if err != nil {
		return nil, err
	}
	lines, err := at.textOf(args.Path)
	if err != nil {
		return nil, err
	}
	if args.StartLine < 1 || args.EndLine < args.StartLine || args.EndLine > len(lines) {
		return nil, fmt.Errorf("%s has %d lines; give start_line and end_line within them", args.Path, len(lines))
	}
	var fl stackmap.FileLabels
	var found bool
	if sha != "" || at.SHA == s.Stack.Snapshot.Tip {
		ll := s.Stack.Labels.AtTip()
		fl, found = ll.Files[args.Path]
		if !found {
			fl, found = stackmap.FileLabels{Default: stackmap.LabelTrunk()}, true // no layer changed it
		}
	} else if ll, ok := s.Stack.Labels.ForLayer(s.Pull.Number); ok {
		fl, found = ll.Files[args.Path]
	}
	if !found {
		return []gateway.Segment{{Name: "a layer label", Text: fmt.Sprintf(
			"%s is not in #%d's own change, so its lines came from the layers below or the trunk. Ask with layer \"tip\" for each line's layer.",
			args.Path, s.Pull.Number)}}, nil
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Which layer each line of %s came from, lines %d to %d", args.Path, args.StartLine, args.EndLine)
	if sha != "" {
		out.WriteString(", at the stack's tip")
	}
	out.WriteString(":\n")
	start := args.StartLine
	current := fl.At(start)
	for n := start + 1; n <= args.EndLine+1; n++ {
		if n <= args.EndLine && fl.At(n).Equal(current) {
			continue
		}
		fmt.Fprintf(&out, "lines %d-%d: %s\n", start, n-1, labelWords(current))
		if n <= args.EndLine {
			start, current = n, fl.At(n)
		}
	}
	return []gateway.Segment{{Name: "a layer label", Text: strings.TrimRight(out.String(), "\n")}}, nil
}

// labelWords is a label as the model is told it.
func labelWords(l stackmap.Label) string {
	switch l.Kind {
	case stackmap.KindLayer:
		return fmt.Sprintf("#%d", l.Number)
	case stackmap.KindAlreadyMerged:
		return fmt.Sprintf("already merged #%d", l.Number)
	case stackmap.KindTrunk:
		return "trunk"
	default:
		return "unknown (" + ReasonSentence(l) + ")"
	}
}

// ReasonSentence says why a line's layer is not known, as the page does.
func ReasonSentence(l stackmap.Label) string {
	which, below := "a layer", "the layer below"
	if len(l.Layers) > 0 {
		which = fmt.Sprintf("#%d", l.Layers[0])
	}
	if len(l.Layers) > 1 {
		below = fmt.Sprintf("#%d", l.Layers[1])
	}
	switch l.Reason {
	case stackmap.ReasonOutOfDate:
		return which + " is out of date with " + below + ", which changed this file since"
	case stackmap.ReasonNoPatch:
		return "GitHub sent no patch for this file in " + which
	case stackmap.ReasonTooManyFiles:
		return which + " changes more files than GitHub's compare lists"
	case stackmap.ReasonTooLarge:
		return which + "'s change is too large for GitHub's compare"
	case stackmap.ReasonMalformedPatch:
		return "GitHub's patch for this file in " + which + " could not be read"
	case stackmap.ReasonUnreadable:
		return "GitHub did not answer for " + which
	case stackmap.ReasonClosedUnmerged:
		return which + " was closed without merging"
	case stackmap.ReasonBrokenChain:
		return "the history of " + which + " could not be followed from the trunk"
	}
	return "which layer this line came from is not known"
}
