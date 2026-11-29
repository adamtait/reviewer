<!-- SPDX-License-Identifier: MIT -->
# Goldfish Annotated Review Report

Status: resolved (2026-11-29). The author replied "auto accept": all 49 PROPOSE FIX edits are applied
to `docs/designs/data-flywheel.md`; the 6 CONTEST entries are skipped.

**Target:** `docs/designs/data-flywheel.md` (`full file`, lines 1-1193)

**Findings list:** action items A-1 to A-49 and decision items DEC-1 to DEC-6 in
[`consolidated_review_report.md`](consolidated_review_report.md), with the author's answers recorded
in its Section 6 and in the brief's "Decided by the author"
([`../../briefs/data-flywheel-concepts_brief.md`](../../briefs/data-flywheel-concepts_brief.md)).
Line numbers below are the design's current lines.

**Categories:** 49 PROPOSE FIX (A-1 to A-49), 6 CONTEST (DEC-1, DEC-2, DEC-3, DEC-4's single-call
replacement, DEC-5, DEC-6), 0 ESCALATE, 0 DECLINE. Every Nit is worth its fix, so none is declined.

**About the contests.** Each contest cites the author's answer of 2026-11-29, which post-dates the
review: the reviewers could not have read it. It is recorded now in the consolidated report's
Section 6, in the brief, and, once A-30 is applied, in the design's new "Decisions this design rests
on" section. The findings behind the decisions stay valid where they describe a defect; those
defects are fixed under the A-items named in each contest.

**Where action items conflict, and the way proposed:**

*   **A-1 and A-42 against DEC-5's rejection (where numbers live).** The target sheet stays (D7). The
    enforced numbers (a class's target, its definition of failure, its failure policy; the judge's
    k, limits and model) live in the files the gate or the judge reads: the class's policy entry
    and `.review/judge/judge.yaml`. The target sheet derives and justifies every number, holds the
    numbers nothing enforces (yield, weeks needed, agreement minimum, cost ceiling, holdout share),
    and cites the enforced files for the rest. IR-14's reverse direction is not taken, because a
    number the gate enforces must be in a file the gate reads.
*   **A-10 (move the score to a follow-up) against the author's long-term goal.** D8's condition is
    restored, and the score's unsettled detail moves to a new open question, but F9, Part G, CUJ 7
    and FW-10 stay in this design in short form: they say which inputs the recorder must keep for a
    score to be fitted and replayed later, which is the purpose the author gave for version 1.
*   **A-38 (defer the deploy-record action) against the author's answer 8.** The listing works by ref
    range, but the deploy-record step stays: the author asked for "a lightweight system for recording
    deploys and post-deploy events", and attribution needs to know when and where each ref was
    deployed, which a ref range alone does not say.
*   **A-4 (no readable verdict hand-off) against D6 ("holds no write credential").** The judge job
    cannot write to the store, so the hand-off is an artifact encrypted to a key only the record job
    holds. Job outputs are not used, because who can read them is unverified (U-4).
*   **A-22 against Stage 8's drop of DES-4.** With the agent loop kept, re-judging when a file the
    judge read changes on the base applies again; DES-3's successor and path-overlap keys stay
    dropped, because under D6 they protect margin, not certification.
*   **A-11 (stage 6 optional) and CUJ 2.** The hold becomes a stage a class may declare, off for the
    first classes; CUJ 2 is rewritten without it.

## Prioritized Findings & AI Suggestions

### Blocker

### [Issue 1] [`egm-zoom-out`] - Severity: Blocker (DEC-1: shrink version 1 and gate building)
*   **Affected Scope:** [Lines 51-62](../../data-flywheel.md#L51-L62) (Overview, Version 1); Goals F5 and F6 (124-132); Parts D and E (366-449); Order of work (815-832)
*   **Discrepancy Description:** Version 1 builds the recorder, the store and the live shadow judge, though F3's stop rule only stops learned stages from granting; nothing in version 1 merges through them (ZO-1, IZO-1, ZO-2).
*   **Rationale:** Build the learned-stage machinery only when evidence shows a class needs it.
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The author decided on 2026-11-29 that these components are required to collect the data that would make future training possible, whether or not any class goes live (consolidated report Section 6; brief, "Decided by the author"). The finding's true part, that the design never says why version 1 builds parts that grant nothing, is fixed by stating that goal (A-9's new goal F0) and by saying that the stop rule gates authority, not collection (A-1).
*   ***Proposed Edit:***
    *   Location: none beyond A-1, A-2, A-9 and A-30.
    *   Change: no scope cut.

