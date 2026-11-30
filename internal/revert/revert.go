// SPDX-License-Identifier: MIT

// Package revert says whether one change undid another, by what the two
// patches contain rather than what their titles say.
//
// A title is a claim. "Revert #34" can name the wrong pull request, a revert
// can be written by hand under any title, and a revert can undo only part of
// what it names. The title rules in `reviewer outcomes` stay, as hints that
// choose which earlier change to compare; this package decides.
//
// It is pure: it reads the patches GitHub lists for each change and nothing
// else.
package revert

import (
	"strings"

	"github.com/adamtait/reviewer/internal/ghclient"
)

// Result is what a comparison found.
type Result int

const (
	// Unknown: the later change undoes none of the earlier one that could be
	// seen, or a patch needed to tell is missing.
	Unknown Result = iota
	// Reverted: the later change undoes every file of the earlier one.
	Reverted
	// Partial: the later change undoes some of the earlier one, not all.
	Partial
)

func (r Result) String() string {
	switch r {
	case Reverted:
		return "reverted"
	case Partial:
		return "partial"
	}
	return "unknown"
}

// Match compares an earlier change with a later one.
//
// A file of the earlier change is reverted when the later change's added lines
// in it are the earlier change's removed lines, and its removed lines are the
// earlier change's added lines, compared as multisets of line content:
// patches made against different bases number their lines differently, and a
// revert merged after other changes still has the same lines. Lines that are
// empty or only whitespace are ignored, as a formatter may have touched them.
// Renames are followed at both ends: a file the earlier change renamed from A
// to B is undone by a later rename from B back to A.
//
// A file is partly reverted when everything the later change did in it was to
// undo part of the earlier change. A later change that undoes some lines of a
// file and also writes new ones there has modified it, not reverted it. The
// later change may change files the earlier one did not, as a revert that
// fixes something else in the same pull request does; those do not count
// against it.
//
// A missing patch gives Unknown: GitHub leaves the patch out of a diff too
// large to send, and of a binary file, and then the content cannot be compared.
func Match(earlier, later []ghclient.ChangedFile) Result {
	if len(earlier) == 0 {
		return Unknown
	}
	byPath := map[string]ghclient.ChangedFile{}
	for _, f := range later {
		byPath[f.Filename] = f
		if f.PreviousFilename != "" {
			byPath[f.PreviousFilename] = f
		}
	}

	full, some := 0, 0
	for _, e := range earlier {
		if missingPatch(e) {
			return Unknown
		}
		l, ok := counterpart(e, byPath)
		if !ok {
			continue
		}
		if missingPatch(l) {
			return Unknown
		}
		switch fileMatch(e, l) {
		case Reverted:
			full++
		case Partial:
			some++
		}
	}
	switch {
	case full == len(earlier):
		return Reverted
	case full+some > 0:
		return Partial
	}
	return Unknown
}

// counterpart is the later change's version of a file the earlier change
// touched. For a rename, the later change must touch the new name; a revert of
// a rename renames it back, which lists the old name as its new one.
func counterpart(e ghclient.ChangedFile, later map[string]ghclient.ChangedFile) (ghclient.ChangedFile, bool) {
	l, ok := later[e.Filename]
	if !ok {
		return l, false
	}
	if e.PreviousFilename != "" && e.PreviousFilename != e.Filename {
		// The earlier change moved the file; undoing it moves it back.
		if l.PreviousFilename != e.Filename || l.Filename != e.PreviousFilename {
			return l, false
		}
	}
	return l, true
}

// missingPatch reports whether GitHub changed lines in a file and sent no
// patch for them. A rename with no content change has neither.
func missingPatch(f ghclient.ChangedFile) bool {
	if f.Patch != "" {
		return false
	}
	return f.Changes > 0 || f.Deletions > 0 || (f.Status != "renamed" && f.Status != "removed")
}

// fileMatch compares one file's two patches.
func fileMatch(e, l ghclient.ChangedFile) Result {
	eAdded, eRemoved := lines(e.Patch)
	lAdded, lRemoved := lines(l.Patch)
	if eAdded.empty() && eRemoved.empty() {
		// A pure rename: undone by renaming back, which counterpart checked.
		if e.PreviousFilename != "" && lAdded.empty() && lRemoved.empty() {
			return Reverted
		}
		return Unknown
	}
	switch {
	case eAdded.equal(lRemoved) && eRemoved.equal(lAdded):
		return Reverted
	case !(lAdded.empty() && lRemoved.empty()) && lRemoved.within(eAdded) && lAdded.within(eRemoved):
		// Everything the later change did here was to undo part of the
		// earlier one. Anything else, such as rewriting a line the earlier
		// change added, is a modification and not a revert.
		return Partial
	}
	return Unknown
}

// multiset counts lines by content.
type multiset map[string]int

func (m multiset) empty() bool { return len(m) == 0 }

func (m multiset) equal(o multiset) bool {
	if len(m) != len(o) {
		return false
	}
	for k, n := range m {
		if o[k] != n {
			return false
		}
	}
	return true
}

// within reports whether every line of m is also in o, as many times.
func (m multiset) within(o multiset) bool {
	for k, n := range m {
		if o[k] < n {
			return false
		}
	}
	return true
}

// lines reads a unified diff hunk list, as GitHub sends it for one file, into
// its added and removed lines. GitHub's per-file patch has no file headers, so
// every line that starts with + or - is a changed line, even one whose content
// starts with "--".
func lines(patch string) (added, removed multiset) {
	added, removed = multiset{}, multiset{}
	for _, line := range strings.Split(patch, "\n") {
		if line == "" {
			continue
		}
		var into multiset
		switch line[0] {
		case '+':
			into = added
		case '-':
			into = removed
		default:
			continue
		}
		text := strings.TrimRight(line[1:], "\r")
		if strings.TrimSpace(text) == "" {
			continue
		}
		into[text]++
	}
	return added, removed
}
