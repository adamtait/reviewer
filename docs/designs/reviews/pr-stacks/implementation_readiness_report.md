# Goldfish Review Report: Stage 9, Implementation Readiness Test

**Target:** `docs/designs/pr-stacks.md` (lines 831-1185, Detailed Implementation Plan and Verification Plan)
**Mode:** REVIEW, single pass (no remediation loop)
**Standard:** `resources/document_standards/implementation-readiness-standard.md` (implementation-readiness and codebase-details lenses; the style lens used no standard)

## Reviewer Status

| Reviewer | Status | Raw findings (B / M / N) |
| --- | --- | --- |
| `egm-implementation-readiness` | completed | 5 / 15 / 5 |
| `egm-codebase-details` | completed | 2 / 19 / 9 |
| `egm-style` | completed | 0 / 10 / 18 |

Both technical reviewers say the plan is **not ready**. The style reviewer says it is "ready after the Major items are fixed", but that verdict covers wording only.

## Summary

After deduplication: **5 Blockers, 25 Majors, 12 Nits** (42 findings).

Most of the file paths, types and functions the plan names exist and match the code. All three reviewers independently confirmed these: `Compare` with `per_page=1`, `ChangedFile.Patch`, the 403-only rate-limit handling, `ix.at`, `MaxReferences`, `keyOf`, `navigation.Service.Lookup`, `NewKey`, `closed.ts`, `catalog.View`, `gateway.Segment`, the rules test's `os/exec` check, the `make` targets, and ADR numbering from 0035.

The problems fall into three groups:
- One false claim about existing code (IR-01).
- Data paths the plan never decides. The biggest is how stack-wide handlers get the snapshot when the service stores none (IR-02).
- Composer inputs that cannot produce the labels Goal 3 requires (IR-04).

Severity rule: where reviewers disagreed, this report uses the higher severity, unless the finding is wording-only.

---

## Blockers

### IR-01. `PullRequest.Stack` does not exist
- **Reviewers:** implementation-readiness (Blocker), codebase-details (Blocker), style (Major)
- **Target lines:** 852; 976 depends on it
- **Issue:** S1 item 1 says "`PullRequest.Stack` already exists (pull request #43); no change to it." The field does not exist. S2 item 3 copies `pr.Stack` into `PullView.Stack`, so S2 does not compile as written. The plan never gives the field's shape. Pull request #43 is the Action's `HEAD^1` fix (sandbox §7, §7a) and would not add a stack model.
- **Evidence:**
  - `internal/ghclient/client.go:40-60` has no `Stack` field.
  - No `.go` file under `internal/ghclient` mentions `Stack` (checked again by the synthesizer).
  - `internal/workspace/testgithub/testgithub.go:479-503`: `pullJSON` sends no `stack`.
  - `CHANGELOG.md` has no #43 entry.
- **Suggested change:**
  - Make S1 item 1 a Create: add `Stack *PullStack \`json:"stack"\``, with `PullStack {ID int64; Number, Position, Size int; Base Ref}`, matching sandbox-results.md:60-65.
  - Add a decode test, and add `Stack` to `testgithub.Pull`.
  - State that `PullView.Stack.Trunk` is `pr.Stack.Base.Ref`.

### IR-02. Stack-wide handlers have no source for the snapshot
- **Reviewers:** implementation-readiness (Blocker), codebase-details (Blocker)
- **Target lines:** 954-962, 1034-1038, 1043, 1082-1089, 1118-1127, 1146-1153
- **Issue:** Several handlers need the full `stackmap.Snapshot`:
  - `Labels(ctx, gh, repo, snapshot, guard)`
  - `stack_references`, which needs the tip and the layer heads
  - `StackSubject{Snapshot; ...}`
  - `stack_files`, which needs the trunk merge base and the tip

  But guarded requests carry only `?layer=N` and `X-Workspace-Stack: <n>:<identity>`, and the service stores nothing. The guard's 15-second copy of `GET /stacks/{n}` has heads, but not the trunk merge base, the layer base commits, up-to-date state, or left-behind status. The implementer must choose between approaches with very different cost, trust and memory:
  - **(a)** Re-run `stacks.Load` per request. This costs about 2.4 calls per layer each time and breaks Goal 7.
  - **(b)** Cache the snapshot by identity.
  - **(c)** Have the browser send the snapshot in a POST body. The round-2 findings brief recommended this (B2), and the plan moved to GET plus a header without replacing it.
- **Evidence:**
  - `internal/workspace/api/router.go:43-64`: `Deps` has no snapshot store or cache.
  - `internal/workspace/api/pulls.go:25-40`: `asUser` gives a client and a repository only.
  - `docs/designs/briefs/pr-stacks-github-api-notes.md:44-46` lists what `/stacks/{n}` returns.