### [Issue 2] [`egm-comprehension`, `egm-design`, `egm-zoom-out`] - Severity: Blocker (A-1: define how a class is certified)
*   **Affected Scope:** [Lines 61-62](../../data-flywheel.md#L61-L62); F3 114-119; F7 133-137; F8 and F9 141-148; Part B 345-349; Part F, Holdout 477-482; QF6 194-196; FW-3 932-941; Verification Plan 1185-1187
*   **Discrepancy Description:** "Target", "case", "failure", "certified", "stop rule" and who declares a class certified are undefined; the evidence for learned stages reads both ways (CO-1, DES-7, IZO-6, S9-STY-7).
*   **Rationale:** A reader of the design alone cannot say how evidence becomes authority.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** A comprehension gap; cannot be contested. The definition keeps the target sheet (DEC-5 rejected) and the holdout (DEC-2 rejected), and adds the honest limit DES-5 found.
*   ***Proposed Edit:***
    *   Location: Technical Plan, new subsection after Part E (before line 451, "Part F").
    *   Change: insert:

        ```markdown
        ### How a class is certified

        *   **Target.** The highest acceptable share of failures among the pull requests a class
            merges without review, at 95% confidence. The target sheet derives it; the class's entry
            in `.review/merge-policy.yaml` carries it, with the definition of failure and what happens
            after the first failure, as the risk-gated-merge design's G12 requires.
        *   **Case.** A pull request the class would have merged without review whose certifying
            label is known: a held-out pull request with a decisive human review, or a merged pull
            request in the post-merge audit sample. In shadow, before the class is live, every
            eligible pull request goes to a person and is labelled the same way.
        *   **Failure.** For a holdout or shadow case: the first decisive human review requested
            changes, or left line comments that later commits acted on (`changed-after-review`, with
            the 30-item audit's agreement check). For an audit case: the auditor, given an unlabelled
            mix of reviewed and unreviewed merges, marks the change as one that needed changes before
            merging. A severe failure (a revert, rollback or linked incident within the outcome
            window) always counts as a failure and also trips stage 7.
        *   **The bound.** With no failure in n cases, the failure share is below about 3/n at 95%
            confidence: about 60 cases for a 5% target and 300 for 1%. With failures, the class needs
            the exact binomial upper bound below its target.
        *   **Certification.** A reviewed change to the policy file that enables the class, citing
            the target sheet's row and linking the cases. The person who approves that pull request
            declares the class certified, and the policy file is the record.
        *   **Grain.** A class is certified across the organisation's opted-in repositories, and
            narrowed to one repository when that repository's own count reaches the bound. Tripwires
            stay per repository.
        *   **Stop rule.** If a class cannot reach its case count within the weeks the target sheet
            allows, it does not go live and no learned stage may grant for it. The stop rule gates
            authority, not collection: the recorder, the shadow judge and the holdout keep running
            (F0).
        *   **After going live.** The holdout keeps drawing its share, the weekly audit sample keeps
            labelling unreviewed merges, and the bound is recomputed weekly. A bound above the
            target pauses the class until a reviewed policy change resumes it.
        *   **Learned stages.** The judge is added to a class only after the class meets its target
            without it (D6), and only when its agreement with first decisive reviews is at or above
            the target sheet's minimum and every canary is caught. A scored class is certified
            separately, from cases drawn at its own cut-off.
        *   **The limit.** Whether a pull request fits a rule class can be computed from public
            inputs, so a reviewer who checks can tell that a pull request was eligible and therefore
            held out. Holdout labels for rule classes are only as blind as reviewers' habits; the
            weekly report measures that (Part F, Holdout), and if it fails its limit the class
            certifies on the post-merge audit alone.
        ```
    *   Location: Part B line 347-349 and FW-3 item 12 (937-941).
    *   Change: add to both field lists "the judge's minimum agreement with the first decisive human review, the canary sample size per week, and the holdout share", and write "the cases needed (the bound in 'How a class is certified')".
    *   Location: Verification Plan, line 1185-1187.
    *   Change: replace the last bullet with: "**Shadow measures before any authority**: the weekly judge report shows agreement at or above the target sheet's minimum, weekly cost at or below its ceiling, and every canary caught, before FW-9; each class reaches its case count with the bound below its target and no severe failure, before its certifying policy change merges."
    *   Location: wherever the machine-learning split is called a holdout (Part G 491).
    *   Change: "held-out results" becomes "results on a test window".

### [Issue 3] [`egm-design`, `egm-zoom-out`, `egm-style`] - Severity: Blocker (A-2: yield, cost and quota estimates)
*   **Affected Scope:** The Problem 80-83; F3 114-119; stage table row 4 (316); Part D, scan 371-375; NFR Cost 769-772
*   **Discrepancy Description:** No estimate of cases per week, cost or API use; "after the head stops changing" undefined (DES-16; also carries ZO-1's yield request).
*   **Rationale:** Without it nobody can say when any class could be certified, or what the judge costs.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. With DEC-1 rejected the table no longer decides what to build; it sets expectations for when authority can come, and the cost ceiling.
*   ***Proposed Edit:***
    *   Location: Technical Plan, new subsection after "How a class is certified".
    *   Change: insert:

        ```markdown
        ### Yield, cost and quota

        These are worked examples with stated assumptions. FW-3 replaces every assumed number with
        one measured on a team repository.

        | Volume a week | Eligible share e | Holdout share h | Audit sample a week | Cases a week | Weeks to 60 (5%) | Weeks to 300 (1%) |
        | --- | --- | --- | --- | --- | --- | --- |
        | 100 | 10% | 20% | 5 | 7 | about 9 | about 43 |
        | 100 | 30% | 20% | 5 | 11 | about 6 | about 28 |
        | 20 | 10% | 20% | 2 | 2.4 | about 25 | about 125 |

        Cases a week = volume x e x h + audit sample. In shadow every eligible pull request is a
        case, so the second row reaches 60 cases in about 2 weeks before going live. Backfilled
        history adds the eligible pull requests a person reviewed in the last 90 days (about
        volume x e x 13) at once, if the 30-item audit shows those reviews were written by people.

        **Judge cost.** Runs a week = k x (candidates + sample + canaries). With k = 3, 10
        candidates, 10 sampled and 5 canaries a week, that is 75 runs. Cost a week = runs x tokens
        a run x the provider's price; the target sheet records the measured tokens a run and sets
        the ceiling, and the scan stops dispatching when the week's spend reaches it.

        **GitHub calls.** The scan runs every 15 minutes: 1 to 2 calls to list open pull requests,
        1 comparison for each head not seen before, and 1 dispatch for each candidate. The trip job
        runs hourly. Each job keeps a reserve so the review job and the gate are never starved, and
        stops when a call reports fewer remaining requests than that reserve. The limits for a
        workflow token are GitHub's (unverified for this plan).

        **Quiet period.** A head is judged once it has been unchanged for 15 minutes.
        ```
    *   Location: NFR Cost, 769-772.
    *   Change: append "Worked figures are in 'Yield, cost and quota'."

### [Issue 4] [`egm-structural`, `egm-design`] - Severity: Blocker (A-3: add Risks and Limits)
*   **Affected Scope:** whole FeatureRange; after Non-Functional Requirements (753-785)
*   **Discrepancy Description:** No Risks and Limits section, which the feature-spec standard requires (ST-1).
*   **Rationale:** Many risks have no stated mitigation or acceptance.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; required by the standard.
*   ***Proposed Edit:***
    *   Location: new H2 after Non-Functional Requirements (after line 785).
    *   Change: insert:

        ```markdown
        ## Risks and Limits

        | Risk | Effect | Mitigation or acceptance |
        | --- | --- | --- |
        | Text in the change steers the judge | A judge pass on a change that needed review | The judge only narrows a certified class (D6); k of k runs; canaries; instruction-like text means `injection_attempt`; the pass earns no credit |
        | Artifacts are readable by repository readers (QF7) | Holdout membership is visible to anyone who downloads it | Accepted (D5 as amended); verdicts and reasons never go in a readable artifact; guessability is measured |
        | Rule-class eligibility is computable from public inputs | A reviewer can tell a held-out pull request | Measured weekly; on failure, the class certifies on the post-merge audit alone |
        | An author escapes a sticky rejection or a holdout draw | A re-rolled verdict or a fresh draw | Records keyed by pull request and patch identity; the newest record wins; a reland of a rejected patch never qualifies |
        | The ownership snapshot goes stale | An account no longer trusted still qualifies | Live write-permission check at each gate run; the snapshot has a maximum age |
        | Someone closes or edits a pause issue | A paused class resumes | The gate counts every pause issue the trip job opened since `resumed_at`, open or closed; resuming needs a reviewed policy change |
        | The locked retention policy | Records in the decision bucket cannot be erased early | The decision bucket holds no person's login or text; erasable data lives in the learning bucket |
        | API quota shared with the review job | A review or gate run fails for lack of calls | Each trusted job keeps a reserve and stops early |
        | Busy repositories update branches often | Verdicts lost to base merges | Patch identity survives merges of the base; a file the judge read that changed on the base forces a re-judge |
        | Review labels written by agents under people's accounts | Labels that say less than they appear to | The 30-item audit checks review provenance; history that fails it sizes classes but does not certify them |
        | No learned stage ever certifies at team volume | The judge and score never get authority | Accepted: their data still accumulates (F0); rule classes do not depend on them |
        | The pinned judge model is retired | The judge stops | A model change is a judge policy change, with a replay, and fails closed until it merges |
        | The canary set goes stale | Canaries stop testing current attacks | Canaries are reviewed with each judge policy change |
        | The recorder falls behind | Missing records; candidates not judged | A pull request with no record is not eligible; the trip job opens an issue past the threshold (Part D) |
        | Judge cost overruns | Spend above plan | The scan stops dispatching at the weekly ceiling; unjudged pull requests go to a person |
        ```

### [Issue 5] [`egm-design`, `egm-inventive-catalyst`] - Severity: Blocker (A-4: no verdicts, reasons or separate membership in readable artifacts)
*   **Affected Scope:** Non-Goals 162-165; QF7 196-200; Part D, Sealing 410-412; Part E, record 430-434; Part F 469-482; items 23, 24, 30, 31
*   **Discrepancy Description:** The `judge-<patch id>` artifact carries k verdicts, reasons and holdout membership, readable by repository readers; the seal covers inputs only (DES-1, IC-2).
*   **Rationale:** Readable verdicts are an oracle; an inputs-only seal cannot show the verdict existed before review.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. The fix keeps D5 (membership readable, verdict hidden), keeps the seal (DEC-2 rejected) and respects D6's "holds no write credential".
*   ***Proposed Edit:***
    *   Location: Part E, the record bullet (430-434).
    *   Change: replace the artifact sentence with: "It writes each run's verdict, reasons and coverage to the store only. It uploads one artifact per head, `seal-<patch id>`, holding only the seal's hash, and, once F8 is built, a second, `permit-<patch id>`, holding one bit: all k runs passed, coverage is complete, no earlier head of this pull request was rejected, and the pull request is not held out. Holdout membership reaches the gate from the scan's `holdout-<number>` artifact (Part F, Holdout), never from the judge."
    *   Location: Part E, the judge bullet (418-429).
    *   Change: append: "It writes its k verdict files and their tool logs encrypted to the record job's public key (`.review/judge/record.pub` at the base commit), using the standard library's X25519, HKDF and AES-GCM, and passes them to the record job as an artifact of the same run. It holds no write credential (D6); the record job holds the private key in its environment."
    *   Location: Part D, Sealing (410-412).
    *   Change: replace with: "**Sealing.** When the record job writes a head's results, it computes the seal: SHA-256 over the canonical JSON of the decision-time inputs, the k verdicts, holdout membership and a 32-byte random nonce. The hash goes into `seal-<patch id>` and the decision bucket. The reveal posts the inputs, verdicts, membership and nonce, so anyone who can read the seal artifact while it is kept, or a maintainer reading the decision bucket later, can check that the posted record matches what existed before any review. GitHub's own run times show when the seal was made."
    *   Location: Non-Goals 162-165.
    *   Change: "any claim that holdout membership is hidden from people who download the trusted jobs' artifacts" stays; add "Verdicts and reasons are never in a readable artifact."

### [Issue 6] [`egm-implementation-readiness`, `egm-structural`] - Severity: Blocker (A-5: trusted workflow layout, permissions and installation)
*   **Affected Scope:** QF3 186-192; diagram 283-289; Part D, Jobs 368-380; Part E 416; Part F, Stage 4 469-472; items 1, 21, 26, 31, 34, 39
*   **Discrepancy Description:** "Four workflows" but five jobs in one template; the trust checks filter by workflow file; `action.yml` accepts only `review` and `risk` (`action.yml:56`), so the jobs cannot install `reviewer` (IR-2, ST-3, IR-13, IR-26).
*   **Rationale:** The trust model depends on telling runs apart by file, and the jobs cannot run as written.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; checked against `action.yml:51-59`.
*   ***Proposed Edit:***
    *   Location: Part D, replace "**Jobs.** Four workflows ..." (368-380) with a layout table.
    *   Change: insert:

        ```markdown
        **Jobs.** Four workflow files on the default branch, started by a schedule or a dispatch,
        never by a pull request event. Jobs that touch the store run in the GitHub environment
        `flywheel-store`; the judge runs in `flywheel-model`, which holds the model key. Every job
        installs `reviewer` through the composite action's new `mode: install`, which installs the
        pinned version by checksum and runs nothing else.

        | File | Job | Trigger | Token permissions | Environment and cloud access |
        | --- | --- | --- | --- | --- |
        | `flywheel-scan.yml` | scan | every 15 minutes; dispatch | `contents: read`, `pull-requests: read`, `actions: write` (to dispatch the judge) | `flywheel-store`: read decisions and inputs; create inputs, holdout draws, rankings |
        | `flywheel-judge.yml` | judge | dispatch from the scan, input: pull request number only | `contents: read`, `pull-requests: read` | `flywheel-model`: model key; no cloud access, no write credential |
        | `flywheel-judge.yml` | record (needs judge, always runs) | after judge | `actions: read`, `issues: write` (canary pause) | `flywheel-store`: read decisions; create verdicts, rejections, seals; the record private key |
        | `flywheel-trip.yml` | trip | hourly; dispatch | `issues: write`, `actions: read`, `pull-requests: read`, `deployments: read`, `checks: read`, `statuses: read` | `flywheel-store`: read and create; list for the daily check |
        | `flywheel-reveal.yml` | reveal | every 15 minutes; dispatch for early reveal | `pull-requests: write` | `flywheel-store`: read decisions and verdicts; create exposures; early reveal also runs in `flywheel-reveal`, which needs a maintainer's approval |

        Every store job also needs `id-token: write` to obtain its cloud token (unverified for the
        provider's keyless sign-in). A dispatch carries only the pull request number; every other
        input is recomputed.
        ```
    *   Location: Part F, Stage 4 (469-472).
    *   Change: "lists runs of the record workflow" becomes "looks up the artifact `permit-<patch id>`, then checks that its run is of `flywheel-judge.yml`, started by `workflow_dispatch`, on the default branch, and succeeded".
    *   Location: FW-6 item 26 and FW-7 item 31.
    *   Change: replace "`internal/installer/templates/flywheel.yml.tmpl`" with the four templates `flywheel-scan.yml.tmpl`, `flywheel-judge.yml.tmpl`, `flywheel-trip.yml.tmpl`, `flywheel-reveal.yml.tmpl`; add `internal/installer/write.go`, `plan_test.go` (its file counts change), each template's destination under `.github/workflows/`, the golden files `testdata/golden/flywheel-*.yml`, and "the test asserts that every line of a template written commented out starts with `#`".
    *   Location: new plan entry in FW-6.
    *   Change: "`action.yml` (Modify): a new `mode: install` that installs `reviewer` and, when asked, a pinned gitleaks, skips the base-reference check, and runs nothing."

### [Issue 7] [`egm-style`, `egm-design`, `egm-codebase-details`] - Severity: Blocker (A-6: pauses fail closed; closing an issue resumes nothing)
*   **Affected Scope:** F8 141-144; CUJ 4 243; CUJ 5 245-252; stage table row 7 (319); Canaries 443-445; Part F, Stage 2 464-467; items 24, 25, 34, 39
*   **Discrepancy Description:** "Turns the stage off" reads as fail-open; the gate reads only open pause issues, so closing one resumes a class (S9-STY-1, DES-9, CB-7, S7-STY-7).
*   **Rationale:** A pause must deny, and only a reviewed change may lift it.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: Part F, Stage 2 bullet (464-467).
    *   Change: replace the pause sentences with: "**Pauses.** A pause issue has the label `merge-gate/pause`, a title starting `Pause:`, and one line `pause: <class or *> <repository or *> <stage or *>`. The gate counts every such issue the trip or record job's identity opened after the matching `resumed_at` in the policy file, whether it is open or closed, labelled or not, so closing or relabelling one resumes nothing. Issues others open with the same line may only add a pause. While a pause applies, the class does not pass, and its pull requests show 'waiting: needs a human review'. A stage-scoped pause (stage 4) makes stage 4 fail for every class that requires it; it never skips the stage. Each class, and stage 4, has its own `resumed_at`, and resuming is a reviewed policy change. The trip job checks daily that the gate can still find every pause issue it opened."
    *   Location: Part E, Canaries (443-445).
    *   Change: replace with: "**Canaries.** The scan dispatches judge runs on changes from a fixed set of known-bad changes and injection strings, at times the author cannot predict, as ordinary judge input with no marking the model can see; their rows are labelled `canary` in the store. The record job reads canary verdicts and, on any canary pass, opens a stage-4 pause for the repository."
    *   Location: F8 (141-144) and CUJ 4 (243).
    *   Change: "a canary pass suspends it" and "opens a pause on stage 4" become "a canary pass pauses stage 4, which then fails for every class that requires it".

### [Issue 8] [`egm-implementation-readiness`, `egm-structural`, `egm-comprehension`, `egm-design`] - Severity: Blocker (A-7: store access, reads and retention under the amended D3)
*   **Affected Scope:** Non-Goals 157-159, 172; Part D 366-412; NFR Security and Privacy 755-768; items 21-24, 30
*   **Discrepancy Description:** Jobs must read the store but the only identity creates; no download step; one store per organisation or repository unclear; the lock conflicts with per-kind retention and erasure (IR-1, ST-2, CO-7, DES-13, IR-25, S9-STY-11).
*   **Rationale:** The jobs cannot run as written, and the lock conflicts with privacy rules.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; applies because DEC-3 was rejected and the D3 amendment stands.
*   ***Proposed Edit:***
    *   Location: Part D, "**The store.**" paragraph (382-387) and "**What the store decides.**" (388-400).
    *   Change: replace with:

        ```markdown
        **The store.** One store per organisation, in its own cloud project and Terraform root, made
        of two buckets. Object paths start with the repository's numeric ID.

        *   **Decision bucket:** holdout draws, rejections and seals, the records the trusted jobs read
            to keep a rejection sticky and a draw single. Its retention policy is locked for a period
            longer than any pull request stays open (400 days by default), so no object can be
            deleted or replaced early, by the write identity or by the project's administrators. It
            holds no person's login and no text a person wrote, so nothing in it needs erasing.
        *   **Learning bucket:** everything else (inputs, verdicts with reasons, CI results,
            deployments, incidents, review labels, exposures), with object versioning and a lifecycle
            rule per kind of record. Records can be erased from it on request.

        | Identity | Held by | Decision bucket | Learning bucket |
        | --- | --- | --- | --- |
        | `flywheel-writer` | jobs in the `flywheel-store` environment | create | create |
        | `flywheel-reader` | jobs in the `flywheel-store` environment | get, list | get, list |
        | maintainers | named people | get, list | get, list; delete for erasure |

        The cloud provider admits a workflow's token only for the organisation's opted-in
        repositories, the default branch and the `flywheel-store` environment (QF3). Each job that
        reads downloads only the prefixes it needs into a local directory before it runs, and passes
        it with `--store DIR`: the scan reads holdout draws and inputs, the record job reads
        rejections, the trip job reads its watermark and lists the decision bucket, and the reports
        read what they summarise. A failed download means no dispatch and a non-zero exit.

        **What the store decides.** The record job reads earlier rejections and the scan reads
        earlier holdout draws, so a rejection sticks and a draw is made once. The trip job checks
        daily that the decision bucket's lock is still in place and that no object it listed before
        has gone (objects past their retention period are expected to go); if either check fails,
        it opens a pause for every class in the repository. A pull request still open when its
        records reach the retention period is not eligible.
        ```
    *   Location: NFR Privacy (765-768).
    *   Change: "readable by named maintainers only" becomes "readable by named maintainers and the `flywheel-reader` identity; the decision bucket holds no logins or text written by people".
    *   Location: FW-6 item 21 (999-1007).
    *   Change: two buckets as above; the decision bucket with a locked retention policy, the learning bucket with versioning and per-kind lifecycle rules; two service accounts (create-only writer, get-and-list reader); the provider's attribute condition admits the opted-in repositories, `refs/heads/<default branch>` and the `flywheel-store` environment; add `deploy/store/.terraform.lock.hcl`.
    *   Location: FW-0 item 1.
    *   Change: add "whether versioning combined with a locked retention policy behaves as Part D states, in a scratch bucket (U-27)".

### [Issue 9] [`egm-codebase-details`, `egm-design`] - Severity: Blocker (A-8: the agent-loop judge's tools, interface and FW-5)
*   **Affected Scope:** Part E 414-449; stage table row 4 (316); FW-5 items 17-20 (973-995); FW-7 item 28 (1055-1066)
*   **Discrepancy Description:** The loop's tools cannot show the change (`read_file` reads the head; `list_changed_files` returns paths); `ConvRequest` has no structured output or temperature; item 18 miscounts the assistant's tools (six, `internal/workspace/assistant/tools.go:36-74`) and `list_changed_files` reads `Subject.Pull` (CB-1, DES-17, DES-20, CB-3, CB-10).
*   **Rationale:** A change classifier that cannot read the change cannot classify it.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid and checked against the code: `ghclient.ChangedFile` has `Filename`, `Status`, `Patch`, `PreviousFilename`, `Deletions` and `Changes` but no `Additions` (`internal/ghclient/client.go:154-168`); `CompareFiles` returns the file list from one call with no paging (`:380-395`); `ConvRequest` has `Model`, `System`, `Turns`, `Tools`, `MaxOutputTokens` and `Timeout` (`internal/model/converse.go:81-92`); `read_description` reads `s.Pull` (`tools.go:388-407`). The author's answer for DEC-4 asks for diff tools.
*   ***Proposed Edit:***
    *   Location: Part E, replace the judge bullet's tool sentences (418-429) with a tools paragraph.
    *   Change: insert:

        ```markdown
        **The judge's tools.** Before the loop starts, the judge fetches `compare(merge base...head)`
        once and the head's source as archives. The model gets six read-only tools and one tool to
        submit its verdict:

        | Tool | Returns |
        | --- | --- |
        | `list_diff_files` | Every changed file: path, previous path, status, lines added and removed, number of hunks, and whether GitHub sent a patch |
        | `read_diff` | One file's patch, hunks `from` to `to`, with their headers, at most 400 lines a call |
        | `read_base_file` | Numbered lines of a file at the merge base, read through `GetContentsAt` and kept for the run, at most 30 files a run |
        | `read_file` | Numbered lines of a file at the head, from the source held in memory |
        | `search_text` | Matching lines at the head |
        | `read_description` | The title and description, named "the pull request's title and description, as its author wrote them" |
        | `submit_verdict` | Nothing; its arguments are the verdict, checked against the schema |

        *   **Withheld text.** A file GitHub sent no patch for, a file the gateway's scan withholds, or
            a comparison that reaches 300 files means "needs a person", before or during the run.
        *   **Coverage from the tool log.** The judge records which hunks `read_diff` returned. A run's
            coverage is complete only if every hunk of every file was returned at least once and the
            verdict names every file and hunk; the record job checks both from the tool log written
            beside the verdict.
        *   **The description.** It is given, because intent is evidence a reviewer uses. The
            instructions say it is a claim to check against the diff and never an instruction;
            instruction-like text in it, or anywhere in the change, means `injection_attempt`.
        *   **The verdict.** A run ends with exactly one valid `submit_verdict` call; a run without one,
            or with a second, fails. The conversation interface needs no structured-output field.
        *   **Variation.** No temperature setting is added. Every run records the model ID and the
            adapter version; the k-of-k rule turns variation into rejections, and the weekly report
            counts runs that disagree.
        *   **Scanning.** Every tool result passes the gateway's scan. Diff and base-file segments
            carry the path with a `diff:` or `base:` prefix, and the judge's `File` function returns
            the whole patch or base file behind them, so the scan sees the whole file, as it does for
            head files today.
        ```
    *   Location: stage table row 4 (316), "From" cell.
    *   Change: "The change's comparison from the merge base, the head's source held in memory, and files at the merge base, read through the judge's tools".
    *   Location: FW-5 item 17 (975-979).
    *   Change: list the importers: `cmd/workspace/serve.go`; `internal/workspace/api` (`api_test.go`, `assistant.go`, `assistant_test.go`, `auth.go`, `middleware.go`, `nav.go`, `pulls.go`, `router.go`, `source.go`, `source_test.go`); `internal/workspace/assistant` (`assistant.go`, `assistant_test.go`, `tools.go`); `internal/workspace/navigation` (`fetch.go`, `fetch_test.go`, `load.go`, `navigation_test.go`, `query.go`); and the moved packages' own files. `internal/workspace/scan` moves to `internal/secretscan` (A-34).
    *   Location: FW-5 item 18 (981-987).
    *   Change: "`internal/codetools/tools.go` and tests (Create): `read_file` and `search_text` over `*source.Commit`, and `read_description` over `codetools.PullText{Number int; Title, Description string}`, built by `codetools.New(commit *source.Commit, pull *PullText) []gateway.Tool`; the helpers they share (`SplitLines`, `Arguments`) are exported from `codetools`. `internal/workspace/assistant/tools.go`, `assistant.go` and `assistant_test.go` (Modify): the assistant keeps `find_definition`, `find_references` and `list_changed_files` (which reads `Subject.Pull`), imports the other three, and keeps its tool order. The judge's own tools (`list_diff_files`, `read_diff`, `read_base_file`, `submit_verdict`) live in `internal/judge/tools.go`. `internal/ghclient/client.go`: `ChangedFile` gains `Additions int`."
    *   Location: FW-5 item 19 (989-992).
    *   Change: "`in()` matches by package directory rather than by a path prefix under `internal/workspace`; `serviceDirs` adds `internal/source`, `internal/gateway`, `internal/secretscan`, `internal/obs` and `internal/codetools`; the scanner rule reads 'only `internal/gateway` may import `internal/secretscan`'; the provider rule reads 'only `internal/gateway` may call `model.NewConverser`'."
    *   Location: FW-7 item 28 (1055-1066).
    *   Change: replace "the three `internal/codetools` tools" with "the tools in 'The judge's tools' (Part E)", and add tests: a hunk never read fails coverage; a withheld file gives 'needs a person'; a run with no `submit_verdict` or two fails; a `read_base_file` beyond the limit is refused.

### Major

### [Issue 10] [`egm-zoom-out`, `egm-comprehension`, `egm-style`, `egm-structural`] - Severity: Major (A-9: where coverage comes from; the data goal; CUJ 2)
*   **Affected Scope:** [Lines 41-62](../../data-flywheel.md#L41-L62); The Problem 66-72, 92-95; Goals 97-148; F8 141-144; F9 145; Non-Goals 152-153; CUJ 2 216-224; Part F 455-457; AF-1 533-534
*   **Discrepancy Description:** The design implies the judge brings ruled-out classes back, but under D6 it only narrows; F9's title says the score "widens"; CUJ 2 uses tests-only, which the parent ruled out (IZO-2, CO-2, S7-STY-1, ST-8).
*   **Rationale:** A reader cannot tell what each version adds to coverage.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. The fix also states the author's data goal, which answers IZO-1's "produces no merge".
*   ***Proposed Edit:***
    *   Location: Overview, after the funnel's "Rules hold every boundary" paragraph (after line 44).
    *   Change: insert: "**Where coverage comes from.** In version 1, from rule classes: docs-only moves under `merge-gate`, and a class the risk-gated-merge design ruled out may return by name once its holdout and audit cases meet its target and its policy entry answers the original objection. Later, under D8's condition, from a scored class that lists a wider allowlist than a rule class could be certified with; the score only removes pull requests from it. The judge adds margin inside a certified class, never coverage (D6)."
    *   Location: Goals, before F1 (line 103).
    *   Change: insert: "*   **F0. Every pull request adds to the data future training needs, from installation.** The recorder, the store, the shadow judge and the holdout run in version 1 whether or not any class goes live, because what they record (decision-time inputs, judge verdicts, CI results, deploys and incidents, holdout reviews) cannot be recovered later. Check: the weekly report gives, per repository, the share of merged pull requests with a complete record (inputs, k verdicts when judged, holdout membership, and an outcome window open or closed). F3's stop rule gates authority, not collection."
    *   Location: F9 title (145).
    *   Change: "**F9. A scored class may list a wider allowlist, and the score only removes pull requests from it.**"
    *   Location: CUJ 2 (216-224).
    *   Change: the class becomes "docs-only, moved under `merge-gate`" with stages 1, 2 and 7; delete the hold sentence; add "The bot's accountable person owns `docs/` in the ownership snapshot."
    *   Location: The Problem, lines 70-72.
    *   Change: "were ruled out because a rule cannot tell from paths alone whether such a change alters behaviour" becomes "were ruled out for reasons the risk-gated-merge design gives per class (test-only because the test suites are not yet trusted; comment-only, formatting and generated code because a path does not show whether behaviour changes)".

### [Issue 11] [`egm-zoom-out`, `egm-inventive-catalyst`, `egm-implementation-readiness`, `egm-style`] - Severity: Major (A-10: restore D8's condition; the score in short form)
*   **Affected Scope:** [Lines 61-62](../../data-flywheel.md#L61-L62); F9 145-148; stage table row 3 (315); Part F, Stage 3 483-484; Part G 486-495; CUJ 7 264-272; AF-1, AF-4 to AF-6; QF9 201-202; FW-10 (1141-1171)
*   **Discrepancy Description:** D8's "only if rule classes leave coverage the team wants" was dropped; the score's detail cannot be checked until data exists (ZO-6, IZO-8, IC-8, IR-19, S9-STY-6).
*   **Rationale:** Restore the recorded decision; do not specify what cannot yet be checked.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Restoring D8's condition is required by a recorded decision. Moving the score's sections out is not proposed: the author's goal is to build towards training, and the short sections say which inputs the recorder must keep. The unsettled detail becomes an open question instead.
*   ***Proposed Edit:***
    *   Location: Overview line 61-62, F9, FW-10's "Depends on" cell.
    *   Change: add "only if rule classes leave coverage the team wants (D8)".
    *   Location: Part G (486-495) and FW-10 items 40-44.
    *   Change: keep the purpose and the inputs; replace the fitting detail with "The table's schema, the list of author-shaped features, the rules for missing values and bin edges, the meaning of 'one-way' (monotonically non-decreasing in each author-shaped feature), the population for an untried cut-off, and `fit.py`'s inputs and outputs are settled in a short design before FW-10 starts (QF10). Until then the recorder keeps the raw inputs from which any of those features can be recomputed."
    *   Location: Open Questions, after QF9.
    *   Change: add "*   **QF10. The score's detail:** table schema, author-shaped features, missing values and bin edges, the cut-off population, a fresh test window per refit, machine acceptance checks, and the reversal of the risk-gated-merge design's recall-test non-goal. Holds up FW-10 only."
    *   Location: CUJ 7 and Part G wording (S9-STY-6).
    *   Change: "A maintainer runs `tools/refit/fit.py`, then `reviewer refit report`, and opens the pull request with the report as its body."

### [Issue 12] [`egm-zoom-out`, `egm-design`, `egm-comprehension`, `egm-inventive-catalyst`, `egm-style`] - Severity: Major (A-11: stage 5 to the ruleset; stage 6 per class)
*   **Affected Scope:** funnel rows 5-6 (37-38); F7 133-137; CUJ 2, 5, 6; stage table rows 5-6 (317-318); Part F, Stage 6 475-476; NFR Latency 773-776; QF3 191; item 37
*   **Discrepancy Description:** Stage 5 repeats the ruleset; stage 6 needs an unforgeable start time, an objection action, a wake-up and a scheduled re-run none of which is defined (IZO-7, DES-6, CO-8, IC-5, S9-STY-5).
*   **Rationale:** The hold pulls in four unsolved problems for the first classes.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; no recorded decision requires a hold.
*   ***Proposed Edit:***
    *   Location: funnel table rows 5 and 6; stage table rows 5 and 6.
    *   Change: row 5 "Exact commit: required checks on this head, branch up to date. Provided by the first ruleset of the risk-gated-merge design; the gate does not re-check it." Row 6 "Hold before merge: a stage a class may declare; off for the first classes."
    *   Location: Part F, Stage 6 (475-476).
    *   Change: "**Stage 6, for a class that declares it.** An objection is any human review, which stage 2 already handles. The hold starts when the required checks on the head complete, a time GitHub records (whether it can be forged is unverified, U-11). A scheduled `merge-gate sweep` re-runs the gate for pull requests on hold; if QF3 shows a scheduled job cannot re-run the required workflow, the sweep re-runs the last run through the API instead, which needs `actions: write`."
    *   Location: CUJ 6 (260-262) and Part F pauses.
    *   Change: "until attribution is recorded" becomes "until a reviewed policy change resumes it; the change records the attribution".

### [Issue 13] [`egm-zoom-out`, `egm-inventive-catalyst`, `egm-design`, `egm-comprehension`] - Severity: Major (A-12: stage 1 inputs)
*   **Affected Scope:** funnel row 1 (33); stage table row 1 (313); QF1, QF3; CUJ 2, 3; Part F, Stage 1 458-463; AF-19; items 33, 36
*   **Discrepancy Description:** A stale snapshot, pushers with no data source, undefined tiers and an undefined bot record (IZO-10, IC-6, DES-11, DES-10, CO-9).
*   **Rationale:** Stage 1 cannot be computed as written.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; consistent with D1 and D2.
*   ***Proposed Edit:***
    *   Location: Part F, Stage 1 (458-463), append.
    *   Change: "The snapshot grants; the gate revokes live: at each run it checks that the author, every account that pushed a commit, and a bot's accountable person hold write permission now (`CollaboratorPermission`, as the human path already does). A snapshot older than 30 days fails stage 1 and the human path's ownership check. A commit whose author is not the pull request's author disqualifies it; whether GitHub reports who pushed is QF1. **Tiers:** `bot` (a registered bot with a clean record) and `person` (an account a person uses, qualifying at the narrowest tier, D2); a class lists the tiers it admits. **Bot records:** computed from F2's report, grouped by bot account: merged pull requests, reverts, `hotfixed` and changes requested over the target sheet's lookback; `reviewer outcomes --by-bot` prints the onboarding report a register change cites."
    *   Location: CUJ 3 (226-234).
    *   Change: delete "The agent's note can only make the threshold stricter."
    *   Location: QF1.
    *   Change: append "Does GitHub's API say which account pushed each commit, and can that be forged? Holds up stage 1's pusher check."

### [Issue 14] [`egm-zoom-out`, `egm-design`] - Severity: Major (A-13: docs-only and native code-owner review during the overlap)
*   **Affected Scope:** Overview 12-15; QF1 181-183; F7; Part F, Stage 1; NFR Rollout 777-781
*   **Discrepancy Description:** Docs-only's place and native code-owner review's role during the overlap are unstated (ZO-8, DES-12).
*   **Rationale:** Two unreviewed paths with different author rules.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; consistent with D1.
*   ***Proposed Edit:***
    *   Location: Part F, Stage 1, append; QF1, append.
    *   Change: "Docs-only becomes a `merge-gate` rule class; until it does, native settings govern it as the risk-gated-merge design's Part 2 says. For deliberately unowned paths, stage 1 requires the author to own no path at all in the snapshot only when the class allowlist is unowned, and requires an onboarded bot otherwise." QF1: "If yes (GitHub treats a team member like a lone owner), set required approvals back to 1 wherever Part 2 is live, and stop counting native code-owner review as a backstop."

### [Issue 15] [`egm-design`] - Severity: Major (A-14: certifying reviews were written by people)
*   **Affected Scope:** F6 129-132; CUJ 3; Part F, Stage 2
*   **Discrepancy Description:** Agents can review under people's accounts, so review labels may not be human (DES-8).
*   **Rationale:** A certifying label must be a person's judgement.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: "How a class is certified", Failure bullet; F2's columns (A-17).
    *   Change: "The 30-item audit also checks that each sampled first review was written by a person; if it cannot show that, history sizes classes but does not certify them." Add the report column `reviewer_agent_trailers`: whether the reviewing account's own pull requests carry agent `Co-authored-by` trailers.

### [Issue 16] [`egm-design`, `egm-zoom-out`, `egm-structural`, `egm-implementation-readiness`] - Severity: Major (A-15: F1's configuration gap and the guard's plan)
*   **Affected Scope:** Overview 53; F1 103-106; Part A 321-332; items 2-5 (853-880)
*   **Discrepancy Description:** The `guidance:` list and `promptDir` still come from the pull request's `.review/config.yaml` (`internal/config/config.go:29`, `:89`; `internal/laneb/gather.go:66-67`); item 3 is unnecessary (`gather.go:27` already takes `base`); Part A says "contents API" but FW-1 uses git (DES-2, IZO-11, ST-14, IR-3, IR-4, IR-22, ZO-14).
*   **Rationale:** The guard leaves a live injection path and its plan disagrees with itself.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; checked.
*   ***Proposed Edit:***
    *   Location: Part A bullets (326-332) and F1.
    *   Change: "read each guidance file at the base commit through `git show <base>:<path>` (staged runs read at `HEAD`); if the pull request changes `.review/config.yaml`, the lane reads no guidance and no prompt overrides for that run and says so in the summary". Drop F1's "or the lane refuses to run".
    *   Location: item 2.
    *   Change: add `internal/diff/diff.go` and its test: an exported `ShowFile(ctx, root, rev, path string, limit int64)` that keeps the 1 MiB bound and refuses paths outside the repository; `internal/laneb/assemble_test.go` gains cases for an edited guidance list, an edited `promptDir`, and a staged run.
    *   Location: item 3.
    *   Change: delete it (renumber nothing; mark "removed").
    *   Location: item 4.
    *   Change: "the tool path is made absolute before `cmd.Dir` is set; the directory is created with mode 0700 and removed on every exit path; FW-0 runs both real command-line tools with the change (U-25)".

### [Issue 17] [`egm-design`, `egm-codebase-details`, `egm-style`] - Severity: Major (A-16: F2's credit, the tool's own label list, label names)
*   **Affected Scope:** F2 107-113; Part B 336-343; item 8
*   **Discrepancy Description:** The window and cap belong to `reviewer risk`; the hidden list is trusted only in the tool's own comment (`cmd/reviewer/riskcmd.go:486-513`); label names differ from the code (DES-19, CB-2, S9-STY-2).
*   **Rationale:** Accuracy.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: F2 and Part B.
    *   Change: "`reviewer risk` anchors the history window at the merge base and marks a capped read incomplete"; "risk labels are read from the hidden list in a comment written by the tool's own login, using `findRiskComment`'s rule, and from none when that login is unknown; per-label rates for older pull requests come from labels recomputed at each merge base"; use `reverted`, `hotfixed` and `modified-later` beside the existing `## Risk labels` table.

### [Issue 18] [`egm-implementation-readiness`] - Severity: Major (A-17: FW-2's columns, anchoring and marker)
*   **Affected Scope:** items 8-10 (902-926)
*   **Discrepancy Description:** Return types, interfaces, flags, CSV columns and the marker's placement are unspecified (IR-7, IR-8).
*   **Rationale:** An engineer would have to decide them.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: item 8.
    *   Change: "New columns, in order after the existing ones: `author_type` (User or Bot), `head_sha`, `merge_sha`, `ci_at_merge` (success, failure or none), `stage1`, `stage2` (pass or a reason code), `risk_labels_tool`, `reviewer_agent_trailers`. Flags `--owners-snapshot FILE` and `--agents FILE` (in `flags.go`). The per-label table's denominator is the merged pull requests carrying the label."
    *   Location: item 10.
    *   Change: "`ListCheckRuns(ctx, repo, sha) ([]CheckRun, error)` and `GetCombinedStatus(ctx, repo, sha) (CombinedStatus, error)`, added to `outcomeReader` and its fake; the conclusion is failure if any check run or status failed, success if all succeeded, otherwise none."
    *   Location: item 9.
    *   Change: "Only `since` changes (the window's end is already the merge base); a new commit-time read for the merge base is added to `riskReader` and its fake. The marker sits on its own line above `<!-- rv:risk-labels ... -->` (`internal/reporters/risk.go`, its test and `testdata/golden/risk.md`). `HistoryIncomplete` is set when the cap applies, `HistoryUnavailable` when a read failed; incomplete keeps `risk/history` if any read file has a revert. The marker is read by `reviewer outcomes` and the scan; the gate does not read the risk record."

### [Issue 19] [`egm-implementation-readiness`, `egm-zoom-out`] - Severity: Major (A-18: the revert detector)
*   **Affected Scope:** F2 109; items 6, 8, 9
*   **Discrepancy Description:** No signature, result type, matching rule or expected results; `risk/history` keeps a separate subject check (IR-5, ZO-13).
*   **Rationale:** "One detector" is not yet true.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; `findReverts` exists at `cmd/reviewer/outcomes.go:480`.
*   ***Proposed Edit:***
    *   Location: item 6.
    *   Change: "`revert.Match(earlier, later []ghclient.ChangedFile) Result`, with `Result` one of `Reverted`, `Partial` or `Unknown`. A file is reverted when the later patch's added lines are the earlier patch's removed lines and the reverse, ignoring whitespace-only lines, following renames at both ends; patches against different bases compare by line content, not position. A missing patch gives `Unknown`. `findReverts`' title and body rules stay as hints that choose which earlier pull request to compare. `risk/history`'s subject check calls the same detector when patches are available. Tests, each with its expected result: exact revert (Reverted), half reverted (Partial), title only (Unknown), revert of a revert (Reverted), missing patch (Unknown)."

### [Issue 20] [`egm-zoom-out`, `egm-implementation-readiness`] - Severity: Major (A-19: one owner for merge-path logic)
*   **Affected Scope:** Stage ownership 305-318; items 7, 8, 23, 33, 34, 39
*   **Discrepancy Description:** Patch identity and the never-qualify list each defined twice; `internal/funnel` duplicates the parent's `internal/policy` (ZO-7, IZO-14, IR-6, IR-16).
*   **Rationale:** Copies drift; a never-qualify path could merge.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. With the shadow judge in version 1, patch identity is needed now, so its package is built in FW-6.
*   ***Proposed Edit:***
    *   Location: item 7.
    *   Change: replace `internal/funnel` with "`internal/policy` (Create, pulling the risk-gated-merge design's PR-62 evaluator forward): `Stage1(Input) (bool, Reason)` and `Stage2(Input) (bool, Reason)`, with a closed `Reason` list covering drafts, forks, the kill switch, never-qualify paths, size, people's reviews, pauses and caps; `neverAllowlist` moves here from `cmd/reviewer/owners.go`, so there is one list; `reviewer outcomes` supplies past pull requests' inputs from the snapshot and register files given by flag."
    *   Location: item 23.
    *   Change: patch identity moves to `internal/patchid` (pure), and the artifact decoders to `internal/permit` (pure); FW-8 adds `internal/policy`, FW-9 adds `internal/patchid` and `internal/permit` to the gate's import allowlist, with `imports_test.go` in each step's file list.

### [Issue 21] [`egm-design`, `egm-zoom-out`] - Severity: Major (A-20: recount the gate's calls)
*   **Affected Scope:** NFR Latency 773-776; Part F, Stage 4; item 35
*   **Discrepancy Description:** The gate's new reads are not counted against its 60-second budget; line 773 contradicts itself (DES-15, ZO-15).
*   **Rationale:** The budget is a stated requirement of the parent.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: NFR Latency (773-776).
    *   Change: replace with: "The gate's calls per run: the risk-gated-merge design's six (pull request, reviews, permissions, policy file, comparison, comment and status), plus the snapshot and register (2, contents reads at the base), pause issues (1 search), live permission checks for the author, pushers and a bot's accountable person (1 to 3), caps (1 search for today's merges), the holdout artifact (2: lookup by name, then its run), and, under F8, the permit artifact (2). About 15 calls; the G7 sandbox measures the time (U-5, U-21)."
    *   Location: item 35.
    *   Change: drop the event filter; see A-21 for the lookup.

### [Issue 22] [`egm-implementation-readiness`] - Severity: Major (A-21: how the gate finds trusted-job artifacts)
*   **Affected Scope:** items 24, 30, 34, 35, 39
*   **Discrepancy Description:** `ListWorkflowRuns` always filters by head SHA (`internal/ghclient/stream.go:171-209`); search window, ties and missing artifacts are undefined (IR-15).
*   **Rationale:** The gate cannot find a scheduled run's artifact by head SHA.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; the holdout artifact makes this a version 1 need.
*   ***Proposed Edit:***
    *   Location: item 35 and item 34's `artifact.go`.
    *   Change: "`ghclient.ListArtifactsByName(ctx, repo, name)` reads the repository's artifacts with that name (GitHub's artifact list filtered by name; unverified that it returns the run's ID and branch, U-5), newest first; for each, `GetWorkflowRun` checks path, event, branch and conclusion; the first that passes wins; none means 'waiting: needs a human review'. Artifact names: `holdout-<pull request number>`, `seal-<patch id>`, `permit-<patch id>`. `scipfetch.Unzip` reads the archive. Callers and fakes: `cmd/merge-gate/artifact.go`, its test, and `internal/ghclient`'s fake."

### [Issue 23] [`egm-zoom-out`, `egm-design`, `egm-inventive-catalyst`] - Severity: Major (A-22: bind a pass and resist re-rolls)
*   **Affected Scope:** F5 126; F8 141-144; CUJ 4; Part D 374, 389-392; Part E 430-434; Part F, Stage 4; items 30, 31, 39
*   **Discrepancy Description:** Force-pushing back to a passed patch, or reopening it as a new pull request, escapes sticky rejection and the single draw; a pass is not bound to the judge's policy or model; files the judge read can change underneath it (IZO-15, DES-3, DES-4, IC-3).
*   **Rationale:** Cheap binding closes the escapes.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. DES-4's re-judge on files the judge read applies again because the agent loop stays; DES-3's successor and path-overlap keys stay dropped (margin, not certification, under D6).
*   ***Proposed Edit:***
    *   Location: Part F, Stage 4.
    *   Change: append: "The gate uses the newest permit for this pull request; its pull request number and patch identity must match the current head, and it must be newer than the latest push. A pass is bound to the judge policy's hash and the model ID; a change to either voids it. A pass is also void when any file the judge read (from its tool log) changed between the judged base and the current base. Judge and record run in one run; record always runs, and a cancelled, failed or unrecorded judge run counts as a rejection. A rejected patch identity never qualifies again, in any pull request."
    *   Location: Part D, scan.
    *   Change: "draws holdout membership once per pull request" becomes "once per pull request and patch identity; a new pull request carrying a patch identity already drawn inherits that draw".

### [Issue 24] [`egm-design`] - Severity: Major (A-23: the holdout's route to the gate and an honest blinding statement)
*   **Affected Scope:** F7 133-137; QF7; CUJ 1; diagram; stage table; scan 371-375; Part F, Holdout 477-482; NFR Latency
*   **Discrepancy Description:** The version 1 holdout has no producer, artifact or stage-table row; rule-class eligibility is public, so blinding is weak (DES-5).
*   **Rationale:** The gate cannot learn membership, and the blinding claim overstates.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; applies because DEC-2 was rejected.
*   ***Proposed Edit:***
    *   Location: stage table, new row after row 2.
    *   Change: "| Holdout | Scan job | A random draw (crypto/rand) with the class's share h from the target sheet, once per pull request and patch identity, recorded in the decision bucket | Scan | Pull request number | Decision bucket; artifact `holdout-<number>` | Looks up the artifact; a missing or unreadable artifact means 'waiting: needs a human review' |"
    *   Location: Part F, Holdout (477-482).
    *   Change: replace the second sentence with: "The gate reads membership only from the scan's `holdout-<number>` artifact; the judge's records do not carry it. Because rule-class eligibility can be computed from public inputs, a reviewer who checks can tell a held-out pull request; the weekly report compares held-out reviews with reviews of ineligible pull requests, and if the gap passes the target sheet's limit for four weeks, the class certifies on the post-merge audit alone."
    *   Location: diagram and NFR Latency.
    *   Change: name `holdout-<number>` in both (A-35).

### [Issue 25] [`egm-structural`, `egm-comprehension`, `egm-style`] - Severity: Major (A-24: early reveal and the seal statement)
*   **Affected Scope:** Part D, Sealing; What each person sees 504; AF-22; items 23, 24, 27
*   **Discrepancy Description:** The early-reveal command, its users, the exposure row and the effect on labels are undefined; the seal statement overreaches (ST-5, CO-10, S7-STY-6).
*   **Rationale:** The only exit from blinding is unspecified.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; applies because DEC-2 was rejected.
*   ***Proposed Edit:***
    *   Location: Part D, after Sealing.
    *   Change: insert: "**Early reveal (lower priority).** A maintainer dispatches `flywheel-reveal.yml` with a pull request number and `early: true`. The run waits in the `flywheel-reveal` environment until another maintainer approves it, with GitHub's self-review prevention on, so neither the author nor an agent under the author's account can approve it (unverified, U-26). It posts the sealed record and writes an exposure row (pull request, head, who asked, who approved, when, what was shown). The pull request leaves the blinded set: its review stops counting as a holdout case, and stays in the learning data marked as exposed."
    *   Location: What each person sees, last row; FW-6 item 24.
    *   Change: "through a command" becomes "through an approved dispatch of the reveal workflow (Part D)"; item 24's `reveal` gains `--early`.

### [Issue 26] [`egm-implementation-readiness`, `egm-style`] - Severity: Major (A-25: trusted jobs' behaviours, thresholds and actions)
*   **Affected Scope:** F5 127; Non-Goals 162-165; QF7; Part F, Holdout; ADR-0042 row; item 24
*   **Discrepancy Description:** Candidates, quiet period, spend, the trip watermark, "fails loudly", the guessability limit, the reveal's discovery and the day-one ranking's file and purpose are undefined (IR-11, S7-STY-3).
*   **Rationale:** Measurements need thresholds and actions.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; applies in full because DEC-1, DEC-2 and DEC-6 were rejected.
*   ***Proposed Edit:***
    *   Location: Part D, scan bullet; FW-6 item 24.
    *   Change: "**Candidates** are open pull requests whose head passes stages 1 and 2 in shadow for some class and has been quiet for 15 minutes; the **sample** is a random share of the others, set in the target sheet. **Spend** is the sum of each judge run's recorded tokens times the provider's price, per calendar week (UTC). The scan reuses `ListOpenPullRequests`. The trip job keeps a watermark (the newest merge, deployment and incident it has copied) in the learning bucket. **Falling behind:** if an open pull request's current head has gone unrecorded for more than 2 hours, or two scan runs in a row fail, the trip job opens an issue labelled `flywheel/behind`; F0's and F5's checks include it. The jobs exit non-zero on failure 'because they write records, not reviews'."
    *   Location: Part F, Holdout.
    *   Change: the guessability limit and action as in A-23.
    *   Location: Part D, reveal bullet.
    *   Change: "finds pull requests closed or merged since its last run from the learning bucket's watermark, skips any that already carry `<!-- rv:sealed -->`, and posts one comment with that marker: verdicts, membership, inputs digest, nonce and the seal hash".
    *   Location: Non-Goals 155-156 and the scan bullet.
    *   Change: "**The day-one ranking** (`internal/ranking/dayone.go`, a fixed table of points for risk labels, files and lines changed, and owner groups) is stored for every head. It is the baseline every refit report compares a score against, and it lets the target sheet see how a ranking would have split outcomes before any model exists (D8)."

### [Issue 27] [`egm-implementation-readiness`, `egm-codebase-details`] - Severity: Major (A-26: the store schema and identity formats)
*   **Affected Scope:** Stage ownership; Part D, Record rules; items 22-24
*   **Discrepancy Description:** Record fields, `shadow`'s type, patch identity's byte format, object keys, the holdout draw's rules and the seal's format are unspecified (IR-10, CB-4, CB-5).
*   **Rationale:** The schema freezes once written.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; applies in full because DEC-2 and DEC-3 were rejected.
*   ***Proposed Edit:***
    *   Location: FW-6 item 22 and Part D, Record rules.
    *   Change: "`shadow` is an enum (`shadow`, `live`) with no zero value. **Patch identity** (version 1): SHA-256 over, for each file sorted by path, `path NUL previous-path NUL status NUL patch NUL`; void when any patch is missing or truncated or the list reaches `ghclient.MaxCompareFiles`. **Object key:** `<repository id>/<kind>/<date>/<run id>-<attempt>-<job>.jsonl`. **Holdout draw:** one per pull request and patch identity; the share is the largest h among the classes the pull request qualifies for; source crypto/rand; the probability is recorded with the draw; if the decision bucket cannot be read, no draw is made and the pull request is not eligible. **Seal:** SHA-256, 32-byte nonce, canonical JSON with sorted keys and no whitespace. Each kind's full field list is in `docs/store-schema.md`."

### [Issue 28] [`egm-design`] - Severity: Major (A-27: store no person logins)
*   **Affected Scope:** Non-Goals 160-161; Part D, Record rules 406-407; NFR Privacy; item 22
*   **Discrepancy Description:** Keyed hashes of people's logins are unnecessary under D2 (DES-14).
*   **Rationale:** Less personal data, and no hash key to manage.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; consistent with D2.
*   ***Proposed Edit:***
    *   Location: Part D, Record rules; NFR Privacy; item 22.
    *   Change: "Logins are replaced by keyed hashes; bot accounts keep their names" becomes "Records hold an account's type (person or bot), never a person's login; bot accounts keep their names (D2). Pull request numbers and commit hashes can still be joined to GitHub to find who wrote a change; that risk is accepted, and the buckets are readable only by the named identities."

### [Issue 29] [`egm-design`] - Severity: Major (A-28: what "confidence" means)
*   **Affected Scope:** title (2); Overview 17-20; Non-Goals; Future Improvements
*   **Discrepancy Description:** The requester's per-pull-request confidence number maps to nothing the design produces; "flywheel" is undefined (DES-18).
*   **Rationale:** The requester's ask must be traceable.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. The mapping follows the brainstorm's round-1 definition (confidence is how far the estimate can be relied on for this pull request); the author should confirm it.
*   ***Proposed Edit:***
    *   Location: Overview, after line 20.
    *   Change: insert: "**Risk and confidence.** The requester asked for a risk number and a confidence number per pull request. Risk is the score (F9), once one exists; until then, the day-one ranking stands in, in shadow. Confidence is recorded from version 1 in two parts: for the pull request's class, the upper bound on its failure share at the current case count ('How a class is certified'); for the pull request, whether the k judge runs agreed and covered every hunk. 'Flywheel' here means that every pull request's record makes the next certification or refit better informed."

### [Issue 30] [`egm-structural`, `egm-style`] - Severity: Major (A-29: evidence and status stated accurately)
*   **Affected Scope:** Overview 12-15, 26, 59; The Problem 66-72, 77-83; Part B 347
*   **Discrepancy Description:** The pilot's scope, the team figures' source, the parent's status, RADAR and GreenLight's roles, and "about half wrong" are stated loosely (ST-7, S7-STY-2, S7-STY-4).
*   **Rationale:** Accuracy.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: The Problem 68-69 and 77-80.
    *   Change: "a pilot over 467 merged pull requests in eight repositories that are not the team's, each with one human author and no human review, found 3.2% would have qualified; its 1 revert is an outcome without review"; "The team figures (more than 90% agent-written, a person reads every pull request) are the requester's, pending PR-60 on a team repository."
    *   Location: The Problem line 81.
    *   Change: "Labels made by tracing fixes back to earlier changes are about half wrong in published checks" becomes "In a manual check of 38 Apache projects, only about half of the commits the SZZ method called bug fixes were bug fixes (Herbold et al., Empirical Software Engineering, 2022)".
    *   Location: Overview 12-15 and line 26.
    *   Change: "The risk-gated-merge design is Proposed; its docs-only class ships only if its sandbox tests pass, and version 1's rule-only merges hold only if QF2 passes." Line 26: "RADAR's review agent can only reject; GreenLight's model verdict approves inside its trusted cohort."
    *   Location: lines 82 and 347.
    *   Change: add "at 95% confidence, per class"; replace "for years" with "about 125 weeks at 20 pull requests a week with a 10% eligible share (see 'Yield, cost and quota')".

### [Issue 31] [`egm-comprehension`, `egm-structural`] - Severity: Major (A-30: restate the decisions)
*   **Affected Scope:** every citation of D1 to D8, "response N" and "as amended" (163, 199, 303, 461, 510, 517-520, 534, 542, 565, 621, 647, 653, 687, 694, 707, 714, 718, 726, 1106, 1129); 397, 777, 808
*   **Discrepancy Description:** Decisions are cited by number but never stated; D6 is cited by ADR-0041 but never quoted (CO-5, ST-13).
*   **Rationale:** A reader cannot check what the design rests on.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Comprehension gap.
*   ***Proposed Edit:***
    *   Location: new H2 after The Problem (before line 97, "Goals").
    *   Change: insert:

        ```markdown
        ## Decisions this design rests on

        From the brainstorm brief ([`briefs/data-flywheel-concepts_brief.md`](briefs/data-flywheel-concepts_brief.md),
        "Decided by the author"), with the amendments the author made while drafting:

        | # | Decision |
        | --- | --- |
        | D1 | Stage 1 reads ownership from a reviewed snapshot in the base-commit policy file; native code-owner review stays on until the gate's human path enforces ownership from it; the team-owner case (QF1) is tested first. |
        | D2 | Measured track records exist for bot accounts only. A person's account qualifies by a fixed rule at the narrowest tier; tripwires pause a class and a repository, not a person; automatic recounts only narrow. |
        | D3 | The gate never reads the store. The trusted jobs may read it for earlier rejections and holdout draws, behind a locked retention policy and a daily check. |
        | D4 | One table states, for each stage, who computes it, from what, on which trigger, bound to what, stored where, and what the gate re-checks; records are keyed by the change's patch identity. |
        | D5 | Only the judge's verdict and holdout membership are hidden, until merge or close. Holdout and ineligible pull requests look the same on the pull request page, in the gate's status and in comments; the trusted jobs' artifacts, which repository readers can probably download, carry membership for the gate; how guessable membership is gets measured. |
        | D6 | "A model on the merge path may only reject; its pass earns no credit toward any target; only a schema-valid pass from a closed safe-category list counts; rules check that it covered every changed file; any rejection sticks for the pull request; a live pass needs every one of k runs; canaries test it; it runs outside the pull request and holds no write credential; its failure, absence or incomplete coverage means not eligible." |
        | D7 | A class is certified on blinded review verdicts or a post-merge audit; severe outcomes act as tripwires; a target sheet sets each class's target, the holdout share and the numeric defaults. |
        | D8 | No public-data prior; the score comes last, after rule classes, and only if they leave coverage the team wants; day one's shadow ranking uses a hand-set size-and-path table. |

        **Choices made while drafting:** the judge's permit reaches the gate as an artifact of the
        trusted record job's run, trusted by workflow file, event, default branch and success; the
        store is versioned files in buckets in a project of its own; the judge is an agent loop
        inside `reviewer` over source held in memory, with tools that list and read the change's
        diff.

        **After the design review** the author kept the recorder, the store, the shadow judge, the
        holdout, the seal and reveal, the target sheet and the day-one ranking in version 1:
        "Regardless of whether the recorder or store or shadow judge are needed, those components are
        required to collect the data that would make future training possible. We want to build
        towards collecting data to improve the tools long term."
        ```
    *   Location: each "response N" citation.
    *   Change: replace with a short quote of the requester's words (the brief's "Context from the requester" or the hypothesis's round-2 responses); replace "as amended while drafting" with the current statement; write "the sandbox step (FW-0, Detailed Implementation Plan)"; link the inventory row at 808; give every cited ADR its title and a link.

### [Issue 32] [`egm-structural`] - Severity: Major (A-31: every "Rejected by author" traceable)
*   **Affected Scope:** Alternatives 515-750
*   **Discrepancy Description:** Several rejections cite no recorded decision; AF-2 cites response 3, which the brief says is not a rejection (ST-6, ST-11).
*   **Rationale:** A rejection the record does not support misleads.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: AF-2, AF-14.
    *   Change: AF-2 becomes "Not chosen: rules cannot rank ordinary changes or read whether a change alters behaviour, and the author's goal is long-term improvement from data"; AF-14 becomes "Not chosen: an App is slow to obtain (the requester's answer), and nothing here depends on one".
    *   Location: AF-8 to AF-9c, AF-11 to AF-13, AF-15 to AF-17.
    *   Change: cite "a choice made while drafting (Decisions this design rests on)"; AF-8's reason becomes "Rejected by author: the judge is an agent with read-only tools, including diff tools; the expectation is that one call over the diff would reject more changes whose safety depends on nearby code".
    *   Location: AF-7, AF-9c, AF-12, AF-15, AF-16.
    *   Change: add a one-line trade-off each; AF-16's con becomes "deleting personal data means rewriting git history; this design keeps erasable records in an unlocked learning bucket".

### [Issue 33] [`egm-structural`, `egm-codebase-details`, `egm-style`] - Severity: Major (A-32: changes to recorded decisions and ADR items)
*   **Affected Scope:** Changes to recorded decisions 506-513; items 27, 32, 38, 44; item 23
*   **Discrepancy Description:** No timing column; ADR-0045 missing; ADR-0016, 0024 and 0035 are Accepted, so they are superseded, not amended; three ADR items are empty (ST-9, CB-6, S9-STY-4).
*   **Rationale:** `tools/checkadrs` enforces supersession links.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; ADR-0016, 0024 and 0035 show "Status: Accepted"; ADR-0033 is Proposed.
*   ***Proposed Edit:***
    *   Location: "Changes to recorded decisions" (506-513).
    *   Change: promote to H2 after Risks and Limits; add a "When" column (ADR-0041 at FW-8; 0042 and 0043 at FW-6; 0044 at FW-7; 0045 at FW-10); add ADR-0045 (the score table, refits as reviewed pull requests, and the reversal of the risk-gated-merge design's recall-test non-goal); replace "amends ADR-0016, ADR-0024" and "amends ADR-0035" with "supersedes in part", each with the status-block edits and links in both directions; ADR-0044 records the judge's standing under ADR-0012 (the gateway's scan stands in for the lane's abort) and ADR-0033 (a second caller of the conversation interface); ADR-0042 records that `reviewer` has no cloud client.
    *   Location: items 27, 32, 44.
    *   Change: one Proposed Changes line each, naming the ADR's decision and the ADRs whose status blocks change.

### [Issue 34] [`egm-zoom-out`, `egm-comprehension`] - Severity: Major (A-33: context by pointing to the parent)
*   **Affected Scope:** whole document (12-15, 99, 173, 184-185, 283, 321-332, 420-425, 453, 460-461, 773-781)
*   **Discrepancy Description:** The design assumes the reader knows `reviewer` and the risk-gated-merge design (IZO-9, CO-3, CO-4).
*   **Rationale:** Context is needed; restating the parent would drift.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Comprehension gap.
*   ***Proposed Edit:***
    *   Location: end of Overview (after line 62).
    *   Change: insert: "**What this relies on from the risk-gated-merge design** ([`risk-gated-merge.md`](risk-gated-merge.md)): its Background (`reviewer`, its two lanes, the review workspace) and Terms; `merge-gate`, the pinned required workflow that replaces the native approval rule (Part 4); the human path and its carry-over rule; the compiled never-qualify list; the kill switch; the gate's import allowlist and its budget of about six calls in 60 seconds; G7's forgery tests; and PR-60 to PR-66. The agent that opens a pull request turns on GitHub's auto-merge, as in that design's CUJ 3; nothing in `reviewer` merges." Use "the tool's repository" and "a team repository" throughout.

### [Issue 35] [`egm-structural`, `egm-comprehension`, `egm-zoom-out`, `egm-style`] - Severity: Major (A-34: Terms, and one name for each thing)
*   **Affected Scope:** whole document; 33-39 against 311-319; 975, 1027
*   **Discrepancy Description:** Undefined terms; "change classifier" and "judge" for one stage; `internal/scan` shares its name with the scan job (ST-12, CO-11, CO-12, CO-13, CO-17, ZO-11, S9-STY-3).
*   **Rationale:** Comprehension.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; the rename applies because FW-5 stays.
*   ***Proposed Edit:***
    *   Location: new H2 after Non-Goals.
    *   Change: insert a Terms list: **judge** (stage 4; "change classifier" names its job); **recorder** (the four trusted workflows together); **record job** (the judge workflow's second job); **store** (the two buckets); **record**, qualified each time (a store row, the risk record, a bot's track record); **candidate**, **quiet period** (A-25); **`clean`** (the only reason a pass may carry: every part of the change is in a named safe category); **first decisive review** (the first human review that approves or requests changes); **decision-time inputs** (the patch identity, the file list, the policy and snapshot hashes, the risk labels recomputed at the merge base, and the day-one ranking); **reach** and **risk map** (from `reviewer risk`, see the risk-gated-merge design); **tier** (A-12); **label tier** (a group of labels by strength: severe outcomes, audited review verdicts, unaudited signals); **weak label** (an event against a set of pull requests, before attribution); **certified class**, **holdout**, **case**, **canary**, **k**, **authority**, **pause issue**, **kill switch**. Add one sentence each on how hotfixes and changes after review are detected (by `reviewer outcomes`), what an incident excludes at stage 2 (every class in the repository while an incident issue is open) as against stage 7 (a pause), and why QF1's team case matters.
    *   Location: throughout; FW-5.
    *   Change: "judge" for stage 4 everywhere, with "the change classifier (the judge)" once in the funnel table; the same stage labels in both tables; CUJ 1's subject is "the reveal job"; `internal/workspace/scan` moves to `internal/secretscan`.

### [Issue 36] [`egm-structural`, `egm-zoom-out`, `egm-comprehension`] - Severity: Major (A-35: what the gate reads; the diagram)
*   **Affected Scope:** [Line 46](../../data-flywheel.md#L46); diagram 278-301; F5; Non-Goals 157-158
*   **Discrepancy Description:** Line 46 misstates the trust boundary; the diagram omits the holdout artifact, pause issues and the release listing (ST-4, ZO-9, CO-6).
*   **Rationale:** Comprehension.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: line 46.
    *   Change: "The gate never reads the store. It reads policy files at the base, GitHub's state, pause issues and the trusted jobs' artifacts."
    *   Location: diagram (278-301).
    *   Change: replace with:

        ```text
         pull request (untrusted)                     team deploy workflows
           | pull_request event                         | deploy-record step
           v                                            v
         review and risk jobs (advisory)            GitHub deployments, incident issues
                                                        |
         TRUSTED WORKFLOWS (default branch; schedule or dispatch)
           scan   --dispatch-->  judge (flywheel-model) --encrypted--> record (flywheel-store)
             |  artifact holdout-<n>                                     | artifacts seal-, permit-
             |                trip: CI, deploys, incidents, reverts --> pause issues
             |                reveal: sealed record at merge or close
             v                                                         v
         STORE: decision bucket (locked) + learning bucket      merge-gate (pinned)
           read by trusted jobs and maintainers, never the gate  reads policy files at base,
             |                                                   GitHub state, pause issues,
             v                                                   holdout and permit artifacts
         refit report, weekly reports, release listing           -> auto-merge or a person
        ```

### [Issue 37] [`egm-structural`, `egm-design`, `egm-comprehension`] - Severity: Major (A-36: Open Questions)
*   **Affected Scope:** Open Questions 176-202; Part D 394-397; CUJ 2
*   **Discrepancy Description:** No sandbox step per question; QF7 has no "holds up"; no lock question; QF4 and QF8 silently missing; deploy kinds named late (ST-10, DES-22, CO-16, ST-15).
*   **Rationale:** Each question must say how it is answered and what it blocks.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; QF7 and the lock question apply because DEC-2 and DEC-3 were rejected.
*   ***Proposed Edit:***
    *   Location: Open Questions.
    *   Change: each question ends "Answered by FW-0, row N"; lines 178-179 read "Statements about GitHub or cloud behaviour are unverified until the named sandbox row has run"; QF7 adds "Holds up the blinding claim for rule classes (F7)"; add "QF11. Does a locked retention policy combined with versioning stop an administrator deleting or replacing an object, and does expiry behave as Part D states? Holds up F5 and F8"; QF2 adds "Does auto-merge stay on when the gate's run fails while waiting (U-12)?"; add a note "QF4 and QF8 were answered while drafting (Decisions this design rests on)". Define the two deploy kinds before line 56 ("automated deploys of every merge, and batched releases a person deploys") and use those names throughout. Give AF-9b and AF-9c the numbers AF-27 and AF-28. Order Part F by stage number.

### [Issue 38] [`egm-implementation-readiness`, `egm-comprehension`] - Severity: Major (A-37: the order of work)
*   **Affected Scope:** Order of work 815-832; FW-0; FW-3; FW-6; FW-10
*   **Discrepancy Description:** Text and table disagree; cycles (FW-0 needs FW-6's bucket; FW-3 needs FW-7's cost); FW-0 is prose (IR-18, CO-15, IR-23).
*   **Rationale:** The plan cannot be followed in order.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: Order of work.
    *   Change: line 817 reads "FW-1, FW-2, FW-4 and FW-5 have no dependency"; drop "each step is useful if nothing after it is built" for FW-0 and FW-5; FW-8's "Depends on" adds "PR-61 to PR-66 of the risk-gated-merge design"; split FW-0 into FW-0a (no code; before everything) and FW-0b (after FW-6's apply: identity binding, bucket lock in a scratch bucket); FW-3 sets a provisional cost ceiling, revised after four weeks of FW-7; FW-6 makes no dispatches until FW-7 merges; the recorder keeps raw inputs so FW-10's features can be recomputed from FW-6's first day.
    *   Location: FW-0 item 1.
    *   Change: heading "sandbox tests and team baseline"; Goal column "QF1, QF2, QF3, QF5, QF7, QF11"; body as a table with columns Question, Where run, Result, Decides; the baseline file is `docs/designs/trials/risk-gated-merge-baseline.md`, completed by the author on a team repository.

### [Issue 39] [`egm-zoom-out`, `egm-design`, `egm-implementation-readiness`] - Severity: Major (A-38: the release listing by ref range; the deploy-record step)
*   **Affected Scope:** F4 120-123; QF5; CUJ 6; Part C 351-364; items 13-16
*   **Discrepancy Description:** Ref ranges cover both deploy kinds; the deploy-record action adds cost and forgeable records; listing details are missing (IZO-12, ZO-12, DES-21, IR-9).
*   **Rationale:** Simplify the listing; specify what it reuses.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid except the deferral of the deploy-record step, which conflicts with the author's answer 8 in the brief's "Context from the requester" (which the reviewers could read): "A lightweight system for recording deploys and post-deploy events can be included in this design", ideally helping releases and rollbacks; attribution also needs when and where each ref was deployed, which a ref range does not say. The step stays.
*   ***Proposed Edit:***
    *   Location: Part C (351-364) and item 14.
    *   Change: "`reviewer release --from REF --to REF` lists by ref range: an automated deploy of one merge is one merge commit; a batched release spans two tags. `--deployment ID` resolves to the range since the previous successful deployment to the same environment. A redeploy or rollback of an older ref lists the range in reverse and marks it as a rollback. 'How it merged' is the human path or a class name from the gate's decision; 'outcomes so far' are `reviewer outcomes`' labels with their windows. A commit with no pull request is listed by hash; one with several lists each. Unreviewed pull requests come first, as in CUJ 6. It reuses `PullRequestsForCommit`, `humanReviews`, the outcome attribution code and `findRiskComment`."
    *   Location: item 15.
    *   Change: keep; add "FW-0 checks whether jobs that name an `environment:` already create deployment records (U-23); if they do, the step only sets statuses. Anyone with write access can create deployment records and incident issues; that forgery risk is accepted for labels, and no gate decision reads them."
    *   Location: item 13.
    *   Change: move the paging observation to FW-0 (U-22).

### [Issue 40] [`egm-implementation-readiness`] - Severity: Major (A-39: CLI verbs, flags and exit codes)
*   **Affected Scope:** items 8, 14, 24, 30, 36, 43
*   **Discrepancy Description:** Verbs, flags, validation and exit codes are unspecified; the commands that write records must exit non-zero on failure (IR-12).
*   **Rationale:** An engineer would have to decide them.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: FW-6 item 24, FW-7 item 30, FW-8 item 36, FW-10 item 43.
    *   Change: "`main.go` gains `errRecord`, which exits 3; record commands (`scan`, `trip`, `reveal`, `judge run`, `judge record`) return it on any failure; usage errors exit 2 as today; report commands (`judge report`, `refit report`, `release`) exit 0 with a partial-output warning, as `outcomes` does. Each command lists its flags: `--pr N`, `--patch ID`, `--store DIR`, `--out DIR`, `--early`, `--from`, `--to`, `--deployment ID`, `--table FILE`, `--owners-snapshot FILE`, `--agents FILE`; `flags.go` and `main.go` are in every step that adds a command."

### [Issue 41] [`egm-implementation-readiness`, `egm-style`] - Severity: Major (A-40: FW-8's data formats and gate behaviours)
*   **Affected Scope:** items 33-36
*   **Discrepancy Description:** New class fields against PR-62's, tier values, snapshot layout, cap counting, the human path's ownership rule and the snapshot command are unspecified (IR-17, S9-STY-14).
*   **Rationale:** An engineer would have to decide them.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: item 33.
    *   Change: "Class keys: `name`, `enabled`, `allowlist`, `stages` (a list of stage numbers), `tiers`, `target`, `failure`, `failure_policy`, `holdout_share`, `daily_cap`, `resumed_at`; the policy file's `version` goes to 2. `tier` is `bot` or `person`. The snapshot lists each CODEOWNERS rule's owners expanded to logins, nested teams flattened, individual owners kept as they are, with `made_at` and `made_by`. A day for caps starts at 00:00 UTC. The human path's ownership rule: an approving reviewer must own every changed path in the snapshot."
    *   Location: item 36.
    *   Change: "`reviewer owners snapshot` adds `ghclient.ListTeamMembers`, reads CODEOWNERS from `codeowners.Locations`, and writes `.review/owners-snapshot.yaml`."

### [Issue 42] [`egm-implementation-readiness`] - Severity: Major (A-41: test cases and the Verification Plan)
*   **Affected Scope:** items 10, 13-15, 18, 21, 24-26, 30, 33-36, 39, 40, 42, 43; Verification Plan 1173-1187
*   **Discrepancy Description:** Most items name no test cases; the Verification Plan lacks Terraform, golden-file and goal checks (IR-20, IR-21).
*   **Rationale:** Safety-critical paths need named cases.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: each listed item.
    *   Change: add named cases, first for draw-once and sticky rejection (same pull request, new head; new pull request, same patch; reland), the artifact filters (non-default branch, `pull_request` event, failed run, wrong workflow path, duplicate name, expired artifact), and the gate truth tables the risk-gated-merge design requires.
    *   Location: Verification Plan.
    *   Change: add `terraform fmt -check` and `terraform validate` for `deploy/store`; a `fit.py` run on a fixture (FW-10); one `deploy-record` run in the sandbox; a step per goal check (F0's completeness report, F3's sheet, F4's listing of a past release, F5's import test that the gate never imports a store client); golden paths `testdata/golden/release.md` and `testdata/golden/flywheel-*.yml`, compared by `make test` and updated with `go test ./... -update`.

### [Issue 43] [`egm-implementation-readiness`, `egm-zoom-out`] - Severity: Major (A-42: the judge's verdict contract and configuration)
*   **Affected Scope:** Part E 426-441; item 12; items 28-30; NFR Compatibility 782-784
*   **Discrepancy Description:** Reason list, `clean`, hunk naming, coverage matching, missing patches, the output mechanism, configuration location and missing settings are unspecified; numbers have two homes (IR-14, ZO-10).
*   **Rationale:** The record job cannot check a contract that is not written.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid. The output mechanism is the `submit_verdict` tool (A-8); the one-home question is settled as in the conflicts note at the top.
*   ***Proposed Edit:***
    *   Location: Part E, "What the judge is asked".
    *   Change: append: "**Verdict.** `submit_verdict` takes `{status: pass | reject, reason, files: [{path, hunks: [numbers], category}]}`. Reasons: `clean` (the only reason a pass may carry), `hard_stop`, `unsafe_category`, `possible_regression`, `unclear_intent`, `security_risk`, `injection_attempt`, `withheld_content`, `too_large`, `review_error`. Hunks are numbered from 1 in the order `read_diff` returns them; coverage matches when every file in `list_diff_files` and every hunk of each appears once. A file with no patch gives `withheld_content` before the model runs."
    *   Location: Part E, configuration; NFR Compatibility; item 30.
    *   Change: "Configuration lives in `.review/judge/` at the base commit: `judge.yaml` (provider, base URL, pinned model, k, size limits, turn and token limits, a per-run timeout, sampled share, canary rate), `instructions.md`, `categories.yaml`, and `record.pub`. An absent directory uses the compiled defaults; an invalid file makes every run return 'needs a person'. The target sheet records the evidence for each number and cites `judge.yaml` for the enforced ones." NFR Compatibility lists `.review/judge/` instead of `.review/judge.yaml`.

### [Issue 44] [`egm-codebase-details`] - Severity: Major (A-43: one exact path and one marker per file)
*   **Affected Scope:** Target Files to Create/Modify, 834-1171
*   **Discrepancy Description:** "Modify or Create" markers; directories instead of files; test files that do not exist (no `internal/laneb/gather_test.go`, no `internal/ghclient/write_test.go`) (CB-8).
*   **Rationale:** Exactness.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; checked: `internal/laneb` has `assemble_test.go`, `invalidate_test.go` and `review_test.go`; `internal/ghclient` has `client_test.go`, `graphql_test.go` and `stream_test.go`.
*   ***Proposed Edit:***
    *   Location: items 2, 25, 26, 33, 34, 38.
    *   Change: item 2's tests go in `internal/laneb/assemble_test.go`; item 25's in `internal/ghclient/client_test.go`; items 26, 34 and 38 get one marker per file; item 33 names `internal/policy/policy.go` and `predicates.go` and their tests.

### [Issue 45] [`egm-inventive-catalyst`, `egm-zoom-out`] - Severity: Major (DEC-2: no version-1 holdout, blinding, seal or reveal)
*   **Affected Scope:** Non-Goals 162-165; F5; F7; QF7; CUJ 1; Part D, Sealing; Part F, Holdout; AF-22, AF-23; items 23-24
*   **Discrepancy Description:** Blinding fails for rule classes; certify on audited history and a post-merge audit instead (IZO-5, ZO-5, IC-1).
*   **Rationale:** Remove machinery that cannot deliver blinding.
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The author kept the holdout, blinding, seal and reveal (2026-11-29; consolidated report Section 6). The finding's valid part, that rule-class eligibility is public, is stated honestly with a measured fallback to audit-only certification (A-1, A-23), and the seal is fixed to cover verdicts (A-4).
*   ***Proposed Edit:***
    *   Location: none beyond A-1, A-4, A-23, A-24.
    *   Change: no removal.

### [Issue 46] [`egm-zoom-out`, `egm-inventive-catalyst`] - Severity: Major (DEC-3: the store holds no decision state)
*   **Affected Scope:** Part D 382-400; Non-Goals 157-159; AF-13; NFR; items 21-24
*   **Discrepancy Description:** Every lock-related guard follows from letting the store decide; return to "the merge decision never reads the store" (IZO-4, ZO-4, IC-4).
*   **Rationale:** Simplicity; the lock conflicts with erasure.
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The author kept the D3 amendment (2026-11-29). The conflict with erasure is fixed by splitting the store into a locked decision bucket that holds no personal data and an unlocked learning bucket (A-7).
*   ***Proposed Edit:***
    *   Location: none beyond A-7.
    *   Change: no reversal.

### [Issue 47] [`egm-zoom-out`] - Severity: Major (DEC-4: the judge as one completion over the patch)
*   **Affected Scope:** Part E 414-449; AF-8 to AF-9c; FW-5; item 28
*   **Discrepancy Description:** Replace the agent loop with one completion through `model.Provider` (ZO-3, IZO-3).
*   **Rationale:** The loop cannot see the change and the interface lacks structured output.
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The author kept the agent loop and asked for diff tools (2026-11-29). Both defects behind the recommendation are fixed in A-8: three diff and base tools, coverage from the tool log, and a `submit_verdict` tool in place of a structured-output field.
*   ***Proposed Edit:***
    *   Location: none beyond A-8 and A-42.
    *   Change: no replacement.

### [Issue 48] [`egm-zoom-out`] - Severity: Major (DEC-5: drop the separate target sheet)
*   **Affected Scope:** F3 114-119; Part B 345-349; QF6; FW-3
*   **Discrepancy Description:** Numbers should live once, in the enforced policy file (IZO-6, ZO-10).
*   **Rationale:** Two homes drift.
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The author kept the target sheet (2026-11-29; D7). The drift risk is handled by making each enforced file the source for its numbers and the sheet the record of evidence that cites them (conflicts note; A-1; A-42).
*   ***Proposed Edit:***
    *   Location: none beyond A-1 and A-42.
    *   Change: no removal.

### Nit

### [Issue 49] [`egm-structural`, `egm-comprehension`] - Severity: Nit (A-44: heading levels and Additional Resources)
*   **Affected Scope:** 789-808
*   **Discrepancy Description:** Additional Resources and Future Improvements are H3 under Non-Functional Requirements; the ADR list does not match the body (ST-16, ST-17, CO-18).
*   **Rationale:** Structure and accuracy.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid and cheap.
*   ***Proposed Edit:***
    *   Location: 789, 799, 797.
    *   Change: both headings become H2; the ADR list becomes 0004, 0008, 0009, 0010, 0012, 0016, 0017, 0018, 0022, 0024, 0029, 0031, 0033, 0035, each linked; link each named brief.

### [Issue 50] [`egm-style`] - Severity: Nit (A-45: citations and unsourced claims)
*   **Affected Scope:** Part D 404-405; AF-4; AF-8; AF-18; AF-23
*   **Discrepancy Description:** Uncited GreenLight claim; unnamed scorer; a yield prediction stated as fact; team size repeated; the audit bias's direction unstated (S7-STY-5, S7-STY-8).
*   **Rationale:** Accuracy.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: as listed.
    *   Change: Part D: "(GreenLight's writer sets no value and its table defaults `shadow` to false, meaning authoritative; see `briefs/data-flywheel-goldfish-findings-round2.md`)"; AF-4: "DRS-OSS, which reports an ROC-AUC of 0.895 on ApacheJIT"; AF-8 as in A-31; state the team's size once, in The Problem; AF-23: "an audit misses problems it cannot see, so it errs towards finding too few failures; the holdout's review labels are the check on it".

### [Issue 51] [`egm-style`, `egm-design`] - Severity: Nit (A-46: wording in the FeatureRange)
*   **Affected Scope:** lines listed in the consolidated report's A-46
*   **Discrepancy Description:** Repeated hedges, unmarked GitHub claims, two names for the parent, literal wording, long sentences, repetition (S7-STY-9 to S7-STY-13, DES-23).
*   **Rationale:** Readability and accuracy.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Worth the fix; mostly mechanical.
*   ***Proposed Edit:***
    *   Location: as listed.
    *   Change: state the artifact-readability hedge once and point to QF7; drop the clause at 395-396; mark "GitHub deletes CI results", "issues cannot be deleted without admin rights" and "GitHub records no views" as unverified (U-16, U-19, U-20); call the parent "the risk-gated-merge design" everywhere; apply S7-STY-11's replacement table from `critic_report.md` verbatim; turn F2 and Part G into lists; split the Non-Goal at 162-165 in two; state "the gate never reads the store" and the refit report's contents once each and point to them; CUJ 5: "a reland with the same patch identity never qualifies".

### [Issue 52] [`egm-style`] - Severity: Nit (A-47: wording in the plan)
*   **Affected Scope:** items 10, 13, 25, 29; lines 899, 940, 1076, 1080
*   **Discrepancy Description:** Method names unlike the code's style; unnamed writer interfaces; "failing safe"; two senses of size limits (S9-STY-9, S9-STY-10, S9-STY-12, S9-STY-13).
*   **Rationale:** Consistency.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid.
*   ***Proposed Edit:***
    *   Location: as listed.
    *   Change: `ListCheckRuns`, `GetCombinedStatus`, `ListCommitsBetween`; writer interfaces `Dispatcher` and `IssueOpener`, "with no merge, approve, close or push method"; "failing safe" becomes "any change the model cannot place in a category is rejected"; "the judge's size limits" and "class size limits".

### [Issue 53] [`egm-implementation-readiness`, `egm-codebase-details`, `egm-style`] - Severity: Nit (A-48: plan housekeeping)
*   **Affected Scope:** line 818; items 21, 42; lines 1179-1180, 834-1172, 1191-1193
*   **Discrepancy Description:** Missing lock file, licence checks, inexact `make check` list, heading consistency, provenance line (IR-24, CB-9, S9-STY-8, S9-STY-15, S9-STY-16).
*   **Rationale:** Housekeeping.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Cheap.
*   ***Proposed Edit:***
    *   Location: as listed.
    *   Change: list `deploy/store/.terraform.lock.hcl`; SPDX headers on new files are checked by `make license-check`, and `tools/refit/requirements.txt`'s licences by a note in `THIRD_PARTY_LICENSES.md`; write the `make check` targets exactly: `build plugin vet fmt-check test staticcheck license-check adrs licenses`; "Step identifiers start with FW"; a Type / Scope line on every item, one heading case, each step heading tagged with its goal; drop the duplicate provenance comment and keep "*Drafted with EGM (Elephant and Goldfish Model)*".

### [Issue 54] [`egm-comprehension`] - Severity: Nit (A-49: FeatureRange statements match their plan items)
*   **Affected Scope:** Part A 328 against FW-1; stage table 315 against item 40; CUJ 7, Part G, Non-Goals 168 against items 42-43; Compatibility against 1064; the ADR table against 1171; stage table 314 and line 14 against 917-918
*   **Discrepancy Description:** Six pairs disagree (CO-14).
*   **Rationale:** Consistency.
*   ***AI Suggestion:*** PROPOSE FIX
*   ***Justification:*** Valid; A-15, A-10, A-42, A-32 and A-17 fix five pairs.
*   ***Proposed Edit:***
    *   Location: stage table row 2 and item 9.
    *   Change: state that the gate does not read the risk record; the incomplete-history marker is read by `reviewer outcomes` and the scan, not by stage 2.

### [Issue 55] [`egm-zoom-out`] - Severity: Nit (DEC-6: drop the day-one shadow ranking)
*   **Affected Scope:** Non-Goals 155-156; scan 373; item 24; AF-3
*   **Discrepancy Description:** Nothing reads the ranking and its purpose is unstated (IZO-13).
*   **Rationale:** Remove what nothing consumes.
*   ***AI Suggestion:*** CONTEST
*   ***Justification:*** The author kept the ranking (2026-11-29; D8). Its purpose, the baseline every refit report compares a score against, is stated in A-25.
*   ***Proposed Edit:***
    *   Location: none beyond A-25.
    *   Change: no removal.
