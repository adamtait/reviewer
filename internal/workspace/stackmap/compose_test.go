// SPDX-License-Identifier: MIT

package stackmap

import (
	"reflect"
	"testing"
)

// compose plans a stack against the given answers and composes its labels.
func compose(t *testing.T, s Stack, answers map[Compare]CompareResult) (Snapshot, *Labels) {
	t.Helper()
	g := &github{answers: answers}
	p := NewPlanner(s)
	snap := g.run(t, p)
	return snap, Compose(snap, p.Results())
}

func added(path, patch string) FilePatch { return FilePatch{Path: path, Status: "added", Patch: patch} }
func modified(path, patch string) FilePatch {
	return FilePatch{Path: path, Status: "modified", Patch: patch}
}

func fileAt(t *testing.T, ll LayerLabels, path string) FileLabels {
	t.Helper()
	fl, ok := ll.Files[path]
	if !ok {
		t.Fatalf("no labels for %s; have %v", path, ll.Paths())
	}
	return fl
}

func forLayer(t *testing.T, l *Labels, n int) LayerLabels {
	t.Helper()
	ll, ok := l.ForLayer(n)
	if !ok {
		t.Fatalf("no labels for layer #%d", n)
	}
	return ll
}

func threeLayers() Stack {
	return Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"), layer(3, "open", "bh2", "h3"),
	}}
}

func TestOneLayerAddsAFile(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{layer(1, "open", "main", "h1")}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h1"}: ahead("T", added("a.ts", "@@ -0,0 +1,3 @@\n+a\n+b\n+c")),
	})
	fl := fileAt(t, forLayer(t, labels, 1), "a.ts")
	if !reflect.DeepEqual(fl.Runs, runs(run(1, 3, LabelLayer(1)))) {
		t.Errorf("runs = %+v", fl.Runs)
	}
}

// Each layer's labels are those at its own head; the tip has the last word.
func TestThreeLayersChangeOneFile(t *testing.T) {
	_, labels := compose(t, threeLayers(), map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", added("f.ts", "@@ -0,0 +1,3 @@\n+a\n+b\n+c")),
		{"h1", "h2"}: ahead("h1", modified("f.ts", "@@ -1,2 +1,3 @@\n a\n+x\n b")),
		{"h2", "h3"}: ahead("h2", modified("f.ts", "@@ -4,1 +4,1 @@\n-c\n+C")),
	})
	l1, l2, l3 := LabelLayer(1), LabelLayer(2), LabelLayer(3)
	if got := fileAt(t, forLayer(t, labels, 2), "f.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, l1), run(2, 2, l2), run(3, 4, l1))) {
		t.Errorf("at #2: %+v", got)
	}
	if got := fileAt(t, labels.AtTip(), "f.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, l1), run(2, 2, l2), run(3, 3, l1), run(4, 4, l3))) {
		t.Errorf("at the tip: %+v", got)
	}
	if _, ok := forLayer(t, labels, 3).Files["f.ts"]; !ok {
		t.Error("#3 changed f.ts, so its labels must list it")
	}
}

func TestARenameCarriesItsLabels(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", added("a.ts", "@@ -0,0 +1,2 @@\n+a\n+b")),
		{"h1", "h2"}: ahead("h1", FilePatch{Path: "b.ts", PreviousPath: "a.ts", Status: "renamed"}),
	})
	tip := labels.AtTip()
	if _, ok := tip.Files["a.ts"]; ok {
		t.Error("the old path should be gone")
	}
	if got := fileAt(t, tip, "b.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 2, LabelLayer(1)))) {
		t.Errorf("b.ts = %+v, want #1's lines", got)
	}
}

func TestADeletedFileAddedAgainIsTheNewLayers(t *testing.T) {
	_, labels := compose(t, threeLayers(), map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", added("a.ts", "@@ -0,0 +1,1 @@\n+a")),
		{"h1", "h2"}: ahead("h1", FilePatch{Path: "a.ts", Status: "removed", Patch: "@@ -1,1 +0,0 @@\n-a"}),
		{"h2", "h3"}: ahead("h2", added("a.ts", "@@ -0,0 +1,1 @@\n+z")),
	})
	if _, ok := forLayer(t, labels, 2).Files["a.ts"]; ok {
		t.Error("a.ts was removed at #2")
	}
	if got := fileAt(t, labels.AtTip(), "a.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelLayer(3)))) {
		t.Errorf("a.ts = %+v", got)
	}
}

func TestACopiedFileIsANewFile(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{layer(1, "open", "main", "h1")}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h1"}: ahead("T", FilePatch{Path: "copy.ts", PreviousPath: "orig.ts", Status: "copied", Patch: "@@ -0,0 +1,1 @@\n+a"}),
	})
	if got := fileAt(t, labels.AtTip(), "copy.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelLayer(1)))) {
		t.Errorf("copy.ts = %+v", got)
	}
}

