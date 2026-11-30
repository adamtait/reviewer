<!-- SPDX-License-Identifier: MIT -->
# ADR-0035 — Review a stack from one snapshot, which the service checks against GitHub before every stack-wide answer

- **Status:** Proposed
- **Date:** 2026-11-29
- **Implemented by:** #46 (S1 of `docs/designs/pr-stacks.md`)
- **Supersedes:** —
- **Superseded by:** —

## Context

GitHub now groups pull requests into stacks (`gh stack`), each layer based on the branch of the one
below. A reviewer of one layer needs to know what the layers below it changed, and the assistant needs
to answer across layers. The review workspace (ADR-0029) shows one pull request at a time and keeps
nothing between requests but its cache.

Stacks move while they are reviewed. Sandbox checks (`docs/designs/briefs/pr-stacks-sandbox-results.md`)
found that a pull request's recorded `base.sha` lags the branch it names (§2); that GitHub's own diff
for a layer starts at the merge base of the current lower head and the layer's head (§8); that a failed
rebase after a squash merge leaves a layer retargeted to the trunk but still carrying the merged
layers' commits, with no `pull_request` run (§6); and that a merge-commit merge leaves the merged head
in both the trunk and the layer above (§9). Anything built from more than one layer is wrong as soon
as any layer moves, and the workspace cannot see the push.

This record is `Proposed` while the workspace's first version is on trial. It narrows no earlier
record and edits none (`docs/designs/pr-stacks.md`, decision 8).

## Decision

The workspace reviews a stack from a snapshot: every layer's state, head and layer base commit, read
from `GET /stacks/{n}`, the trunk's tip, and the Compares a pure planner (`internal/workspace/stackmap`)
asks for. Each open layer's comparison point is the head of the layer its `base.ref` names, or the
trunk's tip; its own Compare from there gives its files and its layer base commit, the same as GitHub's
diff. Further Compares, each between two commits and cached by that pair, find out-of-date layers,
merged layers left behind, and layers closed without merging. A snapshot's identity is the SHA-256 of
the stack number and each layer's number, state, base branch and head, without the trunk's tip. The
browser keeps the snapshot for its tab; the service caches it under its identity. Every stack-wide
route carries the identity, and the service compares it with GitHub's current stack, read at most
once per 15 seconds per stack, before answering; a mismatch answers `409 stack_changed` and the
browser pauses stack-wide features until the reader reloads the stack. Stack support is off unless
the configuration has a `stacks` block, whose `maxLayers` is required.

## Consequences

- **Positive:** every label, cross-layer reference and stack-wide answer rests on commits checked
  against GitHub a moment before; a stale answer cannot be shown as current. Compares between fixed
  commits never change, so a reload repeats only those whose commits moved. Opening a 50-layer stack
  whose layers are all up to date costs 52 GitHub calls. A configuration without the block behaves as
  before.
- **Negative:** every push to any layer pauses stack-wide features for every reader of the stack
  until they reload. Each guarded request may cost one GitHub call. An older version rejects the
  `stacks` key, so a rollback must remove it first.
- **Neutral:** the snapshot lives in the browser tab and the cache, and nothing survives a restart.
  Routes addressed by commit are not guarded. The planner imports only the standard library, so its
  rules are tested from recorded GitHub responses without a network.

## Alternatives rejected

- **The browser notices the change and shows a notice that does not block** — labels resting on an
  unchecked copy cost more than a pause (decision D1).
- **The page blocks until reloaded** — interrupting every reader on every push of a busy stack costs
  more than pausing only the stack-wide features (D1).
- **Each layer's diff from its recorded `base.sha`** — `base.sha` lags its branch (sandbox §2).
- **The snapshot held only by the service, or sent in every request body, or put in the address** —
  respectively: lost on eviction with the page still pointing at it; a large body on every request;
  about 2 KB of hashes in a link that should show the stack as it is now.

## Revisit when

The median stack review session sees more than one pause per ten minutes of reading over two weeks,
as counted by the `stack_changed` log line: then build the mode that keeps answers for the old
commits and marks them as older. Or GitHub's stack API changes the fields the identity is built from.
