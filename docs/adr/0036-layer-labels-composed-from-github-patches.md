<!-- SPDX-License-Identifier: MIT -->
# ADR-0036 — Label each changed line with its layer by composing GitHub's patches, and say "unknown" rather than guess

- **Status:** Proposed
- **Date:** 2026-11-29
- **Implemented by:** #46 (S1 of `docs/designs/pr-stacks.md`)
- **Supersedes:** —
- **Superseded by:** —

## Context

A reviewer of one layer of a stack needs to know, for each line, whether it came from this layer, a
layer below, a layer already merged, or the trunk. The assistant and cross-layer references need the
same answer at the stack's tip. Stacks of 50 layers exist, and the answer must cover every changed
file, not only the files a reader opens.

`docs/designs/review-workspace.md` says: "For each changed file, the browser asks for the file's text
at the merge base and at the head commit, and draws the diff from those two versions. ... The service
computes no diff." Comparing file texts per layer would need two file reads per file per layer. The
snapshot's Compares (ADR-0035) already carry GitHub's patch for each layer's own change, and GitHub
drops patches without saying so on large compares (sandbox §5) and lists at most 300 files per compare
(§10).

This record is `Proposed` while the workspace's first version is on trial.

## Decision

The service composes layer labels from the snapshot's Compares. For each file it keeps an ordered list
of runs, each a range of lines with one label, plus a default label for lines in no run, starting at
"trunk". It applies each layer's patch in order from the bottom: removed lines leave their runs,
context lines keep their labels at their new numbers, added lines become a run labelled with the layer.
This is exact because each up-to-date layer's Compare starts at the head of the layer below, which the
planner checks from the Compare's merge base. Where the chaining does not hold or the input is
incomplete, the affected lines read "unknown" with a reason and the layers concerned: a layer out of
date with the one below (for the files that moved below), a layer closed without merging, a file with
no patch, a layer at GitHub's 300-file limit, a Compare that failed or was too large, a malformed
patch. It never guesses a layer. Labels are cached under the snapshot's identity and shared by every
reader. `review-workspace.md`'s last sentence is narrowed to: "The service computes no diff of its own.
It composes GitHub's patches into layer labels." The service still never compares two texts line by
line.

## Consequences

- **Positive:** every changed line of every file has a label, at each open layer's head and at the
  tip, at no GitHub cost beyond the snapshot. Composition is local, holds no file text, and is shared.
  A wrong layer is never shown: where the label cannot be known, the page says so and why.
- **Negative:** lines in out-of-date layers that a lower layer has since changed read "unknown" until
  the author restacks, even where a guess would usually be right. Very large layers may read "unknown"
  for files past GitHub's limits. A layer's lines are those its whole diff adds: where a line's text
  repeats in a file, a layer of several commits can be matched differently from `git blame` walking
  those commits (experiment E4 found 76 such lines, all `}`, blank lines and the like, in one layer of
  one stack; none in another layer's text or the trunk's). The composer never holds text, so it
  cannot tell a repeated line from a unique one.
- **Neutral:** the composer is a second reader of unified diffs beside `internal/diff`, which counts
  context lines as changed and drops files with no patch, both right for the CLI and wrong here.

## Alternatives rejected

- **Each layer's file list from `GET /pulls/N/files`** — it answers for a pull request's current head,
  not the snapshot's commits, so it needed the stack checked before and after composing, and it
  fetched what the snapshot's Compares already hold.
- **Compose the labels in the browser** — every reader pays the download, with nothing shared (D2).
- **Labels only for the files a reader opens** — references and the assistant need every file.
- **File-level labels** — they do not answer "which layer changed this line". Kept as the fallback if
  E4 finds wrong line labels that cannot be fixed in time.
- **GraphQL blame on the tip** — it labels only in the tip's coordinates, and a layer's page needs
  labels at that layer's head.
- **Whole-file reads where GitHub sends no patch** — the service would compare two texts line by line,
  reopening the second read path ADR-0030 rejected.

## Revisit when

Blame over one commit per layer (`stacklabelcheck -oracle layers`) finds a wrong label, or blame
over the real commits disagrees on a line whose text does not repeat in its file; or
GitHub's compare starts paging files or marking dropped patches, which would remove two of the
"unknown" cases.
