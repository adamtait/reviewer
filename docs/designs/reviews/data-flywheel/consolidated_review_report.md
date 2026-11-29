<!-- SPDX-License-Identifier: MIT -->
# Consolidated Review Report: Data flywheel for risk and confidence

**Target:** `docs/designs/data-flywheel.md` (1,193 lines; FeatureRange 1-812, DetailedRange 813-1193). Status Proposed, dated 2026-11-29.

**Mode:** REVIEW, uninterrupted. The design did not change between stages, so every line number below refers to the same text.

**Inputs:** the five stage reports in this directory, and the author decisions in `docs/designs/briefs/data-flywheel-concepts_brief.md` ("Decided by the author").

**ID conventions:** Stage 7 and Stage 9 both use STY-n. This report writes Stage 7's as S7-STY-n and Stage 9's as S9-STY-n. Action items are A-n. Items that need the author are DEC-n; they are not the brief's D1 to D8.

## 1. Summary

### Stages and reviewer status

| Stage | Report | Range reviewed | Reviewers and status | Blocker | Major | Nit | Findings |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 5 Initial Zoom Out | `zoom_out_report.md` | 1-1193 | `egm-zoom-out` completed; `egm-inventive-catalyst` completed | 1 | 11 | 10 | 22 (23 IDs: ZO-4 and IC-4 are one merged finding) |
| 6 Comprehension | `comprehension_report.md` | 1-812 and 813-1193, read alone | `egm-comprehension` completed | 1 | 10 | 7 | 18 |
| 7 Critic | `critic_report.md` | 1-812 | `egm-design`, `egm-structural`, `egm-style` completed | 2 | 34 | 17 | 53 (from 72 reported) |
| 8 Intermediate Zoom Out | `intermediate_zoom_out_report.md` | 1-1193 | `egm-zoom-out` completed | 1 | 9 | 5 | 15 |
| 9 Implementation Readiness | `implementation_readiness_report.md` | 813-1193 | `egm-implementation-readiness`, `egm-codebase-details`, `egm-style` completed | 4 | 32 | 16 | 52 (from 114 reported) |
| **All** | | | **10 reviewer runs, 10 completed, none `not run`** | **9** | **96** | **55** | **160 findings, 161 raw IDs** |

### Author decisions respected

This report treats as settled D1 to D8 (with the drafting amendments to D3 and D5) and the three choices made while drafting:

* the judge's verdict reaches the gate as an artifact of the trusted record job's run, trusted by workflow file, event, default branch and success;
* the store is versioned files in a bucket in its own project;
* the judge is an agent loop inside `reviewer` over source held in memory.

Where a finding would reverse or defer one of these, Section 2 lists it as **Needs author decision**. No action item assumes an answer. Where an action item applies under only one answer, it says so.

### Consolidated result

* 6 **Needs author decision** items (Section 2).
* 49 action items: 8 Blocker, 35 Major, 6 Nit (Section 3). Two Blockers (A-7, A-8) apply under only one answer to a decision.
* 1 finding dropped, following Stage 8 (IC-7).

### Verdict

The design is not ready for implementation. DEC-1 to DEC-3 decide whether about a third of the document stays in version 1: the recorder, the store's role in decisions, the live shadow judge, the holdout, the seal and the reveal. The author should answer those first, because many Major findings and two of the eight Blockers grow, shrink or disappear with the answers. Six Blockers remain whatever the answers:

* certification is undefined (A-1);
* there is no yield estimate (A-2);
* there is no Risks and Limits section (A-3);
* readable artifacts expose verdicts and reasons (A-4);
* the trusted workflow layout is undefined (A-5);
* a stage-4 pause reads as fail-open, and closing a pause issue resumes a class (A-6).

## 2. Decisions for the author

Ordered by how much of the design each one changes. Each item lists the decision it would change and the case for and against. Answering DEC-1 first also settles whether DEC-3 and DEC-4 block version 1 or only later stages.

### DEC-1. Version 1 scope and a build gate — **Needs author decision**

* **Raised by:** ZO-1 (Blocker), IZO-1 (Blocker), ZO-2.
* **Decision it would change:**
  * Version 1 items 5 (the recorder) and 6 (the classifier in shadow), with goals F5 and F6. The affected text is Overview 51-62, Goals 124-132, Parts D and E (366-449), What each person sees (497-504), Order of work (815-832) and items 17-32 (975-1088).
  * Under this change, the D3 and D5 amendments would not be used in version 1.
  * The bucket store chosen while drafting would be built later.
  * The requester's "central storage is wanted" (requester context 4) would wait until the store holds something git and GitHub do not keep.
  * IZO-9 estimates that the cuts remove about 400 of 1,193 lines.
* **What the findings recommend:**
  * Version 1 becomes:
    * FW-0, extended to list which GitHub records expire;
    * F1;
    * FW-2;
    * certification evidence;
    * FW-4, listing by ref range;
    * FW-8 with rule classes only;
    * optionally, a judge replay over past pull requests, run by a maintainer.
  * F3's stop rule gates building, not only granting. The live judge, the store and the score start only when evidence shows that a class needs them and can reach its case count.
* **For:**
  * F3's stop rule stops granting, not building, and nothing shows that the learned path can be reached (ZO-1, DES-16).
  * 13 of the 71 Stage 6 and 7 findings are defects only in the parts this removes, and about 15 more get smaller (IZO-1).
* **Against:**
  * Data that GitHub deletes before a store exists is lost. IZO-4 keeps a minimal collector to limit this.
  * A replay cannot show behaviour on fresh pull requests or catch live canaries.
  * The requester asked for something that works on installation and improves as data builds up.
* **Action items it affects:** A-2 (an input to it), A-4, A-6 (stage-4 parts), A-21, A-22, A-25, A-26, A-35, A-37, A-42.

### DEC-2. Version 1 holdout, blinding, seal and reveal — **Needs author decision**

* **Raised by:** IZO-5, ZO-5, IC-1.
* **Decision it would change:**
  * D5 and its drafting amendment: only the verdict and holdout membership are hidden, they are revealed at merge or close, and guessability is measured.
  * Which certifying label D7 uses for rule classes.
  * Response 2: scores shown after reviews, with a lower-priority early-reveal contingency.
  * ADR-0043.
  * Affected text: Non-Goals 162-165; F5 126; F7 133-137; QF7 196-200; CUJ 1 206-214; the scan and reveal jobs (371-380); Sealing 410-412; Part F, Holdout 477-482; What each person sees 497-504; AF-22 and AF-23 (712-726); items 23-24.
* **What the findings recommend:**
  * Version 1 has no holdout draw, holdout artifact, guessability measure, seal, reveal job or early reveal.
  * Rule classes certify on audited first-review history and a blind post-merge audit. The auditor sees an unlabelled mix of pull requests.
  * Tripwires and a weekly audit sample monitor live classes.
  * A holdout returns with the judge or the score.
  * If the reveal stays, choose between a plain reveal with no seal (ZO-5) and a seal over the verdicts and the holdout bit (IC-2, DES-1).
* **For:**
  * Anyone can compute rule-class eligibility from public inputs, so a held-out pull request is visible. The guessability measure therefore measures something already settled (DES-5, IC-1).
  * D7 already lets a post-merge audit certify, and the parent monitors docs-only that way (G5b).
