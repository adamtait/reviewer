// SPDX-License-Identifier: MIT

package stackmap

import (
	"reflect"
	"testing"
)

// github answers compares from a table, as GitHub would, and counts the asks.
type github struct {
	answers map[Compare]CompareResult
	asked   []Compare
}

func (g *github) run(t *testing.T, p *Planner) Snapshot {
	t.Helper()
	for round := 0; ; round++ {
		need := p.Next()
		if len(need) == 0 {
			break
		}
		if round > 20 {
			t.Fatal("the planner never finished")
		}
		for _, c := range need {
			g.asked = append(g.asked, c)
			r, ok := g.answers[c]
			if !ok {
				t.Fatalf("the planner asked for a compare the test did not expect: %+v", c)
			}
			p.Give(c, r)
		}
	}
	snap, err := p.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func ahead(mergeBase string, files ...FilePatch) CompareResult {
	return CompareResult{Status: "ahead", AheadBy: 1, MergeBase: mergeBase, Files: files}
}

func diverged(mergeBase string, files ...FilePatch) CompareResult {
	return CompareResult{Status: "diverged", AheadBy: 1, BehindBy: 1, MergeBase: mergeBase, Files: files}
}

func layer(number int, state, base, head string) StackLayer {
	return StackLayer{Number: number, State: state, BaseRef: base, HeadRef: "b" + head, Head: head}
}

func merged(number int, base, head string) StackLayer {
	l := layer(number, "closed", base, head)
	l.Merged = true
	return l
}

func layerOf(t *testing.T, s Snapshot, number int) Layer {
	t.Helper()
	for _, l := range s.Layers {
		if l.Number == number {
			return l
		}
	}
	t.Fatalf("no layer #%d", number)
	return Layer{}
}

// Three open layers, each built on the one below.
func TestAnUpToDateStack(t *testing.T) {
	s := Stack{Number: 13, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"), layer(3, "open", "bh2", "h3"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "h1"}:  diverged("t0", FilePatch{Path: "a.ts", Status: "added"}),
		{"h1", "h2"}: ahead("h1"),
		{"h2", "h3"}: ahead("h2"),
	}}
	snap := g.run(t, NewPlanner(s))

	if len(g.asked) != 3 {
		t.Errorf("asked %d compares, want one per layer", len(g.asked))
	}
	for _, n := range []int{1, 2, 3} {
		if l := layerOf(t, snap, n); !l.UpToDate || !l.Readable {
			t.Errorf("#%d = %+v, want up to date and readable", n, l)
		}
	}
	if l := layerOf(t, snap, 1); l.LayerBase != "t0" || l.ChangedFiles != 1 {
		t.Errorf("#1's base = %q (want t0, the merge base with the trunk), files %d", l.LayerBase, l.ChangedFiles)
	}
	if snap.TrunkMergeBase != "t0" || snap.Tip != "h3" {
		t.Errorf("trunk merge base %q, tip %q", snap.TrunkMergeBase, snap.Tip)
	}
}

// The layer below moved on (sandbox §2, §8): one more compare lists what moved.
func TestAnOutOfDateLayer(t *testing.T) {
	s := Stack{Number: 27, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(25, "open", "main", "e1new"), layer(26, "open", "be1new", "e2"),
	}}
	// #26's moved-below compare (its base commit T against #25's head) is the
	// same pair as #25's own compare: its files are what #25 changed since.
	g := &github{answers: map[Compare]CompareResult{
		{"T", "e1new"}:  ahead("T", FilePatch{Path: "e1.ts", Status: "added"}),
		{"e1new", "e2"}: diverged("T", FilePatch{Path: "e1.ts", Status: "added"}, FilePatch{Path: "e2.ts", Status: "added"}),
	}}
	snap := g.run(t, NewPlanner(s))

	l := layerOf(t, snap, 26)
	if l.UpToDate || !l.Readable || l.LayerBase != "T" {
		t.Errorf("#26 = %+v, want out of date, readable, based on T", l)
	}
	if !reflect.DeepEqual(l.MovedBelow, []string{"e1.ts"}) {
		t.Errorf("moved below = %v", l.MovedBelow)
	}
}

