# Intermediate Zoom Out Report (Stage 8)

**Target:** `docs/designs/pr-stacks.md` (lines 1-1185)
**Stage reports audited:** `zoom_out_report.md` (ZO-), `comprehension_report.md` (CO-), `critic_report.md` (CR-)
**Standard:** `zoom-out-standard.md`

## Reviewer Status

| Reviewer | Status |
| --- | --- |
| `egm-zoom-out` (intermediate, single instance) | completed |

The reviewer read the persona, the standard, the whole target, all three stage reports, the concepts brief, the sandbox results, the API notes, and round-2 goldfish findings B2, M1-M3 and M15-M16. It did not read round-1 goldfish findings, and none of its conclusions depend on them. It checked these code claims against the tree:

- `catalog/pulls.go:79,83`: today's page calls `Compare(pr.Base.SHA, head)` and `ListFiles(number)`.
- `ghclient/stream.go:130`: Compare is three-dot (`base...head`).
- `source/cache.go:115,150,187`: `Get` takes a load slot, and `add` is unexported.
- `gateway.go:65,307,549`: the whole-file secret scan is skipped when `File` returns not-ok.
- `internal/model/interactions.go:370`: `retryAfter` exists.
- `client.go`: has no `Stack` field, so pull request #43 is not in this tree.

The synthesizer spot-checked lines 396-431 of the target and §5 of the sandbox results (lines 150-165). Both match what the reviewer cites.

## Verdict: shape holds with changes

All five shape choices survive the earlier findings:

- one page per layer;
- a browser snapshot checked by the service;
- labels composed in the service from GitHub patches;
- references through the tip's index;
- a commit per excerpt.

No simpler shape removes more findings than it adds.

One input choice causes the three largest clusters (C1, C3, C4). The design reads label inputs and the page's file list by pull request number, from `/pulls/N/files` (lines 400, 405). It takes the layer base commit from the recorded `base.sha` (lines 249, 330-332). But the snapshot already makes a Compare for each layer, and that Compare is addressed by a pair of commits (line 324).

The fix is to keep that Compare's files and use its merge base. That removes about 15 earlier findings and deletes these parts of the design:

- the two-check pin (lines 405-410);
- `Guard.Fresh` (line 959);
- `ListFilesWithPatches` (line 868);
- the second `base.sha` Compare (lines 330-332).

The composer still needs two more things: an explicit chaining rule (CR-01), and handling for two wrong-label cases the earlier stages missed (IZ-02, IZ-04). Without them, Goal 3's promise that a label is never a wrong layer (lines 96-97) does not hold. E4, the test meant to catch wrong labels, would not notice, because its fixtures cover none of these cases (IZ-05).

## Root-cause clusters

### C1. Label inputs and the page's file list are read by pull request number, while everything else is read by commit

- **Underlying problem:** `/pulls/N/files` answers for GitHub's current head (line 405), and `pull_view` still calls `ListFiles(number)` (`pulls.go:83`). The snapshot's Compares are addressed by a pair of commits (line 324), but they strip the files with `per_page=1` (line 866). This one choice causes:
  - the pin;
  - the livelock when pushes keep arriving;
  - a second fetch of label data;
  - no way to cache by commit pair;
  - a page that mixes data from two moments.
- **Covers:** ZO-02, ZO-04, ZO-07 (file-list half), ZO-12, CO-08 (partly), CO-13, CR-05, CR-06, CR-08 (method (c) half), CR-11 (retry and livelock half).
- **Fix direction:** take labels and the page's file list from the snapshot's Compare(reference...head), with files, cached by commit pair.

### C2. Stack-wide routes get only a hash, and nothing says how the service gets the snapshot's data back

- **Underlying problem:** the header carries only `<number>:<identity>` (line 373). Labels need more than that (lines 399-403):
  - the layer base commits;
  - which layers are merged, and how;
  - the tip;
  - the trunk merge base.

  The 409 cannot say which layers moved (lines 379-380). "A question that names the stack" is never defined (lines 281, 494, 503).
