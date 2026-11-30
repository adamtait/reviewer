# Critic Review Report, Stage 7, Round 2

**Target:** `docs/designs/pr-stacks.md` (lines 1-1024; lines 1025-1535 out of scope)
**Mode:** REVIEW, single pass, no remediation loop
**Standard:** `resources/document_standards/feature-spec-standard.md` (design and structural lenses); none for style

## Reviewer Status

| Reviewer | Persona | Status | Verdict |
| --- | --- | --- | --- |
| `egm-design` | `agents/design_critic.md` | completed | Revise before building (1 Blocker, 10 Major, 9 Nit as raised) |
| `egm-structural` | `agents/structural.md` | completed | Revise (0 Blocker, 5 Major, 12 Nit as raised) |
| `egm-style` | `agents/style.md` | completed | 0 Blocker, 4 Major, grouped Nits as raised |

## Severity Counts (after deduplication)

| Severity | Count |
| --- | --- |
| Blocker | 1 |
| Major | 13 |
| Nit | 14 |

Overall, the document has improved a lot since round 1. All five round-1 Blockers (A1 to A5) are resolved as written. The new Blocker comes from the A1 fix: the snapshot now reads by commit pair, but the page still draws from `base.sha`. That status is summarised at the end.

I checked the Blocker myself against `pr-stacks.md:418-424` and `internal/workspace/catalog/pulls.go:79`. Both reviewers who raised it are correct.

---

## Blocker

### CR-01. The page draws from `base.sha`, so the snapshot check can loop and the drawn diff can differ from GitHub's
- **Reviewers:** design (Blocker), structural (Major)
- **Lines:** 418-424; also 101-104 (Goal 2), 275, 743-748
- **Issue:** The page draws at once from `pull_view`'s merge base. The snapshot uses merge-base(head of the open layer below, layer head). Lines 422-424 read any mismatch between the two as "GitHub moved between the two reads". The page then shows the stack-changed notice and reloads the snapshot.
  - The design itself names a case where the two differ while nothing has moved (line 743): "`base.sha` did not move on a plain push to the layer above".
  - In that case the reload returns the same values. The page either reloads in a loop or keeps showing the notice for as long as `base.sha` lags. Sandbox §2 saw it lag for over an hour.
  - Meanwhile the drawn diff is not GitHub's diff, which breaks Goal 2. Goal 2's check compares only the snapshot's merge base with the fake's, so it cannot catch this.
- **Evidence:** `internal/workspace/catalog/pulls.go:79`: `mergeBase, baseErr = gh.Compare(ctx, repo, pr.Base.SHA, pr.Head.SHA)`. The plan leaves `catalog.View` unchanged (line 1241). Sandbox §2: "#12's `base.sha` stayed at c2e4950 for over an hour."
- **Suggested change:** Pick one of these.
  - (a) On a stacked page with stacks on, redraw from the snapshot's layer base commit when the snapshot arrives. Treat only a head mismatch as "GitHub moved".
  - (b) Have `pull_view` compute its merge base against the base branch's current head instead of `base.sha`, as GitHub's diff does (sandbox §8). Record this as an exception to Goal 8, because it changes unstacked pages too.

  With either choice, extend Goal 2's check to cover what the page draws, using a fixture whose `base.sha` lags.

---

## Major

### CR-02. "Fail closed for every excerpt" conflicts with Goal 8 and would withhold segments that have no file
- **Reviewers:** design, structural, style (all Major)
- **Lines:** 574-579; also 117-122, 133-137 (Goal 8), 266
- **Issue:** Line 579 says withholding "applies to every excerpt, not only stack excerpts". There are three problems.
  - It changes questions on unstacked pull requests. Goal 8 says such a pull request "looks and behaves as it does today", and its check expects every existing test to pass unchanged.
  - "Excerpt" is not defined. Many segments have no path, and `q.file` returns false for an empty path. Read literally, the rule withholds these segments on every question:
    - the pull request description
    - search results and lookup results
    - the changed-file list
  - The design does not say what happens to a selection whose file cannot be read.
