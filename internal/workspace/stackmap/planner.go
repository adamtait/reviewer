// SPDX-License-Identifier: MIT

package stackmap

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Role is why the planner made a compare.
type Role int

const (
	// RoleOwn: a layer against its comparison point; its files are the layer's
	// own change, and its merge base is the layer base commit.
	RoleOwn Role = iota
	// RoleMovedBelow: an out-of-date layer's base commit against the head of the
	// layer below; its files are those that changed below since the layer was
	// built.
	RoleMovedBelow
	// RoleProbeTrunk: a merged layer's head against the trunk's tip, to see
	// whether its changes reached the trunk.
	RoleProbeTrunk
	// RoleProbeOpen: a merged layer's head against the bottom open layer's head,
	// to see whether that layer still carries it.
	RoleProbeOpen
	// RoleChain: one link of the replay through left-behind merged layers.
	RoleChain
	// RoleClosed: a layer closed without merging, against its own comparison
	// point, because an open layer above still carries it.
	RoleClosed
)

// PlannedCompare is a compare the planner made, and why.
type PlannedCompare struct {
	Compare
	Role Role
	// Layer is the layer the compare is about: the layer whose change it is, or
	// the merged layer a probe or chain link ends at.
	Layer int
}

// Snapshot is the stack at one moment.
type Snapshot struct {
	Number int
	Trunk  string
	// TrunkMergeBase is the bottom open layer's base commit, and Tip the top
	// open layer's head. Both are empty when no layer is open.
	TrunkMergeBase, Tip string
	Identity            string
	Layers              []Layer
	// Compares is every compare the planner made, in order, probes included.
	Compares []PlannedCompare
}

// Layer is one layer's state in a snapshot.
type Layer struct {
	Number       int
	Title, State string
	Draft        bool
	Merged       bool
	// LeftBehind is set on a merged layer whose changes did not reach the
	// trunk, so the open layer above still carries them; that layer has
	// NeedsRebase.
	LeftBehind, NeedsRebase bool
	// UpToDate: the layer contains its comparison point.
	UpToDate bool
	// Readable: GitHub answered for this layer and every layer below it.
	Readable bool
	Head     string
	// LayerBase is where the layer's own diff starts.
	LayerBase    string
	ChangedFiles int
	// MovedBelow lists the files that changed below an out-of-date layer since
	// it was built.
	MovedBelow []string

	below         int    // the layer whose head is the comparison point; 0 for the trunk
	unreadable    Reason // why the layer is not readable
	unreadableAt  int    // the lowest layer GitHub did not answer for
	movedBelowAll bool   // the moved-below list could not be read: every file counts
	truncated     bool   // its own compare reached GitHub's file limit
	probeFailed   bool   // a probe of the merged layer below could not be read
}

// errUnfinished is returned by Snapshot while compares are still needed.
var errUnfinished = errors.New("stackmap: the planner still needs compares")

// Planner decides which compares to make and builds the snapshot from their
// answers. Ask Next for the compares it needs, give it each answer, and repeat
// until Next returns none; then take the Snapshot.
type Planner struct {
	stack   Stack
	results map[Compare]CompareResult
}

// NewPlanner starts planning a stack.
func NewPlanner(s Stack) *Planner {
	return &Planner{stack: s, results: map[Compare]CompareResult{}}
}

// Give hands the planner the answer to a compare.
func (p *Planner) Give(c Compare, r CompareResult) { p.results[c] = r }

// Next returns the compares the planner needs and has not been given, in a
// fixed order. Empty means the snapshot is ready.
func (p *Planner) Next() []Compare {
	_, need := p.plan()
	return need
}

// Snapshot returns the snapshot, once Next is empty.
func (p *Planner) Snapshot() (Snapshot, error) {
	snap, need := p.plan()
	if len(need) > 0 {
		return Snapshot{}, errUnfinished
	}
	return snap, nil
}

// Results returns every answer the planner was given, for Compose.
func (p *Planner) Results() map[Compare]CompareResult {
	out := make(map[Compare]CompareResult, len(p.results))
	for c, r := range p.results {
		out[c] = r
	}
	return out
}

