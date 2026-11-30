<!-- SPDX-License-Identifier: MIT -->
# ADR-0038 — Let the assistant read a stack's tip, and scan every excerpt at the commit it is quoted from

- **Status:** Proposed
- **Date:** 2026-11-29
- **Implemented by:** #50 (S5 of `docs/designs/pr-stacks.md`)
- **Supersedes:** —
- **Superseded by:** —

## Context

A reviewer of one layer of a stack asks questions that span it: where is this used above, what does
the layer two up do with it. `docs/designs/review-workspace.md` says the assistant's tools "act on the
commit the question is about", and ADR-0031 says "the whole file is scanned behind any lines quoted
from it" before anything is sent to a model provider. A question about a layer whose tools can read
the stack's tip quotes lines from two commits, and a file can hold a credential at one and not the
other.

Today, when the gateway cannot read the whole file behind a segment, it scans the segment's own lines
and sends them. That happens only for a path held as a mark (a file over the size limit, or a binary
file a lookup result names).

This record is `Proposed` while the workspace's first version is on trial.

## Decision

A question asked from an open layer of a stack is still about that layer: its commit is the layer's
head, and a selection must come from it. Its tools may also read the stack's tip, when asked with
`layer: "tip"`, and two more tools describe the stack (`stack_outline`, `layer_of`). Every excerpt
names the commit it is quoted from, and the gateway scans the whole file at that commit, reading only
commits the question already holds (the layer's, and the tip's once a tool has read it); it never
fetches. A tool segment that names a file whose whole text the question does not hold is withheld,
and the reader is told why. `review-workspace.md`'s "act on the commit the question is about" is
narrowed to: "act on the commit the question is about, and, on a question about a layer of a stack,
the stack's tip".

## Consequences

- **Positive:** questions that span a stack can be answered from the layer the reader is on, and
  every line the model was given says which commit it came from. A credential at the tip is caught
  in the tip's file.
- **Negative:** a segment from a file held only as a mark is no longer sent at all, where today its
  own lines were scanned and sent. A question may hold the tip's archive and index beside the
  layer's.
- **Neutral:** the system prompt is unchanged; the model is told where the reader is in the stack
  with the question, as it is told which file is open.

## Alternatives rejected

- **Read any layer of the stack** — a fourth archive and a third index in a view; the tip holds
  every layer's changes.
- **Scan only the quoted lines from another commit** — a credential can lie just outside them, which
  is why ADR-0031 scans the whole file.
- **Send a stack's layer descriptions with every question** — fifty descriptions of up to 20,000
  characters exceed a question's token budget; `stack_outline` gives titles and states.

## Revisit when

Readers ask about a specific middle layer of a long stack often enough that reading only this layer
and the tip leaves questions unanswered.
