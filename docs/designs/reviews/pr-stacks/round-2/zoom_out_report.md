# Goldfish Review Report: Zoom Out, Round 2

**Target:** `docs/designs/pr-stacks.md` (lines 1-1535)
**Stage:** 5, Initial Zoom Out Review (second round, revised document)
**Context given to reviewers:** `review-workspace.md`, `briefs/pr-stacks-concepts_brief.md`, `briefs/pr-stacks-sandbox-results.md`, `briefs/pr-stacks-github-api-notes.md`, `reviews/pr-stacks/consolidated_review_report.md` (round 1), and the codebase.

## Reviewer Status

| Reviewer | Status |
| --- | --- |
| `zoom-out` (egm:egm-zoom-out, with zoom-out-standard.md) | completed |
| `inventive-catalyst` (egm:egm-inventive-catalyst, Mode: REVIEW) | completed |

## Summary

| Severity | Count |
| --- | --- |
| Blocker | 0 |
| Major | 7 |
| Nit | 8 |

The zoom-out reviewer's verdict is "Revise, then proceed." The objective and motivation are clear and the design addresses the real problem. Both reviewers found that most of round 1's action items are addressed in the text: Compare-based inputs, the case table for labels, a guard that rebuilds the snapshot and returns the current layers in the 409, fail-closed excerpts, #43 named as a prerequisite, the window dropped, and the `layer` argument limited to "this" and "tip". The inventive catalyst found the round 1 blockers A1 to A5 addressed. One round 1 item is only partly met: B3 asked the page to compare only the head, and the revision also compares the layer base commit (see ZO-01).

The inventive catalyst found six false compromises (F1 to F6 below), so it did not issue "No false compromise detected". Its persona limits REVIEW findings to Major or Nit.

Deduplication: the catalyst's F1 (Major) and the zoom-out reviewer's N1 (Nit) describe the same cost and the same narrowing, so they are merged into ZO-02 at Major. The zoom-out reviewer's M2 and the catalyst's F6 both concern fail-closed excerpts (lines 574-579). They make different points, so they are kept as ZO-03 and ZO-08 and cross-referenced.

The synthesizer checked these claims against the code: `catalog/pulls.go:79` takes the merge base from `pr.Base.SHA` (ZO-01). `assistant.go:126` binds `File: subject.Commit.Text` (ZO-08). No `ErrRateLimited` exists under `internal/` (ZO-15).

## Prioritized Findings (Blockers, then Major, then Nits)

### ZO-01. The page checks two merge bases computed in different ways, so it can loop on "stack changed". Severity: Major
* **Reviewer lens:** `zoom-out` (M1)
* **Target lines:** 418-424, 1292-1295, 1518
* **Issue:** The page draws from `pull_view`, then compares the snapshot's head and layer base commit with `pull_view`'s, and treats any difference as "GitHub moved between the two reads". The two layer bases are not computed the same way. `pull_view` takes its merge base from Compare(`pr.Base.SHA`...head). The snapshot takes it from Compare(head of the open layer below...head). If a lower layer is amended and `base.sha` does not follow it, the two differ even though GitHub has not moved. Every reload rebuilds the same snapshot and fails the check again. In that state the drawn diff also misses Goal 2 ("same files and lines GitHub's diff shows"), and Goal 2's check would not catch it, because that check tests the snapshot against the fake, not the page.
* **Evidence:** `internal/workspace/catalog/pulls.go:79`: `gh.Compare(ctx, repo, pr.Base.SHA, pr.Head.SHA)`. The design itself says `base.sha` cannot be trusted. Line 743 says it "did not move on a plain push … no rule for its refresh could be found". Sandbox §8 notes that it happened to follow the lower branch "this time". In the §8 case `pull_view` would give the old lower head (`e2.ts` only) and the snapshot the trunk point (`e1.ts` and `e2.ts`). Round 1's B3 asked for a head-only comparison.
* **Suggested change:** Use one source for the layer base. Either (a) for a stacked pull request, have `catalog.View` take the merge base from Compare(`base.ref`...head), which resolves to the lower layer's current head, so the two agree by construction. Or (b) compare heads only, as B3 asked, and when only the layer base differs, redraw from the snapshot's layer base without the stack-changed notice. In either case, add a test with a lagging `base.sha` to the Goal 2 row (line 1518).