// GitHub sends no patch for a large or binary file. Its lines are unknown, but
// lines a later layer adds are still that layer's.
func TestAFileWithNoPatchIsUnknownButLaterAdditionsAreNot(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", modified("big.ts", "")),
		{"h1", "h2"}: ahead("h1", modified("big.ts", "@@ -10,1 +10,2 @@\n x\n+y")),
	})
	at1 := fileAt(t, forLayer(t, labels, 1), "big.ts")
	if !at1.Default.Equal(LabelUnknown(ReasonNoPatch, 1)) || len(at1.Runs) != 0 {
		t.Errorf("at #1 = %+v", at1)
	}
	at2 := fileAt(t, labels.AtTip(), "big.ts")
	if !at2.Default.Equal(LabelUnknown(ReasonNoPatch, 1)) || !reflect.DeepEqual(at2.Runs, runs(run(11, 11, LabelLayer(2)))) {
		t.Errorf("at the tip = %+v", at2)
	}
}

// GitHub cut the layer's file list: files it did not list may have changed, so
// the layer's default is unknown from there up.
func TestATruncatedLayerMakesUnlistedFilesUnknown(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"), layer(3, "open", "bh2", "h3"),
	}}
	big := ahead("h1", added("listed.ts", "@@ -0,0 +1,1 @@\n+a"))
	big.Truncated = true
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", added("early.ts", "@@ -0,0 +1,1 @@\n+e")),
		{"h1", "h2"}: big,
		{"h2", "h3"}: ahead("h2", added("late.ts", "@@ -0,0 +1,1 @@\n+l")),
	})
	tooMany := LabelUnknown(ReasonTooManyFiles, 2)
	at2 := forLayer(t, labels, 2)
	if !at2.Default.Equal(tooMany) {
		t.Errorf("#2's default = %+v", at2.Default)
	}
	if got := fileAt(t, at2, "listed.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelLayer(2)))) {
		t.Errorf("a listed file is composed as usual: %+v", got)
	}
	if got := fileAt(t, at2, "early.ts"); !got.Default.Equal(tooMany) || len(got.Runs) != 0 {
		t.Errorf("an unlisted file from below = %+v, want unknown", got)
	}
	tip := labels.AtTip()
	if !tip.Default.Equal(tooMany) {
		t.Error("the unknown default carries up to the tip")
	}
	if got := fileAt(t, tip, "late.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelLayer(3)))) {
		t.Errorf("a file a later layer adds is still that layer's: %+v", got)
	}
}

// Sandbox §8: #26 was built on an older #25. GitHub's diff for #26 includes
// #25's earlier e1.ts; those lines belong to no current layer.
func TestAnOutOfDateLayersInheritedFilesAreUnknown(t *testing.T) {
	s := Stack{Number: 27, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(25, "open", "main", "e1new"), layer(26, "open", "be1new", "e2"),
		layer(27, "open", "be2", "e3"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "e1new"}: ahead("T", added("e1.ts", "@@ -0,0 +1,2 @@\n+amended\n+more")),
		{"e1new", "e2"}: diverged("T",
			added("e1.ts", "@@ -0,0 +1,1 @@\n+first"),
			added("e2.ts", "@@ -0,0 +1,1 @@\n+e2")),
		{"e2", "e3"}: ahead("e2", modified("e2.ts", "@@ -1,1 +1,2 @@\n e2\n+e3")),
	})
	outOfDate := LabelUnknown(ReasonOutOfDate, 26, 25)
	at26 := forLayer(t, labels, 26)
	if got := fileAt(t, at26, "e1.ts"); !got.Default.Equal(outOfDate) || len(got.Runs) != 0 {
		t.Errorf("e1.ts at #26 = %+v, want unknown, not #26's", got)
	}
	if got := fileAt(t, at26, "e2.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelLayer(26)))) {
		t.Errorf("e2.ts at #26 = %+v, want #26's own line", got)
	}
	tip := labels.AtTip()
	if got := fileAt(t, tip, "e1.ts"); !got.Default.Equal(outOfDate) {
		t.Errorf("e1.ts stays unknown above #26: %+v", got)
	}
	if got := fileAt(t, tip, "e2.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelLayer(26)), run(2, 2, LabelLayer(27)))) {
		t.Errorf("e2.ts at the tip = %+v", got)
	}
}

// Sandbox §6: #15's diff against the trunk includes #14's config.ts. The chain
// replays #14 first, so those lines read "already merged (#14)".
func TestALeftBehindLayersLinesAreAlreadyMerged(t *testing.T) {
	s := Stack{Number: 16, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(14, "main", "b1"), layer(15, "open", "main", "b2"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "b2"}: diverged("t0",
			added("config.ts", "@@ -0,0 +1,1 @@\n+c"),
			added("feature.ts", "@@ -0,0 +1,2 @@\n+f\n+g")),
		{"b1", "T"}:  diverged("t0"),
		{"b1", "b2"}: ahead("b1", added("feature.ts", "@@ -0,0 +1,2 @@\n+f\n+g")),
		{"t0", "b1"}: ahead("t0", added("config.ts", "@@ -0,0 +1,1 @@\n+c")),
	})
	at15 := forLayer(t, labels, 15)
	if got := fileAt(t, at15, "config.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelAlreadyMerged(14)))) {
		t.Errorf("config.ts = %+v", got)
	}
	if got := fileAt(t, at15, "feature.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 2, LabelLayer(15)))) {
		t.Errorf("feature.ts = %+v", got)
	}
}

