# Goldfish Review Report: Stage 5, Initial Zoom Out

**Target:** `docs/designs/pr-stacks.md` (lines 1-1185)

**Mode:** REVIEW

## Reviewer Status

| Reviewer | Status | Raw findings |
| --- | --- | --- |
| `egm-zoom-out` (standard: `zoom-out-standard.md`) | completed | 7 Major, 11 Nit |
| `egm-inventive-catalyst` (no standard) | completed | 4 Major, 2 Nit |

## Summary

| Severity | Count (after deduplication) |
| --- | --- |
| Blocker | 0 |
| Major | 8 |
| Nit | 13 |

Zoom-out verdict: **Revise.** The design passes the context check. Its objective and reasons are clear, and it reuses existing routes, storage patterns, SCIP keys, the cache and `DiffView`. Most findings come from two themes:

- The design pays for consistency twice: once with a snapshot held in the browser, and again with a check in the service.
- Several claims about memory and data flow do not match the design's own tables or the code.

Inventive catalyst verdict: the design accepts false compromises. It found four, all of which have a working fallback in the current plan, so none is a Blocker. The catalyst did not challenge the author's deliberate choices: labels composed in the service, one page per layer, Option B for the assistant, and the snapshot held in the browser tab.

Synthesizer spot checks: these claims were confirmed against the target and the code.

- Lines 114-118, 382, 405-410 and 521-529 say what the findings quote.
- `internal/workspace/source/cache.go` has a public `Get` and `Peek` but no public put method. `add` is unexported, and `maxLoads = 2` is at line 47.
- `internal/workspace/catalog/pulls.go:83` calls `gh.ListFiles(ctx, repo, number)`.

Where both reviewers raised the same point, their findings are merged into one entry and both are credited.

---

## Prioritized Findings

### MAJOR

#### ZO-01. The stack guard pauses features whose answers cannot go stale, and it duplicates the browser snapshot - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M1), `egm-inventive-catalyst` (2)
- **Affected Scope:** Lines 199-208, 248, 250, 318-345, 370-393, 503, 591-611, 634-643, 1126
- **Issue:**
  - Decision 3 refuses every stack-wide request (labels, references across the stack, the combined file list, questions) unless the browser's snapshot identity equals GitHub's current stack.
  - So whenever those features work, the snapshot already is the current stack. The `sessionStorage` snapshot then does only two jobs: it pins the layer's diff to commits, and it keeps showing the old state after a change.
  - The design builds two mechanisms. One is a snapshot lifecycle (take, reuse, replace, CUJ 4). The other is a service check with a header, a 15-second copy, `409`, a polling route and paused features.
  - Most guarded answers are facts about fixed commits:
    - Cached labels describe one identity's SHAs.
    - Cross-stack references are lookups in the tip SHA's index.
    - The combined file list compares two archives named by commit.
    - Assistant excerpts each carry their own commit.
  - The only thing that becomes false after a push is the claim "this is the current stack". That calls for a notice, not a pause.
  - The design rejected a blocking reload because agent stacks are pushed often. The chosen design still pauses labels, references and questions on every push.
- **Evidence:**
  - Line 382: "Routes addressed by commit ... are not guarded: a commit's content never changes."
  - Lines 386-387: "Labels, references across the stack and questions are paused until you reload the stack."
  - Lines 641-642: the con of the reload alternative is "the reader is interrupted often".
  - Concept brief D1/D2: a forged snapshot "only mislabels the forger's own screen".
- **Suggested change:** Pick one mechanism and record why in Alternatives.
  - **Option (a):** The service caches the snapshot it builds, keyed by identity. The browser holds only the identity, and the `sessionStorage` lifecycle goes away. This also settles ZO-03.
  - **Option (b):** Keep the browser snapshot. Guard only the work that cannot be pinned to commits (label inputs read by PR number; see ZO-02). Everywhere else, serve answers from SHA-keyed data and attach the guard's result as response metadata, for example `stackChanged: [#102, #104...#107]`, instead of answering `409`. Show a persistent notice that names the layers that moved, graded so that a change at or below the current layer stands out more. Optionally offer a per-layer "what changed" Compare from the old head to the new head (round 2, M15).
  - If you choose option (b), deal with "Comment on GitHub" on an old snapshot. It points at GitHub's current head and can land on the wrong line. Round 2 M16 raised this and the target does not mention it.

