# Critic Review Report (Stage 7)

**Target:** `docs/designs/pr-stacks.md` (lines 1-830, the feature spec only; the implementation plan at lines 831-1185 was not reviewed)

**Mode:** REVIEW, one pass, no remediation loop.

## Reviewer Status

| Reviewer | Persona | Standard | Status | Raw findings |
| --- | --- | --- | --- | --- |
| `design` | `agents/design_critic.md` | `feature-spec-standard.md` | completed | 1 Blocker, 12 Major, 5 Nit |
| `structural` | `agents/structural.md` | `feature-spec-standard.md` | completed | 0 Blocker, 8 Major, 7 Nit |
| `style` | `agents/style.md` | none | completed | 0 Blocker, 7 Major, 15 Nit |

After merging duplicates, the report has 44 findings: **1 Blocker, 21 Major, 22 Nit**.

Where reviewers gave the same issue different severities, this report uses the higher one and notes the split. Line numbers refer to the target file.

Two of the Blocker's claims were checked against the target before it was kept. Lines 412-417 apply each layer's patch in order from the trunk merge base. Line 401 says a layer left behind is labelled "already merged (#N)".

---

## Blocker

### CR-01. Label composition assumes each layer's patch starts at the head of the layer below; nothing checks this, and CUJ 5 breaks it

- **Reviewer(s):** design
- **Severity:** Blocker
- **Lines:** 94-99 (Goal 3), 210-217 (CUJ 5), 324-332, 362-363, 399-403, 412-417, 421-430
- **Issue:** Line 414 applies "each layer's patch ... in order", starting from the trunk merge base. That is only correct when a layer's layer base commit equals the head of the layer below. The design has four gaps here:
  - **Left behind by a failed rebase (CUJ 5).** #15 was moved onto the trunk without a rebase, so GitHub's file list for #15 also contains #14's `config.ts`. The composer applies #14's patch and then #15's, which adds `config.ts` a second time. The result is "unknown" or "#15". It is never the "already merged (#14)" that CUJ 5 promises.
  - **No rule marks a layer "needs a rebase".** Under the rule at 325-327, the Compare from #14's recorded head to #15's head is `ahead` with nothing behind, so #15 comes out "up to date".
  - **Out-of-date layers.** The unknown case at line 425 needs the files that changed between the layer's base and the lower layer's current head. No call in the snapshot (322-333) or in the cost lines (346-347, 437) fetches that list.
  - **The fit check is weak.** The fit check at 415-417 has only labels to check against, not line text. Because trunk lines form long unbroken runs, a patch built on the wrong base usually still fits by line number. Line 162 says a wrong label has no fallback.
- **Evidence:**
  - Sandbox results §6, lines 185-186: "GitHub's own file list for #15 then showed `src/config.ts` as well as `src/feature.ts`".
  - Round-2 findings, M2.
  - Concepts brief, line 450, planned that "A layer measured from a merged neighbour or a stale base is labelled from the trunk merge base". The spec dropped that rule.
- **Suggested change:**
  - State the invariant: layer N's patch is applied to the result of layer N-1 only when N's layer base commit equals N-1's snapshot head. The snapshot already holds both values.
  - When the two differ, say what happens in each case:
    - **Left behind:** use the file list of the reference Compare. Files in #15's own change that are not in that list are "already merged (#14)".
    - **Out of date:** add Compare(layer base commit, lower head) with its file list, and count it in Goal 7 and line 346.
    - **Anything else:** files the layer shares with lower layers are "unknown".
  - State the rule that sets "needs a rebase".
  - Keep the text of the lines each layer adds, so context lines and removed lines are checked against real text.
  - Add sandbox stack 16 to the E4 pass mark.

---

## Major

### CR-02. The three-archive cap is contradicted by the design's own Memory table and assistant tools, and the start-up check leaves no headroom

- **Reviewer(s):** design, structural, style
- **Severity:** Major
- **Lines:** 114-117 (Goal 7), 301-304, 464, 498-504, 521-529, 783-784
- **Issue:**
  - **Archives.** In the Memory table, row 524 brings a layer page to three archives. Row 525 then adds "plus that commit's" when the assistant or the reader opens a file at another layer, which makes four. Lines 499 and 503 let the assistant read the archive of any layer, so one question can load more than four. Yet Goal 7, line 528 ("No view needs more than three archives") and line 783 all promise three.
  - **Indexes.** `find_references` takes a `layer` argument (498). Running it at another layer needs a third index, but the start-up check (301-302) and line 783 allow two, and row 525's index column says "—".
  - **Headroom.** The example config passes the start-up check at exactly 100%: 3 x 256 MiB + 2 x 128 MiB = 1 GiB. The cache is shared with label results and other readers on the single Cloud Run instance, so one reader of a stack can evict another reader's archives.
  - **Composition memory.** Patches for up to 3,000 files per layer across 50 layers are held in memory, and nothing limits how many compositions run at once. The sizing rule does not count this memory.
