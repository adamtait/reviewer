# Goldfish Review Report: Stage 9 Implementation Readiness (round 2)

**Target:** `docs/designs/pr-stacks.md` (lines 1025-1535: Detailed Implementation Plan and Verification Plan)
**Codebase:** `the `design/pr-stacks` worktree`. This branch includes #43; `PullRequest.Stack` and `ghclient.Stack` are at `internal/ghclient/client.go:60-74`.
**Mode:** single pass, no remediation loop.

## Reviewer Status

| Reviewer | Status |
| --- | --- |
| `egm-implementation-readiness` (IRR) | completed |
| `egm-codebase-details` (CD) | completed |
| `egm-style` (ST) | completed |

## Summary

| Severity | Count |
| --- | --- |
| Blocker | 2 |
| Major | 25 |
| Nit | 12 |

Verdict: **not ready to build yet, but close.** The revision fixes most of round 1. These are now in the plan: the identity-keyed snapshot cache, the 409 carrying the current layers, `Cache.Add`, `RateLimitError`, the HTTP contract table, the stated coordinates, the fake's API, and the gutter table.

Every code name the plan cites exists in the code, with one exception: `ErrRateLimited` (IR-07). Reviewers confirmed the rest, including `TestCompareReturnsTheMergeBase`, `TestThereAreSixToolsAndEachSaysWhatItTakes`, `catalog.View`, `gateway.Segment`, `MaxReferences`, `apitypes.Location`, `NewKey`, `Peek`, the make targets, and ADR numbering from 0035.

What remains falls into three groups:
- one data path that cannot work as written (IR-01);
- the central `Classify` contract, which is still undefined (IR-02);
- a set of underspecified interfaces (cache, service, fake, web API layer) and tests that the Verification Plan cites but no stage creates.

The synthesizer checked these against the code:
- the two Blockers (`catalog/pulls.go:58-112`, design lines 1104-1107 and 1137);
- the route-table test (`api/api_test.go:518-536`);
- the missing `ErrRateLimited` (it appears only at design line 1073);
- the stage diagram against design line 168.

Severity changes made during synthesis:
- **IR-12:** CD rated it Blocker. It is Major here, because adding route-table rows needs no design decision. It does fail the stage gate if left out.
- **IR-02:** IRR rated it Major. It is a Blocker here, because CD showed that fetching and classifying must interleave, which is an architectural decision the plan leaves open.

### Previous round (IR-01..IR-42 of round 1)

Both code-focused reviewers judged most round-1 findings resolved. These remain open, fully or in part:

| Round-1 ID | What remains | This report |
| --- | --- | --- |
| IR-05 | No source for a layer's files; the tip's `list_changed_files` is undefined | IR-22 |
| IR-07, IR-33 | `Classify(...)` has no signature or inputs; `Check` and `Labels` have incomplete parameters | IR-02, IR-08 |
| IR-09 | Go types for the 409/503 bodies; `fail()` rate-limit case; unguarded `stack_view` | IR-07, IR-32 |
| IR-10 | `Deps` fields added, but `viewPull` cannot reach `pr.Stack` | IR-01 |
| IR-11 | JSON tags missing for `LabelRun`/`FileLabels`; `Location.Layer` emits zero line fields | IR-32 |
| IR-13, IR-14 | `ErrRateLimited` undefined; paging either/or; `download()` rate limit | IR-06, IR-07 |
| IR-15 | `Add` semantics; `Snapshot`/`CompareResult` not `Sized` | IR-03, IR-04 |
| IR-16, IR-24 | `Service` has no logger; index count line missing; E4 oracle | IR-08, IR-19, IR-38 |
| IR-17, IR-18 | `PullView.tsx`/`CodeView.tsx` not in S5; `types.ts`/`client.ts`/`examples.test.ts` missing for S3-S6 | IR-15 |
| IR-20 | Route-table test not listed in S3/S4/S6 | IR-12 |
| IR-21 | Fake: `BaseSHA`, precedence, paging mechanism, `SetRateLimited` | IR-20 |
| IR-22, IR-32 | Goal 2 check can be circular; "`PullView` test" has no file | IR-13, IR-14 |
| IR-23 | Links, submodules, mode-only changes in S6 | IR-37 |
| IR-25 | Version-free symbol, `word`, local symbols, text-fallback shape | IR-21 |
| IR-27 | `Call.File` lacks `ctx`; `Withheld` lacks SHA | IR-22 |
| IR-36 | `stacks` package architecture row in no stage | IR-28 |

---

## Prioritized Findings (Blockers -> Major -> Nits)

### Blockers

### IR-01. `viewPull` cannot read `pr.Stack` while `catalog.View` stays unchanged - Severity: Blocker
* **Reviewers:** IRR (B1), CD (B1)
* **Target lines:** 1237-1241
* **Issue:** The plan says `viewPull` "sets `Stack` from `pr.Stack` after `catalog.View` returns" and that "`catalog.View` is unchanged". But `View` fetches the `ghclient.PullRequest` internally and returns only `apitypes.PullView`, so `viewPull` never holds `pr`. The only ways round this are both ruled out by the plan:
  - change `View`, which the plan says stays unchanged; or
  - call `GetPullRequest` a second time on every page open, which breaks CUJ 9 and Goal 8 ("an unstacked pull request makes no new call").
