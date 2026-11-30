<!-- SPDX-License-Identifier: MIT -->
# Consolidated review: stacked pull requests in the review workspace

*   **Target:** `docs/designs/pr-stacks.md` (commit b7345ba). FeatureRange lines 1-830, DetailedRange
    lines 831-1185.
*   **Mode:** consolidated, all rubrics, Stages 5 to 9 without checkpoints.
*   **GoldfishContext:** `review-workspace.md` and the five `briefs/pr-stacks-*` files, linked from
    the target. No additional context.
*   **Date:** 2026-11-29

## Stage reports

| Stage | Reviewers | Status | Findings (Blocker / Major / Nit) | Report |
| --- | --- | --- | --- | --- |
| 5. Initial zoom out | `egm-zoom-out`, `egm-inventive-catalyst` | completed | 0 / 8 / 13 | [`zoom_out_report.md`](zoom_out_report.md) |
| 6. Comprehension | `egm-comprehension` (target only) | completed | 0 / 13 / 10 | [`comprehension_report.md`](comprehension_report.md) |
| 7. Critic | `egm-design`, `egm-structural`, `egm-style` | completed | 1 / 21 / 22 | [`critic_report.md`](critic_report.md) |
| 8. Intermediate zoom out | `egm-zoom-out` | completed | 1 / 4 / 1 (new) | [`intermediate_zoom_out_report.md`](intermediate_zoom_out_report.md) |
| 9. Implementation readiness | `egm-implementation-readiness`, `egm-codebase-details`, `egm-style` | completed | 5 / 25 / 12 | [`implementation_readiness_report.md`](implementation_readiness_report.md) |

No reviewer failed or needed a retry.

## Verdict

**Revise before building.** Stage 8 found that all five shape choices hold: one page per layer, a
browser snapshot checked by the service, labels composed in the service, references through the
tip's index, and a commit per excerpt. No simpler shape removes more findings than it adds.

What does not hold yet:

*   **Goal 3 ("a label is never a wrong layer") is not met by the composer as specified.** It applies
    each layer's patch on top of the layer below without checking that the patch starts there. That
    fails for out-of-date layers (including files they never touched), for layers left behind by a
    failed rebase, and after merge-commit merges. E4, the only gate on wrong labels, tests none of
    those states.
*   **One input choice causes the largest group of findings.** Labels and the page's file list are
    read by pull request number (`/pulls/N/files`), and the layer base commit comes from `base.sha`,
    while the snapshot already makes a Compare per layer addressed by commit pair. Using that
    Compare's files and merge base removes about 15 findings and four parts of the design.
*   **Stack-wide routes have no defined source for the snapshot's data**, and a 409 cannot say which
    layers moved from a hash.
*   **The secret scan fails open** for an excerpt whose whole file cannot be read at another commit.

## Action items

### 🔴 Blocker

**A1. Read every layer input from the snapshot's Compare, by commit pair.**
*   Make the snapshot's Compare(reference...layer head) return files with patches, and keep them.
    GitHub's compare is three-dot, so its files are the layer's own change and its merge base is the
    layer base commit.
*   Drop `/pulls/N/files` for labels, the two-check pin, `Guard.Fresh`, `ListFilesWithPatches`, the
    second `base.sha` Compare, and `base.sha` from the snapshot rules. Cache Compare results by commit
    pair.
*   Define the reference for every layer, the bottom one included (the trunk tip). State the case
    where the reference equals the base.
*   A layer page's file list comes from that Compare, or from comparing the two archives the page
    already holds. `CodeView` reads the snapshot's commits. On a stacked page, `pull_view` is asked
    for title and body only.
*   GitHub's compare lists at most 300 files: above that, label the layer "unknown: too many files for
    GitHub's compare". `per_page` on compare limits files, so the call must ask for enough per page.
*   Correct the Alternatives entry at lines 615-621: its "shows the lower layer's commits reversed"
    argument describes a two-dot diff.
*   One sandbox check settles what is left: force-push an amended lower layer and see which merge base
    GitHub's own diff for the layer above uses.

**A2. Make label composition correct in every stack state, or say "unknown".**
*   State the chaining invariant: a layer's patch is applied only when its starting commit is the
    composed state's commit.
