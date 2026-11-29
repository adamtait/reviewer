# Intermediate Zoom Out Review Report (Round 2)

**Target:** `docs/designs/pr-stacks.md` (lines 1-1535)
**Stage:** 8, Intermediate Zoom Out Review of round-2 findings
**Reports audited:** `round-2/zoom_out_report.md` (ZO-), `round-2/comprehension_report.md` (CO-), `round-2/critic_report.md` (CR-)

## Reviewer Status

| Reviewer | Status |
| --- | --- |
| `egm-zoom-out` | completed |

The synthesizer spot-checked three of the reviewer's code claims. All three hold:
- `catalog/pulls.go:79` calls `gh.Compare(ctx, repo, pr.Base.SHA, pr.Head.SHA)`.
- The comment at `ghclient/client.go:60-62` says that within a stack, `Base` is the branch of the pull request below.
- `assistant/assistant.go:140-143` already refuses a selection whose file is not a text file of the commit.

## Verdict: READY AFTER TARGETED FIXES

The five shape decisions still hold:
- one page per layer;
- a browser snapshot that the service checks;
- labels composed in the service from Compares cached by commit pair;
- references through the tip's index;
- a commit on every excerpt.

None of this round's findings needs a different shape. Each cluster closes with one of these:
- a one-line source change;
- a table row;
- one wire field;
- a scope cut that removes code;
- wording.

**The one Blocker is CR-01**, the same defect as ZO-01 and CO-01. `pull_view` measures from a stale `base.sha`. The fix is to change which ref `catalog.View` passes to the Compare it already makes, for stacked pull requests only, and to add a fixture.

Several suggested fixes would add structure the design does not need:
- prefix identities;
- git-tree reads;
- partial-snapshot caching with expiry;
- a separate pre-S1 change for fail-closed;
- reference checks against patch `+` lines.

They should be rejected or narrowed. Once they are, this round's net effect is to remove scope, not add it: S6 and the combined view, `?current=`, and `TrunkTip` on the wire all go.

## Root-cause clusters

| # | Root cause | Finding IDs |
| --- | --- | --- |
| C1 | The layer base commit has two sources. `pull_view` uses `base.sha` (`catalog/pulls.go:79`) and the snapshot uses the comparison point. The page check (lines 418-424) reads the difference between them as "GitHub moved". | ZO-01, CO-01, CR-01, IZ-03 |
| C2 | The comparison point is inferred from layer order ("head of the open layer below") instead of read from GitHub's `base.ref`. | CR-08, CO-11, IZ-01 |
| C3 | Merged-layer handling is written as table rows, not as an ordered procedure. | CR-04, CO-02, CO-10, CR-15, CR-06, CO-09 |
| C4 | "Unknown" cannot be expressed for lines no patch covers, and the rules for how far it spreads are contested. | CR-07, CO-03, ZO-05, ZO-10 |
| C5 | One failed layer takes down the whole stack snapshot. | ZO-04, CR-10 |
| C6 | Pages of merged and closed layers are not specified. | CR-09, CO-04, IZ-04 |
| C7 | The trunk is addressed by branch name in a cache keyed by commit pair. | CO-05, CR-16, IZ-06, IZ-07 |
| C8 | Fail-closed: its scope, its mechanism and when it ships. | ZO-03, ZO-08, CR-02, IZ-05 |
| C9 | Whether identity covers the whole stack or each layer, and what pauses cost. | ZO-02 |
| C10 | Conditional or speculative scope is built before there is evidence for it. | ZO-06, ZO-07, CO-06, CR-14, CR-19, CR-23 |
| C11 | The correctness and trust of reference group 2. | CR-11, CO-12, ZO-09 |
| C12 | The small-call bound and the cache under concurrent requests. | ZO-12, CO-13, CR-17 |
| C13 | Fallbacks, experiments and fixtures are kept inconsistently. | CR-03, CR-13, IZ-02 |
| C14 | The cost formula is restated in several places and the copies have drifted. | CR-05, CO-07, CR-18, CR-20 (CUJ 4 part) |
| C15 | Decision records and the traceability of alternatives. | CR-12, CR-21, CR-22 |
| C16 | Wording, terms, claims and small spec details. | CO-08, CO-14, CO-15, CR-20 (tool part), CR-24, CR-25, CR-26, CR-27, ZO-11, ZO-13, ZO-14, ZO-15 |

