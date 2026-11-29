<!-- SPDX-License-Identifier: MIT -->
# Stage 8: Intermediate Zoom Out

**Target:** `docs/designs/data-flywheel.md`, lines 1-1193. Mode: REVIEW. Uninterrupted mode, so the
document has not changed since Stage 5. Reviewer: `egm-zoom-out`, completed.

**What I read:**
* the persona and `zoom-out-standard.md`;
* the full target and the four GoldfishContext files. Of `risk-gated-merge.md` I read Overview to Part 4, the NFRs, Risks and Limits, the ADR table, Future Improvements, the stack order and PR-60 to PR-66;
* the Stage 5, 6 and 7 reports in full.

**Context sufficiency:** passes. The objective and its motivation are clear. IZO-2 is a root-problem finding, not a context failure.

**Code checked for this stage**, in addition to what Stages 5 and 7 verified:
* `internal/laneb/gather.go:27`, `:39-47`, `:66-67`
* `internal/builtin/laneb.go:48`
* `internal/config/config.go:29`, `:89`
* `internal/model/clisub.go:91`
* `internal/model/converse.go:81-92`, `:184-187`
* `internal/laneb/review.go:84-94`
* `internal/workspace/gateway/gateway.go:233-259`, which already runs a tool loop with limits
* `internal/workspace/assistant/tools.go:33-77`: `read_file` reads at the head commit (`:46-53`), `list_changed_files` returns paths and status only (`:70-71`), and no tool returns a diff or the base version
* `internal/scipfetch/scipfetch.go:51-56`
* `internal/ghclient/stream.go:141-155`, `:169`, `:177-179`
* `cmd/reviewer/outcomes.go:307-311`, `:382-395`, `:416-420`
* `cmd/reviewer/riskcmd.go:102`, `:299-334`
* `deploy/gcp/main.tf:152`
* `docs/adr/0029-add-a-hosted-workspace-service.md:4` and `docs/adr/0031-one-gateway-scanning-at-send.md:28`: both are still Proposed
* `cmd/merge-gate` and `internal/policy` do not exist
* `ghclient` has no method that reads check runs, combined status, deployments or artifacts by name across the repository

**Unverified** (GitHub or cloud behaviour):
* which GitHub records expire (CI run data, check runs, deployments);
* whether a check-run completion time can anchor a hold without being forged;
* whether jobs that declare `environment:` create deployment records;
* who can read artifacts (QF7).

## Overall shape, once all findings are weighed

* **Version 1 scope: does not hold.** Stages 6 and 7 confirm ZO-1. Most of their defects sit in parts that should leave version 1 (IZO-1).
* **The funnel: holds as a frame.** Each class is an allowlist that declares its stages. In version 1 the gate should run stages 1, 2 and 7. Stage 5 belongs to the ruleset, stage 6 should be optional per class, and stages 3 and 4 come later (IZO-7).
* **The store: does not hold as designed.** It should decide nothing. It should wait until something produces data that git and GitHub do not keep (IZO-4).
* **The judge: neither its place in version 1 nor its agent-loop form holds.** Under D6 it adds safety margin, not coverage (IZO-2, IZO-3).

## Stage 5 findings after Stages 6 and 7

