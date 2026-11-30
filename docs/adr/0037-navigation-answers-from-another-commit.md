<!-- SPDX-License-Identifier: MIT -->
# ADR-0037 — Answer find-references on a layer from the stack tip's index, and say where each result is

- **Status:** Proposed
- **Date:** 2026-11-29
- **Implemented by:** #49 (S4 of `docs/designs/pr-stacks.md`)
- **Supersedes:** —
- **Superseded by:** —

## Context

A reviewer reading one layer of a stack asks where a function the layer adds is used. Most of those
uses are in layers above it, which the layer's own head does not contain. The workspace answers
navigation from a CI-built index (ADR-0034), and `docs/designs/review-workspace.md` binds that index
to the commit on the reader's screen: "An index is accepted only from a run that GitHub reports as a
push run of the index workflow file for the commit on screen."

SCIP keys a global symbol without a path, so a symbol from one layer's index can be looked up in
another commit's index with no line mapping. Experiment E5 found that a layer which changes
`package.json`'s version changes every symbol of the package, so the exact lookup misses there.
Local symbols are numbered per document and per index run, and name nothing in another index.

This record is `Proposed` while the workspace's first version is on trial.

## Decision

Find-references on an open layer of a stack answers in two groups. The first is today's answer at
the layer's head. The second is looked up at the stack's tip: the global symbols at the position in
the layer's index, found in the tip's index by symbol, or, if none is found, by symbol with its
package version left out, and said to be so. Each use is checked against the tip's text, which must
be the word asked about. A use is kept only if its line's layer label at the tip is a layer above
this one, or unknown; it carries the tip's commit and that label, and the page opens it at the tip.
Local symbols get no second group. When the tip has no index yet, or the lookup finds nothing, the
second group is a whole-word text search at the tip on lines layers above changed, labelled as such;
an empty answer never reads "no uses above". `review-workspace.md`'s "the commit on screen" is
narrowed to "the commit the result is located in": an index is accepted only from a push run of the
index workflow for the commit the result is in.

## Consequences

- **Positive:** a reviewer sees the uses a lower layer's code gets from the layers above it, grouped
  by layer, without leaving the layer's page. Every result says which commit and layer it is in.
- **Negative:** a view may hold a third archive and a second index, the tip's; the start-up check
  counts them. Results from the tip's index rest on an index built by whoever pushed the tip, which
  on a layer page may be someone other than the layer's author.
- **Neutral:** go-to-definition is unchanged: the layer's own index covers the layer and every layer
  below it.

## Alternatives rejected

- **Look the symbol up in every layer's index** — up to fifty indexes in memory for one question.
- **Map the clicked position to the tip by line** — needs a line mapping across every layer in
  between; the symbol lookup needs none.
- **Join local symbols by name** — a local number in another index can name a different variable.

## Revisit when

A version-free lookup finds a use of a different symbol that shares a name and path (a rename across
a version change), or readers open results above their layer rarely enough that the tip's archive is
not worth its memory.