## Disagreements and recommended resolutions

### (a) Removing the `base.sha` dependency from `pull_view` (C1)

**The positions:**
- ZO-01 option (a): for a stacked pull request, take the merge base from Compare(`base.ref`...head).
- ZO-01 option (b) and CR-01 option (a): check only the heads, and redraw from the snapshot's layer base when only the base differs.
- CR-01 option (b): measure every pull request against the head of its base branch, and record a Goal 8 exception.
- CO-01: asks only that the design pick one.
- Round 1 pulled both ways. A1 said stacked pages should take only the title and body from `pull_view`. B3 said to draw from `pull_view` immediately and check only the head.

**Recommendation:** when stack support is on and GitHub returned a `stack`, `catalog.View` calls Compare(`pr.Base.Ref`...`pr.Head.SHA`) instead of Compare(`pr.Base.SHA`...).
- Keep the page check on both the head and the layer base.
- Add a fixture where `base.sha` lags to Goal 2's row (line 1518).
- Edit line 1241 ("`catalog.View` is unchanged") and line 418.

**Why:**
- **It matches GitHub's own diff.** Sandbox §8 shows that GitHub's diff starts at the merge base of the current head of the branch below and the layer head. Within a stack, `base.ref` is that branch (`client.go:60-62`). For the bottom layer and for left-behind layers, `base.ref` is the trunk.
- **A mismatch then means something.** The two sources agree by construction, so a remaining mismatch really means GitHub moved.
- **It restores the recorded design.** review-workspace.md:317 and :262 say the merge base comes from the compare call.
- **It costs nothing.** No new calls are needed, and the page still draws immediately.
- **The redraw option breaks the memory bound.** It draws a wrong diff first and then loads a third archive, against the two-archive limit in the Memory table (line 619). It also leaves the page wrong whenever the snapshot fails.
- **Changing every pull request is the wrong scope.** It breaks Goal 8's first clause and gives stacks nothing in return.

### (b) Fail-closed scope (C8)

**The positions:**
- The design: fail closed on every excerpt, in S5.
- ZO-03: the same rule, but as its own change before S1, with its own ADR.
- CR-02: only segments that name a path; a selection with an unreadable file refuses the question; a Goal 8 exception; a Risks row.
- ZO-08: bind the file reader to the commit handles the question already holds.

**Recommendation:**
- Withhold a segment that names a path when its whole file cannot be read at the segment's commit.
- Bind the reader to the commit handles the question already obtained: the layer's commit, and the commit `StackSubject.Tip` returns. Do not re-resolve commits by hash through the cache.
- Keep the change in S5 with ADR-0038.
- Reject the separate pre-S1 change.

**Why:**
- **Today's code does not leak.** Every tool segment that carries a path gets its text from `Commit.Text` of the commit it holds (`assistant/tools.go:104-116`, `:153-155`, `:196-197`, `:264-265`, `:304-305`). The gateway's reader is that same commit (`assistant.go:126`).
- **So ZO-03's premise is wrong.** The risk appears only once the design adds a reader that looks files up by SHA (`Call.File func(sha, path)`, line 1437).
- **Selections already refuse** (`assistant.go:140-143`). The design should say so instead of adding a rule.
- **CR-02's path definition is needed.** Without it, a literal reading also withholds the description, list and lookup segments (`gateway.go:363-367`).
- **Goal 8 needs one named case.** For unstacked questions, the only change anyone can observe is that a reference row pointing to a non-text path is withheld.
- **The eviction Risks row is moot** once the reader is bound to handles.