- **Suggested change:** Pick one approach and write down the handler code path.
  - For (b): cache `Snapshot` under `NewKey(owner, repo, identity, "snapshot")` when `stack_view` builds it, give the size charged, and on a miss rebuild with `Load` and compare identities.
  - For (c): give the route methods and bodies, and say which fields the service must check before trusting the trunk merge base and layer base commits sent by the browser.

### IR-03. A layer page's file list and `CodeView` are not pinned to the snapshot
- **Reviewers:** implementation-readiness (Blocker), codebase-details (Major)
- **Target lines:** 964-971, 1019-1021
- **Issue:** S2 item 9 takes the page's head and layer base commit from the snapshot. The file list, however, still comes from `pull_view`, which lists files at the pull request's *current* head. `CodeView` also re-reads the pull request live and compares against the live `headSha` and `mergeBaseSha`. After a push, the page draws the current file list between snapshot commits. That breaks the design's rule that every part of the page shows the same moment. Neither `StackView` nor `StackLayer` carries files. The plan does not say which head wins when they differ, or whether the reader is told. The round-2 brief raised this as M3.
- **Evidence:**
  - `internal/workspace/catalog/pulls.go:79-83`: live Compare and `ListFiles`.
  - `web/src/views/PullView.tsx:105`: reads `pull.files`.
  - `web/src/views/CodeView.tsx:94-106, 189, 259`: live `api.pull(...)` and comparisons against the live SHAs.
- **Suggested change:** Choose one, and add `CodeView.tsx` to S2 so it reads the snapshot:
  - add `Files []ChangedFile` per `StackLayer`, counted in Goal 7; or
  - serve the list from the S3 label data; or
  - keep the live list, and show the stack-changed notice when `pull_view.headSha` differs from the snapshot head.

### IR-04. The composer's inputs cannot produce out-of-date or left-behind labels
- **Reviewers:** implementation-readiness (Blocker), codebase-details (Major)
- **Target lines:** 891-898, 906-910, 1034-1036
- **Issue:** `Compose(inputs []LayerFiles)` applies each layer's GitHub patch on top of the result for the layer below. That only works when each patch is measured from the head of the layer below. Two cases break it:
  - **Out-of-date layer:** its patch starts at the *old* lower head. Unknown case 3 ("a file a layer below changed after it was built") needs the files that differ between the layer base commit and the current lower head. No input carries those: `LayerFiles` has only `UpToDate bool`, and `CompareStatus` uses `per_page=1`. A lower-layer edit that keeps the line count passes the hunk check and leaves a wrong label. That breaks Goal 3 ("a label is never a wrong layer").
  - **Left-behind layer (CUJ 5, sandbox §6):** #15's file list is measured from the trunk and already contains #14's `config.ts`. Applying #14's patch and then #15's patch applies those lines twice. The result is "unknown", or #15 labels where CUJ 5 requires "already merged (#14)".
- **Suggested change:** Specify both procedures and their call costs:
  - For out-of-date layers: either a file-listing Compare (layer base commit to lower head), or a rule that every path touched by both the layer and any lower layer is "unknown".
  - For left-behind layers: start from the trunk-merge-base list, and label lines that match the merged layer's added lines "already merged (#N)".
  - Add both cases, with expected outputs, to the S1 test table at 906-910.

### IR-05. The S5 assistant cannot read the layer's description and files "from the snapshot"
- **Reviewers:** implementation-readiness (Blocker), codebase-details (Major)
- **Target lines:** 1126-1127
- **Issue:** The snapshot holds neither the description nor the file list. `StackLayer` (969) and `StackPull` (854) have no body or files, and GitHub's `/stacks/{n}` returns no body. `stack_outline`'s changed-file count (design line 495) has no source either.
- **Evidence:**
  - `docs/designs/briefs/pr-stacks-github-api-notes.md:44-46`.
  - `internal/workspace/api/assistant.go:86-92` fills `assistant.Pull` from `catalog.View` today.
- **Suggested change:** Name each source. For example:
  - Files: the cached label data's per-layer file list.
  - Description: `GetPullRequest`, checked so that `head.sha` equals the snapshot head, failing as "stack changed" otherwise.
  - Alternatively, add `Body` to the snapshot and state the size cost.

---

## Major