- **Covers:** ZO-03, CO-01, CO-02, CO-09, CR-23, ZO-07 (description half).
- **Fix direction:** when the identity matches, the service rebuilds the snapshot from the guard's own `GET /stacks/{n}` read plus the cached Compares. On a mismatch, the 409 returns the current (number, state, head) list.

### C3. The layer base commit and the reference rule rest on `base.sha` and an incomplete set of cases

- **Underlying problem:** Decision 2 (line 249) uses `base.sha`, and nobody knows when GitHub refreshes it (sandbox §2). The reference Compare's merge base (line 324) already is GitHub's diff start (IZ-03). The list of cases has holes:
  - the bottom layer has no reference;
  - the case where the two commits are equal is never stated;
  - after a merge-commit merge, "the merged neighbour's head is an ancestor" is wrongly read as a failed rebase (IZ-04).
- **Covers:** CR-03, CR-04, CR-16, CR-22, CO-04, CO-17, CO-19 ("reference" half), IZ-03, IZ-04.

### C4. Composition assumes each layer's patch applies to the head of the layer below, and nothing checks or enforces that

- **Underlying problem:** lines 413-415 apply the patches in order. That assumption fails in three cases:
  - a left-behind layer: GitHub's list for #15 includes #14's `config.ts`;
  - an out-of-date layer: wrong for the files it touched, and also for files it did not touch (IZ-02);
  - a merge-commit merge (IZ-04).

  The fit check (lines 416-417) compares line numbers only against the label list, so it rarely fires. "No patch" detection relies on a field that sandbox §5 shows is unreliable (IZ-01). E4 exercises none of these cases (IZ-05).
- **Covers:** CR-01, CO-07, CO-11, CR-24, CR-26, IZ-01, IZ-02, IZ-04, IZ-05.

### C5. "The tip contains every open layer's changes" is false once a layer is out of date

- **Underlying problem:** lines 49 and 589 say the tip holds every open layer's changes. But CUJ 6 (lines 219-224) treats an out-of-date layer as a normal state. These features do not say what they show in that state:
  - references above (lines 455-461);
  - the combined view (lines 510-512);
  - assistant reads "at the tip" (line 499).
- **Covers:** CO-03, CR-10, CO-10 (the "opening at the tip" wording half). It shares its root with IZ-02.

### C6. The memory bound versus the assistant's layer tools and a shared cache

- **Underlying problem:**
  - Goal 7 and line 528 promise three archives, but the row at line 525 adds a fourth.
  - `find_references` with a `layer` argument needs a third index (line 498), while the start-up check sizes for two (lines 301-302).
  - Composition would run inside `Cache.Get`'s load slot.
  - More reads across commits mean more files the gateway cannot read, and today the gateway then skips the whole-file secret scan.
- **Covers:** ZO-05, ZO-06, ZO-10, CO-05, CO-21, CR-02. CR-07 sits next to this cluster: C6 makes it happen more often, but it is a separate security gap (see Standalone below).

### C7. The `maxLayers` window

- **Underlying problem:** CUJ 7 (lines 226-233) contradicts lines 349-351. Under a window:
  - the tip and the identity are undefined;
  - lines from omitted lower layers would start as "in the trunk", which is a wrong label.
- **Covers:** ZO-09, CO-06, CR-13, CR-18 (ceiling half).
- **Fix direction:** drop the window (see ZO-09 below).

### C8. The cost of pushes during review is under-counted: pauses, calls and latency

- **Underlying problem:**
  - The guard pauses features on every push (lines 385-387), which goes against the reason given at line 641.
  - Every reload rebuilds everything.
  - The 2.4-calls-per-layer figure measured a different set of calls.
  - The first diff waits for the whole snapshot.