### (c) Per-layer versus whole-stack identity (C9)

**The positions:**
- ZO-02: a chain of prefix identities, a guard that compares per route, a third UI state, and a reload prefetch on 409.
- The design (Decision 3; lines 466-471) and round-1 B3: keep one identity, and measure `stack_changed` first.

**Recommendation:** keep the single whole-stack identity in this version.
- Reject the prefix chain and the prefetch.
- Adopt only a numeric trigger for building the non-pausing mode. For example: "build it if more than X% of stack page sessions see `stack_changed` within 10 minutes of opening".

**Why:**
- **Waiting leads to no dead end.** The browser treats the identity as opaque: it only echoes it in `X-Workspace-Stack` (line 440) and works out which layers moved from the 409's list (lines 447-449). A later switch to prefixes changes only the service.
- **Reloads are already cheap.** A reload re-fetches only the commit pairs that changed (line 410).
- **The prefetch costs rate limit for nothing certain.** It spends the user's quota on reloads the reader may never make.

### (d) Truncated layers (C4)

**The positions:** ZO-05 wants git-tree reads to recover exact labels. CO-03 and CR-07 want to keep "unknown" but make it expressible.

**Recommendation:** adopt CR-07 and CO-03 together:
- an optional default label per file, in the composer state and on the wire;
- a layer-level default for files the Compare does not list;
- runs override the default.

Move ZO-05 to Future Improvements, triggered by E8 and by Goal 3's measured share of unknown lines.

**Why:** lines 488-490 and 513 label uncovered lines "trunk". That makes files past 300, and files marked unknown by the out-of-date rule, read "trunk", which is a wrong label under Goal 3.

### (e) A failed Compare (C5)

**The positions:**
- The design: never return a partial snapshot (lines 385-386).
- ZO-04: return a partial snapshot, remember the failure with an expiry, add a partial flag.
- CR-10: retry once, and mark that layer and the layers above it unknown.

**Recommendation:** CR-10's form, reusing the truncated-layer rule (line 507).
- Retry once.
- If the second try fails for any reason other than a rate limit, mark that layer "unknown: GitHub could not compare #N". Labels from that layer upward follow the 300-file rule.
- Do not `Add` that snapshot to the cache.
- Do not remember the failure, give it an expiry, or put a partial flag on the wire.

### (f) The combined view (C10)

**The positions:**
- ZO-06: defer Goal 6 and S6.
- CR-14 and CO-06: give the gate a number.
- CR-23: add a CUJ.
- CR-19: state the symlink and submodule limits.

**Recommendation:** accept ZO-06 and move Goal 6 and S6 to Future Improvements.

**Why:**
- **The gate at line 607 cannot fail.** Once stacks are on, every stacked page is a stack page.
- **Line 609 misreads the evidence.** Sandbox §5 shows lost patches, not lost files.
- **S6 touches shared code.** It changes `source/archive.go`, which serves every commit.

Deferring makes CR-19, CR-23 and the S6 half of CR-14 and CO-06 moot. It also removes `?layer=combined` (line 511). Keep `Labels.Tip()`, because reference group 2 uses tip labels.

### (g) The merged-and-cascaded row (C3)

**The positions:** CO-02 says this case needs one Compare. CR-04 says it needs an ordered procedure with two Compares.

**Recommendation:** CR-04. Telling a cascaded layer from a left-behind one takes both ancestry checks. Check in this order:
1. Is the layer in the trunk? (1 call)
2. Otherwise, is it left behind? (3 calls)
3. Otherwise, it was merged and cascaded, and its lines read "trunk". (2 calls)

Treat `behind` as out of date, which settles CO-10 and CR-15. Then state the cost formula once (CR-05, CO-07).