- **Evidence:** `gateway.go:363-367` (`if path == "" || q.call.File == nil { return "", false }`). Segments with a name and no path: `assistant/tools.go:144, 159, 276, 373, 385`, and `gateway_test.go:92` (the description segment).
- **Suggested change:**
  - Define an excerpt as a segment or selection that names a file path. Say that segments with no path are scanned as today.
  - Say that a selection whose file cannot be read refuses the question.
  - Add this as an explicit exception in Goal 8, and name any existing tests whose assertions change.
  - Add a Risks row: excerpts may be withheld more often for everyone after an eviction.

### CR-03. The fallback for wrong labels contradicts itself, and the fallback for unknown labels needs an ADR
- **Reviewers:** design, structural, style (all Major)
- **Lines:** 172-174, 176-179, 809-810, 944, 1014-1016 (the last is out of range; cited only as a reference)
- **Issue:**
  - Line 173 says each experiment "has an owning stage and a fallback, so a bad result changes a stage, not the design".
  - Line 177 says a wrong label "is a defect in the composer, with no fallback: S4 to S6 wait until E4 passes".
  - Lines 809-810 and line 944 say file-level labels are the fallback.
  - The fallback for too many unknown labels (whole-file reads compared in the browser) reopens ADR-0030 and "needs an ADR" (lines 823-825). That contradicts "changes a stage, not the design".
- **Suggested change:** Choose one fallback for wrong labels and one for too many unknown labels, and state each the same way in all three places. If the unknown-label fallback needs a new ADR, say so in Open Questions and change line 173 to match.

### CR-04. The merged-layer rows miss the most common merged state: a squash or rebase merge whose cascade succeeded
- **Reviewers:** design
- **Lines:** 372-377; also 129-130, 408-409, 966-968
- **Issue:**
  - The "in the trunk" row needs the merged head to be an ancestor of the trunk's tip. After a squash or rebase merge it never is, because the trunk gets a new commit.
  - After a successful cascade, the layer above has been rebased, so the merged head is not its ancestor either.
  - That state matches neither row. Classifying it takes two Compares, which no row accounts for.
- **Evidence:** Sandbox §2: "Compare 018f960 (#10's recorded head)…c2e4950 (#11 after the cascade) is `diverged` 2/2". The same section says squash-merged heads are their last pre-merge heads. The sandbox ran `gh stack merge --squash`.
- **Suggested change:** Write the rule as an ordered procedure.
  1. If Compare(merged head...trunk) is `ahead` or `identical`, the layer is in the trunk (1 call).
  2. Otherwise, if Compare(merged head...open head) is `ahead` or `identical`, it was left behind (3 calls).
  3. Otherwise it is merged and cascaded, and its lines read "trunk" (2 calls).

  Add the third row to the table. Update the cost figures (CR-05).

### CR-05. The extra-Compare counts disagree in four places
- **Reviewers:** style (Major), structural (Nit), design (part of its finding 2)
- **Lines:** 296 (diagram), 368, 408-409; compare with 129-130, 375-376, 966-968
- **Issue:** The table gives one extra Compare for an out-of-date layer, one for a merged layer in the trunk, and three for a left-behind layer. Goal 7 and line 968 agree with the table. Three other passages do not:
  - Line 368: "one or two more Compares in two of them". There are three such cases, costing one or three.
  - Line 296: "+1 per out-of-date or left-behind layer". A left-behind layer costs three.
  - Line 408: leaves out the one Compare for a merged layer in the trunk. So "51 calls" holds only when no merged layer sits below the bottom open layer.
- **Suggested change:** State the rule once, in Goal 7's wording, and repeat it word for word at lines 296, 368 and 408. Revise all of them together once CR-04 adds the two-call case.

### CR-06. When several merged layers are left behind together, their lines get the wrong layer
- **Reviewers:** design
- **Lines:** 376, 503
- **Issue:** Merging a middle layer merges every layer below it (API notes). Suppose #13 and #14 merge together and #15's cascade fails. The label rule applies Compare(trunk merge base...head of #14) and labels the result "already merged (#14)", so #13's lines read #14. Goal 3 promises that a label is never a wrong layer. The E4 fixture for this case (stack 16) has only two layers, so it cannot catch the error.
- **Suggested change:** Do one of these:
  - Compose each left-behind merged layer from the bottom, checking that the chain holds at each step.
  - Label the whole range "already merged (#13 to #14)".
  - Label it "unknown".

  In every case, add a three-layer left-behind fixture.

