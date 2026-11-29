// SPDX-License-Identifier: MIT

package stacks

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// Each recorded stack (tools/recordstack) is planned from its recorded
// compares through the converter, and checked three ways: the layer states and
// labels against labels.json, which a person checked once by hand; each open
// layer's files against GitHub's own file list for the pull request; and each
// open layer's base commit against the merge base of the compare GitHub's own
// diff uses (docs/designs/pr-stacks.md, Goals 2 and 3).
func TestRecordedStacks(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("testdata", "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no recorded stacks in testdata")
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := ReadFixture(dir)
			if err != nil {
				t.Fatal(err)
			}
			snap, results, err := f.Plan()
			if err != nil {
				t.Fatal(err)
			}

			got, err := EncodeLabels(snap, stackmap.Compose(snap, results))
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join(dir, FixtureLabels))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
				t.Errorf("states and labels differ from %s:\n%s", FixtureLabels, firstDifference(got, want))
			}

			for _, l := range snap.Layers {
				if l.State != "open" {
					continue
				}
				own, ok := ownCompare(snap, l.Number)
				if !ok {
					t.Errorf("#%d: open, and the planner made no compare of its own", l.Number)
					continue
				}
				r := results[own]
				if r.Failed || r.TooLarge {
					continue // GitHub did not answer; the state above records it
				}
				var github []struct {
					Filename string `json:"filename"`
					Status   string `json:"status"`
				}
				if err := readJSON(filepath.Join(dir, FixturePullFiles(l.Number)), &github); err != nil {
					t.Fatal(err)
				}
				var gotFiles, wantFiles []string
				for _, fp := range r.Files {
					gotFiles = append(gotFiles, fp.Status+" "+fp.Path)
				}
				for _, gf := range github {
					wantFiles = append(wantFiles, gf.Status+" "+gf.Filename)
				}
				sort.Strings(gotFiles)
				sort.Strings(wantFiles)
				if strings.Join(gotFiles, "\n") != strings.Join(wantFiles, "\n") {
					t.Errorf("#%d: files\n  planner %v\n  GitHub  %v", l.Number, gotFiles, wantFiles)
				}

				sp := stackPull(f, l.Number)
				diff, err := os.ReadFile(filepath.Join(dir, FixtureGitHubDiff(sp.Base.Ref, sp.Head.SHA)))
				if os.IsNotExist(err) {
					t.Logf("#%d: GitHub's own diff was not recorded", l.Number)
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				gd, err := DecodeCompare(diff)
				if err != nil {
					t.Fatal(err)
				}
				if l.LayerBase != gd.MergeBase {
					t.Errorf("#%d: layer base %s, GitHub's diff starts at %s", l.Number, l.LayerBase, gd.MergeBase)
				}
			}
		})
	}
}

func ownCompare(snap stackmap.Snapshot, layer int) (stackmap.Compare, bool) {
	for _, pc := range snap.Compares {
		if pc.Role == stackmap.RoleOwn && pc.Layer == layer {
			return pc.Compare, true
		}
	}
	return stackmap.Compare{}, false
}

func stackPull(f Fixture, number int) (out struct{ Base, Head struct{ Ref, SHA string } }) {
	for _, p := range f.Stack.PullRequests {
		if p.Number == number {
			out.Base.Ref, out.Head.SHA = p.Base.Ref, p.Head.SHA
		}
	}
	return out
}

// firstDifference shows the first line where two texts differ, with a little
// context, rather than both files whole.
func firstDifference(got, want []byte) string {
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}
		if i < len(w) {
			wl = w[i]
		}
		if gl != wl {
			return "line " + itoa(i+1) + ":\n  got  " + gl + "\n  want " + wl
		}
	}
	return "(trailing whitespace)"
}

func itoa(n int) string { return strconv.Itoa(n) }