#### ZO-02. Layer file lists and patches are read by PR number, not by SHA pair, so a page can mix two moments and labels are fetched twice - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M3), `egm-inventive-catalyst` (1)
- **Affected Scope:** Lines 91-93, 248, 251, 272-275, 324-332, 355-360, 399-410, 866-869, 1019-1020, 1034-1037. Alternatives for Decision 4 (653-698) has no entry on this.
- **Issue:**
  - **Pages can mix two moments.** Decision 1 says every part of a page shows the same moment. But a layer page's file list comes from `pull_view`, which calls `ListFiles(number)` and so answers for GitHub's current head. Meanwhile, file text is drawn at the snapshot's head. If the author pushes between the snapshot and the page load, the list names files from the new head while the text comes from the old head. Round 2 M3 raised this gap, and it is still open.
  - **Labels are fetched twice and pinned by a race check.** The snapshot already runs a Compare for every open layer, from the layer base commit to the head, either directly or as a second Compare for out-of-date layers. It requests that Compare with `per_page=1` to strip the patches. The label composer then fetches the same content again through `/pulls/N/files`, which is not pinned to a commit. Because of that, it needs the two-check pin at lines 405-410.
  - **Labels can livelock.** Composing 50 layers takes more than 50 calls, eight at a time. If the stack keeps moving (an active cascade, or an agent pushing), the second check can fail on every attempt, and the reader never gets labels.
- **Evidence:**
  - `internal/workspace/catalog/pulls.go:83`: `files, filesErr = gh.ListFiles(ctx, repo, number)`.
  - Line 405: "The files call is addressed by pull request number, not by commit."
  - Line 330: the layer reference and the layer base commit differ "only for out-of-date and merged-neighbour layers".
  - Line 866: the call is "requested with `per_page=1` like `Compare` so no patches are sent".
  - `internal/ghclient/stream.go:128-129`: `per_page=1` exists to stop GitHub sending up to 300 files and their patches.
  - Sandbox §5: none of 21 adjacent-layer compares lost a patch. Sandbox §3: a cascade's retarget and force-push arrive about 3 s apart.
- **Suggested change:**
  - Have `CompareStatus` keep the file list and patches for the layer-base-to-head pair it already requests. Cache the result by SHA pair, and use that one list for both the page and the composer.
  - Make `stackmap.Compose` a pure function of SHA-addressed inputs.
  - Fall back to `/pulls/N/files` with the two-check pin only for a layer whose compare stops at 300 files.
  - Run the dropped experiment E8 (a compare over 300 files) to confirm that truncation can be detected.
  - If the 300-file cap or GitHub's unflagged patch dropping is a reason to reject this approach, write that reason into Alternatives.
  - Costs to accept: the snapshot response grows, because patches arrive when the stack opens. There are two input paths, and tests must show they give identical labels.

#### ZO-03. Stack routes have no defined source for the snapshot's derived data - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M2)
- **Affected Scope:** Lines 272-283, 372-374, 399-403, 432-434, 1034-1036
- **Issue:**
  - The browser sends only `X-Workspace-Stack: <number>:<identity>`.
  - To compose labels, the service also needs these values:
    - each layer's base commit;
    - which merged layers a failed rebase left behind ("already merged (#N)");
    - the tip;
    - the trunk merge base.
  - All of these come from the ancestry Compares that `stack_view` ran and handed to the browser.
  - The service can recover the heads once the identity matches. It cannot recover the Compare results without running them again, at about 1 to 2 calls per layer per composition. Neither Goal 7 nor the cost estimate at line 781 counts those calls.
- **Evidence:**
  - Line 335: the snapshot holds each layer's base commit and its up-to-date state.
  - Line 399: the input is "each layer whose changes are not already in the trunk merge base", which needs the left-behind classification.
  - Round 2 B2 recommended carrying these values in a POST body. The design dropped that without saying why.
- **Suggested change:** State the data flow. Either the service caches the `stacks.Load` result by identity (which follows from ZO-01 option (a)), or the routes send the fields they need. Count the cost in Goal 7.

#### ZO-04. Every change to a stack costs a full rebuild, not an incremental one - Severity: Major
- **Reviewer Lens:** `egm-inventive-catalyst` (3)
- **Affected Scope:** Lines 335-347, 437-439, 779-782, 954-957, 1037
- **Issue:**
  - The label cache is keyed by the whole-stack identity (`NewKey(owner, repo, identity, "labels")`, line 1037). Nothing caches the snapshot's SHA-pair Compares across snapshots.
  - So a push to the top layer of a 50-layer stack, followed by a reload, repeats all ~170 calls (line 781), although only one or two SHA pairs changed.
  - Each reload runs on the reader's own token. At 5,000 calls an hour, about 29 reloads use up a reader's budget. A stack an agent pushes often can reach that, and a reader may watch several stacks.
  - The result is cached only as a whole, so a rate limit part-way through composition throws away all progress.