* **Evidence:** `internal/workspace/catalog/pulls.go:58-112` (`pr` is local; the return type is `apitypes.PullView`); `internal/workspace/api/pulls.go:102-108`.
* **Suggested change:** Choose one approach and write it down:
  - `View` returns `(apitypes.PullView, *ghclient.Stack, error)`, and the S5 caller at `api/assistant.go:86` is updated; or
  - `View` copies `pr.Stack` into a field (not serialized) that `viewPull` reads.

  Delete "`catalog.View` is unchanged". Add `catalog/pulls.go` and its test to S2.

### IR-02. `stackmap.Classify` has no signature, cannot take the types named, and cannot run after all fetches - Severity: Blocker
* **Reviewers:** CD (B3), IRR (M1), ST (M4)
* **Target lines:** 1104-1107, 1137-1138, 1186-1192
* **Issue:**
  - **Inputs:** `Classify(...)` is "a pure function of the stack resource and the Compare results". S1 item 7 allows `stackmap` to import only the standard library. The module path is `github.com/adamtait/reviewer`, so `Classify` cannot take `ghclient.StackResource` or `ghclient.CompareResult`. The plan defines no `stackmap` input types.
  - **Order:** "`stacks.Load` only fetches" cannot hold. Which Compares are needed depends on the first results. A `diverged` status needs the moved-below Compare. A merged neighbour needs the ancestry Compare and then the left-behind pair (design lines 370-379). So fetching and classifying interleave, and the plan does not say who owns the fetch plan.
* **Evidence:** `go.mod:1`; `internal/workspace/rules_test.go:20-50`; design lines 370-379.
* **Suggested change:**
  - Define standard-library-only input types in `stackmap`, for example `StackInput{Number; Trunk; Layers []LayerIn}` and `CompareIn{Status; AheadBy, BehindBy; BaseSHA, MergeBase; Files; Truncated}`.
  - Split the API in two:
    - a pure planning step, for example `NeededCompares(stack, have map[Pair]CompareIn) []Pair`;
    - `Classify(stack, compares map[Pair]CompareIn) (Snapshot, error)`.
  - Name the exported function in `stacks` that converts `ghclient` values into these types. IR-24 needs it too.

### Major

### IR-03. `Cache.Add` and `OnEvict` are underspecified; the obvious implementation corrupts the cache or deadlocks - Severity: Major
* **Reviewers:** IRR (M3, N3), CD (M2)
* **Target lines:** 1088-1091, 1190-1191, 1326
* **Issue:**
  - **Duplicate keys:** The private `add` pushes a new list element without removing an existing one. Two readers loading the same stack will both `Add` the same Compare key. The old element then stays counted in `used`, and evicting it later runs `delete(c.items, key)` on the live entry.
  - **Running loads:** It is not said what `Add` does while a `Get` load for the same key is in flight.
  - **Deadlock:** `add` runs with `c.mu` held, so an `OnEvict` that calls `Stats()` (as the `archive_fetched` hook does) deadlocks.
  - **Signature:** "`NewCache` takes an optional `OnEvict` callback" would touch about 15 call sites, including `navigation/fetch_test.go:133` and `api/api_test.go:96, 604`. None of these are in S1's file list.
* **Evidence:** `internal/workspace/source/cache.go:83-92, 157-165, 187-202`; `cmd/workspace/serve.go:142, 155-158`.
* **Suggested change:**
  - State that `Add` replaces an existing entry (unlink the old element and adjust `used`) and leaves any in-flight `Get` alone.
  - Call `OnEvict` after unlocking.
  - Make `OnEvict` an exported field set after construction, like `Store.Observe` (`source/store.go:37-39`), so `NewCache` keeps its signature.
  - Say whether `OnEvict` fires for remembered failures.

### IR-04. Cached values do not implement `Sized`, and cache keys are undefined - Severity: Major
* **Reviewers:** CD (M3), IRR (M3)
* **Target lines:** 1054-1057, 1101-1103, 1186-1191
* **Issue:** `Add(key, value Sized)` needs a `Size()` method, but the plan gives one only to `Labels`. `stackmap.Snapshot` has none, and `ghclient.CompareResult` is a foreign type where a `Size` method does not belong. `source.Key` has one `SHA` field, and the plan does not say:
  - how a commit pair goes into it;
  - which `What` string the snapshot and the Compares use.
* **Evidence:** `internal/workspace/source/cache.go:21-39`.
* **Suggested change:** Name the wrapper types in `stacks` (for example `cachedCompare`, `cachedSnapshot`) and their size rule. Give the key layout, for example `NewKey(o, r, base+"..."+head, "compare")` and `NewKey(o, r, identity, "snapshot")`.

### IR-05. Compares based on the trunk ref have no cache, rebuild or escaping rule - Severity: Major
* **Reviewers:** IRR (M4), CD (M4)
* **Target lines:** 1054-1061, 1189-1199
* **Issue:** Two kinds of Compare are addressed by the trunk branch name, not a commit: the bottom open layer's Compare, and `Compare(merged head...trunk)`.
  - "Cached by commit pair" cannot apply, because the pair is unknown before the call. Keying by the ref serves stale results once the trunk moves, and `NewKey` lower-cases fields while branch names are case-sensitive.
  - When the guard rebuilds an evicted snapshot, it re-reads the moving trunk. The rebuild can produce a different `TrunkTip`, or a different merged-in-trunk vs left-behind result, under the same identity as the browser's copy.
  - `url.PathEscape` turns `/` in `stacks/trunk` into `%2F`, and the plan does not say how such a ref is sent.
  - The fake's `Compare` has no `BaseSHA`, so `TrunkTip` cannot be tested.
