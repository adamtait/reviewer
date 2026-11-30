<!-- SPDX-License-Identifier: MIT -->

# Goldfish Review Report

**Target:** `docs/designs/data-flywheel.md` (`Lines 1-1193`)

Stage 5, Initial Zoom Out Review, uninterrupted mode. GoldfishContext: `docs/designs/risk-gated-merge.md`, `docs/designs/briefs/data-flywheel-radar-lessons.md`, `docs/designs/trials/risk-gated-merge-baseline.md` and `docs/designs/briefs/data-flywheel-concepts_brief.md`.

* Both reviewers read the full target, the concepts brief, the RADAR lessons and the baseline trial.
* Of `risk-gated-merge.md`, each read only the parts the target depends on: Overview to Part 4, the non-functional requirements, the alternatives, the ADR table and PR-60 to PR-66.
* The zoom-out reviewer applied `zoom-out-standard.md`. The inventive-catalyst lens has no standard. Its persona limits REVIEW-mode findings to Major or Nit.
* Both checked code claims against the repository. Neither had web or cloud access, so every statement below about GitHub or cloud behaviour is marked unverified.

## Reviewer Status

| Reviewer | Status |
| --- | --- |
| `egm-zoom-out` | completed |
| `egm-inventive-catalyst` | completed |

Severity counts after deduplication: 1 Blocker, 11 Major, 10 Nit. The reviewers raised 23 findings. Both raised the same Major finding about the store, which is merged here as ZO-4 / IC-4.

## Claims checked and found accurate

* `internal/laneb/gather.go:39-47`, `internal/laneb/review.go:43-51`, `internal/model/clisub.go:91`.
* `cmd/reviewer/outcomes.go:307-311`; `cmd/reviewer/riskcmd.go:102`, `:296-316`, `:319`.
* `internal/ghclient/stream.go:122-138`.
* `deploy/gcp/main.tf:152` sets `deletion_protection = false` (line 384).
* The three read-only assistant tools (`internal/workspace/assistant/tools.go:33-72`, line 424).
* The conversation interface supports Gemini only (`internal/model/converse.go:184-187`, lines 428-429).
* `scipfetch.Classify` binds runs on run fields (`internal/scipfetch/scipfetch.go:51-56`, line 471). See ZO-15 for what it does not fit.

The zoom-out reviewer judged this planned reuse sound:
* one content-based revert detector replacing the title rule in `outcomes`;
* the `internal/diff` git helper (`internal/diff/diff.go:116`);
* `reporters.ParseRiskLabels` (`internal/reporters/risk.go:117`);
* `PullRequestsForCommit` for the release listing.

The inventive-catalyst reviewer accepts these trade-offs as correct responses to fixed limits:
* the judge earns no credit (AF-10, D6);
* cut-offs are absolute (AF-6);
* the verdict is made outside the gate (AF-11);
* records are keyed by patch identity;
* track records exist for bot accounts only.

Context sufficiency (zoom-out standard): passes. A new reader can tell what is wanted and why. The one missing piece is a yield estimate (ZO-1).

## Where the reviewers' recommendations interact

* **Seal.**
  * ZO-5 recommends dropping the seal and nonce.
  * IC-2 recommends keeping a seal but making it cover the verdicts and the holdout bit, and publishing only a one-bit permit.
  * Both agree the current seal fails: it hashes inputs only, and the verdicts are readable in `judge-<patch id>` before review.
  * Deciding whether a pre-review commitment to the verdicts is a goal settles which recommendation applies.
* **Holdout and sticky rejections.**
  * ZO-4 / IC-4 offers two ways to take the store out of decisions: read earlier artifacts from GitHub, or derive the holdout with a keyed hash.
  * IC-3 adds that whatever key holds stickiness must survive a closed-and-reopened pull request.
* **Volume.**
  * ZO-1, ZO-2 and ZO-3 shrink version 1 around the judge.
  * IC-1 enlarges the pool of certifying cases, which changes the yield table ZO-1 asks for. Compute that table with and without backfilled history.

## Prioritized Findings (Blockers -> Major -> Nits)