### IR-06. The guard cannot name the changed layers from a hash
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 958-960, 970-971, 983
- **Issue:** `Check(ctx, gh, repo, number, identity) (changed []int, err error)` receives only a one-way hash. The 409 body `StackChanged{Layers []int}` must list the layers whose head or state moved (design 378-380, 385-387). A hash cannot tell you that.
- **Suggested change:** Choose one:
  - send the ordered (number, state, head) list, or a per-layer digest, with guarded requests;
  - have the service remember the list by identity (ties to IR-02);
  - have the 409 return GitHub's current list and let the browser work out the difference.

### IR-07. The snapshot's data shape and up-to-date rules are incomplete
- **Reviewers:** implementation-readiness, codebase-details, style
- **Target lines:** 884-893, 954-957, 967-971
- **Issue:**
  - **Left-behind flag:** nothing marks a merged layer that was left behind, as opposed to one that reached the trunk. The composer (1035), the strip's "needs a rebase" (1018) and the CUJ 5 collapse all depend on it.
  - **All-merged stack:** `Tip` and `TrunkMergeBase` are undefined when no layer is open, and fixture stack 3 (Goal 1) is exactly this case.
  - **`Tristate`:** `Layer.UpToDate` is a `Tristate`, which is never defined. `LayerFiles.UpToDate` is a `bool`, and nothing maps Unknown to either value. Mapping Unknown to true would produce wrong labels.
  - **Up-to-date rules left open:**
    - whether `identical` counts as up to date (the rule says `ahead`, but 877 tests `identical`);
    - what value merged layers get;
    - when the value is Unknown;
    - whether one failed Compare fails the whole `Load`.
  - **Missing cases:** the bottom layer's reference (the trunk tip, or the trunk merge base, as sandbox §2 says); a merged layer's `LayerBase`; closed-but-unmerged layers.
  - **Call order:** for a merged neighbour, which Compare comes first. The ancestry Compare is not counted in the budget at 955.
  - **Identity:** the hash algorithm and encoding are not named.
- **Suggested change:**
  - Add a rules table to S1 item 4 that covers each case above.
  - Define `Tristate` (Yes, No, Unknown) in `snapshot.go` and use it in `LayerFiles`. State that `Compose` treats Unknown as out of date.
  - Add a `LeftBehind` (or `InTrunk`) field and say how `Load` sets it.
  - Name the identity hash, for example hex SHA-256 over a fixed text form.

### IR-08. The `maxLayers` window, identity and label cache key do not fit together
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 886-890, 954, 958, 1037
- **Issue:**
  - `Identity(s)` hashes a snapshot whose layers are already windowed, but the guard computes identity from the full `GET /stacks/{n}`, and `Check` has no `open` or `max` argument. For any stack longer than `maxLayers`, every guarded request returns 409.
  - Readers with different windows can share a label cache key while their "outside the window" sets differ.
  - Layers below the window start out as "in the trunk", which is a wrong label.
  - Undecided: whether `Tip` is the top of the window or of the stack; the tie-break for an uneven window; what happens when the reader moves outside the window.
- **Suggested change:** Define identity over the full ordered list from GitHub. Put the window bounds in the label cache key. Label lines below the window "unknown", not "in the trunk". State the tie-break and the move-outside behaviour.

### IR-09. The HTTP error contract is missing
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 961-962, 970-971, 982-984, 1043
- **Issue:**
  - Every error today is `apitypes.Error{error:{code,message}}`, and the web `call()` reads only `code` and `message`. The plan does not say where `StackChanged{Layers}` goes in a 409.
  - These cases have no status code or error code:
    - stack unreadable;
    - rate limited with retry-after;
    - a missing or malformed `X-Workspace-Stack`;
    - a header stack number that differs from the path's `{n}`;
    - `?layer=` or `?open=` missing, naming a merged layer, or naming a pull request outside the stack.
  - The success body of `stack_check` is not given.
- **Evidence:** `apitypes/types.go:13-41`; `api/pulls.go:45-74` (`fail()` has no case for these); `web/src/api/client.ts:73-82`.
- **Suggested change:** Give the exact JSON for each case, including the 409 body, the error codes, and the `stack_check` success body.

### IR-10. How the service knows stacks are enabled, and who sets `StackUnavailable`
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 971, 976-977, 984, 991-992, 997
- **Issue:**
  - `catalog.View(ctx, gh, repo, number, webBase)` has no "stacks enabled" input. `api.Deps` has no stacks, guard or cache field. `viewPull` is not in the file list.
  - Nothing says who sets `StackUnavailable{Reason}` or with which reasons. `catalog.View` cannot see stack read errors.
  - CUJ 7 (228-233) shows a line explaining that the cache is too small. S2 item 5 says that when stacks are disabled, `PullView` has no `stack` field, which leaves nothing to show.