### ZO-02. Any push anywhere in the stack pauses every reader of every layer. Severity: Major
* **Reviewer lens:** `inventive-catalyst` (F1, Major), `zoom-out` (N1, Nit)
* **Target lines:** 276 (decision 3), 393-395 (identity), 447-453 (guard), 466-471, 515, 943, 1104-1106
* **Issue:** Line 466 presents "Every push to any layer changes the identity, so cross-stack features pause on every push until the reader reloads" as unavoidable. The real cause is that the identity is one hash over the whole stack. The data do not depend on each other that way. Labels at layer N (`?layer=N`, line 510) are built only from the Compares of layers at or below N (lines 478-486). Questions about layer N, and their "this" reads, use commits that a push above N does not change. Only data that rests on the tip changes: the second group of references, assistant reads at the tip, and the combined view. The cost falls mainly on the stated primary user, agent-written stacks of up to 50 layers (lines 87-89). Agents add layers on top, so a reader on #3 is paused each time an agent stacks a new layer. The non-pausing mode is to be built "if the counts show the pauses cost more than the reloads", but no number decides that.
* **Evidence:** Lines 393-395 (a single hash over all layers), 466-471, 478-486, 510, 943.
* **Suggested change:** Make the identity a chain of prefixes: `id_k = SHA-256(id_{k-1}, number_k, state_k, head_k)`. Key layer-N labels by the prefix up to N. Key tip-based routes (references above, tip reads, combined labels) by the full identity. Have the guard compare only the prefix each route depends on. This keeps decision 3, since every stack-wide request is still checked, but makes the check as fine-grained as the data it protects. It also allows composer state to be cached per prefix, so a restack at layer 40 only re-composes from 40 upward. A smaller step that can be taken on its own: on a 409 the guard has just read the new stack, so it can start fetching the Compares for the moved layers, making the reader's reload close to instant. Whichever is chosen, name a threshold for building the non-pausing mode, for example the share of page views that see `stack_changed` within N minutes. Secondary costs to record: a per-route prefix rule in the guard, more cache keys, a third UI state ("layers above you moved, your labels still hold"), tests for pushes below, at and above N, and a 409 that reports which prefix broke.

### ZO-03. A security fix for every question waits behind the label experiment, and contradicts Goal 8. Severity: Major
* **Reviewer lens:** `zoom-out` (M2). See also ZO-08.
* **Target lines:** 574-579, 1439-1443 (with 133-137, 176-177, 1040-1043)
* **Issue:** Today the gateway fails open: when it cannot read the whole file behind an excerpt, it scans only the excerpt's lines and sends them. The design fixes this "for every excerpt, not only stack excerpts", which is the right scope. But the fix sits in S5, and S4 to S6 "wait until E4 passes" (line 177), so a security fix for unstacked questions waits on a label-accuracy experiment. It also changes behaviour for pull requests outside a stack, which contradicts Goal 8's "behaves as it does today" (lines 133-137).
* **Evidence:** `internal/workspace/gateway/gateway.go:307-309, 549-552` (fail-open path). Line 177 (the S4 to S6 gate), lines 133-137 (Goal 8).
* **Suggested change:** Split fail-closed into its own small change, as the CLI fix became #43. Land it before or with S1, with its own ADR or ADR clause. Leave S5 and ADR-0038 with only the per-excerpt commit. Goal 8 then holds as written.

