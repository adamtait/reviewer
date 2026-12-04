<!-- SPDX-License-Identifier: MIT -->
# Goldfish Review Report

**Target:** `/home/user/workspace/reviewer/.claude/worktrees/risk-flywheel/docs/designs/data-flywheel.md` (`L1-L812`, Overview through Future Improvements). The Detailed Implementation Plan (`L813` onward) is out of scope. Findings cite lines after L812 only as evidence.

**Stage:** 7, Critic Review. Uninterrupted mode: one pass, no review loop. `Mode: REVIEW`. Date: 2026-11-29.

**Standard:** `/home/user/.claude/plugins/cache/egm/egm/0.1.1/resources/document_standards/feature-spec-standard.md`, used by the design and structural lenses. The style lens used no standard.

**Context given to every reviewer:**
- `docs/designs/risk-gated-merge.md` (the parent design)
- `docs/designs/briefs/data-flywheel-radar-lessons.md`
- `docs/designs/trials/risk-gated-merge-baseline.md`
- `docs/designs/briefs/data-flywheel-concepts_brief.md`

## Reviewer Status

| Reviewer | Status | Reported (Blocker / Major / Nit) | Reviewer's verdict |
| --- | --- | --- | --- |
| `egm-design` | completed | 2 / 19 / 12 | Not ready |
| `egm-structural` | completed | 1 / 14 / 5 | Does not pass the standard |
| `egm-style` | completed | 0 / 8 / 11 | No blockers |

Every reviewer completed on the first attempt, so none was retried.

**After deduplication:** 2 Blocker, 34 Major, 17 Nit. That is 53 findings from 72 reported. Findings raised by more than one lens name every lens that raised them. Where the lenses gave a shared finding different severities, this report keeps the highest and adds a severity note.

**Verification notes:**
- **Re-checked against the files by the synthesizer.** These citations support findings below:
  - `internal/laneb/gather.go:39-47`, `:66-67`
  - `internal/config/config.go:29`, `:89`
  - `internal/ghclient/stream.go:169`, `:177-179`, `:216`
  - `cmd/reviewer/outcomes.go:382-395`
  - `internal/workspace/assistant/tools.go:33-72`, `:368-386`
  - `docs/designs/briefs/data-flywheel-concepts_brief.md:719-721`, `:805`, `:809-822`
  - `feature-spec-standard.md:13-27`, `:38-39`
- **Design citations the reviewers found accurate** (not findings):
  - `internal/laneb/review.go:43-51`
  - `internal/model/clisub.go:91`
  - `cmd/reviewer/outcomes.go:307-311`
  - `cmd/reviewer/riskcmd.go:102`, `:319`, `:296-316`
  - `internal/ghclient/stream.go:122-134`
  - `internal/ghclient/client.go:377`
  - `deploy/gcp/main.tf:152`
  - `internal/scipfetch/scipfetch.go:51-56`
  - `internal/model/converse.go:184-187`
- **Unverified.** No reviewer could check claims about GitHub behaviour: artifact access, artifact and CI retention, issue permissions, push actors, auto-merge persistence, and token rate limits. The same applies to the cloud bucket's retention lock and versioning.

## Prioritized Findings (Blockers -> Major -> Nits)

### Blocker

#### DES-1. The judge artifact exposes verdicts and holdout membership to every repository reader before merge - Severity: Blocker
* **Reviewer Lens:** `egm-design`
* **Affected Scope:**
  * `L430-L434` (Part E, record)
  * `L410-L412` (Part D, Sealing)
  * `L197-L200` (QF7)
  * `L477-L479` (Part F, Holdout)
  * Contradicts `L129-L132` (F6), `L162-L165` (Non-Goals), `L206-L214` (CUJ 1) and `L497-L504` (What each person sees).
* **Discrepancy Description**:
  * The record job uploads `judge-<patch id>` "with the k verdicts, the coverage result, whether any earlier head of this pull request was rejected, holdout membership, and the seal's hash" (L433-L434). It does this in every mode, shadow included.
  * The design says people with read access "can probably download" these artifacts (L197-L199, L479). So verdicts and their closed-list reasons can be read before merge.
  * This contradicts three statements in the design:
    * the Non-Goal "A score or verdict shown before merge or close" (L162);
    * CUJ 1's "no score, no verdict" (L210-L211);
    * the visibility table.
  * The author's D5 amendment relaxed only holdout membership, not the verdict (`briefs/data-flywheel-concepts_brief.md:809-811`).
  * The seal hashes only the inputs (L410-L412), so it does not hide the verdict.
* **Rationale & Recommendation**:
  * **Why it matters:**
    * It reopens the oracle that AF-22 was rejected for: "once revealed the score becomes an oracle for later pushes" (L716-L717). A rejection reason tells the author's agent what to change.
    * It contaminates F6's only evidence, "agreement with the first decisive human review" (L131-L132), because a reviewer or their agent can read the verdict first.
  * **Recommendation:**
    * Keep per-run verdicts, reasons, coverage detail and membership in the store only.
    * Have the record job upload one combined result ("stage 4 passes and not held out") plus a commitment over (nonce, verdicts, membership, input hash). A held-out pull request then cannot be told apart from a judge rejection.
    * In shadow, upload no per-pull-request artifact, because no gate reads it before F8.
  * Whether artifacts in private repositories are readable is unverified (QF7).

#### ST-1. No Risks and Limits section - Severity: Blocker
* **Reviewer Lens:** `egm-structural`, `egm-design`
* **Affected Scope:** The whole range, `L1-L812`. The section belongs between Non-Functional Requirements (`L753-L785`) and `L787`.
* **Discrepancy Description**:
  * **What the standard requires:** the spec must "identify potential failure modes, security implications, scalability limits, and how they will be mitigated". Risks & Mitigations is a required area (`feature-spec-standard.md:23-27`, `:38-39`). The target has no such heading.
  * **What the parent does:** it has `## Risks and Limits (v1)` with a Risk / Effect / Mitigation table (`risk-gated-merge.md:925-940`).
  * **What the target does instead:** risk statements are scattered across Open Questions, Non-Goals, the NFRs and asides. Many have no mitigation or acceptance:
    * what the gate does when the recorder "fails loudly" (L127);
    * what a guessability gap triggers (L480-L482);
    * how long the `judge-<patch id>` artifact the gate depends on is kept (L316, L469-L474; unverified);
    * what happens when the pinned judge model is retired (L130);
    * the canary set going stale (L443-L445);
    * scan API cost, stated only as "bounded per run" (L771-L772).
* **Rationale & Recommendation**:
  * The design adds a model to the merge path and a store whose objects cannot be deleted. The section clearly applies, and its absence alone fails the standard.
  * Add `## Risks and Limits` as an H2 after the NFRs, as a Risk / Effect / Mitigation-or-acceptance table. Cover at least:
    * judge injection;
    * artifact readability (DES-1);
    * escaping sticky rejections and the holdout (DES-3);
    * a stale ownership snapshot (DES-11);
    * pause-issue tampering (DES-9);
    * the irreversible retention lock (DES-13);
    * the GitHub API quota shared with the review job (DES-16);
    * busy repositories stalling on base updates;
    * review labels written by agents (DES-8);
    * the chance that no learned stage ever certifies at team volume (DES-16).

### Major

#### DES-2. F1's guard leaves the guidance list and prompt directory under the pull request's control - Severity: Major
* **Reviewer Lens:** `egm-design`, `egm-structural`
* **Affected Scope:** `L103-L106` (F1), `L321-L332` (Part A)
* **Discrepancy Description**:
  * Part A reads each guidance file's contents at the base commit. The list of guidance paths (`guidance:`) and `laneB.promptDir` still come from `.review/config.yaml` in the checkout under review:
    * `internal/laneb/gather.go:39`
    * `internal/config/config.go:29`, `:89`
    * `internal/config/load.go:41`
    * `internal/builtin/laneb.go:51-56`
  * The code says so itself: "guidance paths come from a configuration file a pull request can change" (`internal/laneb/gather.go:66-67`).
  * A pull request can therefore:
    * point `guidance:` or `promptDir` at a file that already exists at base, for example one added earlier by an unreviewed docs-only merge;
    * delete entries, steering the model by leaving guidance out.
  * F1's check ("a pull request edits a guidance file") passes in every one of these cases.