- **Evidence:**
  - Concept brief C1 chose the opposite: "Results keyed by a SHA pair never change ... paid for once per snapshot."
  - The brief also said labels were to be "cached by the pair of head SHAs".
  - `source.Key` already has a `What` field that can carry a SHA pair (`internal/workspace/source/cache.go:21-26`).
- **Suggested change:**
  - Cache each Compare result (status, ahead/behind, merge base, and the patches from ZO-02) by repository and SHA pair.
  - Cache each layer's label input by SHA pair. Key only the cheap, CPU-only composed result by identity.
  - A reload after a one-layer push then costs one stack read, the Compares for the changed pairs, and one trunk merge-base Compare.
  - Add a rules test that cache keys are exact SHA pairs, never PR numbers.
  - Costs to accept: more, smaller cache entries, and stale entries that stay until they are evicted.

#### ZO-05. Caching labels through the existing cache takes one of the two global archive-load slots - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M4)
- **Affected Scope:** Lines 437-439, 531-533, 1037-1038
- **Issue:**
  - The cache has no public put method. The only way to store a value is `Cache.Get(key, load)`, and every load runs inside one of `maxLoads = 2` slots that all users share.
  - Composing labels for a 50-layer stack (more than 50 paginated files calls, then the composition) would hold an archive slot the whole time. Archive fetches would wait behind it.
  - This reverses the design's own rule at lines 531-533, and it breaks the sizing assumption recorded in the cache's comment.
- **Evidence:**
  - `internal/workspace/source/cache.go:41-47`: "The operating guide's memory sizing rule counts on this number."
  - `cache.go:150-152`: a load takes `c.slots`.
  - The public methods are `Get` (line 115) and `Peek` (line 206). `add` (line 187) is unexported.
- **Suggested change:** Compose outside the cache, under the new bound of eight small loads, and store the result through a new `Add`/`Put`. Alternatively, let `Get` skip the slot. Name the change in S3.

#### ZO-06. The three-archive cap in Goal 7 contradicts the design's own memory table and the assistant's layer tools - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M5), `egm-inventive-catalyst` (4)
- **Affected Scope:** Lines 114-118, 498-504, 521-529, 783, 923-925, 1172
- **Issue:**
  - Goal 7 and line 528 say no view holds more than three archives "whatever the number of layers".
  - But row 3 of the memory table adds "plus that commit's" when the assistant or the reader opens a file at another layer. That makes four archives.
  - With the `layer` argument on `read_file` and `find_references`, one question can touch several of 50 layers. Each layer needs an archive, and `find_references` also needs that layer's index.
  - These loads compete for the two `maxLoads` slots and evict the page's own base and head. `DiffView` then fetches those again file by file (concept brief C5).
  - The start-up check covers only 3 archives and 2 indexes.
- **Evidence:**
  - Line 525: "...after the assistant or the reader opens a file at another layer | plus that commit's".
  - Line 504: such a load "counts against the same cache and load slots as any other".
  - `cache.go:41-47`.
- **Suggested change:** Make the bound hold, or restate it honestly. Options:
  - **Content-equivalence routing.** Serve a read "at layer K" from an archive already held (layer head, tip or layer base) when no layer between K and that commit touched the path. The composer already knows this from the file lists. Fall back to a real load when file lists were truncated, patches were omitted, or a file was renamed. ADR-0038 must say that an excerpt is stamped with layer K's commit while its text came from an identical copy.
  - **Restrict the layer tools.** Layers other than the question's layer and the tip get `read_file` only, never `find_references`, with at most one extra archive per question. Tell the model when it hits the cap.
  - **Restate Goal 7** as "three archives plus at most one transient", with eviction as the stated behaviour, and size the start-up check to match.

#### ZO-07. The assistant is told to read the description and file list from the snapshot, which holds neither - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M6)
- **Affected Scope:** Lines 335-337, 491-493, 1126-1127
- **Issue:**
  - Lines 491-493 say: "On a stack page, the description and file list tools read the layer from the snapshot, not from a fresh `catalog.View`."
  - The snapshot holds number, title, state, draft, merged, head, layer base commit and up-to-date state. It has no body and no file list.
  - The description can only come from a live `GET /pulls/N`, which is addressed by number and goes against the "same moment" aim.