### CR-07. The label output cannot say "this whole file is unknown"
- **Reviewers:** design
- **Lines:** 488-490, 502, 507-508, 510-513
- **Issue:** The output treats lines that no run covers as "trunk", and the composer "never needs a file's length". But two rules mark whole files unknown:
  - The out-of-date rule marks whole files unknown at this layer's head and every head above.
  - The 300-file rule marks every line of every file unknown, including files that are not in the Compare.

  Covering a whole file with an "unknown" run needs the file's line count, which patches do not give. An implementation will either emit "trunk", which is a wrong label, or read file lengths, which the design rules out.
- **Suggested change:** Add a default label per file to the composer state and the wire format, for example `default: {label: "unknown", reason}`. Add a default per layer for files that are not listed, for the 300-file case. Say that runs override the default.

### CR-08. "Closed without merging; skipped by comparison points" is assumed, not measured
- **Reviewers:** design
- **Lines:** 378
- **Issue:** No sandbox test closed a middle layer. If GitHub keeps the layer above targeting the closed layer's branch, GitHub's diff starts at the closed layer's head. Skipping to the open layer below would then:
  - label the closed layer's lines as the upper layer's;
  - show a diff that differs from GitHub's (Goal 2);
  - trigger the mismatch loop in CR-01.
- **Suggested change:** Add an experiment that closes a middle layer and records three things: the layer above's base branch, GitHub's diff for that layer, and whether the closed layer stays in `GET /stacks`. Until the experiment runs, label the layer above "unknown: a layer below was closed".

### CR-09. The page of a merged or closed layer is not specified
- **Reviewers:** design
- **Lines:** 95-100, 105-107, 379, 420-431
- **Issue:**
  - Goal 1 allows any layer to be opened, and Goal 3 promises a label on "every line of every layer's own change".
  - Merged and closed layers get no Compare, no layer base commit and no labels.
  - The snapshot check at line 421 has nothing to compare for these layers, so a literal implementation shows "stack changed".
  - "Once they arrive no gutter cell is empty" (line 431) cannot hold on these pages.
- **Suggested change:** State that a merged or closed layer's page is today's page plus the strip, with no labels, no references across the stack and no snapshot check. Change Goal 3 to "every open layer".

### CR-10. One failed Compare out of about 51 removes the whole stack view, and this is not listed as a risk
- **Reviewers:** design
- **Lines:** 385-386; also 634-635
- **Issue:** "If any Compare fails, the snapshot is not built." Suppose GitHub will not produce one layer's diff, for example because of a timeout on a large diff or a body over the client's 32 MiB cap (which shows up as a decode error). The strip and labels then disappear from every layer of the stack, and they stay gone. Stacks written by agents often include generated or codemod layers. Lines 634-635 call Compares "small", but nothing supports that for a 300-file layer sent with patches.
- **Evidence:** `internal/ghclient/client.go:409` (`io.ReadAll(io.LimitReader(resp.Body, 32<<20))`), then `json.Unmarshal` at `:433`.
- **Suggested change:**
  - Retry a failed Compare once.
  - Fail the whole snapshot only when the stack read fails.
  - When a Compare fails, mark that layer "unknown: GitHub could not compare" with status unknown, and label every layer above it unknown.
  - Add a row to the Risks table.

### CR-11. References across the stack mishandle SCIP local symbols
- **Reviewers:** design
- **Lines:** 533-540
- **Issue:** The design relies on SCIP keying a global symbol without a path. Local symbols, however, are keyed by (path, "local N"), and the numbers are assigned per document in each index run. If a layer above adds locals to the same file, "local N" at the tip can be a different variable. The check that the text matches the clicked word does not catch common reused names such as `err`, `i` or `ctx`. The page would then list false uses as index results.
- **Evidence:** `internal/workspace/navigation/load.go:166-171`.
- **Suggested change:** Skip group 2 for local symbols. Alternatively, use a whole-word text search, limited to the same file at the tip and labelled as a text search.

