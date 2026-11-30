// SPDX-License-Identifier: MIT

package stacks

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

func TestStackInput(t *testing.T) {
	merged := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	got := StackInput(ghclient.StackResource{
		Number: 13, Open: true, Base: ghclient.Ref{Ref: "main"},
		PullRequests: []ghclient.StackPull{
			{Number: 10, Title: "one", State: "closed", MergedAt: &merged,
				Head: ghclient.Ref{Ref: "a1", SHA: "h10"}, Base: ghclient.Ref{Ref: "main"}},
			{Number: 11, Title: "two", State: "open", Draft: true,
				Head: ghclient.Ref{Ref: "a2", SHA: "h11"}, Base: ghclient.Ref{Ref: "a1"}},
		},
	}, "T")
	want := stackmap.Stack{Number: 13, Trunk: "main", TrunkTip: "T", Layers: []stackmap.StackLayer{
		{Number: 10, Title: "one", State: "closed", BaseRef: "main", HeadRef: "a1", Head: "h10", Merged: true},
		{Number: 11, Title: "two", State: "open", BaseRef: "a1", HeadRef: "a2", Head: "h11", Draft: true},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestCompareInput(t *testing.T) {
	got := CompareInput(ghclient.CompareResult{
		Status: "diverged", AheadBy: 2, BehindBy: 1, MergeBase: "mb", Truncated: true,
		Files: []ghclient.ChangedFile{{Filename: "b.go", PreviousFilename: "a.go", Status: "renamed", Patch: "@@ -1 +1 @@\n-a\n+b"}},
	}, nil)
	want := stackmap.CompareResult{Status: "diverged", AheadBy: 2, BehindBy: 1, MergeBase: "mb", Truncated: true,
		Files: []stackmap.FilePatch{{Path: "b.go", PreviousPath: "a.go", Status: "renamed", Patch: "@@ -1 +1 @@\n-a\n+b"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// Too large is not a failure: the planner does not ask again for it.
func TestCompareInputTellsTooLargeFromFailed(t *testing.T) {
	if got := CompareInput(ghclient.CompareResult{}, fmt.Errorf("GET x: %w", ghclient.ErrCompareTooLarge)); !got.TooLarge || got.Failed {
		t.Errorf("too large: %+v", got)
	}
	for _, err := range []error{ghclient.ErrNotFound, &ghclient.RateLimitError{}, errors.New("502")} {
		if got := CompareInput(ghclient.CompareResult{Status: "ahead"}, err); !got.Failed || got.TooLarge || got.Status != "" {
			t.Errorf("%v: %+v", err, got)
		}
	}
}

func TestLabelString(t *testing.T) {
	for want, l := range map[string]stackmap.Label{
		"trunk":                     stackmap.LabelTrunk(),
		"layer 12":                  stackmap.LabelLayer(12),
		"already_merged 10":         stackmap.LabelAlreadyMerged(10),
		"unknown out_of_date 11 12": stackmap.LabelUnknown(stackmap.ReasonOutOfDate, 11, 12),
	} {
		if got := LabelString(l); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestDecodeCompareWantsAMergeBase(t *testing.T) {
	if _, err := DecodeCompare([]byte(`{"status":"diverged","files":[]}`)); err == nil {
		t.Error("want an error for a compare with no merge base, as ghclient.CompareFiles gives")
	}
	r, err := DecodeCompare([]byte(`{"status":"ahead","merge_base_commit":{"sha":"mb"},"files":[{"filename":"a","status":"added"}]}`))
	if err != nil || r.MergeBase != "mb" || len(r.Files) != 1 || r.Truncated {
		t.Errorf("got %+v, %v", r, err)
	}
}