// GitHub did not answer for a layer: it and every layer above are unreadable,
// and the snapshot says which layer it was.
func TestAFailedCompareMakesTheLayersAboveUnreadable(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"), layer(3, "open", "bh2", "h3"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "h1"}:  ahead("T"),
		{"h1", "h2"}: {Failed: true},
		{"h2", "h3"}: ahead("h2"),
	}}
	snap := g.run(t, NewPlanner(s))
	if !layerOf(t, snap, 1).Readable {
		t.Error("#1 should be readable")
	}
	for _, n := range []int{2, 3} {
		l := layerOf(t, snap, n)
		if l.Readable || l.unreadable != ReasonUnreadable || l.unreadableAt != 2 {
			t.Errorf("#%d = %+v, want unreadable from #2", n, l)
		}
	}
}

func TestATooLargeCompareSaysSo(t *testing.T) {
	s := Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{layer(1, "open", "main", "h1")}}
	g := &github{answers: map[Compare]CompareResult{{"T", "h1"}: {TooLarge: true}}}
	if l := layerOf(t, g.run(t, NewPlanner(s)), 1); l.Readable || l.unreadable != ReasonTooLarge {
		t.Errorf("#1 = %+v, want unreadable as too large", l)
	}
}

// Sandbox §9: merged with a merge commit, the merged head is in the trunk.
func TestAMergeCommitMergeIsInTheTrunk(t *testing.T) {
	s := Stack{Number: 30, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(28, "main", "f1"), layer(29, "open", "main", "f2"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "f2"}: ahead("T"),
		{"f1", "T"}: ahead("f1"),
	}}
	snap := g.run(t, NewPlanner(s))
	if layerOf(t, snap, 28).LeftBehind || layerOf(t, snap, 29).NeedsRebase {
		t.Error("a merge-commit merge is not left behind")
	}
	if len(g.asked) != 2 {
		t.Errorf("asked %v, want the layer's compare and one probe", g.asked)
	}
}

// Sandbox stack 13: squash-merged, and the layer above rebased. The merged head
// is in neither the trunk nor the layer above.
func TestASquashMergeFollowedByARebaseIsInTheTrunk(t *testing.T) {
	s := Stack{Number: 13, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(10, "main", "a1"), layer(11, "open", "main", "a2"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "a2"}:  ahead("T"),
		{"a1", "T"}:  diverged("x"),
		{"a1", "a2"}: diverged("x"),
	}}
	snap := g.run(t, NewPlanner(s))
	if layerOf(t, snap, 10).LeftBehind || layerOf(t, snap, 11).NeedsRebase {
		t.Error("a cascaded squash merge is not left behind")
	}
}

// Sandbox §6: the rebase failed, so the layer above still carries the merged
// head the trunk does not have.
func TestALeftBehindLayerIsReplayedAsAChain(t *testing.T) {
	s := Stack{Number: 16, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(14, "main", "b1"), layer(15, "open", "main", "b2"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "b2"}:  diverged("t0"),
		{"b1", "T"}:  diverged("t0"),
		{"b1", "b2"}: ahead("b1"),
		{"t0", "b1"}: ahead("t0"),
	}}
	snap := g.run(t, NewPlanner(s))
	if !layerOf(t, snap, 14).LeftBehind || !layerOf(t, snap, 15).NeedsRebase {
		t.Fatal("want #14 left behind and #15 needing a rebase")
	}
	var chain []Compare
	for _, pc := range snap.Compares {
		if pc.Role == RoleChain {
			chain = append(chain, pc.Compare)
		}
	}
	if want := []Compare{{"t0", "b1"}, {"b1", "b2"}}; !reflect.DeepEqual(chain, want) {
		t.Errorf("chain = %v, want %v", chain, want)
	}
}