### (h) An out-of-date layer's own lines (C4)

**The positions:** ZO-10 says to apply the layer's patch after marking the file unknown. The design says to keep those lines unknown (line 502, CUJ 6).

**Recommendation:** keep the design and reject ZO-10.

**Why:** in sandbox §8, #26's patch adds all of `e1.ts`, but those lines came from #25's replaced commit a59f31a. ZO-10 would label them "#26", which is exactly the wrong label CUJ 6 forbids. E4 as specified would not catch this error (see IZ-02).

### (i) Composition under the GitHub-call bound (C12)

**The positions:** round-1 B1 put composition under the bound on small calls (line 517). ZO-12 and CO-13 want it taken out.

**Recommendation:**
- Composition does not hold a GitHub-call slot.
- Add a single-flight per (repository, stack, identity) around `Load` and `Labels` in `stacks`. This bounds concurrent compositions and removes the duplicate fetches.
- Keep guard stack reads outside the bound of eight (CR-17).

### (j) How a question names its stack

**The positions:** ZO-11 says to use the header. Round-1 A3 says to use a body field.

**Recommendation:** keep the body field and add one clause explaining why: a question is a POST whose body already carries its subject.

### (k) The tip archive for the reference text check (C11)

**The positions:** ZO-09 says to verify against the patch `+` lines. The design keeps the tip archive.

**Recommendation:** keep the design.

**Why:**
- **ZO-09 weakens the defence.** The check against a forged index would then depend on the composer being correct.
- **It adds state.** Each run would have to record where its lines came from.
- **It saves nothing.** S5 still needs the third archive for its own tip reads.

### (l) Pages of merged and closed layers (C6)

**The positions:** CO-04 says to accept any layer as `?current=`. CR-09 says to show today's page plus the strip, with no labels and no check.

**Recommendation:** CR-09, and drop `?current=` entirely (IZ-04).

### (m) A closed middle layer (C2)

**The positions:** CR-08 says to run an experiment and label lines unknown until it has run. CO-11 says to state the rule.

**Recommendation:** run no experiment. Read each layer's `base.ref` from the stack read (IZ-01). If it names a layer that was closed without merging, mark that layer and the layers above it "unknown: a layer below was closed without merging".

## Fixes to reject or narrow

| ID | Action | Reason or narrowed form |
| --- | --- | --- |
| ZO-02 | Reject, except the trigger | Keep only a numeric trigger for the non-pausing mode. |
| ZO-03 | Reject | Its premise is contradicted by the code. Fail-closed stays in S5. |
| ZO-04 | Narrow | Use CR-10's form. Do not cache the snapshot. No machinery for remembering failures or expiring them. |
| ZO-05 | Reject for this version | Move to Future Improvements, triggered by E8 and Goal 3. |
| ZO-06 | Accept | Defer Goal 6 and S6. |
| ZO-07 | Accept | Run E5 first. Ship exact lookup plus the labelled text fallback. |
| ZO-08 | Accept | Cut its sizing note to one sentence in the operating guide. |
| ZO-09 | Reject | See (k). |
| ZO-10 | Reject | It produces wrong labels. See (h). |
| ZO-11 | Narrow | Add a one-clause reason only. |
| ZO-12 | Narrow | A single-flight per identity, with composition outside the GitHub bound. |
| ZO-14 | Narrow | Move lines 488-495 to S1 item 5. Remove the duplicate identity text at lines 393-395, since S1 (lines 1104-1106) already has it. |
| CR-01 | Narrow | Reject option (a), the redraw. Limit option (b) to stacked pull requests with stacks on, so no Goal 8 exception is needed. |
| CR-02 | Narrow | Keep the path definition. Drop the selection rule (already true) and the eviction Risks row (moot once the reader is bound). Limit the Goal 8 exception to reference rows that point to non-text paths. |
| CR-06 | Narrow | Word left-behind lines as "already merged (#M or below)" unless #M is the bottom layer, and add a three-layer fixture. Do not compose each merged layer separately. |
| CR-08 | Narrow | Replace the experiment with detection from `base.ref` (IZ-01). |
| CR-12 | Narrow | Give each rejected alternative a one-clause trade-off. Record the decisions made after the brief once, in the brief's "Decisions made" section. |
| CR-14, CO-06 | Narrow | With ZO-06 adopted, only define "review time" from the logged `pull_view` timestamps, or drop that measure. |
| CR-19, CR-23 | Moot | Both fall away under ZO-06. |
| CR-21 | Narrow | Rename the section and add one "Limits" row that points to the Non-Goals and NFRs. |
| CO-02 | Reject | Its one-Compare claim is wrong. Use CR-04 instead. |
| CO-04 | Narrow | Remove `current` instead of widening it (IZ-04). |
| CO-15 | Narrow | Link to sandbox §1 and the operating guide instead of defining the terms in place. |

