<!-- SPDX-License-Identifier: MIT -->
# Consolidated review, round 2: stacked pull requests in the review workspace

*   **Target:** `docs/designs/pr-stacks.md` at fc6878b, the revision after round 1. FeatureRange
    lines 1-1024, DetailedRange lines 1025-1535.
*   **Mode:** consolidated, all rubrics, Stages 5 to 9 without checkpoints.
*   **GoldfishContext:** `review-workspace.md`, the three `briefs/` files the design links, and the
    round-1 consolidated report (also linked). No additional context.
*   **Date:** 2026-11-29

## Stage reports

| Stage | Reviewers | Status | Findings (Blocker / Major / Nit) | Report |
| --- | --- | --- | --- | --- |
| 5. Initial zoom out | `egm-zoom-out`, `egm-inventive-catalyst` | completed | 0 / 7 / 8 | [`zoom_out_report.md`](zoom_out_report.md) |
| 6. Comprehension | `egm-comprehension` (target only) | completed | 0 / 6 / 9 | [`comprehension_report.md`](comprehension_report.md) |
| 7. Critic | `egm-design`, `egm-structural`, `egm-style` | completed | 1 / 13 / 14 | [`critic_report.md`](critic_report.md) |
| 8. Intermediate zoom out | `egm-zoom-out` | completed | 0 / 3 / 4 new | [`intermediate_zoom_out_report.md`](intermediate_zoom_out_report.md) |
| 9. Implementation readiness | `egm-implementation-readiness`, `egm-codebase-details`, `egm-style` | completed | 2 / 25 / 12 | [`implementation_readiness_report.md`](implementation_readiness_report.md) |

No reviewer failed or needed a retry.

## Verdict

**Ready after targeted fixes.** Stage 8's verdict, which this report adopts. Against round 1:

*   **All five round-1 blockers (A1 to A5) are resolved as written**, in the critic's and catalyst's
    checks. About 18 of round 1's implementation findings are only partly resolved; each maps to a
    round-2 item below.
*   **The five shape choices still hold**, and no reviewer proposed a structural change. Every cluster
    closes with a local fix, a scope cut, or wording.
*   **Three blockers remain, all narrow.** One is a data-path gap three stages found independently
    (the page still draws from `base.sha`); two are missing signatures in the plan.

Round 1 raised 7 blockers; round 2 raises 3, none in the label composition that round 1 found
wrong.

## Action items

### 🔴 Blocker

**R1. Give the page and the snapshot one source for the layer base commit.** *(ZO-01, CO-01, CR-01,
IZ-03, IR-14, IR-17)*
*   Today `catalog.View` measures from `pr.Base.SHA` (`catalog/pulls.go:79`), which lags (sandbox
    §2), while the snapshot uses the comparison point. The page check then reads every lag as "stack
    changed" and can reload in a loop, and the drawn diff can differ from GitHub's (Goal 2).
*   Resolution (Stage 8): for a stacked pull request with stack support on, `catalog.View` compares
    `pr.Base.Ref...head` instead of `pr.Base.SHA...head`. Same number of calls, and it matches
    GitHub's own diff (sandbox §8). Unstacked pull requests are unchanged (Goal 8).
*   Keep the two-part page check (head and layer base commit). Add a fixture in which `base.sha` lags,
    and record GitHub's own `/pulls/N` and `/pulls/N/files` beside each fixture's Compares, so Goal 2's
    check compares against GitHub rather than against the design's own computation.
*   Rejected: redrawing the page from the snapshot (breaks the two-archive bound); changing every pull
    request's base (breaks Goal 8).

**R2. Let `viewPull` see the pull request's stack.** *(IR-01, IR-10)* `catalog.View` keeps `pr` to
itself and returns only `apitypes.PullView` (`catalog/pulls.go:58-112`), so "`viewPull` sets `Stack`
from `pr.Stack` ... `catalog.View` is unchanged" cannot be built. `View` returns the stack with the
view (it is changed anyway for R1), or takes the stack settings as an argument. A second
`GetPullRequest` is not acceptable (Goal 8). Separate the cases cleanly: stack support off with no
reason to show, off with a reason, stack too long, and on.