### CR-12. Author decisions made while drafting have no linked record, and several rejections give no trade-off
- **Reviewers:** structural, design (both Major)
- **Lines:** 272-281 ("Decided by"), 682-686, 736, 754, 763, 771, 797, 826, 842, 856, 866, 881, 889, 903-904, 919, 926
- **Issue:** The standard says rejection reasons "must state concrete technical or scope trade-offs and must not attribute a rejection to a maintainer without linking their issue, discussion, or PR."
  - **Unlinked attributions:**
    - The brief's "Decisions made" section is cited as the source. But the brief still lists Decision 3 (how stack changes are handled), Decision 8 (whether the work waits) and the layer base commit as open (brief lines 480-488).
    - The brief records the label method as a default set on the author's behalf, using `/pulls/N/files`. It does not record the author choosing to label in the service.
    - Lines 826 and 856 cite decisions made "while finishing this design's draft". Line 683 cites decisions made "during this design's drafting". Neither can be linked.
    - The brief says the assistant decision "amends ADR-0031", but line 919 now rejects that.
  - **Reasons with no trade-off:**
    - Lines 754, 771, 797, 842, 919 and 926 say only "Rejected by author".
    - Lines 736 and 903-904 name lenses only.
    - Line 881 says only "rejected by its second" zoom-out.
    - Line 889 does not say whether the option was rejected, or why.
- **Suggested change:** Give every Reason a one-clause trade-off; most can be taken from the option's Cons. Record decisions made after the brief somewhere that can be linked (an issue, a PR comment, or an updated "Decisions made" section) and link each one. Otherwise, attribute the rejection to the design and state the trade-off.

### CR-13. No named fixture for the plain "out of date" state, and stack 29's row is wrong
- **Reviewers:** structural
- **Lines:** 98-100, 108-111, 993-1001
- **Issue:**
  - Goals 1 and 3 list "out of date" as a fixture state separate from "amended below", but the fixture table has no stack in that state.
  - Stack 13 is described as "the rest cascaded", which is an up-to-date state. Round-1 B5 asked for "stack 13 in its §2 state", but that state was transient and the document does not identify it.
  - The table lists stack 29 as "open, up to date". The sandbox records it as "open, all drafts" (sandbox line 12) and never shows that its layers are up to date. Draft state matters for Goal 1's strip.
- **Suggested change:** Name, or plan to build, a stack in the plain out-of-date state: a lower layer pushed and the upper layer not restacked. Correct stack 29's row.

### CR-14. The Goal 9 success measures and the S6 gate cannot be measured as written
- **Reviewers:** style
- **Lines:** 138-142, 607
- **Issue:**
  - The success measures say "review time per stack falls", but no row of the Logs table (lines 670-678) records review time, and the document does not say how to compute it from the fields that are logged.
  - S6 "is built only if the Goal 9 logs show readers use stack pages", but no threshold is given.
- **Suggested change:** Define review time from the logged fields, for example the time from first to last page view per reader per stack identity, taken from the `pull_view` timestamps. Give the S6 gate a number, such as at least N stack page views or questions per week over the first M weeks after S3. If no number is wanted, write "decided by the author from the Goal 9 logs".

---

## Nit

### CR-15. The snapshot table has no `behind` row, and the left-behind Compares have no chain check
- **Reviewers:** structural, design
- **Lines:** 373-376, 484, 503
- **Issue and change:** The Compare status `behind` has no row. Add one; treating it like `diverged`, or as unknown, would do. Line 484 says chaining is "checked from commit hashes", but the left-behind case does not check it. Say that each left-behind Compare's merge base must equal its start commit, or the files read "unknown".

### CR-16. Rebuilding a snapshot always costs at least one call
- **Reviewers:** design
- **Lines:** 393, 450-452, 372, 375-376
- **Issue and change:** The bottom layer's Compare and the merged-layer Compares are made against the trunk. Their commit-pair key needs the trunk's tip, which is in neither the identity nor the stack read. So every rebuild makes at least one call, not only "for Compares that were evicted too". Say so. Also add the trunk's ref name (not its tip) to the identity, so that a stack moved to another trunk counts as changed.