## Real gaps versus wording only

### Real gaps

These affect behaviour, correctness or safety, or leave a decision unmade:
- ZO-01, CO-01, CR-01
- CR-04, CO-02, CO-10, CR-15, CR-06
- CR-07, CO-03
- CR-08, CO-11
- CR-09, CO-04
- CO-05, CR-16
- ZO-04, CR-10
- CR-02 and ZO-08 (the mechanism)
- CR-11, CO-12
- ZO-12, CO-13, CR-17
- CR-13
- CR-03
- ZO-06, CO-06, CR-14
- CR-20 (tool part)
- CR-19 (moot under ZO-06)

### Trade-off or scope proposals, not gaps

- ZO-02
- ZO-03
- ZO-05
- ZO-07
- ZO-09
- ZO-10 (incorrect)

### Wording, clarity or traceability only

- CO-07, CR-05, CR-18, CR-20 (CUJ 4 part)
- CO-08, CR-24, CO-09, CO-14, CO-15
- CR-12, CR-21, CR-22, CR-23
- CR-25, CR-26, CR-27
- ZO-11, ZO-13, ZO-14, ZO-15

### Corrections to the round-1 status

- **B4 regressed in substance.** S6 is labelled "conditional", but its condition cannot fail.
- **B5's per-state oracle is still open** (IZ-02).
- **A1's "pull_view title and body only" was dropped** in favour of B3. That is where C1 came from.

## New findings

### IZ-01. The stack type drops each layer's `base`, so the comparison point is guessed. Severity: Major

- **Lines:** 49, 363-367, 378, 393-395, 1068-1071, 1104-1106.
- **Issue:** the comparison point is inferred as "the head of the open layer below". The inference fails for a closed middle layer, a retarget, or a reorder. The identity also leaves out each layer's base, so a retarget passes the guard.
- **Evidence:**
  - API notes lines 44-46: `GET /stacks/{n}` returns `base {ref, sha, repo}` for each pull request.
  - `StackPull` (lines 1070-1071) leaves the base out.
  - `ghclient.Ref` already holds the base (`client.go:87-90`).
- **Suggested change:**
  - Add `Base Ref` to `StackPull`.
  - Define the comparison point as the `head.sha` of the layer whose `head.ref` equals this layer's `base.ref`, or the trunk.
  - If `base.ref` names a layer closed without merging, or a branch outside the stack, mark this layer and the layers above it "unknown".
  - Add `base.ref` to each identity line.
  - Ignore `base.sha`.

### IZ-02. E4's oracle grades an out-of-date layer's inherited lines as that layer's. Severity: Major