**R3. Give `stackmap.Classify` a signature, and let fetching and classifying interleave.** *(IR-02,
IR-08, IR-36)* Which Compares are needed depends on earlier answers (the out-of-date and left-behind
rows), so "`Load` only fetches" cannot hold, and a standard-library package cannot take `ghclient`
types. `stackmap` defines its own input types (stack layers; Compare results) and a stepwise
planner: given what is known so far, it returns the next Compares to make, and finally the snapshot.
`stacks.Load` loops: ask the planner, fetch through the bound and the cache, hand the results back.
Complete the `stacks.Service` API (constructor, `Labels`, the `GitHub` interface without the unused
method).

### 🟡 Major

**M1. Read the comparison point from each layer's `base.ref`.** *(CR-08, CO-11, IZ-01)* `GetStack`
drops each layer's `base`, so the comparison point is guessed from order, and a layer closed without
merging is assumed rather than detected. Add `Base Ref` to `StackPull` and to the identity; detect a
closed middle layer from `base.ref` (no experiment needed).

**M2. Write the merged-layer handling as an ordered procedure.** *(CR-04, CO-02, CO-10, CR-15, CR-06,
CO-09)* The table misses the most common merged state: a squash or rebase merge whose cascade
succeeded (stack 13), whose head reads `diverged` against the layer above (sandbox §2). Use the
critic's ordered procedure; treat `behind` as out of date; chain-check the left-behind Compares; cover
several layers left behind together; derive "needs a rebase" from the layer below being left behind,
and say so in the types.

**M3. Make "unknown" expressible for lines no patch covers.** *(CR-07, CO-03, ZO-05, IR-16, IR-18)*
Lines in no run read "trunk", so a truncated layer's files beyond 300 come out "trunk", a wrong
label. Add a default label per file and per layer to the label output; the gutter shows it for lines
in no run. Give reasons as structured fields so the page can render CUJ 6's "#26 is out of date with
#25". Defer the git-tree reads ZO-05 suggests. Reject ZO-10 (exact labels for an out-of-date layer's
own lines): it labels inherited lines wrongly.

**M4. One failed Compare must not remove the stack view.** *(ZO-04, CR-10)* Retry once; then that
layer and the ones above read "unknown: GitHub did not answer", the strip still shows, and that
snapshot is not cached. List it under Risks.

**M5. Specify the pages of merged and closed layers; drop `?current=`.** *(CR-09, CO-04, IZ-04, IR-09)*
`?current=` must be an open layer, which refuses Goal 1's all-merged stack, and nothing uses it. Drop
it. A merged or closed layer's page is today's page with the strip, its own entry marked, and no
labels.

**M6. Address the trunk by commit, not by name, in the cache.** *(CO-05, CR-16, IZ-06, IZ-07, IR-04,
IR-05)* The bottom Compare is called with the trunk's branch name but cached by commit pair. Resolve
the trunk's tip first (from the stack resource or one branch read, counted), call and key the Compare
by commits, and drop `TrunkTip` from the wire. Define every cache key and the `Sized` value behind it.
Test branch names containing `/`.

**M7. Narrow the fail-closed change and correct its reason.** *(ZO-03, ZO-08, CR-02, IZ-05, IR-22 in
part)* As written it would withhold segments with no file (the description, search results, the
file list) and change unstacked questions. Withhold only a segment that names a path whose whole file
cannot be read at its commit, through the commit handles the question already holds. Keep it in S5.
The stated reason describes today's code wrongly (today's tools read from a commit already held, and
selections already refuse); state the real case, a tip excerpt whose archive was evicted.

**M8. Keep the whole-stack identity, and set the trigger for a non-pausing mode.** *(ZO-02)* Every
push to any layer pauses every reader of the stack, including each new layer an agent adds on top.
Stage 8 rejects the per-layer chained identity (more machinery than the evidence asks for) but asks
for a number: build the non-pausing mode when `stack_changed` exceeds a stated rate per reader-hour.

**M9. Defer what has no evidence yet.** *(ZO-06, ZO-07, CO-06, CR-14, CR-19, CR-23, IR-37)* The
combined view's gate ("if the Goal 9 logs show use") cannot fail and Goal 9 has no pass mark; its
reading of sandbox §5 is also wrong. Move Goal 6 and S6 to Future Improvements, with the archive
comparison and its hashing. Build the version-free symbol map only if E5 shows the exact lookup
misses. Say how review time per stack is computed from the logs.

