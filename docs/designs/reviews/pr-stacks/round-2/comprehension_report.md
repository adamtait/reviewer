<!-- SPDX-License-Identifier: MIT -->
# Round 2, Stage 6: Comprehension Test

*   **Target:** `docs/designs/pr-stacks.md` at fc6878b (FeatureRange lines 1-1024, DetailedRange
    lines 1025-1535)
*   **Reviewer:** `egm-comprehension`, fresh context, no document standard, target document only
*   **Date:** 2026-11-29

## Paraphrase of the feature specification (lines 1-1024)

**What exists today, per the document.** The review workspace is a web service and browser page
that shows one GitHub pull request at a time. It reads everything from GitHub as the signed-in user,
keeps only an in-memory cache of repository archives and CI-built SCIP navigation indexes, never
writes to GitHub, and never runs code. It draws a diff from file texts at the merge base and head,
offers go-to-definition and find-references at the head commit, and has an assistant whose gateway
scans the whole file behind each quoted excerpt for secrets. Nothing on the page knows about stacks.

**What the design proposes.** GitHub now has native stacks (chains of pull requests, each targeting
the one below). The workspace is to show the whole stack around whichever pull request is opened,
sized for up to 50 layers. Each layer keeps its own page and diff matching GitHub's. A "stack strip"
lists every layer with its state (open, draft, merged, out of date, needs a rebase).

Every changed line gets a layer label: which layer last changed it, "already merged", "trunk", or
"unknown" with a reason, and never a wrong one. The service builds labels by replaying GitHub's
per-layer Compare patches in order. Find-references adds uses that higher layers add, by looking the
symbol up in the top-of-stack (tip) index and checking hits against the tip's text. The assistant can
also read the tip; each excerpt carries its own commit, and an excerpt whose whole file cannot be
scanned is now withheld (for every question).

A "snapshot" of the stack at one moment is held by the browser and cached by the service under an
identity hash. Every stack-wide request is checked against GitHub's current stack (copy at most 15 s
old, plus a 60 s poll). On a mismatch, cross-stack features pause until the reader reloads. A
combined whole-stack view is optional and last.

The feature is off unless a `stacks.maxLayers` setting is present, and turns itself off if the cache
cannot hold three archives and two indexes. The design states call and memory budgets, extends the
trust and ADR records without editing on-trial records, and leaves open questions to experiments
E4-E10, each with a fallback.

## Paraphrase of the implementation plan (lines 1025-1535)

The work ships as six stacked pull requests:

*   **S1 (plumbing):** a paging `CompareFiles` call, `GetStack` and a typed rate-limit error in the
    GitHub client; `Add` and an eviction callback on the cache; a pure, standard-library-only
    `stackmap` package (snapshot classification, identity hash, label runs, patch application) with
    recorded fixtures; the `stacks` config block; fake-GitHub extensions; ADR-0035; E8.
*   **S2 (snapshot, strip, guard):** a `stacks` service package (a limit of eight concurrent GitHub
    calls, `Load` to build the snapshot, `Check` for the guard); new API types, an HTTP error
    contract, `stack_view` and `stack_check` routes, stack fields on `pull_view`; logs; web state in
    `sessionStorage`, the strip UI, browser tests; operator docs; E6 and E7.
*   **S3 (labels):** composes and caches labels; a guarded labels route and a gutter in the diff and
    code views; ADR-0036; a `stacklabelcheck` tool that checks labels against `git blame` (E4). S4 to
    S6 start only after E4 passes. The Goal 7 hand check.
*   **S4 (references):** a version-ignoring symbol lookup; a guarded references route with grouped
    results; results opening at their own commit; ADR-0037; E5.
*   **S5 (assistant):** per-excerpt commits in the gateway with fail-closed withholding; tools that
    can read "this" layer or the "tip"; a `stack` field on questions; a conversation kept across layer
    moves; ADR-0038.
*   **S6 (combined view):** only if logs show use. Content hashes for binary files, a combined file
    list from comparing two archives, a stack page route; E10.

A verification table maps each goal to its tests.

## Findings

**CO-01 (Major), lines 418-424, 742-745, 1292-1293.** The page-versus-snapshot check cannot be
followed. Line 418 says `pull_view` supplies "the merge base", and line 420 says the page compares it
with the snapshot's layer base commit and reloads on any difference. Line 742 says today's page uses
`base.sha`, and line 743 says `base.sha` is unreliable. If `pull_view`'s merge base comes from
`base.sha`, the two will often differ without any stack change, and the page would show "stack
changed" and reload in a loop. Line 743's "a plain push to the layer above" is also ambiguous.
*Fix:* state how `pull_view` computes its merge base, whether it can differ from merge-base(head of
the layer below, layer head) without a push, and what the page does then.