### ZO-1: Version 1 builds the learned-stage pipeline before the design's own stop rule says it can earn authority - Severity: Blocker
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 51-62` (Overview, Version 1), `80-83`, `114-119` (F3), `124-132` (F5, F6), `366-449` (Parts D and E), `815-832` (Order of work), `973-1092` (FW-5 to FW-8)
* **Discrepancy Description**:
  * **The stop rule gates granting, not building.** F3 says that if the holdout cannot reach a class's case count in the weeks allowed, no learned stage may grant (lines 118-119). The order of work does not depend on that answer:
    * FW-5 depends on nothing.
    * FW-6 depends on FW-0 and FW-2.
    * FW-7 depends on FW-3 only for "cost ceiling, k" (line 829).
  * **What gets built anyway:**
    * the judge: four package moves and a tools package (FW-5), then three judge packages and a command with three subcommands (FW-7);
    * the store: a Terraform root, workload identity, a locked bucket, and a ledger with patch identity and sealing (FW-6);
    * the trusted jobs.
  * **Scale.** Items 17-32 (lines 975-1088) serve only the recorder and the judge. That is 16 of the 38 file entries in version 1.
  * **"Useful alone" does not hold for every step.** Line 817 says "Each step is useful if nothing after it is built". FW-5 and FW-7 produce only evidence for F8, which is a later stage.
  * **No yield estimate.**
    * The Problem section admits the volume problem: about 300 clean cases, which a small repository "does not reach ... for years" (lines 80-83).
    * The concepts brief's lenses estimated 11 to 220 weeks to certify (brief lines 323-329).
    * The design gives no yield estimate and no bot-account share. Person accounts qualify only at the narrowest tier (CUJ 3, lines 232-233), and agents use engineers' own accounts (brief lines 789-790).
    * So a reader cannot tell whether the learned path can be reached.
  * **Version 1 also depends on #41's later stage.**
    * FW-8 changes the files PR-61 to PR-66 create (line 1092). Those start only when #41's Q4 is answered (`risk-gated-merge.md:977`).
    * Neither `cmd/merge-gate` nor `internal/policy` exists in the repository yet.
* **Rationale & Recommendation**: The zoom-out standard rejects code built for speculative future needs. The design names the way to find out first (F3), then does not use it to gate the build.
  * Add a yield table to The Problem or Goals. For each candidate class and repository volume, give:
    * eligible pull requests per week;
    * the bot-account share;
    * holdout yield;
    * weeks to the case count.
  * Make FW-3's stop rule a build gate: FW-5, FW-7, FW-9 and FW-10 start only if the sheet shows that at least one class can reach its case count in time.
  * Restate version 1 as:
    * FW-0 to FW-4;
    * a minimal recorder: plain files that copy only what GitHub expires, with no role in decisions (see ZO-4 / IC-4);
    * FW-8.

### ZO-4 / IC-4: The store is in the decision path, which forces a locked bucket that conflicts with per-record retention and ties rule classes to it - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`, `egm-inventive-catalyst`
* **Affected Scope:**
  * Non-Goals (`Lines 157-159`), F5 and F7 (`124-137`), Part D (`382-408`) and Holdout (`477-482`);
  * AF-13 (`642-648`), AF-16 (`666-671`), the ADR-0046 row (`511`) and NFR Privacy (`765-768`);
  * items 21 (`999-1007`) and 24 (`1027-1037`).
* **Discrepancy Description**:
  * **D3 was weakened while drafting.** As decided, D3 said the merge decision never reads the store (brief line 805). The drafting amendment lets the trusted jobs read it for earlier rejections and holdout draws (lines 157-159, 389-392).
  * **The guard that follows.** Deleting either record would reopen a rejected pull request or redraw its holdout, so the design adds three things (lines 394-400):
    * a locked retention policy on the whole bucket;
    * a daily check for missing objects;
    * a pause on every class in the repository if either check fails.
  * **Privacy.**
    * "Each kind of record has a retention period" (lines 408, 767) conflicts with a single locked bucket policy.
    * In GCS, a bucket's retention period applies to every object and cannot be shortened once locked (unverified).
    * Personal data then cannot be deleted before the period ends. That is the objection AF-16 raises against git history (line 669).
  * **Coupling.** Rule classes never use the judge, but they depend on the store through the holdout draw, and FW-8 depends on FW-6 (line 830). A failed store check pauses rule classes too.
  * **Threat fit.** The lock defends only against project administrators, because the create-only write identity already cannot delete. Who holds which project role is unverified.
  * **Version 1 does not need it.**
    * Sticky rejections matter only under F8, a later stage.
    * Certification before go-live needs no draw. Reviewers see nothing during shadow (CUJ 1, lines 208-214), so the shadow period is already a full blinded holdout.
    * D7 also allows certification by post-merge audit (brief lines 817-819).