### ZO-04. One failed Compare means no stack view at all. Severity: Major
* **Reviewer lens:** `inventive-catalyst` (F3)
* **Target lines:** 385-386, 433-435, 1192
* **Issue:** "If any Compare fails, the snapshot is not built … A partial snapshot is never returned." With 51 calls per snapshot, one failure fails the whole stack. If one layer's Compare fails every time (a very large layer GitHub times out on, or a recurring 5xx), every reload retries it and fails again, and every layer for every reader shows today's page indefinitely. There is no retry and nothing limits the damage. The design already treats a truncated Compare as a single layer's "unknown" (line 507) but does not treat a failed Compare the same way.
* **Evidence:** Lines 385-386, 433-435, 507. `internal/workspace/source/cache.go:49-50` already remembers failures (`item.err`).
* **Suggested change:** Treat a layer whose Compare failed (other than a rate limit) like a truncated one. Its up-to-date state becomes "unknown", and its files and those above it read "unknown: GitHub could not compare #N". The strip, the guard and the labels below it keep working. Remember the failure in the cache with a short expiry so the next snapshot retries only that pair, and retry once within the load on 502/504. Record the costs: a "partial" flag on the snapshot, which must not be cached as complete (key by identity plus a partial marker, or do not cache it), one more unknown reason, more `Classify` and `Compose` tests, and a strip that clearly marks the hole.

### ZO-05. One layer over 300 files makes every label above it unknown. Severity: Major
* **Reviewer lens:** `inventive-catalyst` (F2)
* **Target lines:** 507, 946, 1058-1060
* **Issue:** For a layer whose Compare is cut off at 300 files, "Every line of every file at this layer's head and above is unknown … except lines that layers above add." That throws away information the design already has. The first 300 files have exact patches, and every file the layer did not touch is provably unchanged by it. The only real unknown is the set of files changed beyond the listed 300. One codemod or generated-code layer near the bottom of a 50-layer stack turns the labels of all 49 layers above it to unknown. Risk line 946 accepts this because "Goal 3's 2% bound shows it". In practice, that means the measurement fails instead of the design avoiding the problem.
* **Evidence:** Lines 507, 946.
* **Suggested change:** For truncated layers only, read `GET /git/trees/{sha}?recursive=1` at the layer's base commit and at its head, and compare blob hashes per path to get the exact changed set, with no 300-file limit. The result is addressed by commit, so it can be cached by commit pair. Apply the 300 patches you have, mark unknown only the changed paths without a patch, and leave every other file's labels unchanged. If the tree response is itself `truncated`, fall back to today's rule. Costs: two calls per truncated layer, a new `ghclient` method, large responses charged to the cache, and agreement with the Compares on renames (treat a path not in the Compares as delete plus add, so unknown). Have E8 record whether the tree endpoint is truncated on the sandbox's large pair.

### ZO-06. The combined view's gate cannot fail, and its file-list rationale misreads sandbox §5. Severity: Major
* **Reviewer lens:** `zoom-out` (M3)
* **Target lines:** 123-127 (Goal 6), 604-613, 1480-1506 (S6)
* **Issue:** (1) S6 is "built only if the Goal 9 logs show readers use stack pages" (line 607). Once stacks are on, every stacked layer page is a stack page, so the condition is always met and says nothing about demand for a combined view. Goal 6 also promises a view that may never be built. (2) Line 609 says the file list "is not GitHub's combined compare (sandbox §5)". But §5 shows the combined compare dropped patches, not files: all 232 files came back, about 100 without a patch. The combined view needs only paths and statuses, because the browser draws each file from the two archives. The only real limit is the compare's 300-file cap. (3) For a conditional feature, S6 changes the shared `source/archive.go` so that every archive of every commit hashes its binary and over-large files.
* **Evidence:** Lines 607, 609-612. Sandbox results lines 157-160 (§5).
* **Suggested change:** Move Goal 6, the combined view and S6 to Future Improvements, with a trigger that measures demand, for example readers who open most layers of one stack in one sitting, or explicit requests. If it stays, give it a real gate, give the 300-file cap as the reason for comparing archives, and consider avoiding the archive hash change by listing binary paths that appear in any layer's Compare file list.