**M10. Fix reference group 2's edge cases.** *(CR-11, CO-12, IR-21)* SCIP local symbols carry a path
and must not be joined across commits; say what happens to "already merged" lines at the tip; settle
the remaining open points in S4's algorithm. Keep the tip archive for the text check (reject ZO-09).

**M11. Specify the cache's `Add`, eviction and concurrency.** *(ZO-12, CO-13, CR-17, CR-18, IR-03,
IR-04)* Two readers adding one key leave a stale entry counted in `used`, and evicting it later
deletes the live one (`source/cache.go:187-202`); an `OnEvict` called under the lock deadlocks.
Specify replace-on-add, `OnEvict` outside the lock, one load in flight per key, and composition
outside the GitHub bound with one composition in flight per identity. In-flight Compares hold memory
outside `cacheBytes`: bound it and say so. "The start-up check makes sure one view fits" overstates;
say what it checks.

**M12. Make fallbacks, experiments and fixtures agree.** *(CR-03, CR-13, IZ-02, IR-06, IR-24, IR-27,
IR-38)*
*   One statement of the wrong-label fallback (file-level labels), used everywhere; the unknown-label
    fallback (whole-file reads) needs an ADR, say so.
*   E4's oracle grades an out-of-date layer's inherited lines as that layer's: define the oracle per
    state, or pass only "right or unknown" there, as Goal 3 says.
*   Name a fixture for the plain out-of-date state; fix stack 29's row.
*   `tools/stacklabelcheck` must call `stackmap`, not "compose as the service does".
*   Run E8 before `CompareFiles` is written, not after; give E10 a decision criterion.

**M13. State the cost formula once.** *(CR-05, CO-07, CR-20 in part, IR-19)* The extra-Compare counts
disagree in four places, and "labels cost no further calls" conflicts with re-fetching evicted
Compares. One formula in "The snapshot", referenced elsewhere. The Goal 7 hand check needs log lines
that exist (per-view archive and index counts).

**M14. Close the plan's remaining gaps.** *(IR-07, IR-11, IR-12, IR-13, IR-15, IR-20, IR-22, IR-23,
IR-25, IR-26, ZO-15, IR-34)*
*   Which routes are guarded; the question route's stack behaviour in the HTTP contract.
*   S3 and S4 add the route-table rows and handler tests their gate needs; every Verification Plan row
    cites a test some stage creates.
*   The web API-layer files (`types.ts`, `client.ts`, `examples.test.ts`) in every stage that adds a
    route.
*   The test fake's API in full.
*   S5's data sources and the `File` callback signature.
*   One coordinate rule, stated once.
*   The stage diagram shows S4 to S5 to S6 as parallel, but `gh stack` stacks are chains: order them.
*   `ErrRateLimited` is new (none exists under `internal/`), and `Retry-After` parsing already exists:
    reuse it; place the 503 path.

**M15. Record the drafting decisions and file alternatives correctly.** *(CR-12, CR-21, CR-22)* Link a
record for author decisions made while drafting; give every rejection a trade-off; rename "Risks" as
the critic suggests and add what it misses; refile the misplaced alternatives and add the missing one.

### 🟢 Nit

**N1. Wording, terms and small details.** *(CO-08, CO-14, CO-15, CR-20 in part, CR-24 to CR-27, ZO-11,
ZO-13, ZO-14, IR-28 to IR-33, IR-35, IR-39)* "Retargeted to", not "rebased onto", in "left behind";
stages and experiments in Terms (and no implied E9); point E8 at the 300-file row; one line each for
the CLI, the four permissions, the feedback weeks, SCIP and Cloud Run; keep the question's body field
with a one-clause reason (ZO-11); mention the existing patch parser (ZO-13); move implementation
detail out of the Technical Plan (ZO-14); ADR-0036 lands in S1 with its first code (IR-29); JSON tags,
configuration details, `runs.go` parsing details; grouped wording.

## Fixes to reject or narrow (from Stage 8)