- **Evidence:**
  - Line 525 reads "plus that commit's".
  - `examples/workspace.config.yaml:31-34`.
  - `docs/workspace.md:627` (maximum instances: 1) and `docs/workspace.md:636-652`.
  - `internal/workspace/source/cache.go:187-202` evicts the least recently used entry without warning.
- **Suggested change:**
  - Say what happens at a fourth archive or a third index: the oldest is evicted, the request is refused, or the tools read single files at other layers instead of whole archives.
  - Make Goal 7, 301-302, 528 and 783 agree with that rule. Put numbers in row 525.
  - Either give the start-up check headroom or document that it sizes for one reader.
  - Compose one layer at a time and drop each layer's patches once applied. Limit concurrent compositions and add their memory to the sizing rule.

### CR-03. The layer base commit is built from `base.sha`, which the design says is unreliable; the claim at line 331 is wrong

- **Reviewer(s):** design, structural
- **Severity:** Major
- **Lines:** 249 (Decision 2), 323, 330-332
- **Issue:**
  - Decision 2 takes the merge base of the pull request's base commit and its head, "as today's pull request page computes it". Today's page uses `pr.Base.SHA`, which can lag for over an hour after a push.
  - Take a layer rebased by hand onto a lower layer that only gained commits. Its stale `base.sha` is still an ancestor of its head, so the merge base is the old lower head. The workspace diff then includes the lower layer's new commits, while GitHub's diff does not, and Goal 2 fails.
  - Line 331 says the two commits differ "only for out-of-date and merged-neighbour layers". That is false in the case above. It is also false for the bottom layer, whose `base.sha` routinely differs from the trunk.
- **Evidence:**
  - `internal/workspace/catalog/pulls.go:79` calls `gh.Compare(ctx, repo, pr.Base.SHA, pr.Head.SHA)`.
  - Sandbox §2, lines 87-88 and 107-111: #26 reports 143d98c while `main` is at d1fa551.
  - Sandbox §7a, line 278: "`base.sha` lagged on both, unstacked PR included".
- **Suggested change:** Define the layer base commit as merge-base(current base-branch head, layer head). The base-branch head is the snapshot head of the layer below, or the trunk tip for the bottom layer. For an up-to-date layer, the reference Compare already returns this, so no second call is needed. Use `base.sha` only as a stated fallback, and correct line 331.

### CR-04. The bottom layer has no defined reference commit or "up to date" meaning

- **Reviewer(s):** design, structural
- **Severity:** Major
- **Lines:** 54, 86-88, 324-329
- **Issue:**
  - Step 2 defines the reference only as "the head of the layer below", a merged neighbour's head, or the trunk. The bottom layer has no layer below.
  - "Up to date" is defined only against the layer below (54), but Goal 1 shows that state on every layer.
  - The implementation plan (line 889) falls back to the trunk. On an active trunk, the bottom layer would then read "out of date" almost all the time. The same holds for any layer above a squash-merged neighbour after a successful cascade.
- **Evidence:** Lines 54 and 324-327. Sandbox results, lines 87-88.
- **Suggested change:**
  - State the bottom layer's reference: the trunk tip, or the trunk merge base.
  - State what "up to date" means for any layer whose reference is the trunk, and whether trunk movement changes it.
  - Add a fixture for this case.

### CR-05. A layer page's file list is still read live by pull request number, so it is not tied to the snapshot, and Goal 2's check cannot fail

- **Reviewer(s):** design
- **Severity:** Major
- **Lines:** 91-93 (Goal 2), 262-270, 357-360
- **Issue:** The page draws commits from the snapshot, but its list of changed files still comes from `pull_view`, which calls `ListFiles(number)` and answers for GitHub's current head. After a push, the list and the commits are from different moments. That contradicts "every part of the page shows the same moment" (359-360). Goal 2 checks the file list against GitHub's `/pulls/N/files`, which is the list's own source, so the check cannot fail.
- **Evidence:**
  - `internal/workspace/catalog/pulls.go:59,83,100`.
  - Round-2 findings, M3, recommended "Compare(layer base, head) for the file list".