* **Rationale & Recommendation**:
  * F1's goal ("cannot be steered by the pull request it reviews") is not met. The docs-only class the parent ships makes the two-step attack practical. The parent's never-allowlist covers only guidance paths already listed (`risk-gated-merge.md:506-508`).
  * Read the `guidance` list and `promptDir` from `.review/config.yaml` at the base commit, or skip the model lane when the pull request changes that file.
  * Add tests for an edit to the list and an edit to `promptDir`.
  * If neither change is made, narrow F1's wording to "guidance file contents".

#### DES-3. Sticky rejections and single holdout draws can be escaped, and a stale pass can be reused - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:**
  * `L126` (F5)
  * `L141-L143` (F8)
  * `L240-L243` (CUJ 4)
  * `L374`, `L389-L392` (Part D)
  * `L433-L434` (Part E)
  * `L469-L474` (Part F, Stage 4)
* **Discrepancy Description**: The gate finds `judge-<patch id>` by name. That artifact records whether an earlier head was rejected as of the time it was made. Three escapes follow:
  * **Force-pushing back to a passed patch.** Push patch P1 (it passes), push P2 (it is rejected), then force-push P1 again. The gate finds the old `judge-P1`, which says "no earlier rejection", and passes it. The hold may also count as already served, because it is keyed by patch identity (L318). This contradicts CUJ 4's "pushing again does not re-roll it".
  * **Opening a new pull request.** Rejections stick, and the holdout is drawn "once per pull request" (L126, L374). Closing the pull request and opening the same patch as a new one clears both. Membership can be read in artifacts (QF7), so an agent can see it was held out and retry.
  * **Inheriting another pull request's artifact.** The gate's checks (L472-L474) never compare the artifact's pull-request number. A second pull request with the same patch may inherit the first one's artifact.
* **Rationale & Recommendation**:
  * The design relies on these mechanisms for both injection resistance and blinding.
  * Key rejections and holdout draws by patch identity and author, as well as by pull-request number.
  * Have the gate use the newest record artifact for this pull request. Require its patch identity and pull-request number to match, and require it to be newer than the latest push.
  * Treat a new pull request from the same author with the same or an overlapping patch as a retry.
  * Add the close rate of held-out pull requests to the weekly guessability report.

#### DES-4. Stage 4's verdict is bound only to patch identity and pull-request number - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L305-L309`, `L316` (Stage ownership), `L427` (Part E), `L584-L591` (AF-8)
* **Discrepancy Description**:
  * Stage 4 is "Bound to: Patch identity, pull request number" (L316). A pass therefore carries across base updates even when either of these changes:
    * **The judge's instructions, category table or pinned model.** They are read "at the base commit" (L427), but nothing ties a pass to them.
    * **Code outside the patch that the judge read.**
  * The parent's G9 says: "A pass is bound to one head SHA, one base, and one policy commit. Any change to those revokes it" (`risk-gated-merge.md:156-157`). Stage 3 binds a table hash; stage 4 has no equivalent.
  * AF-8 was rejected because safety "depends on code outside the diff" (L588-L589), yet the binding ignores that code.
  * The brief's carry-over rule required that "no touched file changed on the base" (`briefs/data-flywheel-concepts_brief.md:554-558`). The design dropped that rule.
* **Rationale & Recommendation**:
  * Bind the stage-4 result to (patch identity, hash of the judge policy, model ID).
  * Re-judge when any file the judge read changes on the base; the judge's tool log gives that set. At minimum, re-judge when any touched file changes.
  * List the events that revoke a pass, as the parent does for G9.

#### DES-5. The version 1 holdout for rule-only classes has no path to the gate and cannot be blinded - Severity: Major
* **Reviewer Lens:** `egm-design`, `egm-structural`
* **Affected Scope:**
  * `L133-L137` (F7)
  * `L197-L200` (QF7)
  * `L210-L212` (CUJ 1)
  * `L278-L301` (diagram)
  * `L311-L319` (Stage ownership)
  * `L371-L375` (scan)
  * `L477-L482` (Holdout)
  * `L773-L774` (Latency)
* **Discrepancy Description**:
  * **No path to the gate:**
    * F7 requires "a holdout" for every live rule class (stages 1, 2, 5, 6, 7). Rule classes have no stage 4.
    * In the Technical Plan, the only artifact that carries membership is `judge-<patch id>` (L316, L433-L434), and the judge runs only for candidates and a sample.
    * QF7 mentions "the holdout and judge artifacts" (L198-L199). No holdout artifact appears in Part D, the stage-ownership table, the diagram's gate-reads list (L298-L299), Part F, or the latency bullet ("one small artifact for stage 4", L773-L774).
    * The out-of-scope plan adds `holdout-<number>` (L1033, L1105), which confirms the gap.
  * **No blinding:**
    * Eligibility for a rule class can be computed from public inputs: the policy file, snapshot, register, file list and CI state.
    * So a pull request that visibly passes them but shows "waiting: needs a human review" instead of "hold until" can be identified as held out.
    * D7's "blinded review verdicts" (`briefs/data-flywheel-concepts_brief.md:817-819`) and CUJ 1's claim therefore fail for rule classes.
* **Rationale & Recommendation**:
  * Every version 1 class is certified through the holdout, so the design must say who produces it and how it stays blind.
  * Add a holdout row to the stage-ownership table: producer, artifact name, binding, how the gate finds it, and what a missing artifact means.
  * Name the artifact in Part D, Part F, the diagram and the latency bullet.
  * State that rule-only classes certify on a post-merge audit, or on labels from a shadow period in which the gate posts nothing that reveals eligibility. Drop the blinding claim for them.

#### DES-6. Stage 6's hold start has no trustworthy source - Severity: Major
* **Reviewer Lens:** `egm-design`, `egm-structural`
* **Affected Scope:**
  * `L318` (Stage ownership, row 6)
  * `L475-L476` (Part F, Stage 6)
  * `L222-L224` (CUJ 2)
  * "Decision record" in rows 1, 2, 5 and 6 (`L313-L318`)
* **Discrepancy Description**:
  * The hold starts "When every other stage first passed for this patch identity", and that time is "Stored: Decision record" (L318).
  * "Decision record" is never defined, and the gate never reads the store.
  * In the parent, the decision record is a job summary plus a sticky comment that "is not proof, because any workflow can post as the same identity" (`risk-gated-merge.md:681-683`). The `merge-gate` status can also be forged (`:612-614`).
  * A forged earlier start time would shorten or skip the hold. If the gate instead recomputes the time on each run, it has no history to recompute from.
* **Rationale & Recommendation**:
  * The hold is the window in which a person can object.
  * Define the decision record.
  * Name the source of the first-pass time. Options:
    * the gate's own pinned-workflow runs, found by path, event and run ID, with a machine-readable output (whether the API exposes that output is unverified);
    * the time of a record-job artifact.
  * State what happens when the source is missing.

#### DES-7. The certification metric is undefined - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:**
  * `L61-L62` (Overview)
  * `L114-L119` (F3)
  * `L141-L148` (F8, F9)
  * `L269` (CUJ 7)
  * `L345-L349` (Part B)
  * `L491-L492` (Part G)
* **Discrepancy Description**:
  * **No definition of a miss.** All authority rests on "the holdout shows they meet the class's target" (L61-L62). The design never defines a miss for a blinded review verdict or a post-merge audit. The parent's only candidate, treating `changed-after-review` as "would have been wrong" (`risk-gated-merge.md:587-589`), is noisy and unaudited.
  * **Zero failures only.** "About 3 divided by the target when none fail" (L347) does not cover any failures.
  * **No population at a new cut-off.** F9's check, "the class's holdout bound passes at the new cut-off" (L148), refers to a cut-off that has never been live. No random holdout exists for the newly admitted band.
  * **Two near-identical terms.** "Holdout" (a random sample of eligible pull requests) and "held-out results" (a machine-learning test split, L269, L492) are different things.