- **Evidence:** `catalog/pulls.go:58`; `api/pulls.go:91-109`; `api/router.go:43-64`.
- **Suggested change:** Give the new `Deps` fields and the new `View` signature, or have the handler set the fields after `View` returns. List the reason strings and which code sets each. Say whether "disabled because the cache is too small" carries a reason.

### IR-11. JSON wire contracts for the new types are not given
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 967-971, 1044-1046, 1085-1088, 1146
- **Issue:**
  - **Tags and `omitempty`:** none are given for `PullView.Stack`, `StackUnavailable`, `Location`'s `Kind`/`Number`/`Reason`, or any `Stack*`/`Label*` type. `web/src/api/examples.test.ts:72-81, 113-118` checks `pull_view.json` and `references.json` key for key, so fields without `omitempty` break Goal 8.
  - **Undefined values:**
    - the string values of `LabelRun.Kind`;
    - how the trailing "in the trunk" run is written, given that the composer has patches but no file lengths;
    - the fallback-label values;
    - the response wrapper for `stack_files`;
    - whether a question names its stack in a field on `apitypes.Ask` or only in the header.
- **Suggested change:** Give the JSON tags, `omitempty` on every new optional field, the enum strings, and the trailing-run encoding.

### IR-12. Line ranges do not say whether the end is inclusive
- **Reviewers:** style
- **Target lines:** 899-901, 1045-1046
- **Issue:**
  - The API uses 0-based lines with an exclusive end (1045-1046).
  - Stackmap counts from 1 "as the gateway already does", but the plan does not say the end is inclusive, as it is in the gateway. The conversion is an off-by-one trap.
  - "In that layer's head coordinates" is wrong for `Tip()`.
- **Evidence:** `internal/workspace/gateway/gateway.go:35` ("counted from 1, inclusive").
- **Suggested change:** "Runs of `{StartLine, EndLine, Label}`, counted from 1 with `EndLine` inclusive, as in `gateway.Segment`, at layer n's head, or at the tip for `Tip()`. The handler converts to 0-based lines with an exclusive end."

### IR-13. The `ghclient` additions leave decisions open and duplicate `ListFiles`
- **Reviewers:** implementation-readiness, codebase-details, style
- **Target lines:** 856-858, 864-871, 873-878
- **Issue:**
  - **Duplication:** `ListFiles` already pages 100 at a time and decodes `patch`, so `ListFilesWithPatches` duplicates it. `ListFiles` lives in `client.go`, not `stream.go`.
  - **Truncation:** "stopped at 3,000 files" has no rule. The existing rule uses `PullRequest.ChangedFiles`, which would cost one extra `GET /pulls/N` per layer, outside the Goal 7 budget.
  - **`FilePatch.Omitted`:** no rule is given. `Changes == 0` cannot tell an empty added file from a binary one. Sandbox §5 suggests "no patch, 0 changes, not renamed" means unknown.
  - **`RetryAfter()`:** no type is named, and nothing says what it returns when GitHub sends only `X-RateLimit-Reset`, or whether the existing "rate limit" message (asserted at `client_test.go:139, 272-281`) is kept.
  - **`GetStack`:** whether it joins the `Client` interface (which every fake implements) or is a `REST` method like `GetRepo`. Also, which interface `stacks.Load` takes as `gh`.
  - **Test placement:** `CompareStatus` tests belong beside `TestCompareReturnsTheMergeBase` in `stream_test.go:131`.
- **Evidence:** `client.go:56-59, 125-133, 271-303, 405-406`; `catalog/pulls.go:104-105`.
- **Suggested change:** Add `Changes int` to `ChangedFile` and reuse `ListFiles`. Then state:
  - the truncation rule (`len(files) >= 3000`, or a counted `GetPullRequest`);
  - the `Omitted` rule;
  - the error type, for example `*ghclient.RateLimitError`, and its fallback when the header is missing;
  - where `GetStack` lives.

### IR-14. Rate-limit policy and the "small-load bound" are underspecified
- **Reviewers:** codebase-details, style
- **Target lines:** 954-957, 961-962, 997
- **Issue:**
  - Nothing says whether the service waits (and for how long; `limits.waitSeconds` exists for providers) or fails at once.
  - Archive `download()` maps 403 to forbidden only, and the plan does not say whether that changes.
  - The bound's type, owner and callers are not given: whether guard reads and the S3 files calls go through it. S3 item 1 says nothing about it.
  - "Small-load bound" is a term the plan coins and never defines.
- **Evidence:** `internal/ghclient/stream.go:86-91`; `apitypes/types.go:25-41`.
- **Suggested change:** State the wait-or-fail policy. Name the bound, for example a `chan struct{}` of size 8 in `stacks`, created in `serve.go`. List every caller that goes through it.