- **Suggested change:**
  - Say where the layer page's file list comes from. Options:
    - a Compare addressed by commit, with its 300-file limit handled;
    - the list GitHub sent for the snapshot, behind the stack guard;
    - the file maps of the two archives.
  - Change Goal 2's check to compare the drawn hunks with GitHub's patches.

### CR-06. Pinning the files calls to the snapshot assumes GitHub's stacks API and files API change together; this was never tested

- **Reviewer(s):** design
- **Severity:** Major
- **Lines:** 405-410, 551
- **Issue:**
  - Pinning works only if the head commits from `GET /stacks/{n}` and the response from `/pulls/N/files` update together after a push. GitHub updates pull request state asynchronously, and no sandbox run tested whether the two can disagree.
  - The pin also cannot see a head that changes and then changes back during one composition.
  - If the two disagree, labels are wrong, and the fit check in CR-01 may not catch it.
- **Evidence:**
  - Sandbox §1-§5 contain no such measurement.
  - The trust table (551) calls the patches "Trusted, within the snapshot check".
- **Suggested change:**
  - Pin each files page to its commit directly. Each entry's `blob_url` and `raw_url` contain the head commit; confirm this against the API, and reject a page whose commit is not the snapshot head.
  - Or use Compares addressed by commit (see CR-08).
  - Add this check to E4.

### CR-07. The whole-file secret scan is skipped, not enforced, when a file at another commit cannot be read

- **Reviewer(s):** design
- **Severity:** Major
- **Lines:** 104-109 (Goal 5), 484-488, 771-773
- **Issue:**
  - `Call.File(sha, path)` will now load archives that the question has not pinned. Today, when `File` returns not-ok, the gateway silently skips the whole-file scan.
  - With reads across commits, not-ok becomes common: eviction from a cache sized for exactly three archives, a load timeout, a file too large, or a commit not found after a restack (E6).
  - In those cases only the excerpt is scanned. A credential just outside the quoted lines, which is what the whole-file scan exists to catch, reaches the model. The security claim at line 771 does not hold.
- **Evidence:**
  - `internal/workspace/gateway/gateway.go:62-65`: `File` takes no context and returns no error.
  - `internal/workspace/gateway/gateway.go:307-309` and `549-552`: `if whole, ok := q.file(segment.Path); ok { ... }` with no else branch.
  - `internal/workspace/assistant/assistant.go:126`: `File: subject.Commit.Text`.
- **Suggested change:**
  - State that a segment whose whole file cannot be read at its commit is withheld, and log why.
  - Give `File` a context and an error.
  - Say whether a question holds the commits it reads so they cannot be evicted between the read and the scan.
  - Add a test with an evicted or missing file.

### CR-08. Alternatives Considered leaves out two real alternatives: composing adjacent Compare patches, and Decision 8

- **Reviewer(s):** design, structural
- **Severity:** Major
- **Lines:** 255, 566-757
- **Issue:**
  - **Method (c) is missing.** The concept and round-2 findings raised method (c), composing the patches of adjacent Compares, and the touch-count split. Neither is listed.
    - Method (c) is the main rival to the chosen design. The snapshot already makes one Compare per layer.
    - Compares are addressed by commit, which removes the pinning problem (CR-06).
    - The reference Compare is the one that handles left-behind layers (CR-01).
    - Its known costs (the 300-file limit, and only 21 samples showing complete patches in sandbox §5) belong in a Cons list.
  - **Decision 8 has no entry.** The decision table lists eight decisions, but Alternatives Considered covers only 1-7. Decision 8 includes "The stack work does not wait for the feedback weeks". The concepts brief lists that as open (brief:488). Two alternatives are missing: waiting for ADRs 0029-0034 to be accepted, and editing ADR-0031 and `review-workspace.md` in place.
- **Evidence:**
  - Concepts brief, lines 199-205, 415-416 and 488.
  - Round-2 findings, M6, lines 180-181.
- **Suggested change:**
  - Add method (c), and optionally the touch-count split, each with Pros, Cons and a concrete reason for rejection. Or adopt it.
  - Add "Decision 8: how the decisions are recorded", with the two alternatives above.