* **Rationale & Recommendation**:
  * Without these definitions, no class can be shown to meet its target, and the target sheet cannot be checked.
  * Define in the design itself:
    * the failure event for each label type;
    * the statistic and confidence level;
    * how one or more failures are handled;
    * which population supplies cases at an untried cut-off, for example blinded reviews of pull requests that would have qualified.
  * Rename the machine-learning split, for example "test window".

#### DES-8. "Human" review labels may come from agents working under person accounts - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L129-L132` (F6), `L226-L234` (CUJ 3), `L464-L465` (Part F, Stage 2)
* **Discrepancy Description**:
  * Agents work from engineers' own accounts (`briefs/data-flywheel-concepts_brief.md:789-790`).
  * The only test in the code for a human review is "not a Bot and not the author" (`cmd/reviewer/outcomes.go:382-395`). As a result:
    * stage 2's "any human review" may be an agent's;
    * F6's "first decisive human review" may be one model compared with another;
    * D7's certifying "blinded review verdicts" may be produced by an agent.
  * The brief raised this (`:493-496`). The design does not address it.
* **Rationale & Recommendation**:
  * If the certifying evidence can come from the same kind of agent being judged, it does not measure what the target claims.
  * Accept certifying labels and F6 comparisons only from a named reviewer register with an attestation.
  * Report the share of reviews from accounts whose pull requests carry agent trailers.
  * Until provenance can be shown, make a post-merge audit by named people the default certifying label.

#### DES-9. People with write access, agents included, can lift a tripwire pause - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L245-L252` (CUJ 5), `L319` (Stage ownership, row 7), `L464-L467` (Part F, Stage 2)
* **Discrepancy Description**:
  * The design says a class "resumes only through a reviewed change to the policy file" (L251). But the gate reads open pause issues (L319, L465).
  * Anyone with triage or write access can close an issue or remove its label (GitHub permission behaviour unverified). An agent with write access could therefore lift the pause on its own class.
  * Separately, anyone who can open issues can open one that names a class. As a deny-wins rule that is acceptable, but the design does not say so.
* **Rationale & Recommendation**:
  * Count every pause issue authored by the trip job's identity and created after `resumed_at`, whether it is open or closed and whether or not it still has its label.
  * Have the trip job's daily check flag a pause issue the gate can no longer find.
  * State the policy on pause issues opened by others.

#### DES-10. Stage 1's "pusher accounts" has no data source and no open question - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L33` (funnel table), `L313` (Stage ownership, row 1), `L176-L202` (Open Questions)
* **Discrepancy Description**:
  * Stage 1 checks "the pull request's author and pusher accounts" (L313).
  * `TimelineEvent` carries no actor (`internal/ghclient/client.go:338-345`), and git author and committer fields can be forged.
  * Whether GitHub exposes who made each push is unverified, and QF1 to QF9 do not ask.
* **Rationale & Recommendation**:
  * Stage 1 is a rule stage the gate computes itself, so its inputs must exist.
  * Add the question to QF1 or QF3.
  * State a fallback. Options:
    * per-bot branch namespaces, with a ruleset that limits who may push to them;
    * "any commit not authored by the author account disqualifies", with its forgeability accepted.

#### DES-11. The ownership snapshot can go stale with no limit - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L458-L463` (Part F, Stage 1), `L689-L694` (AF-19)
* **Discrepancy Description**:
  * The gate's human path enforces ownership from `.review/owners-snapshot.yaml`, "so native code-owner review can be turned off without weakening review (D1)" (L460-L461).
  * Native review uses live team membership. A stale snapshot keeps someone who has left a team as an owner, so they and their agents keep stage-1 eligibility and approval power on those paths.
  * AF-19's only pro, "Never stale", names this cost.
  * The design sets no maximum age and no drift check, although the brief asked for one (`briefs/data-flywheel-concepts_brief.md:749`).
* **Rationale & Recommendation**:
  * As written, "without weakening review" does not hold.
  * Give the snapshot a maximum age, after which stage 1 and the human path fail closed.
  * Add a drift check off the merge path that opens a pause issue on a mismatch. It can use a person's token or an identity with organisation read access.

#### DES-12. QF1's "yes" answer would mean an unreviewed path already exists - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L181-L183` (QF1)
* **Discrepancy Description**:
  * The parent's Part 2 runs with 0 required approvals plus code-owner review (`risk-gated-merge.md:514-515`).
  * The baseline found that GitHub requests no review when the author is the only code owner (`trials/risk-gated-merge-baseline.md:140-144`). The case of a team that includes the author is untested (`:163-168`).
  * If QF1's answer is "yes", every pull request by a team member, and by that member's agent, already merges with no review wherever Part 2 is live. No funnel applies.
  * Until the human path enforces the snapshot, the design relies on native code-owner review as the backstop (D1). QF1 says only that it "holds up stage 1".
* **Rationale & Recommendation**:
  * State what follows from each answer.
  * On "yes", set required approvals back to 1 wherever Part 2 is live, and stop treating native code-owner review as a backstop.

#### ST-2. Statements about who holds store access contradict each other - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-design`
* **Affected Scope:**
  * `L158-L159` (Non-Goals)
  * `L319`
  * `L371-L380`, `L385-L391`, `L410` (Part D)
  * `L758-L760`, `L765-L767` (NFR)
* **Discrepancy Description**:
  * **Who writes.** NFR Security says "the record job holds the store identity" (L758-L759). But two other jobs also write:
    * the scan "stores each head's decision-time inputs ... draws holdout membership" (L372-L374);
    * the trip job copies CI results and deployments and writes store rows (L377-L378; row 7, "Pause issue; store row", L319).

    Neither job's permission list includes the store identity.
  * **Who stores the sealed inputs.** Sealing says "the record job stores them" (L410). The scan bullet says the scan does.
  * **Who reads.** NFR Privacy says the bucket is "readable by named maintainers only" (L767). But the trusted jobs read it for earlier rejections and holdout draws (L158-L159, L389-L391). The write identity is create-only (L760), so the workflows must have a read identity, and the design never names it.
* **Rationale & Recommendation**:
  * The store's integrity argument (sticky rejections, single draws) depends on knowing exactly who can write and who can read.
  * Add an access table to Part D: identity, the jobs that hold it, create and read rights, and binding.
  * Make NFR Security and Privacy match the table.
  * Name one writer of the sealed inputs.

#### DES-13. The locked retention policy conflicts with per-kind retention, erasure and the disappearance check - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:**
  * `L382-L400` (Part D, The store; What the store decides)
  * `L407-L408` (Record rules)
  * `L666-L671` (AF-16)
  * `L765-L767` (NFR Privacy)
* **Discrepancy Description**:
  * A locked bucket retention policy applies one minimum period to every object and cannot be shortened. This is unverified for the chosen provider; the design defers it to FW-0 (L396-L397).
  * The lock conflicts with three of the design's own statements:
    * **Per-kind retention.** "Each kind of record has a retention period" (L407-L408, L766).
    * **Erasure.** AF-16 was rejected because "Deleting personal data means rewriting git history" (L669). The chosen store cannot delete anything before the lock expires.
    * **The disappearance check.** The trip job checks that no object in the rejection and holdout streams "has disappeared" (L398-L400). When lifecycle rules delete expired objects, that check pauses every class.
  * If rejection records expire while a pull request is still open, the rejection stops sticking.
  * The bucket also specifies object versioning together with a retention policy (L382-L383). At least some versions of Google Cloud Storage's documentation said the two cannot be enabled on one bucket (unverified).
* **Rationale & Recommendation**:
  * State one retention period per bucket, or use separate buckets for record kinds that need different periods.
  * Exempt expected expiry from the disappearance check.
  * Say how rejections outlive retention.
  * Say how erasure requests are handled.
  * Add the versioning-plus-retention combination to FW-0.

#### DES-14. "No per-person record exists" is overstated - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L160-L161` (Non-Goals), `L406-L407` (Record rules), `L765-L766` (NFR Privacy)
* **Discrepancy Description**:
  * Logins become keyed hashes (L407). These are stable pseudonyms in every row, so any maintainer who can read the store can derive per-person counts. In a team of ten, the pseudonyms are easy to re-identify. That reopens what D2 closed (`briefs/data-flywheel-concepts_brief.md:802-804`).
  * The design does not say where the hashing key lives. If it were a repository secret, any writer could obtain it through a pull-request workflow on a same-repository branch (GitHub behaviour unverified).
