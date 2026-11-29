// SPDX-License-Identifier: MIT

// Command stacklabelcheck is experiment E4 of docs/designs/pr-stacks.md: it
// checks the layer labels the workspace composes from GitHub's patches against
// git blame on a local clone, line by line.
//
// Given a recorded stack (tools/recordstack) and a clone holding its commits,
// it plans the stack and composes its labels from the recorded responses, as
// the service does. Then, for each open layer's view and for the tip, it blames
// every labelled file from the trunk merge base to that head and works out
// which layer each blamed commit belongs to:
//
//   - a boundary line (the commit is at or below the trunk merge base): trunk;
//   - a commit in a left-behind merged layer M's chain link: "already merged #M";
//   - a commit in a closed layer's compare: "unknown, closed without merging";
//   - a commit in an open layer K's own compare: layer K, except a commit an
//     out-of-date layer inherited from an older version of the layer below
//     (given with -inherited), which must read "unknown".
//
// A label is right if it is that, wrong if it names something else, and
// "unknown" is counted apart. A line that disagrees and whose text appears
// more than once in its file is counted as "repeated", not wrong: which copy
// of a repeated line is "the same" line is a diff's matching, and the labels
// follow the layer's whole diff, as Goal 3 says (decision D7). It prints right, wrong and unknown per view and
// per stack, lists the first wrong lines, and exits 1 if any line is wrong.
//
// With -oracle layers, for a stack whose layers are all open and up to date,
// it blames a history built with one commit per layer instead (each layer's
// tree, parented on the layer below's): the layer granularity the labels
// claim. Blame over the real commits can match up a repeated line ("}", a
// blank line) differently from the diff of the layer's whole change, which is
// the diff GitHub shows and the composer replays; the two oracles together
// tell that ambiguity apart from a composition error.
//
//	go run ./tools/stacklabelcheck -fixture internal/workspace/stacks/testdata/adamtait-reviewer-sandbox-27 \
//	    -clone /tmp/sandbox -inherited 26=a59f31acd88ac47e0c6b88b85fbc5340aa3bd2a2
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/stacks"
)

func main() {
	fixture := flag.String("fixture", "", "a recorded stack's directory")
	clone := flag.String("clone", "", "a local clone holding the stack's commits")
	inherited := flag.String("inherited", "", "LAYER=SHA,...: for an out-of-date layer, the old head of the layer below it was built on")
	oracle := flag.String("oracle", "commits", "commits: blame the real history; layers: blame one commit per layer")
	flag.Parse()
	if *fixture == "" || *clone == "" {
		fmt.Fprintln(os.Stderr, "usage: stacklabelcheck -fixture DIR -clone DIR [-inherited LAYER=SHA,...]")
		os.Exit(2)
	}
	old, err := parseInherited(*inherited)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stacklabelcheck:", err)
		os.Exit(2)
	}
	f, err := stacks.ReadFixture(*fixture)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stacklabelcheck:", err)
		os.Exit(2)
	}
	snap, results, err := f.Plan()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stacklabelcheck:", err)
		os.Exit(2)
	}
	var report report
	switch *oracle {
	case "commits":
		report, err = check(gitRepo(*clone), snap, results, old, f.TrunkTip)
	case "layers":
		report, err = checkLayers(gitRepo(*clone), snap, results)
	default:
		err = fmt.Errorf("-oracle %q: want commits or layers", *oracle)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stacklabelcheck:", err)
		os.Exit(2)
	}
	report.print(os.Stdout, fmt.Sprintf("stack %d", snap.Number))
	if report.total.wrong > 0 {
		os.Exit(1)
	}
}

func parseInherited(s string) (map[int]string, error) {
	out := map[int]string{}
	if s == "" {
		return out, nil
	}
	for _, part := range strings.Split(s, ",") {
		layer, sha, ok := strings.Cut(part, "=")
		n, err := strconv.Atoi(layer)
		if !ok || err != nil || sha == "" {
			return nil, fmt.Errorf("-inherited: %q is not LAYER=SHA", part)
		}
		out[n] = sha
	}
	return out, nil
}

// git runs git in a clone. It is the one way this command reads a repository.
type gitRepo string