### CR-09. Rejections are credited to "Author" or to a review lens, with no link and often no trade-off

- **Reviewer(s):** structural, design, style
- **Severity:** Major
- **Lines:** 248-255; 580, 596, 604, 621, 627, 636, 643, 661, 667, 673, 706, 725
- **Issue:**
  - The standard says a rejection must not be credited to a maintainer without a link to the issue, discussion or PR.
  - The decision table ("Decided by: Author") and many entries ("Rejected by author") give no link.
  - Several of those decisions appear as open in the concepts brief: brief:482-485 (Decision 3), 486 (Decision 2) and 488 (Decision 8).
  - Some reasons give no trade-off at all:
    - 636 and 643: "Rejected by author in favour of a check in the service."
    - 661: "... in favour of composing in the service."
    - 604: "raised and rejected by the structural lens."
  - For Decision 3, no entry answers the argument that a forged snapshot only mislabels the forger's own screen (concepts brief, line 323).
- **Evidence:** `feature-spec-standard.md` rule on Alternatives. The lines listed above.
- **Suggested change:**
  - Link each author decision (a PR comment, an issue, or a dated note in the brief), or drop the attribution.
  - Rewrite each reason as a concrete trade-off:
    - 636 and 643: labels would be computed from a stale claim the browser holds.
    - 661: patch download size, and no sharing between readers.
    - 604: the service keeps no state, and Cloud Run stops idle instances.

### CR-10. The tip does not contain every layer's changes when a layer is out of date

- **Reviewer(s):** design
- **Severity:** Major
- **Lines:** 49, 110-113, 219-224, 455-461, 499-500, 589
- **Issue:**
  - Line 49 says the tip "contains every open layer's changes", and line 589 says "the tip's index covers every open layer". Both are false once a layer is out of date (CUJ 6). For example, #11 gets a new commit and #12 is not rebased; the tip is #12's head, which lacks that commit.
  - The spec does not say what this means for the combined view (Goal 6), for references found in group 2, or for assistant reads "at the tip".
  - Lines 459-460 also assume the tip descends from N's head.
- **Evidence:** Lines 49, 459-460 and 589.
- **Suggested change:**
  - Correct the definition of Tip.
  - Say what the combined view, references above, and assistant reads show when any layer is out of date. A notice may be enough.
  - Add a check for these views to CUJ 6.

### CR-11. The GitHub rate budget is worked out only for a single open, not for agent stacks that are pushed often

- **Reviewer(s):** design, structural
- **Severity:** Major
- **Lines:** 114-117, 346-347, 385-393, 405-410, 437-439, 531-533, 641, 779-782
- **Issue:**
  - **Calls.** Snapshots are per tab and cost about 120 calls for 50 layers. Every reload after `stack_changed` takes a new snapshot, and every push forces a new composition costing at least one call per layer. Line 641 says agent stacks are "pushed often". At 20 reloads an hour, one reader spends about 3,400 of the 5,000 calls an hour.
  - **Retries.** A composition is discarded if the identity changes partway through (408-409), and nothing limits retries, so labels may never finish while a stack is being pushed.
  - **Waits.** "Honour `Retry-After`" (533) sets no maximum wait, against a 900-second request timeout.
  - **Pauses.** Line 641 rejects the blocking reload because readers would be interrupted often. The chosen guard (385-389) pauses labels, references and questions on every push to any layer, and the document never says so.
- **Evidence:** Lines 408-409, 533 and 641. The ~120-call figure at 781.
- **Suggested change:**
  - Add a churn scenario: pushes per hour, readers, and calls per hour.
  - Cache Compare results by commit pair; they never change.
  - Limit composition retries per identity, and answer "labels paused: stack is changing".
  - Set a maximum `Retry-After` wait.
  - State plainly that the guard pauses features on every push.

### CR-12. The first diff on a stacked page now waits for a snapshot that grows with the stack, and no time-to-diff target is set

- **Reviewer(s):** design
- **Severity:** Major
- **Lines:** 262-270, 316, 335-347, 785-787
- **Issue:** The layer page draws from the snapshot. For 50 layers, the snapshot takes about 120 calls, eight at a time, before the first diff appears. Today the page draws after one `pull_view`. The latency requirement covers only labels.
- **Evidence:** `review-workspace.md:609` sets "15 seconds from a cold start to the diff". This spec sets no equivalent.
- **Suggested change:**
  - Compute the open layer's reference and layer base commit first, return them, and fill in the strip asynchronously.
  - State a time-to-diff target for 50 layers and log it in `stack_loaded`.

