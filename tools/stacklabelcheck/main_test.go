// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// testRepo is a git repository the test builds: a trunk and three layers, each
// on the one below, editing one shared file over each other.
type testRepo struct {
	t   *testing.T
	dir string
	g   gitRepo
}

func newTestRepo(t *testing.T) *testRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	r := &testRepo{t: t, dir: dir, g: gitRepo(dir)}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.email", "test@example.invalid")
	r.git("config", "user.name", "Test")
	r.git("config", "commit.gpgsign", "false")
	return r
}

func (r *testRepo) git(args ...string) string {
	r.t.Helper()
	out, err := r.g.run(args...)
	if err != nil {
		r.t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// commit writes files and commits them, returning the commit.
func (r *testRepo) commit(message string, files map[string]string) string {
	r.t.Helper()
	for path, text := range files {
		full := filepath.Join(r.dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			r.t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", message)
	return r.git("rev-parse", "HEAD")
}

// compare answers a compare as GitHub does: from the merge base, with each
// file's patch (its hunks, without git's header lines).
func (r *testRepo) compare(c stackmap.Compare) stackmap.CompareResult {
	r.t.Helper()
	mb := r.git("merge-base", c.Base, c.Head)
	out := stackmap.CompareResult{Status: "ahead", MergeBase: mb}
	if mb != c.Base {
		out.Status = "diverged"
	}
	for _, line := range strings.Split(r.git("diff", "--name-status", mb, c.Head), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		status := map[byte]string{'A': "added", 'M': "modified", 'D': "removed"}[fields[0][0]]
		patch := r.git("diff", "--no-color", "-U3", mb, c.Head, "--", fields[1])
		if at := strings.Index(patch, "@@"); at >= 0 {
			patch = patch[at:]
		}
		out.Files = append(out.Files, stackmap.FilePatch{Path: fields[1], Status: status, Patch: patch})
	}
	return out
}

// plan runs the planner, answering each compare from the repository.
func (r *testRepo) plan(stack stackmap.Stack) (stackmap.Snapshot, map[stackmap.Compare]stackmap.CompareResult) {
	r.t.Helper()
	p := stackmap.NewPlanner(stack)
	for need := p.Next(); len(need) > 0; need = p.Next() {
		for _, c := range need {
			p.Give(c, r.compare(c))
		}
	}
	snap, err := p.Snapshot()
	if err != nil {
		r.t.Fatal(err)
	}
	return snap, p.Results()
}

const shared = "a\n}\nb\n}\nc\n}\nd\n"

// threeLayers builds main, then #1 adding shared.ts, #2 editing it, and #3
// editing it again with a repeated line, each on the one below.
func threeLayers(t *testing.T) (*testRepo, stackmap.Stack) {
	r := newTestRepo(t)
	trunk := r.commit("trunk", map[string]string{"README.md": "readme\n"})
	r.git("checkout", "-q", "-b", "l1")
	h1 := r.commit("one", map[string]string{"shared.ts": shared})
	r.git("checkout", "-q", "-b", "l2")
	h2 := r.commit("two", map[string]string{"shared.ts": "a\n}\nB2\n}\nc\n}\nd\n", "two.ts": "two\n"})
	r.git("checkout", "-q", "-b", "l3")
	r.commit("three, first", map[string]string{"shared.ts": "a\n}\nB2\n}\nX3\n}\n}\nc\n}\nd\n"})
	h3 := r.commit("three, second", map[string]string{"shared.ts": "a\n}\nB2\n}\nX3\n}\n}\nc\nY3\n}\nd\n"})
	return r, stackmap.Stack{Number: 1, Trunk: "main", TrunkTip: trunk, Layers: []stackmap.StackLayer{
		{Number: 1, State: "open", BaseRef: "main", HeadRef: "l1", Head: h1},
		{Number: 2, State: "open", BaseRef: "l1", HeadRef: "l2", Head: h2},
		{Number: 3, State: "open", BaseRef: "l2", HeadRef: "l3", Head: h3},
	}}
}

func TestComposedLabelsAgreeWithBlame(t *testing.T) {
	r, stack := threeLayers(t)
	snap, results := r.plan(stack)
	for name, run := range map[string]func() (report, error){
		"commits": func() (report, error) { return check(r.g, snap, results, nil, stack.TrunkTip) },
		"layers":  func() (report, error) { return checkLayers(r.g, snap, results) },
	} {
		got, err := run()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.total.wrong != 0 || got.total.unmapped != 0 || got.total.lines() == 0 {
			t.Errorf("%s: %s %v", name, got.total, got.wrong)
		}
		// Each layer's view, and the tip.
		if len(got.views) != 4 {
			t.Errorf("%s: %d views, want 4", name, len(got.views))
		}
	}
}

// A label that should read otherwise is caught: told that layer 3's commits
// came from an older version of layer 2, the checker must count layer 3's own
// labels for them as wrong.
func TestAWrongLabelIsCaught(t *testing.T) {
	r, stack := threeLayers(t)
	snap, results := r.plan(stack)
	got, err := check(r.g, snap, results, map[int]string{3: stack.Layers[2].Head}, stack.TrunkTip)
	if err != nil {
		t.Fatal(err)
	}
	if got.total.wrong == 0 || len(got.wrong) == 0 || !strings.Contains(got.wrong[0], "inherited") {
		t.Errorf("wrong labels went unnoticed: %s %v", got.total, got.wrong)
	}
}

func TestTheLayersOracleWantsEveryLayerUpToDate(t *testing.T) {
	r, stack := threeLayers(t)
	snap, results := r.plan(stack)
	snap.Layers[1].UpToDate = false
	if _, err := checkLayers(r.g, snap, results); err == nil {
		t.Error("want a refusal for a layer that is not up to date")
	}
}

func TestParseInherited(t *testing.T) {
	got, err := parseInherited("26=abc,30=def")
	if err != nil || got[26] != "abc" || got[30] != "def" {
		t.Errorf("got %v, %v", got, err)
	}
	for _, bad := range []string{"26", "x=abc", "26="} {
		if _, err := parseInherited(bad); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

// otherBlame is the test repository with blame crediting one layer's commits
// to another's, as blame over several commits can for a line that repeats.
type otherBlame struct {
	gitRepo
	from map[string]bool
	to   string
}

func (o otherBlame) blame(base, head, path string) ([]blamed, error) {
	lines, err := o.gitRepo.blame(base, head, path)
	for i := range lines {
		if o.from[lines[i].commit] {
			lines[i].commit = o.to
		}
	}
	return lines, err
}

// A disagreement on a line whose text repeats in the file is reported as
// repeated, not wrong (decision D7); one on a unique line is wrong.
func TestARepeatedLineIsNotCountedWrong(t *testing.T) {
	r, stack := threeLayers(t)
	snap, results := r.plan(stack)
	three, err := r.g.revList(stack.Layers[1].Head, stack.Layers[2].Head)
	if err != nil {
		t.Fatal(err)
	}
	from := map[string]bool{}
	for _, c := range three {
		from[c] = true
	}
	got, err := check(otherBlame{r.g, from, stack.Layers[1].Head}, snap, results, nil, stack.TrunkTip)
	if err != nil {
		t.Fatal(err)
	}
	// #3 adds "X3", "Y3" (unique) and a "}" (repeated) to shared.ts.
	if got.total.repeated == 0 || got.total.wrong == 0 {
		t.Errorf("want both repeated and wrong lines: %s %v", got.total, got.wrong)
	}
	for _, w := range got.wrong {
		if !strings.Contains(w, "shared.ts") {
			t.Errorf("unexpected wrong line: %s", w)
		}
	}
}