* **Rationale & Recommendation**: Every part of the guard follows from one premise: state that grants eligibility when it is deleted. Remove the premise instead of guarding it.
  * **Version 1.**
    * Certify rule classes from the shadow period.
    * Monitor live classes with tripwires and a weekly audit sample, as G5b does for docs-only (`risk-gated-merge.md:128-132`).
    * Defer the holdout draw and sticky rejections to the stage that needs them.
  * **When they are built, choose one of:**
    * **GitHub-side state (zoom-out).** The scan reads its earlier `holdout-<number>` artifact, and the record job reads earlier `judge-*` artifacts. Both fail closed when an artifact's content has expired (retention unverified). D3 then holds as decided.
    * **Stateless holdout (inventive catalyst).** A pull request is held out if HMAC(epoch key, repository id, pull request number) is below h.
      * Only default-branch trusted jobs hold the key. Whether an environment-scoped secret achieves this is unverified.
      * Commit H(key) in the policy file and reveal the key when the epoch ends, so anyone can audit the draws.
      * Each pull request keeps the epoch in which it was first seen.
    * **Segmented rejections (inventive catalyst).** Put the small rejection stream (pull request, patch identity, time, no personal data) in its own locked bucket or under object-level retention. Leave the learning copy unlocked, with deletion per kind of record.
      * Alternatively, link each row to the previous row for its pull request, so that a gap means not eligible.
      * If one locked bucket stays, encrypt personal fields under per-person keys and destroy a key on request.
  * **Blast radius.** Limit an integrity failure to the classes that need stage 4.
  * **Post-go-live holdout.** If one is kept for F7, state its cost against the audit's.
  * **Costs.** A key to hold and rotate. A leaked key reveals memberships, which is no worse than the readable artifacts today. The segmented option needs two buckets and code to verify the chain.

### IC-1: Certification counts only holdout cases gathered after install; history and most shadow-period reviews are discarded - Severity: Major
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:** `Lines 80-83` (The Problem), `107-119` (F2, F3), `345-349` (Part B), `477-482` (Holdout), `1185-1187` (Verification)
* **Discrepancy Description**: The design treats "years" to reach about 3/target clean cases as unavoidable. It counts only holdout cases collected after install (lines 118-119, 1187). The 3/n bound is a fixed limit; where n comes from is not.
  * **History already has the label.**
    * F2 already computes which rule stages each past pull request would have passed at the revision first reviewed (lines 110-112).
    * `firstReviewLabel` already produces the changed-after-first-review verdict for that revision. Its comment calls this "the evidence that matters when a merge class is tested against history" (`cmd/reviewer/outcomes.go:416-420`).
    * The parent design plans for these labels to inform a merge class after a 30-item audit (`risk-gated-merge.md:1335-1336`).
    * Every past pull request was reviewed, so the selective-labels problem does not apply. Reviewers did not know about classes, so the verdicts are blind by construction.
    * These are the label D7 certifies on.
  * **Shadow labels are dropped.** During shadow every candidate is reviewed blind, but only the holdout share counts, so (1-h) of those labels are discarded.
  * **Reviewer blinding cannot hold for rule classes after go-live.**
    * Stages 1, 2 and 5 can be computed from files and GitHub state that any reader can see. Whether the kill-switch variable is visible is unverified.
    * Eligible pull requests show "waiting: hold until" (CUJ 2, line 222). A fitting pull request that shows "needs a human review" is therefore visibly held out.
    * The guessability measure at lines 479-482 measures something that is already settled for rule classes.
* **Rationale & Recommendation**:
  * Once the 30-label audit passes, count backfilled first-review verdicts for rule-admitted pull requests as certifying cases, within a recency window.
  * Count every shadow-period candidate's first decisive review, not only those drawn into the holdout.
  * Certify each class across the organisation; the brief settled this as OD11, but the design does not carry it. Narrow to one repository when its own count is enough, and keep tripwires per repository.
  * For rule classes, blind the auditor instead of the reviewer. A post-merge audit reads a mix of auto-merged heads and held-out pre-review heads, unlabelled.
  * Size the post-go-live holdout to detect drift from the historical rate, not to reach 3/target from zero.
  * **Costs.**
    * Historical labels reflect older agents and models (round-1 contradiction K is still open), so a drift test is needed.
    * The first-review label is noisy and not yet audited.
    * Pooling hides differences between repositories.
    * The audit costs a person's time.
    * The pilot repositories had no human reviews (`trials/risk-gated-merge-baseline.md:48-49`), so the pool's size is unknown until FW-0 runs on a team repository.