### CR-13. The `maxLayers` window is underspecified and contradicts CUJ 7

- **Reviewer(s):** design
- **Severity:** Major
- **Lines:** 226-233 (CUJ 7), 349-351, 427
- **Issue:**
  - CUJ 7 says a long stack gets today's page, "with a line saying why the stack view is not shown". It then says the strip shows the nearest layers.
  - Lines 349-351 describe a working windowed stack with labels.
  - The spec does not say:
    - whether the tip, combined view and references use the real top layer or the window's top;
    - whether the identity covers the window or the whole stack;
    - how composition starts when lower layers are skipped. If every file they touched becomes "unknown", the 2% target may be unreachable.
- **Evidence:** Lines 226-233 versus 349-351.
- **Suggested change:**
  - Choose one behaviour for long stacks and make CUJ 7 match it.
  - Define the tip, the scope of the identity, and where composition starts in the windowed case.

### CR-14. There is no Risks section

- **Reviewer(s):** structural, design
- **Severity:** Major
- **Lines:** 153-170, 421-427, 546-555, 761-798 (the section belongs between Alternatives Considered and Non-Functional Requirements)
- **Issue:**
  - The standard requires the spec to call out failure modes, security implications, scalability limits and their mitigations.
  - Risk material is scattered across Open Questions, the unknown-label table, the trust table and the requirements.
  - Several risks are not stated anywhere:
    - frequent `409 stack_changed` on agent stacks;
    - the 15-second shared copy of the stack;
    - cache thrash (what happens after the log at 562);
    - unknown-label rates above 2% before E4 runs;
    - whether the stacks API and files API agree (CR-06);
    - the scan skipping files it cannot read (CR-07);
    - rate use under churn (CR-11);
    - first-diff latency (CR-12).
- **Evidence:** `feature-spec-standard.md`, "Risks & Limits". The sibling design has `## Risks and Limits` as a Risk / What is known / Mitigation table (`review-workspace.md:603-627`).
- **Suggested change:** Add `## Risks and Limits` in the sibling's table format. Cover the items above plus:
  - an untrusted tip index;
  - E6 (old commits not served);
  - GitHub rate limits and `Retry-After`;
  - the 3,000-file cap;
  - the `maxLayers` window;
  - the stacks API being unavailable.

### CR-15. Review lenses and experiment IDs are used without definition

- **Reviewer(s):** structural, style
- **Severity:** Major (style rated it Nit)
- **Lines:** 98, 159-170, 568-570, 588, 596, 604, 610, 620, 650, 681, 714, 724, 734, 740, 748
- **Issue:**
  - Alternatives are credited to the "zoom-out", "structural", "codebase", "comprehension", "catalyst" and "readiness" lenses, but the document never says what a lens is.
  - Open Questions lists E4, E5, E6, E7 and E10 with no pointer to where experiments are defined. The gaps (E1-E3, E8, E9, E11) are not explained.
  - A reader new to the project cannot follow either.
- **Evidence:** The full experiment table is in `concepts_brief.md:492-504`.
- **Suggested change:**
  - Add a Terms row for "review lens" that lists the seven lenses and links the findings files.
  - In Open Questions, link the brief's experiment table and say why the others are not listed (done, moot, or CLI-only).

### CR-16. Terms around the snapshot: "base commit" has two meanings, and "reference commit" is undefined and clashes with find-references

- **Reviewer(s):** structural, style
- **Severity:** Major
- **Lines:** 38-39, 47-48, 249, 323-331, 754, 757
- **Issue:**
  - Line 38 says "base" alone is not used, because it has at least five meanings. Yet:
    - Line 48 defines Own change from "a layer's base commit", which should be the defined term "layer base commit".
    - Line 330 uses "the layer's base commit" for GitHub's `base.sha` in the same sentence as "layer base commit".
    - `base.sha` as "base commit" (249, 323) is not in the Terms table.
    - Lines 754 and 757 use "base" alone.
  - "Reference commit" / "the reference" (324-327) is not in the Terms table. It also clashes with "references" meaning find-references results ("References across the stack", `stacks/{n}/references`).