// Identity is a fingerprint of the stack's layers: its number, then each
// layer's number, state, base branch and head, in GitHub's order. The trunk's
// tip is left out, so a push to the trunk does not change it.
func Identity(s Stack) string {
	var b strings.Builder
	fmt.Fprintf(&b, "stack %d\n", s.Number)
	for _, l := range s.Layers {
		fmt.Fprintf(&b, "%d %s %s %s\n", l.Number, l.State, l.BaseRef, l.Head)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// plan walks the rules with the answers it has, and returns the snapshot as far
// as they settle it and the compares it still needs.
func (p *Planner) plan() (Snapshot, []Compare) {
	s := p.stack
	snap := Snapshot{Number: s.Number, Trunk: s.Trunk, Identity: Identity(s)}
	layers := make([]Layer, len(s.Layers))
	byHeadRef := map[string]int{}
	for i, l := range s.Layers {
		layers[i] = Layer{Number: l.Number, Title: l.Title, State: l.State, Draft: l.Draft,
			Merged: l.Merged, Head: l.Head}
		byHeadRef[l.HeadRef] = i
	}

	var need []Compare
	asked := map[Compare]bool{}
	ask := func(c Compare, role Role, layer int) (CompareResult, bool) {
		snap.Compares = append(snap.Compares, PlannedCompare{Compare: c, Role: role, Layer: layer})
		r, ok := p.results[c]
		if !ok && !asked[c] {
			asked[c] = true
			need = append(need, c)
		}
		return r, ok
	}
	// point returns layer i's comparison point and the layer it belongs to (0
	// for the trunk).
	point := func(i int) (string, int) {
		base := s.Layers[i].BaseRef
		if base != s.Trunk {
			if j, ok := byHeadRef[base]; ok && j != i {
				return s.Layers[j].Head, s.Layers[j].Number
			}
		}
		return s.TrunkTip, 0
	}

	bottom, top := -1, -1
	for i, l := range s.Layers {
		if l.open() {
			if bottom < 0 {
				bottom = i
			}
			top = i
		}
	}

	// Rules 1 and 2: each open layer, and any closed layer it still carries.
	var stopped bool
	var stopReason Reason
	var stopAt int
	for i, l := range s.Layers {
		if !l.open() {
			continue
		}
		L := &layers[i]
		if stopped {
			L.unreadable, L.unreadableAt = stopReason, stopAt
			continue
		}
		cp, below := point(i)
		L.below = below

		if j, ok := byHeadRef[l.BaseRef]; ok && s.Layers[j].closedUnmerged() {
			ccp, _ := point(j)
			if r, ok := ask(Compare{ccp, s.Layers[j].Head}, RoleClosed, s.Layers[j].Number); ok && !r.usable() {
				stopped, stopReason, stopAt = true, reasonOf(r), l.Number
				L.unreadable, L.unreadableAt = stopReason, stopAt
				continue
			}
		}

		r, ok := ask(Compare{cp, l.Head}, RoleOwn, l.Number)
		if !ok {
			continue
		}
		if !r.usable() {
			stopped, stopReason, stopAt = true, reasonOf(r), l.Number
			L.unreadable, L.unreadableAt = stopReason, stopAt
			continue
		}
		L.Readable = true
		L.LayerBase = r.MergeBase
		L.ChangedFiles = len(r.Files)
		L.truncated = r.Truncated
		switch {
		case below == 0:
			// Compared against the trunk: up to date whatever the trunk did since.
			L.UpToDate = true
		case r.contains() && r.MergeBase == cp:
			L.UpToDate = true
		default:
			if mr, ok := ask(Compare{r.MergeBase, cp}, RoleMovedBelow, l.Number); ok {
				if !mr.usable() || mr.Truncated {
					L.movedBelowAll = true
				} else {
					for _, f := range mr.Files {
						L.MovedBelow = append(L.MovedBelow, f.Path)
						if f.PreviousPath != "" {
							L.MovedBelow = append(L.MovedBelow, f.PreviousPath)
						}
					}
				}
			}
		}
	}

	// Rules 3 and 4: merged layers directly below the bottom open layer, and
	// the replay through those left behind.
	if bottom >= 0 && layers[bottom].Readable && s.Layers[bottom].BaseRef == s.Trunk {
		B := s.Layers[bottom]
		var leftBehind []int // newest first
		settled := true      // every probe asked so far has its answer
		for j := bottom - 1; j >= 0 && s.Layers[j].Merged; j-- {
			m := s.Layers[j]
			rt, ok := ask(Compare{m.Head, s.TrunkTip}, RoleProbeTrunk, m.Number)
			if !ok {
				settled = false
				break
			}
			if !rt.usable() {
				layers[bottom].probeFailed = true
				break
			}
			if rt.contains() {
				break // in the trunk: a merge-commit merge
			}
			ro, ok := ask(Compare{m.Head, B.Head}, RoleProbeOpen, m.Number)
			if !ok {
				settled = false
				break
			}
			if !ro.usable() {
				layers[bottom].probeFailed = true
				break
			}
			if !ro.contains() {
				break // rebased after a squash or rebase merge: in the trunk
			}
			layers[j].LeftBehind = true
			leftBehind = append(leftBehind, j)
		}
		// The chain starts at the oldest left-behind layer, which is known only
		// once every probe has its answer.
		if settled && len(leftBehind) > 0 && !layers[bottom].probeFailed {
			layers[bottom].NeedsRebase = true
			start := layers[bottom].LayerBase
			for k := len(leftBehind) - 1; k >= 0; k-- {
				m := s.Layers[leftBehind[k]]
				ask(Compare{start, m.Head}, RoleChain, m.Number)
				start = m.Head
			}
			ask(Compare{start, B.Head}, RoleChain, B.Number)
		}
	}

	if bottom >= 0 {
		snap.TrunkMergeBase = layers[bottom].LayerBase
		snap.Tip = s.Layers[top].Head
	}
	snap.Layers = layers
	return snap, need
}

func reasonOf(r CompareResult) Reason {
	if r.TooLarge {
		return ReasonTooLarge
	}
	return ReasonUnreadable
}