### IC-2: Readable artifacts publish verdicts, reasons and holdout membership, and the seal does not commit to the verdicts - Severity: Major
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:**
  * Non-Goals (`Lines 162-165`), QF7 (`196-200`) and stage table row 4 (`316`);
  * Sealing (`410-412`), the record job (`430-434`), and Part F stage 4 and Holdout (`469-482`);
  * items 23 and 24 (`1023-1024`, `1032-1033`) and items 30 and 31 (`1074-1086`).
* **Discrepancy Description**:
  * **What the artifacts expose.**
    * `judge-<patch id>` carries the k verdicts with their reasons, the coverage result, any earlier rejection and holdout membership (lines 430-434).
    * `holdout-<number>` carries the draw.
    * The judge's verdict files reach the record job through `actions: read`.
    * The design accepts that repository readers can probably download all of these (D5 as amended, QF7), and only measures the leak.
  * **What that costs.** It weakens blinding. It also gives authors the oracle AF-22 rejected ("once revealed the score becomes an oracle"): an agent with read access can read a rejection reason and adapt its next pull request.
  * **The leak buys nothing.**
    * The gate's trust rests on the run's provenance: workflow file, event, branch and success. This is how `scipfetch.Classify` binds runs (`internal/scipfetch/scipfetch.go:51-56`).
    * Re-reading field values the record job already computed adds no protection against forgery.
  * **The seal does not cover the verdicts.** It hashes inputs only (lines 410-412, 1024), so it cannot show that a verdict was fixed before review.
* **Rationale & Recommendation**:
  * **One permit artifact per patch identity**, published by the record job. It holds:
    * the patch identity;
    * one bit: all k runs passed, coverage is complete, there is no earlier rejection, and the pull request is not held out;
    * a seal H(nonce, inputs, k verdicts, holdout bit).

    The full details go only to the store and are posted at merge or close.
  * **No readable hand-off from judge to record.** Either encrypt the verdict files to a key only the record job holds, or run both jobs in one run and pass data through job outputs. Whether job outputs are readable is unverified.
  * The artifact then reveals no more than the gate's status. QF7 stops mattering, and authors can no longer learn from one pull request's rejection to shape the next.
  * **Costs.**
    * The gate's field-by-field cross-check moves into record-job tests and the weekly report.
    * "Why didn't my pull request merge?" goes to a maintainer.
    * Encryption needs a key pair. A leaked key exposes verdicts but cannot forge a pass.
  * See ZO-5 for the competing recommendation on the seal.

### ZO-7: Shared merge-path logic is placed where the gate cannot import it, or in two places - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 305-318` (Stage ownership), items 7 (`893-900`), 23 (`1018-1025`), 33 (`1094-1099`), 34 (`1101-1108`) and 39 (`1134-1139`)
* **Discrepancy Description**:
  * **Patch identity.**
    * The gate needs patch identity to name `judge-<patch id>` and to key the hold (stage 6).
    * Item 23 puts it in `internal/ledger`, which writes files. Item 34 adds only `internal/funnel` to the gate's import allowlist (line 1108).
    * So the gate either imports a package that does I/O or computes the hash a second time.
    * #41's human-path carry-over already compares "the same files with the same patches" (`risk-gated-merge.md:640-645`). That could be a third copy.
  * **Never-qualify list.**
    * #41's PR-62 `internal/policy` owns the class allowlist and the compiled `NeverQualify` list (`risk-gated-merge.md:1262-1268`).
    * Item 7 puts "the compiled never-qualify list, a class's allowlist" in `internal/funnel` as well (lines 898-899), built earlier, in FW-2.
    * Neither package exists yet.
* **Rationale & Recommendation**:
  * If two patch-identity copies disagree, every judge artifact silently becomes unfindable.
  * If two never-qualify lists disagree, that is a safety hole on the merge path.
  * Put patch identity in one package with no I/O that is on the gate's allowlist. `internal/diff` is already on #41's allowlist (`risk-gated-merge.md:599-601`).
  * Name one owner for class and never-qualify evaluation.

### IC-3: Re-roll resistance is keyed to the pull request number, which an author can replace at no cost - Severity: Major
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:**
  * F5 (`Line 126`), F8 (`141-144`), QF3 (`186-192`) and CUJ 4 (`236-243`);
  * "What the store decides" (`389-392`), Part E (`416-434`) and items 30 and 31 (`1074-1086`).