* **Rationale & Recommendation**:
  * Store pseudonyms only for bot accounts, or rotate the key each period.
  * Hold the key in an environment restricted to the default branch and the jobs that write.
  * State the re-identification risk in the Privacy requirement.

#### ST-3. "Four workflows" conflicts with five jobs and with the gate's workflow-file filter - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-style`, `egm-design`
* **Affected Scope:**
  * `L187-L188` (QF3)
  * `L283-L289` (diagram)
  * `L368-L380` (Part D, Jobs)
  * `L416` (Part E)
  * `L469-L472` (Part F, Stage 4)
* **Discrepancy Description**:
  * L368 says "Four workflows", then lists five jobs: scan, judge, record, trip and reveal.
  * L416 calls judge and record "two jobs". Elsewhere they are workflows:
    * QF3 speaks of "a run of the judge workflow" (L188).
    * Stage 4 says the gate "lists runs of the record workflow, keeps only those of the expected workflow file" (L469-L470).
  * The out-of-scope plan puts all five jobs in one file, `flywheel.yml.tmpl` (L1045-L1049, L1083-L1086). If they share a file, two things break:
    * Filtering by workflow file cannot tell a record run from a scan, trip or reveal run.
    * Any job in a run can probably upload artifacts to that run, whatever its `permissions:` (unverified). The judge/record privilege split then does not establish who wrote the artifact.
* **Rationale & Recommendation**:
  * Stage 4's trust binding depends on this.
  * State how many workflow files there are and which jobs each holds. Say whether judge and record are separate workflows.
  * Use "job" and "workflow" consistently.
  * Restate the Stage 4 filter so it selects the record job, for example by artifact name plus workflow file, event, branch and conclusion.
* **Severity note:** Major from `egm-structural` and `egm-style`; Nit from `egm-design`.

#### ST-4. The architecture diagram draws the store feeding the gate and leaves out version 1 parts - Severity: Major
* **Reviewer Lens:** `egm-structural`
* **Affected Scope:** `L278-L301` (Overview of the parts)
* **Discrepancy Description**:
  * The left vertical line from STORE (L295-L296) ends on the `merge-gate` label (L297), so both arrows into the bottom row land on `merge-gate`.
  * The diagram therefore shows the store feeding the gate. That contradicts the label inside the store box ("never by the gate", L294), the Non-Goals (L157) and F5.
  * Missing from the diagram:
    * the refit command's read of the store;
    * the release listing and deploy step (Part C, F4, a version 1 item);
    * pause issues, which the trip job writes and the gate reads;
    * the holdout artifact (DES-5).
  * The right-hand column drifts across character columns (L290-L296).
* **Rationale & Recommendation**:
  * The diagram is a reader's first picture of the trust boundaries, and it shows the one data flow the design forbids.
  * Redraw it so that STORE feeds only the trusted jobs and the refit command, and only artifacts and pause issues reach `merge-gate`.
  * Add the release listing and deploy record, the pause issues and the holdout artifact.
  * Align the columns.

#### DES-15. The gate's call and latency budget is asserted, not shown - Severity: Major
* **Reviewer Lens:** `egm-design`, `egm-style`
* **Affected Scope:** `L773-L776` (NFR Latency), `L469-L474` (Part F, Stage 4)
* **Discrepancy Description**:
  * **The sentence contradicts itself.** "The gate stays within its budget of about six calls in 60 seconds, plus listing runs and downloading one small artifact" (L773-L774). The extra calls exceed the six.
  * **The design adds calls.** The parent's budget is "about 6 calls per evaluation" (`risk-gated-merge.md:913-916`). This design adds:
    * snapshot and register reads;
    * pause issues;
    * pusher identities;
    * daily-cap counts;
    * the hold start (DES-6);
    * a holdout artifact (DES-5);
    * a judge artifact;
    * later, the score table and the canary pause.
  * **Finding the artifact is harder than "listing runs".**
    * `ListWorkflowRuns` filters by `head_sha` (`internal/ghclient/stream.go:177-179`), and `scipfetch.Classify` binds on `HeadSHA == sha` (`internal/scipfetch/scipfetch.go:54`).
    * Record runs execute on the default branch, so their head SHA is the branch tip, not the pull request's head.
    * The gate must therefore scan recent runs and list each run's artifacts.
    * Listing is capped at 3 pages (`internal/ghclient/stream.go:169`, `:216`). Frequent scans can push an older pass artifact out of reach.
* **Rationale & Recommendation**:
  * List the gate's calls stage by stage.
  * Specify the artifact lookup, for example the repository-wide listing of artifacts by name. Whether that listing exists and returns the run's path and branch is unverified.
  * Measure latency in the G7 sandbox.
  * Reword L773 to give the real call count.
* **Severity note:** Major from `egm-design`; Nit from `egm-style` (the self-contradiction at L773).

#### DES-16. No cost, quota or yield estimates, and no rule for when to stop building - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:**
  * `L61-L62`
  * `L117-L119` (F3)
  * `L316` (row 4, trigger)
  * `L371-L375` (scan)
  * `L769-L772` (NFR Cost)
* **Discrepancy Description**:
  * **No cost figures.** There is no estimate of tokens per judge run, runs per week (k x (candidates + sample + canaries)), runner minutes, storage, or GitHub calls per hour. The brief had figures: 30 to 450 million tokens a week, and tens of thousands of calls a week per busy repository (`briefs/data-flywheel-concepts_brief.md:564-571`).
  * **No hourly bound.** "Bounded per run" (L772) sets none. The scan's frequency and "after the head stops changing" (L316, L774) are undefined.
  * **A shared quota.** The scan, trip, record, gate, review and risk jobs all draw on the repository's `GITHUB_TOKEN` rate limit (about 1,000 calls an hour, unverified). A busy scan could starve the review job and the gate. The gate fails closed, so pull requests would then wait for people.
  * **No yield estimate.** The brief's yields were about 0.5 to 6 labels a week, which means 50 to 600 weeks to reach 300 cases (`:323-329`).
  * **No rule to stop building.** F3's stop rule stops granting, not building. Version 1 still builds the recorder, the store and the shadow judge before anyone knows whether a learned stage could ever certify.
* **Rationale & Recommendation**:
  * Add a cost and quota table with its assumptions stated.
  * Set the scan frequency and an hourly API ceiling, with a reserve for the review job and the gate.
  * Define "after the head stops changing".
  * Add a rule for when to stop building: if the target sheet shows that no class can reach its case count within N weeks, work on the judge and the score stops.

#### DES-17. The judge's tools cannot show what changed, and its coverage check is self-reported - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L418-L434` (Part E, judge and record), `L436-L441` (What the judge is asked)
* **Discrepancy Description**:
  * **No view of the change.** The three tools read only the head commit:
    * `list_changed_files` returns path and status only (`internal/workspace/assistant/tools.go:368-386`);
    * `read_file` reads "at the commit" (`:46-53`).

    No tool returns the diff or the base version. Deletions and the "no-op" and "mechanical refactor" categories (L440-L441) cannot be judged.
  * **Coverage is self-reported.** The record job checks that the verdict names every file and hunk (L431-L432), not that the model read them.
  * **Withheld files.** The gateway withholds files its scanner flags (`docs/adr/0031-one-gateway-scanning-at-send.md:43-45`), yet a pass can still name a withheld file.
* **Rationale & Recommendation**:
  * The coverage rule is one of D6's conditions for putting a model on the merge path. As specified, it checks the model's claim, not its reading.
  * Give the judge the compare patches as untrusted data, or a tool that reads at the base commit.
  * Check from the judge's tool log that every changed hunk was returned.
  * Make the verdict "needs a person" automatically when a changed file is withheld.
  * The judge's standing under ADR-0012 and ADR-0033 is covered in ST-9.