### IR-15. The label cache would occupy archive load slots, and the cache has no `Put`
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 1037-1038 (against design 531-533)
- **Issue:**
  - `source.Cache` offers only `Get` with a loader, which runs inside the two shared `maxLoads` slots, under `FetchSeconds`, detached from the request, with the first caller's credentials. It also offers `Peek`. There is no `Put`.
  - Composing labels through `Get` puts up to 50 files calls behind archive downloads, which design 531 forbids.
  - The cached value must implement `Sized`, and the api layer has no handle on the cache.
- **Evidence:** `internal/workspace/source/cache.go:35-47, 115-167`; `cmd/workspace/serve.go:142-184`; `api/router.go:43-64`.
- **Suggested change:** Add `Cache.Put`, or a slot-free `Get` variant, or a separate cache. Then specify `(*stackmap.Labels).Size()`, the new `Deps` field, and the timeout and context composition runs under.

### IR-16. Log lines and the Goal 7 and Goal 9 measures belong to no stage
- **Reviewers:** implementation-readiness, codebase-details, style
- **Target lines:** 997-998, 1038, 1172, 1174 (and the Logs section, 557-564)
- **Issue:**
  - `stack_loaded`, `stack_changed` and `cache_evicted` appear in no stage. `cache_evicted` needs a hook in `source/cache.go:187-202`.
  - Adding `stack` and `layer` to `pull_view` and `question` needs new fields and setters in `obs.Fields`.
  - Verification row 9 cites "S2 and S5 log tests" that no item defines.
  - Goal 7's "peak archive count" has no counter. `archive_fetched` logs cache totals only (`serve.go:155-158`).
- **Evidence:** `internal/workspace/obs/log.go:23-32`.
- **Suggested change:** Assign each log line, with its fields, to a stage and a file:
  - S2: `pull_view` fields, `stack_loaded`, `stack_changed`.
  - S5: `question` fields.
  - The cache's stage: `cache_evicted` and a peak-archive counter.

### IR-17. Conversation state and stack context are lost when the reader moves between layers
- **Reviewers:** implementation-readiness
- **Target lines:** 1094-1096, 1129-1133
- **Issue:**
  - `useConversation` keeps its state inside the component, and App mounts a new PullView for each pull request. Moving to another layer therefore drops the conversation.
  - "Keyed by stack within the tab" needs a storage decision. Lifting state into `App.tsx` adds a file that no stage lists. Using `sessionStorage` changes the behaviour stated at `conversation.ts:13`.
  - CodeView's address has only `?pull=N`, so it cannot find the stack it belongs to.
- **Evidence:** `web/src/nav/conversation.ts:13, 65-71`; `web/src/views/PullView.tsx:77`; `web/src/router.ts:16, 94`.
- **Suggested change:** Specify the store and its key. Say how CodeView finds its stack: an address parameter, or a lookup from pull request to stack.