- **Covers:** ZO-01, ZO-11, ZO-15, CR-11 (budget half), CR-12, CR-17, CR-19, CR-28, CO-16.

### C9. Sequencing and evidence

- **Underlying problem:**
  - The work does not wait for the trial ADRs, and the document gives no reason or gate (line 255).
  - The 50-layer figure has no source (line 77).
  - The combined view is not tied to a stated problem.
  - Goal 9 has no baseline.
  - Pull request #43 is not stated as a prerequisite.
- **Covers:** ZO-08, ZO-14, ZO-17, ZO-20, CO-20, CR-08 (Decision 8 half), CR-18 (source half), CR-25.

### C10. Wording, terms and document structure

- **Underlying problem:** these change no behaviour. Each can be fixed in place.
- **Covers:** ZO-13, ZO-16, ZO-18, ZO-19, ZO-21, CO-12, CO-14, CO-15, CO-18, CO-22, CO-23, CR-09, CR-14, CR-15, CR-20, CR-21, CR-27, and CR-29 to CR-44 (CR-23 belongs to C2).

### Standalone: CR-07

The secret scan fails open: when the whole file cannot be read at another commit, the scan is skipped (`gateway.go:307,549`). This is a real security gap, separate from the clusters above.

## Fixes to reject or narrow

### ZO-01: narrow

- **What it proposes:** either (a) the service caches the snapshot and the browser holds only the identity, or (b) no 409 at all. Option (b) means staleness sent as response metadata, a graded notice, a per-layer "what changed" Compare, and handling for "Comment on GitHub".
- **Why narrow it:**
  - Both options reverse the author's Decision 3 (line 250).
  - Option (b) needs the full snapshot on every request.
  - Option (b) would also compose labels for replaced commits that GitHub may no longer serve (E6, lines 541-544).
  - Once C1 is fixed, the guard's only job is to answer "is this still the current stack?", and that check is cheap.
- **Do instead:**
  - Keep the 409, and make it return GitHub's current (number, state, head) list. This also fixes CO-01.
  - In Alternatives (lines 638-643), say plainly that features pause on every push.
  - Use the existing `stack_changed` log (line 560) to measure how often pauses happen before building a mode that does not pause.

### ZO-02: narrow

- **What it proposes:** Compares by commit pair with patches, with a fallback to `/pulls/N/files` plus the pin above 300 files, and tests that both paths give the same labels.
- **Why narrow it:** two input paths keep the pin alive and double the tests.
- **Do instead:** use one path. Above GitHub's 300-file compare limit, label the layer "unknown: too many files for GitHub's compare". Build the page's file list by comparing the two archives with S6's `CombinedFiles` (lines 1146-1148). The page holds those archives anyway (line 523).

### ZO-04: narrow

- **What it proposes:** caching by commit pair, plus a rules test that cache keys are never pull request numbers.
- **Do instead:** accept the caching. Drop the rules test, because it polices a convention that a single package owns.

### ZO-05: narrow

- **What it proposes:** a public `Add`/`Put` on the cache, or letting `Get` skip the load slot.
- **Do instead:** accept only the minimum. Composition runs under the small-load bound (line 532) and stores its result through a new `Add`. Do not change `Get`'s slot rule, because the sizing guide relies on it (`cache.go:41-47`).

### ZO-06: reject

- **What it proposes:** content-equivalence routing, meaning a read at layer K is served from another archive and stamped with K's commit.
- **Why reject it:**
  - It makes the secret scan's correctness depend on the label and file-list logic, the most fragile part of the design.
  - It needs new ADR text.
- **Do instead:** in this version, limit the `layer` argument to the question's layer or "tip". Answer CUJ 3 (lines 192-197) from the tip plus `layer_of`. This removes the fourth archive and the third index. If the author keeps the full `layer` argument, Goal 7 must be restated honestly.

### ZO-08: narrow