**CO-02 (Major), lines 370-379.** The classification table has no row for the most common merge case:
a merged layer directly below the bottom open layer that was squash- or rebase-merged and whose layer
above was restacked (fixture stack 13). Its head is not an ancestor of the trunk (not row 375) nor of
the open head (not row 376), and it is not "further down" (not row 377). *Fix:* add a row: recognised
by neither ancestry check, recorded as merged, one Compare.

**CO-03 (Major), lines 507, 510-513, 1333-1336.** A truncated (300-file) layer cannot be shown
correctly. Line 507 says every line at that layer and above becomes "unknown", but the composer reads
only patches, and lines in no run mean "trunk". The labels route returns runs only for files in the
Compare (at most 300), while the page's file list comes from `pull_view` (up to 3,000). Files 301 and
up get no runs and show "trunk", a wrong label against Goal 3. *Fix:* a layer-wide "truncated" flag
on the label response, and a gutter that shows "unknown" for files without runs when it is set.

**CO-04 (Major), lines 95-100, 425-427, 1222.** The HTTP contract returns 400 when `?current=` is "not
an open layer of the stack". Goal 1 says opening any layer shows the stack, the strip links to merged
layers' pages, and fixture stack 3 has no open layer at all. Opening a merged layer, or any layer of a
fully merged stack, would get a 400 and no strip. The purpose of `current` is never explained (lines
294, 358). *Fix:* accept any layer for `current`, or say what a merged layer's page shows; say what
`current` is for.

**CO-05 (Major), lines 372, 393-399, 450-452.** The bottom layer's Compare uses "the trunk (its tip at
the time of the call)", a branch name, while Compares are cached by "the pair of commits" and the
trunk's tip is left out of the identity. It is undefined whether the call uses the branch name or a
resolved commit, and what the cache key is before the response arrives. "A rebuild after eviction
makes calls only for Compares that were evicted" cannot hold for the bottom Compare when the trunk
has moved, and a rebuilt snapshot under the same identity can carry a different `TrunkTip` from the
browser's copy. *Fix:* say how the trunk's tip is resolved and keyed, and whether `TrunkTip` may
differ between snapshots that share an identity.

**CO-06 (Major), lines 123-127, 138-142, 607, 1042, 1480.** Goal 6 has a pass check, but S6 is built
"only if the Goal 9 logs show readers use stack pages", and Goal 9 has no pass mark, so the decision
has no threshold or owner. "Review time per stack" cannot be derived from the listed log fields.
*Fix:* state the usage threshold and decision owner, or mark Goal 6 conditional; say how review time
is computed.

**CO-07 (Nit), lines 129-130, 296, 408, 966-968, 1324-1325.** Call counts for merged and left-behind
layers disagree: the diagram's "+1 per out-of-date or left-behind layer", Goal 7's "one to three",
line 408's "at most three for a left-behind layer" (omitting the one call for a merged layer in the
trunk), and line 968's "one, or three". "Labels cost no further calls" conflicts with S3 re-fetching
evicted Compares. *Fix:* one formula, stated once and referenced.

**CO-08 (Nit), line 53 vs lines 232-233.** "Left behind" is defined via the trunk "the layer above was
rebased onto", but in CUJ 5 the layer above was moved onto the trunk and *not* rebased. *Fix:*
"retargeted to".

**CO-09 (Nit), lines 1101-1103, 1209-1212.** Neither `Layer` nor `StackLayer` has a "needs a rebase"
field, yet the strip and `stack_outline` show it. *Fix:* say it derives from the layer below being
`LeftBehind`, or add the field.

**CO-10 (Nit), lines 372-374.** A `behind` status matches no row, and it is not said that the bottom
layer's `diverged` against the trunk counts as up to date only because rows are matched in order.
*Fix:* map every status and say rows are matched top to bottom.

**CO-11 (Nit), line 378.** A layer closed without merging is "skipped by comparison points", but what
happens to its commits in the layer above is not said; they would be labelled as the upper layer's.
*Fix:* say how those lines are labelled, or label them unknown.

**CO-12 (Nit), lines 538-540.** The group 2 references filter covers layer labels, "trunk" and
"unknown", but not "already merged (#M)" lines at the tip. *Fix:* say whether they are kept.

**CO-13 (Nit), line 517.** Label composition, which is CPU work, runs under "the bound on small GitHub
loads"; why local work takes a GitHub call slot is unexplained. *Fix:* give the reason, or a separate
bound.

**CO-14 (Nit), lines 64, 141, 176-189.** Stages S1 to S6 are used before line 1027 defines them; "E4
to E10" implies an E9 that does not exist; E8's "Fallback below" points nowhere specific. *Fix:* add
stages and experiments to Terms, and point E8 to the 300-file row (line 507).

**CO-15 (Nit), lines 28, 184, 281, 535, 552, 718.** Undefined project terms: what the CLI and its
Action do; "the workspace's four permissions" (not listed); "on trial in the workspace's feedback
weeks"; SCIP and scip-typescript; Cloud Run. *Fix:* one line each, inline or in Terms.

**Totals:** 0 Blocker, 6 Major, 9 Nit.