- **Evidence:** Lines 38, 48 and 330: "the **layer base commit**, from a second Compare of the layer's base commit to its head".
- **Suggested change:**
  - Add a Terms row such as "Recorded base commit: the pull request's `base.sha` as GitHub reports it", and use it at 249, 323 and 330-331.
  - Change line 48 to "from its layer base commit". Replace bare "base" at 754 and 757.
  - Rename "reference commit" to something like "comparison start" or "expected parent", and add it to Terms.

### CR-17. "2.4 calls per layer" was measured on a different set of calls

- **Reviewer(s):** style, structural, design
- **Severity:** Major (structural and design rated it Nit; it is kept Major because Goal 7 and the ~120-call figure rest on it)
- **Lines:** 114-115, 346-347, 779-782
- **Issue:** Sandbox §4 counted:
  - a stack read;
  - a read of the bottom pull request;
  - per layer, one Compare and one index-run lookup.

  The design makes:
  - a stack read;
  - one Compare per open layer;
  - a second Compare for some layers;
  - a trunk Compare.

  It makes no index-run lookups. "Measured for this shape" overstates the evidence, even though the bound is probably still met.
- **Evidence:** Sandbox results, lines 142-144. Line 347: "About 2.4 calls per layer were measured for this shape (sandbox §4)."
- **Suggested change:** Give the design's own estimate: N + k + 2 calls, for N open layers and k layers needing a second Compare. Cite 2.4 as supporting evidence from a similar set of calls. Re-derive the ~120 figure at 781.

### CR-18. "Stacks of 50 layers have been seen" has no source, and `maxLayers` has no ceiling

- **Reviewer(s):** style, design
- **Severity:** Major (design rated it Nit)
- **Lines:** 77, 292-300
- **Issue:**
  - The largest sandbox stack has 10 layers. The concepts brief gives 50 only as a target ("Scale: up to 50 layers"). Round-1 finding N11 asked for evidence of real stack sizes, and none was given.
  - Every sizing figure in the spec rests on 50.
  - `maxLayers` must be greater than zero but has no upper limit, so an operator could set it to 1,000.
- **Evidence:** Line 77. Concepts brief, "Scale".
- **Suggested change:**
  - Cite where 50 layers was seen, or write "The design targets stacks of up to 50 layers."
  - Give `maxLayers` a documented ceiling, or a note on its cost.

### CR-19. CUJ 4's "within 60 seconds" does not match the mechanism

- **Reviewer(s):** style
- **Severity:** Major
- **Lines:** 203-205, 377, 391-393
- **Issue:**
  - The check runs every 60 seconds, but it may use a copy of the stack up to 15 seconds old (377), so the worst case is about 75 seconds.
  - The check runs only while the tab is visible.
  - The When and Then lines describe the same event twice.
- **Evidence:**
  - When: "the workspace learns that the stack on GitHub no longer matches the snapshot."
  - Then: "within 60 seconds ... the service finds that GitHub's stack no longer matches the snapshot."
- **Suggested change:** When: "the author's push lands while the tab is visible." Then: "within 75 seconds, or at the reader's next label, reference or question request, the page shows a notice ..."

### CR-20. Open Questions says every question has a fallback, then says one does not

- **Reviewer(s):** style
- **Severity:** Major
- **Lines:** 155-157, 162
- **Issue:** The section contradicts itself on risk.
- **Evidence:** "Each has a fallback in the plan, so a bad result changes a stage, not the design." Then: "There is no fallback for a wrong label: it is a defect in the composer."
- **Suggested change:** "Each has a fallback in the plan except a wrong label in E4, which is a defect to fix in the composer."

### CR-21. Additional Resources and Future Improvements sit under Non-Functional Requirements

- **Reviewer(s):** structural
- **Severity:** Major
- **Lines:** 800, 802, 817
- **Issue:** `### Additional Resources` and `### Future Improvements` are H3 headings, so they are subsections of `## Non-Functional Requirements` (761). The horizontal rule separates them visually but not in the document outline.
- **Evidence:** In `review-workspace.md:657` and `:667` these are `##` headings.
- **Suggested change:** Promote both to H2.

### CR-22. The `base.sha` alternative is called "refuted by measurement", but the measurement did not refute it

- **Reviewer(s):** style
- **Severity:** Major
- **Lines:** 328-329, 645-651
- **Issue:**
  - Sandbox §2 found that "In every case run, the equality check (`base.sha` ≠ lower head) and the ancestry check agreed." What it showed is that `base.sha` has no known rule for when it refreshes, not that it gave wrong answers.
  - The document uses "refuted" for the combined compare (698), which really did lose data, so the two look equally bad when they are not.
  - CR-03 argues `base.sha` should not be the source of the layer base commit. The two findings agree on the conclusion; this one is about how strongly the evidence is stated.
