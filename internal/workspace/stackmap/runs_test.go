// SPDX-License-Identifier: MIT

package stackmap

import (
	"errors"
	"reflect"
	"testing"
)

func runs(rs ...Run) []Run            { return rs }
func run(start, end int, l Label) Run { return Run{Start: start, End: end, Label: l} }

func TestApplyPatch(t *testing.T) {
	l1, l2 := LabelLayer(1), LabelLayer(2)
	cases := []struct {
		name  string
		start FileLabels
		patch string
		label Label
		want  []Run
	}{
		{
			name:  "a new file: every line is the layer's",
			start: FileLabels{Default: LabelTrunk()},
			patch: "@@ -0,0 +1,3 @@\n+a\n+b\n+c",
			label: l1,
			want:  runs(run(1, 3, l1)),
		},
		{
			name:  "a line inserted: lines below it move down and keep their labels",
			start: FileLabels{Default: LabelTrunk(), Runs: runs(run(1, 3, l1))},
			patch: "@@ -1,2 +1,3 @@\n a\n+x\n b",
			label: l2,
			want:  runs(run(1, 1, l1), run(2, 2, l2), run(3, 4, l1)),
		},
		{
			name:  "a line removed: lines below it move up",
			start: FileLabels{Default: LabelTrunk(), Runs: runs(run(1, 3, l1))},
			patch: "@@ -2,1 +1,0 @@\n-b",
			label: l2,
			want:  runs(run(1, 2, l1)),
		},
		{
			name:  "a change in a trunk file: only the changed line gets a run",
			start: FileLabels{Default: LabelTrunk()},
			patch: "@@ -4,3 +4,3 @@\n c4\n-c5\n+n5\n c6",
			label: l2,
			want:  runs(run(5, 5, l2)),
		},
		{
			name:  "two hunks: the second is placed by the first's change in length",
			start: FileLabels{Default: LabelTrunk(), Runs: runs(run(20, 22, l1))},
			patch: "@@ -2,1 +2,3 @@\n-x\n+y\n+z\n+w\n@@ -30,1 +32,2 @@\n c\n+d",
			label: l2,
			want:  runs(run(2, 4, l2), run(22, 24, l1), run(33, 33, l2)),
		},
		{
			name:  "a missing newline marker is not a line",
			start: FileLabels{Default: LabelTrunk()},
			patch: "@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\n",
			label: l1,
			want:  runs(run(1, 1, l1)),
		},
		{
			name:  "a file whose default is unknown keeps it, except for added lines",
			start: FileLabels{Default: LabelUnknown(ReasonNoPatch, 1)},
			patch: "@@ -3,2 +3,3 @@\n a\n+x\n b",
			label: l2,
			want:  runs(run(4, 4, l2)),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := applyPatch(tc.start, tc.patch, tc.label)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Runs, tc.want) {
				t.Errorf("runs = %+v\nwant   %+v", got.Runs, tc.want)
			}
			if !got.Default.Equal(tc.start.Default) {
				t.Errorf("default changed to %+v", got.Default)
			}
		})
	}
}

func TestApplyPatchLeavesItsInputAlone(t *testing.T) {
	start := FileLabels{Runs: runs(run(1, 3, LabelLayer(1)))}
	if _, err := applyPatch(start, "@@ -1,2 +1,3 @@\n a\n+x\n b", LabelLayer(2)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(start.Runs, runs(run(1, 3, LabelLayer(1)))) {
		t.Errorf("the input's runs changed: %+v", start.Runs)
	}
}

func TestApplyPatchRefusesAMalformedPatch(t *testing.T) {
	for name, patch := range map[string]string{
		"counts do not match the header":                      "@@ -1,2 +1,2 @@\n a\n+b",
		"hunks overlap":                                       "@@ -1,2 +1,2 @@\n a\n b\n@@ -2,1 +2,1 @@\n b",
		"a hunk starts where the previous ones say it cannot": "@@ -1,1 +1,2 @@\n a\n+b\n@@ -5,1 +5,1 @@\n e",
		"no hunk header":                                      "+a",
		"an unknown line":                                     "@@ -1 +1 @@\n*a",
		"an empty line in a hunk":                             "@@ -1,2 +1,2 @@\n a\n\n b",
		"a header that is not one":                            "@@ nonsense @@",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := applyPatch(FileLabels{}, patch, LabelLayer(1)); !errors.Is(err, errMalformed) {
				t.Errorf("want errMalformed, got %v", err)
			}
		})
	}
}

func TestAtFindsARunOrTheDefault(t *testing.T) {
	f := FileLabels{Default: LabelTrunk(), Runs: runs(run(2, 3, LabelLayer(1)), run(7, 7, LabelLayer(2)))}
	for line, want := range map[int]Label{1: LabelTrunk(), 2: LabelLayer(1), 3: LabelLayer(1), 4: LabelTrunk(), 7: LabelLayer(2), 99: LabelTrunk()} {
		if got := f.At(line); !got.Equal(want) {
			t.Errorf("At(%d) = %+v, want %+v", line, got, want)
		}
	}
}