- **What it proposes:** a usage gate after S2 or S3.
- **Do instead:** require one sentence on why the work does not wait for the trial ADRs (line 255), and make S6 conditional on Goal 9 data. Do not invent a second feedback-week process.

### ZO-09: accept, in preference to CR-13

Drop the window. For a stack longer than the limit, show today's page with one line of explanation. This removes `Window`, `Omitted` and the fifth unknown case (line 427), and it fixes CUJ 7.

### ZO-10: reject

- **What it proposes:** split enablement plus a runtime guard on actual memory use.
- **Why reject it:** it adds partial-feature states to test. The shipped example passes the start-up check (`examples/workspace.config.yaml:31-34`), and real archives are about 2.2 MB.
- **Do instead:** keep the single check, and note that label data shares the headroom.

### ZO-11: reject

- **What it proposes:** ETag/`If-None-Match` and E9.
- **Why reject it:** premature optimisation. The guard costs at most one call per 15 seconds per stack (line 393).

### ZO-16: narrow

Give each fixed value a one-line reason. Do not turn the concurrency bound into a setting.

### CR-01: accept parts 1 to 3, extend part 3, narrow part 4

CR-01 proposes four things:

1. the chaining invariant;
2. left-behind labels taken from the reference Compare;
3. one extra Compare per out-of-date layer;
4. keeping the text of added lines.

Accept parts 1 to 3, and extend part 3 to files the layer did not touch (IZ-02). Narrow part 4: hold line text only during composition, and keep it out of the cached result.

### CR-02: narrow

Accept making the numbers agree. Drop "add composition memory to the sizing rule" until E10 measures memory. Deduplicating by identity is enough for now.

### CR-05: reject the proposed method

- **What it proposes:** compare the drawn hunks with GitHub's patches.
- **Why reject it:** once the page's list no longer comes from `/pulls/N/files` (C1), Goal 2's existing check, that the list equals the fake's `/pulls/N/files`, can fail. That makes the existing check meaningful again, so no new check is needed.

### CR-06: reject

- **What it proposes:** pin each files page through its `blob_url`.
- **Why reject it:** it depends on GitHub's URL format, and C1's fix removes the problem.

### CR-07: narrow

Accept withholding any segment whose whole file cannot be read, and logging why. Reject "hold commits so they cannot be evicted": withholding is enough.

### CR-09: narrow

One link to the brief's "Decisions made" section (`concepts_brief.md:435-451`) is a sufficient source. Fix the reasons that name no trade-off (lines 604, 636, 643, 661).

### CR-11: narrow

Once Compares are cached by commit pair, a one-line estimate of the cost of pushes is enough. Add a maximum wait for `Retry-After`.

### CR-12: reject the two-phase route

- **What it proposes:** a two-phase snapshot route.
- **Why reject it:** it is a second protocol.
- **Do instead:** draw from `pull_view` at once, as today. When the snapshot arrives, show the stack-changed notice if its head for this layer differs. This is round 2's M3 recommendation.

### CR-13: reject

Do not define the tip and identity under a window. Drop the window instead (ZO-09).

### CR-14: narrow

A short Risks table that points to existing text is fine. Do not restate whole sections.

### CR-18: reject the ceiling

Do not add a `maxLayers` ceiling. A cost note is enough.

### CO-12: narrow

Quote the four clauses being narrowed where the document uses them: ADR-0031, ADR-0034 (`review-workspace.md:355`), `review-workspace.md:349`, and ADR-0030. Do not add a full "Existing system" section.

## Real gaps vs wording

### Comprehension findings (CO-)