* **Discrepancy Description**:
  * **What the design pays for re-roll resistance.** It gives up honest yield:
    * every one of k runs must pass, so the pass rate falls as p^k;
    * one rejection bars the pull request for good.
  * **The key is free to replace.**
    * Stickiness and the once-only holdout draw are keyed on the pull request number. An agent can close the pull request and open a new one.
    * The target never addresses close, reopen or successor pull requests.
    * Combined with the readable rejection reasons in IC-2, a rejected agent can read the reason, open a fresh pull request and get a fresh draw with no earlier rejection.
  * **A second path (unverified).**
    * A writer may be able to dispatch judge runs, inspect their output, and then cancel the run or choose which judge output the record job ingests.
    * The record job fetches the judge's files with `actions: read`, and the command takes `--patch ID` as input (line 1076).
    * That would let a writer pick a passing sample without any rejection being recorded.
* **Rationale & Recommendation**:
  * **Stick to more than the number.**
    * Make rejections stick to (source account, class, overlapping changed paths) over a window, not only to the pull request number.
    * Count a pull request closed unmerged after a rejection or a holdout draw against the bot's record and daily cap. Person accounts, which have no record, get the path-overlap key only.
    * A successor pull request from the same source on overlapping paths inherits holdout membership.
  * **Record every judge run.** Run judge and record in one run, with the record job set to always run. A judge run that was cancelled, failed or never recorded counts as a rejection.
  * **Trust only the number from dispatch.** Dispatch inputs carry only the pull request number, and everything else is recomputed. This is the gate's own "events are a doorbell" rule (`risk-gated-merge.md:630-632`).
  * **Costs.**
    * False positives when an agent legitimately splits or restarts work. These go to a person, which is the safe direction.
    * More state to keep per source.
    * Weaker protection for person accounts.
  * If ZO-4 / IC-4's deferral of sticky rejections is accepted, this applies when F8 is built.

### ZO-8: Two unreviewed-merge paths run side by side, and turning off native code-owner review ends docs-only without saying so - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 12-15` (Overview), `33` (stage 1), `133-137` (F7), `458-463` (Part F, Stage 1), `777-781` (NFR rollout)
* **Discrepancy Description**:
  * #41's docs-only class depends on "require review from code owners" at 0 approvals (`risk-gated-merge.md:499-518`).
  * Line 461 plans to turn native code-owner review off. After that, a docs-only pull request needs either a human or a gate class. The design never says that docs-only becomes a gate class.
  * The design does not say how stage 1 ("an owner who could approve every changed path") applies to paths that are deliberately unowned.
  * Until this is settled, two paths with different author rules run side by side.
* **Rationale & Recommendation**:
  * State that docs-only becomes a `merge-gate` rule class.
  * Define stage 1 for unowned paths.
  * Say which path governs docs-only during the overlap.

### IC-5: Judge and hold run in series, nothing wakes the gate when the judge finishes, and the pending status invites the review that removes the candidate - Severity: Major
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:** `Lines 316-318` (stage table rows 4 and 6), `464-476` (Part F stages 2, 4 and 6), `773-776` (NFR Latency), `1121-1124` (item 37)
* **Discrepancy Description**:
  * **Serial waits.** The hold starts only when every other stage has passed (line 318), which is after the judge. Time to merge is the scan interval, plus judge time, plus the hold, plus the re-run interval.
  * **No wake for the judge.**
    * The only wake defined is a scheduled re-run for pull requests whose status is a hold, and only if QF3 allows it (lines 1123-1124).
    * When the judge's artifact appears, nothing re-runs the gate. In a quiet repository the pull request waits for some unrelated event.
  * **The status drains candidates.**
    * While the judge runs, the status reads "waiting: needs a human review" (lines 775-776).
    * That invites the review that moves the pull request to the human path for good (lines 464-465).
    * The judge is off the critical path for the human path, but on the path to an unreviewed merge.
    * The status gains no blinding, because anyone can compute the public stages.
* **Rationale & Recommendation**:
  * **Run judge and hold in parallel.**
    * Start the hold when stages 1, 2 and 5 first pass for the patch identity, and run the judge during it.
    * Show "waiting: hold until T" for every pull request that passes the public stages.
    * At T, pass only if the permit (IC-2) is present and true; otherwise show "needs a human review".
    * One wake then covers both stages.
  * **Fallback.** If QF3 shows that a scheduled job cannot re-run the gate, re-run the gate's last run, or run #41's `merge-gate sweep` on a schedule (`risk-gated-merge.md:1307-1308`). Re-running a pinned required workflow is unverified.
  * **Costs.**
    * Held-out and rejected pull requests wait one hold length before anyone is invited to review them.
    * A judge slower than the hold fails closed, unless the hold is extended once.
    * Each open candidate costs sweep API calls.

