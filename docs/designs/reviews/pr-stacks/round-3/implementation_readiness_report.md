# Implementation Readiness Report, round 3 (Stage 9)

**Target:** `docs/designs/pr-stacks.md`, lines 1147-1692 (Detailed Implementation Plan and Verification Plan)
**Codebase:** `the `design/pr-stacks` worktree` (includes PR #43, `PullRequest.Stack`)
**Mode:** REVIEW, single pass, no remediation loop.

## Reviewer status

| Reviewer | Persona | Standard | Status |
| --- | --- | --- | --- |
| `implementation-readiness` | `agents/implementation_readiness.md` | `implementation-readiness-standard.md` | completed |
| `codebase-details` | `agents/codebase_details.md` | `implementation-readiness-standard.md` | completed |
| `style` | `agents/style.md` | none | completed |

Abbreviations used below: IRD = implementation-readiness, CD = codebase-details, ST = style. Code paths are relative to the repository root.

> **Resolution (2026-11-29):** IR-01 to IR-17 and the plan-affecting nits IR-18 to IR-26 are applied in the design's next revision, without another review pass; IR-27's wording items are applied where the rewritten plan still uses those words.

## Verdict

**Ready after the listed fixes.** There are no Blockers. Seventeen Majors remain. Each one is either a decision the plan leaves open or a behaviour that cannot be built as written. Each closes with a local edit to the plan, and none reopens the design. The IRD reviewer's own wording was "close but not ready". Stage 2 (the `catalog.View` flag, logging, the 503 path, the Compare size limit) holds most of the Majors, so S2 should not start until IR-01 to IR-08 are fixed.

| Severity | Count |
| --- | --- |
| Blocker | 0 |
| Major | 17 |
| Nit (grouped) | 11 groups |

Severity reconciliation. Where reviewers disagreed, this report records the decision here:

- ST M2 (`Check`/`Load`) is a Nit here, because IRD and CD both rated it Nit and an unexported helper fixes it without design change.
- ST M7 is a Nit here (IR-21). That test walks the route table and has no rows to add (CD F20, IRD N-i).
- CD F7 is a Major here (IR-08). IRD rated it Nit (N-c), but CD showed that the natural mechanism takes one of the cache's two archive load slots.
- I checked IR-01, IR-02 and IR-03 against the document (1208-1213, 1341-1344, 1418-1435) and the code (`internal/ghclient/client.go:409`, `cmd/workspace/serve.go:144-146`).

---

## Major findings

### IR-01. `catalog.View`'s single `stacks` flag cannot serve both the off case and the logging rule
- **Reviewers:** IRD (F1), CD (F2), ST (M1)
- **Lines:** 1341-1345, 1418-1424
- **Issue:**
  - Line 1342 defines `stacks=true` as "measure from `pr.Base.Ref` and return the stack".
  - Line 1424 calls `View` with `stacks` set in the off case "but the merge base stays today's". One boolean cannot do both.
  - Line 1422 also wants `stack` and `layer` logged whenever GitHub sent a stack. But when the `stacks` block is absent, `Deps.Stacks` is nil, line 1418 passes `false`, and no stack comes back. Goal 9's baseline needs those stacks-off lines.
  - The second caller, `api/assistant.go:86`, is not in S2's file list, and its flag value is not stated.
- **Evidence:** `internal/workspace/catalog/pulls.go:58-112` (`pr` is local; `pr.Stack` is already decoded, `internal/ghclient/client.go:63`); `internal/workspace/api/assistant.go:86`.
- **Suggested change:** Make `View` always return `pr.Stack`, which costs no extra call. Rename the flag `measureFromBaseRef bool` so that it controls only the merge-base call. `viewPull` passes `Deps.Stacks != nil`. Add `api/assistant.go` to S2 item 4 and state the value it passes.

### IR-02. The Compare size limit has no parameter, cannot be enforced by `do`, and makes large layers fail with the wrong reason
- **Reviewers:** IRD (F4), CD (F1), ST (M3)
- **Lines:** 1208-1213, 1355, 1361
- **Issue:**
  - `CompareFiles(ctx, repo, base, head string)` has no limit parameter, yet line 1212 says the caller passes `limits.fileBytes`.
  - `do` reads every body through a fixed 32 MiB `LimitReader` and truncates silently. The result is a JSON decode error, not "too large".
  - `limits.fileBytes` is 1 MiB in the shipped example, and a 300-file Compare with patches often exceeds it.
  - An oversized response is treated as a failure. It is then retried (fetched twice), and the layer and every layer above become "unknown: GitHub did not answer". The snapshot stays uncached, so every request fetches it twice again.
  - The plan does not say whether the limit applies per page or to all the pages of one Compare. The memory bound ("at most eight times `limits.fileBytes`") holds only for the total.
- **Evidence:** `internal/ghclient/client.go:409`; `internal/workspace/wsconfig/config.go:71-72`; `examples/workspace.config.yaml:32`; `internal/workspace/navigation/fetch.go:274-285` (existing limit+1 pattern).
- **Suggested change:**
  - Write the signature as `CompareFiles(ctx, repo, base, head string, maxBytes int64)`, and add the parameter to the `stacks.GitHub` interface too.
  - State that the limit is the combined size of all pages.
  - Read with limit+1 so that overflow is reported.
  - Name the bound and give its reason, or justify `fileBytes`.
  - Make "too large" permanent: not retried, cached as a failure (`source.Permanent`), with its own reason code (for example `too_large`).

### IR-03. `stack`/`layer` on `archive_fetched` and the new `index_loaded` line cannot be produced as specified, so Goal 7's hand check cannot run
- **Reviewers:** IRD (F3), CD (F4, F5)
- **Lines:** 1427-1433, 1563-1565, 1680
- **Issue:**
  - `archive_fetched` is logged from `store.Observe`. It runs inside the cache's detached load, which uses `context.Background()`. `serve.go` says so on purpose: "outside any request, so the line names the commit and not a user". Request `Fields` cannot reach it.
  - One archive can serve several stacks, and only first fetches log, so the lines count fetches, not what one view holds.
  - `navigation.Service` has no logger and no `Observe` hook. `navigation/fetch.go` is not in S2's file list.
- **Evidence:** `cmd/workspace/serve.go:144-159`; `internal/workspace/source/store.go:37-50, 66-76`; `internal/workspace/source/cache.go:144-147`; `internal/workspace/navigation/fetch.go:82-107, 153-159`.
- **Suggested change:** Leave `archive_fetched` unchanged. Record per-request counts on the request line through `Fields`, for example `archives`, `indexes`, `stack` and `layer`, set from the handler, and base Goal 7's check on those. If `index_loaded` is still wanted, add `navigation/fetch.go` and `fetch_test.go` (Modify) with an `Observe func(IndexLoad)` field wired in `serve.go`, and say it carries no request fields.

### IR-04. `stacks.Service` logs three events but is given no logger, and the plan puts those events in `obs/log.go`
- **Reviewers:** CD (F3), IRD (F3)
- **Lines:** 1355, 1363, 1368-1369, 1430-1431, 1506, 1544
- **Issue:** `NewService(cache, calls, maxLayers, fileBytes)` takes no `*obs.Logger`, yet `Load`, `Check` and `Labels` log `stack_loaded`, `stack_changed` and `labels_composed`. S2.5 and S3.5 place those lines in `obs/log.go`. That file holds only `Fields`, `Request` and the generic `Event`, and named events are emitted at the call site.
- **Evidence:** `internal/workspace/obs/log.go:20-131`; `internal/workspace/gateway/gateway.go:194` (`gateway.New(..., log *obs.Logger)` is the precedent); `gateway.go:273` and `api/nav.go:174` emit at the call site.
- **Suggested change:** Add `log *obs.Logger` to `NewService` and emit the events in `stacks`. Limit the `obs/log.go` change to `SetStack` and `SetReader`. List each event's attributes, and add `stacks_enabled`/`stacks_disabled` to the Logs table (727-738).

### IR-05. Goal 2's check compares GitHub's file list with itself, and the "recorded merge base" names no recording
- **Reviewers:** IRD (F5), ST (M6)
- **Lines:** 1441-1442, 1675 (and the recording list at 1273-1277)
- **Issue:** The page's file list *is* `GET /pulls/N/files`, so with the fake serving the recording, the comparison is tautological. Neither `/pulls/N` nor `/pulls/N/files` carries a merge base, so "GitHub's recorded ... merge base" has no source. Round-2 R1 asked that this be checked against GitHub, not against the design's own computation.
- **Evidence:** `internal/workspace/catalog/pulls.go:83`.
- **Suggested change:**
  - For each fixture layer, assert that the file set (path and status) of the planner's own Compare equals the recorded `/pulls/N/files`.
  - Assert that `layerBaseSha` equals the `merge_base_commit.sha` of a separately recorded `compare/{base.ref}...{head}`, the call GitHub's own pull request diff uses (sandbox §8), and add that recording to `record-stack-fixtures.sh`.
  - If no independent source exists, say that only the file list is checked.

### IR-06. Where the 503 rate-limit response is written, and its body type, are still open (round-2 M14 residual)
- **Reviewers:** IRD (F7), CD (F6, F18)
- **Lines:** 1195-1200, 1390-1392, 1396-1402, 1413-1417, 1425, 1454-1456
- **Issue:**
  - The contract row covers "the stack routes", but only the `guarded` wrapper is said to write it, and `stack_view` is unguarded.
  - Every handler ends in `Server.fail`, which maps unknown errors to 502 `github_failed`. `do` changes for every call (1195-1197), so the implementer must decide whether `fail` gains an `ErrRateLimited` case. That would change `pull_view` and the file routes for unstacked pull requests, which is a Goal 8 question.
  - `WriteError` writes only `{error:{code,message}}`. No Go or TypeScript type carries `"stack"` or `"retryAfterSeconds"`.
  - The new codes are missing from `apitypes` constants and from the web `ErrorCode` union.
  - The plan's "typed results" do not match the web client, whose convention is to throw `ApiFailure`.
- **Evidence:** `internal/workspace/api/pulls.go:42-74`; `internal/workspace/api/middleware.go:177-180`; `internal/workspace/api/apitypes/types.go:13-41`; `web/src/api/types.ts:13-29`; `web/src/api/client.ts:19-29, 73-82`.
- **Suggested change:**
  - Add a `failStack`, used by `stack_view`, `stack_check`, `guarded` and stack questions, and state that `pull_view` keeps 502.
  - Define `apitypes.StackChangedError{Error ErrorBody; Stack StackChanged}` and `RateLimitedError{Error ErrorBody; RetryAfterSeconds int}` with JSON tags, and the constants `CodeStackChanged`, `CodeStackTooLong` and `CodeGitHubRateLimited`.
  - Add the web `ApiFailure` subclasses.
  - Record `error_stack_changed.json` and `error_rate_limited.json` examples for the two-way check.

### IR-07. `stackmap.Compare.FilesWanted` has no defined effect, and a plausible reading corrupts labels through the cache
- **Reviewers:** IRD (F10), CD (F12)
- **Lines:** 1243-1244, 1356, 1360
- **Issue:**
  - The `GitHub` interface has only `CompareFiles`, which always fetches files, and the cache key `base+"..."+head` ignores the flag.
  - Suppose `FilesWanted=false` is built as a status-only fetch, like today's `per_page=1`.
  - Rule 3.2's `Compare(merged head...open head)` is the same pair as rule 4's last chain link. The chain link would then get a cached result with no files, and those lines would default to "trunk": a wrong label.
  - `Compare` values that differ only by the flag are also separate keys in the map passed to `Compose`.
- **Evidence:** `internal/ghclient/stream.go:120-138`; `internal/workspace/source/cache.go:30-32`.
- **Suggested change:** Delete `FilesWanted`, so that every planned Compare fetches files. Otherwise, put the flag in the cache key and the map key, and state what a status-only fetch requests.

### IR-08. "One composition per identity" leaves the mechanism open, and the obvious one takes an archive load slot
- **Reviewers:** CD (F7, Major), IRD (N-c, Nit)
- **Lines:** 1502-1507
- **Issue:** `Cache.Get` already gives one flight per key with waiters. But it takes one of the two load slots it shares with archive loads (`maxLoads = 2`) and runs under the archive fetch timeout. A composition that fetches evicted Compares inside `Get` would hold an archive slot while it waits on the network. The plan neither picks `Get` nor rules it out.
- **Evidence:** `internal/workspace/source/cache.go:41-47, 115-167`.
- **Suggested change:** Specify a small single-flight map inside `stacks`: gather the Compares first, outside any slot, then compose. Say why `Cache.Get` is not used.

### IR-09. Pages of merged or closed stacked layers compare from a branch that may be gone
- **Reviewers:** IRD (F2)
- **Lines:** 1342-1344, 1472
- **Issue:** The `base.ref` rule applies whenever GitHub sent a stack, merged layers included. A layer merged mid-stack has a `base.ref` that names the branch of the layer below, and that branch may have been deleted after the merge. `Compare(base.ref...head)` then returns 404, `s.fail` turns it into 404, and the page fails. That breaks line 492 ("a failure in stack data never makes the page fail") and changes CUJ 8 ("today's page", line 278).
- **Evidence:** `internal/workspace/api/pulls.go:51-52`.
- **Suggested change:** Use `base.ref` only when `pr.State == "open"`, and make today's call otherwise. Add a `catalog_test.go` case for a merged stacked layer whose base branch returns 404.

### IR-10. The page check's mismatch handling is open and can loop
- **Reviewers:** IRD (F6)
- **Lines:** 1470-1474
- **Issue:** "shows the notice and reloads on a difference":
  - If `pull_view` is older than the snapshot, reloading the snapshot repeats the mismatch, and the page reloads indefinitely.
  - The check is undefined for merged, closed or unreadable layers (empty `LayerBase`). Those layers would always mismatch.
- **Suggested change:**
  - Skip the check for merged, closed and unreadable layers.
  - On a mismatch, reload the snapshot once.
  - If it still differs, show the notice with a "reload page" action that re-fetches `pull_view`, and stop.
  - Add these cases to `stack.test.ts` and `StackStrip.test.tsx`.

### IR-11. S5 leaves the question's layer, the merged-layer case and the new tool contracts open
- **Reviewers:** IRD (F8); ST (N10, head-mismatch body)
- **Lines:** 1637-1653
- **Issue:**
  - `AskStack {Number; Identity}` does not say which layer the question is about. It could be `body.PullNumber` or a match of the path `sha` against a snapshot head, and the plan does not say what happens when the two disagree.
  - A merged layer's page also sends `stack` (line 651), but rule 5 gives merged layers no Compare in the snapshot, so "files come from the snapshot and its Compare" has no source.
  - The `stack_outline` and `layer_of` schemas (arguments and output text) are not given, so "a new test covers the stack set" has nothing to assert.
  - `list_changed_files` with `layer:"tip"` is undefined: the top layer's own change, or the combined diff that Goal 6 defers?
  - The head-mismatch `409 stack_changed` (1651) does not say whether it carries the `"stack"` body.
- **Suggested change:**
  - The layer is `PullNumber`; answer 400 if its snapshot head is not the path `sha`.
  - Merged or closed layers get today's question without stack tools.
  - Write out both tool schemas.
  - Define `list_changed_files@tip` as the top open layer's own change, or drop `layer` from that tool.
  - State the 409 body.

### IR-12. S5 moves the conversation store to `App.tsx` but does not list the views that own it today
- **Reviewers:** CD (F13)
- **Lines:** 1655-1662
- **Issue:** `useConversation` is called in `PullView.tsx` and `CodeView.tsx`. `App` mounts `PullView` keyed by `owner/repo#number`, and today only the page and `sessionStorage` know the stack number. Both views must change to take the conversation as a prop, and `App` must learn the stack key. Neither view is listed.
- **Evidence:** `web/src/views/PullView.tsx:22, 66`; `web/src/views/CodeView.tsx:18, 59`; `web/src/App.tsx:112-133`.
- **Suggested change:** Add both views (Modify), and say how `App` gets the stack key, for example from `nav/stack.ts` by `pull`.

### IR-13. The S4 group 2 response shape is incomplete (round-2 M10 residual)
- **Reviewers:** IRD (F9), ST (M8)
- **Lines:** 1592-1598
- **Issue:**
  - Text matches for `aboveFrom: "text_search"` and `"no_index_yet"` are `Match` values (path, line, text), not `Location`s, and `StackReferences` has no field for them.
  - "Unknown" uses have no defined `LayerGroup.Number`.
  - Group 2 has no truncation flag, although `UsesOf` caps results at `MaxReferences`.
  - `"text_search"` and `"no_index_yet"` overlap when the tip has no index (design line 612).
  - The clicked word comes from the unexported `navigation.wordAt`.
- **Evidence:** `internal/workspace/navigation/query.go:29, 271`.
- **Suggested change:**
  - Add `AboveMatches []LayerMatchGroup`, or define the conversion from text matches to `Location`.
  - Add `AboveTruncated bool`, and state that `Number: 0` means unknown.
  - Give one condition per `AboveFrom` value.
  - Export `wordAt`, or have `UsesOf` take the position.

### IR-14. The fixture format, its recorder and its converter are a shared contract the plan does not define
- **Reviewers:** IRD (F11), ST (M4)
- **Lines:** 1242-1246, 1273-1278, 1317, 1550-1552
- **Issue:**
  - `record-stack-fixtures.sh` uses `gh api` to record "every Compare the planner asks for". But the planner is Go, and its next Compare depends on earlier answers. A shell script cannot know that sequence unless it runs the planner, or records a fixed superset that can drift from the planner.
  - Four components read the files: the recorder, `testgithub.LoadFixture`, `planner_test.go` (S1) and `tools/stacklabelcheck` (S3). No file naming is given.
  - The conversion from ghclient types to stackmap types lives in `stacks`, which does not exist until S2, so S1 and S3 would each write their own converter.
- **Suggested change:**
  - Have the script run a Go helper (for example `go run ./tools/recordstack`) that drives `stackmap.Planner` against live responses, or list the exact Compares recorded per stack.
  - Specify the file naming, for example `stack.json`, `trunk.json`, `compare/<base>...<head>.json`, `pulls/<n>.json` and `pulls/<n>-files.json`.
  - Put one converter in a named file created in S1, for example `stackmap/fixture` or `stacks/convert.go`, and use it everywhere.

### IR-15. The branch taken if E4 fails is not planned
- **Reviewers:** IRD (F12)
- **Lines:** 1558-1559 (against Open Questions 191-195)
- **Issue:** "S4 starts only after E4 passes". Open Questions names file-level labels as the fallback, but no stage says what changes in `Compose` output, the API or the gutter if E4 fails.
- **Suggested change:** Add a conditional S3 item. For example: "If E4 fails: `Compose` emits file defaults only (no runs); the API and gutter are unchanged; ADR-0036 is amended before merge." Alternatively, state that the plan is revised before S4.

### IR-16. The Verification Plan misses specified behaviours and cites tests that cannot check them
- **Reviewers:** IRD (F13), CD (F21, F22)
- **Lines:** 1371-1374, 1434-1435, 1437-1449, 1672-1682
- **Issue:**
  - No test or row covers `pull_view`'s `stackUnavailable` (too long; off with a reason; absent block gives neither field).
  - No test covers the `Calls` bound of eight that the memory claim rests on.
  - Goal 9's row cites `obs/log_test.go`, which cannot show that `viewPull` and `question` set the fields with stacks on and off.
  - Row 5's `assistant_test.go` is ambiguous, because `assistant/` and `api/` both have one.
  - S5 item 3 lists no handler tests (409, 503, head mismatch, merged layer).
  - No source is given for the SCIP index fixtures Goal 4 needs (existing ones are built by `scip-typescript` at `navigation_test.go:244`).
  - The example-configuration check belongs in `wsconfig/config_test.go` (`TestTheExampleConfigurationIsValid`), not `cmd/workspace/main_test.go`, which would need a scanner to start the binary.
- **Evidence:** `internal/workspace/wsconfig/config_test.go:34-49`; `cmd/workspace/serve.go:210-214`.
- **Suggested change:**
  - Add `stacks_test.go` cases for `stackUnavailable`, and a `calls_test.go` that checks at most eight concurrent calls.
  - Move Goal 9's check to api handler tests (`api/stacks_test.go`, `api/assistant_test.go`).
  - List the S5 handler tests, and say how the S4 index fixtures are produced (script and path).
  - Assert `StacksEnabled(example) == false` in `config_test.go`.

### IR-17. The new fixture's "left behind" contradicts the Terms definition
- **Reviewers:** ST (M5)
- **Lines:** 1271
- **Issue:** Terms (line 63) apply "left behind" to a merged layer, and the open layer above "needs a rebase". "The bottom two merged together and the top left behind" applies the term to the open layer, and does not require both merged layers to be left behind. Both must be, for the fixture to exercise rule 4's multi-link chain and Goal 1. A fixture with one left-behind layer satisfies the current wording.
- **Suggested change:** "three layers whose bottom two are merged together and both left behind, so the top layer needs a rebase".

---

## Nit findings (grouped)

### IR-18. Cache API details
- **Reviewers:** IRD (N-a, N-b, N-d), CD (F8, F9, F10), ST (N6)
- **Lines:** 1221-1228, 1359-1361
- "Optional `OnEvict`" has no Go form, and a positional parameter breaks callers outside S1's file list (`serve.go:142`, `api_test.go:96, 604`, `navigation/fetch_test.go:133`, `source_test.go`). Make it an exported field, as `Store.Observe` is.
- Put replace-on-add in the private `add` (`source/cache.go:187-202`), which `run` also calls, not only in the new `Add`. Otherwise the original M11 stale entry can still happen.
- Say the Compare lookup uses `Cache.Peek` (`cache.go:204-219`), not `Get`.
- Two concurrent `Load`s can fetch the same Compare, against "each fetched at most once" (line 401). Add a per-key single flight, or state that the duplication is accepted.

### IR-19. `Check`/`Load` signatures and the guard's copy
- **Reviewers:** ST (M2), IRD (N-e, N-n), CD (F11)
- **Lines:** 1357-1358, 1365-1370
- `Check` "calls `Load` with that stack read", but `Load(ctx, gh, repo, number)` reads the stack again, which changes the call count in "evicted snapshot rebuilt" tests. Add an unexported `load(ctx, gh, repo, stack ghclient.StackResource)` that both call.
- State the precedence when the guard's read exceeds `maxLayers`: 422 or 409.
- The 15-second copies are dropped only on access, so entries for stacks never read again stay forever. Sweep on insert.

### IR-20. Test fake (`testgithub`)
- **Reviewers:** IRD (N-f), CD (F23, F24), ST (N10)
- **Lines:** 1306-1320, 1348
- `r.URL.Path` is decoded, so `compare/stacks%2Ftrunk...sha` and `git/ref/heads/stacks/trunk` split into extra segments (`testgithub.go:274, 326-331`). Route on `r.URL.EscapedPath()`. S2.1's `/`-in-branch-name test goes through this fake.
- Requests are already recorded and exposed through `Calls()` (`testgithub.go:233-238, 247`), so drop that item.
- State which wins between `SetCompare` and today's Compare derived from a `Pull`'s SHAs. "An unset Compare answers 404, as today" is not quite today's behaviour.
- Give `SetRateLimited`'s status (403 or 429), its headers and the paths it applies to.
- Say whether a pair stored by commit also answers a request by branch name through `SetBranchTip`.

### IR-21. Route registration and route-table tests
- **Reviewers:** CD (F19, F20, F29), IRD (N-i), ST (M7, N8)
- **Lines:** 1160, 1413-1417, 1445-1446, 1512-1513, 1589
- State that stack routes are always registered with `Repo: true`, and that each handler calls `notFound` when `Deps.Stacks == nil`. If they were registered only when on, the access test, which runs with stacks off, would never walk them (`api/router.go:26-41, 81-92`; `api_test.go:454-499`).
- `TestNoRouteShowsARepositoryToAUserWithoutAccess` walks `Routes()` and has no rows (`api_test.go:429-485`). Replace "adds rows" with "covered by the route walk once registered with `Repo: true`".
- S4.3 does not give the `stack_references` path. Cite line 594.

### IR-22. S5 gateway and assistant details
- **Reviewers:** CD (F14-F17), IRD (N-g)
- **Lines:** 1624-1632, 1651-1655
- `File` is built in `assistant.Call` today, not in the handler (`assistant/assistant.go:121-127`). Say that `assistant.Call` builds it from `Subject.Commit` and the tip that `StackSubject.Tip` caches. The signature change also breaks the helper at `gateway_test.go:59`.
- `apitypes.Excerpt.SHA` already exists (`types.go:315-320`). Write "filled from `gateway.Excerpt.SHA`, defaulting to the question's sha in the handler". Leave the gateway's `Excerpt.SHA` empty when the segment has none, so `gateway_test.go:176` is unchanged (Goal 8).
- `nav/excerpts.ts` already keys on sha and path. Say what changes there, or drop it from the list.
- Selections of non-text files are already refused (`assistant.go:140-144`; `api/assistant.go:66-72`), so limit the withholding rule to tool segments.
- Define `excerpt_withheld_no_text`: is it a `withheld` value on the `tool_use` line (`gateway.go:453, 498-512`) or a separate event?

### IR-23. Logging fields
- **Reviewers:** IRD (N-l, N-m), CD (F22), ST (N4)
- **Lines:** 1430-1434
- The request line already logs `user` as the plain login (`obs/log.go:82`, `api/middleware.go:91`), so the 16-hex hash adds no privacy. Drop one of the two, or say why both are kept.
- Say whether `layer` holds the pull request number or the position.

### IR-24. Scripts, tools and docs
- **Reviewers:** all three
- **Lines:** 1178-1180, 1197-1200, 1269, 1273-1277, 1334, 1350, 1354, 1363-1364, 1419, 1509, 1513-1514, 1547, 1553-1559, 1571-1573, 1655
- `make-stacks.sh` (1269) and `make-stack.sh` (1557) differ by one letter. Rename one, for example `make-long-stack.sh`.
- `docs/designs/trials/README.md` indexes every script and says "Python 3 and nothing else". Add it (Modify). Each new `.sh` needs an SPDX header for `license-check` (`Makefile:21-25, 90-91`).
- Fixture directories keyed by stack number alone can collide across the two repositories. Use `testdata/<repo>-<stack>/`.
- `tools/stacklabelcheck/main_test.go` runs under `make check`, so it must not need a clone or network. Say what it tests.
- Say who builds the sandbox pair with more than 300 files for E8, and which file changes if E7 fails.
- The `Retry-After` code at `model/interactions.go:370-390` also parses HTTP dates. Say whether that branch is copied, and point to `statusError.Is` (`client.go:164-170`) as the `ErrRateLimited` pattern.
- Give the "fixed amount per file" in `Size()` a number.
- "Today's two calls" (1347): say which (Compare and ListFiles; three counting `GetPullRequest`).
- Give `Files []FileLabels` a deterministic order, so that the example file is stable.
- Rename the S3 example to `stack_labels.json`, matching the route-named convention.
- Add the new `stacks` package to `docs/architecture.md` (159-172), and update the "six read-only tools" row in S5.
- `Calls` sits in `stacks/calls.go`, but design line 696 puts it "beside the cache's two load slots". Pick one.
- `viewPull` needs `maxLayers` from `Deps.Stacks`. Add an accessor.
- S5.4 changes `stream.ts` but does not list `web/src/api/stream.test.ts`.
- Rule 4's "a link that fails" has no matching `Reason` value (1239-1240).
- E4 does not say whether "already merged (#M)" counts as correct when blame maps the line to layer M.
- E5's procedure is not stated, and it runs before `UsesOf` exists.

### IR-25. Signatures and type names
- **Reviewers:** ST (N2, N3)
- **Lines:** 1209, 1242-1262, 1307, 1341, 1365, 1386, 1502
- `View(ctx, gh, repo, number, webBase string, stacks bool)`, `Check(ctx, gh, repo, number int, identity string)` and `Labels(ctx, gh, repo, snapshot)` would parse with the wrong types, or none, in Go. State every type, as `Load` does at 1357.
- `ghclient.Stack` is never defined; say that PR #43 added it.
- There are three stack types and two `StackLayer`s with different meanings. `CompareResult` is defined twice (1209, 1244), and `Compare` names four things. Add a short note mapping each ghclient type to its stackmap and apitypes counterpart.
- `Run` is used at 1261 but defined only anonymously at 1256.
- `PlannedCompare.Role` has no type and does not cover rule 3's probes. Say whether `Snapshot.Compares` lists every Compare.
- `AtTip()` gives its return type only as "the same".
- `End` is inclusive and `EndLine` exclusive (1256, 1515); mark `EndLine` "(exclusive)".

### IR-26. Formatting and template consistency
- **Reviewers:** ST (N1, N8)
- **Lines:** 1188-1192, 1296-1297, 1381-1384, 1394-1404, 1513-1517, 1590-1595, 1600, 1648, 1655, 1670, 1676
- Backslash-escaped backticks inside code spans end the span in CommonMark, so the struct tags render broken. Use double-backtick delimiters, or fenced `go` blocks, which also fix the long one-line struct literals.
- "Type / Scope" is missing at 1176, 1334, 1485, 1491, 1523, 1544, 1571, 1609, 1615 and 1666.
- Web paths omit `web/src/` (1600, 1655), and `apitypes/...` is relative (1509, 1586).
- The HTTP contract is a bold paragraph inside S2 item 3. Give it its own heading, and move the 200 row's success body out of the "Added beside `error`" column.
- The Verification Plan is a `###` sibling of the stages. Make it `##`.
- `StackLayerState.HeadSHA` has no JSON name.
- Goal 3's row omits `runs_test.go`.

### IR-27. Wording (grouped)
- **Reviewers:** ST (N4-N7, N9), CD (F27)
- **Term drift:**
  - 1201: stack 3 is in this repository, not the sandbox. Write "stack 3 (this repository) and sandbox stack 13".
  - 1327: "the service's check with a 15-second copy". Use "the stack guard".
  - 1596: "Group 2" against `Above`.
  - 1535: the gutter's "merged #N" against the label "already merged (#N)".
  - 1538: "…" against design line 486's "labels loading".
  - 1678: "a file with no text" against 1631's "held only as a mark".
  - 1640: name the four reading tools.
  - 1581: "If E5 requires it". Write "If E5 shows the exact lookup misses".
  - 1170-1172: the SCIP coordinate space is missing from the coordinate rule.
- **Elliptical or garbled sentences:** 1164, 1178, 1200, 1213, 1306, 1328, 1413-1414, 1420-1422, 1462-1464, 1485, 1649.
- **Vague quantifiers:**
  - 1212: "GitHub's limit". Write "300, per E8".
  - 1328: "the cases set out".
  - 1558: "in most layers".
  - 1564: "at 52 calls". Say exactly or at most.
  - 1615: "~50 MB".
- **Overlong sentences to split:** 1357-1363, 1418-1424, 1550-1559, 1624-1629, 1658-1662.
- **Passive voice hiding the actor:** 1285 ("checked by hand once"), 1330, 1494, 1558. Name the stage author and where the result is recorded.

---

## Round-2 item status (as they bear on the plan)

| Item | Status | Evidence / residual |
| --- | --- | --- |
| R1 (one source for the layer base commit) | Partly resolved | Compare by `base.ref` (1342-1348); `/pulls/N` and `/files` recorded (1273-1277); lagging `base.sha` test (1347-1348). Open: Goal 2's check is circular (IR-05); merged layers can fail (IR-09); the page-check reload is unbounded (IR-10). CD rated it resolved; IRD found the residuals. |
| R2 (`viewPull` sees the stack) | Partly resolved | `View` returns the stack (1341-1344), and the cases are listed (1418-1424). The off-case and absent-block logging contradict the single flag, and the `assistant.go` caller is unlisted (IR-01). |
| R3 (`stackmap` and Service API) | Resolved, with residuals | Own input types (1242-1246), planner (1247-1255), `Load` loop (1357-1363), constructor and interface (1355-1356), `Labels` (1502). Residuals: IR-02, IR-04, IR-07, IR-19. |
| M1 (`base.ref` per layer) | Resolved | 1192, 1240, 1254-1255, 1272. |
| M2 (ordered merged-layer procedure) | Resolved | 1249, 1252, 1271, 1283-1284. Fixture wording: IR-17. |
| M3 (expressible "unknown") | Resolved | 1238-1241, 1256, 1260-1261, 1513-1519, 1528-1540. |
| M4 (one failed Compare) | Resolved | 1280, 1361-1363, 1373-1374. The oversized case is new: IR-02. |
| M5 (drop `?current=`; merged and closed pages) | Resolved | 1444, 1472, 1480. New merged-layer issue: IR-09. |
| M6 (trunk by commit, keys, `/` in names) | Resolved | 1193-1194, 1202, 1348, 1360, 1362-1364, 1385. Fake caveat: IR-20. |
| M7 (narrowed fail-closed) | Resolved | 1626-1632, 1678. Dead selection case: IR-22. |
| M8 | Resolved (plan part) | `stack_changed` logged (1368-1369, 1431). The trigger is at 527-528, outside the range. |
| M9 (defer the unevidenced) | Resolved | 1571-1573, 1581-1584, 1679. |
| M10 (group 2 edge cases) | Partly resolved | Local symbols excluded (1578, 1584); tip-label rule (1596-1597). Open: text-match shape, unknown group, truncation (IR-13). |
| M11 (cache `Add`, eviction, concurrency) | Partly resolved | 1221-1228, 1504-1507. Open: single-flight mechanism (IR-08); private `add`, `OnEvict` form and duplicate fetches (IR-18). |
| M12 (fallbacks, experiments, fixtures) | Resolved | 1176-1181, 1270-1271, 1550-1556, 1616-1617. The E4 failure branch is new: IR-15. |
| M13 (cost formula; Goal 7 log lines exist) | Partly resolved | The hand check names `archive_fetched` and `index_loaded` (1563-1565), but neither can carry stack and layer as specified (IR-03). |
| M14 (remaining plan gaps) | Partly resolved | Guarded routes, contract, route rows, web API files, fake API, S5 `File`, coordinate rule, stage chaining, `ErrRateLimited` (1149-1200, 1306-1320, 1394-1417, 1512-1513, 1589, 1624-1655). Open: the 503 placement and envelope (IR-06); the Goal 9 test citation (IR-16). |
| M15 (decision records) | Not plan-bearing | 1131-1143, outside the range. |
| N1 (ADR timing, JSON tags) | Mostly resolved | ADR-0036 lands with S1 (1322-1330); tags mostly given. Remaining: IR-25, IR-26. |

## Coverage note

CD checked every path, type, function and line reference the plan cites. It found no reference that is missing where the plan says it exists today; the errors are signature mismatches and unlisted files (IR-01, IR-02, IR-03, IR-12). Among the references confirmed correct:

- `ghclient`: `REST`, `do`, `statusError`, `Compare`, and `PullRequest.Stack` from #43 (`client.go:60-74`).
- `source.Cache` and `NewKey`, and the `wsconfig` limits.
- `catalog.View` (`pulls.go:58`), the route tests, and `apitypes` names, with no collisions.
- `gateway` and `assistant` tools (six, and their test), and `model/interactions.go:372`.
- ADR numbers 0035-0038 are free.
- Every web file marked Modify exists, and every one marked Create does not exist yet.