* **Evidence:** `internal/ghclient/stream.go:130`; `internal/workspace/source/cache.go:30-31`; design lines 372-376; `briefs/pr-stacks-github-api-notes.md:41-46`.
* **Suggested change:**
  - State that ref-based Compares are always fetched, then stored under the resolved `base_commit.sha` pair.
  - State what a guard rebuild does with `TrunkTip`, and what happens if the rebuild differs from the browser's snapshot.
  - Specify how a ref containing `/` goes into the path.
  - Add `BaseSHA` to `testgithub.Compare`.

### IR-06. `CompareFiles` paging is an either/or, and E8 runs after the code it decides - Severity: Major
* **Reviewers:** IRR (M5), ST (M2), CD (N1)
* **Target lines:** 1057-1060, 1173-1176
* **Issue:**
  - "(E8 confirms the paging; if GitHub does not page compare files, one call without `per_page` returns up to 300)" leaves the algorithm to the implementer. It also reads as if E8 has already run, but E8 is S1 item 12, after item 1 is written.
  - `per_page`/`page` on compare also page the commits, so page 2 may repeat or omit files.
  - The paging mechanism is not stated for either the client or the fake: a `page=N` query, or `Link` headers as `paginate` follows them.
* **Evidence:** `internal/ghclient/client.go:302-317`; `stream.go:166-228` (`wrapped`/`nextLink`, `maxWrappedPages` = 3, and 3 × 100 = 300); sandbox results §5 (only `rel="first"` seen).
* **Suggested change:** Move E8 to the start of S1 and write the single resulting algorithm into item 1, including de-duplication by filename. Or specify an algorithm that is correct either way. In both cases, give the paging mechanism that both the client and the fake use.

### IR-07. `ErrRateLimited` does not exist, and the 503 path is not placed - Severity: Major
* **Reviewers:** CD (M1), IRR (N1)
* **Target lines:** 1072-1075, 1225
* **Issue:**
  - The text cites `errors.Is(err, ErrRateLimited)` as though the sentinel exists. Today a rate-limited 403 returns a plain `fmt.Errorf`, and a 429 falls through to the generic ≥300 branch.
  - `fail()` has no rate-limit case, so a rate-limited `stack_view` (which is not guarded) would answer 502.
  - Adding the case to `fail()` would turn today's 502 on `pull_view` into 503, which changes existing behaviour (Goal 8).
  - The archive `download()` maps a rate-limited 403 to `ErrForbidden`, which is then reported as a missing permission.
* **Evidence:** `internal/ghclient/client.go:149-160, 419-429`; `internal/workspace/api/pulls.go:45-74`; `internal/ghclient/stream.go:86-91`. A search finds no `ErrRateLimited` in the code.
* **Suggested change:**
  - Write "new sentinel `ErrRateLimited`; `(*RateLimitError).Is` matches it".
  - Say whether `fail()` gains a `RateLimitError` case placed before `ErrForbidden`, and for which routes.
  - Say whether `download()` learns the rate limit.

