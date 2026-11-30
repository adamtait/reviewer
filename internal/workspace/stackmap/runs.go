// SPDX-License-Identifier: MIT

package stackmap

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Run is a range of lines with one label. Start and End count from 1, and End
// is included.
type Run struct {
	Start, End int
	Label      Label
}

// FileLabels is one file's labels at one head: runs in order, which never
// overlap, and a default for every line in no run. The composer reads only
// patches, so it never knows a file's length; lines past the last run simply
// take the default.
type FileLabels struct {
	Default Label
	Runs    []Run
}

// At returns the label of one line.
func (f FileLabels) At(line int) Label {
	lo, hi := 0, len(f.Runs)
	for lo < hi {
		mid := (lo + hi) / 2
		switch r := f.Runs[mid]; {
		case line < r.Start:
			hi = mid
		case line > r.End:
			lo = mid + 1
		default:
			return r.Label
		}
	}
	return f.Default
}

// errMalformed is a patch whose hunks do not add up.
var errMalformed = errors.New("malformed patch")

type hunk struct {
	oldStart, oldCount, newStart, newCount int
	lines                                  []string
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// parsePatch reads the hunks of one file's unified diff, as GitHub sends it in
// a compare: no file header, one "@@" line per hunk.
func parsePatch(patch string) ([]hunk, error) {
	lines := strings.Split(patch, "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	var hunks []hunk
	for _, line := range lines {
		if strings.HasPrefix(line, "@@") {
			m := hunkHeader.FindStringSubmatch(line)
			if m == nil {
				return nil, fmt.Errorf("%w: hunk header %q", errMalformed, line)
			}
			h := hunk{oldStart: atoi(m[1]), oldCount: countOf(m[2]), newStart: atoi(m[3]), newCount: countOf(m[4])}
			hunks = append(hunks, h)
			continue
		}
		if len(hunks) == 0 {
			return nil, fmt.Errorf("%w: a line before the first hunk", errMalformed)
		}
		if line == "" {
			return nil, fmt.Errorf("%w: an empty line inside a hunk", errMalformed)
		}
		switch line[0] {
		case ' ', '+', '-':
			hunks[len(hunks)-1].lines = append(hunks[len(hunks)-1].lines, line)
		case '\\':
			// "\ No newline at end of file" describes the line before it.
		default:
			return nil, fmt.Errorf("%w: a line starting %q", errMalformed, line[:1])
		}
	}
	return hunks, nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// countOf reads a hunk header's count, which is 1 when it is left out.
func countOf(s string) int {
	if s == "" {
		return 1
	}
	return atoi(s)
}

// applyPatch moves a file's labels from the old side of a patch to the new
// side. Removed lines leave their runs; context lines keep their labels at
// their new line numbers; added lines take label; lines between hunks move by
// the running difference in line count. The result is a new value: f is not
// changed.
//
// A patch whose hunks overlap, go backwards, start where the previous hunks say
// they cannot, or whose lines do not add up to their headers' counts, is
// malformed. These checks catch bad input. What makes the labels right is that
// each patch starts where the previous one ended, which the planner checks from
// commit hashes.
func applyPatch(f FileLabels, patch string, label Label) (FileLabels, error) {
	hunks, err := parsePatch(patch)
	if err != nil {
		return FileLabels{}, err
	}
	out := FileLabels{Default: f.Default}
	delta, prevOldEnd := 0, 0
	for _, h := range hunks {
		oStart, nStart := h.oldStart, h.newStart
		if h.oldCount == 0 {
			oStart++ // an insertion after line oldStart
		}
		if h.newCount == 0 {
			nStart++
		}
		if oStart <= prevOldEnd || oStart < 1 {
			return FileLabels{}, fmt.Errorf("%w: hunks overlap or go backwards", errMalformed)
		}
		if nStart != oStart+delta {
			return FileLabels{}, fmt.Errorf("%w: a hunk starts at new line %d, not %d", errMalformed, nStart, oStart+delta)
		}
		out.copyRegion(f, prevOldEnd+1, oStart-1, delta)

		o, n := oStart, nStart
		var context, removed, added int
		for _, line := range h.lines {
			switch line[0] {
			case ' ':
				out.emit(n, f.At(o))
				o, n = o+1, n+1
				context++
			case '-':
				o++
				removed++
			case '+':
				out.emit(n, label)
				n++
				added++
			}
		}
		if context+removed != h.oldCount || context+added != h.newCount {
			return FileLabels{}, fmt.Errorf("%w: a hunk's lines do not match its header", errMalformed)
		}
		prevOldEnd = oStart + h.oldCount - 1
		delta += h.newCount - h.oldCount
	}
	out.copyRegion(f, prevOldEnd+1, math.MaxInt, delta)
	return out, nil
}

// emit gives one new-side line a label, joining it to the run before it when
// they match. A line with the default label needs no run.
func (f *FileLabels) emit(line int, label Label) {
	if label.Equal(f.Default) {
		return
	}
	if n := len(f.Runs); n > 0 && f.Runs[n-1].End == line-1 && f.Runs[n-1].Label.Equal(label) {
		f.Runs[n-1].End = line
		return
	}
	f.Runs = append(f.Runs, Run{Start: line, End: line, Label: label})
}

// copyRegion carries the runs of old lines a to b over to the new side, moved by
// delta.
func (f *FileLabels) copyRegion(old FileLabels, a, b, delta int) {
	if a > b {
		return
	}
	for _, r := range old.Runs {
		if r.End < a || r.Start > b {
			continue
		}
		start, end := max(r.Start, a), min(r.End, b)
		run := Run{Start: start + delta, End: end + delta, Label: r.Label}
		if n := len(f.Runs); n > 0 && f.Runs[n-1].End == run.Start-1 && f.Runs[n-1].Label.Equal(run.Label) {
			f.Runs[n-1].End = run.End
			continue
		}
		f.Runs = append(f.Runs, run)
	}
}