func TestTwoLeftBehindLayersKeepTheirOwnNumbers(t *testing.T) {
	s := Stack{Number: 2, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(1, "main", "m1"), merged(2, "bm1", "m2"), layer(3, "open", "main", "h3"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h3"}:  diverged("t0"),
		{"m2", "T"}:  diverged("t0"),
		{"m2", "h3"}: ahead("m2", added("three.ts", "@@ -0,0 +1,1 @@\n+3")),
		{"m1", "T"}:  diverged("t0"),
		{"m1", "h3"}: ahead("m1"),
		{"t0", "m1"}: ahead("t0", added("one.ts", "@@ -0,0 +1,1 @@\n+1")),
		{"m1", "m2"}: ahead("m1", added("two.ts", "@@ -0,0 +1,1 @@\n+2")),
	})
	at3 := forLayer(t, labels, 3)
	for path, want := range map[string]Label{
		"one.ts": LabelAlreadyMerged(1), "two.ts": LabelAlreadyMerged(2), "three.ts": LabelLayer(3),
	} {
		if got := fileAt(t, at3, path).Runs; !reflect.DeepEqual(got, runs(run(1, 1, want))) {
			t.Errorf("%s = %+v, want %+v", path, got, want)
		}
	}
}

func TestABrokenChainLinkLeavesItsFilesUnknown(t *testing.T) {
	s := Stack{Number: 16, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(14, "main", "b1"), layer(15, "open", "main", "b2"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "b2"}:  diverged("t0"),
		{"b1", "T"}:  diverged("t0"),
		{"b1", "b2"}: ahead("b1", added("feature.ts", "@@ -0,0 +1,1 @@\n+f")),
		// #14 was not built on t0, so this link does not start where the chain is.
		{"t0", "b1"}: diverged("older", added("config.ts", "@@ -0,0 +1,1 @@\n+c")),
	})
	got := fileAt(t, forLayer(t, labels, 15), "config.ts")
	if !got.Default.Equal(LabelUnknown(ReasonBrokenChain, 14)) || len(got.Runs) != 0 {
		t.Errorf("config.ts = %+v", got)
	}
}

func TestAClosedLayersLinesAreUnknown(t *testing.T) {
	s := Stack{Number: 3, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "closed", "main", "c1"), layer(2, "open", "bc1", "h2"),
	}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "c1"}:  ahead("T", added("closed.ts", "@@ -0,0 +1,1 @@\n+c")),
		{"c1", "h2"}: ahead("c1", added("open.ts", "@@ -0,0 +1,1 @@\n+o")),
	})
	at2 := forLayer(t, labels, 2)
	if _, ok := at2.Files["closed.ts"]; ok {
		t.Error("#2's own change does not touch closed.ts")
	}
	if got := fileAt(t, labels.AtTip(), "closed.ts").Runs; !reflect.DeepEqual(got, runs(run(1, 1, LabelUnknown(ReasonClosedUnmerged, 1)))) {
		t.Errorf("closed.ts at the tip = %+v", got)
	}
}

func TestAMalformedPatchMakesItsFileUnknown(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{layer(1, "open", "main", "h1")}}
	_, labels := compose(t, s, map[Compare]CompareResult{
		{"T", "h1"}: ahead("T", added("bad.ts", "@@ -0,0 +1,3 @@\n+only one line")),
	})
	if got := fileAt(t, labels.AtTip(), "bad.ts"); !got.Default.Equal(LabelUnknown(ReasonMalformedPatch, 1)) {
		t.Errorf("bad.ts = %+v", got)
	}
}

func TestAnUnreadableLayerMakesEverythingAboveUnknown(t *testing.T) {
	_, labels := compose(t, threeLayers(), map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", added("a.ts", "@@ -0,0 +1,1 @@\n+a")),
		{"h1", "h2"}: {Failed: true},
		{"h2", "h3"}: ahead("h2", added("c.ts", "@@ -0,0 +1,1 @@\n+c")),
	})
	unreadable := LabelUnknown(ReasonUnreadable, 2)
	for _, n := range []int{2, 3} {
		if got := forLayer(t, labels, n).Default; !got.Equal(unreadable) {
			t.Errorf("#%d's default = %+v", n, got)
		}
	}
	if got := fileAt(t, labels.AtTip(), "a.ts"); !got.Default.Equal(unreadable) || len(got.Runs) != 0 {
		t.Errorf("a.ts at the tip = %+v, want unknown: a layer above it could not be read", got)
	}
}

func TestLabelsHaveASize(t *testing.T) {
	_, labels := compose(t, threeLayers(), map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T", added("f.ts", "@@ -0,0 +1,3 @@\n+a\n+b\n+c")),
		{"h1", "h2"}: ahead("h1"),
		{"h2", "h3"}: ahead("h2"),
	})
	if labels.Size() <= 0 {
		t.Error("labels must be charged something in the cache")
	}
}
