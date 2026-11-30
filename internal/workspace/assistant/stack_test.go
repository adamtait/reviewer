// SPDX-License-Identifier: MIT

package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/adamtait/reviewer/internal/workspace/navigation"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

const tipHead = "7777777777777777777777777777777777777777"

// stacked is the subject as layer #12 of stack 4: #11 below it, #12 the
// reader's, #13 the tip, which adds src/use.ts.
func stacked(t *testing.T) (Subject, *int) {
	t.Helper()
	s := subject(t, nil)
	tipFiles := map[string]string{"src/use.ts": "import { withTax } from './tax';\nexport const total = withTax(100);\n"}
	for _, e := range s.Commit.Entries() {
		if text, ok := s.Commit.Text(e.Path); ok {
			tipFiles[e.Path] = text
		}
	}
	tip, err := source.Unpack(bytes.NewReader(testgithub.Archive(t, tipFiles)), source.Limits{ArchiveBytes: 1 << 22, FileBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	snap := stackmap.Snapshot{Number: 4, Trunk: "main", Tip: tipHead, Layers: []stackmap.Layer{
		{Number: 11, Title: "Money", State: "open", UpToDate: true, Readable: true, Head: strings.Repeat("4", 40), ChangedFiles: 2},
		{Number: 12, Title: "Charge tax on the cart total", State: "open", UpToDate: true, Readable: true, Head: s.SHA, ChangedFiles: 3},
		{Number: 13, Title: "Use tax", State: "open", Draft: true, Readable: true, NeedsRebase: false, Head: tipHead, ChangedFiles: 1},
	}}
	tax := stackmap.FileLabels{Default: stackmap.LabelTrunk(), Runs: []stackmap.Run{
		{Start: 1, End: 2, Label: stackmap.LabelLayer(12)},
		{Start: 3, End: 3, Label: stackmap.LabelUnknown(stackmap.ReasonOutOfDate, 12, 11)},
	}}
	use := stackmap.FileLabels{Default: stackmap.LabelTrunk(), Runs: []stackmap.Run{{Start: 1, End: 2, Label: stackmap.LabelLayer(13)}}}
	labels := stackmap.NewLabels(map[int]stackmap.LayerLabels{
		12: {Default: stackmap.LabelTrunk(), Files: map[string]stackmap.FileLabels{"src/tax.ts": tax}},
	}, stackmap.LayerLabels{Default: stackmap.LabelTrunk(), Files: map[string]stackmap.FileLabels{"src/tax.ts": tax, "src/use.ts": use}})
	loads := 0
	s.Stack = NewStackSubject(snap, labels, []ChangedFile{{Path: "src/use.ts", Status: "added"}},
		func(context.Context) (*source.Commit, *navigation.Index, error) {
			loads++
			return tip, nil, nil
		})
	return s, &loads
}

func TestWithoutAStackTheToolsAreTodays(t *testing.T) {
	s := subject(t, nil)
	for _, tl := range Tools(s) {
		if strings.Contains(tl.Spec.SchemaJSON, `"layer"`) {
			t.Errorf("%s offers a layer outside a stack", tl.Spec.Name)
		}
	}
}

func TestAStackAddsTwoToolsAndALayerToFour(t *testing.T) {
	s, _ := stacked(t)
	var names, layered []string
	for _, tl := range Tools(s) {
		names = append(names, tl.Spec.Name)
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal([]byte(tl.Spec.SchemaJSON), &schema); err != nil {
			t.Fatalf("%s: %v", tl.Spec.Name, err)
		}
		if _, ok := schema.Properties["layer"]; ok {
			layered = append(layered, tl.Spec.Name)
		}
	}
	sort.Strings(names)
	sort.Strings(layered)
	if strings.Join(names, " ") != "find_definition find_references layer_of list_changed_files read_description read_file search_text stack_outline" {
		t.Errorf("tools: %v", names)
	}
	if strings.Join(layered, " ") != "find_references layer_of list_changed_files read_file search_text" {
		t.Errorf("tools with a layer: %v", layered)
	}
}

func text(t *testing.T, s Subject, name, args string) string {
	t.Helper()
	got, _ := run(t, s, name, args)
	return got
}

func TestStackOutline(t *testing.T) {
	s, _ := stacked(t)
	got := text(t, s, "stack_outline", `{}`)
	for _, want := range []string{
		"Stack 4, into main, 3 layers, bottom to top:",
		"#11 Money — open — 2 files",
		"#12 Charge tax on the cart total — open, the reader has this one open — 3 files",
		"#13 Use tax — open, draft, out of date — 1 files",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestLayerOf(t *testing.T) {
	s, _ := stacked(t)
	got := text(t, s, "layer_of", `{"path":"src/tax.ts","start_line":1,"end_line":4}`)
	for _, want := range []string{"lines 1-2: #12", "lines 3-3: unknown (#12 is out of date with #11, which changed this file since)", "lines 4-4: trunk"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	got = text(t, s, "layer_of", `{"path":"src/use.ts","start_line":1,"end_line":2,"layer":"tip"}`)
	if !strings.Contains(got, "lines 1-2: #13") || !strings.Contains(got, "at the stack's tip") {
		t.Errorf("at the tip:\n%s", got)
	}
	got = text(t, s, "layer_of", `{"path":"src/money.ts","start_line":1,"end_line":2}`)
	if !strings.Contains(got, "not in #12's own change") {
		t.Errorf("a file outside the layer's change:\n%s", got)
	}
}

// Reading at the tip loads it once, stamps what it returns with the tip's
// commit, and from then on lets the gateway scan the tip's whole files.
func TestReadingAtTheTip(t *testing.T) {
	s, loads := stacked(t)
	call, err := Call(s, Ask{Text: "where is withTax used above this layer?"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := call.File(tipHead, "src/use.ts"); ok {
		t.Error("the gateway read the tip before any tool did")
	}
	segments, err := tool(t, s, "read_file").Run(context.Background(), `{"path":"src/use.ts","layer":"tip"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 1 || segments[0].SHA != tipHead || !strings.Contains(segments[0].Text, "withTax(100)") {
		t.Errorf("segments = %+v", segments)
	}
	if _, err := tool(t, s, "search_text").Run(context.Background(), `{"query":"withTax","layer":"tip"}`); err != nil {
		t.Fatal(err)
	}
	if *loads != 1 {
		t.Errorf("the tip was loaded %d times", *loads)
	}
	if text, ok := call.File(tipHead, "src/use.ts"); !ok || !strings.Contains(text, "withTax") {
		t.Error("the gateway cannot scan the tip's file once it is read")
	}
	// This layer is the default, and its segments name no commit.
	segments, err = tool(t, s, "read_file").Run(context.Background(), `{"path":"src/tax.ts"}`)
	if err != nil || segments[0].SHA != "" {
		t.Errorf("this layer: %+v, %v", segments, err)
	}
	if got := text(t, s, "list_changed_files", `{"layer":"tip"}`); !strings.Contains(got, "#13") || !strings.Contains(got, "added  src/use.ts") {
		t.Errorf("the tip's change:\n%s", got)
	}
}

func TestWhereNamesTheLayer(t *testing.T) {
	s, _ := stacked(t)
	call, err := Call(s, Ask{Text: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call.Where, "layer 2 of 3 of a stack of pull requests (stack 4)") || !strings.Contains(call.Where, `layer "tip"`) {
		t.Errorf("where = %q", call.Where)
	}
}