- **Evidence:** "(sandbox §2 showed `base.sha` cannot be relied on for this)" and "refuted by measurement".
- **Suggested change:**
  - Line 329: "(sandbox §2 found no rule for when GitHub refreshes `base.sha`)".
  - Line 651: "Not taken: in the runs both checks agreed, but `base.sha` depends on a refresh rule nobody could pin down, while ancestry by Compare asks the question directly."

---

## Nit

### CR-23. A 409 cannot name the layers that moved from a hash

- **Reviewer(s):** design
- **Severity:** Nit
- **Lines:** 205-206, 373-374, 379-380, 385-386
- **Issue:** The header carries only `<number>:<identity>`, which is a hash. From a hash the service cannot work out "the numbers of the layers whose head or state changed".
- **Suggested change:** Either return GitHub's current (number, state, head) list in the 409 and let the browser compare it with its snapshot, or send the list in the request.

### CR-24. Renames are not covered by composition

- **Reviewer(s):** design
- **Severity:** Nit
- **Lines:** 412-417, 423
- **Issue:** A pure rename carries no patch (sandbox §5, lines 153-154), so as written it is labelled "unknown: GitHub sent no patch". Only the implementation plan (898) mentions renames.
- **Suggested change:** In the composition rules, move a file's label list to the new path on a rename, and treat a pure rename as "no change".

### CR-25. Goal 9 has no baseline to compare against

- **Reviewer(s):** design
- **Severity:** Nit
- **Lines:** 123-126, 296, 563-564
- **Issue:** With stacks off, `pull_view` carries no stack, so there is no "before" measurement. "Review time per stack" is not defined in terms of log fields.
- **Suggested change:** Log stack membership even when the feature is off. Define review time, for example the time from first to last page view per stack per reader.

### CR-26. Unsupported claim "usually most of them"

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 429-430
- **Issue:** The clause states a frequency with no measurement behind it.
- **Suggested change:** Drop the clause, or cite a measurement such as an E4 run on an out-of-date fixture.

### CR-27. Vague amounts

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 435, 531, 659
- **Issue:** "A handful of runs", "are small" and "several megabytes" give no numbers.
- **Suggested change:** Give the number (runs per change boundary, KB per call, MB for 50 layers), or drop the adjective.

### CR-28. The labels cost is worded imprecisely

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 114-116, 437
- **Issue:** "About 1 call per 100 changed files per layer" suggests 0.2 calls for a 20-file layer. Line 781 correctly counts one call per layer.
- **Suggested change:** "One files call per layer for each 100 changed files or part of 100."

### CR-29. "Moment" is used as an undefined term

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 360, 493, 594, 597, 640
- **Issue:** "Moment" stands in for the defined term "snapshot".
- **Suggested change:** Use "snapshot", for example "shows the same snapshot" and "mixes snapshots".

### CR-30. Unclear entries in the Decisions table

- **Reviewer(s):** style, structural
- **Severity:** Nit
- **Lines:** 254-255
- **Issue:** "Default set for the author" and "feedback weeks" are unclear. The brief says "Defaults set on the author's behalf" (brief:447).
- **Suggested change:** Write "Default set on the author's behalf (brief §Decisions made)". Name the trial period, or link to where it is defined.

### CR-31. "Amended rule" conflicts with "narrows" and "not edited"

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 687 (compare 441-444)
- **Issue:** Line 687 calls the rule "amended", but lines 441-444 say ADR-0036 narrows the rule and that `review-workspace.md` is not edited.
- **Suggested change:** "which ADR-0036's narrowed rule still forbids".

### CR-32. "Each pull request below" is ambiguous in a document about stacks

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 796
- **Issue:** In this document "below" means a lower layer. Here it means the pull requests in the implementation plan.
- **Suggested change:** "Each pull request in the Implementation Plan ..."

### CR-33. "Sandbox stacks" includes stacks that are not in the sandbox

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 89, 99, 160
- **Issue:** Stacks 3, 29 and 38 are in `adamtait/reviewer`. Only 13 and 16 are in `reviewer-sandbox` (sandbox results, lines 6-13).
- **Suggested change:** Write "the stacks in sandbox §1-§6", or list each stack with its repository.