### CR-17. Concurrent Compares hold memory outside `cacheBytes` and can delay the guard
- **Reviewers:** design
- **Lines:** 634-639
- **Issue and change:** Up to 8 concurrent Compare bodies of up to 32 MiB each are held outside `cacheBytes`. The operating guide's sizing rule depends on `maxLoads=2` (`source/cache.go:41-47`). The guard's stack reads share the same 8 slots, so another reader's 50-layer snapshot can delay them and stretch CUJ 4's "about 75 seconds". State both effects and their bounds.

### CR-18. "The start-up check makes sure one view fits" overstates what is checked
- **Reviewers:** design, style
- **Lines:** 331-338, 625
- **Issue and change:** In the example, 3 x 256 MiB + 2 x 128 MiB = 1 GiB, which meets the minimum exactly. The snapshots, Compares and labels then push one view over the limit. Change line 625 to "the archives and indexes of one view fit". At line 337, add "with no headroom, against the operating guide's advice" so that commenting out the block makes sense.

### CR-19. The combined view's file list can drop changes without notice, and it narrows an unquoted clause
- **Reviewers:** design
- **Lines:** 609-613
- **Issue and change:**
  - The archive reader keeps symlinks only as `KindOther` with no content (`source/archive.go:122-154`), and submodules and `export-ignore` paths are not in the tarball. Changes to them silently drop out of the combined view. That is the same kind of loss the design gives as its reason for rejecting GitHub's combined compare, and Goal 6's `git diff` check would fail on such repositories.
  - The change also departs from `review-workspace.md:349` ("The list of changed files comes from GitHub"), which no new ADR quotes.
  - **Change:** State the limit, and add the clause to the list of clauses Decision 8's ADRs narrow.

### CR-20. Small gaps in what CUJ 4 and the assistant tools say
- **Reviewers:** design
- **Lines:** 228, 592
- **Issue and change:**
  - CUJ 4, line 228: a reload re-reads more than "the layers that moved", because a moved layer also changes the Compare of the layer above it. Use line 410's wording.
  - Line 592: the `"tip"` argument to `list_changed_files` is not defined. Say whether it lists the combined diff or the top layer's own change.

### CR-21. The Risks section has the wrong name and leaves things out
- **Reviewers:** structural
- **Lines:** 939-949
- **Issue and change:** The standard calls this section "Risks & Limits", and the house template calls it "Risks and Limits". The table has no security rows and no limits. The limits (`maxLayers`, the 300-file Compare, three archives per view, and no support for GitHub Enterprise Server or stacks not native to GitHub) appear only in Non-Goals and the NFRs. Rename the section, and add rows that point to Security and privacy and to those limits. CR-02 and CR-10 also propose Risks rows.

### CR-22. Some alternatives are filed under the wrong decision, and one is missing
- **Reviewers:** structural
- **Lines:** 773-778, 883
- **Issue and change:**
  - "Up to date from `base.sha` equality" (lines 773-778) is about Decision 2, not Decision 3. Move it.
  - "Decision 7 and memory" (line 883) groups two items that are not in the decision table at lines 272-281, and its heading breaks the "Decision N: topic" pattern. Add them to the table or rename the heading.
  - The brief's touch-count split (brief line 416) is not recorded. Add it with its reason for rejection.

### CR-23. Goal 6 has no user journey
- **Reviewers:** structural
- **Lines:** 123-127, 192-266
- **Issue and change:** Goal 6 (the combined view) is the only feature goal with no CUJ. Add a short one, or say it is left out because S6 is conditional.

### CR-24. Two defined terms are inaccurate or ambiguous
- **Reviewers:** structural
- **Lines:** 52-53, 95-97
- **Issue and change:**
  - "Left behind" (line 53) says "the trunk the layer above was rebased onto". In sandbox §6 the layer was only retargeted, with no force-push; CUJ 5 describes this correctly. Fix the definition.
  - The bottom open layer is "always up to date" (line 52) yet can also "need a rebase", while Goal 1 offers "up to date or needs a rebase" as if only one could apply. Say that both states can apply to the same layer.