### ZO-07. The version-free symbol map is built before E5 shows it is needed. Severity: Major
* **Reviewer lens:** `zoom-out` (M4)
* **Target lines:** 180-181, 552-556, 1391-1397, 1426-1430
* **Issue:** S4 item 1 changes `navigation.Build` so that every index, for every pull request, also fills a map from version-free symbols. E5, the experiment that decides whether this is needed, is the last item of the same stage. The design already has a safe fallback: a labelled whole-word text search at the tip, and "an empty result never reads 'no uses above this layer'". The map is speculative, adds memory to every index whether stacked or not, and would require revising the index cost accounting. That runs against Goal 8.
* **Evidence:** Lines 552-556 (fallback), 1391-1397, 1426-1430. `internal/workspace/navigation/load.go:164-171` (`occurrenceCost`).
* **Suggested change:** Run E5 first. It is a sandbox hand check and needs no S4 code. Ship exact symbol lookup plus the labelled text fallback, and add the version-free map only if E5 shows misses are common.

### ZO-08. The reason given for failing closed does not hold for the code as built. Severity: Nit
* **Reviewer lens:** `inventive-catalyst` (F6). See also ZO-03.
* **Target lines:** 574-579, 1437-1443
* **Issue:** Lines 576-577 justify withholding by saying an excerpt from another commit is more likely to be unreadable because "the commit's archive may have been evicted, or fail to load". Today the gateway's file reader is bound to the `*source.Commit` the question already holds. Evicting a cache entry does not free a commit a Go value still points to, so a file is only unreadable today when it is not a text file of that commit. The new contract `Call.File func(sha, path string)` re-resolves each file by hash. That re-resolution is what creates the eviction problem, and it can start a fresh archive download mid-question just for the scan.
* **Evidence:** `internal/workspace/assistant/assistant.go:126`: `File: subject.Commit.Text`. Target lines 1437-1443 (new `Call.File` signature), 1449 (`StackSubject.Tip`).
* **Suggested change:** Bind the gateway's file reader to the commit handles the tools already obtained: the layer's commit, and the one `StackSubject.Tip` returns. For example, keep a per-question map from hash to `*source.Commit`, filled when a tool resolves a commit. Keep the fail-closed rule. It then fires only for non-text paths, so its effect on unstacked questions is close to nothing. Cost: up to two commits stay in memory for the length of a question without being charged to `cacheBytes` after eviction (today's code already does this for one commit). The operating guide's sizing rule should count this.

### ZO-09. The whole tip archive is loaded only to check reference text the patches already hold. Severity: Nit
* **Reviewer lens:** `inventive-catalyst` (F4)
* **Target lines:** 536-547, 620, 856-857
* **Issue:** "The tip's index and the tip's archive load on the first such request. The archive is what the text check reads" (lines 543-545). Line 856 accepts this cost. But the second group keeps only uses on lines whose tip label is a layer above N (line 538). Each such line is an added line in that layer's patch, and the label means its text has not changed since. That patch text is already in the cached Compares (line 397).
* **Evidence:** Lines 397, 538, 543-545, 856-857.
* **Suggested change:** Have the composer record each run's origin (layer, and the starting line at that layer's head). The check then maps each use at the tip to its origin and compares against the `+` line in the patch. Uses on "unknown" lines either fall back to loading the archive or are kept and marked "unverified". This does not change the start-up minimum (S5's tip reads still need the third archive), but it removes a full archive download and cache churn on the first cross-stack reference in S4. Costs: one integer per run, re-fetching evicted Compares through the call bound as `Labels` already does, and a forged-index defence that now relies on composer correctness, which E4 gates. This differs from round 1's rejected ZO-06 because it is a trust check on references, not the secret scan.

### ZO-10. An out-of-date layer loses exact labels for its own lines. Severity: Nit
* **Reviewer lens:** `inventive-catalyst` (F5)
* **Target lines:** 502, 508
* **Issue:** Line 502 makes every file in the "moved below" list unknown "at this layer's head and at every head above". Line 508 keeps exact labels only for lines that later layers add. But the out-of-date layer's own patch says exactly which lines it added relative to its layer base commit, and in its head's history those lines were last changed by that layer, which is the label's definition. The rule throws away certain information about the layer the reader is most likely viewing, in the state where the reader most needs it (CUJ 6).
* **Evidence:** Lines 502, 508.
* **Suggested change:** Start the "once unknown" rule one step earlier: mark the file unknown at the layer base commit, then apply this layer's patch so its added lines read "#N". This reuses line 508's mechanism. Add one case to `compose_test.go`, and have `stacklabelcheck` map blame on those lines to #N.

### ZO-11. There are two ways to name the stack. Severity: Nit
* **Reviewer lens:** `zoom-out` (N2)
* **Target lines:** 439-442, 582-584, 1459-1461
* **Issue:** Guarded routes carry the `X-Workspace-Stack` header, but questions use a `stack` body field, and no reason is given.
* **Evidence:** Lines 441 ("Questions name their stack in a request field instead"), 582-584.
* **Suggested change:** Use the header on the question route too, with its presence also enabling the stack tools, or state why a body field is needed.

### ZO-12. `Add` loses the cache's one-load-per-key behaviour, and composition holds GitHub-call slots. Severity: Nit
* **Reviewer lens:** `zoom-out` (N3)
* **Target lines:** 397-399, 515-517, 1088-1091, 1189-1191, 1324-1327
* **Issue:** `Cache.Get` makes sure a key is loaded only once at a time. The new `Add` path does not. Two concurrent snapshot loads or guard rebuilds of the same stack will fetch every uncached Compare twice and compose labels twice. Composition is CPU work but runs under the GitHub-call bound of eight.
* **Evidence:** `internal/workspace/source/cache.go:115-142`.
* **Suggested change:** Either say that duplicate work is accepted, or add a small one-load-per-key guard in `stacks`. Keep composition outside the GitHub-call bound.

### ZO-13. The design does not mention the existing patch parser. Severity: Nit
* **Reviewer lens:** `zoom-out` (N4)
* **Target lines:** 1105-1110 (`runs.go`)
* **Issue:** `internal/diff` already parses GitHub API patches. It is not reusable as is: it reads only the new side, assumes `--unified=0`, and lives in a package that imports `os/exec`. The design does not say so, so the second parser looks like an oversight instead of a choice.
* **Evidence:** `internal/diff/parse.go:144-169` (`hunk`), `internal/diff/diff.go:175-205` (`FromPatches`).
* **Suggested change:** In S1 item 5, state why `internal/diff` is not reused. Out of scope, but worth its own issue: `FromPatches` feeds GitHub patches (3 context lines) into a parser whose comment (`parse.go:15-17`) says context lines make hunk headers claim untouched lines. So the CLI's no-local-base fallback probably treats context lines as changed.

### ZO-14. The Technical Plan contains implementation detail. Severity: Nit
* **Reviewer lens:** `zoom-out` (N5)
* **Target lines:** 393-395, 488-495
* **Issue:** "How a file's labels are held" (run moves, running line-count difference, malformed-patch checks) and the identity's exact text form are implementation detail in the Technical Plan.
* **Evidence:** Lines 393-395, 488-495.
* **Suggested change:** Keep one sentence on the chaining invariant in the Technical Plan and move the mechanics to S1 item 5, where the types already sit. If ZO-02 or ZO-09 is adopted, describe the prefix identity and run origins there as well.

### ZO-15. `ErrRateLimited` does not exist yet. Severity: Nit
* **Reviewer lens:** `zoom-out` (N6)
* **Target lines:** 1072-1073
* **Issue:** The text says `RateLimitError` matches `errors.Is(err, ErrRateLimited)` as though the sentinel exists. Today the rate-limited 403 returns a plain `fmt.Errorf`.
* **Evidence:** `internal/ghclient/client.go:419-420`. No `ErrRateLimited` anywhere under `internal/`.
* **Suggested change:** Say that S1 adds the sentinel.

## How the Findings Interact

* ZO-03 and ZO-08 work together. ZO-08 makes fail-closed rarely fire, and ZO-03 moves it out of S5. Doing both lets Goal 8 hold and removes the E4 dependency for the security fix.
* ZO-04 and ZO-05 both apply the same idea as line 507: limit a bad layer's damage to "unknown" from that layer upward instead of losing the whole stack or every label. If both are adopted, define one "unknown reason" set and one test matrix for them.
* ZO-02's prefix identity also makes ZO-04's partial-snapshot caching easier, because a failure at layer K invalidates only prefixes from K upward.