### IR-08. The `stacks.Service` API is incomplete - Severity: Major
* **Reviewers:** IRR (M7), CD (M5, M15, N8), ST (M7)
* **Target lines:** 1184-1200, 1247-1248, 1324-1327, 1357
* **Issue:**
  - **`Labels`:** `(*Service).Labels(ctx, snapshot)` has no `gh` or `repo`, so it cannot re-fetch evicted Compares with the user's token. `Snapshot` carries no owner or repo to build the cache key from.
  - **`Check`:** It "rebuilds it with `Load` using that stack read", but `Load(ctx, gh, repo, number)` reads the stack itself, and no variant takes a `StackResource` it already holds.
  - **Logging:** `Service{Cache; Calls; MaxLayers}` has no logger, yet `stack_loaded`, `stack_changed` and `labels_composed` are written from `stacks`. `obs` has no per-event functions; each package writes its own lines through `Logger.Event`. Also, `stack_changed` must carry the route, which `Check` is not given.
  - **Guard copy and time:** The 15-second copy map has no stated home (a struct field, or a package global shared across tests). Nothing lets tests control time.
  - **Construction and `Calls`:** No constructor is named. `Calls` has no API (method, whether a wait honours `ctx`, how one `Load`'s concurrent Compares are scheduled). The Technical Plan puts it "beside the cache's two load slots" (design line 638), but the plan puts it in `stacks/calls.go`.
* **Evidence:** `internal/workspace/obs/log.go:115-131`; `gateway/gateway.go:415`; `api/nav.go:174`.
* **Suggested change:** Give full signatures:
  - `NewService(cache, calls, maxLayers, log)`
  - `Service{...; Log *obs.Logger; Now func() time.Time; recent map + mutex}`
  - `Check(ctx, gh, repo, route string, number int, identity string)`
  - `Labels(ctx, gh GitHub, repo ghclient.Repo, snap stackmap.Snapshot)`
  - an unexported `build(ctx, gh, repo, stack StackResource)` that both `Load` and `Check` use
  - the `Calls` type and its method

  Limit `obs/log.go` changes to `SetStack`.

### IR-09. The `?current=` "open layer" rule refuses the all-merged stack Goal 1 must show - Severity: Major
* **Reviewers:** IRR (M2), CD (M11)
* **Target lines:** 1222 (against 1123, 1254, 1517)
* **Issue:** The contract answers 400 when `?current=` is "not an open layer of the stack". Goal 1 and the snapshot table ("No open layer: ... the strip only", design line 379) need a strip on a merged layer's page. Fixture stack 3 is all merged, so the S2 test "a stack view for each fixture state" cannot pass. The plan also never says what the service uses `current` for.
* **Suggested change:** For `stack_view` and `stack_check`, accept any layer of the stack. Say what `current` is used for (for example, only the `stack`/`layer` log fields). Keep the open-layer rule for `?layer=` on labels and references.

### IR-10. The `Stack` / `StackUnavailable` cases are not separated, so pages change when the block is absent - Severity: Major
* **Reviewers:** ST (M5), IRR (N6), CD (N12)
* **Target lines:** 1146-1147, 1237-1240, 1247
* **Issue:** `StacksEnabled` returns a reason even when the block is absent, and `viewPull` sets `StackUnavailable` "otherwise". Read literally, every stacked pull request on a deployment without the block shows "stack support is off: the cache is too small". That breaks Goal 8 and design line 350. The hard-coded text also duplicates `Deps.StacksOff`. Separately, `SetStack(number, layer int)` does not say whether `layer` is the position in the stack or the pull request number.
* **Suggested change:**
  - Line 1146: `StacksEnabled` returns `(false, "")` when the block is absent and `(false, "<reason>")` when the cache is too small.
  - Lines 1237-1240, as four cases:
    - Support on, layers ≤ `maxLayers`: set `Stack`.
    - Support on, longer stack: set `StackUnavailable` to the length message.
    - Support off and `Deps.StacksOff` non-empty: set `StackUnavailable` to `Deps.StacksOff`.
    - Otherwise: set neither.
  - Define `layer` in `SetStack`.

### IR-11. The plan does not say which routes go through `guarded` - Severity: Major
* **Reviewers:** ST (M6); relates to IR-07
* **Target lines:** 1222, 1235-1236
* **Issue:** S3 to S6 label their new routes "guarded". S2 introduces `stack_view` and `stack_check` and a `guarded` wrapper, but does not say which of them it wraps. The contract's 400 row mixes header errors, which apply only to guarded routes, with `?current=` errors.
* **Suggested change:** State that `stack_check` is guarded and `stack_view` is not (it takes a new snapshot and sends no header). Mark the header rows of the contract table "guarded routes only".

### IR-12. S3, S4 and S6 add routes without the route-table test or handler tests, so their gate fails - Severity: Major
* **Reviewers:** CD (B2, rated Blocker), IRR (M11)
* **Target lines:** 1329-1336, 1399-1410, 1495-1499
* **Issue:**
  - **Route table:** `TestTheRouteTableMarksWhatNeedsASession` fails on any route missing from its map. S2 lists `api_test.go` (line 1257), but S3 (`stack_labels`), S4 (`stack_references`) and S6 (`stack_files`) do not, so `make check` goes red.
  - **Handler tests and examples:** None of the three stages lists a handler test file. Recorded examples (`labels.json`, `stack_references.json`, `stack_files.json`) must be produced by handler tests, and S3 needs the 409/400 rows for `?layer=` tested.
* **Evidence:** `internal/workspace/api/api_test.go:178-199, 518-536`.
* **Suggested change:** Add `api_test.go` (new route-table rows) and `api/stacks_test.go` (Modify, with the cases named) to S3, S4 and S6.

### IR-13. Verification Plan rows cite tests that no stage creates - Severity: Major
* **Reviewers:** IRR (M11), CD (M9, N15), ST (M12)
* **Target lines:** 1250-1258, 1517-1525
* **Issue:**
  - **Row 2:** cites a "`PullView` test". No `web/src/views/PullView.test.tsx` exists, and S2 item 9 does not create one.
  - **Row 4:** cites an "S4 handler test". S4 item 2 lists no test file.
  - **Row 8:**
    - "An unstacked pull request makes no new call" has no test in any stage. `testgithub.CallsTo` (`testgithub.go:193-203`) is the tool for it.
    - The example-configuration check is placed in `main_test.go`. But the existing example test is `wsconfig/config_test.go:34-49`. `main_test.go` starts from its own `validConfig` (`main_test.go:91-119`), while the example listens on `:8080` and configures an assistant.
  - **Row 9:** the log tests "with stacks on and off" are in neither S2 item 5 nor S5 item 3.
  - **Harness:**
    - `newWorld` cannot turn stacks on (`api_test.go:72-119`). `TestEveryRouteIsReadOnly` and the stack handler tests need a `newWorldWith`-style option that builds `Deps.Stacks`.
    - The read-only walk passes trivially if routes answer 400 before reaching GitHub.
* **Suggested change:**
  - Add `PullView.test.tsx` (Create) to S2.
  - Add an unstacked-`pull_view` `CallsTo` assertion to S2 item 5 and cite it in row 8.
  - Move the example check to `config_test.go` (`StacksEnabled(example)` returns false).
  - Name the files for rows 4 and 9.
  - Specify the world-builder option, and require the read-only walk to call each route with valid inputs.

### IR-14. The Goal 2 merge-base check can still be circular - Severity: Major
* **Reviewers:** CD (M8)
* **Target lines:** 1255, 1518
* **Issue:** The fake now holds two merge bases: `Pull.MergeBase`, which `pull_view` uses, and `SetCompare`'s `MergeBase`. If the test compares `layerBaseSha` with the `SetCompare` value it set itself, the snapshot only echoes the input back.
* **Evidence:** `internal/workspace/testgithub/testgithub.go:48-52, 332-344`.
* **Suggested change:** For each fixture layer, including the out-of-date one, assert that `StackLayer.layerBaseSha` equals `pull_view.mergeBaseSha`, which comes from `Pull.MergeBase` and is set independently.

### IR-15. Web API-layer files are missing from S3, S4, S5 and S6 - Severity: Major
* **Reviewers:** IRR (M10), CD (M10)
* **Target lines:** 1329-1352, 1399-1417, 1465-1471, 1495-1506
* **Issue:**
  - **S3, S4, S6:** none lists `web/src/api/types.ts`, `client.ts` or `examples.test.ts`. They are needed for `LayerLabels`, `StackReferences`, `Location.sha`/`layer` and `stack_files`. `examples.test.ts` checks every recorded example key for key.
  - **S3 `PullView.tsx`:** only the gutter rendering is listed. The plan does not say who fetches labels, when, or how a 409 pauses them.
  - **S5:**
    - `Ask.stack` must go in `types.ts`, which `stream.ts` imports.
    - Both `PullView.tsx:66` and `CodeView.tsx:59` call `useConversation`, so lifting the store into `App.tsx` changes both files. Neither is listed.
    - `stream.ts` turns any non-OK response into a bare `ApiFailure`, so a question's 409 loses its `stack` body.
    - `stream.test.ts` and `excerpts.test.ts` exist and are not mentioned.
* **Evidence:** `web/src/api/stream.ts:4, 96-104`; `web/src/api/examples.test.ts:18-125`.
* **Suggested change:** Add each file to its stage, with what changes. Specify how `stream.ts` surfaces the 409 layers and the 503 seconds, as `client.ts` does in S2.

### IR-16. A truncated layer's files beyond 300 come out labelled "trunk" - Severity: Major
* **Reviewers:** IRR (M6)
* **Target lines:** 1111-1116, 1332-1336
* **Issue:** The design says every line of every file at and above a 300-file layer is unknown (design line 507). But `Compose` knows only the files it is given, and the wire format says "lines in no run are trunk". A file that `pull_view` lists (up to 3,000 files) but that is missing from the truncated Compare therefore shows as "trunk". That label is wrong and breaks Goal 3.
* **Suggested change:** Add a default label to `Labels.ForLayer`/`Tip` and to `LayerLabels`, for example `Default *LabelRun{kind: "unknown", reason: "too_many_files"}`. State that the browser applies it to every unlisted file. Add the case to `compose_test.go` and the handler test.

### IR-17. Page-level snapshot checks are ambiguous and can loop - Severity: Major
* **Reviewers:** IRR (M8), ST (M10, M11)
* **Target lines:** 1281-1295, 1415-1417
* **Issue:**
  - **`CodeView`:** "`CodeView` does the same for its head" does not say which head. `CodeView`'s own `sha` is often the merge base, or, after S4, the tip. Comparing it with the layer head raises a false "stack changed".
  - **`PullView`:** `pull_view`'s merge base comes from `Compare(pr.Base.SHA, head)`, and `base.sha` can be stale (sandbox §2). When it differs from the snapshot's layer base for that reason, "shows the notice and reloads on a difference" repeats forever.
  - **`stack.ts`:** the "take, reuse and replace" rule is not written down.
  - **404 mapping:** `"a commit of this snapshot was not found" read as "stack changed"` looks like an error string to match, but the service returns `404 not_found`.
  - **"reloads":** the word is ambiguous next to a reload button.
* **Evidence:** `web/src/views/CodeView.tsx:57-106`; `internal/workspace/catalog/pulls.go:79`.
* **Suggested change:**
  - `CodeView` compares the `pull_view` head (`from.headSha`) with the snapshot head, never its own `sha`.
  - A mismatch triggers at most one automatic new snapshot. If the mismatch persists, show the notice and keep drawing from `pull_view` with labels paused.
  - Write the reuse rule, for example "reuse when the stored head for this layer equals `pull_view.headSha`, then call `stack_check`".
  - Write "the client treats a 404 for a file or archive at a snapshot commit as `stack_changed`".

### IR-18. Label reasons cannot produce the text CUJ 6 requires - Severity: Major
* **Reviewers:** IRR (M9)
* **Target lines:** 1098-1100, 1111-1114, 1335-1336, 1349
* **Issue:** CUJ 6 needs "unknown: #26 is out of date with #25". But:
  - the reasons are constants (`ReasonOutOfDate`, ...);
  - `Label` has one `Number`;
  - `LayerInput.MovedBelow` does not record which layer it moved below.

  The plan also does not say whether `LabelRun.Reason` on the wire is a code or display text, or who words it.
* **Suggested change:** Pick one:
  - make `Reason` a code with fixed wire values, add a `With int` (the M of "out of date with #M") to `Label`/`LabelRun`, and give the browser's wording table; or
  - make `Reason` finished English text built in `stackmap`.

### IR-19. The Goal 7 hand check depends on log lines that do not exist - Severity: Major
* **Reviewers:** IRR (M12), CD (M6), ST (M8)
* **Target lines:** 1354-1359, 1380-1384, 1523
* **Issue:** Archives and indexes held are "counted from the `archive_fetched` and index lines a page open produces". No index-load log line exists: `navigation` writes no log. `archive_fetched` records fetches, not what is held. The Logs table (design line 676) promises a "peak archives and indexes per view" line, and no stage builds it. The passive voice also hides who does the counting.
* **Evidence:** `cmd/workspace/serve.go:144-159`; no `Event(` call under `internal/workspace/navigation`.
* **Suggested change:** Pick one:
  - add an `index_loaded` event (and the peak line) in S3, with its file and test; or
  - restate the check to use cache-entry counts by `What`, and fix design line 676 to match.

### IR-20. The test fake's new API leaves several points open - Severity: Major
* **Reviewers:** CD (M7), IRR (N4)
* **Target lines:** 1153-1158
* **Issue:**
  - `Compare{...}` has no `BaseSHA` (see IR-05).
  - No precedence is given when a `SetCompare` pair equals a pull's base...head. Today the fake answers that pair with only `merge_base_commit`, so `CompareFiles` would see an empty status. "A Compare not set still answers 404" would also break existing `catalog.View` tests.
  - "Paged 100 at a time" does not say whether the fake sends a `Link` header or honours `page=`.
  - `SetRateLimited` has no stated status (429 or 403), headers, path scope or way to switch it off. `Fail(prefix, status)` already exists.
  - "Every request is recorded with its method" is already true. Downloads, however, are recorded as `DOWNLOAD <path>`, and the read-only walk must treat those as reads.
* **Evidence:** `internal/workspace/testgithub/testgithub.go:160-170, 233-238, 247, 326-344, 509`.
* **Suggested change:**
  - Add `BaseSHA`.
  - State that `SetCompare` wins and that pull-derived compares keep answering.
  - Fix the paging mechanism (it must match IR-06).
  - Define `SetRateLimited` fully, or build it on `Fail`.
  - Drop the method-recording item, and say how `DOWNLOAD` entries are treated.

### IR-21. The S4 references algorithm still has open points - Severity: Major
* **Reviewers:** IRR (M15), CD (M13), ST (M9)
* **Target lines:** 1391-1410
* **Issue:**
  - **The clicked `word`:** the `api` handler cannot compute it, because `textAt`/`wordAt` are unexported. `FindReferences` already derives it this way.
  - **The version-free symbol:** no function strips the version. `scip.ParseSymbol` parses but cannot format, and `scip/symbol.go` is not in S4's file list.
  - **Local symbols:** symbols keyed per document (`local N`) must be excluded from cross-commit lookups.
  - **Index size:** the new map's memory must be added to `ix.size`.
  - **`UsesOf` fallback:** "when there are none" is ambiguous: none before the text check, or none after it?
  - **Text search:** no item owns the text-search fallback (`AboveFrom` `text_search` / `no_index_yet`). It is not said how `source.Match` results become `Location` entries, or what label they get.
  - **Merged uses:** it is not said whether `already_merged` uses are kept in group 2.
* **Evidence:** `internal/workspace/navigation/query.go:76-98, 191-199`; `navigation/load.go:84, 145, 166-171, 237-250`; `navigation/scip/symbol.go:51-87`.
* **Suggested change:**
  - `SymbolsAt` returns `(symbols []string, word string)`, built on `ix.at` and `textAt`.
  - Add `scip.WithoutVersion` in `scip/symbol.go`.
  - Exclude `local ` symbols, and count the map in `ix.size`.
  - Write the fallback as: "drop uses whose text is not `word`; if none remain, repeat with the version-free map; if both are empty or the tip has no index, run the whole-word text search at the tip".
  - Specify the `Location` shape of text matches, and the rule for merged uses.

### IR-22. S5's data sources, tools and `File` callback are left open - Severity: Major
* **Reviewers:** IRR (M13, N11), CD (M12)
* **Target lines:** 1437-1463
* **Issue:**
  - **Layer data:** "Its layer's title and files come from the snapshot and its Compare", but `stacks.Service` has no method that returns a layer's cached files. The plan also does not say whether the existing `catalog.View` call in the question handler is replaced.
  - **Tools:** `list_changed_files` with `layer: "tip"` has no defined list. `stack_outline` and `layer_of` have no argument schema or output format. The only test named is "a new test covers the stack set".
  - **`Call.File`:** `func(sha, path string)` takes no `ctx`, and `assistant.Call` has none to capture, while reading the tip needs `Store.Commit(ctx, ...)`.
  - **Withheld items:** they are "keyed by commit and path", but `gateway.Withheld` and `apitypes.Withheld` carry no SHA.
* **Evidence:** `internal/workspace/api/assistant.go:82-93, 116-117`; `assistant/assistant.go:108-127`; `source/store.go:66`; `gateway/gateway.go:90-93, 592-597`; `apitypes/types.go:323-326`.
* **Suggested change:**
  - Add a `stacks` accessor for a layer's files.
  - Define `list_changed_files@tip` (for example, the top open layer's own change), and give both new tools' JSON schemas, result text and test cases.
  - Choose how `File` reaches the tip (for example, memoised in the closure from a ctx captured at call setup).
  - Add `SHA` to `Withheld`, or say why it is not needed.

### IR-23. The question route's stack behaviour is outside the HTTP contract - Severity: Major
* **Reviewers:** IRR (M14)
* **Target lines:** 1459-1463, 1468
* **Issue:**
  - **Order:** it is not said whether the stack check runs before streaming starts. After `newEventStream` writes 200, a 409 or 503 status is impossible.
  - **Support off:** behaviour when `Ask.Stack` is set but stack support is off is not given.
  - **Consistency:** nothing checks that the path `sha` equals the snapshot head of `PullNumber`, or that `PullNumber` is an open layer of the stack.
* **Evidence:** `internal/workspace/api/assistant.go:107`; `web/src/api/stream.ts:96-104`.
* **Suggested change:** Add the question route to the HTTP contract with these rows, and write the order of checks in the handler. Covers the `stream.ts` typed-error change too (IR-15).

### IR-24. `tools/stacklabelcheck` cannot "compose the labels as the service does" - Severity: Major
* **Reviewers:** CD (M14)
* **Target lines:** 1371-1373
* **Issue:** The conversion from Compares to `stackmap` input lives inside `(*Service).Labels`, which is tied to the cache and a GitHub client. The tool would have to re-implement it, so E4 would measure different code from what ships.
* **Suggested change:** Name a pure exported function, for example `stacks.InputFrom(snapshot, compares)`, and have both `Labels` and the tool use it. This ties to IR-02.

### IR-25. The line-coordinate rule is vague and worded three ways - Severity: Major
* **Reviewers:** ST (M3)
* **Target lines:** 1045-1047, 1108, 1336, 1392
* **Issue:** "The handlers convert" does not name the handlers, the direction, or the formula. The rule is then worded three different ways ("1-based inclusive lines", "Lines from 0, end exclusive", ...). `SymbolsAt(... line, character int)` never states its base. Together these invite off-by-one bugs at exactly the boundary the plan calls out.
* **Suggested change:**
  - Write: "The `stack_labels` and `stack_references` handlers convert. On output, 1-based inclusive [s, e] becomes 0-based exclusive [s-1, e). On input, an API `line` becomes `line+1`."
  - Use one fixed phrase everywhere.
  - State the base for `SymbolsAt`.

### IR-26. The stage diagram contradicts "stacked with `gh stack`" - Severity: Major
* **Reviewers:** ST (M1)
* **Target lines:** 1027-1028, 1039-1043
* **Issue:** Each stage is said to be one pull request "stacked with `gh stack`", but the diagram forks S3 into S4, S5 and S6. Design line 168 says "GitHub's stacks are chains", so the stack the diagram shows cannot be built.
* **Suggested change:** Write: "The diagram shows dependencies, not stack order. The `gh stack` chain is S1 → S2 → S3 → S4 → S5 → S6; S4-S6 depend only on S3 and can be reordered or dropped."

### IR-27. E10 has no decision criterion - Severity: Major
* **Reviewers:** ST (M13)
* **Target lines:** 1510-1511
* **Issue:** "and decide whether file text should be shared" gives no threshold, and the passive voice hides who decides.
* **Suggested change:** Write: "If heap use exceeds N × `Commit.Size()`, open the shared-text work (Future Improvements). The author records the decision in `briefs/pr-stacks-sandbox-results.md`."

### Nits

### IR-28. Documentation housekeeping - Severity: Nit
* **Reviewers:** IRR (N8), CD (N6, N11)
* **Target lines:** 1171, 1263-1269, 1371-1377
* **Issue:**
  - No stage adds the `stacks` package row to `docs/architecture.md:159-172`. The rows "obs … one line per request" and "assistant … six tools" (`:162, :170`) will go stale.
  - `tools/stacklabelcheck` and the two new `.sh` scripts are not added to `docs/designs/trials/README.md`.
  - The `.sh` files need SPDX headers, because `Makefile:21-25` (`LICENSE_IGNORE`) does not cover `.sh`.
* **Suggested change:** Add these to the stages that create the files.

### IR-29. ADR-0036 lands in S3, but its first code is in S1 - Severity: Nit
* **Reviewers:** IRR (N9)
* **Target lines:** 1111-1116, 1361-1366 (against 1036)
* **Issue:** `compose.go` (S1) is the first code implementing ADR-0036, which breaks the rule at line 1036.
* **Suggested change:** Move the ADR to S1, or reword the rule.

### IR-30. `?layer=combined` in S3 is undefined - Severity: Nit
* **Reviewers:** IRR (N10)
* **Target lines:** 1332
* **Issue:** No file set is defined for it, because `CombinedFiles` arrives only in S6. It also has no consumer until S6.
* **Suggested change:** Define its files, or move it to S6.

### IR-31. S2 item 6 mentions S3's `OnEvict` wiring - Severity: Nit
* **Reviewers:** IRR (N7), CD (N7), ST
* **Target lines:** 1268 (against 1357)
* **Issue:** "pass the cache's `OnEvict` (S3)" puts S3 work in S2's list.
* **Suggested change:** Delete it from S2.

### IR-32. JSON tags and wire types are incomplete - Severity: Nit
* **Reviewers:** IRR (N5), CD (N3, N13, N14), ST
* **Target lines:** 1068-1071, 1209-1215, 1333-1336, 1403
* **Issue:**
  - **Missing tags:** `StackPull` has no tags for `Number`/`Title`/`State`/`Draft`/`Head`; decoding still works case-insensitively, but `SetStack` will serialize Go field names. `StackView` has none for `Trunk`/`TrunkTip`/`TrunkMergeBase`/`Tip`, and `LabelRun`/`FileLabels` have none either.
  - **`Location.Layer`:** typed as `*LabelRun`, it would serialize `startLine`/`endLine` as 0.
  - **Error bodies:** the 409 and 503 bodies have no Go types, `WriteError` writes only `apitypes.Error` (`middleware.go:177-180`), and it is not said whether `retryAfterSeconds` is top-level.
  - **Wording:** "only `Ref` is set" should read "only `Base.Ref` is set".
* **Suggested change:** State the tags. Give `Location.Layer` a separate `{Kind, Number, Reason}` type. Name the error-body types.

### IR-33. Configuration details - Severity: Nit
* **Reviewers:** IRR (N2), CD (N4)
* **Target lines:** 1143-1147
* **Issue:** The plan does not say that `Stacks` goes on `Config`, not `Limits`. The "has no default" message is hard-coded with a `limits.` prefix (`wsconfig/config.go:195-197`).
* **Suggested change:** Say where `Stacks` lives, and give the exact message for `stacks.maxLayers`.

### IR-34. `Retry-After` parsing already exists - Severity: Nit
* **Reviewers:** CD (N2)
* **Target lines:** 1074-1075
* **Issue:** An unexported parser exists at `internal/model/interactions.go:370-389`.
* **Suggested change:** Share it, or note the deliberate duplication.

### IR-35. `runs.go` patch parsing details - Severity: Nit
* **Reviewers:** CD (N5)
* **Target lines:** 1108-1110
* **Issue:** The parser must accept `\ No newline at end of file`. `internal/diff/parse.go` cannot be reused, because of the standard-library-only rule and because it reads only the new side.
* **Suggested change:** Say the duplication is deliberate, and list the marker in the tests.

### IR-36. S2's `GitHub` interface includes an unused method - Severity: Nit
* **Reviewers:** CD (N9)
* **Target lines:** 1188
* **Issue:** S2's `GitHub` interface includes `GetPullRequest`, which S2 never calls.
* **Suggested change:** Add it in the stage that first uses it (S5), or say why it is there.

### IR-37. S6 hashing cost and scope - Severity: Nit
* **Reviewers:** IRR (N13), CD (N10)
* **Target lines:** 1482-1493
* **Issue:**
  - Hashing every binary or too-large entry changes `Unpack` time and `Commit.Size` for unstacked pages too.
  - Too-large entries are skipped unread today (`archive.go:125-126`), so hashing them means reading them in full.
  - The hash accessor has no name.
  - `KindOther` entries (links, submodules) and mode-only changes appear in `git diff --name-status` but are not compared.
  - The test's archive source is unstated.
* **Suggested change:**
  - State the cost.
  - Name the accessor (for example `Commit.Hash(path)`) and whether its bytes count in `Size()`.
  - State the exclusions.
  - Say where the test archives come from (for example, `testdata` tarballs).

### IR-38. E4 oracle and fixtures - Severity: Nit
* **Reviewers:** IRR (N12), CD (N11), ST
* **Target lines:** 1122-1132, 1371-1377
* **Issue:**
  - The oracle does not cover lines whose blame commit is in no layer's range (for example, amended-away commits in stack 27).
  - No sandbox stack has a closed-but-unmerged layer, so the recording script cannot record that fixture.
  - E4 needs two clones: stacks 29 and 38 are in a different repository, so "the sandbox repository is private" does not explain them.
  - `make-stack.sh` parameters and `stacklabelcheck/main_test.go` cases are not given.
* **Suggested change:**
  - Say that any label other than unknown is wrong for such lines.
  - Mark the closed-unmerged fixture as hand-written.
  - Name both clones, and give the script parameters and test cases.

### IR-39. Wording nits (grouped) - Severity: Nit
* **Reviewers:** ST
* **Cross-reference names:**
  - "the snapshot table" (1106, 1123, 1189, 1198), "the composition table" (1114), "Logs table" (1248) and "the trust table" (1423) do not match any heading. The headings are, for example, "**Each case.**" and "The trust rule, extended".
  - Name the actual heading.
* **Elliptical phrasing:**
  - 1033-1034: "and an unstacked pull request exactly as today". Rewrite: "and leaves an unstacked pull request working exactly as today".
  - 1036-1037: "names the stage until … then that pull request".
  - 1241: "on or off". Rewrite: "whether stack support is on or off".
  - 1301: "reload keeps the page".
* **Unclear instructions:**
  - 1060-1061: "Fix its comment". Rewrite: "Correct `Compare`'s doc comment to say that …".
  - 1184-1185: "every call below goes through it". Name the calls.
  - 1460: "passes the guard". Rewrite: "goes through the guard (`Check`)".
  - 1189-1190: "fetches the Compares … else fetched and stored". Rewrite as one active sentence.
* **Signature formatting:**
  - Some signatures are typed and some are not (`Check(ctx, gh, repo, number, identity)`, `Labels(ctx, snapshot)`).
  - JSON tags appear inline for some fields only (1070-1071).
  - The unnamed run type `{Start, End int; Label}` is used as `[]Run` (1108, 1115). Name it `Run`.
  - 1196: write "returns a `*Changed` error".
  - 1406: `apitypes.Location` is used from inside `apitypes`.
* **Term drift:**
  - `Head`/`LayerBase` (1103) vs `HeadSHA`/`LayerBaseSHA` (1211).
  - "15-second copy" (1165) vs "remembered stack copy" (1256).
  - "the service's check" vs "the stack guard".
  - Gutter "merged #N" (1347) vs the label "already merged (#N)" (line 60).
  - "per page open" (1383) vs "per view" (1384, 1523).
  - "Group 2" (1408, 1416) vs the field `Above`.
* **Vague quantifiers:**
  - 1308: "the headroom recommendation" gives no figure.
  - 1377: "in most layers".
  - 1485: "over-large", without the limit's name.
  - 1226: "today's codes". Name them.
  - 1316: "the four permissions" are not listed. Give a pointer.
* **Fragments and redundancy:**
  - 1114 and 1129 are sentence fragments.
  - 1258: "New … (Create)" says the same thing twice.
  - 1227: the "Added to the body" cell for `stack_check` is the whole body.
  - 1377 and 1531: give the sandbox results path once.
  - 1301: "390 points" should be "390 CSS pixels".
  - 1529: "from S2" should be "in every stage from S2 on".