func (g gitRepo) run(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", string(g)}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// revList is the commits in head and not in base.
func (g gitRepo) revList(base, head string) ([]string, error) {
	out, err := g.run("rev-list", base+".."+head)
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

// blamed is one line's commit, and whether it is a boundary: at or below the
// range's start.
type blamed struct {
	commit   string
	boundary bool
}

// blame returns each line's commit, from line 1, blaming from base to head.
func (g gitRepo) blame(base, head, path string) ([]blamed, error) {
	out, err := g.run("blame", "--porcelain", base+".."+head, "--", path)
	if err != nil {
		return nil, err
	}
	boundary := map[string]bool{}
	var lines []blamed
	var current string
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "\t"):
			lines = append(lines, blamed{commit: current})
		case line == "boundary":
			boundary[current] = true
		default:
			if fields := strings.Fields(line); len(fields) >= 3 && len(fields[0]) == 40 && isHex(fields[0]) {
				current = fields[0]
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for i := range lines {
		lines[i].boundary = boundary[lines[i].commit]
	}
	return lines, nil
}

func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// mergeBase is the best common ancestor of two commits.
func (g gitRepo) mergeBase(a, b string) (string, error) {
	out, err := g.run("merge-base", a, b)
	return strings.TrimSpace(string(out)), err
}

// show is a file's text at a commit.
func (g gitRepo) show(head, path string) (string, error) {
	out, err := g.run("show", head+":"+path)
	return string(out), err
}

// commitTree makes a commit of head's tree on parent, unreferenced.
func (g gitRepo) commitTree(head, parent, message string) (string, error) {
	out, err := g.run("commit-tree", head+"^{tree}", "-p", parent, "-m", message)
	return strings.TrimSpace(string(out)), err
}

// repo is what check needs of a clone, so the test can stand one in.
type repo interface {
	revList(base, head string) ([]string, error)
	blame(base, head, path string) ([]blamed, error)
	mergeBase(a, b string) (string, error)
	commitTree(head, parent, message string) (string, error)
	show(head, path string) (string, error)
}

// expect is what a commit's lines should read.
type expect struct {
	label     stackmap.Label
	inherited bool // must read unknown
	closed    bool // any unknown is right
}

type counts struct{ right, wrong, repeated, unknown, unmapped int }

func (c *counts) add(o counts) {
	c.right += o.right
	c.wrong += o.wrong
	c.repeated += o.repeated
	c.unknown += o.unknown
	c.unmapped += o.unmapped
}

func (c counts) lines() int { return c.right + c.wrong + c.repeated + c.unknown + c.unmapped }

type viewReport struct {
	name   string
	counts counts
}

type report struct {
	views []viewReport
	total counts
	wrong []string
}

func (r report) print(w io.Writer, title string) {
	fmt.Fprintf(w, "%s\n", title)
	for _, v := range r.views {
		fmt.Fprintf(w, "  %-12s %s\n", v.name, v.counts)
	}
	fmt.Fprintf(w, "  %-12s %s\n", "all", r.total)
	for _, line := range r.wrong {
		fmt.Fprintf(w, "  wrong: %s\n", line)
	}
}

func (c counts) String() string {
	pct := 0.0
	if n := c.lines(); n > 0 {
		pct = 100 * float64(c.unknown) / float64(n)
	}
	return fmt.Sprintf("lines %6d  right %6d  wrong %4d  repeated %4d  unknown %5d (%.2f%%)  unmapped %d",
		c.lines(), c.right, c.wrong, c.repeated, c.unknown, pct, c.unmapped)
}

// maxWrongShown bounds the wrong lines listed.
const maxWrongShown = 30

// check composes the labels and compares them with blame.
func check(g repo, snap stackmap.Snapshot, results map[stackmap.Compare]stackmap.CompareResult, inherited map[int]string, trunkTip string) (report, error) {
	if snap.Tip == "" {
		return report{}, nil // no open layer: nothing is labelled
	}
	byCommit, err := mapCommits(g, snap, inherited)
	if err != nil {
		return report{}, err
	}
	// Blame from where the stack left the trunk. That is below the snapshot's
	// trunk merge base when a closed layer sits under the bottom open one.
	from, err := g.mergeBase(trunkTip, snap.Tip)
	if err != nil {
		return report{}, err
	}
	heads := map[string]string{}
	for _, l := range snap.Layers {
		heads[l.Head] = l.Head
	}
	return compare(g, snap, results, from, heads, byCommit)
}

// checkLayers blames a history with one commit per layer.
func checkLayers(g repo, snap stackmap.Snapshot, results map[stackmap.Compare]stackmap.CompareResult) (report, error) {
	if snap.Tip == "" {
		return report{}, nil
	}
	for _, l := range snap.Layers {
		if l.State != "open" || !l.UpToDate || !l.Readable {
			return report{}, fmt.Errorf("-oracle layers needs every layer open, up to date and readable; #%d is not", l.Number)
		}
	}
	byCommit := map[string]expect{}
	heads := map[string]string{}
	parent := snap.TrunkMergeBase
	for _, l := range snap.Layers {
		synthetic, err := g.commitTree(l.Head, parent, "layer #"+strconv.Itoa(l.Number))
		if err != nil {
			return report{}, err
		}
		byCommit[synthetic] = expect{label: stackmap.LabelLayer(l.Number)}
		heads[l.Head] = synthetic
		parent = synthetic
	}
	return compare(g, snap, results, snap.TrunkMergeBase, heads, byCommit)
}

// compare blames each view's files from base to the view's head (as heads
// maps it) and compares every line with its label.
func compare(g repo, snap stackmap.Snapshot, results map[stackmap.Compare]stackmap.CompareResult,
	base string, heads map[string]string, byCommit map[string]expect) (report, error) {
	labels := stackmap.Compose(snap, results)

	var out report
	view := func(name, head string, ll stackmap.LayerLabels) error {
		var c counts
		for _, path := range ll.Paths() {
			lines, err := g.blame(base, heads[head], path)
			if err != nil {
				return fmt.Errorf("%s %s: %w", name, path, err)
			}
			fl := ll.Files[path]
			var text []string // the file at the view's head, read only if a line disagrees
			repeats := func(n int) bool {
				if text == nil {
					raw, err := g.show(heads[head], path)
					if err != nil {
						return false
					}
					text = strings.Split(raw, "\n")
				}
				if n >= len(text) {
					return false
				}
				seen := 0
				for _, t := range text {
					if t == text[n] {
						seen++
					}
				}
				return seen > 1
			}
			for i, b := range lines {
				got := fl.At(i + 1)
				var want expect
				switch e, ok := byCommit[b.commit]; {
				case b.boundary:
					want = expect{label: stackmap.LabelTrunk()}
				case ok:
					want = e
				default:
					c.unmapped++
					continue
				}
				switch {
				case got.Kind == stackmap.KindUnknown:
					if want.closed {
						c.right++
					} else {
						c.unknown++
					}
				case !want.inherited && !want.closed && !got.Equal(want.label) && repeats(i):
					c.repeated++
				case want.inherited || want.closed || !got.Equal(want.label):
					c.wrong++
					if len(out.wrong) < maxWrongShown {
						out.wrong = append(out.wrong, fmt.Sprintf("%s %s:%d blamed %.7s reads %s, want %s",
							name, path, i+1, b.commit, stacks.LabelString(got), describe(want)))
					}
				default:
					c.right++
				}
			}
		}
		out.views = append(out.views, viewReport{name, c})
		out.total.add(c)
		return nil
	}
	for _, l := range snap.Layers {
		ll, ok := labels.ForLayer(l.Number)
		if !ok || l.State != "open" {
			continue
		}
		if err := view("#"+strconv.Itoa(l.Number), l.Head, ll); err != nil {
			return report{}, err
		}
	}
	if err := view("tip", snap.Tip, labels.AtTip()); err != nil {
		return report{}, err
	}
	return out, nil
}

func describe(e expect) string {
	switch {
	case e.inherited:
		return "unknown (inherited from an older version of the layer below)"
	case e.closed:
		return "unknown (closed without merging)"
	}
	return stacks.LabelString(e.label)
}

// mapCommits says, for every commit in the snapshot's compares, which layer it
// belongs to. A merged layer's chain link and a closed layer's compare take
// precedence over an open layer's own compare, which for a layer that needs a
// rebase starts at the trunk and so also holds the merged layers' commits.
func mapCommits(g repo, snap stackmap.Snapshot, inherited map[int]string) (map[string]expect, error) {
	merged := map[int]bool{}
	for _, l := range snap.Layers {
		merged[l.Number] = l.Merged
	}
	out := map[string]expect{}
	set := func(c stackmap.Compare, e expect, overwrite bool) error {
		commits, err := g.revList(c.Base, c.Head)
		if err != nil {
			return err
		}
		for _, sha := range commits {
			if _, held := out[sha]; held && !overwrite {
				continue
			}
			out[sha] = e
		}
		return nil
	}
	// Precedence by order: chain links and closed layers first, then own
	// compares, which do not overwrite them.
	for _, pc := range snap.Compares {
		switch pc.Role {
		case stackmap.RoleChain:
			if merged[pc.Layer] {
				if err := set(pc.Compare, expect{label: stackmap.LabelAlreadyMerged(pc.Layer)}, true); err != nil {
					return nil, err
				}
			}
		case stackmap.RoleClosed:
			if err := set(pc.Compare, expect{closed: true}, true); err != nil {
				return nil, err
			}
		}
	}
	for _, pc := range snap.Compares {
		switch pc.Role {
		case stackmap.RoleOwn:
			if err := set(pc.Compare, expect{label: stackmap.LabelLayer(pc.Layer)}, false); err != nil {
				return nil, err
			}
		case stackmap.RoleChain:
			if !merged[pc.Layer] {
				if err := set(pc.Compare, expect{label: stackmap.LabelLayer(pc.Layer)}, false); err != nil {
					return nil, err
				}
			}
		}
	}
	// Commits an out-of-date layer holds from an older version of the layer
	// below: in its own range and reachable from that older head.
	layers := make([]int, 0, len(inherited))
	for n := range inherited {
		layers = append(layers, n)
	}
	sort.Ints(layers)
	for _, n := range layers {
		var own stackmap.Compare
		found := false
		for _, pc := range snap.Compares {
			if pc.Role == stackmap.RoleOwn && pc.Layer == n {
				own, found = pc.Compare, true
			}
		}
		if !found {
			return nil, fmt.Errorf("-inherited names #%d, which has no compare of its own", n)
		}
		fromOld, err := g.revList(own.Base, inherited[n])
		if err != nil {
			return nil, err
		}
		for _, sha := range fromOld {
			if e, ok := out[sha]; ok && e.label.Equal(stackmap.LabelLayer(n)) {
				out[sha] = expect{label: e.label, inherited: true}
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no commit belongs to any layer: is the clone missing the stack's commits?")
	}
	return out, nil
}