### ZO-2: Measure the judge by replaying past pull requests before building a live shadow pipeline - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 129-132` (F6), `368-380` (Part D jobs), `447-449` (Part E, Shadow), `493-495` (Part G), `1053-1088` (FW-7), `1185-1187` (Verification)
* **Discrepancy Description**:
  * F6 measures agreement with the first decisive human review. That label already exists for past pull requests:
    * `reviewer outcomes` computes a first-review label at the revision first reviewed (`risk-gated-merge.md:571-581`; `cmd/reviewer/outcomes.go:416-420`);
    * F2 adds which rule stages each past pull request passed at that revision (line 112).
  * Part G already plans a k-run replay over a bounded sample when the judge's instructions change (lines 493-495).
  * Even so, the judge is measured only live, through scan, dispatch, judge, record, store and artifact, waiting for new pull requests to build up.
* **Rationale & Recommendation**:
  * A replay over one team repository's history answers the agreement, split-vote and cost questions as soon as FW-2's report exists. It uses the same `reviewer judge` code and needs no trusted workflows, store identity or artifacts.
  * Live shadow adds only behaviour on fresh pull requests and live canaries. Those matter once authority is close.
  * Make FW-7's first deliverable `reviewer judge` plus `reviewer judge report`, run by a maintainer over a stratified sample of past pull requests with canaries mixed in.
  * Build the live route with FW-9.
  * Revisions that were force-pushed away may not be fetchable (unverified). Count them as unknown, as `outcomes` does for a 404 (`risk-gated-merge.md:580-581`).

### ZO-3: The agent-loop judge rests on an unmeasured yield claim and needs provider work that no step lists - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 416-429` (Part E), `584-591` (AF-8), `616-622` (AF-10), `803-805` (Future Improvements), `973-995` (FW-5), `1055-1066` (item 28)
* **Discrepancy Description**:
  * **The rejection reason is unmeasured.**
    * AF-8 (one model call over the diff) is rejected because "the yield would be too low to certify a class".
    * Under D6 and AF-10, the judge never certifies a class on its own credit. It only narrows a class that already meets its target, so its yield affects how much of that class it lets through.
    * No measurement supports the claim.
  * **The single-call path already exists.** `laneb.Reviewer.Review` calls any provider with `JSON: true` and temperature 0 (`internal/laneb/review.go:84-94`).
  * **The agent loop needs provider work the plan does not list.**
    * The conversation interface is Gemini-only (`internal/model/converse.go:184-187`).
    * `ConvRequest` has no structured-output field (`internal/model/converse.go:81-92`).
    * So "structured output" (line 426) is new work.
  * **Item 28 may build a second loop.** The gateway already runs a tool loop with limits (`internal/workspace/gateway/gateway.go:233-259`, `:372-459`). Item 28's "the agent loop ... through `internal/gateway`" does not say whether it adds another.
  * **FW-5 reaches into a service still on trial.** It moves four packages out of a service whose ADR is still Proposed (`docs/adr/0029-add-a-hosted-workspace-service.md:4`, `:25-27`) and rewrites its rule tests (`internal/workspace/rules_test.go:20-25`, `:145-187`).
  * **Two Future Improvements exist only because of this choice:** navigation tools and a second conversation adapter.
* **Rationale & Recommendation**:
  * Start with one completion over the `CompareFiles` patch set, through `model.Provider` with JSON output, after the secrets scan (ADR-0012).
  * Read its pass rate from the ZO-2 replay.
  * Build the agent loop and FW-5 only if that report shows the single call rejects too much of a certified class.

### ZO-5: The seal, nonce, reveal job and early-reveal command serve no stated goal - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:**
  * CUJ 1 (`Lines 212-214`), the reveal job (`380`), Sealing (`410-412`), "What each person sees" (`504`) and the ADR-0047 row (`512`);
  * items 23 (`seal.go`, `1018-1025`), 24 (`reveal.go`, `1027-1037`) and 27 (`1051`).
* **Discrepancy Description**:
  * No goal from F1 to F9 needs a seal or a reveal.
  * `judge-<patch id>` already holds the k verdicts, with a creation time GitHub recorded before review, and the store is append-only.
  * The design accepts that repository readers can probably download those artifacts (lines 162-165, 196-200), so the seal protects little. IC-2 adds that the seal hashes inputs only, not verdicts.
  * The early-reveal command (line 504) appears in no FW step.
  * The reveal job is the only trusted job with `pull-requests: write`, and it amends ADR-0039.
