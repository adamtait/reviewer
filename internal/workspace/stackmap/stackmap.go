// SPDX-License-Identifier: MIT

// Package stackmap works out, from GitHub's answers alone, what a stack of pull
// requests looks like at one moment and which pull request last changed each
// line. It is the pure half of the review workspace's stack support
// (docs/designs/pr-stacks.md): it imports only the standard library, does no
// input or output, and is given everything it reads.
//
// Two things live here.
//
// The planner decides which of GitHub's compares to make, because some depend
// on the answers to others, and from their answers builds a Snapshot: each
// layer's state, its layer base commit, and whether it is up to date. The
// rules are the six under "The snapshot" in the design.
//
// The composer replays each layer's patch in order to give every changed line a
// Label. The labels are exact because each up-to-date layer's compare starts at
// the head of the layer below, which the planner checks from commit hashes.
// Where that chaining does not hold, the affected lines are labelled unknown,
// with the reason. A label never names a layer the data does not show.
//
// Lines are counted from 1, and a run's end line is included, as the gateway
// counts them. The API converts.
package stackmap

// Kind is what a label says about a line.
type Kind int

const (
	// KindTrunk: the line was already in the trunk the stack is built on.
	KindTrunk Kind = iota
	// KindLayer: the line was last changed by the layer named in Number.
	KindLayer
	// KindAlreadyMerged: the line came from a layer that was merged but whose
	// changes the layer above still carries, because GitHub could not rebase it.
	KindAlreadyMerged
	// KindUnknown: the data does not settle which layer changed the line.
	// Reason says why.
	KindUnknown
)

// Reason says why a label is unknown.
type Reason string

const (
	// ReasonOutOfDate: the layer was built on an older version of the layer
	// below, and this file changed below since.
	ReasonOutOfDate Reason = "out_of_date"
	// ReasonNoPatch: GitHub sent no patch for the file.
	ReasonNoPatch Reason = "no_patch"
	// ReasonTooManyFiles: the layer changes more files than GitHub's compare
	// lists.
	ReasonTooManyFiles Reason = "too_many_files"
	// ReasonTooLarge: the layer's compare was larger than the service reads.
	ReasonTooLarge Reason = "too_large"
	// ReasonMalformedPatch: a patch whose hunks do not add up.
	ReasonMalformedPatch Reason = "malformed_patch"
	// ReasonUnreadable: GitHub did not answer for this layer, or one below it.
	ReasonUnreadable Reason = "unreadable"
	// ReasonClosedUnmerged: the line came from a pull request closed without
	// merging, which the layer above still carries.
	ReasonClosedUnmerged Reason = "closed_unmerged"
	// ReasonBrokenChain: a compare that should start where the previous one
	// ended does not.
	ReasonBrokenChain Reason = "broken_chain"
)

// Label is which layer last changed a line.
type Label struct {
	Kind Kind
	// Number is the layer, for KindLayer and KindAlreadyMerged.
	Number int
	// Reason is set for KindUnknown.
	Reason Reason
	// Layers are the layers the reason names, such as the out-of-date layer and
	// the layer below it.
	Layers []int
}

// LabelTrunk is the label of a line that was already in the trunk.
func LabelTrunk() Label { return Label{Kind: KindTrunk} }

// LabelLayer is the label of a line a layer last changed.
func LabelLayer(number int) Label { return Label{Kind: KindLayer, Number: number} }

// LabelAlreadyMerged is the label of a line from a merged layer the layer above
// still carries.
func LabelAlreadyMerged(number int) Label { return Label{Kind: KindAlreadyMerged, Number: number} }

// LabelUnknown is the label of a line the data does not settle.
func LabelUnknown(reason Reason, layers ...int) Label {
	return Label{Kind: KindUnknown, Reason: reason, Layers: layers}
}

// Equal reports whether two labels say the same thing.
func (l Label) Equal(o Label) bool {
	if l.Kind != o.Kind || l.Number != o.Number || l.Reason != o.Reason || len(l.Layers) != len(o.Layers) {
		return false
	}
	for i := range l.Layers {
		if l.Layers[i] != o.Layers[i] {
			return false
		}
	}
	return true
}