### CR-25. Claim calibration (grouped)
- **Reviewers:** style; design (line 88)
- Line 40, "at least five meanings": list them, or write "several meanings".
- Line 87, "writes most changes with coding agents": attribute it to the author or drop "most". Line 88's 50-layer sizing still rests only on "The author has seen" (round-1 B4).
- Line 507, "300 files (GitHub's limit)" and "up to 3,000 files": neither figure appears in the briefs, and E8 is still open. Give the source, or write "the limit E8 measures".
- Lines 703 and 911, "rejected / deferred by every lens": name the rounds or lenses.
- Line 718, "after about 15 minutes": cite `docs/workspace.md:630`.
- Line 794, "several megabytes": give a figure or a bound (still open from round-1 N1).
- Line 943, "tiresome": write "Pauses on every push interrupt the review of a stack pushed often".

### CR-26. Clarity (grouped)
- **Reviewers:** style; structural and design where noted
- Line 46: say what "3 of 7" is used for, for example "shown in the strip; not used to identify the layer".
- Line 64: E9 was dropped in round 1, so write "E4 to E8 and E10", not "E4 to E10" (all three reviewers).
- Line 188: "Fallback below" should point to its place, the 300-file row at line 507 (style, structural).
- Line 361: "(API notes)" is used before it is defined at line 1004. Link it at first use (style, structural; open from round 1).
- Line 424: "The code view does the same with the head it reads" should say what the head is compared against and what happens on a mismatch.
- Line 428: "390 points" should be "390 CSS pixels", and the line should say how this is checked (open from round 1).
- Lines 549-550: rewrite as "that layer was built on an older version of a layer below, so uses found at the tip may not reflect the current code below it".
- Lines 568-570: say which clause each half of the ADR-0038 sentence narrows (ADR-0031 or `review-workspace.md`).

### CR-27. Wording, links and format (grouped)
- **Reviewers:** style, structural, design
- Line 126: the "Never GitHub's combined compare, which..." fragment should be a full sentence.
- Line 280: "Default the author asked to be set" should be "Author (default)".
- Line 523: "decision 8" should be "Decision 8".
- Line 538: "keeps only if" should be "is kept only if".
- Line 770: "each reload lost" should be "would lose".
- Line 966: "one Compare per layer" should be "per open layer".
- Lens names: lines 747, 789, 849, 873, 889 and 895 use "readiness" and "critic", but the list at lines 62-64 defines "implementation readiness" and no critic. Make them agree.
- Links:
  - Pull request #43 is not linked (lines 29, 1007).
  - The link to the brief's "Decisions made" at line 684 has no anchor. Use `#decisions-made`.
- Line wrap: lines 130, 571, 576 and 968 run past the file's wrap width. Re-wrap them (all three reviewers; open from round 1).
- Diagram, lines 295-296, 301 and 310-311:
  - Labels run into the next column, and "(cached by commit pair)" sits in the GitHub column.
  - The question arrow breaks across two lines.
  - The labels request leaves out `?layer=`.
  - Keep each label in its own column and each arrow on one line.

---

## Previous-round findings: status

| Round-1 ID | Status | Notes |
| --- | --- | --- |
| A1 | Resolved | Inputs come from the Compare, keyed by commit pair. The page's `base.sha` path is a new gap (CR-01) |
| A2 | Partly open | Text fixed for out-of-date, no-patch, rename and merge-commit cases. Squash cascades, several merged layers, closed layers, the unknown default and merged-layer pages are open (CR-04, CR-06 to CR-09). The fixture is missing (CR-13) |
| A3 | Resolved | Lines 444-452, 582-587 |
| A4 | Resolved, scope too broad | CR-02 |
| A5 | Resolved | Lines 28-30. `ghclient.PullRequest.Stack` exists on this branch |
| B1 | Resolved | |
| B2 | Resolved | |
| B3 | Mostly resolved | Cost wording is inconsistent (CR-05) |
| B4 | Mostly resolved | The 50-layer figure rests only on the author's report (CR-25) |
| B5 | Partly open | The Goal 8 claim of unchanged assertions conflicts with CR-02. The out-of-date fixture is missing (CR-13) |
| B6 | Not assessed | Mostly in the implementation plan, outside this range |
| B7 | Resolved, one clause missing | CR-19 |
| B8 | Partly open | Unlinked attributions and reasons with no trade-off (CR-12). The touch-count split is missing (CR-22) |
| N1 | Partly open | E9, line wrap, "390 points", "(API notes)", "several megabytes", diagram, lens names (CR-25 to CR-27) |