* **Rationale & Recommendation**:
  * If showing verdicts after merge is for the requester (brief lines 785-786), make it a goal, and keep a plain reveal that copies the artifact's verdicts.
  * Drop the nonce and the seal. If a commitment before review is wanted, adopt IC-2's seal over the verdicts and the holdout bit instead.
  * Remove the early-reveal row until a step builds it.

### ZO-6: The score table is planned down to files although D8 makes it conditional, and the condition is missing from the build order - Severity: Major
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 145-148` (F9), `315` (stage table row 3), `483-484` (Part F, Stage 3), `486-492` (Part G), `832` (FW-10 row), items 40-44 (`1141-1175`)
* **Discrepancy Description**:
  * **The condition was dropped.** D8 says the score table comes last, "only if [rule classes] leave coverage the team wants" (brief lines 820-822). FW-10 depends on "FW-8, FW-6 history, a class certified" (line 832); the coverage condition is gone.
  * **The plan already fixes:**
    * the fitting library: InterpretML's Explainable Boosting Machine, with one-way tables;
    * a Python toolchain (`tools/refit/`) in a Go and TypeScript repository (see `docs/adr/0002-go-core-typescript-plugin.md`);
    * a JSON table format;
    * two Go packages, a gate file and ADR-0049.
  * None of this can be checked against data until FW-6 has history.
* **Rationale & Recommendation**:
  * Move F9 and FW-10 to Future Improvements or a follow-up design, with D8's trigger as the start condition.
  * Keep only what keeps that stage possible: stored feature vectors (F5) and a separate table file (lines 782-785).
  * FW-9 could shrink to its interface for the same reason.
  * Carry IC-8 into the follow-up.

### ZO-9: "The gate never reads the recorder" is inaccurate - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 46`, `297-300`, `434`, `469-474`, `1033`, `1105`
* **Discrepancy Description**:
  * Line 46 says the gate never reads the recorder, but the gate reads `judge-<patch id>` (lines 297-300, 469-474) and the scan's `holdout-<number>` (lines 1033, 1105).
  * Holdout membership travels in both artifacts (line 434).
* **Rationale & Recommendation**: Say "never reads the store", and carry membership in one artifact.

### ZO-10: Judge settings have two homes - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 348-349`, `937-941`, `1063`, `1079-1081`
* **Discrepancy Description**:
  * k, size limits, sampled share and canary rate are set in the target sheet (lines 348-349, 937-941) and also in `.review/judge.yaml` (lines 1079-1081).
  * The instructions live in `.review/judge/` (line 1063).
* **Rationale & Recommendation**:
  * Make the config file the single enforced source; the target sheet can cite it.
  * Use one judge location under `.review/`.

### ZO-11: "scan" names two things - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 371`, `975`, `1027`
* **Discrepancy Description**: "scan" names both the `reviewer scan` job (lines 371, 1027) and the secrets scanner that moves to `internal/scan` (line 975).
* **Rationale & Recommendation**: Rename one of them.

### ZO-12: The deploy-record step may duplicate GitHub's own deployment records - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Line 361`, item 15 (`960-965`)
* **Discrepancy Description**:
  * GitHub may already create deployment records for Actions jobs that declare `environment:` (unverified).
  * If so, a second record per deploy would break "previous successful deployment" (line 361).
* **Rationale & Recommendation**: Check this in FW-0 under QF5 before building item 15.

### ZO-13: "One revert detector" leaves a second detector in place - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Line 109` (F2), item 9 (`912-920`)
* **Discrepancy Description**: `risk/history` still matches the subject prefix `Revert "` (`cmd/reviewer/riskcmd.go:326-330`), and item 9 leaves it as is.
* **Rationale & Recommendation**: Route `risk/history` through the content-based detector, or drop "one" from F2.

### ZO-14: Item 3 is not needed - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** item 3 (`Lines 865-869`)
* **Discrepancy Description**: `Gather` already receives the base (`internal/laneb/gather.go:27`). It is called with `req.Base` at `internal/builtin/laneb.go:48`, so no change to `internal/builtin/laneb.go` is needed.
* **Rationale & Recommendation**: Remove item 3 and use the existing `base` parameter in item 2.