### CR-34. Trust table wording is vague, and line 554 puts a paraphrase in quotation marks

- **Reviewer(s):** style, structural
- **Severity:** Nit
- **Lines:** 552, 554
- **Issue:** "Not verifiable, as today, and bounded the same way" (552) does not name the bound. Line 554 quotes text that differs from `review-workspace.md:355`.
- **Suggested change:** Name the bound at 552. At 554, quote the source exactly or remove the quotation marks.

### CR-35. Repeated wording in CUJ 8

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 239-240
- **Issue:** "No extra GitHub calls beyond today's" says "extra" twice over.
- **Suggested change:** "No GitHub calls beyond today's."

### CR-36. Framing in the Overview

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 12, 26-28
- **Issue:** "GitHub now lets ..." will go stale. "The first half was a defect" calls a defect half of a piece of work.
- **Suggested change:** "GitHub lets ..." and "The first half was fixing a defect in the CLI's GitHub Action: ..."

### CR-37. Tense slip

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 641-642
- **Issue:** "Each reload lost the assistant conversation" describes a rejected option in the past tense.
- **Suggested change:** "would lose".

### CR-38. Line 44 says little

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 44
- **Issue:** "Its position ('3 of 7') is extra information" does not say how position is used.
- **Suggested change:** "A layer is identified by its number; its position ('3 of 7') is shown but is not an identifier."

### CR-39. A paragraph is swallowed into a list item

- **Reviewer(s):** style, structural
- **Severity:** Nit
- **Lines:** 455-462
- **Issue:** Line 462 follows list item 2 with no blank line, so Markdown joins it to that item.
- **Suggested change:** Insert a blank line before line 462.

### CR-40. Line wrap and pseudo-headings

- **Reviewer(s):** style, structural
- **Severity:** Nit
- **Lines:** 368; 130, 135, 141
- **Issue:** Line 368 is about 120 characters; the rest of the file wraps near 100. The Non-Goals groups are bold run-in text, so they do not show in the outline.
- **Suggested change:** Re-wrap line 368. Optionally make the three Non-Goals groups H3.

### CR-41. Code paths are written inconsistently

- **Reviewer(s):** style
- **Severity:** Nit
- **Lines:** 342, 457, 476, 532
- **Issue:** Some paths are short (`navigation/load.go`, `source/cache.go`) and others are full (`web/src/nav/closed.ts`).
- **Suggested change:** Use full repository paths, such as `internal/workspace/navigation/load.go`.

### CR-42. Alternatives headings break their own pattern

- **Reviewer(s):** structural
- **Severity:** Nit
- **Lines:** 727, 750
- **Issue:** "Decision 7 and memory" and "The CLI and Action" do not follow the "Decision N: <question>" pattern. The CLI entry also covers work the Non-Goals give to the CLI (135-139).
- **Suggested change:** Rename to "Decision 7: how the feature is turned on, and memory". Title the CLI entry "Out of scope: the CLI and Action", or move it to Non-Goals.

### CR-43. References are not linked

- **Reviewer(s):** structural
- **Severity:** Nit
- **Lines:** 28, 323, 813-815
- **Issue:** Pull request #43, the GitHub documentation titles, and "(API notes)" at its first use have no links. The sibling design links every external document (`review-workspace.md:662`).
- **Suggested change:** Add the links.

### CR-44. Diagram columns run together

- **Reviewer(s):** structural
- **Severity:** Nit
- **Lines:** 284
- **Issue:** The left label runs into the right column, so it reads "names its commit its own commit".
- **Suggested change:** Move "its own commit" to line 283, or shorten the left label.

---

## Claims reviewers checked and found accurate (not findings)

- `navigation/load.go:166-171` (`keyOf`)
- `web/src/nav/navigation.ts:72-82` (`targetHref`)
- `source/cache.go:41-47` (`maxLoads = 2`)
- `web/src/nav/closed.ts` uses sessionStorage
- `ghclient` does not read `Retry-After`
- the gateway `Segment` and `Call.File` shapes
- `wsconfig` rejects unknown keys
- ADR numbers 0035-0038 are free
- "The service computes no diff" (`review-workspace.md:349`)
- the 20,000-character description cap (`internal/assistant/tools.go:27`)
- the combined compare lost about 100 of 232 files without saying so
- the `pull_requests=read` scope
- about 2 KB for 50 hashes
- the 500-reference cap