| Finding | Ruling | Why |
| --- | --- | --- |
| Redraw the page from the snapshot (R1 alternative) | Reject | Breaks the two-archive bound |
| Change every pull request's base to `base.ref` | Reject | Breaks Goal 8; only stacked pull requests need it |
| ZO-02's per-layer chained identity and 409 prefetch | Reject | More machinery than the evidence asks for; set a trigger instead (M8) |
| ZO-03's separate fail-closed change before S1 | Reject | Today's code does not leak in the cases it names; keep it in S5, narrowed (M7) |
| ZO-05's git-tree reads for truncated layers | Defer | A default label covers correctness (M3) |
| ZO-09's text check from patches instead of the tip archive | Reject | The author chose the archive check |
| ZO-10's exact labels for an out-of-date layer's own lines | Reject | Labels inherited lines wrongly |

## Traceability matrix

| Raw | Action | Raw | Action | Raw | Action | Raw | Action |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ZO-01 | R1 | CO-01 | R1 | CR-01 | R1 | IR-01 | R2 |
| ZO-02 | M8 | CO-02 | M2 | CR-02 | M7 | IR-02 | R3 |
| ZO-03 | M7 | CO-03 | M3 | CR-03 | M12 | IR-03 | M11 |
| ZO-04 | M4 | CO-04 | M5 | CR-04 | M2 | IR-04 | M11, M6 |
| ZO-05 | M3 | CO-05 | M6 | CR-05 | M13 | IR-05 | M6 |
| ZO-06 | M9 | CO-06 | M9 | CR-06 | M2 | IR-06 | M12 |
| ZO-07 | M9 | CO-07 | M13 | CR-07 | M3 | IR-07 | M14 |
| ZO-08 | M7 | CO-08 | N1 | CR-08 | M1 | IR-08 | R3 |
| ZO-09 | M10 (rejected) | CO-09 | M2 | CR-09 | M5 | IR-09 | M5 |
| ZO-10 | M3 (rejected) | CO-10 | M2 | CR-10 | M4 | IR-10 | R2 |
| ZO-11 | N1 | CO-11 | M1 | CR-11 | M10 | IR-11 | M14 |
| ZO-12 | M11 | CO-12 | M10 | CR-12 | M15 | IR-12 | M14 |
| ZO-13 | N1 | CO-13 | M11 | CR-13 | M12 | IR-13 | M14 |
| ZO-14 | N1 | CO-14 | N1 | CR-14 | M9 | IR-14 | R1 |
| ZO-15 | M14 | CO-15 | N1 | CR-15 | M2 | IR-15 | M14 |
| IZ-01 | M1 | IZ-05 | M7 | CR-16 | M6 | IR-16 | M3 |
| IZ-02 | M12 | IZ-06 | M6 | CR-17 | M11 | IR-17 | R1 |
| IZ-03 | R1 | IZ-07 | M6 | CR-18 | M11 | IR-18 | M3 |
| IZ-04 | M5 | IR-28 | N1 | CR-19 | M9 | IR-19 | M13 |
| IR-20 | M14 | IR-29 | N1 | CR-20 | M13, N1 | IR-24 | M12 |
| IR-21 | M10 | IR-30 | N1 (moot under M9) | CR-21 | M15 | IR-25 | M14 |
| IR-22 | M14, M7 | IR-31 | N1 | CR-22 | M15 | IR-26 | M14 |
| IR-23 | M14 | IR-32, IR-33 | N1 | CR-23 | M9 | IR-27 | M12 |
| IR-34 | M14 | IR-35, IR-39 | N1 | CR-24 to CR-27 | N1 | IR-36 | R3 |
| IR-37 | M9 | IR-38 | M12 | | | | |

## Suggested order of work

1.  R1 to R3 together: they touch `catalog.View`, `pull_view` and the snapshot's construction.
2.  M1, M2, M5 and M6: the snapshot's rules, now as an ordered procedure fed by `base.ref`.
3.  M3, M4, M7, M10 and M11: labels, failure handling, the gateway, references, the cache.
4.  M9 (scope cuts), M12 to M15 and N1: mostly local edits.
5.  A third review round is optional: Stage 8 judged the remaining work local. A Stage 9-only pass
    (implementation readiness) after the edits would confirm R2, R3 and M14.