#### ST-5. The early-reveal command is mentioned but never designed - Severity: Major
* **Reviewer Lens:** `egm-structural`
* **Affected Scope:** `L504` (What each person sees), `L718-L719` (AF-22)
* **Discrepancy Description**:
  * "Someone revealing early" uses "a command that writes an exposure row" (L504), and AF-22 says "early reveal is a recorded command" (L718-L719).
  * No Part defines the command. Undefined:
    * who may run it;
    * through which trigger;
    * whether the author or the author's agent may run it;
    * what an exposure row holds;
    * how leaving "the blinded set" is enforced.
  * The brief raised this: "Who asks and how are undefined, and the author's agent could ask, push and ask again" (`briefs/data-flywheel-concepts_brief.md:452-455`).
  * The out-of-scope plan does not create the command either.
* **Rationale & Recommendation**:
  * An undefined reveal path is a hole in the blinding that certification depends on.
  * Add a subsection under Part D or Part F that defines the command, who may call it, its trigger, and its effect on eligibility.
  * Otherwise, drop early reveal and list it under Future Improvements.

#### STY-1. The central rule says learning "only ever narrows" in some places and "widens" in another - Severity: Major
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L42-L44` (Overview), `L93-L94` (The Problem), `L145` (F9), `L533-L534` (AF-1)
* **Discrepancy Description**: These statements conflict:
  * L44: "Neither learned stage can make a pull request eligible on its own."
  * L94: learned parts "only ever narrow what rules already allow".
  * L533-L534: learning "narrows or ranks inside rule-defined classes and never grants alone".
  * F9's heading (L145): "The score widens what rules allow, inside a class."

  The reader has to work out that a scored class may declare a wider allowlist than any rule class could be certified for, while the score itself only removes pull requests from inside it.
* **Rationale & Recommendation**:
  * This is the design's main idea, so it should be stated once and used consistently.
  * State the relationship near L41. Suggested text: "A scored class may list more paths than any rule class could be certified for. Inside that list, the score only removes pull requests at or above the cut-off. No learned stage admits a pull request that the class's rule stages reject."
  * Retitle F9 to match, for example "A score lets a class cover more than rules alone could certify."

#### ST-6. AF-2's "Rejected by author" contradicts the linked decision record, and D8's condition is dropped - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-design`
* **Affected Scope:** `L536-L542` (AF-2), `L61-L62` (Overview), `L145-L148` (F9)
* **Discrepancy Description**:
  * **The cited response is not a rejection.** AF-2 ("Rules only, permanently") is "Rejected by author: rule-based systems 'have a part ... but also have limits' (response 3)." The linked brief says: "Response 3 says rule-based systems 'have a part ... but also have limits'; that is not a rejection of Alt-F1" (`briefs/data-flywheel-concepts_brief.md:719-721`). Alt-F1 is the rules-only option (`:728`).
  * **D8's condition is missing.** D8 keeps rules-only open: "the score table comes last, after rule classes, and only if they leave coverage the team wants" (`:820-821`). The Overview ("first the classifier as a veto, then the score table", L61-L62) and F9 drop the "only if".
* **Rationale & Recommendation**:
  * The standard forbids attributing a rejection without a link that supports it (`feature-spec-standard.md:19-21`). Here the link says the opposite.
  * Relabel AF-2 "Not chosen" and give a technical reason, for example: classes such as test-only cannot be certified from paths alone, so coverage stays near the pilot's 3.2%. Otherwise, cite a recorded decision that rejects it.
  * Add D8's condition to the Overview and to F9.

#### DES-18. The requester's "confidence number" is neither delivered nor dropped - Severity: Major
* **Reviewer Lens:** `egm-design`, `egm-style`
* **Affected Scope:** `L2` (title), `L17-L20` (Overview), `L169-L170` (Non-Goals), `L807-L808` (Future Improvements)
* **Discrepancy Description**:
  * The title is "Data flywheel for risk and confidence". The Overview restates the ask as "risk and confidence numbers that work on installation" (L18).
  * No goal produces a confidence number. The only related Non-Goal excludes the confidence of individual findings (L169).
  * The brief flagged this gap (`briefs/data-flywheel-concepts_brief.md:607-609`).
  * "Flywheel" appears only in the title. The body calls the idea "The data loop" (L46).
* **Rationale & Recommendation**:
  * A reader cannot tell whether a requested deliverable is in scope.
  * Say what "confidence" maps to, for example the per-class upper bound from the holdout. Otherwise, list it as a Non-Goal and tell the requester.
  * Use the body's term in the title, or define "flywheel" once.

#### ST-7. The Problem presents a non-team pilot's numbers as evidence about this team - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-design`, `egm-style`
* **Affected Scope:** `L66-L72`, `L77-L83` (The Problem)
* **Discrepancy Description**:
  * **What the section says.** Agents write over 90% of "this team's" pull requests, and "a person reads every one". It then cites a pilot of 467 merges in which 3.2% would qualify and 1 was reverted.
  * **What the linked trial says.**
    * The repositories measured "are not the team's" (`trials/risk-gated-merge-baseline.md:5-7`).
    * Each has a single human author, and no pull request was approved by a human (`:28-32`). All 467 are `no-review` (`:48-49`).
  * **Effect.** The 467 outcomes are unreviewed merges, the kind of label L77-L79 says "mostly do not exist". The pilot's 17% hotfixed and 27% modified-later rates (`:46`) are left out.
  * **Unattributed team figures.** The team figures are the requester's reports, stated here as fact. The parent attributes them ("The requester reports", `risk-gated-merge.md:12`). "About half could merge" also drops "eventually" from its source (`briefs/auto-merge-hypothesis.md:21`).
* **Rationale & Recommendation**:
  * Say that the pilot covers non-team, single-author, unreviewed repositories. Present its revert count as outcomes without review.
  * Attribute the team figures to the requester.
  * Mark the team figures as pending PR-60 on a team repository.
* **Severity note:** Major from `egm-structural`; Nit from `egm-design` and `egm-style`. Kept at Major because the section's argument rests on these figures.

#### ST-8. CUJ 2's "tests-only" rule class contradicts The Problem and the parent design - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-design`, `egm-style`
* **Affected Scope:** `L216-L224` (CUJ 2), `L70-L72` (The Problem), `L455-L457` (Part F)
* **Discrepancy Description**:
  * CUJ 2 certifies "tests-only in `pkg/`" with stages 1, 2, 5, 6 and 7, so with no judge.
  * The Problem says test-only classes "were ruled out because a rule cannot tell from paths alone whether such a change alters behaviour" (L71-L72).
  * Part F says ruled-out classes "return only by name, with a reason and a target" (L456-L457). CUJ 2 gives neither.
  * The Problem's paraphrase is also inaccurate. The parent gives a reason per class, and test-only was ruled out because "the test suites are not yet trusted" (`risk-gated-merge.md:192-197`).
* **Rationale & Recommendation**:
  * The only worked example of a version 1 unreviewed merge uses a class the document says rules cannot certify.
  * Fix the example in one of three ways:
    * use a class the parent allows (docs-only);
    * add stage 4, with the reason and the target;
    * explain why the class is acceptable now, for example because Go `_test.go` files are not linked into production binaries.
  * Correct L71-L72 to the parent's per-class reasons.
* **Severity note:** Major from `egm-structural`; Nit from `egm-design` and `egm-style`.

#### STY-2. The Overview states conditional or ambiguous facts as settled - Severity: Major
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L12-L15`, `L26`, `L59` (Overview)
* **Discrepancy Description**:
  * **L13-L14.** "That design ships ... a docs-only merge class enforced by GitHub's own settings". But the parent is "Status: Proposed". Its docs-only class "ships only if a sandbox test shows ..." (`risk-gated-merge.md:29-30`) and is "used only after Q1 and Q2 pass" (`:1002`).
  * **L59.** Version 1 item 7, "Rule-only unreviewed merges through `merge-gate`", has no condition. Yet F7's check depends on G7, and QF2 says "its sandbox test has not run" (L185).
  * **L26.** "Neither lets a learned part approve alone" is ambiguous. The radar-lessons brief marks RADAR's agent as used to reject. It marks GreenLight's model verdict as the deciding grant inside its rule-defined cohort (`briefs/data-flywheel-radar-lessons.md:33`, `:81-82`).
* **Rationale & Recommendation**: The Overview tells a reader what already exists, so it must not overstate. Suggested text:
  * L13-L14: "That design proposes an advisory risk record, a docs-only merge class enforced by GitHub's own settings (used only if its sandbox tests pass), and `reviewer outcomes` (first version built)."
  * L59: "Rule-only unreviewed merges through `merge-gate`, if the pinned-workflow test passes (QF2)."
  * L26: "In both, rule stages bound every learned stage. RADAR's review agent can only reject; GreenLight's model verdict grants, but only for authors in its cohort and after its exclusions."

#### DES-19. F2 credits the wrong command, and its check depends on labels that do not exist yet - Severity: Major
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L107-L113` (F2), `L336-L343` (Part B)
* **Discrepancy Description**:
  * **Wrong command.** F2 says "`reviewer outcomes` anchors the history window at each pull request's merge base, treats a capped history read as incomplete" (L107-L108). Part B gives both properties to `reviewer risk` (L341-L343; `cmd/reviewer/riskcmd.go:102`, `:296-316`).
  * **Labels that do not exist yet.**
    * F2 reads risk labels "from its hidden list" (`<!-- rv:risk-labels -->`). That list exists only on pull requests where `reviewer risk` already ran, so a team repository that just enabled it has almost none.
    * F2's check ("each `risk/` label's rate of later problems") therefore needs labels recomputed for past pull requests at their merge base. F2 never says so.
