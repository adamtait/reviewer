<!-- SPDX-License-Identifier: MIT -->
# Stage 6: Comprehension Test

**Target:** `docs/designs/data-flywheel.md` (FeatureRange 1-812, DetailedRange 813-1193). Read alone,
with no linked files and no document standard. Reviewer: `egm-comprehension`, completed.

**What this proposes**

This design extends the risk-gated-merge design (the stack ending in #41) so that more pull requests can merge without a human review. Each pull request goes through a seven-stage funnel. Rule stages decide who may use the funnel, what it may never touch, which exact commit passed, a visible hold before merge and tripwires after it. Two learned stages, a risk score table and a model "judge" that checks every part of a change falls in a named safe category, may only reject or rank inside a rule-defined merge class. Version 1 gives no authority to a learned part: it stops the model lane taking instructions from the pull request it reviews, fixes and extends `reviewer outcomes`, writes a target sheet per class, adds a read-only release listing backed by GitHub deployment records, builds a recorder (trusted default-branch jobs writing to an append-only, retention-locked bucket the gate never reads), runs the judge in shadow, and turns on rule-only unreviewed merges through `merge-gate` with a holdout. Later, a class may add the judge as a veto and then a score cut-off, each only after the class's holdout reaches the target sheet's case count, and every refit or threshold change lands as a pull request a person reviews, with a replay of which past pull requests would change status.

**How the existing system works, per this document**

`reviewer` appears to be this repository's pull-request review tool (the document never says so). On pull request events it runs an advisory review job and a risk job. The risk job posts `risk/` labels and a risk comment and keeps its own copy of the labels in a hidden list, and a "model lane" asks a model to review using guidance files it currently reads from the pull request's own checkout. `reviewer outcomes` reports what happened to past pull requests, but it anchors history at the wrong time, reads the pull request's editable labels and lacks author type, CI at merge and rule-stage results; nothing records what the tool decided at each commit, and GitHub deletes CI results after its retention period. The design under #41 ships an advisory risk record and a docs-only merge class enforced by GitHub's settings (3.2% of 467 merges in a pilot), and plans `merge-gate`, a pinned required workflow that passes a pull request in a deny-by-default class so GitHub's auto-merge can merge it without approval. A person reviews every team pull request today, coding agents write more than 90% of them, and a separate "review workspace" already has an in-memory source store, a model gateway that scans for credentials, and read-only code tools that the judge will reuse.

---

**CO-1**
- Severity: Blocker
- Affected scope: FeatureRange: Overview lines 61-62; The Problem lines 80-83; Goals F3 (114-119), F7 (133-137), F8 (141-144), F9 (148); Non-Goals 152-153; Part B 345-349; Part F "Holdout" 477-482; AF-8 590-591; AF-10 616-622; AF-23 721-726. DetailedRange: FW-3 934-941; Verification Plan 1185-1187.
- Problem: I could not paraphrase how a class becomes certified and goes live. The document's stated purpose (lines 19-20) is to say "what must be shown before [learned parts] get any" authority, and F7 (version 1) depends on certification, but the pieces do not connect:
  - "Target" is never defined. From line 82 and "about 3 divided by the target when none fail" (347) I infer a maximum miss rate, but the document never says that, or what counts as a miss.
  - "Holdout" is never defined. I infer a random share of qualifying pull requests sent to human review, but the scan "draws holdout membership once per pull request" (374) for every open pull request, and the holdout runs in shadow (CUJ 1) when every pull request goes to a person anyway. What the holdout does before a class is live is not said.
  - The order of events conflicts. Line 1187 says a class's holdout reaches its case count "before it goes live". F7 says "the holdout runs for each live class". "Certified" (lines 35, 135, CUJ 2) is never defined, and nothing says who declares a class certified or where that is recorded.
  - The certifying labels are not explained. For "blinded review verdicts", the document does not say which verdict counts as a failure. "Post-merge audit" (who audits, when, against what) is never described, though D7 makes it one of only two labels that may certify.
  - The failure rule is unclear. Line 347 says "when none fail" and line 1187 says "no severe failure", but no severity scale is defined. "Stop rule" (348, 940) is never defined.
  - The evidence for learned stages conflicts. Line 61 says they get authority after "the holdout shows they meet the class's target". Line 152 and AF-10 say the classifier earns no credit toward a target, and F8 requires the class to meet its target without it, yet F8's check is "case count reached with the veto in place" and AF-8 rejects an option because its "yield would be too low to certify a class".
  - Line 1186 requires the "target sheet's agreement ... thresholds" before FW-9, but neither Part B nor FW-3 lists an agreement threshold among the sheet's numbers.
- Recommendation: Add a short "How a class is certified" subsection before Part F. It should define target (a rate of what, measured how), case, failure and severe failure, and holdout (who is drawn, when, and what happens to them in shadow and when live). It should describe each certifying label, including the post-merge audit procedure, the stop rule, who declares a class certified and where that is recorded, and the steps for a rule class, a class with the judge veto and a scored class. Add the judge's agreement threshold to the target-sheet field lists in Part B and FW-3.

**CO-2**
- Severity: Major
- Affected scope: Overview 41-44; The Problem 66-72; F9 145-148; Non-Goals 152-153; Part F 455-457; CUJ 2 216-224; AF-1 533-534.
- Problem: The document does not explain how it moves coverage from 3.2% toward the requested half.
  - Learned stages "can [not] make a pull request eligible on its own" (44). The classifier only narrows a class that already meets its target (141-142). The score "acts only inside a declared class" (153).
  - Yet F9's title says "The score widens what rules allow" (145), and line 42-43 says the score "ranks the ordinary changes no rule names". These hold together only if a scored class may declare a wider allowlist than a rule class could be certified with, and the document never says so.
  - CUJ 2 certifies "tests-only in `pkg/`" as a pure rule class with no judge, yet lines 71-72 say #41 ruled out test-only because a rule cannot tell from paths whether a change alters behaviour. Line 456-457 lets ruled-out classes "return only by name, with a reason and a target" but does not say what now answers the original objection (presumably holdout evidence).
- Recommendation: Add one paragraph saying what each version is expected to add to coverage and by what mechanism. State whether a scored class may have a wider allowlist than a rule class and how such a class is certified. Reword F9 or lines 42-43 so they agree. Say in Part F or CUJ 2 why a previously ruled-out class can return.

**CO-3**
- Severity: Major
- Affected scope: `reviewer` throughout (first at line 14); "model lane" (53, 103, 321-332); guidance files, prompt files and prompt overrides (104, 323-326); "review job and risk job" (283); "risk record", "risk comment", `risk/` labels, the hidden list `<!-- rv:risk-labels -->` (14, 112, 121, 210, 338); `risk/history` and the 180-day rule (919); "review workspace", "workspace assistant", "source store", "gateway" (420-425, 513, 673-677, 827, 975-991); "this repository" vs "team repository" (173, 189-190, 768, 1049).
- Problem: The document assumes the reader knows the tool. It never says what `reviewer` is, what the review job does compared with the model lane, what guidance and prompt files are, what a risk record contains and who produces it, or what the review workspace is (who uses it, and why its gateway and tools suit the judge). It also never says how the tool is deployed: workflows are installed into team repositories by `reviewer init` templates, while "this repository" means the tool's own. That makes QF3's "bound to this repository" (189-190) ambiguous. F1, Part A, Part E and FW-5 cannot be followed without this background.
- Recommendation: Add a "Background: the current system" subsection after the Overview, 5 to 10 lines with links. It should cover `reviewer` and where it runs; its jobs; the model lane and its guidance and prompt files; the risk record (labels, comment, hidden list, `risk/history`); and the review workspace with its source store, gateway and tools. Use "the tool's repository" and "a team repository" consistently.

**CO-4**
- Severity: Major
- Affected scope: lines 12-15, 99, 133-137, 173, 184-185, 453, 460-461, 629-631, 773-781; DetailedRange 818, 830, 850, 977, 1092-1124, 1182; ADR table 510.
- Problem: The document leans on the design under #41 without summarising it. It uses these terms and references with no explanation:
  - "pinned required check/workflow" (pinned to what, and why it matters)
  - "deny-by-default merge class", "human path", "kill switch", "compiled never-qualify list"
  - the gate's "import allowlist" and its "60-second budget" ("about six calls")
  - "native approval rule" and "the gate's own rollout order"
  - G1-G12 and Q4; G7's "sandbox test" and "forgery cases", which F7's check and the Verification Plan depend on
  - Alt-1 and Alt-2, "Part 4", PR-55 to PR-66, PR-57a, PR-60, PR-62/63/64, and `risk-gated-merge.md:902`

  Most important, the document never says how a pull request with no approval becomes mergeable. Only the rollback sentence (780-781) implies that the native required-approval rule is removed and the gate's "human path" replaces it. Line 460-461 implies native code-owner review must also be turned off. CUJ 2 ends with "GitHub's auto-merge merges it", but nothing says who enables auto-merge on a bot's pull request when no command in this design merges (173).
- Recommendation: Add a "What the design under #41 provides" section. It should cover `merge-gate`'s role (replacing the native approval rule, the human path, what "pinned" means), the never-qualify list, the kill switch, the import allowlist and budget, what G7 tests, what PR-60 to PR-66 create, and who turns on auto-merge.

**CO-5**
- Severity: Major
- Affected scope: D1-D8 and "response N" (163, 303, 461, 517-520, 534, 541, 565, 621, 647, 653, 687, 694, 706, 714, 718, 726; DetailedRange 1106, 1129); "as amended while drafting" (163, 647); "the three choices made while drafting" (520); Changes to recorded decisions 506-513; ADR citations (169, 425, 511-513, 740, 747, 756, 764, 768, 1025); Additional Resources 797.
- Problem: Decisions are cited by number, but what they decided is not given.
  - D6 carries weight: ADR-0045 permits a model on the merge path "only as D6 states", and FW-38 has ADR-0045 "record D6's wording", but D6's wording appears nowhere.
  - "As amended while drafting" says D3 and D5 changed but not from what.
  - "Response N" is never explained, and the three drafting choices are not listed.
  - The ADR table amends ADR-0016, ADR-0024 and ADR-0039 without saying what they say now.
  - ADRs 0004, 0008, 0009, 0010, 0016, 0018, 0024, 0029 and 0039 have no title or link.
  - Additional Resources lists 0012, 0033 and 0040, which the text never cites, and omits 0004, 0008 and 0010, which it does cite.
- Recommendation: Add a table of D1 to D8 with a one-line statement each, quoting D6 word for word. Say what each amendment changed, list the three drafting choices, and explain that "response N" means the requester's answer N (if that is what it means). Give every cited ADR its title and a link, with one line on what ADR-0016, 0024 and 0039 say today. Make the Additional Resources list match the citations.

**CO-6**
- Severity: Major
- Affected scope: Overview line 46; F5 124; Non-Goals 157-159; diagram 297-300; stage table 311-319; Part E 434; Part F "Holdout" 477-482; funnel table 31-39; DetailedRange 1033, 1105.
- Problem: The document describes what the gate reads three different ways.
  - Line 46 says the gate never reads the recorder, but the gate reads the record job's artifact (stage 4) and, per line 1105, a holdout artifact produced by the scan. The real rule (157-158) is that the gate never reads the store and does read the trusted jobs' artifacts, so the overview misstates the trust boundary.
  - The FeatureRange never says how the gate learns holdout membership for a version-1 rule class, which has no stage 4. The diagram lists only "the judge artifact (stage 4)", the stage table has no holdout row, and Part F's "Holdout" bullet is silent. `holdout-<number>` first appears in the DetailedRange (1033).
  - The judge artifact also carries holdout membership (434). The document does not say which source the gate trusts when both exist, or what a missing holdout artifact means.
  - The holdout blocks a merge but is not a row in the funnel table.
- Recommendation: Reword line 46 to say that the gate never reads the store and reads only the trusted jobs' artifacts. Add the holdout artifact to the diagram, the stage table (or the funnel table) and Part F. Say which holdout source wins and what a missing artifact means.

**CO-7**
- Severity: Major
- Affected scope: Part D 368-380, 382-392, 410; Part E 418-434; Part F stage 4 469-471; QF3 186-192; Non-Goals 172; Non-Functional Requirements 757-762, 766-767; DetailedRange 1001-1006, 1014, 1027-1037, 1045-1049, 1083-1086.
- Problem: The workflow files, job identities and store access are inconsistent.
  - Line 368 says "Four workflows", then names five jobs (scan, judge, record, trip, reveal). FW-26 and FW-31 put all five in one template, `flywheel.yml.tmpl`. Part F and QF3 speak of "the record workflow" and "the judge workflow", and the Terraform condition admits "the trusted workflow files". Stage 4 identifies the record run by workflow file and the store binding uses workflow files, so this matters. If judge and record share a file, a binding by file also admits the judge job, which must not hold the store identity.
  - Line 373 says scan stores each head's inputs and holdout draws. Line 410 says the record job stores inputs. Only the record job is said to hold the store identity (430, 759), and scan's listed permissions (371) include none.
  - Scan reads earlier holdout draws and record reads earlier verdicts (389-391, 1033), but the only workflow identity has "object-create access only", and read access goes to "named maintainers" (1004-1006, 766-767). The document does not say which identity the jobs use to download.
  - Line 172 says each organisation keeps one store, and object paths carry a repository ID (1014), but the identity admits "only the named repository" (1003-1004).
- Recommendation: List the workflow files and, for each job, its token permissions, whether it holds the store identity, and with what access (create, read). Fix "Four workflows", reconcile lines 373 and 410, and say how the jobs read the store and whether there is one store per organisation or per repository.

**CO-8**
- Severity: Major
- Affected scope: Stage 6: funnel table 38, CUJ 2 222-223, stage table 318, Part F 475-476, FW-37 1124. Stage 7 resumption: CUJ 5 250-251, CUJ 6 260-262, Part F 465-467, AF-21 707-708.
- Problem: The document does not say how a person acts on stages 6 and 7.
  - The hold is something "anyone can use to stop", and the gate passes it "if nobody objected", but the document never says who may object or by what action (a comment, label, review or command). If the objection is a review, stage 2 already covers it.
  - The hold passes through a scheduled re-run of the required gate, which QF3 has not confirmed and FW-37 makes conditional. Nothing says what happens if the re-run is not possible.
  - CUJ 6 pauses a class "until attribution is recorded", without saying how a person records attribution. CUJ 5 and Part F say a class resumes "only through a reviewed change to the policy file". The two exits conflict.
- Recommendation: Specify the objection action, who may use it, and how the gate reads it (add it to the stage table's "From" column). Give the fallback if a scheduled job cannot re-run the gate. Say how attribution is recorded and whether a policy change is still required after it.

**CO-9**
- Severity: Major
- Affected scope: funnel table 33; F7 136; Non-Goals 160; CUJ 2 218-219; CUJ 3 226-234; Part F stage 1 462-463; DetailedRange 940, 1097-1098, 1149.
- Problem: Stage 1 terms are undefined.
  - "Tier" (CUJ 3, the `tier` field in `agents.yaml`, "the source's tier" as a score feature) is never defined: which tiers exist and what each permits.
  - "Clean measured record" for a bot: the document does not say what is measured (reverts? incidents? over which pull requests?) or by what. "A record report from the store" (463) is produced by no FW step.
  - CUJ 3 says "the agent's note can only make the threshold stricter", but there is no threshold in a version-1 rule-only gate. The document does not say how the gate detects the note in a description the author controls.
  - CUJ 2 does not say whether the bot's accountable person must own `pkg/`, as line 33 implies.
- Recommendation: Add a tier table under Part F stage 1. Define how a bot record is computed and which command produces the onboarding report. Rewrite the end of CUJ 3 to name the threshold and how the note is detected. State the ownership requirement in CUJ 2.

**CO-10**
- Severity: Major
- Affected scope: "What each person sees" 504; AF-22 718-719; DetailedRange 1013 ("exposures"), 1037.
- Problem: "Someone revealing early" gets the record "through a command that writes an exposure row", and the pull request "leaves the blinded set". "Blinded set" and "exposure row" are undefined. The document does not name the command or say who may run it, or whether exposure also removes the pull request from the holdout and certification evidence. No FW step creates the command: FW-24's `reveal` posts only at merge or close. Blinding underpins one of the two certifying labels (CO-1), and this is the only way out of it.
- Recommendation: Name the command and who may run it, define the blinded set and the effect of exposure on certifying labels, and add the command to the implementation plan.

**CO-11**
- Severity: Major
- Affected scope: "candidates" (130, 374, 1034); `clean` (431, 1063); "first decisive human review" (131, 448); "decision-time inputs" / "head inputs" (126, 373, 1012); "after the head stops changing" (316, 774); "no reach" (315, 1149); "risk map" (1148).
- Problem: These terms are used without definition.
  - "Candidate" decides which pull requests the judge sees, and so what the shadow report measures.
  - `clean` is part of the verdict schema the record job enforces, but its meaning and how it differs from a pass are never given.
  - "Decisive" review is the comparison basis for F6.
  - The decision-time inputs are what gets sealed and later posted publicly, but they are never listed.
  - "Stops changing" implies a quiet period that is never given.
  - "Reach" and "risk map" presumably come from the risk job or #41.
- Recommendation: Define each term where it first appears.

**CO-12**
- Severity: Nit
- Affected scope: lines 26, 36, 129, 208, 316, 414.
- Problem: "Change classifier" and "judge" name the same stage but the document never says so. The funnel table uses one name and the stage table and Parts E and F use the other.
- Recommendation: Write "the change classifier (the judge)" at first use and use one name afterwards.

**CO-13**
- Severity: Nit
- Affected scope: "label tier" (490); "weak label" (260); "inventory L10" (808); "hotfixed" and "changed after review" (910); "incidents" as a stage-2 exclusion (34) vs stage 7; day-one shadow ranking (155-156, 373); QF1 (181-183).
- Problem: Smaller gaps.
  - Label tiers and weak labels are undefined.
  - "L10" points into an inventory the reader does not have.
  - The document does not say how hotfixes and post-review changes are detected.
  - It does not say what an incident excludes at stage 2, as opposed to the stage-7 pause.
  - The day-one ranking is stored, but its purpose is never stated.
  - QF1 does not explain why a CODEOWNERS team that includes the author matters for stage 1 and for native code-owner review.
- Recommendation: Add a sentence for each.

**CO-14**
- Severity: Nit
- Affected scope: Part A 328 vs FW-1 858-859; stage table 315 vs FW-40 1147-1148; CUJ 7 267-268, Part G 488-491, Non-Goals 168 vs FW-10 items 42-43 (1157-1169); DetailedRange 1064 vs Non-Functional Requirements 782-784; ADR table 506-513 vs 1171; stage table 314 and line 14 vs 917-918.
- Problem: The FeatureRange and DetailedRange disagree in several places.
  - Part A reads guidance "through the contents API". FW-1 uses `git show <base>:<path>` through the local git helper and adds a "base not available" case.
  - Stage 3 uses "base-branch facts only". FW-40 also uses "the change's file list".
  - CUJ 7, Part G and the Non-Goals say the refit command opens the pull request. FW-10 splits fitting into a Python tool, and `reviewer refit report` writes the body "of a pull request a person opens".
  - The `.review/judge/` directory is missing from the Compatibility list, which names only `.review/judge.yaml`.
  - ADR-0049 is missing from the ADR table.
  - Stage 2 treats the risk-incomplete marker as not eligible, but the stage table's stage-2 inputs do not include the risk record, and line 14 calls the risk record advisory.
- Recommendation: Make each pair agree, and state whether the gate reads the risk record at all.

**CO-15**
- Severity: Nit
- Affected scope: DetailedRange 817, 820-832, 848-849, items 27 (1051), 32 (1088), 44 (1171).
- Problem: Line 817 says FW-1, FW-2 and FW-4 run in parallel after FW-0. The table gives FW-1 and FW-2 no dependency and leaves out FW-5, which also has none. FW-0's Goal column lists QF1, QF2, QF3 and QF5, but its changes also test QF7 and the bucket lock. Items 27, 32 and 44 have no Type/Scope or Proposed Changes.
- Recommendation: Make the text match the table, complete FW-0's Goal column, and fill in the three items.

**CO-16**
- Severity: Nit
- Affected scope: Open Questions 181-202; lines 56, 122, 193, 361.
- Problem: QF4 and QF8 are missing from the numbering with no note. QF7 does not say what it holds up, though line 178 says each question does. "Both kinds of deploy" (56) appears before the kinds are defined (122). "Manual deploys", "manual releases" and "batched releases" are used without saying whether they are the same kind.
- Recommendation: Note the dropped questions, add what QF7 holds up, and use one pair of names for the two kinds of deploy.

**CO-17**
- Severity: Nit
- Affected scope: DetailedRange 975 vs 1027; "record" throughout.
- Problem: `internal/scan`, the credential scanner moved out of the workspace, shares its name with the scan job and `cmd/reviewer/scan.go`. "Record" means a job, a store row, the risk record and a bot's track record.
- Recommendation: Rename the package or the job, and qualify each meaning of "record".

**CO-18**
- Severity: Nit
- Affected scope: headings at 789 and 799; claim at 81.
- Problem: "Additional Resources" and "Future Improvements" are level-3 headings, so they sit under Non-Functional Requirements. The statement that labels from tracing fixes back to earlier changes "are about half wrong in published checks" has no source.
- Recommendation: Make both headings level 2 and cite the source for the claim.