| ID | Class | Note |
| --- | --- | --- |
| CO-01 | gap | |
| CO-02 | gap | |
| CO-03 | gap | |
| CO-04 | gap / wording | Gap for the bottom layer and the equal case; the terms half is wording |
| CO-05 | gap | |
| CO-06 | gap | |
| CO-07 | gap | |
| CO-08 | gap | Only while `base.sha` stays the source; goes away under C1 and C3 |
| CO-09 | gap | Small |
| CO-10 | gap / wording | Gap for duplicate uses (keep only labels above N); the Goal 4 phrase is wording |
| CO-11 | gap | |
| CO-12 | wording | |
| CO-13 | gap | |
| CO-14 | wording | |
| CO-15 | wording | |
| CO-16 | wording | |
| CO-17 | wording | Say "a Compare failed" |
| CO-18 | plan gap | Nit |
| CO-19 | wording | |
| CO-20 | wording | |
| CO-21 | gap | Tied to C6 |
| CO-22 | wording | |
| CO-23 | wording | |

### Critic findings (CR-)

| ID | Class | Note |
| --- | --- | --- |
| CR-01 | gap | Blocker |
| CR-02 | gap | |
| CR-03 | gap | |
| CR-04 | gap | |
| CR-05 | gap | |
| CR-06 | gap | Goes away under C1 |
| CR-07 | gap | |
| CR-08 | gap / wording | Gap for method (c); Decision 8 half is wording |
| CR-09 | wording | |
| CR-10 | gap | |
| CR-11 | partly gap | Retries and maximum wait are the gap; the rest is wording |
| CR-12 | gap | |
| CR-13 | gap | |
| CR-14 | wording / structure | |
| CR-15 to CR-22 | wording | |
| CR-23 | gap | |
| CR-24 | gap | Nit |
| CR-25 | gap | Nit; logging stack membership even when the feature is off costs nothing |
| CR-26 to CR-44 | wording | |

## Shape assessment

### One page per layer: holds

The page is today's page drawn at the snapshot's commits (lines 357-360). Decision 2 rests on the fact that today's page already draws one layer's diff. No finding attacks the per-layer page. The page findings (CO-13, CR-05, CR-12) are about where the inputs come from and how long the first diff takes.

### A browser snapshot checked by the service: holds, with a simpler check

Today the guard does two jobs:

1. it pins `/pulls/N/files` (lines 405-410);
2. it answers "is this still the current stack?".

C1's fix removes the first job. For the second, when the identity matches, the service can rebuild the snapshot from the guard's own `GET /stacks/{n}` read plus the Compares cached by commit pair. That closes C2 without new state and without a request body.

The reviewer also considered the earlier zoom-out alternative of having no snapshot object (lines 591-597). It removes only the `sessionStorage` lifecycle, a small module that copies `closed.ts`. It does not remove C1, C3 or C4, and it brings back labels and diffs from different moments. So it is not the simpler option.

### Labels composed in the service from GitHub patches: holds, with a different input

The input should be Compare(reference...head) with files. GitHub's compare is three-dot, so in every case except a left-behind layer:

- its files are exactly the layer's own change;
- its `merge_base_commit` is the layer base commit.

For a left-behind layer, make Compare(trunk...head). It gives GitHub's file list. Files in it that are not in the reference Compare are "already merged (#N)". This is method (c), which the document leaves out (CR-08).

This input removes:

- the pin and `Fresh`;
- the livelock (C1);
- the second `base.sha` Compare (C3);
- the left-behind mislabel (part of C4).

It also makes caching by commit pair natural (ZO-04). The cost is GitHub's 300-file cap on compares, handled as described under ZO-02.

The reviewer weighed two other options:

- **Composing in the browser.** It removes ZO-05 and the ADR-0036 narrowing, but none of C4's correctness problems, and every reader would download all the patches.
- **File-level labels first, line-level labels after E4.** It removes all of C4, but it reverses the author's decision to label lines (`concepts_brief.md:440`). Keep it as a fallback in case E4 fails on the fixtures IZ-05 adds. Do not make the change now.

### References through the tip's index: holds

The symbol join (lines 455-458) is sound. It needs two fixes:

- group 2 keeps only uses whose label is above N (CO-10);
- when any layer above N is out of date, group 2 says so (C5).

### A commit per excerpt: holds

The change is small and well placed: `Segment.SHA` and `File(sha, path)` (lines 484-488).

The alternative, Option A, runs the assistant at the tip (lines 719-725). It avoids ADR-0038, but selections would have to be restamped or refused. It removes no memory finding either, because the tip archive is loaded anyway.

Two changes are needed:

- fail closed when the whole file cannot be read (CR-07);
- optionally, limit `layer` to the question's layer or "tip" (ZO-06, narrowed). This removes C6's fourth archive and third index.

## New findings

### IZ-01. "No patch" detection trusts a field GitHub sets to 0 when it drops patches - Severity: Major

- **Reviewer lens:** `egm-zoom-out`
- **Affected scope:** lines 423, 868-871
- **Issue:** the design adds `Changes int` "to tell an empty patch from an omitted one". But in the one measured case of dropped patches, GitHub also reported `changes: 0`. So an added file whose patch GitHub dropped would read as an empty file, not as "unknown".
- **Evidence:** sandbox §5, lines 155-158: "about 100 files with no patch and `changes: 0`, all with status `added`". Sandbox lines 161-163: treat "no patch, 0 changes, status not `renamed`" as unknown.
- **Suggested change:**
  - Label any file with no patch and a status other than `renamed` as "unknown: GitHub sent no patch". A truly empty file has no lines, so nothing is lost.
  - Drop `Changes`.
  - For a pure rename, carry its label list over to the new path (CR-24).

### IZ-02. An out-of-date layer gives wrong labels at its own head and every head above, even in files it never touched - Severity: Blocker

- **Reviewer lens:** `egm-zoom-out` (clusters C4, C5)
- **Affected scope:** lines 413-415, 425, 429-430, 432-434, 510-512
- **Issue:** an example shows the failure:
  1. #11 gains a new commit that changes `pricing.ts`, and #12 is not rebased (sandbox §2, CUJ 6).
  2. The composer applies #11's current patch, so its label list for `pricing.ts` describes #11's new head.
  3. #12's head and the tip still hold the old `pricing.ts`.

  So in the combined view, in references above and in `layer_of`, the labels for `pricing.ts` sit on the wrong lines. The same happens to any layer above #12 whose own change touches `pricing.ts`.
- **Evidence:**
  - Line 415: "After layer N, the list holds the label of every line of the file at layer N's head." That is false in this case.
  - The unknown table at line 425 only covers files the out-of-date layer touched.
  - Lines 429-430 only claim exact labels for files no layer below touched. That leaves files changed below, but not touched by the out-of-date layer, neither marked unknown nor exact.
  - CR-01's suggested fix also covers only the touched case.