* **Rationale & Recommendation**:
  * Credit the window and the cap to `reviewer risk`.
  * State that per-label rates come from a backfill computed at each merge base, and that the hidden list serves only pull requests opened after `reviewer risk` was enabled.

#### ST-9. "Changes to recorded decisions" is incomplete - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-design`
* **Affected Scope:** `L506-L513` (Changes to recorded decisions), `L145-L148` (F9), `L418-L425` (Part E)
* **Discrepancy Description**:
  * **Missing rows:**
    * **ADR-0049, the score table.** The out-of-scope plan creates it (L1171).
    * **The reversal of a parent Non-Goal.** The parent says "Merging by risk score ... only after it passes a recall test on a corpus of known-bad pull requests" (`risk-gated-merge.md:175-177`, `:966-967`). F9 certifies on a holdout bound instead. The brief flagged this (`briefs/data-flywheel-concepts_brief.md:587`).
    * **ADR-0012.** ADR-0031 says "ADR-0012 stays in force for the command-line tool" (`docs/adr/0031-one-gateway-scanning-at-send.md:28-29`). The judge is a `reviewer` command-line command that uses the workspace gateway.
    * **ADR-0033.** It says "The command-line tool goes on using `Provider`", and that the decision should be revisited if the command-line tool "needs streaming or tools" (`docs/adr/0033-conversation-interface-beside-provider.md:38-39`, `:80`). The judge's agent loop uses the conversation interface.
  * **Missing column.** The table has no "When" column, which the parent has (`risk-gated-merge.md:944`).
  * **Placement.** The section is an H3 inside the Technical Plan. The parent makes it an H2 (`:942`).
* **Rationale & Recommendation**:
  * Add the missing rows.
  * Record in ADR-0048 how the judge stands under ADR-0012 and ADR-0033.
  * Add a "When" column giving the FW step.
  * Promote the section to H2, after Risks and Limits.
* **Severity note:** Major from `egm-structural`; Nit from `egm-design` (the parent Non-Goal reversal).

#### ST-10. Open Questions omit one dependency, an unverified cloud premise and the sandbox mapping - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-style`
* **Affected Scope:** `L176-L202` (Open Questions), especially `L178-L179` and `L197-L200`; `L394-L397` (Part D)
* **Discrepancy Description**:
  * **QF7 names nothing.** The section says "Each names the work it holds up" (L178), but QF7 (L197-L200) names no work.
  * **No sandbox step is named.** "Statements about GitHub behaviour are unverified until the named sandbox step has run" (L178-L179), yet no question names a sandbox step. Cloud behaviour is not covered at all.
  * **The retention lock is not a question.** Sticky rejections and single holdout draws depend on the bucket's locked retention stopping administrators from deleting objects. L396-L397 says this is "unverified until FW-0 checks it", yet it is not an Open Question.
* **Rationale & Recommendation**:
  * Give QF7 a "Holds up" clause, naming at least F7's holdout.
  * Add an Open Question for the retention lock that holds up F5 and F8.
  * Name the FW-0 step for each question, and extend L178-L179 to cover cloud behaviour.
* **Severity note:** Major from `egm-structural`; Nit from `egm-style`.

#### STY-3. Measurements and commitments that name no threshold or action - Severity: Major
* **Reviewer Lens:** `egm-style`. `egm-structural` and `egm-design` cite the same examples under ST-1.
* **Affected Scope:**
  * `L127` (F5)
  * `L162-L165` (Non-Goals)
  * `L199-L200` (QF7)
  * `L480-L482` (Part F, Holdout)
  * `L511` (ADR-0046 row)
* **Discrepancy Description**:
  * Three measurements name no result that changes anything, and no one who acts on it:
    * "how guessable it is gets measured" (L165);
    * "measures how guessable membership is; the answer says how many people could look" (L199-L200);
    * "a gap suggests reviewers can tell them apart" (L482).
  * F5 promises that the recorder "fails loudly when it falls behind" (L127, repeated at L511). "Behind" and "loudly" are undefined, and F5's check does not test this.
* **Rationale & Recommendation**:
  * A measurement with no decision attached commits the design to nothing. Give each one a threshold and an action.
  * For L482, for example: "if the gap on any measure exceeds the limit set in the target sheet, that class's holdout verdicts stop counting toward certification."
  * For F5, for example: "opens an issue when an open pull request's current head has gone unrecorded for more than X hours (set in the target sheet)". Add that case to F5's check.

#### ST-11. Most "Rejected by author" reasons cannot be traced, and some give no reason - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-design`, `egm-style`
* **Affected Scope:** `L517-L522` (Alternatives introduction); reasons at `L573`, `L580`, `L590`, `L598`, `L606`, `L614`, `L632`, `L640`, `L654`, `L664`, `L671`, `L678`, `L734` and `L749`
* **Discrepancy Description**:
  * **The third drafting choice is missing.** The introduction defines "Rejected by author" as a decision in D1 to D8 or one of "the three choices made while drafting" (L520). The design names only two drafting amendments: D3 (L647) and D5 (L163, L199). The brief records only those two (`briefs/data-flywheel-concepts_brief.md:805`, `:811`). The third is never identified.
  * **Thirteen options cite no decision.** AF-6, AF-8, AF-9, AF-9b, AF-9c, AF-11, AF-12, AF-14, AF-15, AF-16, AF-17, AF-24 and AF-26 carry no D-number or drafting reference.
    * AF-8 goes against the lenses' lean in the brief (`:745`), and no decision is recorded.
    * AF-14 cites response 7. That response records the author assuming Apps are available, not rejecting one (`:793-794`).
  * **Some give no reason:**
    * AF-12 (L640) and AF-16 (L671) say only "Rejected by author."
    * AF-7 (L580) says only "Not chosen for the versions this design covers".
    * AF-9c (L614) says "as AF-9b".
    * AF-15 (L664) names the chosen option instead of a trade-off.
  * **AF-16's con applies to the chosen store.** Personal data that cannot be deleted is equally true of the locked bucket (DES-13).
* **Rationale & Recommendation**:
  * The standard requires "concrete technical or scope trade-offs" and forbids unlinked attribution (`feature-spec-standard.md:19-21`).
  * Name the three drafting choices, with their date and what each settles, or drop the clause.
  * Give every rejection a one-line trade-off.
  * Use "Not chosen" where no recorded decision exists.
  * Reconcile AF-16 with DES-13.
* **Severity note:** Major from `egm-structural` and `egm-design`; Nit from `egm-style` (the bare rejections).