*   **Out of date** (IZ-02): one extra Compare(layer base commit...current head of the layer below)
    per out-of-date layer. Every file in it is "unknown: #N is out of date with the layer below" at
    #N's head and every head above, whether or not #N touched it. Count the call in Goal 7.
*   **Left behind** (failed rebase): Compare(trunk...head) gives GitHub's list. Files in it and not in
    the reference Compare are "already merged (#N)". Do not apply the merged layer's patch on top.
*   **Merge-commit merges** (IZ-04): a merged neighbour is left behind only if its recorded head is an
    ancestor of this layer's head and not of the trunk merge base. Otherwise its lines are "in the
    trunk".
*   **No patch** (IZ-01): any file with no patch and a status other than `renamed` is unknown. Do not
    trust `changes`, which GitHub sets to 0 when it drops patches. Carry a pure rename's labels to the
    new path.
*   **The tip when a layer is out of date**: qualify the Tip definition, and say what references
    above, the combined view and assistant reads at the tip show in that state.
*   **References above**: keep only uses whose label is above #N, so nothing is listed twice. Goal 4
    reads "opening at the tip".
*   Say what the label list stores and what the fit check compares, so a reader can follow how the
    guarantee holds.

**A3. Define how a stack-wide route gets the snapshot, and what a 409 says.**
*   When the identity matches, the service rebuilds the snapshot from the guard's own `GET
    /stacks/{n}` read plus the Compares cached by commit pair. No new state, no request body.
*   On a mismatch, the 409 returns GitHub's current (number, state, head) list, and the browser works
    out which layers moved.
*   "A question that names the stack" becomes a request field, set by the browser on every stack page.
*   The assistant's layer description and file list come from the rebuilt snapshot and the cached
    Compare, not from "the snapshot" as the browser holds it, which has neither.

**A4. Fail closed in the gateway when a file at another commit cannot be read.** *(Raised from
Major: it breaks the security claim in Goal 5 and at line 771.)* Withhold any segment whose whole
file cannot be read, and log why (`gateway.go:307-309, 549-552` skip the scan today). Do not pin
commits in the cache to avoid eviction; withholding is enough.

**A5. State pull request #43 as a prerequisite.** `PullRequest.Stack` exists on `fix/stacked-pr-base`
(#43), not on `main`. S1 must say it starts after #43 merges, or add the field itself. As written,
S2 does not compile on this branch.

### 🟡 Major

**B1. Make the memory bound honest.**
*   Limit the assistant's `layer` argument to the question's layer or "tip" in this version, and
    answer CUJ 3 from the tip plus `layer_of`. That removes the fourth archive and the third index. If
    the full `layer` argument stays, restate Goal 7 and the start-up check.
*   Composition runs under the small-load bound and stores its result through a new cache `Add`. It
    must not take one of `Get`'s two archive load slots.
*   Say whether the bound is per view or per service, and that label data shares the cache's
    headroom. Keep the single start-up check.

**B2. Drop the `maxLayers` window.** A stack longer than the limit shows today's page with one line
of explanation. Removes `Window`, `Omitted`, the fifth unknown case, and the contradiction with CUJ 7.
Note the cost in calls per layer; no ceiling.

**B3. Count the cost of pushes, and draw the first diff without waiting.**
*   Say in Decision 3 and its Alternatives that labels, references above and questions pause on every
    push. Measure how often with `stack_changed` before building a mode that does not pause.
*   Draw from `pull_view` at once, as today. When the snapshot arrives, show the stack-changed notice
    if its head for this layer differs.
*   Recount calls: 2.4 per layer was measured on a different set of calls. Give the cost of a reload.
*   Set a maximum wait for `Retry-After` (parsing already exists). CUJ 4's bound is about 75 seconds,
    not 60.

**B4. Sequencing and evidence.**
*   One sentence on why the work does not wait for the trial ADRs, and make S6 conditional on Goal 9
    data.
*   A source for "stacks of 50 layers"; tie the combined view to a stated problem; a baseline for
    Goal 9.

**B5. Make the verification able to fail.**
*   E4 fixtures: sandbox stack 16 (left behind), stack 13 in its §2 state (out of date), and a stack
    merged with a merge commit. Define the oracle per state, or count only "unknown" as a pass in
    those files. Give the pass mark a denominator and the blame range.
*   Goal 2's check compares the file list with the fake's `/pulls/N/files`; after A1 it is no longer
    tautological, keep it.
*   S6's list will not equal `git diff --name-status` (renames, marks): state the comparison.
*   "Existing tests unchanged" cannot hold where routes change; say which change. The read-only route
    walk the plan cites does not exist; add it or drop the claim.
*   Give each hand check and experiment a procedure and an owning stage.

**B6. Close the implementation plan's open contracts.**
*   HTTP error contract for every new route; JSON wire shapes and tags for every new type; whether
    line ranges are inclusive.
*   How the service knows stacks are enabled, and who sets `StackUnavailable`.
*   The test fake's routes and switches in full; the files each stage is missing; log lines and the
    Goal 7 and 9 measures assigned to stages.
*   The per-stage gate runs the web tests too; fix the build order; S1 must not list a package that
    only exists from S2; test files marked "Modify" that do not exist become "Create".
*   Conversation and stack context kept across layer moves (S5); the remaining assistant gaps
    (IR-27).
*   Each ADR's "Implemented by"; the test for "standard library only".
*   The example configuration must not contradict the Goal 8 check (it enables stacks while Goal 8
    tests it without).

**B7. Ground the document in the clauses it narrows.** Quote, where used, the four clauses being
narrowed: ADR-0031, the navigation rule (`review-workspace.md:355`), `review-workspace.md:349`, and
ADR-0030. ADR-0038 cites an ADR-0031 phrase that is not in ADR-0031; cite the actual text. "Amended"
contradicts "narrows" and "not edited"; use one word. No full "Existing system" section.

**B8. Alternatives and risks.**
*   Add method (c), composing Compare patches, which the document leaves out and A1 adopts, and an
    alternative for Decision 8.
*   Give each rejection a trade-off; link the brief's "Decisions made" once as the source for author
    decisions.
*   `base.sha` equality was not "refuted by measurement"; say it was unreliable.
*   A short Risks table pointing to existing text.

### 🟢 Nit

**N1. Wording, terms and structure.** Define the review lenses and experiment IDs, or link them.
Rename "reference" (commit) and the `open` parameter. `MergedBase` → `AlreadyMerged`. One term each for
the merged layer and the open layer left behind. Define when up-to-date is unknown. Describe the
fixture stacks in one line each; expand "(API notes)". Move Additional Resources and Future
Improvements out from under Non-Functional Requirements. Fix the split `AtLayer References` line,
invalid pseudo-Go, the `per_page=1` comment, the untestable "390 points", the gutter wording against
Goal 3, vague amounts, duplicated rules, tense and line-wrap slips, link the references, and keep the
diagram's columns apart.

## Fixes to reject or narrow (from Stage 8)

| Finding | Ruling | Why |
| --- | --- | --- |
| ZO-01 (cache the snapshot in the service, or no 409) | Narrow | Reverses the author's Decision 3; after A1 the guard's check is cheap. Keep the 409, return the current list (A3). |
| ZO-02 (two input paths with fallback to `/pulls/N/files`) | Narrow | One path; above 300 files, "unknown". |
| ZO-04 (a rules test that cache keys are never pull request numbers) | Narrow | Accept caching by commit pair; drop the test. |
| ZO-05 (public cache `Put`, or `Get` skipping the slot) | Narrow | Only an `Add`; do not change `Get`'s slot rule. |
| ZO-06 (serve a layer read from another archive) | Reject | Ties the secret scan to the label logic. Limit `layer` instead (B1). |
| ZO-08 (a usage gate after S2 or S3) | Narrow | One sentence, and S6 conditional on Goal 9 data. |
| ZO-10 (split enablement, runtime memory guard) | Reject | More states to test; the example passes the check. |
| ZO-11 (ETags, E9) | Reject | Premature; the guard costs one call per 15 s per stack. |
| CR-01 part 4 (keep added lines' text) | Narrow | Text only during composition, not in the cache. |
| CR-05 (compare drawn hunks with patches) | Reject | After A1, Goal 2's existing check can fail. |
| CR-06 (pin files pages through `blob_url`) | Reject | Depends on GitHub's URL format; A1 removes the need. |
| CR-07 (also pin commits against eviction) | Narrow | Withholding is enough. |
| CR-12 (two-phase snapshot route) | Reject | A second protocol; draw from `pull_view` at once (B3). |
| CR-13 (define tip and identity under a window) | Reject | Drop the window (B2). |
| CR-18 (a `maxLayers` ceiling) | Reject | A cost note is enough. |
| CO-12 (a full "Existing system" section) | Narrow | Quote the four clauses where used (B7). |

## Traceability matrix

| Raw finding | Action | Raw finding | Action | Raw finding | Action |
| --- | --- | --- | --- | --- | --- |
| ZO-01 | B3 | CO-01 | A3 | CR-01 | A2 |
| ZO-02 | A1 | CO-02 | A3 | CR-02 | B1 |
| ZO-03 | A3 | CO-03 | A2 | CR-03 | A1 |
| ZO-04 | A1 | CO-04 | A1 | CR-04 | A1 |
| ZO-05 | B1 | CO-05 | B1 | CR-05 | A1 |
| ZO-06 | B1 | CO-06 | B2 | CR-06 | A1 (fix rejected) |
| ZO-07 | A3, A1 | CO-07 | A2 | CR-07 | A4 |
| ZO-08 | B4 | CO-08 | A1 | CR-08 | B8 |
| ZO-09 | B2 | CO-09 | A3 | CR-09 | B8 |
| ZO-10 | B1 (fix rejected) | CO-10 | A2 | CR-10 | A2 |
| ZO-11 | B3 (fix rejected) | CO-11 | A2 | CR-11 | B3 |
| ZO-12 | A1 | CO-12 | B7 | CR-12 | B3 |
| ZO-13 | B3 | CO-13 | A1 | CR-13 | B2 |
| ZO-14 | A5 | CO-14 | N1 | CR-14 | B8 |
| ZO-15 | B3 | CO-15 | N1 | CR-15 | N1 |
| ZO-16 | N1 | CO-16 | B3 | CR-16 | A1 |
| ZO-17 | B4 | CO-17 | N1 | CR-17 | B3 |
| ZO-18 | B5 | CO-18 | B6 | CR-18 | B4, B2 |
| ZO-19 | N1 | CO-19 | N1 | CR-19 | B3 |
| ZO-20 | B4 | CO-20 | A5 | CR-20 | N1 |
| ZO-21 | N1 | CO-21 | B1 | CR-21 | N1 |
| IZ-01 | A2 | CO-22 | N1 | CR-22 | B8 |
| IZ-02 | A2 | CO-23 | N1 | CR-23 | A3 |
| IZ-03 | A1 | IR-01 | A5 | CR-24 | A2 |
| IZ-04 | A2 | IR-02 | A3 | CR-25 | B4 |
| IZ-05 | B5 | IR-03 | A1 | CR-26 | A2 |
| IZ-06 | A1 | IR-04 | A2 | CR-27 | N1 |
| IR-16 | B6 | IR-05 | A3 | CR-28 | B3 |
| IR-17 | B6 | IR-06 | A3 | CR-29, CR-30 | N1 |
| IR-18 | B6 | IR-07 | A2 | CR-31 | B7 |
| IR-19 | B6 | IR-08 | B2 | CR-32 to CR-44 | N1 |
| IR-20 | B5 | IR-09 | B6 | IR-31 | B6 |
| IR-21 | B6 | IR-10 | B6 | IR-32 | B6 |
| IR-22 | B5 | IR-11 | B6 | IR-33 | N1 |
| IR-23 | B5 | IR-12 | B6 | IR-34 | A1 |
| IR-24 | B5 | IR-13 | A1 | IR-35 | N1 |
| IR-25 | A2 | IR-14 | B3 | IR-36 | B6 |
| IR-26 | B7 | IR-15 | B1 | IR-37 | B6 |
| IR-27 | B6 | IR-28 | N1 | IR-38 | B6 |
| IR-29 | N1 | IR-30 | N1 | IR-39, IR-40 | N1 |
| IR-41 | B5 | IR-42 | N1 | | |

## Suggested order of work

1.  Merge pull request #43 (A5).
2.  Run the one sandbox check in A1 (which merge base GitHub's own diff uses after a lower layer is
    amended), and add a merge-commit-merged stack to the sandbox for A2 and B5.
3.  Revise the Technical Plan for A1 to A4 together: they rewrite the same sections (the snapshot,
    the guard, layer labels, the assistant).
4.  Then B1 to B8 and N1, mostly local edits.
5.  Re-run the review on the revised document; this pass found three Blockers in the label design
    that the drafting session did not.