### IR-18. Files missing from the stage file lists
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** whole plan
- **Issue:** These files must change but appear in no stage:
  - `web/src/App.tsx` (S6 view dispatch at 111-134; S5 if the conversation moves there)
  - `web/src/api/stream.ts` (questions use its own `fetch` at 76-94, so S5's guard header goes here)
  - `web/src/api/types.ts`, `client.ts` and `examples.test.ts` for S3, S4 and S6
  - `web/e2e/journeys.spec.ts` and `web/e2e/fake-api.ts` (line 1177 relies on `make web-e2e`)
  - `web/src/nav/excerpts.ts`
  - `internal/workspace/obs/log.go` and `log_test.go`
  - `internal/workspace/source/cache.go`
  - `internal/workspace/api/pulls.go` (`viewPull`) and `router.go` (`Deps` fields, not only routes)
  - `internal/workspace/catalog/catalog_test.go`
  - `api_test.go`, `nav_test.go` and `assistant_test.go` for the S3-S6 handlers
  - `cmd/workspace/main_test.go`, if start-up logging is tested
- **Suggested change:** Add each file to the stage that needs it.

### IR-19. The example configuration contradicts the Goal 8 check
- **Reviewers:** implementation-readiness, codebase-details, style
- **Target lines:** 1026-1027, 1173
- **Issue:**
  - S2 item 10 puts `maxLayers: 50` in the example. Goal 8 tests "the example config without `stacks`".
  - The example's `cacheBytes` is 1 GiB, exactly 3 × 256 MiB + 2 × 128 MiB, so an active block passes the cache check and turns stacks on.
  - That exact fit also leaves zero headroom for label data, which is charged to the same cache (1037). At the example's settings, a stack page evicts an archive.
- **Evidence:** `examples/workspace.config.yaml:30-34`; `wsconfig/config_test.go:34-49`.
- **Suggested change:** Ship the block commented out, and name the configuration the Goal 8 test loads. Decide whether label bytes are reserved in the start-up check.

### IR-20. "Existing tests unchanged" contradicts the plan, and the read-only route walk does not exist
- **Reviewers:** style, codebase-details, implementation-readiness
- **Target lines:** 989, 1173
- **Issue:**
  - Many stages modify existing test files: S1 items 3 and 7, S2 item 5, S3 item 3, S4 item 1, S5 items 1 and 2.
  - `TestTheRouteTableMarksWhatNeedsASession` must be edited whenever a route is added.
  - S2 item 5 extends a "read-only" route walk that does not exist. The only walk checks access.
  - With stacks disabled, the new routes return 404, so the access walk passes trivially.
- **Evidence:** `internal/workspace/api/api_test.go:454-499, 518-536`.
- **Suggested change:** Reword the check as "every existing test case passes with no edits to its assertions; new cases are added beside them". Mark the read-only walk as Create and say what it asserts, for example that the stand-in saw only GETs. Run the walk with stacks enabled.

### IR-21. The test fake is underspecified
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 905, 927-932
- **Issue:**
  - The fake answers Compares only for a pull request's exact (BaseSHA, HeadSHA) pair and returns 404 for anything else. "Compares answered by any SHA pair" needs a commit model or a setter.
  - `File` has no `patch` or `changes`, and the files route does not paginate.
  - There is no stacks route, and `Pull` has no `Stack` field.
  - The "switch to change a stack between two calls" has no API.
  - "Fixtures recorded from the sandbox" gives no format, location or recording procedure, and the sandbox repository is private.
- **Evidence:** `internal/workspace/testgithub/testgithub.go:38-58, 85-92, 316-344`.
- **Suggested change:** Give the fake's new API signatures, for example `SetCompare(owner, name, base, head, Compare{...})` and `SetStack(...)`. Keep today's 404 for unknown pairs. Name the fixture directory and format.

### IR-22. The Goal 2 check is tautological
- **Reviewers:** implementation-readiness
- **Target lines:** 1167
- **Issue:** "File list equals the fake's `/pulls/N/files`" passes with no S2 code, because the list comes straight from that call. The check does not test the decision that matters: that the layer base commit equals GitHub's merge base, including for an out-of-date layer.
- **Suggested change:** Assert `StackLayer.LayerBaseSHA == fake MergeBase` for each fixture layer. Add a test of the page's head and base when the snapshot differs from `pull_view`.

### IR-23. The S6 combined file list will not equal `git diff --name-status`
- **Reviewers:** implementation-readiness, codebase-details, style
- **Target lines:** 1146-1148, 1171
- **Issue:**
  - `source.Commit` keeps only `Kind` for binary and too-large files, so "marks compared as marks" hides every changed binary file.
  - `git diff --name-status` reports renames as `R` by default, while `CombinedFiles` reports an add and a delete.
  - A unit test has no git repository to run against.
- **Evidence:** `internal/workspace/source/archive.go:45-66, 122-154`.
- **Suggested change:** Either keep a hash for each non-text entry in `Unpack` (this adds `archive.go` to S6), or list such files as "may differ". Compare against `git diff --no-renames --name-status <trunk merge base> <tip>`, recorded as a fixture from the sandbox clone.

### IR-24. Hand checks and experiments have no harness, procedure or owning stage
- **Reviewers:** implementation-readiness, codebase-details, style
- **Target lines:** 1063-1068, 1172, 1180-1181
- **Issue:**
  - E4 is Goal 3's pass mark, but it has no harness location (earlier trials live in `docs/designs/trials/`). It does not say how commits map to layers for `git blame`.
  - Nothing says how the "generated 50-layer stack" is built.
  - E5, E6, E7 and E10 have no steps, pass marks or owning stage.
  - The Goal 7 hand check ("after S3 and S6") is missing from the list.
  - E7's fallback changes files that no stage lists.
- **Suggested change:** Add an item for each experiment and hand check, with its file, inputs, steps, recorded outputs and pass mark. Assign each to a stage.

### IR-25. The cross-stack references algorithm leaves decisions open
- **Reviewers:** codebase-details, implementation-readiness
- **Target lines:** 1075-1080, 1085-1089, 1110
- **Issue:**
  - `ix.uses` is keyed by the exact symbol, so `WithoutVersion(symbol)` alone finds nothing. The implementer must choose between a second map built in `Build` and a linear scan.
  - `UsesOf` is "checked against the commit's text" but takes no `asked` word, so the rule is unclear: the clicked word, `LastName()`, or `FindDefinition`'s rules.
  - The group is not given for uses whose tip line reads "in the trunk", "unknown" or a layer ≤ N, nor how duplicates of group 1 are removed.
  - The response type name, the fallback values and the "tip has no index yet" field are not given.
  - Two `Location` types and two `References` types exist.
- **Evidence:** `navigation/load.go:27, 59, 147-171`; `navigation/query.go:153-214`; `apitypes/types.go:201`.
- **Suggested change:** Specify each point in S4 items 1 and 2. Use fully qualified type names (`apitypes.Location`, `apitypes.References`).

### IR-26. ADR-0038 cites an ADR-0031 clause that does not exist
- **Reviewers:** codebase-details (confirmed by the synthesizer)
- **Target lines:** 1138-1139
- **Issue:** The plan says ADR-0038 "narrows ADR-0031's 'the commit the question is about'". That phrase is not in ADR-0031. ADR-0031 says only that the whole file is scanned behind any lines quoted from it.
- **Evidence:** The phrase appears at `internal/workspace/gateway/gateway.go:29`, `internal/workspace/assistant/assistant.go:5` and `docs/designs/review-workspace.md:399`, but not in `docs/adr/0031-one-gateway-scanning-at-send.md` (see lines 37-38).
- **Suggested change:** Cite `review-workspace.md:399` and the gateway comment, plus ADR-0031's "whole file is scanned" sentence, which ADR-0038 extends to the excerpt's own commit.

### IR-27. Secondary assistant gaps in S5
- **Reviewers:** codebase-details, implementation-readiness
- **Target lines:** 1110, 1118-1127
- **Issue:**
  - "The system prompt says which layer the reader is on", but the system prompt is a static embedded file (`assistant.go:26-30`). Context for each question goes in `where()` (`assistant.go:170-186`).
  - `Commit func(sha)` and `Index func(sha)` take no `ctx`, but `Store.Commit` needs one (`source/store.go:66`).
  - `gateway.Excerpt` has no `SHA` field (`gateway.go:84-87`).
  - Withheld items are de-duplicated by path alone (`gateway.go:572-597`), so the same path at two commits collapses into one.
  - The JSON schema type of the `layer` argument (integer or "tip") is not given, nor whether the tool schemas change only when `Stack` is set. Changing them always would affect `TestThereAreSixToolsAndEachSaysWhatItTakes`.
- **Suggested change:**
  - Move the layer sentence into `where()`.
  - Add `ctx` to both funcs, and `SHA` to `gateway.Excerpt`.
  - Key withheld items by (sha, path).
  - Specify the `layer` schema and when the schemas change.

### IR-28. "open" means two different things
- **Reviewers:** style
- **Target lines:** 889, 954-955, 982
- **Issue:** Elsewhere, "open" is a layer state. Here it also names the layer the reader opened: `Window(layers, open, max)`, `Load(..., open int, ...)`, `?open=N`. Lines 954-955 use both meanings in one sentence.
- **Suggested change:** Rename the parameter and query to `current` (`Window(layers, current, max)`, `?current=N`). Keep "open" for the state only.

### IR-29. The gutter wording contradicts Goal 3 and design lines 786-787
- **Reviewers:** style
- **Target lines:** 1051-1054
- **Issue:** "'in the trunk' left unmarked" reads as a blank gutter cell, which line 786-787 rules out. "Plain" and "marked" are never defined, so the implementer has to invent the visual rules.
- **Suggested change:** Give one row per kind, with its text and treatment. For example: current layer "#N", no highlight; another layer "#N", highlighted; already merged "already merged (#N)"; trunk "trunk", muted; unknown "?" with the reason on hover. Add: "No gutter cell is empty once labels arrive."

### IR-30. `MergedBase` clashes with the defined term "trunk merge base"
- **Reviewers:** style
- **Target lines:** 891, 1045
- **Issue:** Lines 38-39 forbid "base" used alone. `MergedBase` reads as "merge base", which means something else. The kind actually means "already merged (#N)".
- **Suggested change:** Rename it to `AlreadyMerged`, and use the wire values `"layer" | "already_merged" | "trunk" | "unknown"` in `LabelRun.Kind`.

---

## Nits

### IR-31. The per-stage gate skips the web tests, and the build order is wrong
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 834, 1176
- **Issue:** `make check` does not run `web-test` (Makefile:29, 48-50), but S2-S6 change the web application. Also, `make build web` builds the Go binary before the assets it embeds (Makefile:54-60).
- **Suggested change:** Make the gate `make check web-test`, and the build `make web build`.

### IR-32. Test files marked Modify do not exist
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 880, 1048, 1091, 1129
- **Issue:** `web/src` has no tests for CodePane, References, CodeView, conversation or AssistantPanel. S5 item 3 lists no handler test file. The contents of `stackmap/stackmap.go` are not described.
- **Suggested change:** Mark these files Create. List the handler test file, and describe what goes in `stackmap.go`.

### IR-33. Some pseudo-Go is not valid Go
- **Reviewers:** style, codebase-details
- **Target lines:** 853-855, 892-894, 921, 923, 1076, 1118-1119
- **Issue:**
  - `MergedAt *time` should be `*time.Time`.
  - `StacksEnabled(c) (bool, reason string)` mixes named and unnamed results.
  - `func(path)` and `func(sha)` have no parameter types.
  - `Base Ref (ref only)` is ambiguous.
  - No JSON or YAML tags are given (`merged_at`, `pull_requests`, `maxLayers`).
- **Suggested change:** Write `*time.Time`, `(enabled bool, reason string)`, `func(path string) bool`, `func(sha string)`, and `Base Ref` (only `Ref` is set). Add the tags.

### IR-34. `per_page=1` does not mean "no patches"
- **Reviewers:** style
- **Target lines:** 866
- **Issue:** `per_page=1` caps the response at one file, not zero (see the comment at `stream.go:128-129`).
- **Suggested change:** "...so at most one file and its patch are sent."

### IR-35. "Pull request" and "stage" name the same unit, and the dependency line repeats the diagram
- **Reviewers:** style
- **Target lines:** 833-836, 844
- **Issue:** The plan calls the six units pull requests in one place and stages in another. Line 844 restates the dependency diagram above it.
- **Suggested change:** "Six stages, S1 to S6, each one pull request." Delete line 844.

### IR-36. S1 adds a package to the architecture table that only exists from S2
- **Reviewers:** codebase-details
- **Target lines:** 944-946
- **Issue:** S1 adds `internal/workspace/stacks` to the table, but S2 creates the package. The table also uses short names (`docs/architecture.md:149-162`).
- **Suggested change:** Move the row to S2, and use the table's short-name style.

### IR-37. The ADR "Implemented by" field is not given
- **Reviewers:** codebase-details
- **Target lines:** 936, 1058, 1100, 1137
- **Issue:** `tools/checkadrs` requires the field (`main.go:138-146`), but the plan does not give its value.
- **Suggested change:** State the value to use for each new ADR.

### IR-38. The test for the "standard library only" rule is not stated
- **Reviewers:** codebase-details
- **Target lines:** 915
- **Issue:** The plan does not say how the rules test decides that an import is standard library.
- **Suggested change:** State the rule, for example "no dot in the first path element".

### IR-39. Unhandled small cases
- **Reviewers:** implementation-readiness, codebase-details
- **Target lines:** 891-898, 921
- **Issue:** The plan does not cover the "copied" file status, or what a bare `stacks:` key means. A bare key decodes to a nil pointer, which silently means "off".
- **Suggested change:** State the behaviour for both.

### IR-40. "Usable at 390 points" cannot be tested
- **Reviewers:** style
- **Target lines:** 1021
- **Suggested change:** "At 390 points wide, the strip shows each layer's number and state without horizontal page scrolling; checked in `make web-e2e`."

### IR-41. The pass mark has no denominator, and the blame range is undefined
- **Reviewers:** style
- **Target lines:** 1067-1068, 1168
- **Issue:** "≤ 2% unknown" does not say 2% of what. The `git blame` range behind "limited to the stack's commits" is not given.
- **Suggested change:** "Unknown lines ≤ 2% of all labelled lines, per stack." Use `git blame <trunk merge base>..<layer head>`, with boundary (`^`) lines counted as "in the trunk".

### IR-42. Wording cleanup
- **Reviewers:** style
- **Target lines:** 887, 897-898, 906-908, 930-932, 990, 1085-1089, 1146-1148, 1159
- **Issue and suggested change:**
  - 887: "the stack number and the ordered (layer number, state, head) list"; "the commit that layer i is measured from".
  - 897-898: name the table "What stays unknown, never guessed".
  - 906-908: tie stacks to their cases: "merged and cascaded (stack 13), merged and left behind (stack 16)".
  - 930-932: "Compare responses for any pair of SHAs, with status, `ahead_by`, `behind_by` and the merge base".
  - 990: "fixture stacks 3, 13 and 16".
  - 1085-1089: repair the code span split across lines (`AtLayer` / `References`), and define "the fallback label".
  - 1146-1148: rename the `base` parameter to `trunkMergeBase`, and define "kept text" and "marks".
  - 1159: replace "today's diff" with "the existing `DiffView`, between the trunk merge base and the tip".