| Stage 5 | After Stages 6 and 7 |
| --- | --- |
| ZO-1 | Reinforced. DES-16 makes the same build-gate point independently. CO-1 and DES-5 show the path to authority is undefined. Stands as a Blocker (IZO-1). |
| ZO-2 | Reinforced by DES-17 and DES-20, which show the live agent needs more work. Qualified by DES-8: the review it is compared with may have been written by an agent. |
| ZO-3 | Reinforced by DES-17, DES-20, ST-11 (AF-8's rejection is in no recorded decision) and STY-8. |
| ZO-4 / IC-4 | Reinforced by DES-13, ST-2, CO-7, DES-14 and ST-10. DES-5 qualifies one claim: that the shadow period is "already a full blinded holdout". |
| ZO-5 | Reinforced on the reveal and early reveal (ST-5, CO-10, STY-6). Contradicted on the seal by DES-1. Resolved in IZO-5. |
| ZO-6 | Reinforced by ST-6, STY-1, CO-2, DES-7 and ST-9. |
| ZO-7 | Not taken up. Narrowed in IZO-14. |
| ZO-8 | Reinforced and extended by DES-12 and DES-11. |
| ZO-9, ZO-11 | Reinforced by CO-6 and ST-12, and by CO-17. |
| ZO-10 | Not taken up. Generalised in IZO-6. |
| ZO-12 | Not taken up. DES-21 adds the forgery risk. Extended in IZO-12. |
| ZO-13, ZO-14 | Not taken up. Both re-verified (`riskcmd.go:326-330`; `gather.go:27`, `builtin/laneb.go:48`). Both stand. |
| ZO-15 | Reinforced by DES-15. |
| IC-1 | Reinforced by DES-5. Qualified by DES-8 and ST-7. |
| IC-2, IC-3 | Reinforced by DES-1 (a Blocker there) and DES-3. Both move with the judge. |
| IC-5 | Not taken up. It disappears under IZO-7. |
| IC-6 | Reinforced by DES-11, which proposes a different fix. Resolved in IZO-10. |
| IC-7, IC-8 | Not taken up. IC-8 overlaps DES-7. Both move with their stage. |

Only two Stage 5 positions are contradicted: ZO-5 on the seal, and ZO-4's shadow-holdout claim.

## Findings

### IZO-1: Version 1 still builds the learned-stage machinery first, and Stages 6 and 7 confirm ZO-1 rather than answer it

* **Severity:** Blocker
* **Affected scope:**
  * Overview, Version 1 (lines 51-62); F5 and F6 (124-132);
  * Parts D and E (366-449); What each person sees (497-504);
  * Order of work (815-832); items 17-32 (975-1088).
* **Simplicity rationale:**
  * **The same conclusion was reached independently.**
    * DES-16 finds that F3's stop rule stops granting, not building.
    * CO-1 finds that nothing defines how evidence becomes authority. So nothing in version 1 can say when the judge or the holdout would pay off.
    * DES-5 finds that the version 1 holdout has no route to the gate.
  * **Most later findings fall in parts ZO-1 would remove.**
    * Of the 71 findings in Stages 6 and 7, 13 are defects only in parts ZO-1 takes out of version 1: DES-1, DES-3, DES-4, DES-13, DES-17, DES-20, ST-2, ST-3, ST-5, STY-6, STY-7, CO-7 and CO-10.
    * About 15 more get smaller: CO-1, CO-6, CO-11, CO-13, DES-5, DES-7, DES-15, DES-16, ST-1, ST-9, ST-10, ST-11, ST-12, STY-1 and STY-3.
    * Of the two Stage 7 Blockers, DES-1 goes away: it already says shadow needs no per-pull-request artifact. ST-1 stays but gets smaller.
  * **Fixing those findings in place would bloat the design.** It would add an access table, a retention design, a commitment scheme, re-roll keys, an early-reveal subsection, a holdout row and a cost table. All of them would describe parts that produce no merge and no coverage in version 1.
  * **The one merging step still waits on #41.** FW-8 still depends on #41's PR-61 to PR-66 and on Q4 (`risk-gated-merge.md:977`).
* **Recommendation:**
  * Restate version 1 as:
    1. FW-0, extended to list which GitHub records actually expire;
    2. the F1 guard (IZO-11);
    3. FW-2;
    4. certification evidence in the trials file, with targets in the policy file (IZO-6);
    5. FW-4, listing by ref range (IZO-12);
    6. FW-8 with rule classes only (IZO-5, IZO-7);
    7. optionally, an offline judge replay run by a maintainer (IZO-3).
  * Make the stop rule a build gate. The live judge, the store and the score start only when the trials file shows a class that needs them and can reach its case count.
  * Add one yield table, merging ZO-1, DES-16 and STY-4. Compute it with and without backfilled history (IC-1).
  * This reverses the drafting amendments to D3 and D5, and it replaces F6's live shadow with a replay. Those choices need the author's decision.

### IZO-2: Under D6 the judge cannot add coverage, but the Problem and the Overview present it as the way past rule classes

* **Severity:** Major
* **Affected scope:**
  * Overview (41-44, 61-62); The Problem (66-72, 92-95);
  * F8 (141-144); Non-Goals (152-153); Part F (455-457); CUJ 2 (216-224);
  * AF-2 (536-542), AF-8 (590-591), AF-10 (616-622).
* **Simplicity rationale:**
  * **What the text implies.** The Problem says the other classes were ruled out because "a rule cannot tell from paths alone whether such a change alters behaviour" (70-72). The Overview says learning "reads whether a change alters behaviour (stage 4)" (42-43). A reader concludes that the judge brings those classes back.
  * **What D6 says.** D6, F8 and AF-10 say a class must meet its target without the judge, which may only narrow it (141-142, 152-153, 616-622; brief:812-816).
    * A class certified without the judge does not need it to be admitted.
    * A class that fails without it stays out.
    * So the judge can only lower coverage.
    * AF-8's rejection ("the yield would be too low to certify a class") argues from a role the judge does not have.
  * **What actually brings classes back** in this design is CUJ 2's route: a ruled-out class returns by name on evidence (455-457), with no learned stage. That is AF-2, which the brief never rejected (brief:719-721; ST-6).
  * CO-2, STY-1 and ST-8 each touch part of this. None says the judge has no role in coverage.
* **Recommendation:**
  * Add one Overview paragraph saying where coverage comes from:
    * in version 1, rule classes returning by name on evidence;
    * in a follow-up started by D8's trigger, a scored class with a wider allowlist.
  * Say the judge is margin inside a certified class. Give a measured trigger for building it, for example post-merge audits of a live class finding misses that a judge replay would have caught.
  * Fix CUJ 2 as ST-8 says.
  * This paragraph replaces CO-2, STY-1's rewording and the coverage half of ST-6.

### IZO-3: If the judge is built, start with one completion over the patch, measured by replay; the agent loop as specified cannot see the change

* **Severity:** Major
* **Affected scope:**
  * Part E (414-449); AF-8 to AF-9c (584-614); Future Improvements (803-805);
  * FW-5 (973-995); FW-7 (1053-1088).
* **Simplicity rationale:**
  * **DES-17 is confirmed: the judge's tools cannot show the change.**
    * `read_file` reads at the head commit (`internal/workspace/assistant/tools.go:46-53`).
    * `list_changed_files` returns paths only (`:70-71`).
    * Nothing returns the diff or the base version.
    * A change classifier needs the patch in its prompt or a new tool. Putting the patch in the prompt is AF-8.
  * **DES-20 is confirmed: the conversation interface lacks what the judge needs.**
    * `ConvRequest` has no structured-output field and no temperature field (`internal/model/converse.go:81-92`).
    * It supports Gemini only (`:184-187`).
    * The single-call path already has both: `Provider.Complete` with `JSON: true` and `Temperature: 0` (`internal/laneb/review.go:84-94`).
  * **The loop already exists.** The gateway runs a tool loop with limits (`internal/workspace/gateway/gateway.go:233-259`). Item 28 must either write a second loop, or reuse this one after FW-5 moves four packages out of a service whose ADR is still Proposed (`docs/adr/0029-add-a-hosted-workspace-service.md:4`).
  * **AF-8's rejection has no record.** It appears in no recorded decision (ST-11), and the brief's suggested order used a single completion (brief:745, :907-908).
* **Conflict:**
  * DES-17 recommends repairing the agent: patches as data, a base-read tool, a coverage check from the tool log, and "needs a person" for withheld files. ZO-3 recommends starting with one completion.
  * I favour ZO-3. The patches-as-data part of DES-17 is AF-8. The tool-log check exists only because of the agent loop.
  * Keep from DES-17 only "a withheld file means needs a person". It still applies after the secrets scan (ADR-0012).
* **Recommendation:**
  * `reviewer judge` should be: the size gate, the secrets scan, one completion over the `CompareFiles` patches through `model.Provider`, a schema-checked verdict, and k runs.
  * Use it first as a maintainer-run replay over past pull requests, with canaries mixed in (ZO-2).
  * Add one report column for DES-8: whether the reviewing account's own pull requests carry agent trailers. Do not add a reviewer register.
  * Drop FW-5, items 17-20 and the two Future Improvements that exist only for the loop. Bring them back if replay shows the single call rejects too much of a live class.

### IZO-4: The store should hold no decision state, and in version 1 it has almost nothing to hold that git and GitHub do not already keep

* **Severity:** Major
* **Affected scope:**
  * Non-Goals (157-159, 172); F5 (124-128); Part D (366-412); the ADR-0042 row (511);
  * AF-13 and AF-15 to AF-17 (642-678); NFR Security and Privacy (755-768); items 21-27 (999-1051).
* **Simplicity rationale:**
  * **The additions all serve one premise.** DES-13, ST-2, CO-7, DES-14 and ST-10 each ask for more design: a second bucket, an erasure procedure, an access table, a read identity, a key location, a new Open Question. Every one follows from the premise that deleting a store object makes a pull request eligible again. D3 as decided ("the merge decision never reads the store", brief:805) removes that premise, and all of these with it.
  * **The inputs are already in git.** In version 1, the inputs the recorder seals can be recomputed from git:
    * patch identity comes from `compare(merge base...head)`;
    * the snapshot, the register, the risk map and any score table are files at the base commit;
    * reverts come from merged history;
    * reviews and incident issues stay on GitHub.
  * **What actually expires** is CI run data and, later, judge verdicts, which cannot be recomputed. Exactly which GitHub records expire is unverified.
  * **DES-14 can be met by cutting.** Track records are kept for bot accounts only (D2), so the store needs no person login at all. Store the account type and the stage results, not a hashed login.
* **Recommendation:**
  * State D3 as decided.
  * In version 1, keep only a collector for what FW-0 shows GitHub deletes before `reviewer outcomes` can read it. Otherwise have no store in version 1.
  * Build the bucket, the Terraform root, the identity binding, the schema document, `internal/ledger` and the seal together with the first stage whose data cannot be recomputed: the judge.
  * Drop the locked retention policy, the daily disappearance check and the repository-wide pause when that check fails.
  * Trade-off: the requester wants central storage (brief:772-773). This defers the store until it holds something irreplaceable; it does not drop it.

### IZO-5: Drop the version 1 holdout, blinding, seal and reveal; certify rule classes on audited history and a post-merge audit

* **Severity:** Major
* **Affected scope:**
  * Non-Goals (162-165); F5 (126); F7 (133-137); QF7 (196-200); CUJ 1 (206-214);
  * the scan job (371-375); the reveal job (380); Sealing (410-412); Part F, Holdout (477-482);
  * What each person sees (497-504); AF-22 and AF-23 (712-726); the ADR-0043 row (512);
  * items 23 and 24 (`seal.go`, `reveal.go`, the holdout draws).
* **Simplicity rationale:**
  * **Blinding fails for every version 1 class.** DES-5 confirms IC-1: eligibility for a rule class can be computed from public inputs, so a held-out pull request is visible. STY-3's guessability measure therefore measures something already settled.
  * **ZO-4's shadow claim needs a qualifier.** DES-5 shows the shadow period is a blinded holdout only while nothing reveals eligibility. History from before the classes were announced is better blinded.
  * **Nothing new is needed for evidence or monitoring.** D7 allows a post-merge audit to certify (brief:817-819). The parent already monitors docs-only with tripwires and a weekly audit sample (G5b, `risk-gated-merge.md:128-132`).
* **Conflict 1: the seal.**
  * DES-1 and IC-2 keep a commitment over the verdicts and membership. ZO-5 drops it.
  * I favour ZO-5. No goal needs a commitment made before review.
    * In shadow, DES-1 itself says to publish no per-pull-request artifact, so there is nothing public to commit to.
    * When F8 is built, the one-bit permit (IC-2, DES-1) is enough. The run's provenance and its creation time, which GitHub records, already show when the verdict existed.
* **Conflict 2: whether history can certify.**
  * IC-1 counts backfilled first-review verdicts as certifying cases. DES-8 says those reviews may be agents working under person accounts, and asks for a reviewer register with attestation.
  * I favour IC-1, with a cheaper guard: the existing 30-item audit (`risk-gated-merge.md:587-589`) also checks that each sampled first review was written by a person. If the audit cannot show that, history is used to size classes but not to certify them. No register.
  * ST-7 adds that the pilot had no human reviews (`trials/risk-gated-merge-baseline.md:48-49`), so the size of this pool is unknown until FW-0 runs on a team repository.
* **Recommendation:**
  * Version 1 has none of these: holdout draw, holdout artifact, guessability measure, seal, reveal job, early-reveal command.
  * Rule classes certify on audited first-review history and a blind post-merge audit, in which the auditor sees an unlabelled mix (IC-1).
  * Live classes are monitored by tripwires and a weekly audit sample.
  * This resolves several findings by deletion: ST-5 and CO-10 (early reveal), STY-3's guessability measure, QF7, and the Non-Goal at 162-165.
  * A holdout can return with the judge or the score.

### IZO-6: Certification needs a short definition, and the parent already has the place to record it

* **Severity:** Major
* **Affected scope:** Overview (61-62); F3 (114-119); Part B (345-349); F7 (135); QF6 (194-196); FW-3 (932-941); Verification (1185-1187).
* **Simplicity rationale:**
  * **The gap is real.** CO-1 (a Blocker) and DES-7 are right that "target", "failure", "certified", "stop rule" and "who declares" are undefined. That remains true after the cuts.
  * **CO-1's proposed subsection is too broad.** It also covers holdout mechanics and three class types. After IZO-5 and IZO-8, only rule classes remain in version 1. DES-7's question of which pull requests supply cases at an untried cut-off belongs to the score follow-up.
  * **The parent already has the record.** Its G12 requires each class's policy-file entry to name "its target, its definition of failure, and what happens after the first failure" (`risk-gated-merge.md:166-168`, `:659-662`). A policy change is a reviewed pull request. That already answers who declares a class certified and where.
  * **Numbers have two homes.** F3's target sheet duplicates the policy entry, the same split ZO-10 found for the judge's settings.
* **Recommendation:** add about 15 lines covering:
  * **target:** the maximum rate of a named failure, at 95% confidence, per class;
  * **failure:** defined for each certifying label: an audit verdict, and the first-review label `changed-after-review` once audited;
  * **the zero-failure rule:** zero failures in n cases bounds the rate below about 3/n;
  * **one failure:** what it does, either stop and re-certify, or extend n under a stated rule;
  * **certification:** the reviewed policy change that enables the class, linking its evidence.

  Numbers live once, in the enforced policy file. The trials file holds only the evidence. Drop the "target sheet" as a separate document.

### IZO-7: Leave stage 5 to the ruleset and make stage 6 optional, because these two stages are the only reasons the gate needs a scheduled re-run

* **Severity:** Major
* **Affected scope:**
  * funnel table rows 5 and 6 (37-38); F7 (133-137); CUJ 2 (216-224); stage table rows 5 and 6 (317-318);
  * Part F, Stage 6 (475-476); NFR Latency (773-776); item 37 (1121-1124); QF3's re-run question (191);
  * CUJ 6 (260-262).
* **Simplicity rationale:**
  * **Stage 5 duplicates the platform.** "Required checks passed, branch up to date" is what the parent's first ruleset already enforces (`risk-gated-merge.md:664-667`). GitHub will not merge until those pass, whatever the gate says. Checking them again in the gate makes the gate's verdict depend on when CI finishes.
  * **Stage 6 pulls in four unsolved problems:**
    * a start time nobody can forge (DES-6; the parent's decision record is a comment any workflow can imitate, `risk-gated-merge.md:681-683`);
    * a way to object (CO-8);
    * something that wakes the gate (IC-5);
    * a scheduled re-run of a required workflow, which QF3 has not confirmed and item 37 makes conditional.
  * **The precedents do without a hold.** The parent's docs-only class has none, and neither does GreenLight (`briefs/data-flywheel-radar-lessons.md:107-108`).
  * **Without stages 5 and 6, the gate becomes stateless.** It decides from the pull request's state at each event. It needs no stored start time, no wake and no scheduled re-run.
* **Recommendation:**
  * Declare stage 5 as provided by the ruleset.
  * Make stage 6 a stage that a class may declare, off for the first classes in version 1.
  * If a class does declare a hold:
    * an objection is any human review, which stage 2 already handles;
    * the start time is an event GitHub records on the head, such as the completion of the required check (whether that time can be forged is unverified);
    * only then does QF3's re-run question block anything.
  * Give pauses one exit, a reviewed policy change. CUJ 6's "until attribution is recorded" becomes a note in that change.

### IZO-8: The score belongs in a follow-up design, and Stages 6 and 7 add four more reasons

* **Severity:** Major
* **Affected scope:**
  * Overview (61-62); F9 (145-148); stage table row 3 (315); Part F, Stage 3 (483-484);
  * Part G (486-495); CUJ 7 (264-272); AF-1, AF-4, AF-5, AF-6 (526-574); FW-10 (1141-1171).
* **Simplicity rationale:** ZO-6 stands. Stage 7 adds four problems:
  * D8's "only if" was dropped (ST-6; brief:820-822).
  * The text says the score both narrows and widens (STY-1, CO-2).
  * No population exists to test an untried cut-off (DES-7).
  * F9 reverses the parent's non-goal of passing a recall test first (`risk-gated-merge.md:175-177`; ST-9).

  Each is design work on a stage that cannot be checked until data exists. Fixing them here enlarges a part that should not be here.
* **Recommendation:**
  * Move F9, Part G, CUJ 7, stage 3's gate details, AF-1/4/5/6 and FW-10 to a follow-up design, started by D8's trigger.
  * Keep one sentence here, in STY-1's wording: a scored class may later list a wider allowlist, and the score may only remove pull requests from it.
  * Carry DES-7's cut-off question, IC-8 and ST-9's recall-test row into that follow-up.

### IZO-9: Add context by pointing to the parent, not by restating it; most other requested sections shrink or vanish after the cuts

* **Severity:** Major
* **Affected scope:** the whole document. The recommendations concerned are CO-3, CO-4, CO-5, CO-9, ST-1, ST-2, ST-12, ST-13, DES-15 and DES-16.
* **Simplicity rationale:**
  * **Thirteen additions are requested.** Stages 6 and 7 together ask for:
    * Background;
    * a summary of #41;
    * a table of D1 to D8;
    * Terms;
    * Risks and Limits;
    * an access table;
    * a cost and quota table;
    * a list of gate calls per stage;
    * a tier table;
    * an early-reveal subsection;
    * a holdout row;
    * a certification subsection;
    * a coverage paragraph.
  * **Needed, and short:**
    * certification (IZO-6) and coverage (IZO-2);
    * D1 to D8 in one line each, with D6 quoted word for word because ADR-0041 cites it (CO-5, ST-13);
    * Risks and Limits sized to version 1 (ST-1; the feature-spec standard requires it);
    * Terms limited to new terms that survive the cuts (ST-12).
  * **Context by pointer:**
    * The parent already has a Background (`risk-gated-merge.md:47-61`) and a Terms section (`:205-242`). They cover `reviewer`, the two lanes, the workspace, required workflows, auto-merge and the kill switch.
    * Restating #41 here (CO-4) would drift from the parent.
    * A list of about ten lines, "What this relies on from risk-gated-merge", with section links, meets CO-3 and CO-4.
    * Add one sentence on who turns on auto-merge: the agent, as in the parent's CUJ 3 (`risk-gated-merge.md:313-314`).
  * **Shrink or vanish after the cuts:**
    * the access table becomes one line, or nothing if there is no store;
    * the cost table goes, because version 1 makes no model calls apart from an optional replay;
    * the early-reveal subsection and the holdout row go with their features;
    * the tier table becomes one sentence;
    * the call list becomes a recount in the Latency NFR (DES-15 with ZO-15).
  * **Net effect.** By my count of the ranges named in IZO-1 to IZO-8, the cuts remove roughly 400 of the 1,193 lines. The needed additions come to under 100.

### IZO-10: Stage 1 on the version 1 merge path: favour live revocation over a drift-check job

* **Severity:** Major
* **Affected scope:**
  * funnel row 1 (33); stage table row 1 (313); QF1 (181-183); CUJ 3 (226-234);
  * Part F, Stage 1 (458-463); AF-19 (689-694); items 33 and 36.
* **Simplicity rationale:**
  * **QF1's answer matters today.** DES-12 extends ZO-8: if the answer is yes, any team member's agent already merges owned code without review wherever Part 2 is live. Keep: QF1 states what follows from each answer.
  * **Conflict: how to handle a stale snapshot.**
    * DES-11 wants a maximum age plus a drift-check job with an organisation-read identity.
    * IC-6 wants the gate to revoke eligibility live by checking current write permission. The parent already plans that call (`CollaboratorPermission`, `risk-gated-merge.md:1254`) and uses it on the human path (`:638-640`).
    * I favour IC-6 plus DES-11's maximum age, which is cheap because the snapshot already carries its date (item 33, lines 1097-1099).
    * Drop the drift job. It needs a new identity and a new job to report what live revocation already blocks.
  * **DES-10: pushers have no data source.** Keep it as an Open Question. Take the simplest fallback: any commit not authored by the author account disqualifies the pull request, and the forgery risk is accepted.
  * **CO-9: the bot record needs no store.** A bot's "clean measured record" can come from F2's report, which gains each pull request's author account and type (108-112), grouped by bot. CUJ 3's "threshold" sentence describes something version 1 does not have; delete it.
  * **Keep ZO-8.** Docs-only becomes a gate class, and stage 1 needs a definition for unowned paths.

### IZO-11: Ship F1 now, on its own, and take the cheaper half of DES-2

* **Severity:** Nit
* **Affected scope:** Overview (53); F1 (103-106); Part A (321-332); items 2-5 (853-880).
* **Simplicity rationale:**
  * **F1 stands alone.** All seven brief lenses said to fix it "now, as its own pull request" (brief:121-122), and it depends on nothing in this design.
  * **DES-2's gap is real.** The guidance list and `promptDir` come from `.review/config.yaml` in the checkout under review (`internal/config/config.go:29`, `:89`; `internal/laneb/gather.go:66-67`).
    * DES-2 offers two fixes: read the config at the base commit, or skip guidance (or the whole lane) when the pull request changes `.review/config.yaml`.
    * Skipping is cheaper.
  * **ZO-14 is confirmed, so item 3 goes.** `Gather` already takes `base` (`gather.go:27`) and is called with `req.Base` (`internal/builtin/laneb.go:48`).
  * **ST-14: FW-1's git route also covers `--staged`.** Correct Part A's "contents API".

### IZO-12: Listing by ref range covers both deploy kinds if releases are tagged; defer the deploy-record action

* **Severity:** Nit
* **Affected scope:** F4 (120-123); QF5 (193); CUJ 6 (254-262); Part C (351-364); items 13-16 (945-971).
* **Simplicity rationale:**
  * **Ref ranges already cover both kinds.** The author recorded that deploys use GitHub Actions and GitHub releases (brief:778). A per-merge deploy is one merge commit; a batched release spans two tags. `reviewer release --from --to` lists both without any deployment record.
  * **Item 15 adds cost and risk:**
    * a composite action and `deployments: write` in every deploy workflow;
    * possibly duplicate records, if GitHub already creates them for `environment:` jobs (ZO-12, unverified);
    * a label anyone with write access can forge (DES-21).
* **Recommendation:**
  * Defer item 15 until QF5 finds a deploy with no ref.
  * Keep DES-21's rollback point as one line on how the listing treats a redeploy of an older ref.

### IZO-13: Remove version 1 items that nothing consumes

* **Severity:** Nit
* **Affected scope:** Non-Goals (155-156); the scan job (373); Part F, Stage 2 (467-468); item 34 (1104).
* **Simplicity rationale:**
  * **The day-one ranking has no reader.** The day-one size-and-path shadow ranking is stored, but nothing reads it; CO-13 found no stated purpose. It is AF-3's queue ordering, already listed as a future improvement (801-802).
  * **Daily caps cost more than they protect at this volume.**
    * They are counted "from the day's passing gate runs" (1104), which adds run listing to a gate already over its call budget (DES-15).
    * At version 1 volumes (docs-only was 3.2% of the pilot), a cap will not bind.
* **Recommendation:**
  * Drop the ranking from version 1.
  * Either count caps from merged pull requests in one search call, or introduce caps when volume makes them bind.

### IZO-14: One owner for rule-stage evaluation; patch identity waits for the judge

* **Severity:** Nit
* **Affected scope:** items 7, 23, 33 and 34 (893-900, 1018-1025, 1094-1108).
* **Simplicity rationale:**
  * **The patch-identity half of ZO-7 defers.** No later stage took ZO-7 up. After IZO-1 and IZO-7, the gate needs no patch identity in version 1: there is no judge artifact and no hold keyed by patch.
  * **The never-qualify half stands.**
    * The parent's PR-62 puts `NeverQualify` and `Evaluate` in `internal/policy` (`risk-gated-merge.md:1262-1268`).
    * Item 7 builds the same list a step earlier in `internal/funnel`.
    * Neither package exists yet.
* **Recommendation:**
  * Build the stage 1 and stage 2 evaluation in `internal/policy` during FW-2, pulling PR-62's evaluator forward.
  * Drop `internal/funnel`.

### IZO-15: When F8 is built, match the re-roll and binding defences to the judge's no-credit role

* **Severity:** Nit (deferred work)
* **Affected scope:** F8 (141-144); CUJ 4 (236-243); Part E, record (430-434); Part F, Stage 4 (469-474); item 39 (1134-1139).
* **Simplicity rationale:**
  * **The judge carries no target.** Under D6, a re-rolled pass admits a pull request from a class that already meets its target without the judge. What is lost is margin, not certification.
  * **Take these, because they are cheap:**
    * the gate uses the newest record artifact for this pull request, and its pull-request number and patch identity must match (from DES-3; this closes the force-push-back and inheritance cases);
    * a pass is bound to the judge policy hash and the model ID (first half of DES-4);
    * judge and record run in one workflow run, with record always running (IC-3; this also settles ST-3's workflow-file binding);
    * the one-bit permit (IC-2, DES-1).
  * **Drop these:**
    * successor and path-overlap keys, and counting closed pull requests (IC-3, DES-3), because they add per-source state to protect margin;
    * re-judging when any file in the tool log changes (DES-4), which is implementation detail and moot with a single call; re-judge only when a touched file changes;
    * rotating private canaries (IC-7);
    * the detailed design of a repository-wide artifact lookup (DES-15), which belongs in the follow-up's implementation plan.

## Recommendations from Stages 6 and 7: keep, merge or drop

### Keep

* **CO-1:** short form, rule classes only (IZO-6).
* **CO-3, CO-4:** as section links to the parent, plus who turns on auto-merge.
* **CO-8:** answered by cutting (IZO-7).
* **CO-9:** tiers in one sentence; bot record from F2's report.
* **CO-14, CO-15:** cheap consistency fixes that survive the cuts.
* **DES-2:** a real F1 gap; skip guidance when the pull request changes `.review/config.yaml`.
* **DES-6:** only for classes that declare a hold.
* **DES-9:** count every pause issue the trip job wrote; simpler than checking which are open.
* **DES-10:** an Open Question plus the simplest fallback.
* **DES-12:** one sentence per QF1 answer.
* **DES-18:** say what "confidence" maps to, or make it a non-goal.
* **DES-19:** cheap correctness fix.
* **DES-21:** one line on redeploys; accept the forgery risk.
* **DES-22:** add to QF2.
* **DES-23:** one word.
* **ST-1:** Risks and Limits, sized to version 1.
* **ST-4:** redraw the diagram; it is smaller after the cuts.
* **ST-6:** relabel AF-2; restore D8's condition.
* **ST-7:** attribute the team figures; describe the pilot accurately.
* **ST-8:** fix CUJ 2's class.
* **ST-14, ST-16:** cheap fixes.
* **STY-2:** the Overview must not overstate.
* **STY-5:** citation fix.
* **STY-8:** AF-8's yield claim is a prediction.
* **STY-9:** removes hedges.
* **STY-10:** one name for the parent design.
* **STY-11:** literal wording, low priority.
* **STY-12:** lists instead of long sentences.
* **STY-13:** removes repetition.

### Merge

* **CO-2 and STY-1:** into IZO-2's coverage paragraph.
* **CO-5 with ST-13:** D1 to D8 in one line each, D6 verbatim.
* **CO-6 with ZO-9:** fix line 46; the holdout parts go.
* **CO-11, CO-12, CO-13, CO-17 with ST-12 and ZO-11:** one short Terms section, new terms only.
* **CO-16 with ST-15:** note retired IDs; give QF7 its "holds up" or remove QF7.
* **CO-18 with ST-17 and STY-4:** heading levels, and a source for "about half wrong".
* **DES-1 with IC-2 and ZO-5:** no artifact in shadow; a one-bit permit with F8; no commitment.
* **DES-5 with IC-1:** rule classes certify on audit and history; no holdout row.
* **DES-7:** into IZO-6; the cut-off half goes to the score follow-up.
* **DES-8 with IC-1:** the audit checks review provenance; no register.
* **DES-11 with IC-6:** live revocation plus a maximum age; no drift job.
* **DES-14:** into IZO-4; store no person logins.
* **DES-15 with ZO-15:** a recount in the Latency NFR.
* **DES-16 with ZO-1 and STY-4:** one yield table and a build gate.
* **DES-17 and DES-20 with ZO-3:** a single completion over the patch.
* **ST-9:** add a "When" column here; the judge and score rows go to their follow-ups.
* **ST-10:** name the sandbox step for each question; the lock question goes.
* **ST-11 with ST-6:** "Not chosen" where no decision is recorded; move the judge, store and score alternatives with their parts.

### Drop

* **CO-7:** disappears once the store decides nothing and the judge leaves version 1.
* **CO-10, ST-5:** delete early reveal rather than design it.
* **DES-3:** move to the F8 follow-up; keep only the cheap half (IZO-15).
* **DES-4:** move to the F8 follow-up; the tool-log re-judge is implementation detail.
* **DES-13:** remove the lock instead.
* **ST-2:** disappears once the store decides nothing.
* **ST-3:** disappears with the judge out of version 1; later, judge and record run in one run.
* **STY-3:** drop the measurements rather than add thresholds.
* **STY-6:** the seal is removed.
* **STY-7:** moves with the judge.