#### ST-12. No Terms section; stage 4 has two names; core terms are overloaded or undefined - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-style`, `egm-design`
* **Affected Scope:** The whole range. Main lines: `L33-L39` against `L311-L319`; `L36`, `L46`, `L58`, `L61`, `L118`, `L127`, `L130`, `L208`, `L212-L213`, `L232`, `L260`, `L269`, `L299`, `L315`, `L374`, `L414`, `L491`, `L582`.
* **Discrepancy Description**:
  * **Stage 4 has two names.**
    * It is the "change classifier" in the funnel table, the Overview, F6, F8 and the AF heading (L582).
    * It is "the judge" in the CUJs, the stage-ownership table ("4 Judge (F8)", L316), Part E and the diagram.

    Nothing connects the two names until Part E.
  * **Stage labels differ between the two tables.** "Exact-commit checks" against "Exact commit"; "Visible hold before the merge..." against "Hold".
  * **"Record" has at least six meanings:**
    * risk record (L121);
    * measured record for bots (L33, L219);
    * decision record (L313-L318);
    * sealed record (L213, L380);
    * record job (L430);
    * recorder (L46).
  * **Resulting contradictions:**
    * L46 says the gate never reads "a recorder", yet the gate reads the record job's artifact (L299, L469-L474).
    * CUJ 1 says "the recorder posts the sealed record" (L212-L213), but Part D gives that job to reveal (L380).
  * **Terms undefined, or used before they are defined:**
    * holdout (L61);
    * canaries and k (L130); canaries are explained only at L443, and k never;
    * N (L269);
    * tier, in two senses (L232, L491);
    * weak label (L260);
    * "(no reach)" (L315);
    * candidate (L130, L374);
    * certified class;
    * authority (L20).
  * The brief asked for a Terms section (`briefs/data-flywheel-concepts_brief.md:603-611`). The parent has one (`risk-gated-merge.md:205`).
* **Rationale & Recommendation**:
  * The standard requires that a fresh reader can follow the proposal (`feature-spec-standard.md:8-11`).
  * Add `## Terms` after Non-Goals.
  * Use one name for stage 4, for example "judge", and note "change classifier" once at L36.
  * Use the same stage labels in both tables.
  * Define these terms:
    * recorder (or drop the word);
    * record job;
    * store;
    * sealed record, decision record and measured record;
    * candidate;
    * both senses of tier (or rename one);
    * certified class;
    * holdout, canary, k and N;
    * weak label;
    * authority;
    * pause issue and kill switch.
  * In CUJ 1, make "the reveal job" the subject.
* **Severity note:** Major from `egm-structural` and `egm-style`; Nit from `egm-design`.

#### ST-13. Outside identifiers are used before they are defined, or never defined - Severity: Major
* **Reviewer Lens:** `egm-structural`, `egm-style`
* **Affected Scope:**
  * "D1 to D8": `L163`, `L199`, `L303`, `L461`, `L510`, `L518`, `L534`, `L565`, `L621`, `L647`, `L687`, `L694`, `L718`, `L726`
  * "response N": `L534`, `L542`, `L653`, `L707`, `L714`
  * "as amended (while drafting)": `L163`, `L199`, `L647`
  * FW-0 and FW-1: `L397`, `L777`
  * "inventory L10": `L808`
  * Unlinked files: `L792-L793`
* **Discrepancy Description**:
  * **D-numbers.** They appear from L163, but their source is first explained at L517-L519. ADR-0045's row reads "A model may sit on the merge path only as D6 states" (L510), so the design's central amendment exists only in the brief.
  * **"Response N".** It is never defined, and it is ambiguous: the brief has two numbered response lists (`briefs/data-flywheel-concepts_brief.md:765-779`, `:781-794`).
  * **"As amended while drafting".** This is drafting history inside normative text.
  * **FW-0 and FW-1.** They are defined only after L813, outside the range a reader is pointed to first.
  * **"(inventory L10)".** It points to a row in `docs/designs/briefs/data-flywheel-inventory.md` without a link.
* **Rationale & Recommendation**:
  * Add a short "Decisions this design rests on" list that restates D1 to D8 in one line each. Restate D6's wording in Part F or in the ADR-0045 row.
  * Quote each "response N" inline, or add a key naming the brief section.
  * State the current decision, without "as amended".
  * Write "the sandbox step (FW-0, Detailed Implementation Plan)".
  * Link the inventory row.

#### STY-4. Numeric claims in The Problem lack a source or a confidence level - Severity: Major
* **Reviewer Lens:** `egm-style`, `egm-structural`, `egm-design`
* **Affected Scope:** `L80-L83` (The Problem), `L347` (Part B)
* **Discrepancy Description**:
  * **"About half wrong."** "Labels made by tracing fixes back to earlier changes are about half wrong in published checks" has no citation, and "checks" is plural. The only source in the repository is one study, Herbold et al. (cited at `docs/designs/briefs/data-flywheel-inventory.md:136-138`). That study measured misidentified bug-fix commits.
  * **"About 300 clean cases."** "Showing a miss rate below 1% needs about 300 clean cases" drops its source's qualifiers, "at 95% confidence ... per class" (`risk-gated-merge.md:714-715`). L347 also omits the confidence level.
  * **"For years."** "A repository with a few merges a month does not reach that for years" is vague.
* **Rationale & Recommendation**:
  * These figures carry the case against a score alone.
  * Cite the study, and narrow the claim to what it measured.
  * Add "at 95% confidence, per class" at L82 and L347.
  * Give a worked figure, for example "at 10 eligible merges a month, about 2.5 years".
* **Severity note:** Major from `egm-style`; Nit from `egm-structural` and `egm-design`.

### Nit

#### STY-5. GreenLight's `shadow` default contradicts the linked brief - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L404-L405` (Part D, Record rules)
* **Discrepancy Description**:
  * The target says "(GreenLight's table defaults it to false, meaning authoritative)".
  * The linked brief says the flag "has no default value" (`briefs/data-flywheel-radar-lessons.md:94-95`).
  * Only an unlinked file supports the target's version: `docs/designs/briefs/data-flywheel-goldfish-findings-round2.md:724-726`, which says the column is `DEFAULT false` and the writer sets none.
  * The upstream GreenLight source is unverified.
* **Rationale & Recommendation**: Cite this inline (the writer sets no default; the table column defaults to false), or correct the brief.

#### DES-20. The conversation interface offers no structured output or temperature - Severity: Nit
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L426-L428` (Part E)
* **Discrepancy Description**: The design says "The model must answer with the verdict as structured output", but `ConvRequest` has neither a structured-output field nor a temperature field (`internal/model/converse.go:81-92`).
* **Rationale & Recommendation**:
  * Say that structured output is new adapter work.
  * State how variation across the k runs is controlled, given the provider's default temperature.

#### DES-21. Deployment records and incident issues can be forged, and deploy contents mishandle rollbacks - Severity: Nit
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L254-L262` (CUJ 6), `L359-L364` (Part C)
* **Discrepancy Description**:
  * Any writer, agents included, can create deployment records and incident issues. AF-25's con, "forged events would become forged labels" (L740), applies to the chosen route too.
  * "Commits since the previous successful deployment" (L361-L362) gives the wrong contents for rollbacks and for redeploys of older refs.
* **Rationale & Recommendation**:
  * State who may create each, and either accept the forgery risk or mitigate it.
  * Define deploy contents for rollbacks and redeploys.

#### DES-22. CUJ 2 depends on auto-merge surviving failing gate runs - Severity: Nit
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L222-L224` (CUJ 2)
* **Discrepancy Description**: CUJ 2 assumes auto-merge stays enabled through the gate's failing "waiting: hold" runs. The parent marks that unverified (`risk-gated-merge.md:624-625`).
* **Rationale & Recommendation**: Add the question to QF2 or QF3.

#### DES-23. CUJ 5's "never qualifies again" refers to a pull request that has already merged - Severity: Nit
* **Reviewer Lens:** `egm-design`
* **Affected Scope:** `L251-L252` (CUJ 5)
* **Discrepancy Description**: A reverted pull request has already merged. "Never qualifies again" presumably means that a reland with the same patch identity never qualifies.
* **Rationale & Recommendation**: Say so.

#### STY-6. "Anyone can check the posted record" overstates who can check it, and for how long - Severity: Nit
* **Reviewer Lens:** `egm-style`, `egm-design`
* **Affected Scope:** `L410-L412` (Part D, Sealing)
* **Discrepancy Description**:
  * The hash sits in an artifact that probably only repository readers can download (QF7).
  * The check stops working once the artifact expires.
* **Rationale & Recommendation**:
  * Write "Anyone who can read the record run's artifact can check ...".
  * State how long the artifact is kept, or where the commitment is kept for later checks.

#### STY-7. CUJ 4's repository-wide stage-4 pause has no counterpart in Part F - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L243` (CUJ 4), `L443-L445` (Canaries), `L464-L467` (Part F, Stage 2)
* **Discrepancy Description**: CUJ 4 and Canaries describe "a pause on stage 4 for the repository". Part F's Stage 2 describes pauses only by class or by repository.
* **Rationale & Recommendation**: Add the stage-scoped pause to Part F.