- **Suggested change:**
  - For each out-of-date layer N, make one Compare(N's layer base commit...snapshot head of N-1) with files.
  - Mark every file in that list "unknown: #N is out of date with the layer below", at N's head and every head above.
  - Count the extra call in Goal 7 and at line 346.
  - Add CUJ 6 checks for the combined view.

### IZ-03. The reference Compare already gives the layer base commit, so `base.sha` and its second Compare are unneeded; the alternative at lines 615-621 is rejected for a wrong reason - Severity: Major

- **Reviewer lens:** `egm-zoom-out` (cluster C3)
- **Affected scope:** lines 249, 330-332, 615-621
- **Issue:**
  - The snapshot's reference Compare already returns GitHub's diff start, so the second `base.sha` Compare is not needed.
  - The Alternatives entry rejects "start from the current head of the layer below". Its argument describes a two-dot diff. But the workspace's Compare is three-dot (`stream.go:130`, `base...head`).
  - For an out-of-date layer, the merge base of the lower layer's current head and this layer's head is the lower layer's old head. So the three-dot diff does not show "the lower layer's newer commits as this layer removing them" (line 619).
- **Evidence:** sandbox §2, lines 102-103: GitHub's diff for #11 stayed correct "because it uses the merge base". CR-03's stale-`base.sha` case breaks Decision 2 as written.
- **Suggested change:**
  - Define the layer base commit as merge-base(head of the base branch, layer head), and take it from the reference Compare's merge base.
  - The head of the base branch is the snapshot head of the open layer below. For the bottom layer, and for a layer above a merged one, it is the trunk tip.
  - Drop `base.sha` from the snapshot rules, and correct lines 619-621.
  - One sandbox check settles what is left: force-push an amended lower layer and see which merge base GitHub's own diff uses.

### IZ-04. After a merge-commit merge, the design reads the merged layer as left behind and counts its lines twice - Severity: Major

- **Reviewer lens:** `egm-zoom-out` (clusters C3, C4)
- **Affected scope:** lines 212-217, 324-327, 362-363, 399-403
- **Issue:** the design reads "a merged neighbour's head is still an ancestor" as a failed rebase. That is wrong for merge-commit merges. After one, the merged layer's head is in the trunk, and the head of the layer above still contains it whether or not GitHub rebased that layer. The design would then:
  - mark the layer "needs a rebase";
  - read the merged layer's patches as left-behind input (lines 400-402);
  - apply those patches on top of a trunk merge base that already contains them, so their lines are counted twice.
- **Evidence:**
  - API notes lines 26-28: GitHub supports merge-commit, squash and rebase merges.
  - The sandbox merged only with `--squash` (sandbox lines 29-30).
  - Line 326 equates "is an ancestor" with "a failed rebase".
- **Suggested change:**
  - Treat a merged neighbour as left behind only if its recorded head is an ancestor of this layer's head and is not an ancestor of the trunk merge base. That costs one Compare per merged neighbour.
  - Otherwise, its lines are "in the trunk" (lines 402-403).
  - Add a stack merged with a merge commit to the fixtures.

### IZ-05. E4 does not test the stack states where labels go wrong - Severity: Major

- **Reviewer lens:** `egm-zoom-out`
- **Affected scope:** lines 97-99, 159-162, 1063-1068
- **Issue:**
  - E4 is the only gate on "no wrong labels", and line 162 says a wrong label has no fallback.
  - Its fixtures are stacks 29 and 38, both open (sandbox table lines 11-12), plus a generated stack. None of them is out of date, left behind, or merged with a merge commit. Those are exactly the states where C4's failures happen (CR-01, IZ-02, IZ-04).
  - The git-blame oracle (line 1067) is undefined for out-of-date layers, because their commits belong to an older version of the layer below.
- **Suggested change:**
  - Add sandbox stack 16 (left behind), stack 13 in its §2 state (out of date), and a stack merged with a merge commit.
  - Either define how the oracle maps commits to layers in each state, or state that only "unknown" counts as a pass for those files.

### IZ-06. On a stacked page, `pull_view` still makes two calls whose results are thrown away - Severity: Nit

- **Reviewer lens:** `egm-zoom-out`
- **Affected scope:** lines 262-263, 314, 973-977, 1019-1020
- **Issue:** on a stacked page, `pull_view` still calls `Compare(base.sha, head)` and `ListFiles(number)` (`pulls.go:79,83`). The page then replaces those results with the snapshot's. That is two extra calls on every move between layers, and neither Goal 7 nor line 781 counts them. The unpinned file list itself is CO-13.
- **Suggested change:** when the tab already holds a snapshot, ask `pull_view` for the title and body only. Take the head, the layer base commit and the file list from the snapshot's cached Compare.

## Severity breakdown (new findings)

| Severity | Count | IDs |
| --- | --- | --- |
| Blocker | 1 | IZ-02 |
| Major | 4 | IZ-01, IZ-03, IZ-04, IZ-05 |
| Nit | 1 | IZ-06 |