### ZO-15: The reuse of `scipfetch.Classify` and the gate's latency budget are overstated - Severity: Nit
* **Reviewer Lens:** `egm-zoom-out`
* **Affected Scope:** `Lines 469-472` (Part F, Stage 4), `773-774` (NFR Latency), item 35 (`1110-1113`)
* **Discrepancy Description**:
  * **The run lookup does not fit.**
    * `Classify` binds a run by `HeadSHA == sha && Event == "push"` (`internal/scipfetch/scipfetch.go:54`).
    * `ListWorkflowRuns` already filters by event and needs a head SHA (`internal/ghclient/stream.go:177-179`).
    * A record run on the default branch carries a default-branch SHA. Finding `judge-<patch id>` therefore needs another lookup, for example by artifact name (unverified).
  * **Item 35 repeats what exists.** Its event filter is already there.
  * **The latency line undercounts.** Lines 773-774 leave out the owners snapshot, the agent register, pause issues, the holdout artifact and the cap counts.
* **Rationale & Recommendation**:
  * Describe the lookup the gate will actually use.
  * Drop the event-filter part of item 35.
  * Recount the API calls against #41's 60-second budget (`risk-gated-merge.md:913-916`).

### IC-6: A stale ownership snapshot can still grant eligibility - Severity: Nit
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:** `Line 313` (stage table row 1), `458-463` (Part F, Stage 1), `689-694` (AF-19)
* **Discrepancy Description**:
  * Stage 1 grants eligibility from the reviewed snapshot and register at the base commit, with no live check.
  * Someone removed from a team stays eligible until a person regenerates the snapshot. So does a bot whose accountable person has left.
* **Rationale & Recommendation**:
  * Grant from the snapshot, but revoke live. The gate checks that the author, every pusher and each bot's accountable person hold write permission now, as the human path already does (`risk-gated-merge.md:638-640`; `CollaboratorPermission` is planned at `risk-gated-merge.md:1254`). A stale snapshot can then only narrow eligibility.
  * **Costs.** One to three more API calls within a budget of about six (see ZO-15 on the count). Someone who temporarily lacks write access loses eligibility, which is the safe direction.

### IC-7: The canary set is fixed and public, yet go-live requires catching all of it - Severity: Nit
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:** `Lines 443-445` (Part E, Canaries), item 29 (`1068-1072`), `1186` (Verification)
* **Discrepancy Description**: The canaries are a static, public defence against an author who adapts. Tuning the judge's instructions until the known set passes makes "100% caught" say little about new injections.
* **Rationale & Recommendation**:
  * After a person confirms them, add two kinds of live case to the canary pool:
    * `injection_attempt` rejections;
    * shadow disagreements where the first decisive review found a behaviour change the judge called safe.
  * Keep a rotating share in the store only.
  * **Costs.** Curation time. Private canaries cannot be reviewed in the public repository. Replay cost grows with the pool.

### IC-8: A person reads an uncapped list to accept each refit, and the cut-off is chosen and certified on the same holdout - Severity: Nit
* **Reviewer Lens:** `egm-inventive-catalyst`
* **Affected Scope:** `Lines 145-148` (F9), `264-272` (CUJ 7), `486-495` (Part G), `568-574` (AF-6)
* **Discrepancy Description**:
  * A person must read every newly qualifying pull request at each refit, with no cap. That trades refit frequency against reading time.
  * Cut-offs are "chosen at refit from held-out cases" and certified when "the class's holdout bound passes at the new cut-off". Choosing and testing on the same data makes the bound optimistic.
* **Rationale & Recommendation**:
  * Have the refit report run machine acceptance checks:
    * the one-way property, which exists already (line 1155);
    * the bound measured on a fresh window that was not used to pick the cut-off;
    * no newly qualifying pull request with a severe outcome;
    * the newly qualifying share under a cap.
  * The person then reads a bounded sample.
  * **Costs.** Fresh windows use up holdout cases, so refits are slower. The checks themselves need one careful review.
  * If ZO-6 is accepted, this belongs in the follow-up design.

## Unverified GitHub and cloud behaviour

The findings above depend on these points, which no reviewer could check:

* **Artifacts:**
  * artifact retention and expiry;
  * whether readers of the repository can download the trusted jobs' artifacts (QF7);
  * whether job outputs are readable.
* **GitHub Actions:**
  * whether jobs that declare `environment:` create deployment records;
  * whether an environment-scoped secret can be limited to default-branch trusted jobs;
  * whether a writer can cancel judge runs or choose which output the record job ingests;
  * whether a pinned required workflow can be re-run.
* **Repository state:**
  * whether force-pushed revisions can still be fetched;
  * whether the kill-switch variable is visible to readers.
* **Cloud:**
  * how GCS bucket retention locks behave;
  * who holds which role in the store's cloud project.
