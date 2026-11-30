// SPDX-License-Identifier: MIT

// Package stacks is the review workspace's stack support around the pure
// stackmap package: it reads GitHub, keeps answers in the cache, and checks a
// snapshot against GitHub's current stack (docs/designs/pr-stacks.md). In this
// stage it holds the one conversion from GitHub's types to stackmap's, and the
// format of recorded fixtures; the service arrives in the next.
package stacks

import (
	"errors"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// StackInput turns GitHub's stack, and the trunk's tip, into the planner's
// input.
func StackInput(r ghclient.StackResource, trunkTip string) stackmap.Stack {
	s := stackmap.Stack{Number: r.Number, Trunk: r.Base.Ref, TrunkTip: trunkTip}
	for _, p := range r.PullRequests {
		s.Layers = append(s.Layers, stackmap.StackLayer{
			Number: p.Number, Title: p.Title, State: p.State,
			BaseRef: p.Base.Ref, HeadRef: p.Head.Ref, Head: p.Head.SHA,
			Draft: p.Draft, Merged: p.MergedAt != nil,
		})
	}
	return s
}

// CompareInput turns GitHub's answer to a compare, or the error in its place,
// into the planner's input. A response too large to read is told apart from
// one GitHub did not give, because only the second is worth asking for again.
func CompareInput(r ghclient.CompareResult, err error) stackmap.CompareResult {
	if err != nil {
		if errors.Is(err, ghclient.ErrCompareTooLarge) {
			return stackmap.CompareResult{TooLarge: true}
		}
		return stackmap.CompareResult{Failed: true}
	}
	out := stackmap.CompareResult{
		Status: r.Status, AheadBy: r.AheadBy, BehindBy: r.BehindBy,
		MergeBase: r.MergeBase, Truncated: r.Truncated,
	}
	for _, f := range r.Files {
		out.Files = append(out.Files, stackmap.FilePatch{
			Path: f.Filename, PreviousPath: f.PreviousFilename, Status: f.Status, Patch: f.Patch,
		})
	}
	return out
}