// Merging a middle layer merges every layer below it, so two can be left
// behind together.
func TestTwoLayersLeftBehindTogether(t *testing.T) {
	s := Stack{Number: 2, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(1, "main", "m1"), merged(2, "bm1", "m2"), layer(3, "open", "main", "h3"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "h3"}:  diverged("t0"),
		{"m2", "T"}:  diverged("t0"),
		{"m2", "h3"}: ahead("m2"),
		{"m1", "T"}:  diverged("t0"),
		{"m1", "h3"}: ahead("m1"),
		{"t0", "m1"}: ahead("t0"),
		{"m1", "m2"}: ahead("m1"),
	}}
	snap := g.run(t, NewPlanner(s))
	var chain []Compare
	for _, pc := range snap.Compares {
		if pc.Role == RoleChain {
			chain = append(chain, pc.Compare)
		}
	}
	if want := []Compare{{"t0", "m1"}, {"m1", "m2"}, {"m2", "h3"}}; !reflect.DeepEqual(chain, want) {
		t.Errorf("chain = %v, want %v", chain, want)
	}
}

// A layer closed without merging, which the open layer above still carries,
// is compared too, so its lines can be marked.
func TestAClosedLayerBelowAnOpenOneIsCompared(t *testing.T) {
	s := Stack{Number: 3, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "closed", "main", "c1"), layer(2, "open", "bc1", "h2"),
	}}
	g := &github{answers: map[Compare]CompareResult{
		{"T", "c1"}:  ahead("T"),
		{"c1", "h2"}: ahead("c1"),
	}}
	snap := g.run(t, NewPlanner(s))
	var roles []Role
	for _, pc := range snap.Compares {
		roles = append(roles, pc.Role)
	}
	if !reflect.DeepEqual(roles, []Role{RoleClosed, RoleOwn}) {
		t.Errorf("roles = %v", roles)
	}
	if !layerOf(t, snap, 2).UpToDate {
		t.Error("#2 contains the closed layer's head, so it is up to date with it")
	}
}

func TestAStackWithNoOpenLayer(t *testing.T) {
	s := Stack{Number: 3, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		merged(1, "main", "h1"), merged(2, "main", "h2"),
	}}
	g := &github{answers: map[Compare]CompareResult{}}
	snap := g.run(t, NewPlanner(s))
	if snap.Tip != "" || snap.TrunkMergeBase != "" || len(g.asked) != 0 {
		t.Errorf("tip %q, trunk merge base %q, asked %v", snap.Tip, snap.TrunkMergeBase, g.asked)
	}
	if len(snap.Layers) != 2 {
		t.Error("merged layers still belong in the strip")
	}
}

func TestSnapshotWaitsForEveryCompare(t *testing.T) {
	p := NewPlanner(Stack{Number: 1, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{layer(1, "open", "main", "h1")}})
	if _, err := p.Snapshot(); err == nil {
		t.Error("want an error before the planner has its compares")
	}
}

func TestIdentity(t *testing.T) {
	base := Stack{Number: 13, Trunk: "main", TrunkTip: "T", Layers: []StackLayer{
		layer(1, "open", "main", "h1"), layer(2, "open", "bh1", "h2"),
	}}
	id := Identity(base)
	if len(id) != 64 {
		t.Errorf("identity %q is not a hex SHA-256", id)
	}

	moved := base
	moved.TrunkTip = "T2"
	if Identity(moved) != id {
		t.Error("a push to the trunk must not change the identity")
	}
	for name, change := range map[string]func(*Stack){
		"a head":     func(s *Stack) { s.Layers[1].Head = "h2b" },
		"a state":    func(s *Stack) { s.Layers[0].State = "closed" },
		"a base ref": func(s *Stack) { s.Layers[1].BaseRef = "main" },
	} {
		s := base
		s.Layers = append([]StackLayer(nil), base.Layers...)
		change(&s)
		if Identity(s) == id {
			t.Errorf("changing %s did not change the identity", name)
		}
	}
}