- **Evidence:** Line 335 (the snapshot's fields). `internal/workspace/api/assistant.go:86` (where `catalog.View` is called today).
- **Suggested change:** Say where each one comes from. Accept that the description is read live, since it is not code, and say so. Take the file list from the single pinned per-layer list in ZO-02.

#### ZO-08. Six more pull requests build on ADRs that are still on trial, and nothing gates the later stages - Severity: Major
- **Reviewer Lens:** `egm-zoom-out` (M7)
- **Affected Scope:** Lines 123-126, 255, 831-844
- **Issue:**
  - The base design gates further work on feedback weeks with pass marks. If a week misses, "work stops ... this document is revised". ADRs 0029 to 0034 are still Proposed.
  - This design adds four ADRs that narrow those trial ADRs, and six stages. Its Goal 9 "has no pass mark".
  - If the base trial fails, all of this work is thrown away.
  - Even if the trial passes, nothing checks that the strip and labels get used before references, the assistant changes and the combined view are built.
  - Line 255 says the stack work "does not wait" but gives no reason. Round 1 M14 asked about this.
- **Evidence:** `docs/designs/review-workspace.md:510` and `:712`. `docs/adr/README.md:46-51` (all Proposed).
- **Suggested change:** Add a gate after S2 or S3, in the same style as the base design. For example: N reviewers open stacked layers during one week and use the strip's navigation. Start S4 to S6 only if the gate passes. State why the work does not need to wait for the base design's feedback weeks.

---

### NIT

#### ZO-09. The `maxLayers` window either costs the calls it was meant to save, or gives wrong labels - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N1)
- **Affected Scope:** Lines 226-233, 349-351, 427, 889-890
- **Issue:**
  - To label files touched by layers outside the window as "unknown", the service needs those layers' file lists. That costs the reads the cap was meant to avoid.
  - Without those lists, lines from omitted lower layers start as "in the trunk". That label is wrong and breaks Goal 3.
  - CUJ 7 contradicts itself. It says the page "shows that pull request as the workspace does today", and also that "the strip shows the layers nearest the open one".
- **Suggested change:** Above `maxLayers`, show today's page plus one line of explanation. That removes `Window`, `Omitted` and the fifth "unknown" case.

#### ZO-10. The start-up memory check turns off the whole feature, and the example config leaves zero headroom - Severity: Nit
- **Reviewer Lens:** `egm-inventive-catalyst` (5)
- **Affected Scope:** Lines 299-304, 367-368, 438, 528-529, 922-925
- **Issue:**
  - If `cacheBytes < 3 x archiveBytes + 2 x indexBytes`, all stack support stays off. That includes the strip, the snapshot and labels, which need no archive beyond today's two. Only references across the stack and other-layer reads need the third archive and second index.
  - The example config meets the rule exactly, with nothing to spare: 3 x 256 MiB + 2 x 128 MiB = 1 GiB (`examples/workspace.config.yaml:31-34`).
  - Label data is "charged at its size like an archive" (line 438), so in the worst case the check passes and the cache still thrashes.
  - Round 2 proposed a runtime guard on the observed `Commit.Size()`. The design replaced it with a static check on configured maximums, although real archives here are about 2.2 MB.
- **Suggested change:** Turn on the strip, the snapshot and labels whenever the config block is present. Gate cross-stack references and other-layer reads on the check, or on a runtime check of what is actually in memory. Count label data in the headroom.

#### ZO-11. The guard and the 60-second poll could use conditional requests - Severity: Nit
- **Reviewer Lens:** `egm-inventive-catalyst` (6)
- **Affected Scope:** Lines 376-378, 391-393
- **Issue:**
  - Each guard refresh is a full `GET /stacks/{n}` charged to a reader's token.
  - Round 2's experiment E9 (`If-None-Match` returning 304 on `/stacks`) was dropped without comment.
- **Suggested change:**
  - Keep the ETag next to the 15-second copy and send `If-None-Match`.
  - Key the ETag by repository and stack, and serve it only after the access check.
  - Re-add E9 to confirm whether a 304 counts against the rate limit.

#### ZO-12. Two new GitHub methods duplicate existing ones - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N2)
- **Affected Scope:** Lines 865-871
- **Issue:**
  - `ListFilesWithPatches` is today's `ListFiles`. That method already paginates at 100 files a page and already has `ChangedFile.Patch` (`internal/ghclient/client.go:113-120, 271-273`). Truncation is already detected from `PullRequest.ChangedFiles` (`client.go:56-59`, `catalog/pulls.go:105`).
  - `CompareStatus` is the same request as `Compare` (`stream.go:122-138`), with two more fields read.
- **Suggested change:** Extend `Compare` to return status, ahead and behind. Reuse `ListFiles`, adding only the `Changes` field. This fits with ZO-02.

#### ZO-13. `Retry-After` parsing already exists - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N3)
- **Affected Scope:** Lines 533, 856-858
- **Issue:** `internal/model/interactions.go:370-390` (`retryAfter`) already parses the header in both its seconds form and its date form.
- **Suggested change:** Move it into a small shared helper instead of writing a second one in `ghclient`.

#### ZO-14. The design depends on pull request #43, which is not in this branch - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N4)
- **Affected Scope:** Line 852
- **Issue:** The design says "`PullRequest.Stack` already exists (pull request #43)", but it is not in this tree (`internal/ghclient/client.go:40-60`).
- **Suggested change:** State that S1 depends on #43 being merged.

#### ZO-15. The "2.4 calls per layer" figure measured a different set of calls - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N5)
- **Affected Scope:** Lines 114-115, 346-347, 779
- **Issue:** Sandbox §4 counted one stack read, one bottom-layer read, one Compare and one index-run lookup per layer. This design's snapshot does Compares (two for out-of-date layers) and no index lookups.
- **Suggested change:** Give the design's own call count instead of "measured for this shape".

#### ZO-16. Fixed values go against the stated configuration rule - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N6)
- **Affected Scope:** Line 300 versus lines 377, 391 and 532
- **Issue:**
  - Line 300 says the service "does not choose values that bound memory or GitHub calls". Yet the "eight at once" bound, the 15-second copy and the 60-second poll are all fixed in code.
  - The base design allows fixed values only when the API's shape depends on them (`review-workspace.md:758`).
- **Suggested change:** Give each fixed value a one-line reason, or make the concurrency bound a setting.

#### ZO-17. "Stacks of 50 layers have been seen" has no source, and it drives the sizing - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N7)
- **Affected Scope:** Lines 76-77
- **Issue:** This number sets `maxLayers: 50`, Goal 7 and E4's fixtures. Round 1 N11 asked for evidence, and the design does not give any.
- **Suggested change:** Cite where such stacks were seen, or state the number as an assumption.

#### ZO-18. "Existing tests pass unchanged" in Goal 8 cannot hold - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N8)
- **Affected Scope:** Lines 121-122, 1110
- **Issue:** S5 changes `Call.File` to `File(sha, path)`, which breaks `gateway_test.go:59` and `assistant_test.go:340` at compile time.
- **Suggested change:** Reword to "existing behaviour tests pass, with only signature updates".

#### ZO-19. The problem statement and Goal 3 do not line up on out-of-date layers - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N9)
- **Affected Scope:** Lines 70-72 versus 425 and 429-430
- **Issue:** Problem bullet 3 places the gap in out-of-date and failed-rebase layers. In those cases most of Goal 3's labels are "unknown" (out of date) or a whole-file collapse ("already merged"). Most of the line-level value is in context lines, references and the combined view.
- **Suggested change:** Say this in the problem statement, so readers know what the line-level work buys beyond the strip's mark.

#### ZO-20. The combined view is not tied to any stated problem - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N10)
- **Affected Scope:** Lines 110-113, 509-517, 1141-1160
- **Issue:** None of the four problem bullets (lines 66-74) needs the combined view.
- **Suggested change:** Keeping it as the last independent stage is fine, but make it conditional on the Goal 9 data or the gate in ZO-08.

#### ZO-21. Rules are written out twice - Severity: Nit
- **Reviewer Lens:** `egm-zoom-out` (N11)
- **Affected Scope:** Lines 324-332 versus 887-890; lines 412-427 versus 891-898
- **Issue:** The reference rule, the composition steps and the five "unknown" cases appear in both the Technical Plan and S1. Two copies will drift apart.
- **Suggested change:** Keep the rules in the Technical Plan and point to them from S1.

---

## Checked and not raised

- **No webhook push to the service** (catalyst). "Nothing reaches the service by upload" is a stated invariant, not a contradiction.
- **"Unknown" labels for out-of-date layers** (catalyst). The data cannot settle these without history.
- **Loading the tip archive for reference checks** (catalyst). The tip's index needs the tip archive anyway.
- **A new unified-diff parser in `stackmap`** (zoom-out). This is justified. `internal/diff/parse.go` reads only new-side ranges, and it lives in a package that imports `os/exec`.
- **Code citations** (zoom-out). `load.go:166-171`, `navigation.ts:72-82`, `cache.go:41-47` and `rules_test.go` all match the code.

## Inventive catalyst statement

The catalyst found false compromises (ZO-01, ZO-02, ZO-04, ZO-06, plus the Nits ZO-10 and ZO-11). It therefore did not issue the statement "No false compromise detected".
