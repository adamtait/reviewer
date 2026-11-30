// SPDX-License-Identifier: MIT

package stackmap

// The planner's inputs. They are plain copies of what GitHub sends, so that this
// package needs nothing outside the standard library; the stacks package
// converts GitHub's types into these.

// Stack is a stack as GitHub reports it, with the trunk's tip resolved to a
// commit.
type Stack struct {
	Number int
	// Trunk is the branch the bottom layer targets, and TrunkTip the commit it
	// points at.
	Trunk, TrunkTip string
	// Layers are bottom to top, merged and closed ones included.
	Layers []StackLayer
}

// StackLayer is one pull request in the stack.
type StackLayer struct {
	Number int
	Title  string
	// State is "open" or "closed". A merged pull request is closed.
	State string
	// BaseRef is the branch this pull request targets: the branch of the layer
	// below, or the trunk. HeadRef is its own branch, and Head its head commit.
	BaseRef, HeadRef, Head string
	Draft, Merged          bool
}

func (l StackLayer) open() bool           { return l.State == "open" }
func (l StackLayer) closedUnmerged() bool { return l.State != "open" && !l.Merged }

// Compare is a three-dot compare of two commits: what changed from the commit
// they share to Head. Every compare the planner asks for is made with files.
type Compare struct{ Base, Head string }

// CompareResult is GitHub's answer to a Compare, or the reason there is none.
type CompareResult struct {
	// Status is Head's relation to Base: "ahead", "behind", "identical" or
	// "diverged".
	Status            string
	AheadBy, BehindBy int
	MergeBase         string
	Files             []FilePatch
	// Truncated says GitHub's file limit was reached.
	Truncated bool
	// Failed says GitHub did not answer, after the caller's retry. TooLarge says
	// the answer was larger than the caller reads. Neither has files.
	Failed, TooLarge bool
}

// contains reports whether the compare shows Base to be an ancestor of Head.
func (r CompareResult) contains() bool {
	return r.Status == "ahead" || r.Status == "identical"
}

func (r CompareResult) usable() bool { return !r.Failed && !r.TooLarge }

// FilePatch is one changed file in a compare. Patch is empty when GitHub sent
// none.
type FilePatch struct {
	Path, PreviousPath, Status, Patch string
}