- **Lines:** 108-111, 239-246, 1372-1374.
- **Issue:** `stacklabelcheck` maps each commit to the layer whose Compare range contains it. An out-of-date layer's range also contains the replaced commit of the layer below. So a "#26" label on `e1.ts` grades as correct, although CUJ 6 requires "unknown". The left-behind state has the same problem. Round-1 B5 is not closed.
- **Evidence:** sandbox §8 shows that #26's Compare (merge base 2ca3013 to head a1e9465) includes a59f31a, #25's old commit.
- **Suggested change:**
  - In files on an out-of-date layer's "moved below" list, at that layer and above, a line passes only as "unknown". The exception is a line blamed to a commit of a layer above the out-of-date one.
  - For left-behind layers, map commits through Compare(trunk merge base...merged head) first.
  - Add both rules at line 1373.

### IZ-03. The recorded fixtures cannot check Goal 2 against GitHub's own diff. Severity: Major

- **Lines:** 101-104, 1130-1132, 1254-1255, 1518.
- **Issue:** the fixtures record only the stack read and the Compares. The check at line 1255 compares two values that both come from the same recording. Nothing records GitHub's own diff, which is why C1 went unnoticed.
- **Suggested change:**
  - Have `record-stack-fixtures.sh` also record `GET /pulls/N` and `/pulls/N/files`.
  - Assert three things for each layer:
    - `pull_view`'s merge base equals the snapshot's layer base;
    - the Compare's file list equals `/pulls/N/files`;
    - at least one layer has a stale `base.sha` (stack 29's bottom layer, #26, has one: sandbox §2).

### IZ-04. `?current=` has no stated use, and it causes a 400 on merged layers. Severity: Nit

- **Lines:** 294, 358, 1222, 1235.
- **Issue:** the snapshot does not depend on which layer is current. Requiring `current` to be an open layer returns 400 on merged layers and on fully merged stacks, which breaks Goal 1.
- **Suggested change:** remove `current` from `stack_view` and from the 400 row. Specify merged and closed layer pages as CR-09 describes.

### IZ-05. The stated reason for failing closed describes today's code wrongly. Severity: Nit

- **Lines:** 574-579.
- **Issue:** the text says today's gateway scans only the excerpt's lines, though a credential could lie just outside them. In fact every segment that carries a path is read from the commit the gateway scans. This wording led ZO-03 and CR-02 to treat the rule as a behaviour change for everyone.
- **Evidence:** `assistant.go:126`; `tools.go:104-116`, `:343-349`.
- **Suggested change:** say three things:
  - The rule protects excerpts read at another commit.
  - The reader is bound to the commit handles the question holds.
  - For unstacked questions, the rule changes only reference rows that point to non-text paths.

### IZ-06. `TrunkTip` on the wire is unused and can change under one identity. Severity: Nit

- **Lines:** 388-389, 1101, 1209.
- **Issue:** the browser never reads `TrunkTip`. The identity leaves out the trunk tip, so two snapshots with the same identity can carry different `TrunkTip` values.
- **Suggested change:**
  - Keep the trunk tip internal, as the cache key for the bottom Compare and the merged-layer Compares.
  - Drop it from `StackView`.
  - State that each rebuild makes one Compare against the trunk (CR-16).

### IZ-07. Compares against branch names that contain '/' are untested. Severity: Nit

- **Lines:** 365-366, 372, and resolution (a).
- **Issue:** `Compare` escapes the whole range with `url.PathEscape` (`ghclient/stream.go:130`), which turns `stacks/trunk` into `stacks%2Ftrunk`. Every sandbox branch name contains '/', and nothing shows that GitHub accepts the encoded form.
- **Suggested change:**
  - Add one S1 test against a branch name that contains '/'.
  - Add one step to the E8 hand check for the same case.
  - If GitHub rejects the encoded form, escape each ref segment separately.

## Severity breakdown

- **Blocker: 1.** The C1 cluster (CR-01, also reported as ZO-01 and CO-01).
- **Major: 3** new findings (IZ-01, IZ-02, IZ-03), plus the existing real gaps listed above.
- **Nit: 4** new findings (IZ-04, IZ-05, IZ-06, IZ-07).