* **Against:**
  * It gives up the side-by-side label from held-out reviews (AF-23's con), and it defers the reveal the requester accepted in response 2.
  * History labels reflect older agents, and they are noisy and unaudited.
  * The pilot had no human reviews, so the history pool's size is unknown until FW-0 runs on a team repository.
* **Action items it affects:** A-1 (certifying evidence), A-4 (the commitment), A-21, A-23, A-24, A-25, A-26, A-36 (QF7).

### DEC-3. The store holds no decision state — **Needs author decision**

* **Raised by:** IZO-4, ZO-4, IC-4.
* **Decision it would change:**
  * The drafting amendment to D3, which lets the trusted jobs read the store for earlier rejections and holdout draws, behind a locked retention policy and a daily check.
  * The change returns to D3 as decided: "the merge decision never reads the store".
  * Also ADR-0042, Non-Goals 157-159, Part D 382-400, AF-13, NFR 755-768 and items 21-24.
  * The bucket in its own project stays. IZO-4 would build it with the first stage whose data cannot be recomputed (the judge), which overlaps DEC-1.
* **What the findings recommend:**
  * Drop the locked retention policy, the daily disappearance check and the repository-wide pause that follows a failed check.
  * When sticky rejections and single draws are built, use one of:
    * GitHub-side state: read earlier artifacts, and fail closed on expiry;
    * a keyed-hash holdout: HMAC(epoch key, repository, pull request) below h, with H(key) committed in the policy file;
    * a small, separately locked rejection stream beside an unlocked learning copy.
* **For:**
  * Every guard follows from one premise: deleting an object makes a pull request eligible again.
  * The lock conflicts with per-kind retention and with erasure (DES-13). It defends only against project administrators, and a failed store check pauses rule classes that never use the judge (ZO-4).
* **Against:**
  * D5 and D6 need a draw made once and a rejection that sticks, so durable state must live somewhere.
  * Artifact retention and secret scoping for the alternatives are unverified (U-2, U-8).
  * The author made this amendment deliberately while drafting.
* **Action items it affects:** A-7, A-26, A-31 (AF-16), A-36, A-37.

### DEC-4. The judge as one completion over the patch — **Needs author decision**

* **Raised by:** ZO-3, IZO-3.
* **Decision it would change:**
  * The drafting choice that the judge is an agent loop inside `reviewer` over source held in memory.
  * AF-8's "Rejected by author".
  * Also ADR-0044, Part E 414-449, AF-8 to AF-9c (584-614), Future Improvements 803-805, FW-5 (973-995) and item 28.
* **What the findings recommend:**
  * `reviewer judge` runs, in order:
    * the size check;
    * the secrets scan (ADR-0012);
    * one completion over the `CompareFiles` patches, through `model.Provider` with JSON output;
    * a schema check on the verdict;
    * k runs.
  * It runs first as a maintainer-run replay over past pull requests.
  * Drop FW-5, items 17-20 and the two Future Improvements that exist only for the loop.
  * Return to the loop only if the replay shows that the single call rejects too much of a live class.
* **For:**
  * Under D6 the judge only narrows a certified class. AF-8's "yield too low to certify a class" argues from a role the judge does not have (IZO-2).
  * The loop's tools cannot show the diff or the base version (DES-17).
  * `ConvRequest` lacks structured output and temperature, and it supports Gemini only (DES-20). The single-call path already has both.
* **Against:**
  * One call cannot read callers or nearby code. It rejects changes whose safety depends on that code (AF-8's con), so it narrows classes further.
  * DES-17's repair keeps the loop the author chose: patches as untrusted data, a base-read tool, and coverage checked from the tool log. Its cost is A-8.
* **Action items it affects:** A-8, A-22 (re-judging on tool-log files), A-31 (AF-8), A-32 (ADR-0033), A-34 (the `internal/scan` rename), A-42 (output mechanism), A-45 (AF-8's wording).

### DEC-5. Where the certification numbers live — **Needs author decision**

* **Raised by:** IZO-6, filed under A-1 in the matrix; ZO-10, filed under A-42.
* **Decision it would change:** D7's "A target sheet sets each class's target, the holdout share and the numeric defaults". Affected text: F3 114-119, Part B 345-349, QF6 194-196 and FW-3 932-941.
* **What the findings recommend:**
  * The numbers live once, in the enforced policy-file entry that the parent's G12 already requires: the target, the definition of failure, and what happens after the first failure.
  * The trials file holds only the evidence.
  * There is no separate target sheet.
* **For:**
  * The parent already has this record. A reviewed policy change answers who declares a class certified, and where.
  * Two homes for the same number drift apart (ZO-10).
* **Against:**
  * D7 names the target sheet.
  * Some numbers the sheet holds are enforced by no policy file: weekly yield, weeks needed, the judge's agreement threshold and the cost ceiling.
  * IR-14 proposes the opposite direction: the judge configuration takes its values from the sheet.
* **Action items it affects:** A-1, A-42.

### DEC-6. The day-one shadow ranking — **Needs author decision**

* **Raised by:** IZO-13.
* **Decision it would change:** D8's "Day one's shadow ranking uses a hand-set size-and-path table". Affected text: Non-Goals 155-156, the scan job (373), item 24 and AF-3.
* **What the findings recommend:**
  * Drop the ranking from version 1. It is AF-3's queue ordering, which is already a Future Improvement.
  * IZO-13's other half, on daily caps, needs no decision and is in A-20.
* **For:** nothing reads the ranking, and the design never states its purpose (CO-13, IR-11).
* **Against:** D8 names it, and AF-3 relies on it existing so that queue ordering can be added later without other changes.
* **Action items it affects:** A-25, A-34.

## 3. Prioritized action items

Each item takes the highest severity among the findings it carries. "Covers" lists the raw IDs the matrix maps to the item. Line numbers are the design's.

### Blocker

#### A-1. Define how a class is certified

* **Affected:**
  * Overview 61-62; F3 114-119; F7 133-137; F8 and F9 141-148;
  * Part B 345-349; Part F, Holdout 477-482; QF6 194-196;
  * FW-3 932-941; Verification Plan 1185-1187.
* **Change:**
  * Add about 15 lines. Use IZO-6's short form, not CO-1's full subsection. Define:
    * the target: the maximum rate of a named failure, at 95% confidence, per class;
    * the failure event for each certifying label: an audit verdict, and `changed-after-review` once audited;
    * the zero-failure rule: zero failures in n cases bounds the rate below about 3/n;
    * what one or more failures do: stop and re-certify, or extend n under a stated rule;
    * the stop rule;
    * certification: the reviewed policy change that enables the class and links its evidence (parent G12).
  * Define "severe failure", or remove it from the Verification Plan.
  * Add the judge's minimum agreement with the first decisive human review to Part B and FW-3.
  * State the canary sample size.
  * Rewrite the Verification check as "agreement at or above the minimum, weekly cost at or below the ceiling".
  * Rename the machine-learning split, for example to "test window", so it is not confused with the holdout.
  * Carry OD11 as the brief settled it, which IC-1 notes the design dropped:
    * certify by class across the organisation;
    * narrow to one repository when its own count is enough;
    * keep tripwires per repository.
  * Leave to the score follow-up (A-10) the question of which pull requests supply cases at an untried cut-off.
* **Depends on:** DEC-2 decides which evidence certifies rule classes. DEC-5 decides where the numbers are recorded.
* **Covers:** CO-1, DES-7, IZO-6, S9-STY-7.

#### A-2. Add yield, cost and quota estimates

* **Affected:** The Problem 80-83; F3 114-119; stage table row 4 (316); Part D, scan 371-375; NFR Cost 769-772.
* **Change:**
  * Add one yield table. For each candidate class and repository volume, give:
    * eligible pull requests per week;
    * the bot-account share;
    * the certifying label's yield;
    * weeks to reach the case count.

    Compute it with and without backfilled history (IC-1).
  * Add a cost table with its assumptions:
    * judge runs: k x (candidates + sample + canaries);
    * tokens and runner minutes;
    * storage;
    * GitHub calls per hour.
  * Set the scan frequency, and an hourly API ceiling with a reserve for the review job and the gate.
  * Define "after the head stops changing".
* **Severity note:** DES-16 is Major. This item is a Blocker because it also carries the yield table that ZO-1 (Blocker) and IZO-1 ask for, which the matrix files under DEC-1. DEC-1 cannot be answered on evidence without it.
* **Covers:** DES-16.

#### A-3. Add a Risks and Limits section

* **Affected:** the whole FeatureRange. Add a new H2 after Non-Functional Requirements (753-785).
* **Change:**
  * Add a Risk / Effect / Mitigation-or-acceptance table, sized to what version 1 builds once the decisions are made. The feature-spec standard requires this section.
  * Cover at least:
    * judge injection;
    * artifact readability (A-4);
    * escaping sticky rejections and the holdout (A-22);
    * a stale ownership snapshot (A-12);
    * pause-issue tampering (A-6);
    * the retention lock, if DEC-3 keeps it;
    * the API quota shared with the review job;
    * busy repositories stalling on base updates;
    * review labels written by agents (A-14);
    * the chance that no learned stage ever certifies at team volume (A-2);
    * retirement of the pinned judge model;
    * the canary set going stale;
    * what the gate does when the recorder falls behind.
* **Covers:** ST-1.

#### A-4. Publish no verdicts, reasons or separate membership in readable artifacts

* **Affected:**
  * Non-Goals 162-165; QF7 196-200; Part D, Sealing 410-412;
  * Part E, record 430-434; Part F, Stage 4 and Holdout 469-482;
  * items 23, 24, 30 and 31.
* **Change:**
  * **In shadow:** upload no per-pull-request artifact. No gate reads one before F8.
  * **When F8 is built:** the record job publishes one permit per patch identity, carrying one bit: all k runs passed, coverage is complete, no earlier head was rejected, and the pull request is not held out.
  * Per-run verdicts, reasons and coverage detail go to the store only.
  * Remove any readable hand-off from judge to record. Either run both jobs in one run and pass data through job outputs, or encrypt the verdict files to a key only the record job holds (U-3, U-4).
* **Fit with decisions:** this keeps D5 as decided, because the amendment relaxed membership, not the verdict. It also keeps the artifact route chosen while drafting.
* **Depends on:** DEC-2 decides whether the permit also carries a commitment over the verdicts and the holdout bit (IC-2, DES-1) or no commitment (ZO-5, IZO-5). If DEC-1 removes the live shadow judge, this item is moot for version 1 and applies when F8 is built.
* **Covers:** DES-1, IC-2.

#### A-5. Define the trusted workflow layout, its permissions and how the jobs get the binary

* **Affected:**
  * QF3 186-192; diagram 283-289; Part D, Jobs 368-380; Part E 416; Part F, Stage 4 469-472;
  * items 1, 21, 26, 31, 34 and 39 (844-847, 1003-1005, 1045-1049, 1083-1086, 1107-1108, 1136-1137).
* **Change:**
  * **Layout:**
    * State how many workflow files there are and which jobs each holds, and fix "Four workflows".
    * Use "job" and "workflow" consistently.
    * Choose separate files (scan; judge and record; trip; reveal), or one file that selects jobs by a dispatch input which the trust checks also verify.
    * Restate the stage-4 filter so that it selects the record job's output: artifact name, plus workflow file, event, branch and conclusion.
    * Dispatch inputs carry only the pull request number, and everything else is recomputed (IC-3).
  * **Installation:**
    * Give `reviewer` an install path on schedule and dispatch events: new `action.yml` modes that skip the base-ref check, or a pinned install with a checksum.
    * Add a pinned gitleaks install if the gateway's scan is used.
  * **Permissions:** give each job's token permissions, including the judge's, which may need `pull-requests: read` (U-24).
  * **Installer:**
    * List `internal/installer/write.go` and `plan_test.go`; the file counts in that test change.
    * Name the destination path, the condition for writing it, and the golden path.
    * Say what the test asserts for a wholly commented-out file.
  * A-27 removes the need for a hash-key secret.
* **Depends on:** every answer to DEC-1 leaves trusted jobs in version 1 (at least the trip job), so this applies regardless. DEC-1 sets its size.
* **Covers:** IR-2, ST-3, IR-13, IR-26.

#### A-6. Make pauses fail closed and impossible to lift by closing an issue

* **Affected:**
  * F8 141-144; CUJ 4 243; CUJ 5 245-252; stage table row 7 (319);
  * Canaries 443-445; Part F, Stage 2 464-467;
  * items 24, 25, 34 and 39 (1035-1043, 1103-1104, 1139).
* **Change:**
  * **Fail closed.** State that while a stage-4 pause is open, stage 4 fails for every class that requires it, and those pull requests show "waiting: needs a human review". Replace "turns the stage off" and "suspends it".
  * **Issue format.** Define a label, a title and one parseable line naming the class, the repository or the stage.
  * **Counting.** The gate counts every matching issue authored by the trip job's identity and created after the relevant `resumed_at`, open or closed, labelled or not. Closing an issue then resumes nothing.
  * **Daily check.** The trip job flags any pause issue the gate can no longer find.
  * **Stage-scoped pause.** Give stage 4 its own `resumed_at`, and add the stage-scoped pause to Part F.
  * **Issues opened by others.** State that they can only deny.
  * **Canaries.**
    * Name the job that reads canary verdicts and opens the canary pause, and give it `issues: write`.
    * Say how a canary is built as judge input, and how canary rows are labelled.
* **Depends on:** the closing-an-issue fix applies to version-1 tripwires whatever the decisions. The stage-4 and canary parts take effect when the judge is built. Stage 8 would move S7-STY-7 with the judge; that depends on DEC-1.
* **Covers:** S9-STY-1, DES-9, CB-7, S7-STY-7.

#### A-7. Store access, reads and retention under the amended D3

* **Applies if:** DEC-3 keeps the amendment. It is a Blocker in that case.
* **Affected:**
  * Non-Goals 157-159 and 172; Part D 366-412; NFR Security and Privacy 755-768;
  * items 21-24 and 30 (999-1037, 1074-1081).
* **Change:**
  * **Access table.** Add one to Part D: each identity, the jobs that hold it, create, get and list rights per prefix, `id-token: write`, and the binding. Use one name for the identity.
  * **Sealed inputs.** Name one writer: the scan or the record job.
  * **Reads.**
    * For scan, trip, `judge record`, `judge report` and `refit report`, name the download step, its prefixes, the directory and the `reviewer` flag.
    * A failed download means no dispatch and a non-zero exit.
    * Name the input trip reads for the lock and listing check.
  * **Scope.** Say whether there is one store per organisation or one per repository.
  * **Privacy.** Make NFR Privacy ("readable by named maintainers only") match the table.
  * **Retention.**
    * Use one period per bucket, or separate buckets: for example, a small locked rejection stream and an unlocked learning copy.
    * Exempt expected expiry from the disappearance check.
    * Say how rejections outlive retention and how erasure requests are handled.
    * Add versioning combined with a locked retention policy to FW-0 (U-27).
* **If DEC-3 removes decision state from the store:** Stage 8's drop of CO-7, ST-2 and DES-13 applies, and this item shrinks to the maintainers' download path for reports.
* **Covers:** IR-1, ST-2, CO-7, DES-13, IR-25, S9-STY-11.

#### A-8. Agent-loop judge: tools, interface and FW-5

* **Applies if:** DEC-4 keeps the agent loop. It is a Blocker in that case.
* **Affected:** Part E 414-449; FW-5 items 17-20 (973-995); FW-7 item 28 (1055-1066).
* **Change:**
  * **View of the change.** Give the judge the compare patches as untrusted data, or a tool that reads at the base commit.
  * **Coverage.** Check coverage from the tool log, not from the verdict's own claim.
  * **Interface.** State that structured output on the conversation interface is new adapter work, and how variation across the k runs is controlled without a temperature field.
  * **Item 18.**
    * The assistant has six tools, not five; decide where `read_description` goes.
    * Give `internal/codetools` an input type and a constructor.
    * Export the shared helpers rather than copy them.
    * List `assistant.go` and `assistant_test.go`, and keep the tool order the test checks.
  * **Item 19.** Change `in()` in `rules_test.go`, update the scanner rule, and say which new packages join `serviceDirs`.
  * **Item 17.** List every importer it updates.
  * **Either judge form.** A changed file that the gateway withholds means "needs a person" (IZO-3 keeps this).
* **If DEC-4 adopts the single completion:** Stage 8's merge applies. DES-17 and DES-20 are replaced, and FW-5 and items 17-20 drop, taking CB-1, CB-3 and CB-10 with them.
* **Covers:** CB-1, DES-17, DES-20, CB-3, CB-10.

### Major

#### A-9. State where coverage comes from, and fix CUJ 2's example

* **Affected:**
  * Overview 41-44, 61-62; The Problem 66-72, 92-95; F8 141-144; F9 145;
  * Non-Goals 152-153; CUJ 2 216-224; Part F 455-457; AF-1 533-534.
* **Change:**
  * Add one Overview paragraph saying where coverage comes from:
    * in version 1, from rule classes that return by name on evidence;
    * later, under D8's trigger, from a scored class that lists a wider allowlist, from which the score only removes pull requests;
    * under D6, the judge adds margin inside a certified class, not coverage.
  * Retitle F9 to match, using S7-STY-1's wording.
  * Fix CUJ 2 in one of three ways: use docs-only; add stage 4 with a reason and a target; or say why tests-only is acceptable now.
  * Correct lines 71-72 to the parent's per-class reasons. Test-only was ruled out because the test suites are not yet trusted.
* **Depends on:** a measured trigger for building the judge is part of DEC-1.
* **Covers:** IZO-2, CO-2, S7-STY-1, ST-8.

#### A-10. Restore D8's condition and move the score table to a follow-up design

* **Affected:**
  * Overview 61-62; F9 145-148; stage table row 3 (315); Part F, Stage 3 483-484;
  * Part G 486-495; CUJ 7 264-272; AF-1 and AF-4 to AF-6 (526-574); QF9 201-202; FW-10 (832, 1141-1171).
* **Change:**
  * Add D8's "only if rule classes leave coverage the team wants" to the Overview, to F9 and to FW-10's dependency.
  * Move F9's detail, Part G, CUJ 7, stage 3's gate details, AF-1, AF-4, AF-5, AF-6 and FW-10 to a follow-up design started by D8's trigger.
  * Keep here only:
    * one sentence (see A-9);
    * what keeps the stage possible: stored inputs and a separate table file.
  * Carry into the follow-up:
    * the population for an untried cut-off (DES-7);
    * machine acceptance checks, and a fresh window for the bound (IC-8);
    * the reversal of the parent's recall-test non-goal (ST-9);
    * from IR-19: the table schema, the list of author-shaped features, the pass, missing-value and bin-edge rules, "monotonically non-decreasing" for "one-way", and `fit.py`'s inputs, outputs and versions;
    * the two-step refit wording (S9-STY-6).
* **Fit with decisions:** consistent with D8; it reverses no decision.
* **Covers:** ZO-6, IZO-8, IC-8, IR-19, S9-STY-6.

#### A-11. Leave stage 5 to the ruleset and make stage 6 a per-class option

* **Affected:**
  * funnel table rows 5-6 (37-38); F7 133-137; CUJ 2 216-224; CUJ 5 and 6 (245-262);
  * stage table rows 5-6 (317-318); Part F, Stage 6 475-476; NFR Latency 773-776;
  * QF3 191; item 37 (1121-1124).
* **Change:**
  * Declare that the parent's first ruleset provides stage 5.
  * Make stage 6 a stage that a class may declare, off for the first version-1 classes.
  * For any class that declares a hold:
    * an objection is any human review, which stage 2 already handles;
    * the start time comes from an event GitHub records, or from the gate's own runs (U-11); define "decision record";
    * something wakes the gate when the judge finishes, or the judge runs during the hold (IC-5);
    * name the fallback if QF3 shows that a scheduled job cannot re-run the gate (re-run the last run, or a scheduled `merge-gate sweep`), and the permission the re-run needs;
    * only then does FW-8 depend on QF3.
  * Give pauses one exit: a reviewed policy change. CUJ 6's "until attribution is recorded" becomes a note in that change.
* **Covers:** IZO-7, DES-6, CO-8, IC-5, S9-STY-5.

#### A-12. Stage 1 inputs: stale snapshot, pushers, tiers and bot records

* **Affected:**
  * funnel table row 1 (33); stage table row 1 (313); QF1 and QF3 (181-192); CUJ 2 and 3 (216-234);
  * Part F, Stage 1 458-463; AF-19 689-694; items 33 and 36.
* **Change:**
  * **Stale snapshot.**
    * Grant from the snapshot, but revoke live. The gate checks that the author, every pusher and each bot's accountable person hold write permission now (`CollaboratorPermission`), as the parent's human path already does.
    * Give the snapshot a maximum age, after which stage 1 and the human path fail closed.
    * No drift-check job (Stage 8).
  * **Pushers.** Add the question to QF1 or QF3 (U-13). Fallback: any commit not authored by the author account disqualifies the pull request, and the forgery risk is accepted.
  * **Tiers.** Define them in one sentence.
  * **Bot records.**
    * Compute a bot's record from F2's report, grouped by bot.
    * Name the command that produces the onboarding report.
  * **CUJs.**
    * Delete CUJ 3's "threshold" sentence.
    * State in CUJ 2 that the bot's accountable person must own the changed paths.
* **Fit with decisions:** consistent with D1 and D2.
* **Covers:** IZO-10, IC-6, DES-11, DES-10, CO-9.

#### A-13. Docs-only and native code-owner review during the overlap

* **Affected:** Overview 12-15; QF1 181-183; F7 133-137; Part F, Stage 1 458-463; NFR Rollout 777-781.
* **Change:**
  * State that docs-only becomes a `merge-gate` rule class.
  * Define stage 1 for paths that are deliberately unowned.
  * Say which path governs docs-only during the overlap.
  * State what follows from each answer to QF1. On "yes", set required approvals back to 1 wherever the parent's Part 2 is live, and stop treating native code-owner review as a backstop.
* **Fit with decisions:** consistent with D1.
* **Covers:** ZO-8, DES-12.

#### A-14. Check that certifying reviews were written by people

* **Affected:** F6 129-132; CUJ 3 226-234; Part F, Stage 2 464-465.
* **Change:**
  * The existing 30-item audit also checks that each sampled first review was written by a person. If the audit cannot show that, history sizes classes but does not certify them.
  * Add a report column: whether the reviewing account's own pull requests carry agent trailers.
  * No reviewer register (Stage 8).
* **Covers:** DES-8.

#### A-15. F1: close the configuration gap and correct the guard's plan

* **Affected:** Overview 53; F1 103-106; Part A 321-332; items 2-5 (853-880).
* **Change:**
  * **Configuration gap.** Skip guidance, or the whole lane, when the pull request changes `.review/config.yaml`; or read the `guidance` list and `promptDir` at the base commit. Add tests for an edit to the list and an edit to `promptDir`.
  * **Scope.** Ship F1 now, on its own.
  * **Item 3.** Drop it; `Gather` already takes `base`.
  * **Item 2.**
    * Add an exported, bounded helper in `internal/diff`, for example `ShowFile`, and list `diff.go` and its test.
    * Choose git or the contents API, and align Part A. Git also covers `--staged`.
    * Staged runs read at `HEAD`, with a test.
    * Keep the 1 MiB bound and the outside-repository refusal.
    * Name `assemble_test.go` and say how its existing test changes.
  * **F1's wording.** Drop "or the lane refuses to run", or describe the current fallback.
  * **Item 4.**
    * Make the tool path absolute before setting `cmd.Dir`.
    * State the flags each CLI needs, the directory's mode, and its removal on every exit path.
    * Run both real CLIs in FW-0 (U-25).
  * **Citations.** Narrow the `tools.go:33-72` citation, and cite the parent by section, not by line 902.
* **Covers:** DES-2, IZO-11, ST-14, IR-3, IR-4, IR-22, ZO-14.

#### A-16. F2: credit the right command, trust only the tool's own label list, and use the code's label names

* **Affected:** F2 107-113; Part B 336-343; item 8 (902-910).
* **Change:**
  * Credit the anchored window and the cap to `reviewer risk`, not `reviewer outcomes`.
  * State that per-label rates come from a backfill computed at each merge base. The hidden list serves only pull requests opened after `reviewer risk` was enabled.
  * Trust a `rv:risk-labels` list only in a comment written by the tool's own login, reusing `findRiskComment`'s rule. Trust none when that login is unknown.
  * Use the code's later-problem labels (`reverted`, `hotfixed`, `modified-later`) beside the existing `## Risk labels` table.
* **Covers:** DES-19, CB-2, S9-STY-2.

#### A-17. FW-2: specify the outcomes columns, history anchoring and the incomplete marker

* **Affected:** items 8-10 (902-926).
* **Change:**
  * **Outcomes columns.**
    * Give return types for `CheckRunsFor` and `CombinedStatus`, and the rule that combines check runs and statuses into one conclusion.
    * Add both methods to `outcomeReader` and its fake.
    * Name the snapshot and register flags, and list `flags.go`.
    * Give the CSV column names, their order, and the per-label table's denominator.
  * **`reviewer risk`.**
    * Add a commit-time read, and list the interfaces and fakes it changes. Only `since` changes; the window's end is already the merge base.
    * Place the marker above the labels line, and list `internal/reporters/risk.go`, its test and the golden file.
    * Define `HistoryIncomplete` against `HistoryUnavailable`, and say whether it holds back `risk/history`.
    * Name the backfill path and the component that reads the marker.
    * Rewrite the tests with their preconditions.
* **Covers:** IR-7, IR-8.

#### A-18. Revert detector: matching rule, expected results, one detector

* **Affected:** F2 109; items 6, 8 and 9 (884-920).
* **Change:**
  * Give the signature, a result type (reverted, partial, unknown) and the matching rule: partial inversions, patches from different bases, whitespace and renames.
  * Give an expected result for each test, and add a missing-patch test.
  * Say whether `findReverts` and the title and body hints are replaced or kept as hints.
  * Route `risk/history`'s subject check through the content detector, or drop "one" from F2.
* **Covers:** IR-5, ZO-13.

#### A-19. One owner for each piece of merge-path logic, in packages the gate may import

* **Affected:** Stage ownership 305-318; items 7, 8, 23, 33, 34 and 39 (893-910, 1018-1025, 1094-1108, 1134-1139).
* **Change:**
  * **Owner.**
    * Build stage 1 and stage 2 evaluation in `internal/policy` during FW-2, pulling PR-62's evaluator forward, and drop `internal/funnel`.
    * Move `neverAllowlist` from `cmd/reviewer/owners.go` into it, so that one never-qualify list exists.
  * **Interface.**
    * Give Go signatures and a closed reason list.
    * List every stage-2 input with its reason code: drafts, forks, the kill switch and the incomplete marker.
    * State which inputs outcomes supplies for past pull requests.
  * **Patch identity.** When the judge or a hold is built, put patch identity and the artifact decoder in pure packages on the gate's allowlist. IZO-14 defers patch identity until then.
  * **Allowlist.** List every addition per step, and add `imports_test.go` to the file lists.
* **Covers:** ZO-7, IZO-14, IR-6, IR-16.

#### A-20. Recount the gate's API calls and latency

* **Affected:** NFR Latency 773-776; Part F, Stage 4 469-474; item 35 (1110-1113).
* **Change:**
  * List the gate's calls stage by stage against the parent's 60-second budget: snapshot, register, pause issues, pushers, the live permission checks from A-12, cap counts, and any artifacts.
  * Reword line 773, which contradicts itself.
  * Count caps from merged pull requests in one search call, or add caps only when volume makes them bind (IZO-13).
  * Drop the event-filter part of item 35.
  * Measure in the G7 sandbox (U-5, U-21).
* **Covers:** DES-15, ZO-15.

#### A-21. Specify how the gate finds trusted-job artifacts

* **Affected:** item 24 (1033); item 30 (1077-1078); items 34 and 35 (1101-1113); item 39.
* **Change:**
  * `ListWorkflowRuns` always filters by head SHA. Add a filtered method (for example `WorkflowRun.HeadBranch`, a branch filter and an empty `headSHA`), or a lookup by artifact name (U-5), and then check the run's properties.
  * Within the call budget, give the search window, the tie-breaks, what a missing artifact means, and the artifact schema.
  * Name the artifacts, for example `holdout-<pull request number>`, `verdicts-<patch id>` and `judge-<patch id>`.
  * List the callers and fakes.
  * Reuse `scipfetch.Unzip`, not `Classify`.
* **Depends on:** this applies in this design to whichever artifacts the gate reads in the version built. If DEC-1 and DEC-2 leave none in version 1, move it to the follow-up's plan, as IZO-15 says for DES-15's lookup detail.
* **Covers:** IR-15.

#### A-22. When F8 is built, bind the pass and resist re-rolls cheaply

* **Affected:**
  * F5 126; F8 141-144; CUJ 4 236-243; Part D 374, 389-392;
  * Part E 430-434; Part F, Stage 4 469-474; items 30, 31 and 39.
* **Change (Stage 8's cheap half):**
  * The gate uses the newest record artifact for this pull request. Its pull request number and patch identity must match, and it must be newer than the latest push. This closes the force-push-back and inheritance escapes.
  * Bind a pass to the judge policy hash and the model ID.
  * Re-judge when a touched file changes on the base, and list the events that revoke a pass.
  * Run judge and record in one run, with record always running. A cancelled, failed or unrecorded judge run counts as a rejection.
  * Dispatch inputs carry only the pull request number.
  * Check U-4 before relying on the split between jobs in one run.
* **Dropped per Stage 8:**
  * successor and path-overlap keys, and counting closed pull requests. Under D6 they protect margin, not certification;
  * re-judging on every file in the tool log, which is moot under a single call (DEC-4).
* **Depends on:** timing follows DEC-1.
* **Covers:** IZO-15, DES-3, DES-4, IC-3.

#### A-23. Give the version-1 holdout a route to the gate and an honest blinding statement

* **Applies if:** DEC-2 keeps a version-1 holdout.
* **Affected:**
  * F7 133-137; QF7 196-200; CUJ 1 206-214; diagram 278-301; stage table 311-319;
  * scan 371-375; Part F, Holdout 477-482; NFR Latency 773-774.
* **Change:**
  * Add a holdout row to the stage table: producer, artifact name, binding, lookup, and what a missing artifact means.
  * Name the artifact in Part D, Part F, the diagram and the latency bullet.
  * Carry membership in one artifact, and say which source wins (the second half of ZO-9; CO-6).
  * State that anyone can compute rule-class eligibility from public inputs, so membership is visible. Say what certifies rule classes instead: labels from a shadow period that reveals nothing, or a post-merge audit.
* **If DEC-2 drops the version-1 holdout:** Stage 8's merge applies, and this item is dropped.
* **Covers:** DES-5.

#### A-24. Define early reveal and fix the seal statement

* **Applies if:** DEC-2 keeps the reveal.
* **Affected:** Part D, Sealing 410-412; What each person sees 504; AF-22 718-719; items 23, 24 and 27.
* **Change:**
  * Define the early-reveal command and add it to the plan, or move early reveal to Future Improvements. Cover:
    * who may run it, and through which trigger;
    * that neither the author nor the author's agent may run it;
    * what an exposure row holds;
    * how the pull request leaves the blinded set and its certifying labels.
  * Write "anyone who can read the record run's artifact can check".
  * State how long the artifact is kept, or where the commitment is kept for later checks (U-2).
* **If DEC-2 drops the reveal and the seal:** Stage 8's drop of ST-5, CO-10 and S7-STY-6 applies.
* **Covers:** ST-5, CO-10, S7-STY-6.

#### A-25. Specify the trusted jobs' behaviours, and give each measurement a threshold and an action

* **Affected:** F5 127; Non-Goals 162-165; QF7 199-200; Part F, Holdout 480-482; ADR-0042 row (511); item 24 (1027-1037).
* **Change:**
  * **Every branch:**
    * define candidates and the quiet period;
    * define how spend is computed against the cost ceiling;
    * give the trip job a watermark;
    * reuse `ListOpenPullRequests`;
    * write each job's entry with verbs, and "because they write records, not reviews".
  * **"Fails loudly when it falls behind" (F5).** Give a threshold, for example an open pull request's current head unrecorded for more than X hours, that opens an issue, and add the case to F5's check. This applies to whatever recorder or collector DEC-1 keeps.
  * **If DEC-2 keeps the guessability measure:** give it a limit and an action, for example "holdout verdicts stop counting toward certification".
  * **If DEC-2 keeps the reveal:** define how the job finds newly closed pull requests, its marker against a second post, and the comment format.
  * **If DEC-6 keeps the day-one ranking:** name its file and values.
* **Depends on:** Stage 8 would drop S7-STY-3's measurements; that depends on DEC-1 and DEC-2.
* **Covers:** IR-11, S7-STY-3.

#### A-26. Write the store schema and the identity formats before the first row

* **Affected:** Stage ownership 305-309; Part D, Record rules 402-412; items 22-24 (1009-1034).
* **Change:**
  * **Every branch:**
    * the fields of each record kind;
    * `shadow` as a `*bool` or an enum;
    * patch identity's canonical byte format and version. The identity is void when any patch is missing or truncated, or when the file list reaches `ghclient.MaxCompareFiles`;
    * the object key, including the attempt number and the job (U-9).
  * **If DEC-2 keeps them:**
    * the holdout draw: per pull request or per class, which share applies when classes overlap, the random source, the recorded probability, and what happens when the store cannot be read;
    * the seal: hash algorithm, nonce length and canonical serialisation.
  * Retention per kind follows A-7 or DEC-3. A-27 removes login hashing.
* **Depends on:** timing follows DEC-1 and DEC-3.
* **Covers:** IR-10, CB-4, CB-5.

#### A-27. Store no person logins

* **Affected:** Non-Goals 160-161; Part D, Record rules 406-407; NFR Privacy 765-766; item 22.
* **Change:**
  * Store the account type and the stage results, not a keyed hash of a person's login. Bot accounts keep their names (D2).
  * This removes the hash key, its secret and its algorithm.
  * State any remaining re-identification risk in NFR Privacy.
* **Covers:** DES-14.

#### A-28. Say what "confidence" means, or make it a Non-Goal

* **Affected:** title (2); Overview 17-20; Non-Goals 169-170; Future Improvements 807-808.
* **Change:**
  * Map the requester's confidence number to something the design produces, for example the per-class upper bound. Otherwise list it as a Non-Goal and tell the requester.
  * Use "data loop" in the title, or define "flywheel" once.
* **Covers:** DES-18.

#### A-29. State evidence and status accurately in the Overview and The Problem

* **Affected:** Overview 12-15, 26, 59; The Problem 66-72, 77-83; Part B 347.
* **Change:**
  * **The pilot.** Say that it covers non-team, single-author, unreviewed repositories, and present its revert count as outcomes without review.
  * **Team figures.** Attribute them to the requester, and mark them as pending PR-60 on a team repository.
  * **The parent's status.** It is Proposed. Its docs-only class ships only if its sandbox tests pass, and version-1 item 7 holds only if QF2 passes.
  * **Line 26.** RADAR's agent can only reject; GreenLight's model verdict grants inside its cohort.
  * **Numbers.**
    * Cite the study behind "about half wrong", and narrow the claim to what it measured.
    * Add "at 95% confidence, per class" at lines 82 and 347.
    * Replace "for years" with a worked figure from A-2.
* **Covers:** ST-7, S7-STY-2, S7-STY-4.

#### A-30. Restate the decisions the design rests on

* **Affected:**
  * every citation of "D1 to D8", "response N" and "as amended": lines 163, 199, 303, 461, 510, 517-520, 534, 542, 565, 621, 647, 653, 687, 694, 707, 714, 718, 726, 1106 and 1129;
  * FW-0 and FW-1 references (397, 777); the inventory reference (808).
* **Change:**
  * Add a short list of D1 to D8, one line each. Quote D6 word for word, because ADR-0041 cites it.
  * State the current decisions without "as amended".
  * Name the three choices made while drafting. Each is subject to a decision in Section 2:
    * the verdict reaches the gate as an artifact of the trusted record job's run, trusted by workflow file, event, default branch and success (DEC-1);
    * the store is versioned files in a bucket in its own project (DEC-1, DEC-3);
    * the judge is an agent loop inside `reviewer` over source held in memory (DEC-4).
  * Quote each "response N", or key it to the brief's section.
  * Write "the sandbox step (FW-0, Detailed Implementation Plan)".
  * Link the inventory row.
  * Give every cited ADR its title and a link.
* **Covers:** CO-5, ST-13.

#### A-31. Make every "Rejected by author" traceable

* **Affected:** Alternatives 515-750, especially AF-2 (536-542) and the reasons at 573, 580, 590, 598, 606, 614, 632, 640, 654, 664, 671, 678, 734 and 749.
* **Change:**
  * Relabel AF-2 "Not chosen" with a technical reason. The brief says response 3 is not a rejection.
  * Once A-30 names the three drafting choices, cite them for AF-8 to AF-9c, AF-11 to AF-13 and AF-15 to AF-17.
  * Use "Not chosen" where no recorded decision exists, for example AF-14: response 7 does not reject an App.
  * Give every rejection a one-line trade-off (AF-7, AF-9c, AF-12, AF-15, AF-16).
  * Reconcile AF-16's "deleting personal data" con with the locked bucket (depends on DEC-3).
  * AF-8's status depends on DEC-4.
  * Move the judge, store and score alternatives with their parts if DEC-1 or A-10 moves them.
* **Covers:** ST-6, ST-11.

#### A-32. Complete "Changes to recorded decisions" and the ADR items

* **Affected:** Changes to recorded decisions 506-513; items 27, 32, 38 and 44 (1051, 1088, 1126-1130, 1171); item 23 (1024-1025).
* **Change:**
  * Add a "When" column giving the FW step, and promote the section to H2 after Risks and Limits.
  * Add ADR-0045, or move it with the score (A-10), together with the reversal of the parent's recall-test non-goal.
  * Record the judge's standing under ADR-0012 and ADR-0033. ADR-0033 matters only if DEC-4 keeps the conversation interface.
  * ADR-0016, ADR-0024 and ADR-0035 are Accepted, so they are superseded, not amended. Replace "amends", and list each status-block edit with links in both directions, as `tools/checkadrs` requires.
  * Give items 27, 32 and 44 one Proposed Changes line each.
  * For "no cloud client", cite ADR-0021, not ADR-0004, or record the rule in ADR-0042.
* **Covers:** ST-9, CB-6, S9-STY-4.

#### A-33. Give context by pointing to the parent

* **Affected:** the whole document. First uses are at 12-15, 99, 173, 184-185, 283, 321-332, 420-425, 453, 460-461 and 773-781.
* **Change:**
  * Add about ten lines, "What this relies on from risk-gated-merge", with section links: Background, Terms, `merge-gate`, the human path, the never-qualify list, the kill switch, the import allowlist and budget, G7, and PR-60 to PR-66.
  * Add one sentence on who turns on auto-merge: the agent, as in the parent's CUJ 3.
  * Use "the tool's repository" and "a team repository" consistently.
  * Do not restate the parent.
* **Covers:** IZO-9, CO-3, CO-4.

#### A-34. Add a Terms section and use one name for each thing

* **Affected:**
  * the whole document. Main lines: 33-39 against 311-319;
  * 46, 130, 212-213, 232, 260, 269, 315, 374, 414, 431, 490-491, 975, 1027, 1063 and 1148.
* **Change:**
  * Add `## Terms` after Non-Goals, limited to new terms that survive the decisions:
    * recorder, record job, store, and each sense of "record";
    * candidate, `clean`, first decisive review, decision-time inputs, quiet period;
    * reach, risk map;
    * tier (both senses, or rename one), label tier, weak label;
    * certified class, holdout, canary, k, N, authority;
    * pause issue, kill switch.
  * Use "judge" for stage 4, and note "change classifier" once.
  * Use the same stage labels in both tables.
  * Make the reveal job the subject in CUJ 1.
  * Say how hotfixes and post-review changes are detected, what an incident excludes at stage 2 as against stage 7, and why QF1's team case matters.
  * Rename `internal/scan` to `internal/secretscan`, or rename the scan job. The rename is moot if DEC-4 drops FW-5.
* **Covers:** ST-12, CO-11, CO-12, CO-13, CO-17, ZO-11, S9-STY-3.

#### A-35. State once what the gate reads, and redraw the diagram

* **Affected:** Overview 46; diagram 278-301; F5 124-128; Non-Goals 157-158.
* **Change:**
  * Replace line 46 with: "The gate never reads the store. It reads policy files at the base, GitHub state, pause issues and the trusted jobs' artifacts."
  * Redraw the diagram so that the store feeds only the trusted jobs and the refit command, and only artifacts and pause issues reach `merge-gate`.
  * Add the release listing and deploy record, the pause issues, and any holdout artifact (A-23).
  * Align the columns.
* **Depends on:** the content follows DEC-1 to DEC-3.
* **Covers:** ST-4, ZO-9, CO-6.

#### A-36. Open Questions: name the sandbox step and what each answer changes

* **Affected:** Open Questions 176-202; Part D 394-397; CUJ 2 222-224.
* **Change:**
  * Name the FW-0 check for each question, and extend lines 178-179 to cover cloud behaviour.
  * Give QF7 a "Holds up" clause (F7's holdout), or remove QF7 if DEC-2 drops the holdout.
  * Add a retention-lock question that holds up F5 and F8, if DEC-3 keeps the lock.
  * Add to QF2 whether auto-merge survives failing gate runs (U-12). Add the pusher question from A-12.
  * Note that QF4 and QF8 were retired.
  * Define both kinds of deploy before line 56, and use one pair of names for them.
  * Use one lead-in style.
  * Give AF-9b and AF-9c their own numbers.
  * Order Part F by stage number, or say why not.
* **Covers:** ST-10, DES-22, CO-16, ST-15.

#### A-37. Order of work: match the table, remove cycles, and make FW-0 a table

* **Affected:** Order of work 815-832; FW-0 836-851; FW-3 934-941; FW-6 999-1037; FW-10 1143-1169.
* **Change:**
  * **Text and table.**
    * Make line 817 match the table; FW-5 also has no dependency.
    * Drop "each step is useful if nothing after it is built" where it does not hold (FW-0, FW-5).
    * Move PR-61 to PR-66 into FW-8's "Depends on" cell.
  * **Cycles.**
    * Split FW-0 into a no-code part and a part run after FW-6's apply. Name a scratch bucket for the lock test if DEC-3 keeps the lock.
    * Give FW-3 a provisional cost ceiling.
    * Have FW-6 make no dispatches until FW-7, or state that dependency.
    * Store raw inputs from which features can be recomputed, or modify `scan.go` in FW-10 and say that replay starts from that date.
  * **FW-0.**
    * Heading: "sandbox tests and team baseline".
    * Goal column: "QF1, QF2, QF3, QF5, QF7, bucket lock".
    * Body as a table: Question, Where run, Result, Decides.
    * Name the baseline file, and who completes PR-60.
* **Covers:** IR-18, CO-15, IR-23.

#### A-38. Release listing by ref range; defer the deploy-record action

* **Affected:** F4 120-123; QF5 193; CUJ 6 254-262; Part C 351-364; items 13-16 (945-971).
* **Change:**
  * List by ref range: a per-merge deploy is one merge commit, and a batched release spans two tags.
  * Defer item 15 until QF5 finds a deploy with no ref. Check in FW-0 whether jobs that declare `environment:` already create deployment records (U-23).
  * Add one line on a redeploy or rollback of an older ref.
  * State who may create deployment records and incident issues, and accept the forgery risk.
  * Define "how it merged", and "outcomes so far" over a set of pull requests.
  * Handle commits with no pull request or with several.
  * Add the flags, and keep CUJ 6's "unreviewed ones first" order.
  * Move the paging observation into FW-0 (U-22).
  * Name the reused code: `PullRequestsForCommit`, `humanReviews`, the outcome attribution code and `findRiskComment`.
* **Covers:** IZO-12, ZO-12, DES-21, IR-9.

#### A-39. Specify CLI verbs, flags and exit codes

* **Affected:** items 8, 14, 24, 30, 36 and 43 (902-910, 951-958, 1027-1030, 1074-1081, 1115-1119, 1164-1169).
* **Change:**
  * Add an error type and an exit code in `main.go`, so that a failure exits non-zero.
  * Give each command its flags, validation rules and exit codes.
  * Give `judge` explicit verbs: `judge run`, `judge record`, `judge report`.
  * List `flags.go` and `main.go` wherever they change, including `owners snapshot` and `refit report`.
* **Covers:** IR-12.

#### A-40. Specify FW-8's data formats and gate behaviours

* **Affected:** items 33-36 (1094-1119).
* **Change:**
  * Reconcile the new class fields (stage list, `target`, `resumed_at`) with PR-62's, and state the policy version bump.
  * Enumerate the `tier` values and the snapshot layout, including nested teams and individual owners.
  * Define how caps are counted (see A-20) and when a day starts (UTC).
  * Define the human path's ownership rule.
  * For `reviewer owners snapshot`: add a team-members `ghclient` method, the verb and the dispatch, and reuse `codeowners.Locations`.
  * Give every key of the class format, and reword items 34 and 36.
* **Covers:** IR-17, S9-STY-14.

#### A-41. Name the test cases and complete the Verification Plan

* **Affected:** items 10, 13-15, 18, 21, 24-26, 30, 33-36, 39, 40, 42 and 43; Verification Plan 1173-1187.
* **Change:**
  * Name happy-path and edge cases for each file, starting with the safety-critical paths:
    * draw-once and sticky rejection;
    * the artifact filters: a non-default branch, a `pull_request` event, a failed run, a wrong workflow path, a duplicate name, an expired artifact;
    * the gate truth tables the parent requires.
  * Add to the Verification Plan:
    * `terraform fmt -check` and `validate` for `deploy/store`;
    * a `fit.py` run on a fixture, if FW-10 stays;
    * one `deploy-record` run, if item 15 stays;
    * a step for each goal check (F3, F4, and F5 with an import test);
    * the golden file paths, with the commands that compare and update them.
* **Covers:** IR-20, IR-21.

#### A-42. Define the judge's verdict contract and configuration

* **Affected:** Part E 426-441; item 12 (937-941); items 28-30 (1055-1081); NFR Compatibility 782-784.
* **Change:**
  * **Verdict.** Give the closed reason list, define `clean`, give the rule for naming hunks and matching coverage, and say how missing patches are handled.
  * **Output mechanism.** Under DEC-4, a single call uses `Provider` JSON. The agent loop needs final-text parsing, a submit tool or a new request field.
  * **Configuration.**
    * Use one location, and name its files.
    * An absent file uses the compiled defaults; an invalid file makes every run return "needs a person".
    * Add the missing settings: a timeout, or turn and token limits; the base URL.
  * **One home per number.** ZO-10 and IZO-6 make the enforced file the source, with the sheet citing it; IR-14 proposes the reverse. DEC-5 settles which.
* **Depends on:** timing follows DEC-1.
* **Covers:** IR-14, ZO-10.

#### A-43. Give every planned file one exact path and one marker

* **Affected:** Target Files to Create/Modify, 834-1171.
* **Change:**
  * Replace "Modify or Create" with one marker per file (items 26, 34, 38).
  * Name files, not directories: item 33 should name `policy.go` and `predicates.go`.
  * Name each test file, and check that it exists. There is no `gather_test.go` and no `write_test.go`.
* **Covers:** CB-8.

### Nit

#### A-44. Fix heading levels and Additional Resources

* **Affected:** 789-808.
* **Change:**
  * Promote Additional Resources and Future Improvements to H2.
  * Make the ADR list match the body: add 0004, 0008 and 0010, and keep 0012 and 0033 only if A-32 adds citations.
  * Link each ADR and each named brief.
  * CO-18's unsourced "about half wrong" is fixed in A-29.
* **Covers:** ST-16, ST-17, CO-18.

#### A-45. Correct citations and unsourced claims

* **Affected:** Part D 404-405; AF-4 553-555; AF-8 587, 590; AF-18 685; AF-23 723.
* **Change:**
  * For GreenLight's `shadow` column, cite the round-2 findings file inline (the writer sets no value; the column defaults to false), or correct the brief.
  * Name AF-4's scorer and its metric.
  * If AF-8 stays rejected (DEC-4), write its yield claim as an expectation.
  * State the team's size once, in The Problem.
  * Say which way the audit's bias errs.
* **Covers:** S7-STY-5, S7-STY-8.

#### A-46. Wording in the FeatureRange

* **Affected:** lines 12-13, 20, 41, 68, 74, 85, 88, 92, 94, 99, 107-112, 124-127, 136, 162-165, 184, 197-199, 241-242, 251-252, 331-332, 353-357, 395-396, 453, 457, 466-467, 479, 488-495, 522, 596, 653 and 780.
* **Change:**
  * **Hedges and GitHub claims.**
    * State the hedge once, and point to QF7.
    * Drop the clause at 395-396.
    * Mark these as unverified: "GitHub deletes CI results", "issues cannot be deleted without admin rights", "GitHub records no views" (U-16, U-19, U-20).
  * **Names.** Call the parent "the risk-gated-merge design", and use "this design" only for this document.
  * **Literal wording.** Use the replacements S7-STY-11 gives.
  * **Long sentences.** Turn F2 and Part G into lists, and split the Non-Goal at 162-165 in two.
  * **Repetition.** State "the gate never reads the store" and the refit report's contents once each, and point to them.
  * **CUJ 5.** Write "a reland with the same patch identity never qualifies".
* **Covers:** S7-STY-9, S7-STY-10, S7-STY-11, S7-STY-12, S7-STY-13, DES-23.

#### A-47. Wording in the plan

* **Affected:** items 10, 13, 25 and 29; lines 899, 940, 1076 and 1080.
* **Change:**
  * Rename the methods `ListCheckRuns`, `GetCombinedStatus` and `ListCommitsBetween`.
  * Name the new writer interfaces, for example `Dispatcher` and `IssueOpener`, and say "no merge, approve, close or push method".
  * Replace "failing safe" with "any change the model cannot place in a category is rejected".
  * Write "the judge's size check (judge size limits)" for the judge and "class size limits" for stage 2.
* **Covers:** S9-STY-9, S9-STY-10, S9-STY-12, S9-STY-13.

#### A-48. Plan housekeeping

* **Affected:** line 818; items 21 and 42; lines 1179-1180, 834-1172 and 1191-1193.
* **Change:**
  * List `deploy/store/.terraform.lock.hcl`.
  * Say how SPDX headers and the Python dependency's licence are checked.
  * Write the `make check` target list exactly as the Makefile has it.
  * Write "Step identifiers start with FW".
  * Give every item a Type / Scope line, use one heading case, and tag every step heading with its goal.
  * Expand "EGM" once, or drop the duplicate provenance line.
* **Covers:** IR-24, CB-9, S9-STY-8, S9-STY-15, S9-STY-16.

#### A-49. Make each FeatureRange statement match its plan item

* **Affected:**
  * Part A 328 against FW-1 858-859;
  * stage table 315 against item 40 (1147-1148);
  * CUJ 7, Part G and Non-Goals 168 against items 42-43;
  * Compatibility 782-784 against 1064;
  * the ADR table against 1171;
  * stage table 314 and line 14 against 917-918.
* **Change:**
  * Make each pair agree. A-15, A-10, A-42, A-32 and A-17 handle most of them.
  * State whether the gate reads the risk record at all.
* **Covers:** CO-14.

## 4. Traceability Matrix

Every raw finding ID from the five reports appears once. ZO-4 and IC-4 are one merged finding in Stage 5 with two IDs, so both are listed.

| Raw ID | Stage | Raw severity | Maps to |
| --- | --- | --- | --- |
| ZO-1 | 5 | Blocker | Covered by decision DEC-1 |
| ZO-2 | 5 | Major | Covered by decision DEC-1 |
| ZO-3 | 5 | Major | Covered by decision DEC-4 |
| ZO-4 | 5 | Major | Covered by decision DEC-3 |
| ZO-5 | 5 | Major | Covered by decision DEC-2 |
| ZO-6 | 5 | Major | A-10 |
| ZO-7 | 5 | Major | A-19 |
| ZO-8 | 5 | Major | A-13 |
| ZO-9 | 5 | Nit | A-35 |
| ZO-10 | 5 | Nit | A-42 |
| ZO-11 | 5 | Nit | A-34 |
| ZO-12 | 5 | Nit | A-38 |
| ZO-13 | 5 | Nit | A-18 |
| ZO-14 | 5 | Nit | A-15 |
| ZO-15 | 5 | Nit | A-20 |
| IC-1 | 5 | Major | Covered by decision DEC-2 |
| IC-2 | 5 | Major | A-4 |
| IC-3 | 5 | Major | A-22 |
| IC-4 | 5 | Major | Covered by decision DEC-3 |
| IC-5 | 5 | Major | A-11 |
| IC-6 | 5 | Nit | A-12 |
| IC-7 | 5 | Nit | Dropped (Stage 8, IZO-15: under D6 the judge earns no credit, so a rotating private canary pool protects margin, not certification) |
| IC-8 | 5 | Nit | A-10 |
| CO-1 | 6 | Blocker | A-1 |
| CO-2 | 6 | Major | A-9 |
| CO-3 | 6 | Major | A-33 |
| CO-4 | 6 | Major | A-33 |
| CO-5 | 6 | Major | A-30 |
| CO-6 | 6 | Major | A-35 |
| CO-7 | 6 | Major | A-7 |
| CO-8 | 6 | Major | A-11 |
| CO-9 | 6 | Major | A-12 |
| CO-10 | 6 | Major | A-24 |
| CO-11 | 6 | Major | A-34 |
| CO-12 | 6 | Nit | A-34 |
| CO-13 | 6 | Nit | A-34 |
| CO-14 | 6 | Nit | A-49 |
| CO-15 | 6 | Nit | A-37 |
| CO-16 | 6 | Nit | A-36 |
| CO-17 | 6 | Nit | A-34 |
| CO-18 | 6 | Nit | A-44 |
| DES-1 | 7 | Blocker | A-4 |
| DES-2 | 7 | Major | A-15 |
| DES-3 | 7 | Major | A-22 |
| DES-4 | 7 | Major | A-22 |
| DES-5 | 7 | Major | A-23 |
| DES-6 | 7 | Major | A-11 |
| DES-7 | 7 | Major | A-1 |
| DES-8 | 7 | Major | A-14 |
| DES-9 | 7 | Major | A-6 |
| DES-10 | 7 | Major | A-12 |
| DES-11 | 7 | Major | A-12 |
| DES-12 | 7 | Major | A-13 |
| DES-13 | 7 | Major | A-7 |
| DES-14 | 7 | Major | A-27 |
| DES-15 | 7 | Major | A-20 |
| DES-16 | 7 | Major | A-2 |
| DES-17 | 7 | Major | A-8 |
| DES-18 | 7 | Major | A-28 |
| DES-19 | 7 | Major | A-16 |
| DES-20 | 7 | Nit | A-8 |
| DES-21 | 7 | Nit | A-38 |
| DES-22 | 7 | Nit | A-36 |
| DES-23 | 7 | Nit | A-46 |
| ST-1 | 7 | Blocker | A-3 |
| ST-2 | 7 | Major | A-7 |
| ST-3 | 7 | Major | A-5 |
| ST-4 | 7 | Major | A-35 |
| ST-5 | 7 | Major | A-24 |
| ST-6 | 7 | Major | A-31 |
| ST-7 | 7 | Major | A-29 |
| ST-8 | 7 | Major | A-9 |
| ST-9 | 7 | Major | A-32 |
| ST-10 | 7 | Major | A-36 |
| ST-11 | 7 | Major | A-31 |
| ST-12 | 7 | Major | A-34 |
| ST-13 | 7 | Major | A-30 |
| ST-14 | 7 | Nit | A-15 |
| ST-15 | 7 | Nit | A-36 |
| ST-16 | 7 | Nit | A-44 |
| ST-17 | 7 | Nit | A-44 |
| S7-STY-1 | 7 | Major | A-9 |
| S7-STY-2 | 7 | Major | A-29 |
| S7-STY-3 | 7 | Major | A-25 |
| S7-STY-4 | 7 | Major | A-29 |
| S7-STY-5 | 7 | Nit | A-45 |
| S7-STY-6 | 7 | Nit | A-24 |
| S7-STY-7 | 7 | Nit | A-6 |
| S7-STY-8 | 7 | Nit | A-45 |
| S7-STY-9 | 7 | Nit | A-46 |
| S7-STY-10 | 7 | Nit | A-46 |
| S7-STY-11 | 7 | Nit | A-46 |
| S7-STY-12 | 7 | Nit | A-46 |
| S7-STY-13 | 7 | Nit | A-46 |
| IZO-1 | 8 | Blocker | Covered by decision DEC-1 |
| IZO-2 | 8 | Major | A-9 |
| IZO-3 | 8 | Major | Covered by decision DEC-4 |
| IZO-4 | 8 | Major | Covered by decision DEC-3 |
| IZO-5 | 8 | Major | Covered by decision DEC-2 |
| IZO-6 | 8 | Major | A-1 |
| IZO-7 | 8 | Major | A-11 |
| IZO-8 | 8 | Major | A-10 |
| IZO-9 | 8 | Major | A-33 |
| IZO-10 | 8 | Major | A-12 |
| IZO-11 | 8 | Nit | A-15 |
| IZO-12 | 8 | Nit | A-38 |
| IZO-13 | 8 | Nit | Covered by decision DEC-6 |
| IZO-14 | 8 | Nit | A-19 |
| IZO-15 | 8 | Nit | A-22 |
| IR-1 | 9 | Blocker | A-7 |
| IR-2 | 9 | Blocker | A-5 |
| IR-3 | 9 | Major | A-15 |
| IR-4 | 9 | Major | A-15 |
| IR-5 | 9 | Major | A-18 |
| IR-6 | 9 | Major | A-19 |
| IR-7 | 9 | Major | A-17 |
| IR-8 | 9 | Major | A-17 |
| IR-9 | 9 | Major | A-38 |
| IR-10 | 9 | Major | A-26 |
| IR-11 | 9 | Major | A-25 |
| IR-12 | 9 | Major | A-39 |
| IR-13 | 9 | Major | A-5 |
| IR-14 | 9 | Major | A-42 |
| IR-15 | 9 | Major | A-21 |
| IR-16 | 9 | Major | A-19 |
| IR-17 | 9 | Major | A-40 |
| IR-18 | 9 | Major | A-37 |
| IR-19 | 9 | Major | A-10 |
| IR-20 | 9 | Major | A-41 |
| IR-21 | 9 | Major | A-41 |
| IR-22 | 9 | Nit | A-15 |
| IR-23 | 9 | Nit | A-37 |
| IR-24 | 9 | Nit | A-48 |
| IR-25 | 9 | Nit | A-7 |
| IR-26 | 9 | Nit | A-5 |
| CB-1 | 9 | Blocker | A-8 |
| CB-2 | 9 | Major | A-16 |
| CB-3 | 9 | Major | A-8 |
| CB-4 | 9 | Major | A-26 |
| CB-5 | 9 | Major | A-26 |
| CB-6 | 9 | Major | A-32 |
| CB-7 | 9 | Major | A-6 |
| CB-8 | 9 | Major | A-43 |
| CB-9 | 9 | Nit | A-48 |
| CB-10 | 9 | Nit | A-8 |
| S9-STY-1 | 9 | Blocker | A-6 |
| S9-STY-2 | 9 | Major | A-16 |
| S9-STY-3 | 9 | Major | A-34 |
| S9-STY-4 | 9 | Major | A-32 |
| S9-STY-5 | 9 | Major | A-11 |
| S9-STY-6 | 9 | Major | A-10 |
| S9-STY-7 | 9 | Major | A-1 |
| S9-STY-8 | 9 | Nit | A-48 |
| S9-STY-9 | 9 | Nit | A-47 |
| S9-STY-10 | 9 | Nit | A-47 |
| S9-STY-11 | 9 | Nit | A-7 |
| S9-STY-12 | 9 | Nit | A-47 |
| S9-STY-13 | 9 | Nit | A-47 |
| S9-STY-14 | 9 | Nit | A-40 |
| S9-STY-15 | 9 | Nit | A-48 |
| S9-STY-16 | 9 | Nit | A-48 |

**Totals:** 161 raw IDs. Stage 5 has 23, Stage 6 has 18, Stage 7 has 53, Stage 8 has 15 and Stage 9 has 52.

* 147 map to action items.
* 13 are covered by a decision: DEC-1 (3), DEC-2 (3), DEC-3 (3), DEC-4 (2) and DEC-6 (1). DEC-5 has no row of its own; its sources are mapped to A-1 and A-42.
* 1 is dropped.

## 5. Unverified behaviour

No reviewer had web or cloud access. These GitHub, CLI and cloud behaviours were relied on but not checked. Each row names the FW-0 check that should settle it.

* "Existing" means design item 1, `docs/designs/trials/data-flywheel-sandbox.md`, already lists the check.
* "Add" means FW-0 should gain it.
* "Post-apply" means the part of FW-0 run after FW-6's Terraform apply (A-37).

| # | Behaviour | Raised in | FW-0 step that should check it | Needed if |
| --- | --- | --- | --- | --- |
| U-1 | Who can download a run's artifacts in a private repository | QF7; IC-2, DES-1, Stage 8 | Existing QF7 check | Any trusted job uploads per-pull-request artifacts |
| U-2 | How long artifacts are kept, and what happens when `judge-<patch id>`, `holdout-<number>` or a seal's commitment expires | ZO-4, ST-1, S7-STY-6, IR-20 | Add to the QF7 checks | GitHub-side state under DEC-3; any artifact the gate reads |
| U-3 | Whether job outputs, or artifacts uploaded by the judge job, are readable by repository readers | IC-2 | Add to the QF7 checks | A-4's hand-off from judge to record |
| U-4 | Whether any job in a run can upload artifacts to that run, whatever its `permissions:` | ST-3 | Add to the QF3 checks | A-5's layout; A-22's single run |
| U-5 | Whether a repository-wide listing of artifacts by name exists and returns the producing run's workflow path, event and branch | DES-15, IR-15, ZO-15 | Add to the QF2 / G7 latency measurement | A-21 |
| U-6 | Whether a pull request's workflow, or anyone with write access, can call, dispatch, read or write the trusted jobs' artifacts or the store; make a judge run carry a chosen verdict; or cancel judge runs and choose which output the record job ingests | QF3, IC-3 | Existing QF3 check; add the cancel-and-choose case | F5, F7, F8 |
| U-7 | Whether the cloud identity can be bound to the repository, workflow file, default branch and event, and whether keyless federation needs `id-token: write` on each job | QF3, IR-1 | Existing QF3 binding check, post-apply; add the `id-token` case | Any store write identity |
| U-8 | Whether an environment-scoped secret can be limited to default-branch trusted jobs, and whether a same-repository pull request workflow can read repository secrets | IC-4, DES-14 | Add to the QF3 checks | A keyed-hash holdout under DEC-3; login hashing (removed by A-27) |
| U-9 | Whether a scheduled job can re-run the pinned required gate, which permission that needs (`actions: write` is suspected), and whether the run ID stays the same across re-run attempts | QF3, IC-5, S9-STY-5, CB-5, Stage 5 | Existing QF3 re-run check; add the permission and run-ID cases | A class that declares a hold (A-11); A-26's object key |
| U-10 | Whether a workflow started by a review runs the pull request's own copy of the file | QF3 | Existing QF3 check | Any review-triggered job |
| U-11 | Whether a check-run completion time, or a machine-readable output of the gate's own pinned-workflow run, can anchor a hold's start without being forged | DES-6, IZO-7 | Add to the QF3 checks | A class that declares a hold (A-11) |
| U-12 | Whether auto-merge stays enabled through failing "waiting" gate runs | DES-22 | Add to the QF2 checks | CUJ 2; any hold |
| U-13 | Whether GitHub exposes who made each push to a pull request branch | DES-10, IR-6 | Add to the QF1 checks | Stage 1's pusher rule (A-12) |
| U-14 | Whether GitHub treats a CODEOWNERS team that includes the author like a lone owner, and whether a workflow token can read team membership | QF1, DES-12 | Existing QF1 check | Stage 1; A-13 |
| U-15 | Whether a pinned required workflow is available, and G7's forgery cases | QF2 | Existing QF2 check | F7 |
| U-16 | Which GitHub records expire, and when: CI run data, check runs, deployments. This includes the design's "GitHub deletes CI results after its retention period" | IZO-1, IZO-4, S7-STY-9, Stage 8 | Add as a new check | DEC-1 and DEC-3: what a minimal collector must copy |
| U-17 | Whether revisions that were force-pushed away can still be fetched | ZO-2 | Add as a new check | A judge replay under DEC-1; Part G replay |
| U-18 | Whether the kill-switch repository variable is visible to readers | IC-1, Stage 5 | Add as a new check | Blinding claims under DEC-2 |
| U-19 | Who can close a pause issue or remove its label (triage or write access), and whether issues can be deleted without admin rights | DES-9, S7-STY-9 | Add as a new check | A-6 |
| U-20 | Whether GitHub records views of a pull request | S7-STY-9 | Add as a documentation check | The guessability measure under DEC-2 |
| U-21 | The `GITHUB_TOKEN` rate limit (about 1,000 calls an hour), and whether all jobs in a repository share it | DES-16 | Add to the QF2 / G7 latency measurement | A-2, A-20 |
| U-22 | How the comparison API pages past 250 commits | IR-9, Stage 9 | Add to the QF5 checks | The release listing (A-38) |
| U-23 | Whether jobs that declare `environment:` already create deployment records, and how manual deploys run | ZO-12, IZO-12, QF5 | Existing QF5 check; add the `environment:` case | Item 15 (A-38) |
| U-24 | Which token permissions the judge's read-only token needs to read a pull request's files and description (`pull-requests: read` is suspected), and what `CheckRunsFor` and `CombinedStatus` need | IR-26, IR-7 | Add to the QF3 checks | A-5, A-17 |
| U-25 | Whether `codex exec` and the other CLI providers run outside a git repository, and whether they load agent instruction files from their working directory | IR-4, design Part A | Add a manual run of both real CLIs | F1 item 4 (A-15) |
| U-26 | Whether a locked GCS retention policy applies one period to every object, cannot be shortened, and stops project administrators deleting or replacing objects | ZO-4, DES-13, design lines 394-397 | Existing bucket-lock check, post-apply, on a scratch bucket (A-37) | DEC-3 keeps the lock |
| U-27 | Whether object versioning and a locked retention policy can coexist on one bucket | DES-13, IR-25 | Add to the bucket-lock check | DEC-3 keeps the lock |
| U-28 | Who holds which role in the store's cloud project | ZO-4 | Add as a new check, run before FW-6 | Any store |

## 6. Author's decisions on DEC-1 to DEC-6 (2026-11-29)

The author answered Section 2 in chat on 2026-11-29:

> "Return all of them to the previous design. Regardless of whether the recorder or store or shadow
> judge are needed, those components are required to collect the data that would make future
> training possible. We want to build towards collecting data to improve the tools long term.
>
> On DEC-4, update the design to add tools for listing and reading the diffs."

| Item | Outcome |
| --- | --- |
| DEC-1 | Rejected. Version 1 keeps the recorder, the store and the live shadow judge. Collecting data for future training is a goal in its own right; F3's stop rule gates granting authority, not building or collecting. |
| DEC-2 | Rejected. Version 1 keeps the holdout, blinding as D5 states it, the seal and the reveal, including the lower-priority early reveal. |
| DEC-3 | Rejected. The drafting amendment to D3 stands: the gate never reads the store; the trusted jobs may read it for earlier rejections and holdout draws, behind a locked retention policy and a daily check. |
| DEC-4 | Partly accepted. The judge stays an agent loop inside `reviewer` over source held in memory. The defect behind DEC-4 (the loop's tools cannot see the change) is fixed by adding tools that list the change's files and read their diffs, and one that reads a file at the merge base. The single-completion replacement is not adopted. |
| DEC-5 | Rejected. The separate target sheet stays, as D7 states. |
| DEC-6 | Rejected. The day-one shadow ranking stays, as D8 states; the design must state its purpose. |

Consequences for Section 3: A-7 (store access under the amended D3) and A-8 (the agent-loop judge) apply as Blockers. Every recommendation Stage 8 dropped only because it expected these cuts applies again, including CO-7, ST-2, DES-13, ST-3, ST-5, CO-10, S7-STY-3, S7-STY-6, S7-STY-7, DES-3 and DES-4. Resolution of each action item is in `goldfish_review_report.md`.