#### ST-14. F1 and Part A wording does not match the code, and some citations are loose - Severity: Nit
* **Reviewer Lens:** `egm-structural`, `egm-style`, `egm-design`
* **Affected Scope:** `L103-L106` (F1), `L325-L329` (Part A), `L424` (Part E), `L510` (ADR table)
* **Discrepancy Description**:
  * **F1 and the code disagree.** F1 says prompt files are "read at the base commit, or the lane refuses to run when the pull request changes them". Today the lane ignores a changed prompt override and uses the embedded default (`internal/laneb/review.go:250-255`), which is neither. Part A (L328-L329) takes the base-version route and does not refuse.
  * **Part A assumes GitHub.** It reads guidance "through the contents API", but the model lane also runs locally (`--staged`) without GitHub.
  * **The tools citation is too wide.** `internal/workspace/assistant/tools.go:33-72` spans five tools; the text names three (at L36-L43, L46-L53 and L69-L71).
  * **A line-number citation will drift.** `risk-gated-merge.md:902` points into a document whose line numbers will change.
* **Rationale & Recommendation**:
  * Drop "or the lane refuses to run ..." from F1, or describe the current fallback.
  * Say how the local path reads base guidance.
  * Narrow the tools citation.
  * Cite the parent by section: "Non-Functional Requirements, 'No model call happens anywhere on the merge path'".

#### ST-15. Identifier gaps and ordering - Severity: Nit
* **Reviewer Lens:** `egm-structural`, `egm-style`, `egm-design`
* **Affected Scope:** `L181-L202` (Open Questions), `L600` and `L609` (AF-9b, AF-9c), `L455-L484` (Part F)
* **Discrepancy Description**:
  * Open Questions skip QF4 and QF8 without explanation.
  * AF-9b and AF-9c are not variants of AF-9 (one model call first, then the agent), yet they carry its number.
  * Part F covers the stages in the order 1, 2, 4, 6, Holdout, 3, with no bullet for stage 5.
  * The bold lead-ins in Open Questions end differently: period, comma, colon, or nothing.
* **Rationale & Recommendation**:
  * Renumber the questions, or note which IDs were retired.
  * Give AF-9b and AF-9c their own numbers.
  * Order Part F by stage number, or say why not.
  * Use one lead-in style.

#### ST-16. Additional Resources does not match the body and has no links - Severity: Nit
* **Reviewer Lens:** `egm-structural`, `egm-style`
* **Affected Scope:** `L789-L797`, `L808`
* **Discrepancy Description**:
  * L797 lists ADR-0012, 0033 and 0040, which the in-scope body never cites. It leaves out ADR-0008 (L740) and ADR-0010 (L768), which the body does cite.
  * No ADR is linked.
  * "Its baseline trial" (L796) and "Round 1's brief, both findings files, the hypothesis and the data inventory" (L792-L793) are not linked, although the files exist under `docs/designs/briefs/`.
* **Rationale & Recommendation**:
  * Make the ADR list match the body. If ST-9 is fixed, the body will cite ADR-0012 and ADR-0033.
  * Link each ADR (`../adr/NNNN-*.md`) and each named brief.

#### ST-17. Additional Resources and Future Improvements sit under Non-Functional Requirements - Severity: Nit
* **Reviewer Lens:** `egm-structural`
* **Affected Scope:** `L789`, `L799`
* **Discrepancy Description**: Both are H3 headings after `## Non-Functional Requirements` (L753), so the heading tree makes them children of the NFRs. The parent has the same pattern (`risk-gated-merge.md:952`, `:961`).
* **Rationale & Recommendation**: Promote both to H2.

#### STY-8. Unsourced or vague claims in Alternatives - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L553-L555` (AF-4), `L587` and `L590` (AF-8), `L685` (AF-18), `L723` (AF-23)
* **Discrepancy Description**:
  * AF-4 does not name the scorer or the benchmark.
  * AF-8: "cheapest" has no figure, and "the yield would be too low to certify a class" is a prediction stated as fact.
  * AF-18: "In a team of ten" is the only place the team's size is stated.
  * AF-23: "an audit's bias is in the safe direction" does not say which direction.
* **Rationale & Recommendation**:
  * Name the AF-4 tool and its metric.
  * Write "the author expects the yield to be too low", or cite a measurement.
  * State the team's size once, in The Problem.
  * Say which way the audit errs.

#### STY-9. Stacked hedges and unmarked GitHub claims - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L88`, `L197-L198`, `L395-L396`, `L466-L467`, `L479`
* **Discrepancy Description**:
  * L197-L198 and L479 stack "probably" on top of "(unverified ...)".
  * The clause "(GitHub's retention is not involved; ...)" at L395-L396 informs no decision.
  * These claims about GitHub carry no marker, and all are unverified:
    * "GitHub deletes CI results after its retention period" (L88);
    * "issues cannot be deleted without admin rights" (L466-L467);
    * "GitHub records no views" (L479).
* **Rationale & Recommendation**:
  * State the hedge once and point to QF7.
  * Drop the clause at L395-L396.
  * Mark the GitHub claims as unverified, or cite GitHub's documentation.

#### STY-10. "The design" refers to two different documents - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L12-L13`, `L68`, `L74`, `L99`, `L136`, `L184`, `L199`, `L453`, `L457`, `L522`, `L780`
* **Discrepancy Description**:
  * "The design rejected" (L74), "the design's G7" (L136) and "the design's Q4 and G7" (L184) mean the parent.
  * "The design accepts that" (L199) means this document.
  * Elsewhere the parent is "the design under #41", which names a document by a pull request number.
* **Rationale & Recommendation**: Call the parent "the risk-gated-merge design" throughout, and use "this design" only for this document.

#### STY-11. Informal or metaphorical wording - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L20`, `L41`, `L85`, `L92`, `L94`, `L241-L242`, `L331-L332`, `L596`, `L653`
* **Discrepancy Description**:
  * "earn authority" (L20) and "earn more" (L94)
  * "Rules hold every boundary" (L41)
  * "an agent that adapts to what gets merged" (L85)
  * "everything that must not be argued with" (L92)
  * "rejected for good" and "re-roll" (L241-L242)
  * "the guard is cheap insurance" (L332)
  * "two judges to fool" (L596)
  * "a slow path requiring many reviews and approvals" (L653), where response 7 says only "an App is slow to obtain"
* **Rationale & Recommendation**: Use literal wording. For example:
  * L92: "Rules decide stages 1, 2, 5, 6 and 7."
  * L332: "Whether those tools load such files is unverified; the empty directory prevents it either way."
  * L653: "Obtaining an App is slow (response 7)."
  * L241: "marked rejected permanently".

#### STY-12. Overlong sentences - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L107-L112` (F2), `L124-L127` (F5), `L162-L165` (Non-Goals), `L353-L357` (Part C), `L488-L495` (Part G)
* **Discrepancy Description**:
  * F2 packs six changes into one sentence.
  * Part G is one sentence of about 80 words.
  * The Non-Goal at L162-L165 joins two exclusions and then adds a clause in which "it" is unclear.
* **Rationale & Recommendation**:
  * Turn F2 and Part G into lists.
  * Split L162-L165 into two Non-Goals: "A score or verdict shown before merge or close" and "Hiding holdout membership from readers of the trusted jobs' artifacts".

#### STY-13. Redundant restatements - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:**
  * "the gate never reads the store": `L46`, `L124`, `L127`, `L157`, `L293-L294`, `L387`, `L511`, `L647`
  * the refit pull request's contents: `L146-L148`, `L268-L271`, `L490-L493`
* **Discrepancy Description**: The same rule appears eight times, and the refit report's contents appear three times in slightly different words.
* **Rationale & Recommendation**: State each once, in Part D and Part G, and point to it from the Goal, the CUJ and the ADR row.
