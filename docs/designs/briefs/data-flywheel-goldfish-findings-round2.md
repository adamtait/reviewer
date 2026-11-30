<!-- SPDX-License-Identifier: MIT -->
# Data flywheel: reviewer findings, round 2

* **Author:** adamtait
* **Date:** 2026-11-29
* **Status:** Raw findings from the round 2 brainstorm, grouped by lens. Input to
  [`data-flywheel-concepts_brief.md`](data-flywheel-concepts_brief.md). Round 1's findings are in
  [`data-flywheel-goldfish-findings-round1.md`](data-flywheel-goldfish-findings-round1.md).
* **Read against:** `risk-merge/10-baseline` (pull request #41).

## Reviewer Status

| Reviewer | Role | Status | Blocker | Major | Nit | Total |
| --- | --- | --- | --- | --- | --- | --- |
| `egm-design` | Skeptical Architect Brainstormer | completed | 5 | 13 | 2 | 20 |
| `egm-codebase-details` | Codebase Accuracy Brainstormer | completed | 2 | 14 | 2 | 18 |
| `egm-zoom-out` | Simplicity and Scope Brainstormer | completed | 3 | 14 | 4 | 21 |
| `egm-comprehension` | Naive Reader Brainstormer | completed | 4 | 17 | 1 | 22 |
| `egm-implementation-readiness` | Implementation Readiness Brainstormer | completed | 4 | 13 | 1 | 18 |
| `egm-structural` | Structural Integrity Brainstormer | completed | 4 | 16 | 1 | 21 |
| `egm-inventive-catalyst` | Inventive Catalyst Brainstormer | completed | 4 | 14 | 2 | 20 |
| **All** | | 7 of 7 completed | **26** | **101** | **13** | **140** |

Every reviewer returned a full report on the first attempt. None was retried.

## How to read this file

* Findings are listed by lens, in the order and with the severity each reviewer gave. They are
  deduplicated only within a lens. The same point raised by two lenses appears twice; the brief
  merges them. Each entry is a condensed form of the reviewer's text.
* IDs use the same prefixes as round 1 (DES, CB, ZO, CO, IR, ST, IC). In this file and in the
  round-2 brief, a bare ID such as DES-1 means the round-2 finding. A round-1 finding is always
  written with the prefix "round-1", for example "round-1 DES-1". Round-1 blockers keep their IDs
  B1 to B6.
* "Round" says whether a finding is new in round 2 or a round-1 finding that round 2 left
  unresolved.
* Paths are relative to the repository root. Short names: `hypothesis` is
  `docs/designs/briefs/data-flywheel-hypothesis.md`, `lessons` is
  `docs/designs/briefs/data-flywheel-radar-lessons.md`, `inventory` is
  `docs/designs/briefs/data-flywheel-inventory.md`, `brief1` is
  `docs/designs/briefs/data-flywheel-concepts_brief-round1.md`, `design` is
  `docs/designs/risk-gated-merge.md`, and `baseline` is
  `docs/designs/trials/risk-gated-merge-baseline.md`. Paths that start `greenlight/` are in the
  read-only copy of the GreenLight source that the lessons file cites; reviewers treated it as
  untrusted text.
* "Unverified" marks GitHub or cloud behaviour that no reviewer checked. Cost and yield figures
  are reviewers' estimates from stated assumptions, not measurements.
* The synthesizer re-read these citations and found them as stated: `internal/laneb/gather.go:39-47`
  (guidance files read from the configured root), `internal/laneb/review.go:43-51` (prompt overrides
  ignored only when the change edits them) and `:95-105` (a provider failure becomes "found
  nothing"), `internal/model/clisub.go:91` (CLI providers start with no working directory set),
  `internal/scipfetch/scipfetch.go:51-56` (a run is trusted by its head SHA, event and workflow
  path), `internal/ghclient/stream.go:122-138` (`Compare` returns only the merge base) and
  `:141-155` (`WorkflowRun` has no branch field), `internal/codeowners/codeowners.go:183-191`
  (owners returned as written), `cmd/reviewer/outcomes.go:382-395` (a review is human unless the
  account type is `Bot` or it is the author's), `cmd/reviewer/riskcmd.go:296-319` (the history cap
  does not hold the label; the window starts from the run's clock), `design:600` and `:902`,
  `design:638-645` (the human path's carry-over rule), `design:689`, `baseline:140-144` and
  `:166-168`, `greenlight/sql/005_alter_greenlight_pr_state_add_shadow.sql:40` (`shadow` defaults
  to false), `greenlight/src/greenlight/merge_authz.py:5` (team expansion needs organisation
  members read access) and `greenlight/TRUSTED_AUTHORS.md:112` (rule paths do not bound
  eligibility).

---

## egm-design (Skeptical Architect Brainstormer)

Read in full: both briefs, the lessons file, the inventory, the design, the baseline, the 13 ADRs,
`internal/risk/signals.go`, `riskmap.go`, `riskcmd.go`, `laneb/gather.go`, `laneb/categories.go`,
`codeowners.go`, `fingerprint.go`, `review.yml.tmpl`. Read in part or searched: `outcomes.go`,
`metrics.go`, `laneb/review.go`, `reporters/risk.go`, `ghclient/write.go`, `config/load.go`,
`scipfetch.go`, `laneb/assemble.go`, `deploy/gcp/*`, the GreenLight README and trusted-authors note.

### DES-1. A stage-4 pass counts towards the safety claim, and a prompt injection removes it without trace (Blocker)

* **Dimension:** trust boundary; the proposed amendment.
* **Round:** New in round 2.
* **Challenge:** the gate is conjunctive, so a stage-4 pass is a required input and the certified
  miss rate is the chain's. If stage 3's threshold is set or widened on evidence that includes
  stage 4's filtering, an injected change is protected by stage 3 alone, and an injected pass looks
  like an honest one. Removing agent instruction files (hypothesis:341-343) leaves text addressed to
  the reviewer in comments, strings, test names, file names and added Markdown. The existing lane's
  defence is a sentence in the prompt (`internal/laneb/assemble.go:92-94`), which ADR-0022's own
  reasoning calls a request, not a rule. The schema check (hypothesis:338-340) checks form, not
  truth. With more than 90% of pull requests written by agents that read issues and web pages,
  injected text reaching a diff is the expected case. GreenLight keeps a person issuing every merge
  (lessons:83); round 2 removes that act.
* **Next step:** accept the amendment only with three clauses. No credit: each class's target is
  met by stages 1-3 and 5-7 alone on held-out data, and stage 4 only narrows (round-1 L-C). Rules
  check completeness: the verdict lists every changed file and hunk from `compare(base...head)`
  with a category, and the recording job rejects a verdict whose coverage differs (the move
  ADR-0023 makes for disproofs). A canary set of seeded risky changes and injection strings is
  replayed on every policy, prompt or model change and weekly; one canary pass suspends stage 4.
  Suggested wording: "A model on the merge path may only reject. Its pass earns no credit toward any
  target. Rules check its output for completeness. It runs outside the pull request and holds no
  write credential. Its failure, absence or incomplete coverage means not eligible."

### DES-2. A verdict that varies between runs, recorded per head commit, can be re-rolled by pushing (Blocker)

* **Dimension:** gaming; data integrity.
* **Round:** New in round 2.
* **Challenge:** the job judges each unjudged head (hypothesis:334-336), the gate reads "this head"
  (:350-351), and verdicts vary (:448). A borderline change that passes with probability p per run
  passes after k pushes with probability 1-(1-p)^k; an empty commit makes a new head, and agents
  push until something merges by habit. A retried, timed-out run is another roll unless every
  attempt is kept (GreenLight's land gate reads the row with the highest run number,
  `greenlight/README.md:685-690`). A holdout drawn per head, or from anything the author can change,
  is re-rolled the same way.
* **Next step:** key verdicts to the change, not the commit: a patch identity of
  `compare(merge-base...head)` plus policy commit, model snapshot and prompt hash. Any reject on any
  patch removes the pull request from the funnel for good. A live pass needs k of k runs (for
  example 3 of 3); every attempt, including errors, is a row. Draw the holdout once per pull
  request, at its first eligible evaluation, from a secret-keyed value the recording job stores.

### DES-3. Stage 1's ownership rule depends on untested GitHub behaviour and team data a workflow token may not read (Blocker)

* **Dimension:** account-based eligibility; authority.
* **Round:** New in round 2; rests on the untested half of the design's Q1.
* **Challenge:** (a) When the author is the only code owner, GitHub requests no review
  (`baseline:140-144`); a team that includes the author is untested (`:166-168`), and stage 1
  selects exactly those pull requests. If GitHub skips owner review there, owners' agents already
  merge unreviewed through native settings (ADR-0040's lint checks that owners are teams, not that a
  team has a second member). If it does not, the funnel cannot merge them unless native code-owner
  review is off. (b) Turning it off weakens the human path, which checks only write permission, not
  a bot, not the author (`design:638-645`), not ownership, against G8 (`design:152-155`). (c)
  `internal/codeowners` resolves no teams (`codeowners.go:183-191`); a token's team read is
  unverified; GreenLight records that "a single team whose members cannot be read fails every
  verdict" (`greenlight/TRUSTED_AUTHORS.md:166-168`). (d) GreenLight does not enforce the per-path
  rule at all (`TRUSTED_AUTHORS.md:112-115`; lessons:109-110).
* **Next step:** before any build, run the Q1 team case (a team of one, and a team of two that
  includes the author) and test a workflow token's team read. If the read fails, keep a reviewed
  snapshot in the base-commit policy file of each owning team's accountable logins; removal is a
  policy pull request and part of offboarding. Make the gate's human path owner-aware from that
  snapshot before native code-owner review is removed. The lint requires each owning team to have
  at least two human members other than the author.

### DES-4. Registered agent accounts, and agents using people's accounts, count as human reviewers (Major)

* **Dimension:** label validity; authority.
* **Round:** Round-1 unresolved (OD17, round-1 CB-5, round-1 IR-15), with a new path.
* **Challenge:** round 2 encourages separate bot accounts (hypothesis:375-376); machine-user
  accounts are of type `User` (unverified). `outcomes` excludes only `Type == "Bot"`
  (`cmd/reviewer/outcomes.go:388`) and the gate's human path accepts any non-bot
  (`design:638-645`), so two agent accounts can approve each other through the human path, outside
  the funnel. Holdout and side-by-side labels (hypothesis:453-460) can be an engineer's agent's
  review submitted under the engineer's account.
* **Next step:** the agent register is also a deny list: a registered agent account never
  satisfies the human path and is never a human label. Call reviews from person accounts
  "person-account labels" and check a sample by asking the named reviewer.

### DES-5. The store is now on the merge path, and "only one writer" rests on untested identity bindings (Blocker for authority; shadow is not blocked)

* **Dimension:** authority without an App; single points of failure.
* **Round:** New in round 2; reverses round 1's "the merge decision never reads the store"
  (contradiction I, brief1:541) and round-1 DES-1's next step.
* **Challenge:** Writing: no workload identity exists (`deploy/gcp/main.tf`); the claims that bind
  the write credential to the recording workflow, the default branch and the event are unverified;
  if the recorder is callable (`workflow_call`), a pull request's workflow might call it
  (unverified); `id-token: write` is granted per job and nothing checks that the model job lacks it;
  people with project roles can write rows and, in a team of ten, author the pull requests judged.
  Reading: the gate needs a read identity and a cloud client, which widens the import allowlist
  (`design:599-601`), adds a token exchange and network call inside the 60-second budget
  (`design:915-916`), and touches ADR-0004 and ADR-0028; the read identity is also a blinding
  boundary. Availability: the store and federation become a dependency of every funnel merge. The
  GreenLight analogy is weaker than stated: its merge path holds no ledger credential and reads
  through a read-only route (`greenlight/README.md:685-690`), it approves as an App, and a person
  merges. What remains of Q7: G11 records are still a job summary and sticky comment any workflow
  can imitate (`design:681-687`); the status is posted under the shared identity; G7 is untested;
  Q4's review-event question (`design:278-279`) is assumed.
* **Next step:** keep the store off the merge path. The recorder writes its result as a workflow
  artifact; the gate finds it by the run's own fields (workflow path, event `schedule` or
  `workflow_dispatch`, head branch equal to the default branch, head SHA on its history), as
  `scipfetch.Classify` already trusts the index (`internal/scipfetch/scipfetch.go:51-56`) and the
  design's audit finds gate runs (`design:683-687`). The collector copies artifacts into the store.
  If the store stays on the path: write the binding; test in a sandbox that a pull request's
  workflow, a dispatch on another branch and a `workflow_call` from a pull request all fail to get
  the write token; make writes create-only under a per-repository prefix with a retention lock;
  audit daily that every row matches a recording run; give each repository its own read identity.

### DES-6. Scores are hidden from reviewers but not from authors, and the funnel's actions reveal eligibility (Major)

* **Dimension:** hidden scores and labels.
* **Round:** Round-1 B2 partly resolved; the gaps are new.
* **Challenge:** the table and thresholds sit in the policy file (hypothesis:327-330, :437-438)
  and the features are base-branch facts, so an author computes stage 3 before opening the pull
  request. A delay "anyone can use to stop" (:317) must be announced, against "Eligible pull
  requests show nothing" (:497-498); the gate's `success` status and basis (`design:612-622`),
  auto-merge and the merge also reveal it. A waiting pull request is either ineligible or held out,
  and a team of ten can often tell which. Reveal at first review is an oracle: any person-account
  review reveals, including a one-line `COMMENTED` review an agent submits, and the pull request
  stays in the funnel because stage 2 excludes only changes requested or an approval (:313). The
  input hash does not stop re-rolling, and anyone who reads the store sees scores early.
* **Next step:** blind only stage 4's verdict and the holdout draw; assume authors know stage 3 and
  design against gaming it (DES-10). Reveal at merge or close. Record the first review's state as
  the label; any person-account review removes the pull request from the funnel for good. Measure
  the bias instead of relying on blinding: compare changed-after-review rates on held-out pull
  requests with ineligible ones just below the threshold, and record per reviewer what they could
  see.

### DES-7. Up-to-date branches, withdrawal on every push and per-head verdicts stall busy repositories (Major)

* **Dimension:** scalability; architecture.
* **Round:** New in round 2.
* **Challenge:** stage 5 requires an up-to-date branch bound to one base (hypothesis:316;
  `design:664-679`), stage 6 withdraws on a new push (:317), and stage 4 runs per head. At 100 pull
  requests a week (about 2 merges an hour in the working day), each merge forces every open eligible
  pull request to update, which restarts the delay and calls the model again. Any delay longer than
  the gap between merges never completes (RADAR's diagram shows 24 hours, lessons:34). The gate is
  event-driven ("a doorbell", `design:630-632`); nothing re-evaluates when a delay ends unless a
  scheduled job re-runs the required workflow (unverified).
* **Next step:** carry stage results and the delay across updates that only merge the base, as
  the human path carries approvals (`design:641-645`), when the patch identity is the same and no
  touched file changed on the base. Start the delay at the first pass for a patch identity.
  Re-evaluate on a schedule from the recording workflow and test that it can re-trigger the gate.

### DES-8. One record, keyed three different ways, with two evaluators (Major)

* **Dimension:** state model; G9 binding.
* **Round:** Round-1 unresolved (B5; round-1 ST-2, round-1 IR-5), made sharper.
* **Challenge:** results are written per head (hypothesis:346-351) but a pass binds head, base and
  policy (:316), and stage 4 also depends on model snapshot, prompt and category table. GreenLight
  keys on the head alone and lists as accepted risks that no base commit is bound and that
  retargeting a stacked pull request can land more than was reviewed
  (`greenlight/TRUSTED_AUTHORS.md:131-160`). Stage 3 has two evaluators: sealed at push (:485-487)
  and evaluated by the gate (:329-330); they differ because history, the source record and the base
  move, and `risk/history` uses the wall clock (`cmd/reviewer/riskcmd.go:319`). "At push time"
  conflicts with a scheduled scan (:334-335).
* **Next step:** one evaluator: the gate computes stage 3 at evaluation time from the table and
  base-branch facts; the sealed copy exists only for labels. Key stage-4 rows by repository ID,
  pull request, patch identity, merge-base SHA, head SHA, policy commit, model snapshot and prompt
  hash. Store stage-1 inputs with an as-of date. Anchor the history window at the merge-base commit
  time (round-1 DES-4).

### DES-9. Percentile thresholds per source move without review and reward riskier sources (Major)

* **Dimension:** rules versus learning; governance.
* **Round:** New in round 2; round 1 noted a percentile gives no miss-rate bound (brief1:729).
* **Challenge:** with percentiles per repository and source (hypothesis:437-438) the absolute
  cut-off moves whenever recent pull requests move, with no pull request, against :302, :451 and
  G9. A source whose recent work is riskier gets a looser cut-off; one that floods trivial pull
  requests tightens its own. At 5 a week per repository and source a 5th percentile is undefined for
  months, and a percentile admits its share even where nothing is safe.
* **Next step:** an absolute cut-off per class in the policy file, chosen offline from held-out
  data and reported as the percentile it matched; moving it is a threshold pull request. Below a
  minimum count per repository and source the class is closed, falling back to the organisation
  pool, then rules only.

### DES-10. Authors can still shape stage 3, and the readable table tells them how (Major)

* **Dimension:** features the author controls.
* **Round:** Round-1 unresolved (B3 history cap; round-1 DES-3, IC-16, L-K).
* **Challenge:** (a) history is read for the 20 most-changed files, ranked by the pull request's
  own counts, and the cap does not hold the label (`cmd/reviewer/riskcmd.go:296-316`); padding 20
  larger edits hides a reverted file under `risk/wide`'s 40 files (`internal/risk/signals.go:15-23`),
  and the author can check the trade-off against the table. (b) A risky change split five ways
  passes five times. (c) `monotonize` is applied after fitting (lessons:135-141); whether
  interaction terms with an author feature can still lower the sum is unverified. (d) RADAR caps each
  source's daily volume (lessons:30); round 2 has no cap.
* **Next step:** when files go unread, hold `risk/history` and mark the feature incomplete, which
  means not eligible. No interaction terms with author features, and a property test over a grid
  that moving an author feature the "good" way never lowers the score. Per-source and per-path
  budgets of unreviewed merges per day and week. Score size and paths over all unreviewed merges on
  a path since its last human review.

### DES-11. Tripwires and source records read labels the source can shape, from a collector that can fall behind (Major)

* **Dimension:** trust boundary; failure modes.
* **Round:** Round-1 unresolved (round-1 IC-4, CB-5, DES-5 two revert rules, DES-18); automatic
  widening is new.
* **Challenge:** reverts are recognised by title alone (`cmd/reviewer/outcomes.go:466-492`;
  `riskcmd.go:327` is narrower). The agent that made a bad change writes the follow-up title; "Undo
  X" or "fix: X" counts as a minor fix-forward under OD1 (:519), not a tripwire. Rollback deployment
  statuses can be written by any workflow with `deployments: write` (unverified). Source records are
  recomputed nightly (:312, :449); a missed run leaves a source eligible on stale data, and
  scheduled runs may be delayed or off in quiet repositories (unverified). A pause is written
  automatically but cleared by a pull request (:318). A recompute that finds a record newly clean
  widens eligibility with no review.
* **Next step:** one content-based revert detector (a later merge that removes most of an
  unreviewed merge's lines, found by blame); title rules only choose audits. Every stage-1 and
  stage-7 input carries an as-of time; data older than a set age means not eligible. Pauses and
  their release live in the policy file; the tripwire writes a deny row the gate honours at once
  and opens the pause pull request; deny always wins. Automatic changes may only narrow.

### DES-12. Per-person track records return, against OD9 and round 1's consensus (Major)

* **Dimension:** privacy; stability of the record.
* **Round:** Round-1 unresolved (consensus 7, brief1:73-74; round-1 DES-16).
* **Challenge:** stage 1 judges "the person's record" by revert and rejection rates
  (hypothesis:312, :368-370); OD9 says "Roles and agents, not people" (:526). With keyed hashes the
  key would sit in the gate. In a team of ten the rate is a performance metric, and one account's
  history mixes the engineer's work with every agent and agent version they used.
* **Next step:** records only for registered agent accounts (RADAR's per-runbook grain). Person
  accounts qualify by the ownership rule plus tripwires per pull request and path; any rate is
  aggregated at team level. If a per-account rate stays, state it as a reversal with a data owner
  and retention.

### DES-13. The refit pull request cannot be opened as described, and its replay will mislead its reviewer (Major)

* **Dimension:** refit governance.
* **Round:** Round-1 DES-2 partly resolved; the rest is new.
* **Challenge:** the training job (hypothesis:467) needs a cross-repository write identity, which
  Alt-5 and Alt-6 avoid (`design:750-765`). A pull request opened with `GITHUB_TOKEN` probably
  starts no workflows (unverified), so CI and the gate may not run; the setting that lets workflows
  create pull requests may also let them approve (Alt-11, `design:806-811`, unverified). One model
  becomes one pull request per repository, inviting rubber stamps. "The last N weeks" overlaps the
  training window unless split by time. "Outcome so far" is an outcome after review; what matters is
  whether that review changed it. Exact replay needs stage-1 inputs as of each decision (B5).
  Nobody can judge dozens of bin tables. "Report a wrong verdict" issues are forgeable labels.
* **Next step:** each repository's scheduled workflow fetches the signed table and opens the pull
  request (test whether CI triggers; if not, a person pushes the first commit). A required,
  machine-checked acceptance test: held-out window split by time, unused for fitting, never reused;
  upper bound on the miss rate at the new cut-off at or below target; DES-10's one-way test passes;
  changed-after-review rate among newly qualifying pull requests at or below a limit. The person
  reads newly qualifying examples and failed checks, not tables. Show each label tier's source.

### DES-14. Stage 4 on every head, its scheduler and its replay are the main running cost, and none is bounded (Major)

* **Dimension:** cost and token economics.
* **Round:** Round-1 unresolved (round-1 DES-21), now with numbers.
* **Challenge (all figures assumed, to be replaced by shadow measurements):** 3 to 15 judged heads
  per pull request gives 300 to 1,500 runs a week per top repository: about 30 to 450 million
  tokens at 100,000 to 300,000 tokens a run, and 3,000 to 15,000 runner minutes at 10 minutes a run
  (GreenLight allows 37). A 5-minute scan is about 2,000 runs a week per repository, mostly idle;
  with a 1-minute billing minimum, about 40,000 minutes a week for 20 repositories. GreenLight's
  replay rule is up to 6,000 runs (0.6 to 1.8 billion tokens); scaled to this team, about 1,560.
  Shadow on every pull request (hypothesis:453) pays the live cost again. Disagreements are "a pull
  request to go read" (lessons:101-102) with no blocking rule. A retired model snapshot silently
  changes every verdict.
* **Next step:** run stage 4 last, only on heads that passed stages 1-3, 5 and the size gate,
  carried across base-only updates. Shadow a fixed random share of the rest (for example 25%) with
  its probability recorded. A `workflow_run` doorbell from CI plus a slow sweep instead of polling
  (unverified). Replay a fixed stratified set of 100 to 200 (every known-bad pull request, every
  canary, a sample near the threshold), 3 runs of the new policy, cached old results. Block a
  change if any known-bad or canary newly passes, or if split results increase. Pin the model
  snapshot. A weekly token budget per repository; when spent, stage 4 fails closed.

### DES-15. The model job is a privileged default-branch job that reads untrusted content while holding a secret (Major)

* **Dimension:** trust boundary; recorded decisions.
* **Round:** New in round 2.
* **Challenge:** a scheduled job that checks out a pull request's head while holding the model key
  is close to what ADR-0018 refuses for `pull_request_target` (`docs/adr/0018-...:57-60`). A model
  with a file-read tool can read the key unless reads are confined; this codebase already names
  `/proc/self/environ` as the attack (`internal/laneb/gather.go:71-76`). ADR-0012's secrets scan is
  not mentioned. The guard proposed for the existing lane misses its real path: `guidance:` entries
  come from the pull request's own `.review/config.yaml` (`internal/config/load.go:41`;
  `gather.go:39-47`), and only prompt overrides are ignored when touched
  (`internal/laneb/review.go:43-51`).
* **Next step:** classifier configuration, prompt and categories from the default branch only;
  reads confined to the checkout (no symlinks out, no `/proc`), no shell, no network beyond the
  provider (unverified on hosted runners); the secrets scan under ADR-0012's fail-closed rule; no
  `id-token` for the model job, checked by a lint; the existing lane ignores guidance entries the
  change adds or edits. Record this in an ADR citing ADR-0018 and ADR-0012.

### DES-16. Using the staging run as the landing delay holds up production and moves the check after the merge (Major)

* **Dimension:** deploys; scalability.
* **Round:** New in round 2.
* **Challenge:** a deploy ships every commit since the last one (hypothesis:385-386), so holding
  one commit's production deploy (:391-393) holds every later merge, reviewed or not; at about 2
  merges an hour production waits on a rolling soak. The code is already on `main` and branched
  from, so it is a deploy gate, and the deploy workflow must read who merged without review. Under
  load, per-merge staging deploys may be cancelled into batches (unverified), which worsens
  attribution at high volume. For batched releases "linked to an unreviewed merge" (:318) is
  undefined.
* **Next step:** keep the delay before the merge (DES-7) and use staging only as a label tier.
  Deploy holds belong to the team's pipeline (OD19), for example solo deploys of unreviewed merges
  (round-1 L-J). For batches: a rollback pauses every source with an unreviewed merge in the batch
  until attributed; an event without a rollback is a weak label only.

### DES-17. The public prior shapes the scores that grant, and its test cannot be decided where it is meant to help (Major)

* **Dimension:** public-data prior; cost.
* **Round:** Round-1 ZO-5 and CO-10 partly resolved (licence and outcome labels); the rest is new.
* **Challenge:** "It never grants eligibility" (hypothesis:416-417) is false once the organisation
  model "starts from and is pulled towards" it. "Beat both on low-volume repositories" (:420-421)
  tests where outcomes are fewest, with outcomes after review. The API cost, "not estimated"
  (:425-426), is roughly 33,596 pull requests at 10 to 30 calls each: 0.3 to 1 million calls, or 70
  to 200 hours at 5,000 calls an hour (unverified). Quiet repositories cannot certify a class from
  their own data anyway.
* **Next step:** drop the prior from early versions; the size-and-path rule is the day-one
  ranking. If kept: fit the gating table without it and use it for shadow only; fix the metric,
  minimum event count and margin before running; pool low-volume repositories; report the pooling
  weight in every refit.

### DES-18. The target and evidence from team repositories are still missing (Blocker)

* **Dimension:** feasibility; target.
* **Round:** Round-1 unresolved (B4, B6).
* **Challenge:** OD1 defines failure, but the target and OD15's holdout share are "set from the
  target sheet" (hypothesis:519, :531), which does not exist. PR-60 has not run on a team
  repository (`baseline:170-178`). Rough yield: about 50 pull requests a week team-wide, 20%
  eligible, 20% of those held out, gives about 2 holdout labels a week: about 30 weeks to 60 labels
  (a 5% bound if none fail) and about 150 weeks to 300 (1%). Q4 and G7 are assumed, not tested.
* **Next step:** round 1's step 0 unchanged, plus the team-read (DES-3) and identity-binding
  (DES-5) sandbox tests. Stop rule: if the holdout cannot reach the target's case count within a
  stated number of weeks, no learned stage may grant; rule classes stay, with stage 4 as a veto only.

### DES-19. Recorded decisions round 2 changes but does not list (Nit)

* **Dimension:** recorded decisions.
* **Round:** Round-1 DES-27 partly resolved.
* **Challenge:** beyond `design:902`: G2 and ADR-0039 (a posted "clean" and "among the safest X%"
  both say safe, `internal/reporters/risk.go:24-27`; the revisit clause fires,
  `docs/adr/0039-advisory-risk-record.md:85-87`); the non-goal "Merging by risk score"
  (`design:175-177`); ADR-0018 (DES-15); ADR-0009 (recorder and collector must fail loudly); the
  import allowlist (`design:599-601`) if the gate reads the store; round 1's per-person consensus;
  `ghclient.Writer`'s statement that nothing in it can approve (`internal/ghclient/write.go:13-19`)
  if an App approval returns.
* **Next step:** a table of superseded decisions, one ADR per row, numbered from 0045.

### DES-20. The kill switch can be turned on without a pull request (Nit)

* **Dimension:** authority.
* **Round:** New in round 2; inherited from the design's CUJ 8.
* **Challenge:** the kill switch is a repository variable, and setting it to `on` enables classes
  (`design:646-647`). Whoever can set repository variables, including an agent holding an admin's
  token, can turn the funnel on (who can set them is unverified).
* **Next step:** turning it off needs no pull request; turning it on needs a policy entry too. The
  gate requires both, and the variable's off state always wins.

**Round-1 blockers (design).** B1 partly resolved (two evaluators, moving percentiles, the store on
the path, Q4 and G7 assumed). B2 partly (authors compute stage 3; the landing window and status
reveal eligibility; the first-review reveal is an oracle). B3 partly (history cap, title-based
reverts feeding stages 1 and 7, splitting, guidance read from the head). B4 open (no target sheet;
holdout yield far below need). B5 open. B6 open.

**Order of work (design).** 0: target sheet, PR-60 on a team repository, the Q1 team case, Q4 and
G7 with identity bindings and a team read; stop rule. 1: extend `reviewer outcomes` (content-based
revert detector, history anchored at the merge base, recomputed labels, changed-after-review per
label and candidate class). 2: read-only release listing and incident issues. 3: collector for what
GitHub deletes, failing loudly. 4: `merge-gate` with rule stages 1, 2, 5, 7 and measured rule
classes, reading GitHub only. 5: stage 4 in shadow on a sampled share, with the existing-lane guard.
6: stage 4 as a no-credit veto inside a certified class. 7: the stage-3 table in shadow; granting
only after holdout certification.

---

## egm-codebase-details (Codebase Accuracy Brainstormer)

Read in full: the hypothesis, lessons, inventory and round-1 brief; the baseline; the 13 ADRs;
`riskcmd.go`; `internal/risk/{signals,labels,riskmap}.go`; `codeowners.go`;
`internal/laneb/{gather,assemble,review,categories}.go`; `internal/builtin/laneb.go`;
`fingerprint.go`; `reporters/risk.go`; `config/load.go`; `review.yml.tmpl`, `review.sh.tmpl`;
`action.yml`; two GreenLight files. Read in part: the design, `ghclient`, `outcomes.go`,
`metrics.go`, `owners.go`, `laneb/invalidate.go`, `config/config.go`, `model/clisub.go`, `main.tf`,
GreenLight's README and five modules.

### CB-1. Unreviewed merges of owned paths cannot coexist with native code-owner review, and removing it weakens the human path (Blocker)

* **Dimension:** authority and feasibility.
* **Round:** New in round 2.
* **Challenge:** Part 2's ruleset requires code-owner review and CODEOWNERS owns `*`
  (`design:503-515`). While that is on, GitHub blocks every owned-path pull request until another
  owner approves (`baseline:146-161`), so a funnel pass can never merge a non-docs change
  unreviewed. Turning it off makes the gate's human path "any reviewer with write permission"
  (`design:638-645`), breaking "At no step is review weaker than today" (`design:689`); the design
  defers the choice (`design:668-670`). Checking ownership needs team membership:
  `internal/codeowners` returns only the deciding rule's owner strings (`codeowners.go:172-191`), and
  `ghclient` has no team or permission read (`internal/ghclient/client.go:173-182`;
  `CollaboratorPermission` is only planned, `design:1254`). GreenLight expands teams with
  organisation members read access (`greenlight/src/greenlight/merge_authz.py:4-6`) under an App
  token; a workflow token's team read is unverified and most likely fails.
* **Next step:** decide in writing whether code-owner review stays on. If it stays, the funnel
  covers unowned paths only; if it comes off, the gate's human path must require a code-owner
  approval. For membership without an App, a reviewed `owners:` map in the base-commit policy file
  (accountable login to path patterns), later checked for drift by an App. Sandbox-test a
  `GITHUB_TOKEN` team read before stage 1 is designed further.

### CB-2. "The recording job is the only writer" is not established without an App; Q7 moves to cloud access control (Blocker)

* **Dimension:** authority and forgery.
* **Round:** Round-1 unresolved (B1's Q7 part; round-1 IR-12, CB-7).
* **Challenge:** GreenLight's scan, review and record jobs run in a different repository from the
  pull requests they judge (`greenlight/README.md:162-165,199-203`), and its gate reads the ledger
  through a hosted route with no database credential (`README.md:685-689`). Here the writer is a
  workflow in the same repository, and any same-repository pull request can add a workflow
  (`internal/installer/templates/review.yml.tmpl:14-18`); only identity-token conditions separate
  them (unverified). No workload identity exists (`deploy/gcp/main.tf:147-152`), and deployers with
  project roles could write rows (round-1 CB-7). GreenLight has two keys, an App approval and a
  ledger `LAND` (`README.md:149-152,694-695`); the no-App path has one. The gate would need a store
  read credential (`id-token` is not in its planned permissions, `design:1296-1297`) and a network
  read outside its import shape (`design:599-601`). The posted record and the `<!-- rv:gate -->`
  comment come from the same bot as every workflow (`design:681-683`; `baseline:118`).
* **Next step:** state the trust conditions: repository ID, default-branch ref, exact workflow
  file, event in {schedule, workflow_dispatch}; create-only writes keyed by (repository ID, pull
  request, head SHA, stage); no human writer role; a retention lock. Give the gate a second key: it
  recomputes the deterministic stages (1, 2, 5) from GitHub and takes only stages 3 and 4 from the
  store. A G7-style sandbox test that a workflow added by a pull request cannot write a row.

### CB-3. The gate both evaluates the table and reads the recorder's row; neither fits as written (Major)

* **Dimension:** rules versus learning; design fit.
* **Round:** Round-1 B1 partly resolved; the contradiction is new.
* **Challenge:** hypothesis:327-330 against :346-351. If the gate computes features, the
  evaluator fits in `internal/policy` but the features do not: `internal/risk` imports
  `gopkg.in/yaml.v3` and `codeowners` (`internal/risk/riskmap.go:13`, `signals.go:10-11`); reach
  needs `internal/scip`, `scipfetch`, `actions: read` and an index of up to 128 MiB
  (`cmd/reviewer/riskcmd.go:43,408-470`); history is up to 20 paginated calls
  (`riskcmd.go:30-35,299-334`); the budget is about 6 calls under 60 seconds (`design:913-916`) and
  the permissions exclude `actions: read` (`design:608`). If the recorder computes the score, the
  policy-file table is never evaluated on the merge path, and G9 depends on the row naming the right
  table hash.
* **Next step:** one sentence: the recorder stores the canonical feature vector and table hash;
  the gate checks that head, base, policy commit and table hash match, re-sums the table from the
  stored vector inside `internal/policy`, and recomputes only cheap features (paths, owner groups,
  file count, statuses) to cross-check. History and reach become raise-only vetoes outside the
  score.

### CB-4. Stage 1 binds to the author, not to who pushed, and "clean record" counts can be farmed (Major)

* **Dimension:** gaming and agents.
* **Round:** New in round 2; uses round-1 CB-6 and IC-4.
* **Challenge:** anyone with write access can push to an eligible person's branch without changing
  the author. The human path excludes reviewers who pushed (`design:639-640`); stage 1 has no
  equivalent, and `TimelineEvent` reads no actor (`internal/ghclient/client.go:338-345`). Revert
  rates rest on title regexes (`cmd/reviewer/outcomes.go:466-470,489-493`; `riskcmd.go:327`), so a
  differently titled revert leaves the record clean. "Minimum merged pull requests" can be met with
  trivial merges. The lint checks only `@org/team` syntax, not team size
  (`cmd/reviewer/owners.go:197-231`): a one-member team containing the author would merge natively
  without the funnel (untested, `baseline:167-168`).
* **Next step:** require every commit and push on the head to come from the accountable account or
  a bot registered under it, read from timeline actors. Count merges only when human-reviewed, per
  path class. Detect reverts by diff inversion. Run the team-includes-author sandbox case first.

### CB-5. The proposed instruction-file guard for the existing model lane targets the wrong mechanism (Major)

* **Dimension:** prompt injection; accuracy of a claim about this codebase.
* **Round:** New in round 2 (checks hypothesis:343-344 and lessons:191-192).
* **Challenge:** the HTTP providers load no instruction file; they send a system prompt plus
  `Assemble(in)` (`internal/laneb/review.go:84-94`). The real steering path is `guidance:`: the
  list and the file contents come from the working tree (`internal/config/load.go:26-41`,
  `internal/laneb/gather.go:39-47`), which is the pull request's on `pull_request`, and the prompt
  says guidance "wins" (`assemble.go:134-137`). Prompt overrides are refused when the change edits
  them (`review.go:43-51`); guidance is not. The `claude-code` and `codex` providers start with no
  `cmd.Dir` (`internal/model/clisub.go:91`), inheriting the checkout, where those CLIs may load
  `CLAUDE.md` and `AGENTS.md` (unverified here; GreenLight's README says so for Claude Code,
  `README.md:546-550`). GreenLight's "fail if an instruction file was loaded" check depends on that
  tool's hooks (`README.md:561-566`); nothing equivalent exists here.
* **Next step:** read guidance at the merge base through `GetContentsAt`, as `riskcmd.go:247` does
  for `risk.yaml`, or refuse guidance files the change touches (mirror `overridden`). Start CLI
  providers in an empty temporary directory. Tests for both.

### CB-6. Reusing `reviewer` inside the trusted scheduled job is unsafe as built, and the action cannot run there (Major)

* **Dimension:** reuse and privilege.
* **Round:** New in round 2.
* **Challenge:** `config.Resolve` reads `.review/config.yaml` from whatever `--root` it is given
  (`internal/config/load.go:26-41`). That file sets `github.apiBaseUrl`
  (`internal/config/config.go:104-108`), `plugins` with commands (`:25,37-47`) and `guidance`, and
  `runRisk` builds its client from it (`riskcmd.go:91-95`). A trusted job pointed at the pull
  request's checkout would send its token to a host the pull request chose and run commands it
  chose. `action.yml` takes the pull request number and base from the `pull_request` event
  (`action.yml:74,111-113,127`); both are empty under `schedule`.
* **Next step:** in the trusted job, the root is always the default-branch checkout and the head
  is checked out separately as data with `persist-credentials: false`. Add `pr` and `base` inputs to
  the action and a test that the root never equals the data directory.

### CB-7. What the input hash must cover, and why hashing the inputs does not seal the score (Major)

* **Dimension:** sealing and replay.
* **Round:** New; carries round-1 CB-2 (window from the clock).
* **Challenge:** features depend on more than the head: the file list from `pulls/{n}/files` at
  call time (`riskcmd.go:175,190`); the history window from `time.Now()` (`:102,319`); the 20-file
  cap chosen by the pull request's own counts (`:306-316`); default patterns compiled into the
  binary (`internal/risk/riskmap.go:26-32`); which CODEOWNERS location was found
  (`riskcmd.go:270-288`); which index artifact and run (`:408-470`); held labels and flags
  (`:163-172`); the source-record snapshot. Verdicts vary, so a hash of inputs does not commit to
  the output. Scores take few values and the verdict has 13 reasons
  (`greenlight/src/greenlight/constants.py:36-52`), so any hash posted early needs a secret nonce.
  GreenLight's `eval_hash` is a change-detection fingerprint, "not a secrecy mechanism"
  (`greenlight/src/greenlight/pr_hash.py:3-4`), never read back by its land gate
  (`README.md:691-693`). This repository's fingerprint is 6 hex characters
  (`internal/fingerprint/fingerprint.go:26,106`) and not reusable here.
* **Next step:** store a canonical JSON row: scheme version; head, merge-base and policy SHAs;
  table hash; binary version; the time used as "now"; file list with statuses; CODEOWNERS location
  and blob SHA; risk-map blob SHA; artifact ID; flags; source-record snapshot ID; model ID, prompt
  and category versions; output. Reuse the canonical-JSON-plus-golden-test pattern
  (`pr_hash.py:96-107`). The seal is the append-only row and its write time; a posted hash is the
  SHA-256 of the row plus a nonce.

### CB-8. The readable score table defeats hiding the score, and the gate, logs and artifacts leak eligibility (Major)

* **Dimension:** blinding.
* **Round:** Round-1 B2 partly resolved; these leak paths are new.
* **Challenge:** with the table in the base-commit policy file (hypothesis:327-330) and most
  inputs readable, any reviewer or agent can compute the score and optimise against it. The gate's
  status carries reason codes (`design:618-622`) and a decision comment is posted (`design:681`); a
  "landing delay" reason names eligible pull requests. Whether job logs and artifacts are readable
  by every repository reader is unverified; if so, the verdict passed between jobs leaks. An agent
  can probe by pushing variants. A holdout stays blind only if holdout and ineligible pull requests
  look identical and the draw is secret. Posting a number conflicts with ADR-0039's rejection of "a
  risk score with thresholds" (`docs/adr/0039-advisory-risk-record.md:71-72`), whose revisit clause
  fires (`:85-87`); no superseding ADR is named.
* **Next step:** accept that the score can be computed and blind on eligibility and holdout
  instead: one status text ("waiting: needs review") for ineligible and holdout pull requests; no
  verdict in logs, summaries or artifacts readable by the repository; a cap on stage-4 evaluations
  per pull request; an exposure row per review; an ADR superseding ADR-0039.

### CB-9. Each merge to `main` re-runs everything, with no carry-over rule for verdicts, and classifier cost is unestimated (Major)

* **Dimension:** cost and latency.
* **Round:** New (extends round-1 DES-19 from API calls to model runs).
* **Challenge:** "Branches up to date" plus G9 means each merge gives every open pull request a new
  head, base and possibly policy commit (`design:672-675`). The human path has a carry-over rule
  for base-only merges (`design:642-645`); stage 4 has none. Shadow runs on every pull request
  (hypothesis:453-456), and GreenLight's reviewer is a high-effort agent with a 37-minute limit
  (lessons:81; `README.md:605-608`). The scheduled job adds latency; cron timing is unverified.
* **Next step:** carry a stage-4 verdict across base merges when the `base...head` patches are
  identical (`CompareFiles` exists, `client.go:386-395`, but caps at 300 files). Run stage 4 for
  real only on pull requests that pass stages 1 to 3, plus a random shadow sample. Estimate runs a
  week per repository before committing.

### CB-10. The refit pull request needs capabilities the tool lacks, and replay is exact only for sealed rows (Major)

* **Dimension:** refit and replay.
* **Round:** New; round-1 CB-2 unresolved.
* **Challenge:** "opened by the training job" (hypothesis:467) needs pushing a branch and opening
  a pull request; `Writer` has no such verb (`internal/ghclient/write.go:13-28`), and ADR-0018 says
  nothing can push (`docs/adr/0018-...:32-33`). Workflows opening pull requests needed a repository
  setting (`baseline:146-147`); whether such a pull request triggers CI is unverified, and pushes by
  `GITHUB_TOKEN` start no workflows (`design:771-772`). A per-repository policy file makes one refit
  N pull requests. Replay "by the same rules the gate runs" (hypothesis:480-481) drifts for
  recomputed features (clock window; index artifacts expire, `riskcmd.go:439-440`). `GetContentsAt`
  refuses files over 1 MB (`client.go:435-438`). Stage-4 replay needs past heads (retention of
  force-pushed heads unverified) and costs sample x 3 runs x 2 policies.
* **Next step:** a person runs a `reviewer refit` command locally to open the pull requests; replay
  only over sealed rows, with recomputed rows shown separately; a table size and bin budget; list
  stage-4 disagreements without counting them as an effect, as GreenLight's README advises.

### CB-11. The public-data prior's features and labels break against this code (Major)

* **Dimension:** transfer test.
* **Round:** Round-1 unresolved (round-1 CB-2, ZO-5); licence resolved.
* **Challenge:** `risk/history` can never fire for a pull request older than 180 days at run time
  (`riskcmd.go:102,319`), so every AIDev row (to August 2025) gets false. Reach needs an unexpired
  index, which public repositories lack; CODEOWNERS is mostly absent. `outcomes` finds reverts and
  fixes by listing every merged pull request in a repository's window
  (`cmd/reviewer/outcomes.go:231-255`), with 200 lookups (`design:561`), stopping at the first error
  (`outcomes.go:259-266`), so cost scales per repository. `hotfixed` is unaudited
  (`baseline:71-90`). Low-volume team repositories hold too few cases for a "beats" result.
* **Next step:** do not start until the window is an input and `outcomes` has a resumable
  per-pull-request mode. Test only size and path features against the size-and-path rule; if the
  prior cannot win there, drop it.

### CB-12. "Staging as the landing delay" moves stage 6 onto the deploy path, which nothing gates (Major)

* **Dimension:** deploys.
* **Round:** New; round-1 CB-12 unresolved.
* **Challenge:** `merge-gate` gates merging; holding a production deploy needs a check inside the
  team's deploy workflow, which is not designed, and with linear deploys holding one commit holds
  every later one. `ghclient` has no reads for deployments, deployment statuses, releases or
  commits between refs: `Compare` returns only the merge base (`internal/ghclient/stream.go:122-138`)
  and `CompareFiles` stops at 300 files (`client.go:374-395`). A timer needs something to re-run the
  gate after expiry (`design:630-632`); no re-run verb exists.
* **Next step:** in version 1 the delay is a gate timer (exit 2) with a scheduled sweep that
  re-runs it (permission unverified). A staging hold applies only where deploys are per merge and
  the deploy workflow opts in. List the new reads.

### CB-13. A conjunctive model veto fails open under injection, and OD16's veto comes from a job the pull request controls (Major)

* **Dimension:** rules versus learning; injection.
* **Round:** Round-1 B3 and round-1 CB-1 partly unresolved; the rest is new.
* **Challenge:** stage 4 is the only stage that judges behaviour; flipped to pass, the funnel falls
  back to rules plus a score that cannot see behaviour. OD16 (hypothesis:532) captures model-lane
  output from the review job, which runs on `pull_request` after the pull request's install command
  (`review.yml.tmpl:14-18,47`); a forged clean log removes the veto. `laneb` returns findings, not a
  safe category per part (`internal/laneb/review.go:53-70`), so stage 4 needs a new schema.
  Reusable: the closed vocabulary and reject-unknown (`categories.go:93-108`), downward fallbacks
  (`review.go:277-302`), and the anti-injection framing and fence (`assemble.go:89-94,200-231`).
* **Next step:** produce OD16 output only in the trusted job and treat a missing log as not
  eligible. For path-classifiable classes, a pass also requires a deterministic class to agree. An
  `injection_attempt` reason bars the pull request for good. Keep descriptions and commit messages
  out of stage 4's input.

### CB-14. Round-1 code defects still stand and now feed authority (Major)

* **Dimension:** correctness of reused code.
* **Round:** Round-1 unresolved (round-1 CB-1, CB-2, CB-5, CB-6, IC-4).
* **Challenge:** the history cap does not hold the label (`riskcmd.go:296-298,312-316`), now a
  score feature the author can pad around. The window comes from the clock (`:102,319`). Two revert
  detectors (`:327` against `outcomes.go:466-470,489-493`) now feed stages 1 and 7. The Bot-type
  check (`outcomes.go:388`) now decides which holdout labels and rejection counts are "human". No
  `resolvedBy` is read (`internal/ghclient/write.go:139-155`), yet the finding-confidence row needs
  "by whom" (hypothesis:450). `outcomes` reads `risk/` labels from the pull request, which anyone
  with triage access can set (`outcomes.go:307-311`).
* **Next step:** fix these first. They are useful alone and needed before any row is sealed.

### CB-15. The GitHub reads the funnel needs, none of which exist (Major)

* **Dimension:** build cost.
* **Round:** Round-1 CB-14 unresolved, extended.
* **Challenge:** stage 1: team membership, collaborator permission, timeline actors. Stage 2:
  additions and deletions; issues by label (incident, freeze). Stage 5: check runs and statuses.
  Stages 6 and 7: deployments and statuses, releases, commits between refs, a workflow re-run verb.
  Labels: `merged_by`, `auto_merge`, review `author_association`. Refit: branch and pull request
  creation. The read surface is `client.go:173-182` plus REST-only methods; the package comment
  still says "six calls" (`client.go:5-6`).
* **Next step:** a per-stage read table with the permission each read needs; each read is a
  method, a test and a permissions review.

### CB-16. Funnel observability conflicts with blinding (Major)

* **Dimension:** observability and debugging.
* **Round:** Round-1 CB-15 partly unresolved; the conflict is new.
* **Challenge:** after a bad unreviewed merge, triage needs each stage's inputs, versions and run
  IDs. The G11 record names only the class and predicates (`design:162-165`) and lives in job
  summaries and comments that blinded people can read (`design:681-687`). "Why didn't my pull
  request merge?" cannot be answered without revealing eligibility. Only the risk comment links its
  run (`internal/reporters/risk.go:68-70`). Nothing measures recording lag, classifier failure rate
  or per-stage pass rate.
* **Next step:** one operator-only row per stage (stage, version, row hash, run ID and attempt,
  duration, outcome code); alerts on recording lag and classifier error rate; a daily funnel-health
  report; authors see a fixed "needs review" text.

### CB-17. GreenLight claims to correct (Nit)

* **Dimension:** accuracy of the reference.
* **Round:** New.
* **Challenge:** "reads one thing" (hypothesis:346-347) is partly wrong: the guard also needs the
  App approval and no other authorising rule (`greenlight/README.md:694-695`). "The rule PyTorch
  states for GreenLight" (hypothesis:312): GreenLight's code does not bound eligibility by path and
  uses its merge rules, not CODEOWNERS (`greenlight/TRUSTED_AUTHORS.md:19-25,112-115`). The shadow
  flag has no default only in the writer (`greenlight/src/greenlight/state_emit.py:68-78`); the
  table column is `DEFAULT false`, which reads as authoritative
  (`greenlight/sql/005_alter_greenlight_pr_state_add_shadow.sql:40`). The replay figures (20%, at
  most 1,000, three runs) are not in the copy.
* **Next step:** correct the wording. The store must never default the shadow flag to
  authoritative.

### CB-18. Recorded decisions and stage-2 rules left unstated (Nit)

* **Dimension:** completeness.
* **Round:** Round-1 recorded-decisions table unresolved.
* **Challenge:** only `design:902` is named. Not listed: ADR-0018 (training pushes; trusted jobs
  holding `id-token`), ADR-0039, ADR-0016 and ADR-0024 (a store), ADR-0009, the non-goal "Merging by
  risk score" (`design:175-177`). Stage 2's "cannot be reverted cleanly" has no rule beyond the
  `risk/data` patterns (`internal/risk/riskmap.go:28`). Bots running as machine users report
  `Type: User` (`client.go:147-150`), so the agent register must list logins.
* **Next step:** carry round 1's table forward and mark stage-2 items with no implementation.

**Claim check (codebase).**

| Claim | Where made | Verdict | Evidence |
| --- | --- | --- | --- |
| Everything that decides a label is read from the merge base | hypothesis:32 | Partly (not corrected since round 1) | `riskcmd.go:102,175-188,306-319` |
| Nine labels; the 40, 3, 10 and 180-day tests | hypothesis:26-31 | Correct | `internal/risk/labels.go:17-30`; `signals.go:15-23`; `riskcmd.go:33-35` |
| Eight model categories, four capped at medium | hypothesis:37-38 | Correct | `internal/laneb/categories.go:39-82` |
| Stage 1's path-approval rule can be computed with existing code | hypothesis:312 | Partly | `codeowners.go:172-191`; no team read, `client.go:173-182` |
| "The rule PyTorch states for GreenLight" | hypothesis:312 | Partly (stated in a devlog; not in its code) | `greenlight/TRUSTED_AUTHORS.md:19-25,112-115` |
| The gate evaluates the table by lookups and addition | hypothesis:327-330 | Partly (the evaluator fits; the features do not; contradicts :346-351) | `design:599-601,913-916`; `riskcmd.go:30-48,408-470` |
| Size checked before any model call, as GreenLight does | hypothesis:313 | Correct (2,000 lines, 200 files; bytes unverified) | `greenlight/README.md:598-600`; `constants.py:96` |
| Stage 2's inputs are available | hypothesis:313 | Partly (draft, fork, file count yes; incidents and freeze no) | `client.go:45-47,57-60,91-94,161-167` |
| Outside the pull request, so it cannot forge the output | hypothesis:334-337 | Partly (true for the workflow file; credential binding unverified) | `review.yml.tmpl:14-18`; `deploy/gcp/main.tf` |
| The existing model lane should get the same guard | hypothesis:343-344 | Partly (wrong mechanism) | `gather.go:39-47`; `load.go:26-41`; `clisub.go:91`; `review.go:43-51` |
| GreenLight's guard reads one thing, the ledger row | hypothesis:346-347 | Partly | `greenlight/README.md:685-689,694-695` |
| Only its recording job can write the ledger | hypothesis:347 | Correct for GreenLight (separate repository); unverified here | `greenlight/README.md:162-165,199-203` |
| Revert guard; scan skips authors outside the cohort; 13 reasons | lessons:79,82,111-112 | Correct | `greenlight/src/greenlight/state.py:166-189`; `review.py:252-253`; `constants.py:36-58` |
| Shadow flag has no default | lessons:95; hypothesis:454 | Partly | `state_emit.py:68-78`; `sql/005_...:40` |
| Policy replay: 20%, at most 1,000, three times | lessons:99-102 | Unverified (not in the copy) | none |
| Instruction files stripped; job fails if one loaded | lessons:90-93 | Correct (through the tool's hooks) | `greenlight/README.md:544-566` |
| A hash of inputs means the score cannot be recomputed to fit the review | hypothesis:485-488 | Wrong as a mechanism | `pr_hash.py:3-4`; `greenlight/README.md:691-693` |
| Replay uses the gate's rules, so it shows what the gate would have done | hypothesis:480-481 | Partly (sealed rows only) | `riskcmd.go:102,319,439-440` |
| `outcomes` rules can label AIDev pull requests | hypothesis:407-410 | Partly | `outcomes.go:231-266`; `design:561`; `baseline:71-90` |
| The training job opens the refit pull request | hypothesis:467 | Unverified; no such capability exists | `write.go:13-28`; ADR-0018:32-33 |
| A safe-change table mirrors the category table | lessons:161-164 | Partly (pattern reusable; schema not) | `categories.go:93-108`; `review.go:53-70` |
| Day one: stages 1, 2, 4, 5, 6, 7 | hypothesis:432-434 | Partly (stage 1 needs counts and membership; 5 to 7 need missing reads) | `client.go:173-182`; `stream.go:122-155` |
| The posted record carries the stored hash | hypothesis:487-488 | Partly (display only; same bot identity as every workflow) | `design:681-683`; `baseline:118` |
| Author is the only code owner, so no review is requested | design:264-266 | Correct; the team case is untested | `baseline:140-144,167-168` |
| Author-shaped features constrained to only raise the score | hypothesis:314 | Unverified (library not checked); splitting still lowers size | `internal/risk/signals.go:120-121` |
| GitHub's own deploy and release records first | hypothesis:529 | No reads exist | `client.go`; `stream.go` |

**Round-1 blockers (codebase).** B1 partly (who evaluates the score, allowlist and budget, Q7, Q4
untested). B2 partly (readable table; status and log leaks; no ADR superseding ADR-0039). B3 partly
for stage 4 (OD16 log from the pull request's workflow; history cap; labels read off the pull
request; title-based detectors). B4 partly (no target sheet with numbers). B5 open. B6 open.

**Order of work (codebase).** 1: fix CB-14's defects. 2: guard the existing lane (CB-5). 3: no
code: PR-60 on a team repository, the Q1 team case, Q4 and G7, a `GITHUB_TOKEN` team read. 4: a
trusted scheduled `reviewer risk --at <time>` from a default-branch root writing sealed rows in
shadow. 5: a read-only release listing with the new reads. 6: measure rule classes against sealed
rows. 7: a shadow score fitted offline; refit pull requests opened by a person; replay on sealed
rows. 8: a shadow, veto-only stage 4 in a trusted job. 9: authority only after CB-1 and CB-2 are
resolved.

---

## egm-zoom-out (Simplicity and Scope Brainstormer)

Read in full: the persona and its standard, the hypothesis, lessons, inventory, round-1 brief,
baseline, 13 ADRs, `signals.go`, `labels.go`, `codeowners.go`, `riskcmd.go`, `laneb/*`,
`reporters/risk.go`, `review.yml.tmpl`, `action.yml`. Read in part: the design, the round-1
zoom-out findings, `outcomes.go`, `metrics.go`, `ghclient`, `scipfetch.go`, `fingerprint.go`,
`main.tf`, `owners.go`, the GreenLight copy (searched; untrusted).

### ZO-1. Round 2 is a bigger build than round 1, still for one maintainer (Blocker)

* **Dimension:** YAGNI and cost.
* **Round:** Round-1 unresolved (round-1 ZO-4), made worse.
* **Challenge:** round 1 had four products; round 2 has about sixteen parts to build and run: an
  agent register and per-account counts; a team-membership read; hard exclusions; a training
  toolchain and a Go table evaluator; a scheduled classifier job that strips the checkout; a
  recording job with split privileges; a store in its own project with workload identity; the gate
  reading the store; a landing timer with withdrawal; tripwires on the release record; a refit
  generator with exact replay and three model runs per replayed pull request; holdout assignment;
  sealing and a reveal trigger plus recorded early reveal; the wrong-verdict flow; the AIDev prior
  and its test; shadow runs on every push. GreenLight's source alone is about 6,200 lines of Python
  in 38 modules plus tests, runs on a scheduled cloud function, a hosted ledger and an App, and
  covers only the classifier, recording, revert-guard and human-first parts. The project is "run by
  one person for about ten users" (`docs/adr/0029-add-a-hosted-workspace-service.md:21-23`), on top
  of PR-61 to PR-66, which are not built. The defaults pick the larger option: OD6 a second cloud
  project, OD7 a cache of recomputable data, OD16 a day-one model-lane log, and several scheduled
  jobs per repository (collector, classifier scan, gate sweep `design:676-679`, daily audit
  `:684-687`, landing-timer re-run).
* **Next step:** version 1 is `merge-gate` as designed, plus the rule stages, plus one learned
  stage: the classifier, as a veto. Every other part gets a written trigger that must be met
  before it is built.

### ZO-2. The funnel shrinks the population to be certified, so round 1's case counts move out of reach (Blocker)

* **Dimension:** feasibility.
* **Round:** Round-1 unresolved (B4, round-1 ZO-13), made worse.
* **Challenge:** with no failures seen, a bound below a target needs about 3 divided by the target
  in accepted cases (`design:882-888`; brief1:428-444). Illustration, all assumed: 100 pull requests
  a week; stage 1 passes 90%, stage 2 60%, stage 4 50%; stage 3 at 20% (RADAR's starting band,
  lessons:32, which gives 5% for human-account work, and agents under people's accounts count as
  people). That leaves about 5.4 eligible a week. In shadow: 300 cases (1%) in about 56 weeks, 60
  cases (5%) in about 11, plus about 2 weeks of label lag. With stage 3 at 5%: about 220 and 44
  weeks. After go-live with a 10% holdout: about 0.5 labels a week, so a fresh test per model version
  could never re-certify a refit. Per-source and per-repository cells (OD11) split each count again.
* **Next step:** write the target sheet first, with the measured share of pull requests that pass
  the rule stages. Certify one class, pooled across the organisation, at 5%. No per-source or
  per-repository cells in version 1. If the target cannot be reached in a stated number of weeks,
  cut scope and tell the requester.

### ZO-3. Under OD1's default no score can show a gain (Major)

* **Dimension:** contrarian.
* **Round:** Round-1 unresolved (round-1 ZO-1, B4).
* **Challenge:** OD1's miss rate is severe failures among unreviewed merges (hypothesis:519). The
  pilot saw 1 revert in 467 (`baseline:46`): merging everything already meets 1% in expectation, and
  300 certification cases hold about 0.6 expected severe events, so no ranking stage can be shown to
  separate anything. A broad label (changed after review, audited fix-forward) has an unmeasured
  base rate on team repositories that may be too high for any class to pass.
* **Next step:** use severe outcomes only as tripwires. Certify on reviewer verdicts for a random
  sample of accepted pull requests (ZO-12). Measure that label's base rate among rule-eligible pull
  requests before choosing a target.

### ZO-4. In a conjunctive funnel the score can only take pull requests away; leave it out of version 1 (Major)

* **Dimension:** YAGNI.
* **Round:** New in round 2.
* **Challenge:** "Every stage must pass" (hypothesis:307), so stage 3 only removes pull requests
  stages 1, 2 and 4 would admit. Day one lists stages 1, 2, 4, 5, 6 and 7 with the score in shadow
  (:432-434): either the funnel merges without stage 3, making it optional, or nothing merges until
  the score has authority, which breaks "works on install". A narrow threshold also slows
  certification about five times (ZO-2).
* **Next step:** the version-1 funnel is the rule stages plus the classifier, with the damage
  limits RADAR has and round 2 dropped: a daily cap of unreviewed merges per source (lessons:30) and
  a budget per path (round-1 L-K). The score stays an offline analysis over the weekly CSV, and
  earns a stage only when data shows misses the classifier passed that a points table would catch.

### ZO-5. The public-data prior: an underpowered test, uncosted labelling, and nothing that uses its output (Major)

* **Dimension:** YAGNI.
* **Round:** Round-1 unresolved (round-1 ZO-5); the role is narrower, the cost is new.
* **Challenge:** nothing uses it: it never grants, shadow ranking has no reader while scores are
  hidden, and for this team the organisation's own backfill is the pool. The test cannot pass with
  significance: a 5-a-week repository has about 260 pull requests a year, about 0.5 severe events
  under OD1, or 30 to 45 positives with `hotfixed` (approximate). The backfill's labels are outcomes
  after review. Labelling is unestimated: each AIDev pull request needs its repository's next 14
  days and blame, with commit lookups capped at 200 a run (`cmd/reviewer/outcomes.go:644`), likely
  hundreds of thousands of calls (unverified). Transferable, one-way features reduce to size and
  path, the test's own baseline. AIDev stops in August 2025 and lacks the team's agent.
* **Next step:** drop it. Ship the size-and-path rule as the starting table. Revisit only when a
  second organisation installs and its pool is shown to be too small.

### ZO-6. Keep the store off the merge path by reusing the code's workflow-run binding; file the App request now (Major)

* **Dimension:** reuse.
* **Round:** New in round 2; partly B1.
* **Challenge:** a gate reading a cloud store needs a read identity and cloud client, against the
  import allowlist (`design:599-601`) and the dependency and no-URL rules, plus workload identity
  whose claim pinning is unverified. The code already trusts a result by the run that produced it:
  `scipfetch.Classify` binds a run by `HeadSHA`, `Event` and `Path`
  (`internal/scipfetch/scipfetch.go:51-56`), and `riskcmd.go:410-445` downloads that run's artifact.
  The design's daily audit already finds the gate's record this way (`design:681-687`). Cost:
  artifacts are probably readable by every repository reader (unverified), so verdicts are not
  secret; ZO-12 removes the need. The App is slow but off the critical path, since certification
  takes months; it would answer Q7 and could supply team reads (unverified).
* **Next step:** the recorder uploads its verdict as an artifact of a scheduled or dispatched run
  on the default branch; `merge-gate` accepts it only if the run's event, workflow path and branch
  match, which needs a new branch field on `WorkflowRun` (`internal/ghclient/stream.go:141-147`). The
  store becomes a retention copy off the merge path, as plain weekly files (round-1 L-H). File the
  App request in parallel.

### ZO-7. The recording job should record only what the gate cannot compute (Major)

* **Dimension:** code minimisation.
* **Round:** New in round 2.
* **Challenge:** stages 2, 5 and 6, and the rule part of stage 1, are checks the gate already makes
  live (`design:634-657`). Recording them adds a staleness window and a second implementation of
  the same rules. Stage 3 is contradictory: the gate "evaluates it" (hypothesis:327-330) but also
  reads stage results (:349-351). Gate-computed history breaks the budget of about 6 calls and 60
  seconds (`design:913-916`), and reach needs a 128 MiB index (`riskcmd.go:43`); recorder-computed,
  the policy-file table only pins a hash.
* **Next step:** the recorder writes only the stage-4 verdict, and the stage-3 score if ever kept,
  each with head, base and policy SHAs; the gate computes everything else live and checks the
  binding.

### ZO-8. Stage 1's CODEOWNERS-team test filters almost no one in a team of ten, and needs a credential round 2 avoids (Major)

* **Dimension:** YAGNI.
* **Round:** New in round 2.
* **Challenge:** nothing reads team membership; `codeowners` resolves owner strings only
  (`internal/codeowners/codeowners.go:183-191`) and the lint forces team owners
  (`cmd/reviewer/owners.go:208`). An organisation team read probably needs a scope a workflow token
  lacks (unverified), meaning an App or the machine-user token Alt-6 rejected. When one or two teams
  own `*`, nearly every engineer passes. The team-includes-author case is untested
  (`baseline:163-168`). An agent on a person's account passes as that person.
* **Next step:** a reviewed list of accountable logins in the policy file beside the agent
  register; add the team test only if teams diverge from that list.

### ZO-9. Per-person track records come back, now on the merge path (Major)

* **Dimension:** contrarian and privacy.
* **Round:** Round-1 unresolved (agreement 7, brief1:73-74; round-1 ZO-8, F3).
* **Challenge:** stage 1 "holds the person to their own record" (hypothesis:368-370) against OD9
  (:526). At a revert rate near 0.2%, everyone has zero until their first, which then bars them: an
  HR-shaped consequence with no ranking power. Keyed hashes re-identify ten people.
* **Next step:** trip and pause by class and by bot source only (stage 7); bring people in only
  through the login allowlist (ZO-8).

### ZO-10. The classifier cannot reuse the model lane's fail-open behaviour; "can only reject" is not true on day one (Major)

* **Dimension:** reuse and contrarian.
* **Round:** New in round 2.
* **Challenge:** the lane turns a provider failure into "found nothing" with no error
  (`internal/laneb/review.go:96-104`); the disproof pass also fails open
  (`internal/laneb/invalidate.go:54-60`) and deletes risk findings on a model's say-so (ADR-0023),
  which in a veto is a model lowering risk (Alt-3). A naive adapter reading "no risk finding" as a
  pass flips the veto off on any failure. GreenLight's classifier is an agent with file tools and a
  37-minute limit (lessons:81) and needs the stripping guard because it reads the checkout; a
  single completion over the diff (`review.go:84-94`) does not. With stage 3 in shadow, stage 4 is
  the only judgement of content, so the amendment is acceptable only if stage 2 is the real boundary.
* **Next step:** reword: "only a schema-valid pass from a closed safe-category list counts;
  silence, error, timeout, schema failure or a failed instruction check means not eligible; no
  disproof pass". Build it as a single completion with a safe-category table on the
  `categories.go:39-82` pattern. Size stage 2 so a fully wrong verdict costs one revert. Record in
  shadow which stage rejected each pull request.

### ZO-11. Shadow on every pull request pays for model runs that cannot certify anything (Major)

* **Dimension:** cost.
* **Round:** New in round 2.
* **Challenge:** stages 3 and 4 run on every pull request (hypothesis:453-456) and every push
  (:485-486). Pull requests excluded by stages 1, 2 or 5 can never qualify, agents push many times,
  and a GreenLight-style run can take up to about 37 minutes (unverified for this team).
* **Next step:** judge once per head, only after the rule stages pass and CI is green, with a
  debounce. Sample ineligible pull requests only when measuring the classifier itself.

### ZO-12. Replace the blinding machinery with silent shadow, a post-merge audit and a one-rejection rule (Major)

* **Dimension:** YAGNI.
* **Round:** Round-1 B2 partly resolved; round-1 ZO-17 unresolved.
* **Challenge:** the reveal adds no labels: the side-by-side label exists from the stored verdict
  plus the review whether or not anything is posted, and revealing teaches ten reviewers what scores
  low, which is B2's contamination, delayed. A `pull_request_review` trigger probably runs the pull
  request's own workflow (unverified; `design:796-804`). The input hash proves inputs, not timing;
  append-only rows from one writer already prove "computed before review". The holdout cannot stay
  blind: an eligible-looking pull request asking for review is guessable, and visible `risk/data` and
  `risk/review-config` labels mark excluded ones. The human test counts any non-`Bot` review
  (`cmd/reviewer/outcomes.go:388`). Neither reference system blinds.
* **Next step:** in shadow, post nothing; operators read job summaries. After go-live, certify on a
  random post-merge audit of auto-merged pull requests (the auditor is primed to find faults, a bias
  in the safe direction, at no cost to the review queue). Add "one classifier rejection sends the
  pull request to a person for good". Keep the reveal as a version-2 option.

### ZO-13. A landing delay "anyone can use to stop" contradicts "eligible pull requests show nothing" (Major)

* **Dimension:** coherence.
* **Round:** New in round 2.
* **Challenge:** stage 6 needs people to see a pending merge (hypothesis:317) while :497-498 hides
  eligibility, and the gate's status already shows `pending` reasons (`design:618-622`). A timer also
  needs a scheduled re-run, because events are only a doorbell (`design:630-632`).
* **Next step:** make the landing window visible; nobody reviews those pull requests, so nothing is
  lost. Drop the claim that eligibility is hidden.

### ZO-14. An organisation model with per-repository policy files means one refit pull request per repository; live percentiles change what merges with no pull request (Major)

* **Dimension:** architectural dead end.
* **Round:** New in round 2; relates to B1 and G9.
* **Challenge:** Alt-15 puts policy at each repository's base branch (`design:841-848`); round 2 has
  one organisation model with per-repository adjustments and thresholds (hypothesis:435-438, OD11),
  so each refit is N reviewed pull requests with a replay each. "Safest X%" (:314), if recomputed
  live, changes what qualifies with no policy commit, breaking G9 (`design:156-157`) and making
  replay inexact.
* **Next step:** absolute score cut-offs in the policy file; the percentile is how a cut-off was
  chosen. One repository in version 1. If an organisation model exists, each repository pins one
  organisation policy by SHA.

### ZO-15. Exact replay needs features stored at decision time; model replay is expensive and its output is reading work (Major)

* **Dimension:** cost.
* **Round:** New in round 2.
* **Challenge:** recomputed features skew (the window is anchored at "now", `riskcmd.go:319`; reach
  artifacts expire), which leads back to B5. Model replay is N x 3 runs x 2 policies
  (lessons:99-102), each disagreement a pull request to read. At these counts the held-out bound is
  wide and barely moves between refits, so approvals become rubber stamps.
* **Next step:** refit on a trigger (tripwire, drift, quarterly), not a schedule. A fixed golden set
  of about 50 past pull requests with known human verdicts, run once per change, rerunning three
  times only those whose verdict flipped. Limit the refit pull request to newly qualifying pull
  requests plus calibration.

### ZO-16. Deploys of both kinds: allow unreviewed merges only where every merge deploys; the staging soak belongs to the pipeline (Major)

* **Dimension:** scope.
* **Round:** New in round 2; relates to round-1 L-J and ZO-11.
* **Challenge:** batched releases give weak labels against a set (hypothesis:388-389), and
  supporting both kinds doubles attribution logic. Holding one merge's production deploy until
  staging has run it (:391-394) holds every later merge, and it controls a deploy, which OD13 and
  OD19 put outside `reviewer`.
* **Next step:** a policy flag makes version-1 eligibility require a repository that deploys per
  merge. Batched repositories get no unreviewed merges until attribution works. A staging failure is
  a label tier only.

### ZO-17. More recorded decisions reversed on reference-system evidence, still with no team data (Blocker)

* **Dimension:** evidence.
* **Round:** Round-1 unresolved (B6, round-1 ZO-2).
* **Challenge:** PR-60 has not run on a team repository and its audit is not done
  (`baseline:4-8,170-178`). Round 2 adds reversals of `design:902`, ADR-0039's display and ADR-0016
  and ADR-0024's store, citing RADAR and GreenLight. RADAR rests on 535,000 diffs, a score used for
  years before it gated, canary deploys and fast rollback, with no random assignment
  (lessons:40-56,184-186); GreenLight on an App, a scheduled cloud function and a hosted ledger.
  The mechanisms transfer (privilege split, schema-checked verdict, revert guard, people first, size
  gate); the thresholds, safety ratios and value of a score do not.
* **Next step:** step zero unchanged. Each reversal names the team fact behind it. Copy the
  mechanisms, not the full funnel.

### ZO-18. The finding-confidence loop does not belong in this design (Nit)

* **Dimension:** YAGNI.
* **Round:** New in round 2.
* **Challenge:** the finding-confidence row (hypothesis:450) does not affect the merge decision; it
  is the ADR-0017, ADR-0022 and ADR-0024 track.
* **Next step:** move it to its own note; reading `resolvedBy` can ship separately.

### ZO-19. Stage 2's "cannot be reverted cleanly" has no rule behind it (Nit)

* **Dimension:** rules versus learning.
* **Round:** New in round 2.
* **Challenge:** only `risk/data` paths approximate migrations; backfills, API contracts and
  deletion of persisted state (`design` Non-Goals) have no detector and fall silently to the
  classifier.
* **Next step:** path patterns in the policy file; everything else becomes a classifier reason
  code, recorded as such.

### ZO-20. The one round-2 change that is useful today needs none of the flywheel (Nit)

* **Dimension:** reuse.
* **Round:** New in round 2 (hypothesis:343-344).
* **Challenge:** the lane reads every `guidance:` file the configuration names
  (`internal/laneb/gather.go:39-47`), and that configuration comes from the pull request's head
  (`design:853-854`). Prompt overrides are refused only when edited (`internal/laneb/review.go:43-51`);
  guidance is not checked against the diff.
* **Next step:** ship a guard that refuses guidance or instruction files the diff changes, as its
  own pull request now.

### ZO-21. "Day one" and the defaults hide the dependency on the `merge-gate` rollout (Nit)

* **Dimension:** ordering.
* **Round:** New in round 2.
* **Challenge:** nothing in the funnel can merge until PR-61 to PR-65 land and rollout step 3
  removes native approvals (`design:689-698`, including G8's 4-week shadow). Q4 is "assumed yes" and
  G7 has not run. Day-one stage 1 needs per-account counts from a backfill.
* **Next step:** state the critical path: G7 sandbox, PR-61 to PR-65, rollout steps 1 to 3, shadow,
  one class.

**Round-1 blockers (zoom-out).** B1 partly (no ADR for `:902` or `:599-601`; unclear who computes
stage 3; the store on the merge path; Q4 assumed; refits fan out). B2 partly (reveals and a visible
delay expose behaviour over time; no ADR superseding ADR-0039). B3 partly (agent-shaped labels;
the history cap; one-way constraints unverified). B4 open (no target sheet; severe-only cannot show
a gain; the funnel shrinks the stream). B5 open. B6 open.

**Order of work (zoom-out).** 0: no code: PR-60 with audit; target sheet with the rule-eligible
share and changed-after-review base rate; G7 and Q4 sandbox; file the App request; stop rule. 1:
`reviewer outcomes` gains funnel-rule columns and failure rates among rule-eligible pull requests,
one revert detector, a weekly default-branch CSV. 2: the lane guard (ZO-20). 3: read-only release
listing. 4: PR-61 to PR-65, rollout steps 1 to 3, rule classes only. 5: shadow classifier, single
completion, closed safe-category table, once per rule-eligible head with green CI, artifact only,
nothing posted. 6: one funnel class in one per-merge-deploy repository, gate reading the bound
artifact, visible delay, daily cap, one-rejection rule, tripwire, kill switch, random post-merge
audit; only after step 5 meets the target. 7: score, refits, pooling and prior only on a written
trigger.

---

## egm-comprehension (Naive Reader Brainstormer)

Read in full: the persona, hypothesis, lessons, inventory, round-1 brief, baseline, 13 ADRs,
`codeowners.go`, GreenLight's status-labels note. Read in part: the design (1-959), the round-1
comprehension findings, `outcomes.go`, `riskcmd.go`, `metrics.go`, `ghclient`, `laneb/*`,
`reporters/risk.go`, installer templates, `action.yml`, `main.tf`, GreenLight's README and
trusted-authors note.

### CO-1. The "hidden" score is published in the repository (Blocker)

* **Dimension:** what people and agents can work out; gaming.
* **Round:** New in round 2; follows from OD3 and undoes round 2's B2 fix for stage 3.
* **Challenge:** the score is a readable table "in the policy file at the base commit"
  (hypothesis:327-330, OD3) yet hidden until the first review (:485-488). Every reviewer and every
  agent under an engineer's account can add up the table. Most inputs are visible (paths, owners,
  history, reach, :314); the visible `risk/` labels (:491-492) are coarse versions of the same
  features. If the threshold is in the policy file, stages 2 and 3 can be worked out by anyone.
  Sealing protects nothing for stage 3, and an agent can tune a pull request before it pushes. The
  20-file history cap is ranked by the pull request's own counts (`cmd/reviewer/riskcmd.go:312-316`).
  Monotone constraints do not stop an author choosing where to sit, for example by splitting.
* **Next step:** say plainly the stage-3 score is public by construction, and hide only what
  cannot be computed: stage-4 verdicts and holdout membership. Or keep the table in the store,
  pinned by hash, and accept that a refit reviewer approves a hash plus a report. Choose one. Add a
  G2-style test that moving an author feature the "good" way never lowers the score.

### CO-2. A landing delay "anyone can use to stop it" means showing which pull requests are eligible (Blocker)

* **Dimension:** the document contradicts itself about what people see.
* **Round:** New in round 2.
* **Challenge:** stage 6's window and "a later 'no'" (hypothesis:317) need people to know a pull
  request is waiting, but :497-498 says eligible pull requests show nothing and :485-488 posts only
  after review or merge. GreenLight shows its verdict as a label; RADAR's delay applies to visible
  approvals (lessons:34). The gate's status carries a reason code and basis (`design:618-622`), and
  its summary and comment carry predicate results (`design:162-165,681-683`). "A later 'no'" is
  undefined (review, label or comment; who may give it, including the author's agent).
* **Next step:** choose (a) a visible hold on every pull request entering it, without the score,
  with reviews during the hold counted as unblinded labels (holdout pull requests never enter it),
  or (b) no pre-merge delay, only a hold after it. Then write a table of what each person sees at
  each stage (author, reviewer, maintainer, agent): status text, job summary, comment, labels, logs.
  Define "no" as a changes-requested review from a writer who is not the author.

### CO-3. Stage 1's code-owner rule either blocks every merge or is already bypassed by GitHub (Blocker)

* **Dimension:** whether authors can be eligible at all.
* **Round:** New in round 2; rests on the case Q1 left untested.
* **Challenge:** if GitHub still asks the team to review when the author is a member, native
  code-owner review (`design:514-515`, kept at rollout step 3 unless found redundant, `:668-670`)
  blocks every unreviewed merge on owned paths, and turning it off leaves the human path needing any
  writer, weaker than today, against G8 (`design:152-155`). If GitHub treats a team member like a
  lone owner, today's Part 2 settings already let any member's account, and its agent, merge owned
  code unreviewed, with no funnel. Nothing computes team membership
  (`internal/codeowners/codeowners.go:183-191`; no team read in `ghclient`). GreenLight expands
  teams with App credentials and does not bound eligibility by path (`TRUSTED_AUTHORS.md:19-23,112-114`),
  so the rule has no working example. Here "accountable" means the account whose agent wrote the
  change, not a maintainer who wrote it: the funnel can merge code no person read, under a name.
* **Next step:** run the team-includes-author sandbox test first and write out what happens under
  each answer. Say that "accountable" means "answers for it afterwards", not "read it". If team
  reads need an organisation-wide credential, name it and where it is held (round 1 recorded that
  such a credential was rejected, brief1:341-344).

### CO-4. Per-person track records come back, contradicting OD9 and round 1's agreement (Blocker)

* **Dimension:** the people who live with the system; personal data.
* **Round:** Round-1 unresolved (consensus 7; round-1 CO-9); the OD9 contradiction is new.
* **Challenge:** stage 1 requires a clean personal record with revert and "rejection rates under a
  limit" (hypothesis:312, :369-370); OD9 says "Roles and agents, not people" (:526). In a team of
  ten eligibility becomes a visible grade; a tripwire pause names a person, and lifting it is a pull
  request a colleague approves. "Rejection rate" is undefined; if it counts changes requested,
  reviewers have a reason to hold back, which bends the review labels the loop learns from. Keyed
  hashes hide no one in a team of ten.
* **Next step:** decide. If records stay per person, record it as a reversal with who can see them,
  retention and an appeal, and count only post-merge outcomes, never review states. Otherwise keep
  records for bot accounts only, let personal accounts qualify by a fixed rule, and have tripwires
  pause a class and repository, not a person.

### CO-5. "After the first human review" cannot be detected when agents review under people's accounts (Major)

* **Dimension:** when the score is revealed.
* **Round:** New in round 2.
* **Challenge:** the only "human" test is not a Bot and not the author
  (`cmd/reviewer/outcomes.go:382-395`); the tool's own comments arrive as reviews too (:380-381),
  and a one-line comment review counts. A colleague's agent commenting seconds after a push reveals
  the score; the person who reads later is not blind, but the pull request stays in the blinded
  set. Per pull request or per head, and whether later reviewers count, are unstated; the summary
  says "until they have submitted their review" (:302-303), a per-reviewer rule. What posts the
  reveal is unstated; a `pull_request_review` workflow probably runs the pull request's own file
  (`design:801-803`, unverified).
* **Next step:** reveal on the first `APPROVED` or `CHANGES_REQUESTED` review from a writer who is
  not the author, posted once by a scheduled default-branch job. Record each blinded label's delay
  after the review request and flag reviews under a minute. State that later reviews are not blind.

### CO-6. "Sealed with an input hash" proves nothing a reader can check (Major)

* **Dimension:** what a promise means to its reader.
* **Round:** New in round 2.
* **Challenge:** a hash of the inputs (hypothesis:485-488) pins the inputs, not the output or its
  time. Nothing is published before review, so a reader cannot tell the score existed first; only
  the store's write time shows that, and only to store readers. Stage 4 varies (:448), so
  "recomputed" has no clear meaning. The threat is not named.
* **Next step:** name the threat. If it is "changed after review", publish a salted commitment of
  score, verdict and head on every pull request at push time and reveal the salt later. Otherwise
  say the store is append-only, only operators can check it, and drop "sealed".

### CO-7. Early reveal lets an agent under the author's account see the score and push until it passes (Major)

* **Dimension:** the escape hatch; gaming.
* **Round:** New in round 2; reopens a round-1 readiness point under B2 (brief1:146-147).
* **Challenge:** how a person asks, who may ask (including the author's agent), and whether the
  pull request stays eligible after a reveal (:493-494) are unstated. If it stays, an agent can
  reveal, push and reveal again. A comment-triggered workflow runs in the pull request's own
  context, the forgery route the design rejected (`design:796-804`).
* **Next step:** allow early reveal only to a writer who is not the author, through a dispatch of a
  default-branch workflow, recorded; the pull request loses eligibility for good. Write this into
  the lower-priority note now.

### CO-8. The holdout in a team of ten: few labels, guessable membership, and no metric that uses its verdicts (Major)

* **Dimension:** blinding and label yield.
* **Round:** Round-1 unresolved (round-1 IC-7, ZO-17, CO-22, B4); the learning-from-reveals point is
  new.
* **Challenge:** OD15 sets the share "from the target sheet" (:531), which does not exist; at a 5%
  to 25% threshold (:440), a 10% to 20% holdout gives well under one blinded label a week per
  repository. Rules, register, visible labels and the public table make a small, clean, label-free
  pull request outside a landing hold probably a holdout. Each reveal teaches a reviewer what
  eligible looks like. OD1's miss rate counts only severe failures (:519) and never says whether
  changes requested on a holdout pull request count as a miss, though :458-460 says that is what the
  holdout measures.
* **Next step:** per volume tier: qualifying pull requests a week, holdout share, blinded labels a
  week, weeks to a usable count. Add the holdout verdict to OD1 as its own metric. Check
  guessability by comparing review time and comments on holdout pull requests with similar
  ineligible ones.

### CO-9. The refit pull request gives a reviewer statistics they cannot act on, and no rule for saying yes (Major)

* **Dimension:** whether a person can judge a refit.
* **Round:** New in round 2; round-1 B5 unresolved underneath.
* **Challenge:** no pre-written rule says what makes a refit approvable (G12, `design:166-168`).
  With severe-only failures, old and new models both show something like "0 of 40 failed, upper
  bound about 7%", so the real decision is reading newly qualifying pull requests, whose number has
  no cap. "Outcome so far" is mostly provisional (`clean` settles after 14 days,
  `cmd/reviewer/outcomes.go:134`). The reviewer cannot rerun the replay, which matches the gate only
  if features were stored at decision time (`riskcmd.go:102,319`). One organisation model and a
  table per repository means a reviewer per repository and mixed versions. The training job
  rewrites a large table in a file people also edit by hand; which credential opens the pull request
  is unstated.
* **Next step:** a filled-in pass/fail rule at the top of every refit pull request; at most about
  10 examples, sampled at random beyond that; a command that reruns the replay from the stored
  snapshot; the table in its own file pinned by hash, or one central policy repository; feature
  values stored at decision time.

### CO-10. Authors will feel stage 4's randomness: one run per head means a push re-rolls the verdict (Major)

* **Dimension:** predictability; gaming; replay cost.
* **Round:** New in round 2.
* **Challenge:** replays run several times "because its verdicts vary" (hypothesis:448, :478), but
  production runs once per head (:334-335), so every push on a borderline pull request is a new
  throw, and authors will read pass-then-reject on an unchanged change as a bug. Replay sample size,
  runs, cost, the meaning of "disagreement" and what to do with a 2-to-1 split are unstated;
  GreenLight's figures are unverified in the copy. Nothing pins the model version.
* **Next step:** a reject sticks for the life of the pull request, or k passes out of k runs are
  required. Pin the model ID in the policy; a model change is a policy change with a replay. Define
  disagreement as a change of majority, list split votes separately with a cap, and estimate cost
  first.

### CO-11. "Can only reject" hides that stage 4 is the only stage that reads what a change does (Major)

* **Dimension:** misleading wording; what an injection costs.
* **Round:** New in round 2 (the proposed amendment).
* **Challenge:** the other six stages check who, paths, size, commit, timing and history. An
  injection that flips stage 4 merges an eligible account's low-scoring change after the delay with
  no other check of meaning; "only rejects" describes its output format, not its role
  (hypothesis:297, :324-325). Removing instruction files misses instructions in comments,
  docstrings, fixtures or Markdown. The lane reads every `guidance:` path named in a config the pull
  request can change (`internal/laneb/gather.go:39-48`; `design:853-854`).
* **Next step:** reword the amendment: "the model is the only check of behaviour; its pass is
  needed and never enough; it runs outside the pull request; failure, absence or a reject on any
  earlier head means not eligible." State what limits a false pass's damage and accept that risk by
  name. Guard the lane's guidance paths as a small change of its own.

### CO-12. Percentile thresholds change what can merge without a reviewed pull request, and authority is split too finely to fill (Major)

* **Dimension:** the threshold is undefined.
* **Round:** Round-1 unresolved (round-1 CO-17, CO-11, the case against Alt-F3).
* **Challenge:** "safest X%" (:314) per repository and source (:437-438): of which pull requests,
  over what window, is unstated; recomputed as pull requests arrive, the qualifying score moves daily
  with no pull request, against :300-302, :451 and G9 (`design:156-158`). A burst of large pull
  requests from one agent moves its own small one's cut-off; at 3 a week, 5% means nothing. OD11's
  per-source, per-class, per-repository grain means most cells never reach 3 divided by the target
  (brief1:428-438).
* **Next step:** absolute cut-offs in the policy file chosen at refit from the replay, changed only
  by pull request, with the matching percentile reported. Grant at one level, organisation by class
  (round-1 L-G); sources may only tighten. Add the volume table.

### CO-13. Day one is ambiguous: either nothing merges, or a language model alone judges the change (Major)

* **Dimension:** what to expect on installation.
* **Round:** Round-1 unresolved in part (round-1 CO-10).
* **Challenge:** "only if it passes every stage" (hypothesis:294-295, :307) clashes with day one's
  shadow score (:432-434). If a shadow stage 3 blocks, nothing merges; if skipped, an uncalibrated
  model is the only check of behaviour, and the record is "clean" only because no incident data
  exists (A4, :256-259). Docs-only runs through native settings (`design:499-518`), giving two
  unreviewed paths with different author rules.
* **Next step:** one sentence on what merges unreviewed on day one and on what evidence;
  recommended: docs-only through native settings, nothing through the funnel, stages 3 and 4 in
  shadow. A clean record needs a minimum span of release-record data. Say whether docs-only sits
  inside or beside the funnel.

### CO-14. Core terms are undefined or used two ways (Major)

* **Dimension:** terms.
* **Round:** Round-1 unresolved (round-1 CO-22; brief1:508-516); several clashes are new.
* **Challenge:** "source" is an account, an agent, a threshold level and, in round 1, a row's
  origin. "Eligible" and "qualify" mix stage-1 passing, "would qualify" and the design's "qualify"
  (`design:222`). "Shadow" is a row flag, an authority phase, the prior's role, the day-one score,
  the gate's 4-week trial and GreenLight's downgraded verdict. "Record", "ledger" and "store" each
  have several meanings. "Policy file" seems to include CODEOWNERS and holds the never-allowlist,
  table, thresholds and stage-4 policy; is it `.review/merge-policy.yaml` (`design:659-662`)? "Model
  reviewer" means stage 4 and also the existing lane. "Safest" clashes with "does not mean the change
  is safe" (`internal/reporters/risk.go:27`). "Landing" is a pre-merge hold and a post-merge hold.
  "Merge class" is a path allowlist and also an authority level, with no stage of its own.
* **Next step:** a Terms section before the funnel table, one meaning per word; rename clashes
  ("score cut-off", "gate shadow run", "pre-merge hold" against "deploy hold", "authority table",
  "change classifier"); replace "safest" with "lowest score".

### CO-15. The confidence number has disappeared without saying so, and the changed decisions are not listed (Major)

* **Dimension:** scope; recorded decisions.
* **Round:** Round-1 unresolved (round-1 CO-5, CO-13, CO-1's ADR-0039 part).
* **Challenge:** the requester asked for "risk and confidence numbers" (hypothesis:127-128); round
  2 uses "confidence" only for findings (:450). Beyond `design:902`, posting a score reverses
  ADR-0039's reasoning (`0039:71-72`); reading the store breaks the allowlist (`design:599-601`) and
  ADR-0016's read-only-cache limit (`0016:59-61`); the non-goal "Merging by risk score"
  (`design:175-177`) is dropped; per-person records go back on round 1.
* **Next step:** one line saying "confidence is replaced by X" (round-1 L-F: missing evidence means
  not eligible), told to the requester; a "Changes to recorded decisions" table like
  `design:942-948`.

### CO-16. The summary, the funnel table and the defaults disagree in ways that matter (Major)

* **Dimension:** internal consistency.
* **Round:** New in round 2.
* **Challenge:** who evaluates stage 3 (:329-330 against :349-351 and :485-486). OD16's veto
  (:532) appears in no stage, comes from the pull request's own workflow (`review.yml.tmpl:14-18`),
  and any secrets finding switches the lane off (`docs/adr/0012-...:27-29`), so a flagged fixture
  string removes the veto unless missing means not eligible. "The only writer" has five candidates
  (OD8, the recorder, the second job, the nightly recount, the training job). Stage 7 pauses "a
  source" (:299) or also the class and bars the pull request (:318). The delay is "a short window"
  (:299) or a staging run "for a set time" (:392-393). The reveal is per reviewer (:302-303) or at
  first review (:486-487). The summary omits the holdout and shadow verdicts.
* **Next step:** rewrite the summary once the tables settle, and add a jobs table: trigger,
  identity, reads, writes, and who can change each.

### CO-17. The rules give people reasons to stop producing the data the design needs (Major)

* **Dimension:** incentives.
* **Round:** New in round 2.
* **Challenge:** "agent signs may only tighten" (:373-374), so teams will strip trailers and branch
  prefixes and the agent-or-person context disappears. A new bot account has no record while a
  personal account qualifies at once, so agents stay on personal accounts, against :375-376.
  Tripwires fire on reverts, rollbacks and incidents (:318); fixing forward, which agents do by
  default, never trips them.
* **Next step:** never tighten on an agent sign alone; tighten on each bot's measured record. Let a
  new bot inherit its accountable person's record for a trial. Make an audited fix-forward pause the
  class until a person looks.

### CO-18. Using the staging run as the landing delay is a different mechanism, and it holds everyone's deploys (Major)

* **Dimension:** deploys of both kinds.
* **Round:** New in round 2.
* **Challenge:** the staging version (:391-394) comes after merge, so stopping means a revert, and
  production follows `main` (:149), so holding one merge holds every later one. In batched
  repositories an unreviewed merge "waits for the next release like any other" (:393-394), which is
  no delay; whether the pre-merge hold applies there is unstated. Whether a weak batch label trips
  stage 7, and what "failure on staging" means (:389-390), are unstated.
* **Next step:** keep stage 6 for the pre-merge hold. Name the staging rule "deploy hold" with its
  own cost: what it holds, how long, who releases it. State the tripwire rule for weak labels, for
  example pause the class until a person attributes the event within N hours.

### CO-19. "Up to date with the base branch" plus a verdict per head may mean busy repositories never merge anything (Major)

* **Dimension:** will my pull request ever merge.
* **Round:** New in round 2.
* **Challenge:** stage 5 requires an up-to-date branch (:316); updating creates a new head
  (unverified for every method); stages 3 and 4 run per head (:334-335) and stage 6 withdraws on a
  push (:317). The design carries approvals over base-only updates (`design:640-645`); round 2 has
  no such rule. At 100 a week every move of `main` restarts every hold and reruns the classifier. A
  timer ending is not an event (`design:630-632`).
* **Next step:** reuse the carry-over rule: a base-only update keeps stage 3 and 4 results if the
  pull request's own patch is unchanged, and the hold counts from the first pass. Name the job that
  reruns the gate when a hold ends.

### CO-20. The public prior "never grants" yet shapes the model that does, and its test cannot pass where it matters (Major)

* **Dimension:** contradiction; cost.
* **Round:** Round-1 partly resolved (licence and outcome labels, hypothesis:405-410); the rest is
  new.
* **Challenge:** the organisation model is "pulled towards" the prior (:416-417) and is stage 3,
  which grants; how a lookup table is pulled towards a prior is unstated. The test must "beat both on
  low-volume repositories" (:420-421), where with about 1 severe failure in 467 (`baseline:46`) it
  has almost no power. "Beats" and the bands are undefined. The labels are after review. The cost is
  "not estimated".
* **Next step:** say whether stage 3 ever uses the prior. Write the test with a metric, a margin and
  a minimum number of failures, and do not ship if that count cannot be reached. Compare against the
  size-and-path rule first. Build the AIDev pipeline only when a quiet repository needs stage 3.

### CO-21. Without an App, a person still cannot tell a genuine pass from a forged one, or learn why a pull request did not merge (Major)

* **Dimension:** the authority path; actionable messages.
* **Round:** Round-1 unresolved (B1; round-1 CO-3 on Q7, CO-20 on "why").
* **Challenge:** reading a cloud store needs a credential, breaking the allowlist
  (`design:599-601`) and round 1's "the merge decision never reads the store" (brief1:541). Anyone
  with write roles on the project can write a row that looks genuine; who holds them is unstated
  (unverified). What is left of Q7 (`design:285-286`) is not listed. With stages 3 and 4 and the
  holdout hidden, held-out, stage-3 and stage-1 rejections must show the same message, so "why
  didn't it merge?" has no answer: Alt-1's "why 0.31" again (`design:716-717`), with the maintainer
  as help desk.
* **Next step:** list what is left of Q7 as numbered items. Show reasons for stages 1, 2, 5 and 6;
  report stages 3 and 4 and the holdout as one reason, "needs a person". Name the cloud roles that
  can write rows and test that a change to a row is noticed (for example a write-once bucket,
  unverified).

### CO-22. Smaller gaps (Nit)

* **Dimension:** understanding.
* **Round:** New in round 2.
* **Challenge:** "whether a reviewer saw them is recorded" (:491-492): GitHub records no views,
  only labels present when a review was submitted. "Report a wrong verdict" issues (:495-496): no
  triager named, the issue shows the verdict to everyone, and ADR-0024's "a request nobody grants
  twice" applies (`0024:90-91`). The agent register's format, editor and handling of a departing
  person are unstated. "Rejection rate", "lookback window", "a set number of files", "N weeks" and
  "a fixed share" have no defaults. :450 tracks resolution "by whom", but `metrics` reads only
  whether a thread is resolved (`cmd/reviewer/metrics.go:179-188`).
* **Next step:** fix in the next draft.

**Round-1 blockers (comprehension).** B1 partly (the gate reads a cloud store; percentiles move;
G7 not run). B2 partly (the table is public; the hold needs visibility; the trigger cannot be
detected; no ADR replaces ADR-0039). B3 partly (history cap; OD16's veto from the pull request's
workflow; agents under people's accounts). B4 partly (no target sheet; no holdout metric;
severe-only base rate undetectable). B5 open. B6 open.

**Order of work (comprehension).** 1: no code: Q1 team case, G7 and Q4, PR-60, target sheet with
holdout yield. 2: Terms and a what-each-person-sees table; settle CO-1 and CO-2 on paper. 3: guard
the existing lane. 4: read-only release listing. 5: stage 4 in shadow only, three runs a head,
shown to nobody, weekly maintainer report on agreement, split votes and cost. 6: rule classes
through `merge-gate` after Q4, with stage-2 exclusions and a visible pre-merge hold. 7: stage 1 for
bot accounts, then the score table with absolute cut-offs and refit pull requests, the prior last.

---

## egm-implementation-readiness (Implementation Readiness Brainstormer)

Read in full: the persona and its standard, hypothesis, lessons, inventory, round-1 brief,
baseline, 13 ADRs, `internal/risk/*`, `laneb/categories.go`, `laneb/gather.go`, `fingerprint.go`,
`reporters/risk.go`, two installer templates, `action.yml`, `main.tf`, `deploy/gcp/README.md`.
Read in part: the design, the round-1 readiness findings, `riskcmd.go`, `outcomes.go`,
`metrics.go`, `laneb/review.go`, `invalidate.go`, `codeowners.go`, `config/load.go`, `ghclient`,
`model/clisub.go`, the GreenLight copy (searched; untrusted).

### IR-1. No document says which job computes each stage, where the result lives, or what the gate re-checks (Blocker)

* **Dimension:** architecture boundary; fit with the gate's allowlist and budget.
* **Round:** Round-1 unresolved (B1, round-1 IR-1), narrowed but with a new contradiction.
* **Challenge:** the gate evaluates the table "with lookups and addition" (hypothesis:327-330) and
  also passes by reading the recorder's row (:346-351). Stage 1 reads counts "from the store"
  (:312); stage 3's features include reach and "the source's record" (:314). If the gate computes
  stage 3, it needs `internal/risk`, which imports `codeowners`, `scip` and yaml
  (`internal/risk/signals.go:10-11`, `reach.go:9`, `riskmap.go:13`), outside the allowlist
  (`design:599-601,1277-1279`); reach downloads up to 128 MiB (`cmd/reviewer/riskcmd.go:43`) against
  60 seconds and about 6 calls (`design:913-916`); history alone is up to 20 calls. If the recorder
  computes it, "the gate evaluates" is false and the score is as fresh as the last scan. Stages 5
  and 6 can only be judged at merge time.
* **Next step:** write a stage-ownership table first (producer, inputs, trigger, binding, store,
  gate re-check). Proposed default: the recorder computes stages 1 to 4 for (head, merge base,
  policy SHA) and stores the feature vector; the gate reads the record for exactly that tuple,
  re-evaluates the table on the stored vector in a new stdlib-only package (for example
  `internal/scoretable`), and evaluates stages 5 to 7 live at 3 to 5 more calls. Amend
  `design:902` and the allowlist by ADR from 0045 (0041 to 0044 are reserved, `design:948`). Reach
  stays out of every feature the gate reads.

### IR-2. "The recording job is the only writer" has no mechanism, no identity and no chosen store (Blocker)

* **Dimension:** credentials; authority; Q7.
* **Round:** Round-1 unresolved (round-1 IR-12, B3); the gate's read path is new.
* **Challenge:** OD6 puts the store in a separate project. GreenLight's source writes rows with the
  scan workflow's identity token, then copies them to its database, with App and database secrets
  from a cloud secret store: infrastructure this design lacks. No workload identity exists
  (`deploy/gcp/main.tf:80-83`). A same-repository pull request workflow can request
  `id-token: write` and `actions: write` and so could dispatch the recorder on the default branch
  (unverified). Owner or Storage Admin holders can write any object (`deploy/gcp/README.md:35-38`).
  The gate would need `id-token: write` in a pinned required workflow (unverified) and HTTP calls
  from a binary with no cloud SDK and no URLs (ADR-0028, ADR-0004; `client.go:5-10`). Of Q7, stage
  records are covered at best; G11 records still go to a forgeable comment and expiring summaries
  (`design:681-687`).
* **Next step:** choose and sandbox-test one option. (A) GitHub only: the record is an artifact of
  the recorder's run, accepted only if the run's path is the pinned recorder, event `schedule` or
  `workflow_dispatch`, branch the default branch and conclusion success; `WorkflowRun` lacks the
  branch field (`internal/ghclient/stream.go:141-155`). (B) Cloud: one write identity per repository
  bound to repository ID, default ref, recorder workflow ref and event; a separate read-only identity
  for the gate; bucket versioning and retention lock; each record signed with a key whose public half
  is in the base-commit policy file, so bucket write access cannot forge a pass. Either way, a
  G7-style test that a pull request workflow cannot produce an accepted record, and a decision on
  where G11 records live.

### IR-3. Stage 1 cannot be computed with the first path's credentials, and it contradicts OD9 (Blocker)

* **Dimension:** feasibility; privacy; fit with Part 2.
* **Round:** New in round 2; conflicts with round-1 consensus 7 and round-1 IR-8.
* **Challenge:** the rule needs CODEOWNERS at the base (a parser exists, `codeowners.go:185`) and
  team memberships, which no `ghclient` method reads (`client.go:253-472`, `stream.go`); a token's
  read is unverified; the App is slow. The Q1 team case is untested (`design:263-268`;
  `baseline:166-168,176-177`). Code-owner review's state under the gate is unspecified
  (`design:668-670`): on, the funnel reaches only unowned paths unless the team case passes; off,
  stage 1 must reproduce code-owner enforcement exactly. "The person's record" (:312, :368-370) is a
  defect rate per engineer against OD9 (:526) and round 1's agreement; `outcomes` has no author
  column (`cmd/reviewer/outcomes.go:1244-1246`).
* **Next step:** sandbox the Q1 team case and a `GITHUB_TOKEN` team read. If the read fails, a
  reviewed `accountable:` map (login to teams) in the base-commit policy with a person-run drift
  check, or defer stage 1 to the App. Decide code-owner review's state under the gate. Settle OD9
  explicitly: a yes/no eligibility computed and not stored, or records for bot accounts only with
  person accounts at the strictest threshold.

### IR-4. Re-evaluation triggers, the landing delay's behaviour and the API cost are unspecified (Major)

* **Dimension:** triggers and latency; rollout.
* **Round:** New in round 2; the cost part continues round-1 IR-16.
* **Challenge:** stage 4 depends on a scan that runs every 5 minutes at best, can lag, and is
  disabled in inactive repositories (unverified). "Up to date" forces an update after every merge
  (`design:672-675`), making a new head. Open: do stage 3 and 4 results carry over a base-only
  update (approvals do, `design:640-645`)? Does the delay restart (a restarting 24-hour timer never
  ends at 100 merges a week)? Who wakes the gate when the delay ends (events are a doorbell,
  `design:630-632`; a waiting gate may disable auto-merge, `:624-625`)? What and whose is the veto?
  About 30 reads per (head, base) (`riskcmd.go:33`, `:299-334`) across about 300 heads a week plus
  base moves is tens of thousands of calls a week per busy repository against about 1,000 an hour
  (unverified); each stage-4 re-run is a model call.
* **Next step:** specify triggers (scan for new heads; base moves re-run only stages whose inputs
  changed; stage 4 carries over when base...A and base...head patches match); store the delay's
  start on the patch identity; the scan re-dispatches the gate (name and test the permission); the
  veto is a "changes requested" review by any writer, or one named label read from the timeline with
  its actor; an API budget per scan measured by a dry run on one team repository.

### IR-5. How the table reaches many repositories, who the training job runs as, and the policy file's new schema are missing (Major)

* **Dimension:** schema migration; rollout across repositories.
* **Round:** New in round 2; continues round-1 IR-17.
* **Challenge:** one organisation model (hypothesis:435-438) must live in every repository's policy
  file (:328-329), so one refit is N pull requests and repositories run different versions
  mid-rollout. The training job needs `contents: write` and `pull-requests: write` in every
  repository, which Alt-5, Alt-6 (`design:750-765`) and round-1 IR-17 rule out without an App. The
  policy decoder is strict (`design:1264-1266`), so new keys make pinned older gates fail closed and
  every class stops. Percentiles need a cut-off fixed at fit time or a live store read; neither is
  stated. EBMs fit interaction terms by default (unverified); the contents API refuses files over 1
  MB (`client.go:435-438`).
* **Next step:** policy `version: 2` with the table in its own file (for example
  `.review/score-table.json`) whose hash the policy names, carrying feature names, bin edges,
  scores, intercept, a cut-off in score units per (repository, source), minimum counts and the hash
  G9 and G11 cite; no interaction terms in version 1; a size cap; unknown versions fail closed with a
  reason code. Distribution: a person runs a local command that opens per-repository refit pull
  requests, or one central policy repository the gate reads. Say who reviews each refit.

### IR-6. Exact replay needs stored feature vectors; the classifier replay has no cost, sample or decision rule (Major)

* **Dimension:** validation; cost.
* **Round:** New in round 2; continues round-1 IR-3, IR-6, IR-7.
* **Challenge:** replay is exact only if decision-time inputs were kept (lessons:178-180);
  recomputing differs (`risk/history` from the clock, `riskcmd.go:319`; expiring index artifacts,
  `:439-440`; nightly counts) and costs about 30 calls a pull request. GreenLight's pattern is up to
  6,000 runs; at 100 a week over 12 weeks, 240 x 2 x 3 = 1,440. No token figure exists, so cost and
  run time cannot be estimated. If the provider's model changes between runs, the old arm's
  disagreements come from the model. What a reviewer does with N disagreements, what "N weeks" means
  and how pull requests are sampled are unstated.
* **Next step:** store per head the feature vector, table hash and score, and for the classifier
  the input hash, model ID, prompt hash, category-table hash and verdict. Score replay re-evaluates
  stored vectors (no API calls, exact). Classifier replay: a stratified sample (every past `LAND`,
  every holdout pull request with a human verdict, a random 10%, up to a cap), three runs with the
  model ID pinned in both arms, with a stated token and hour budget. A written rule: a newly `LAND`
  pull request that a human review changed blocks approval; same-policy flips above X% mark the
  policy unstable.

### IR-7. Sealing with an input hash does not seal the output, and the reveal becomes an oracle (Major)

* **Dimension:** label integrity; gaming.
* **Round:** Round-1 unresolved (B2, round-1 IR-4); the mechanism is new.
* **Challenge:** a hash of inputs proves which inputs were used, not when the output was fixed; the
  table gives the same score anyway, and a classifier re-run gives a different verdict under the
  same hash. Trust comes from a write time the reviewer cannot change (IR-2) or a commitment made
  before review. "After the first human review" needs a trigger; `pull_request_review` probably runs
  the pull request's workflow (`design:801-803`), so the scan must do it, with its latency. Once one
  head is revealed every later head is too, so the author's agent can push variants and read each
  verdict. An agent can trigger the reveal through a person's account (`outcomes.go:388`).
* **Next step:** commit and reveal: at computation time store `H(salt‖score‖verdict‖input-hash)`
  with a random per-record salt, never from a repository secret; reveal values and salt later. Once
  any head is revealed, by review or early request, the pull request is ineligible for every later
  head. Reveal only on a review by a non-author writer, recording their account type.

### IR-8. The table is public in the repository, so only the stage-4 verdict and holdout membership can be hidden (Major)

* **Dimension:** blinding; holdout.
* **Round:** New in round 2.
* **Challenge:** table, thresholds, register and exclusions sit in the policy file (:312-314,
  :328-329); stage 3's features can be computed from the pull request, so the "hidden" score
  (:485, :489-490) is not, and an agent can optimise against it. Since stages 1 to 3 are computable,
  a pull request that ought to qualify and still waits is probably held out. The gate's `pending`
  reason code (`design:620`) separates "waiting: landing delay" from "waiting: no approval". A
  holdout salted with a repository secret can be read by same-repository pull request workflows
  (round-1 IR-4; unverified for required workflows).
* **Next step:** claim blinding only for the stage-4 verdict and holdout membership. Assign the
  holdout once per pull request at the first evaluation where stages 1 to 3 pass, before stage 4,
  from randomness stored in the record. Make holdout pull requests identical to ineligible ones in
  every public output. State the remaining leak and size the holdout with it in mind.

### IR-9. Stage 4's runtime shape is not chosen, and the existing model plumbing would load the pull request's instructions (Major)

* **Dimension:** feasibility; security.
* **Round:** New in round 2.
* **Challenge:** stage 4 copies GreenLight's agent reading a checkout (hypothesis:341-343;
  lessons:81,90-93); this repository's lane is a single completion over an assembled diff
  (`internal/laneb/review.go:84-94`) with eight risk categories and no safe ones
  (`categories.go:39-82`). The `claude-code` provider runs with no working directory set
  (`internal/model/clisub.go:56-62,91`), so the CLI may load `CLAUDE.md` and `.claude/` settings from
  the checkout (unverified); guidance paths come from the head's config (`design:853-854`;
  `gather.go:39-47`). ADR-0012's abort rule is not mentioned. ADR-0018 exists so nothing from a pull
  request runs beside secrets, yet the model job holds a key next to an untrusted checkout. No model
  ID, effort, timeout or token budget is given, with shadow runs on every head (:453-456).
* **Next step:** choose (a) a single completion on the diff plus base-side context the job fetches
  itself, no checkout and no tools, reusing `internal/model`, or (b) an agent CLI step with
  read-only tools, no shell, a working directory outside the checkout, settings and memory loading
  off, and the key scoped to that step. Run the secrets scan first; a failed scan records "no
  verdict". A safe-category table beside `categories.go` and a closed reason list, each held by a
  test. State cost per run and per week. Separately: a neutral working directory in `clisub.go` and
  guidance read from the base commit.

### IR-10. The tripwire's pause state has no home and no writer (Major)

* **Dimension:** state; failure semantics.
* **Round:** New in round 2.
* **Challenge:** the pause is written without review and read at every decision, outside the policy
  file (:318). The design's only out-of-band switch is a manual repository variable
  (`design:359,676`); a workflow writing it needs a permission neither job holds (unverified).
  "Linked" needs a window and an attribution source, and tripping on a batch set would pause many
  sources at once (:386-388). A merged pull request cannot merge again; relands are new pull requests
  and nothing detects them. Passes already posted can merge until a sweep runs (`design:676-679`).
* **Next step:** pause rows in the record store, written by the recorder, read in one call, keyed by
  source and class with cause and time; re-enabling is a policy pull request naming the pause ID.
  Trip automatically only on a revert or rollback naming the pull request, or a single-pull-request
  deploy; set-level events open an issue for a person. Start the sweep when a tripwire fires. Define
  a reland or drop that clause.

### IR-11. Deploy records for both kinds, the staging hold and attribution cannot be built from what is written (Major)

* **Dimension:** release record; changes to the team's deploy workflows.
* **Round:** Round-1 unresolved (round-1 IR-20, IR-21); the staging part is new.
* **Challenge:** OD12 picks GitHub deployments and OD18 defers the event shape to a sibling this
  brief depends on. A deployment record exists only when a job names an environment (unverified),
  and a manual batched deploy may run outside Actions. The commits-between-refs read does not exist
  (`Compare` returns only the merge base, `stream.go:122-138`; `CompareFiles` stops at 300 files,
  `client.go:374-395`; commit lookups are capped at 200 a run, `outcomes.go:644`). The staging hold
  acts after merge, is a pipeline gate, and holds every later merge. The deploy job must learn which
  merges were unreviewed from a trusted record (IR-2). "Staging failure" has no source (no error
  monitoring, hypothesis:154-157). Set labels have no training treatment.
* **Next step:** write the deploy contract here: every deploy job, automated or manual, runs one
  shared step that creates a deployment and status (environment, SHA, run link); manual deploys
  outside Actions call it or are out of scope. A paged, capped `CompareCommits(base, head)`. Rename
  the soak "production hold", give it to the pipeline (OD19), have it read the gate's decision
  records, and state its head-of-line cost. A closed list of staging events. Exclude set-only labels
  from training until resolved.

### IR-12. Most of the numbers the funnel needs are missing (Major)

* **Dimension:** actionability.
* **Round:** New in round 2; continues round-1 IR-3.
* **Challenge:** given: the 14-day fix-forward window, three replay runs, RADAR's 5% to 25% band
  (a reference, not a team value), and existing values (40 files, 180 days, the 30-item audit at
  90%). Missing: stage 1's lookback, revert and rejection limits (and what a rejection is) and
  minimum count; stage 2's file and line limits; stage 3's X% and the minimum history for a
  repository's own adjustment; stage 4's model, timeout, categories and reasons; stage 6's delay and
  staging time; stage 7's "linked" window; the holdout share; N weeks of replay and the classifier's
  sample; refit cadence; daily caps per source (RADAR has them, lessons:30); the miss-rate target per
  class.
* **Next step:** a defaults table: each number's starting value, unit, and whether it changes by
  policy pull request or in code. Derive the holdout share and minimum counts from round 1's case
  table (brief1:428-438).

### IR-13. The record store still has no data model, and now pinned gates read it (Blocker)

* **Dimension:** schema; migration.
* **Round:** Round-1 unresolved (B5; round-1 IR-5, IR-6).
* **Challenge:** round 2 adds stage results per (head, base, policy), feature vectors, sealed
  scores and commitments, reveal events, holdout assignments with probability, delay starts and veto
  events, pauses, agent-register snapshots, per-run classifier verdicts, deploys and events
  (hypothesis:346-351, :453-460, :483-498, :518-535). OD7 lists contents without keys, versions or
  as-of times. Once a pinned gate reads records the format freezes, as the comment marker did
  (ADR-0016:42-43; `internal/fingerprint/fingerprint.go:53`). Without as-of values, training leaks
  future outcomes.
* **Next step:** one schema per kind before the recorder ships; every row carries
  `schema_version`, producer (binary version, workflow path, run ID, attempt), `observed_at`,
  `valid_as_of`, numeric repository ID, source tier, and for labels `replaces` and `final`. The gate
  reads only one `stage_result` kind with a strict decoder and fails closed on an unknown version.
  Golden tests. Readers accept versions N and N-1.

### IR-14. The training pipeline is new infrastructure with no specification (Major)

* **Dimension:** build scope; dependencies.
* **Round:** Round-1 unresolved (round-1 IR-18, IR-7).
* **Challenge:** EBM fitting is a Python library (lessons:135-141); this repository is Go with a
  two-module inventory (`client.go:8-10`, ADR-0028) and licence checks in `make check`. Unspecified:
  where training runs and as whom; how holdout and shadow rows are weighted against reviewed-only
  labels; how the one-way constraint is tested (`monotonize` after fitting, with no test); how the
  per-repository adjustment and the AIDev prior combine (EBMs have no native prior, yet "pulled
  towards"); where the 180-day window is anchored for backfill (`riskcmd.go:319`).
* **Next step:** training in its own directory or repository with its own toolchain and licence
  check; Go consumes only the JSON table. Inputs: stored feature vectors with labels final as of a
  cut-off. Outputs: the table and fit report. Tests: one-way property, determinism, round trip
  through the Go evaluator. Fix the history anchor before any backfill (one small pull request).

### IR-15. The AIDev prior's transfer test cannot pass or fail as written, and its cost is unknown (Major)

* **Dimension:** validation; cost against benefit.
* **Round:** New in round 2.
* **Challenge:** a quiet repository sees a handful of failures a year, so nothing separates three
  models there (:418-421). Metric, significance rule and band edges are undefined. The team's
  backfilled labels are after review (:424-425). The shared features are not listed; owner-group and
  history features need files public repositories may lack. Labelling 33,596 pull requests with
  `outcomes` needs blame across later pull requests in each repository (`outcomes.go:541-640`), "not
  estimated"; working from clones is cheaper but is a second labeller. Where it ships is undefined.
  It grants nothing.
* **Next step:** defer until stage 3 runs in shadow on team data and shows a measured gap on quiet
  repositories. Then pre-register the test: metric (for example recall of severe and minor failures
  at the chosen accept share), pooled across low-volume repositories, a minimum failure count, a
  time split, and "a null result means drop the prior". Measure API or clone cost on 500 pull
  requests first.

### IR-16. An injection that flips the model's veto goes unnoticed; the amendment needs testable wording (Major)

* **Dimension:** rules versus learning; the amendment.
* **Round:** New in round 2.
* **Challenge:** stage 4 is the only behaviour check (:322-325); stage 3's features are not text,
  so injection cannot move them. A flip to `LAND` leaves rules plus a ranking, and nothing measures
  how much stage 4 was carrying. "Failure or absence means not eligible" (:356-359) covers errors,
  not a confident wrong pass.
* **Next step:** testable wording: "The gate makes no model call and imports no model package
  (import test unchanged). It reads a recorded verdict bound to head, base, policy, prompt hash and
  model ID. A missing, stale, unparseable or non-`clean` verdict means not eligible." Every refit and
  threshold pull request reports the share of pull requests passing stages 1 to 3 and 5 that stage 4
  rejects: the exposure to injection. Keep an injection corpus in the replay sample with expected
  verdict `NO_LAND`.

### IR-17. The recorded decisions round 2 changes, and compatibility with pinned binaries, are not listed (Nit)

* **Dimension:** migration and backward compatibility.
* **Round:** Round-1 unresolved (round-1 IR-9, IR-10, IR-19).
* **Challenge:** round 2 changes `design:902` and the allowlist (`:599-601`); the non-goal "merging
  by risk score" (`:175-177`); ADR-0039, whose revisit clause is this case (`:85-87`); ADR-0016 and
  ADR-0024; ADR-0009; ADR-0018 (`id-token: write`, `actions: write`); ADR-0012 (a new model call);
  and mirrors ADR-0022 (a safe-category table). The posted record's format is unspecified; reusing
  `<!-- rv:risk -->` or adding a `risk/` label breaks older binaries
  (`internal/reporters/risk.go:15,117-135`; `internal/risk/labels.go:14-16`).
* **Next step:** a supersession table from ADR-0045; a new marker (for example
  `<!-- rv:verdict -->`) in its own comment, never a `risk/` label; new settings in new files, never
  as keys in `.review/config.yaml` (`internal/config/load.go:72`).

### IR-18. "Day one" is a list of capabilities, not a dependency order (Major)

* **Dimension:** build order.
* **Round:** Round-1 unresolved (round-1 IR-24, B6).
* **Challenge:** day one lists stages 1, 2, 4, 5, 6 and 7 (:432-434), all of which need the gate
  (PR-61 to PR-66, waiting on Q4 and G7, `design:977,1004-1009`) and the record (IR-1, IR-2, IR-13).
  No order or sizes are given. PR-60 is still a pilot on repositories that are not the team's
  (`baseline:4-8,170-178`).
* **Next step:** see the order of work below.

**Round-1 blockers (readiness).** B1 partly (who computes the score; reach and store counts among
gate inputs; no ADR; Q4 and G7 assumed). B2 partly (public table; input-only seal; oracle reveal).
B3 partly (who produces stage-3 features; history cap; `outcomes` reading labels; one-way
constraints do not cover omission or splitting). B4 partly (OD1 and the holdout; no target sheet,
holdout share or per-class target). B5 open. B6 open.

**Order of work (readiness, with sizes).** 0: no code: PR-60 with audit; sandbox Q4 and G7, the Q1
team case, a team read, identity tokens in a required workflow; target-sheet numbers; how manual
deploys run. 1: model-lane guard (1 PR). 2: extend `reviewer outcomes` (2 PRs). 3: read-only
release listing plus a deploy-step template (2 PRs). 4: recorder v1 with schema and ADRs (3 to 4
PRs): stage 1 and 2 results, stage-3 feature vectors, CI copies, no model call, fails loudly. 5:
shadow change classifier with safe-category table and commit-and-reveal (3 PRs). 6: PR-61 to PR-66
plus rule stages reading the record (6 plus 3 PRs, after Q4), first class rules only, with a
holdout. 7: score table (about 5 PRs) only if step 6 leaves wanted coverage. 8: AIDev prior (2 to 3
PRs plus compute) only on a measured gap.

---

## egm-structural (Structural Integrity Brainstormer)

Read in full: the persona, five standards, hypothesis, lessons, inventory, round-1 brief,
baseline, 13 ADRs, `signals.go`, `labels.go`, `codeowners.go`, `reporters/risk.go`, `gather.go`,
`categories.go`, `action.yml`, `review.yml.tmpl`. Read in part: the design, the round-1 structural
findings, `riskcmd.go`, `outcomes.go`, `metrics.go`, `laneb/review.go`, `ghclient`,
`fingerprint.go`, `main.tf`, three GreenLight ledger migrations and its writer (searched).

### ST-1. The funnel quietly replaces the design's deny-by-default merge classes, and "day one" contradicts "every stage must pass" (Blocker)

* **Dimension:** internal consistency; recorded decisions.
* **Round:** New in round 2.
* **Challenge:** the design's gate qualifies a pull request only if one enabled class allows every
  changed file (`design:223-224,655`). Round 2's stage 2 is a deny list (hypothesis:313) and stage 3
  admits any non-excluded path among "the safest X%" (:314). "Merge class" survives only as a grain
  of authority (:439, :528) and a day-one feature (:432-433); no stage checks a class predicate. A
  stage that "lacks its input" sends to a person (:307-308), yet stage 3 is shadow on day one
  (:433-434): either nothing merges via the funnel on day one, or docs-only takes a second path that
  skips stages 3 and 4 and "every stage must pass" (:294-295, :307) is false. The test-only,
  comment-only, formatting-only, generated-code and inert-additive classes ruled out for stated
  reasons (`design:192-197`) come back through a low score, unnamed.
* **Next step:** write the funnel as Part 4's class path: each class is an allowlist predicate plus
  a declared set of required stages (docs-only: 1, 2, 5, 6, 7; a scored class such as `src/**` adds
  a stage-3 cut-off and a stage-4 pass). Deny-by-default holds and "day one" means classes needing no
  learned stage. Bring back each ruled-out class by name with the reason it is now acceptable.

### ST-2. Where stage 3 is computed, and what a stage record is keyed by, are stated three incompatible ways (Blocker)

* **Dimension:** data model; coupling.
* **Round:** Round-1 unresolved (B1; round-1 DES-1, CB-9, ST-1), in a new form.
* **Challenge:** the gate evaluates the table (:329-330); the recorder writes each result and the
  gate reads it (:348-352); scores are computed at push and stored (:485-487). The key is "a head
  commit" (:349) and "head, base and policy commit" (:316, :351-352). With up-to-date branches
  (`design:664-667,672-675`) every merge voids every push-time record under G9. Approvals carry over
  base-only updates (`design:640-645`); stage records do not, so stage 4 reruns after every merge as a
  fresh draw (:448). A gate computing features needs up to 20 history calls (`riskcmd.go:31-35`), a
  128 MiB index (`:43`) and store counts (:314), breaking the allowlist (`design:599-601`) and budget
  (`design:913-916`). Round 1's fix left reach out (brief1:127-128); round 2 puts it back.
* **Next step:** say once: the recorder computes every stage; the gate computes nothing and checks
  the key matches the current tuple. Key each record by repository ID, pull request, diff identity
  (base...head patches, compared as `design:642-643` does), base SHA, policy hash, table hash,
  classifier policy and model version. A stage-4 verdict carries over a base-only update when diff
  identity is unchanged; the recorder recomputes stage 3. Drop reach or read only the stored value.

### ST-3. The store becomes the merge authority with no stated writers, identities or read path; Q7 is moved, not answered (Blocker)

* **Dimension:** trust boundary; separation of concerns.
* **Round:** New in round 2; reverses round 1's contradiction I and L-A (brief1:541, :803-811).
* **Challenge:** round 1 converged on "the merge decision never reads the store"; round 2 makes a
  row the authority (:346-352) without naming the reversal. "The only writer" sits beside at least
  five writers: the per-repository collector (OD8), the verdict-checking job that "holds the
  credential that records it" (:338-340), the nightly per-account counts (:312, :449), which span
  repositories and so cannot come from a per-repository job, the automatic tripwire pause (:318),
  and the training job. Whether they share an identity, and whether the collector, which ingests
  author-shaped GitHub data, can write stage results, is unstated. The gate needs a federated
  identity distinguishable from a pull request's own workflow (unverified) and a cloud client outside
  its allowlist; neither exists. What is left of Q7 (`design:285-286`) is "who can write the store"
  plus where G11 records live (`design:162-165`).
* **Next step:** name the reversal. One create-only write identity per kind of record; only the
  recorder's identity writes stage results, bound to repository ID, default ref, recorder path and
  scheduled event (claim names unverified); the collector cannot write stage results. A read-only
  gate identity bound to the pinned workflow. A G7-style sandbox test that a pull request adding
  `id-token: write` can neither read nor write. Weigh a GitHub-only option: the recorder signs each
  record with a key only default-branch runs hold and publishes it on the pull request; the gate
  checks the signature against a public key in the base-commit policy file (unverified).

### ST-4. The ledger still has no data model, and round 2 adds about ten kinds of record to it (Blocker)

* **Dimension:** data model.
* **Round:** Round-1 unresolved (B5; round-1 ST-2, IR-5, IR-6).
* **Challenge:** OD7 (:524) gives no keys, writers, known-at times, final times or schema versions.
  New kinds: stage results; sealed scores and verdicts (:485-488); holdout assignments (:458-460);
  shadow flags (:453-455); exposure (:491-492); early-reveal requests (:493-494); wrong-verdict
  reports (:495-496); per-account count snapshots (:312); register versions; pauses and resumes
  (:318); refit reports and replay outputs (:470-478); deploys and events (:383-389). A holdout keyed
  per head lets a push draw again. "No default value" (:454) holds only in GreenLight's writer; its
  table defaults `shadow` to false, meaning authoritative. Without as-of snapshots, replay and stage
  1 include the judged pull request's own outcome. `clean` is provisional for 14 days
  (`outcomes.go:134`). GreenLight's ledger needed three hand-applied migrations, one a key change; a
  ledger written by many pinned binaries freezes sooner (ADR-0016:42-43).
* **Next step:** a sibling ledger-schema document before any writer, one table per kind with key,
  writer identity, when written, when final and what it supersedes. Required fields with no
  defaults: `shadow`, `producer`, `producer_version`, `schema_version`, `observed_at`,
  `valid_as_of`. Draw the holdout once per (repository ID, pull request) from a seeded hash at first
  eligibility. Every stage and G11 record names the count and register snapshots it used.

### ST-5. A hash of the inputs does not seal a score (Major)

* **Dimension:** data model; label integrity.
* **Round:** New in round 2.
* **Challenge:** it proves which inputs were used (:486-488), not that the output was fixed before
  review; the classifier varies anyway (:448). The real risk is a stored output being replaced,
  which a hash of inputs does not detect. Write time is evidence only if the store is append-only
  with a retention lock (unverified) and one job writes it (ST-3). Because of ST-2, one pull request
  has several sealed records, and which is revealed is unstated. In GreenLight the input hash is a
  land guard that detects a moved pull request (a G9 concern); the hypothesis merges the two.
* **Next step:** commit then reveal: at push time post the same kind of commitment on every pull
  request, H(score ‖ verdict ‖ table hash ‖ classifier version ‖ input hash ‖ random nonce), so it
  leaks nothing; at reveal post the values. Keep a separate input hash as the G9 land guard. Trust a
  commitment only when it matches the store row, since every workflow posts as the same bot
  (`riskcmd.go:486-513`).

### ST-6. Blinding leaks through the funnel's visible actions, and "after the first human review" is the wrong trigger (Major)

* **Dimension:** label integrity.
* **Round:** Round-1 unresolved in part (B2), through new mechanisms.
* **Challenge:** stage 6's window must be visible (:317) and the release listing marks unreviewed
  merges (:394), so every eligible non-holdout pull request is visibly eligible; stages 1 and 2 are
  rules over visible facts and the `risk/` labels stay visible (:491). A holdout reads as "looks
  eligible, did not land", against :497-498. Posting after each review teaches reviewers within
  weeks what is eligible (likely in a team of ten; unverified). An agent under a person's account can
  give the "first human review"; a comment-only drive-by reveals before the deciding review; a
  review-triggered workflow probably runs the pull request's own file (`design:802-803`, unverified).
  "Whether a reviewer saw them" (:492) cannot be measured.
* **Next step:** exposure is "labels present when the review was submitted", from timeline events.
  Reveal at merge or close, or after the deciding review (approval or changes requested by someone
  who can approve), posted by the scheduled recorder. Treat the whole shadow period as a 100%
  holdout. Once landing is live, record that blinding is partial and compare changes-requested rates
  on holdout pull requests with matched ineligible ones.

### ST-7. Stage 1 needs reads and identities that do not exist, and its CODEOWNERS rule is untested exactly where it applies (Major)

* **Dimension:** coupling; dependence on unverified GitHub behaviour.
* **Round:** New in round 2; also round-1 B6 (the team-owner case).
* **Challenge:** `codeowners` returns owners as written (`codeowners.go:183-191`) and `ghclient` has
  no team or permission read; a token's team read is unverified, so stage 1 may need an App (slow,
  :287-288) or a machine-user token (rejected, `design:760-765`). The team-includes-author case
  (`baseline:167-168`, `design:932`) is stage 1's normal case. Whether native code-owner review stays
  on is unstated (`design:664-670`): on, it blocks every owned-path funnel pass; off, the native
  backstop is gone. With `* @team` in a team of ten, the path test admits everyone.
* **Next step:** a person generates, and a pull request reviews, a map from each accountable person
  to paths they can approve, in the base-commit policy file. Run the Q1 team case. State the ruleset
  the funnel runs under (`design:695`) and what replaces code-owner review for scored classes.

### ST-8. Per-person records in stage 1 contradict OD9 and a point all seven round-1 lenses agreed on (Major)

* **Dimension:** internal consistency; personal data.
* **Round:** New in round 2.
* **Challenge:** stage 1 "holds the person to their own record" (:312, :368-370) and the loop counts
  "per accountable person's agents" (:449), against OD9 (:526) and brief1:73-74. A per-account revert
  rate in a team of ten is a per-engineer defect rate. With keyed hashes, the recorder or the gate
  must hold the key, which puts it on the merge path.
* **Next step:** either name the reversal (ADR, data owner, retention, who reads the table), or
  grant scored authority only per source (a bot account or register entry with its own record);
  person accounts get rule classes only, and separate bot accounts become the price of a scored
  threshold, not merely "encouraged".

### ST-9. "Can only reject" holds for one pull request but not for the policy; stage 4 is the only content check, and it can be re-rolled (Major)

* **Dimension:** rules versus learning; gaming.
* **Round:** New in round 2.
* **Challenge:** only stage 4 reads what code does (:323-324). Thresholds widen on funnel evidence
  (:439-441, :451) that includes stage 4's filtering, so an injected stage-4 pass admits everything
  the widened threshold admits. Verdicts vary (:448), stage 4 reruns on every head and base move
  (ST-2), and the landing window shows the outcome, so an author can push empty commits until a run
  passes. RADAR's daily caps (lessons:30,153-156) are dropped. The amendment (:358) is in tension
  with the non-goal and Alt-3, "the model lane may veto and never approve"
  (`design:178-181,736-738`): a stage-4 pass is a necessary condition resting on the pull request's
  own content.
* **Next step:** accept the amendment only with: a stated safety floor for the funnel with stage 4
  always passing, every widening justified by a replay of that funnel; verdicts that stick (a reject
  stands until the diff identity changes materially, or k of n passes); daily caps per source in
  stage 1; an ADR clause that a stage-4 pass is never evidence for widening stage 3.

### ST-10. Percentile thresholds and miss-rate targets are two different controls, and the hypothesis uses both (Major)

* **Dimension:** internal consistency.
* **Round:** New in round 2; touches B1 and B4.
* **Challenge:** stage 3 admits "the safest X%" (:314, :437-438) while OD1 sets a miss-rate target
  per class (:519). A percentile admits a fixed share whatever the absolute risk, rests on a handful
  of points in a quiet repository, changes what can merge without review if rolling (B1 again), and
  moves when an author floods a repository.
* **Next step:** a fixed score cut-off per (class, volume band, source) in the policy file, derived
  from a percentile at refit and checked against the miss-rate bound, changed only by reviewed pull
  request; percentiles stay as a report.

### ST-11. One organisation-wide model does not fit one policy file per repository: each refit becomes N pull requests (Major)

* **Dimension:** coupling; maintenance surface.
* **Round:** New in round 2.
* **Challenge:** OD11 fits one organisation model (:528), OD3 puts its table in the policy file
  (:522), and the design keeps one `.review/merge-policy.yaml` per repository (`design:841-848`), with
  a per-repository register (:312): one pull request, replay and review per repository per refit,
  and drifting registers. Generated tables inside hand-written YAML make refit diffs unreadable. A
  training job that opens pull requests needs to push branches, which `write.go:13-28` and ADR-0018
  (`0018:32-33`) rule out.
* **Next step:** the generated table in its own hashed file; one canonical organisation table kept
  outside this repository (ADR-0010), with each repository's policy pinning its hash; review the
  refit once on the table and batch the mechanical hash bumps; name the identity that opens them and
  record the ADR-0018 change.

### ST-12. The refit report's main numbers have no defined source of labels, and the "replay" is not a replay (Major)

* **Dimension:** label integrity; data model.
* **Round:** Round-1 unresolved in part (B4).
* **Challenge:** "the miss rate among accepted pull requests with its upper bound" (:472-473) needs
  labels for unreviewed outcomes: history has only after-review outcomes (:459-460), holdout labels
  exist only once eligible pull requests do, and severe failures are rare (1 in 467,
  `baseline:46`). OD1's miss rate is in severe failures while the holdout produces review verdicts
  (:458-460), so the holdout does not measure the target's quantity. A replay "by the same rules the
  gate runs" (:480-481) needs past counts, register, CODEOWNERS and policy as they were (ST-4).
  Replaying the classifier under today's model shows what it would say now. Repeated runs have no
  cost; disagreements have no handling.
* **Next step:** the report names the label tier and window behind each number and names the
  blinded holdout review verdict as the certifying quantity (brief1:216-218). Replay only over ledger
  snapshots; mark older rows approximate. A fixed classifier replay budget (for example 100 x 3 runs
  x 2 policies). If a holdout review or outcome marks any newly qualifying pull request bad, the refit
  is blocked unless explained.

### ST-13. The landing delay is defined twice, and the tripwire's "linked" is undefined for batched releases (Major)

* **Dimension:** separation of concerns.
* **Round:** New in round 2.
* **Challenge:** stage 6 is pre-merge (:317); the deploy section makes it a production hold
  (:391-393), a pipeline control against OD13 (:530), OD19 (:534) and ADR-0018:32-33, holding every
  later merge. "Linked to an unreviewed merge" (:318) is a weak label against a set (:386-388): as
  "a suspect", one incident pauses every source in a batch; as "attributed", the tripwire waits for a
  person, against "tripwires do not wait" (:462). Staging failure is undefined.
* **Next step:** stage 6 pre-merge only; deploy holds go to the release-record sibling (OD18) as an
  optional pipeline feature. Define "linked" as "in the suspect set of a deploy with a severe
  event", pausing until attributed (fails safe), and state the expected pause rate at the team's
  batch sizes.

### ST-14. Pause, resume, kill switch, holdout and policy live in four places with no state machine (Major)

* **Dimension:** brittle state; coupling.
* **Round:** New in round 2 (round-1 ST-18 in part).
* **Challenge:** the gate would read the base-commit policy file, a repository variable (kill
  switch, `design:676`), the store (records, pauses, holdout, counts) and the GitHub API. A pause is
  automatic in the store and its resume is a pull request in the policy file (:318); which wins is
  undefined, and an old re-enable could cancel a newer pause.
* **Next step:** one state machine per (source, class, repository): shadow, narrow, wide, paused,
  each transition naming its writer. A pause is an append-only event keyed by its incident; a resume
  is a policy entry naming the pause events it clears; the gate passes only if every pause is
  cleared.

### ST-15. Inputs the author, or the author's agent, can still shape (Major)

* **Dimension:** trust boundary.
* **Round:** Round-1 unresolved in part (B3; round-1 CB-1, IR-15, IC-4).
* **Challenge:** stage 2 excludes `risk/data` and `risk/review-config` (:313) without saying whether
  it reads labels, which anyone with triage access can set (`0039:55-57`) and `outcomes` reads as is
  (`outcomes.go:307-311`), or a recomputed record. Stage 3 inherits the 20-file cap that does not
  hold the label (`riskcmd.go:31-35,296-316`), the clock-based window (`:102,319`) and two revert
  detectors (`:327` against `outcomes.go:469-489`). Stage 1's minimum count can be padded.
  Wrong-verdict issues can be filed by an agent under a person's account, and ADR-0024 rejected
  asking reviewers for feedback (`0024:90-91`).
* **Next step:** the recorder recomputes the risk record from the merge base with `risk.Compute`
  (`internal/risk/signals.go:87-88`) and never reads labels. The cap holds `risk/history` or marks the
  evidence incomplete (not eligible). One shared revert detector; the window start as an input.
  Count towards stage 1 only pull requests above a size or with distinct diff identities. A person
  confirms each wrong-verdict report before it becomes a label.

### ST-16. The classifier adds a model path that follows neither ADR-0012 nor ADR-0018, and the "same guard" targets the wrong mechanism (Major)

* **Dimension:** recorded decisions; maintenance surface.
* **Round:** New in round 2.
* **Challenge:** stage 4 reads "the diff and the head checkout" (:315) in a default-branch job
  holding a model key: untrusted content beside a secret, the exposure ADR-0018 refuses, mitigated
  only by never executing it. ADR-0012 aborts the lane on any secret finding or failed scan
  (`0012:27-28`) and is not mentioned. A checkout can hold a symlink to `/proc/self/environ`; the
  lane refuses it in `readUnder` (`internal/laneb/gather.go:71-96`); an agent's tool is limited only
  by hooks (unverified). The existing lane loads no agent instruction files; it reads `guidance:`
  paths from the head's config (`gather.go:39-47`; `design:853-854`) and Markdown beside changed
  files (`gather.go:156-235`). If the classifier and recorder ship inside `reviewer`, a review
  release changes what can merge, against Alt-14 (`design:833-839`).
* **Next step:** an ADR for the classifier: a secrets scan before any model call, citing ADR-0012;
  a path guard equal to `readUnder`; a separately pinned artifact for the recorder and classifier
  (Alt-14's principle). For the existing lane, read guidance at the base commit.

### ST-17. The per-pull-request confidence number the requester asked for has disappeared without being named (Major)

* **Dimension:** traceability to the ask.
* **Round:** Round-1 unresolved (round-1 ST-8, ST-9; L-F neither adopted nor rejected).
* **Challenge:** answer 1 asks for "risk and confidence numbers" (:127-128). Round 2 has one learned
  score (:314) and no confidence number; its finding-confidence loop (:450) uses ADR-0017's other
  meaning.
* **Next step:** say confidence is replaced by "every input was computed, otherwise not eligible"
  (L-F, G10), computed from `risk.Record.Warnings` and held labels (`signals.go:71-74`,
  `riskcmd.go:163-172`). Add a Terms section.

### ST-18. There is no table of changes to recorded decisions: round 2 names one rule and changes about twenty (Major)

* **Dimension:** recorded decisions.
* **Round:** Round-1 unresolved (round-1 ST-20).
* **Challenge:** only `design:902` is named (:356-359). The full list is in the table below.
* **Next step:** add the table, naming the stage carrying each change and the ADR that will record
  it, from 0045 (brief1:481).

### ST-19. The public prior "never grants" yet shapes the model that does, and its test is weakest where it must win (Major)

* **Dimension:** internal consistency; upkeep.
* **Round:** Round-1 unresolved in part (round-1 ST-21; the licence is now checked).
* **Challenge:** stage 3 grants through the organisation model that "starts from and is pulled
  towards" the prior (:416-417). The test must win on low-volume repositories (:420-421), with the
  fewest labels, after review (:424-425); source features cannot transfer (:422-424). AIDev stops in
  August 2025 (inventory:128), the toolchain is Python (lessons:135-139), and labelling cost is "not
  estimated".
* **Next step:** limit the prior to shadow ranking, out of the granting model. Run the test only
  after stage 3 in shadow shows low-volume repositories lack data; until then they fall back to rules
  only (round-1 ST-16's ladder).

### ST-20. Stage 4 on every head of every pull request is a recurring cost with no estimate (Major)

* **Dimension:** cost.
* **Round:** New in round 2.
* **Challenge:** stages 3 and 4 run on every pull request (:453-455), once per unjudged head
  (:334-336), plus every base move (ST-2); GreenLight's runs take up to 37 minutes at high effort
  (lessons:81).
* **Next step:** stage 4 only on pull requests passing stages 1 to 3 (live or shadow), plus a random
  sample for side-by-side labels; carry verdicts across base-only updates; a monthly budget, past
  which stage 4 counts as absent (not eligible).

### ST-21. Document shape: a palimpsest with no Terms, no stable IDs and no sibling documents (Nit)

* **Dimension:** structure.
* **Round:** Round-1 unresolved (round-1 ST-8, ST-24).
* **Challenge:** round 1's hypothesis stays inline (:180-260). "Eligible" and "qualify" are used
  interchangeably (:302, :458, :497) though the design defines "qualify" (`design:222`). "Shadow" also
  names the gate's trial (`design:691-692`). No IDs for stages or loops; no Cost, Timeline or Exams
  sections. The release record is specified here (:378-394) though OD18 makes it a sibling (:533).
  The finding-confidence loop belongs with `reviewer metrics`.
* **Next step:** move round 1 to an appendix; Terms; IDs (F1 to F7 for stages, DL1 to DL5 for
  loops); siblings for the funnel (as a revision of Part 4), the ledger schema, the classifier and
  the release record.

**Recorded decisions round 2 changes (structural).**

| Decision | What changes it | Named? |
| --- | --- | --- |
| `design:902` no model call on the merge path | Stage 4 | Yes |
| `design:599-601` import allowlist | Gate evaluates stage 3 or reads the store | No |
| Deny-by-default (`design:223-224,655`) | Stage-2 deny list plus stage-3 percentile | No |
| Non-goal "merging by risk score" (`design:175-177`) | Stage 3 | In part |
| Non-goal on classes beyond docs-only (`design:192-197`) | Stage 3 admits them | No |
| Alt-3 and the non-goal on pull-request evidence (`design:178-181,736-738`) | Stage 4's required pass | In part |
| G9 (`design:156-157`) | Stage records, table hash, count snapshot | In part |
| G11 (`design:162-165`) | Must name stage records, table hash, verdict | No |
| G12 and Q6 | OD1 | Yes |
| Q0 | Apps allowed but slow | Yes |
| Q4 | "Assume yes"; the review-event part open | In part |
| Q7 | A store row as authority | In part (moved) |
| Alt-10 (`design:796-804`) | Reveal on review submission | No |
| Alt-14 (`design:833-839`) | Classifier and recorder on the merge path | No |
| Alt-15 (`design:841-848`) | Organisation model against per-repository policy | No |
| Alt-19 (`design:874-880`) | The store as the decision record | No |
| Gate rulesets (`design:664-670`) | Code-owner review against stage 1 | No |
| ADR-0008 | Store, scheduled jobs, state | No |
| ADR-0009 | Recorder, classifier, training must fail loudly | No |
| ADR-0012 | Classifier sends the head checkout to a model | No |
| ADR-0016 | A ledger as source of truth | No |
| ADR-0017 | A combined score, now for merging | No |
| ADR-0018 | Training pushes; classifier checks out the head with a key; `id-token` | No |
| ADR-0022 | Classifier categories as policy data | No (analogy only) |
| ADR-0024 | "Report a wrong verdict"; the store | No |
| ADR-0039 and G2 | The record informs stages 2 and 3; scores posted after review | No |
| OD9 and round-1 agreement 7 | Per-account record in stage 1 | No |
| Round-1 contradiction I and L-A | The gate reads the store | No |

**Round-1 blockers (structural).** B1 partly (where stage 3 is computed and keyed; allowlist and
budget; Q4 assumed; Q7 moved). B2 partly (the seal does not seal; landing and reveals leak; no
ADR for posting scores). B3 partly (stage 2 and 3 inputs; wrong-verdict reports; re-rolling). B4
partly (no target sheet; holdout measures review verdicts, not severe failures; percentiles against
targets). B5 open and larger. B6 open (PR-60, the Q1 team case, Q4 and G7).

**Order of work (structural).** 1: no code: PR-60 with the Q1 team case; Q4 and G7; can a pinned
workflow's identity be told apart from a pull request's; target sheet with the blinded holdout
verdict as the certifying quantity. 2: write the funnel as a revision of Part 4, plus a
ledger-schema sibling. 3: extend `reviewer outcomes` (merge-base anchoring, one revert detector,
cap holds its label). 4: release-record sibling and read-only listing. 5: recorder v0 (CI and deploy
copies, holdout draws, commit-and-reveal for a rules-only score, no gate). 6: PR-61 to PR-66 with
docs-only and rule stages 1, 2, 5, 6, 7. 7: stage 4 in shadow, then as an extra rejection inside a
class. 8: stage 3 as a fixed cut-off inside a class, after the holdout bound passes. 9: the prior,
only if step 8 shows low-volume repositories lack data.

---

## egm-inventive-catalyst (Inventive Catalyst Brainstormer)

Read in full: the hypothesis, lessons, inventory, round-1 brief, baseline, 13 ADRs,
`codeowners.go`, `signals.go`, `gather.go`, `categories.go`, `write.go`, `reporters/risk.go`,
`review.yml.tmpl`, `action.yml`, the persona and five standards. Read in part: the design, the
round-1 inventive findings, `riskcmd.go`, `outcomes.go`, `metrics.go`, `laneb/review.go`,
`config/load.go`, `main.tf`, the GreenLight copy (searched; untrusted).

**Fixed limits (not contradictions).** With no misses in n accepted cases the miss rate is bounded
below about 3/n; assuming 100 pull requests a week, 30% eligible and a 20% holdout, about 6 blinded
labels a week: roughly 10 weeks to 60 cases (5%) and 50 weeks to 300 (1%), pooled. GitHub cannot
tell a person from an agent using that person's account, for pushes, reviews, approvals and the
reveal trigger alike (`cmd/reviewer/outcomes.go:382-395`). The author writes the text the
classifier must read; removing instruction files does not remove instruction-like text in comments,
strings, documentation and test names. A readable table in a file everyone can read can be computed
by everyone. A model verdict is not exactly repeatable; only its distribution can be replayed. What
was never recorded cannot be backfilled, and backfilled outcomes are outcomes after review. An event
after a deploy of k pull requests is ambiguous among those k. A veto window anyone can use must be
visible to those who could use it.

### IC-1. The store becomes the merge authority, which reopens contradiction I and most of Q7 (Blocker)

* **Dimension:** merge-path authority.
* **Round:** New in round 2; reverses round-1 contradiction I and round-1 IC-2; B1 partly resolved.
* **Contradiction:** one store holding every stage's result (one writer, convenient) versus a merge
  path that must not depend on a credential or service the pull request's environment can reach
  (G7, G10, `design:598-608,902`).
* **Challenge:** reading every stage's row (hypothesis:346-354) puts a cloud read credential and
  client in the pinned workflow (`design:598-601`) and breaks the 6-call, 60-second budget
  (`:913-916`). The store holds the blind (holdout draws, sealed scores); if the read credential is
  federated on claims a pull request's own workflow also presents, an agent branch can read its own
  verdict and draw (unverified). "The only writer" describes code, not identity: a repository secret
  is probably reachable from same-repository branches (unverified), and a federated condition must
  pin repository ID, default ref, workflow path and event; round 2 says neither. Who computes stages
  contradicts itself (:329 against :349-351), and stages 5 and 6 cannot be recorded at push time.
  Remaining of Q7: which identity writes and reads; how the audit shows a row predates the merge;
  G11 records in a store the audit must trust. GreenLight keeps store credentials off its merge path
  and filters shadow rows.
* **Pattern:** Inversion (the pinned required workflow is the authority; the store is a learning
  copy) plus Segmentation (recomputable inputs apart from unrecomputable ones; signals that can
  grant apart from signals that can only deny).
* **Secondary costs:** the gate does more work per evaluation; the stage-4 verdict needs another
  route (IC-2, IC-10); a register and team snapshot in the policy file go stale between policy pull
  requests.
* **Next step:** one rule: nothing the gate reads may grant unless it is in the base-commit policy
  file or produced inside the gate's own workflow run. Deny-only signals (kill switch, pauses, open
  incident, labelled issues) may live in forgeable places, read append-only so a closed pause issue
  counts until a policy commit resumes the class. The gate recomputes stages 1, 2, 3, 5, 6 and 7;
  stage-1 eligibility comes from a source register in the policy file; the nightly recompute may only
  remove. The authoritative stage-4 verdict comes from a read-only job inside the `merge-gate`
  workflow that reads the diff through the compare API, never checks out the head, and hands its
  verdict to the deciding job as a run-internal output; the human path passes whatever that job did
  (G10). The scheduled job keeps producing shadow verdicts. If the store stays on the path, an ADR
  names the identities and claim conditions, and G7 gains read and write attempts from a branch
  workflow.

### IC-2. "Can only reject" hides that the classifier's pass is a required grant condition, which an injection flips (Blocker)

* **Dimension:** a learned stage on the merge path.
* **Round:** New in round 2; amends `design:902`; round-1 L-C assumed a veto inside a rule class,
  not a required pass.
* **Contradiction:** the classifier must read the change to be useful versus it must not be
  steerable by whoever wrote the change (Alt-3, `design:730-738`).
* **Challenge:** every conjunctive stage "can only reject"; stage 4's pass asserts every part is in
  a named safe category (:315), a positive safety claim by a reader of author text. Stripping
  instruction files (:341-343) closes one channel, not the diff. Flipped, the funnel reduces to who,
  where, which commit, delay and tripwire, and stage 3 scores pre-pull-request features, so a harmful
  change on a low-scoring path passes it. The amendment covers absence and error, not a well-formed
  wrong pass; the schema check (:338-340) accepts any well-formed pass. An agent injected upstream
  under a trusted account breaks the author-trust premise (lessons:65-70).
* **Pattern:** Blessing in Disguise (a canary self-test turns injection risk into a recall
  measurement); Extraction (the model claims a category and a rule confirms it); Segmentation
  (classify per hunk).
* **Secondary costs:** about twice the model calls on canary runs; varied canaries the author
  cannot spot, with upkeep; mechanical confirmers only for some categories (paths, test-only,
  formatting judged with the base's formatter configuration); more rejections.
* **Next step:** state the threat model in the amendment: stage 4 counts for zero against an
  adversarial or injected author, and the safety case must hold with stage 4 deleted; where it does
  not, narrow stage 1 (IC-9). Canary runs: on an unpredictable share, add a known-bad hunk; a passed
  canary voids the verdict, rejects the pull request and logs a recall miss. An injection tripwire
  before any model call rejects added text addressed to a reviewer, model or agent (closed phrase
  list), as GreenLight's size gate runs first. No checkout: feed the diff and base files through the
  API.

### IC-3. The instruction-file guard is GreenLight's list; this repository's lane takes instructions from the head by other channels (Major)

* **Dimension:** extracting untrusted instructions.
* **Round:** New in round 2 (hypothesis:343-344).
* **Contradiction:** repository-specific guidance for the model versus guidance the pull request
  under review can write.
* **Challenge:** `.review/config.yaml` is read from the checkout (`internal/config/load.go:26-52`),
  which is the pull request's code on `pull_request`; its `guidance:` paths are read from the same
  checkout with no check that the pull request changed them (`internal/laneb/gather.go:39-47`) and
  rendered as "This repository's own guidance" (`assemble.go:134`). Only prompt overrides introduced
  by the change are refused (`review.go:43-51,249-253`). If stage 4 reuses `laneb.Gather`, the
  channel reaches the merge path.
* **Pattern:** Extraction: read configuration, guidance and prompts at the merge base, as
  `reviewer risk` already does for its risk map and CODEOWNERS (`riskcmd.go:241-288`).
* **Secondary costs:** guidance changes take effect only after merge; local `--staged` runs keep
  reading the working tree (acceptable, since the local user is the author); more base reads.
* **Next step:** one rule for every model call here: instruction-carrying inputs come from the
  base, and the head contributes only the diff, as data. A test that a guidance file the pull request
  changes is read at its base version. Until then, add `guidance:` paths and `laneB.promptDir` to
  stage 4's strip list.

### IC-4. Hidden scores versus a readable table, a visible veto window, and a team that can infer the holdout (Blocker)

* **Dimension:** blinding.
* **Round:** New in round 2 (OD3 with stage 6); B2 partly resolved.
* **Contradiction:** an explainable table in the policy file (:327-330) and a landing delay anyone
  can veto (:317) versus scores and eligibility hidden from reviewers and agents (:483-498).
* **Challenge:** the score can be computed from a file everyone reads, so hiding the number hides
  nothing from an agent and lets it shape the change; "never receive" (:489-490) is advisory. A
  veto window must be visible, and the pull requests in it are exactly the eligible non-holdout ones.
  Among pull requests passing public stages 1 to 3 that still go to a person, the holdout share is
  h / (h + (1-h)·r) for holdout share h and classifier reject rate r; when r is small the reviewer
  knows their review is a label, and automation bias moves that label in the unsafe direction.
  Conversation finishes what arithmetic starts (unverified).
* **Pattern:** Segmentation (hide only the classifier verdict and the holdout draw); Extraction
  (certify on blind audits in a diff-only view, not live reviews); Dynamics (a hidden random band
  around the threshold).
* **Secondary costs:** audit time; an audit view in the workspace reverses the non-goal at
  `design:199-200` (verdicts recorded as GitHub comments keep ADR-0029 and ADR-0032 intact); a random
  band makes replay seed-dependent and part of "why not" becomes chance.
* **Next step:** declare exactly what is hidden. Record with each label whether the pull request
  passed the public stages. Measure inferability: approval rates of holdout pull requests against
  classifier-rejected ones that both passed the public stages. Certify on blind audits of a mixed
  sample from that pool; use live holdout reviews as training labels.

### IC-5. Sealing with an input hash does not commit to the output, blocks exact replay, and a comment can trigger the reveal (Major)

* **Dimension:** commitment and reveal.
* **Round:** New in round 2.
* **Contradiction:** proof the score was fixed before review versus a seal that stores only a hash
  versus exact replay, which needs the inputs.
* **Challenge:** a hash of inputs can be paired with any score; only append-only write time does
  real work. Replay under a new table needs decision-time inputs, and counts and history are not
  recomputable as of a past date (`riskcmd.go:319`; B5). A `COMMENTED` review is a review but not "a
  request for changes or approval" (:313), so the pull request stays in the funnel with its score
  posted and the agent tunes later pushes; an agent under a person's account counts as human
  (`outcomes.go:382-395`).
* **Pattern:** Preliminary Action as commit-reveal: at push time store H(score, verdict, table hash,
  model id, nonce); reveal values and nonce later.
* **Secondary costs:** nonce handling; full feature vectors widen the personal-data surface; a rule
  for who triggers the reveal on multi-reviewer pull requests.
* **Next step:** seal the inputs themselves, not only their hash. Reveal on the first `APPROVED` or
  `CHANGES_REQUESTED` review by a non-author writer, or on merge or close. Any human review of any
  kind takes the pull request out of the funnel at that moment. Label only the first decisive review
  and tag later ones post-reveal. Serve early reveal to operators from the store, not on the pull
  request.

### IC-6. The author controls how many times a random or stochastic stage is drawn (Major)

* **Dimension:** stochastic stages under retries.
* **Round:** New in round 2.
* **Contradiction:** judging the exact head again after every push (G9) versus verdicts that vary
  (lessons:99-102) or rest on a random draw.
* **Challenge:** with pass probability p per run, an agent pushing no-op commits after each reject
  passes after about 1/p heads; nothing remembers a rejection, and stage 6 only withdraws a pass. A
  holdout draw per head, or from the head SHA, is re-rolled by pushing or rewriting the message.
  Closing and reopening restarts both. Not merging after the delay tells the agent it was held out or
  rejected.
* **Pattern:** Blessing in Disguise (a rejection becomes permanent, like GreenLight's revert guard,
  lessons:79); Preliminary Action (draw once, keyed on the change, before the author can observe it).
* **Secondary costs:** a pull request whose agent fixed the flagged problem goes to a person;
  ordinary rebases look like retries; the holdout key must sit outside repository secrets (IC-1).
* **Next step:** any rejection on any head bars the pull request for good; all k runs must pass at
  decision time; the recorder draws the holdout once per pull request keyed on its patch-id (so a
  reopened copy draws the same) with a private key; count per source rejections, closes after a
  rejection and reopenings of the same patch, each a tripwire.

### IC-7. No volume caps and no defence against splitting; "constrained so it can only raise" is not one-way (Major)

* **Dimension:** dynamics of autonomy.
* **Round:** Round-1 unresolved (round-1 IC-16, L-K, B3's author-feature part).
* **Contradiction:** judging each pull request alone versus a risky change cut into many
  ordinary-looking pieces.
* **Challenge:** round 2 takes RADAR's record and pause but not its daily caps (lessons:30). A
  monotone constraint still lets the author choose a smaller value, so splitting lowers the score.
  `risk/wide` fires only above 40 files or at 3 owner groups (`internal/risk/signals.go:15-23`). The
  history cap can be padded (`riskcmd.go:296-316`).
* **Pattern:** Dynamics (budgets per source and path that tighten after an event); Segmentation (a
  feature for the total unreviewed change on a path since its last human review).
* **Secondary costs:** a throughput ceiling; a burst from one agent session can starve; a bounded
  extra query per evaluation.
* **Next step:** daily caps per source and repository in the policy file, starting low; a hard rule
  limit on unreviewed lines per owner group since the last human approval; when the history cap
  truncates, hold `risk/history` or count the evidence missing (not eligible).

### IC-8. Eligibility "through a CODEOWNERS team" needs team membership nothing reads, and collides with native code-owner review (Blocker)

* **Dimension:** authority without an App.
* **Round:** New in round 2.
* **Contradiction:** an ownership-based eligibility rule (as GreenLight's is) versus no App and no
  machine-user token (Alt-5, Alt-6), and versus G8.
* **Challenge:** `internal/codeowners` returns owners as written (`codeowners.go:183-191`) and the
  lint requires teams (`design:524-526`); deciding the author is in the owning team needs
  organisation membership reads, which GreenLight's token gets with organisation members read
  access; a workflow token's ability is unverified, and Alt-6 rejected a personal token. If native
  code-owner review stays on, GitHub probably asks another owner to approve (untested for a team
  including the author, `baseline:168`), so owned paths cannot merge unreviewed; if off, the human
  path accepts any writer (`design:638-645`), against G8 (`:152-155`), a choice deferred to rollout
  step 3 (`:667-670`). Q1 is why the lint bans person owners; round 2 grants unreviewed merges to an
  owner's account by design. GreenLight keeps a person issuing the merge (lessons:83).
* **Pattern:** Preliminary Action (a reviewed membership snapshot in the base-commit policy file);
  Extraction (the gate's human path enforces ownership from that snapshot).
* **Secondary costs:** staleness until a pull request updates the snapshot; a drift check needs a
  membership read somewhere off the merge path; the human path grows.
* **Next step:** sandbox the Q1 team case and a `GITHUB_TOKEN` membership read. If membership cannot
  be read, use the snapshot. Offboarding pauses the account at once (deny-only). Native code-owner
  review stays on until the human path requires a team-member approver for every owned path.

### IC-9. Trust by account versus agents acting under people's accounts (Major)

* **Dimension:** identity.
* **Round:** Round-1 unresolved (a fixed limit in round 1; OD17's answer makes it bite).
* **Contradiction:** accountability by account versus an account that does most of its work without
  the person present (more than 90% agent-written, hypothesis:88).
* **Challenge:** a person's "own record" is mostly their agents' record across versions, and an
  agent upgrade changes quality with no account change (round-1 K). The person may not know the pull
  request exists when it lands. An agent injected upstream carries the person's eligibility. The
  default identity is the weakest; bot accounts are only "encouraged" (:375-376).
* **Pattern:** Extraction (prove human presence with a factor the agent lacks); Dynamics
  (thresholds by how clear the identity is).
* **Secondary costs:** owner friction per pull request; signing setup per engineer; bot account cost
  (unverified).
* **Next step:** person-account pull requests qualify only at the narrowest tier; widening requires
  a bot identity with its own record. Optionally require a head commit signed with a key that needs a
  physical touch (GitHub's verification of such signatures unverified), turning "unreviewed" into
  "attested by the owner". Scope records by agent platform and version where detectable; a version
  change sends the source back to shadow.

### IC-10. Binding a pass to the exact commit versus model latency and "branches must be up to date" (Major)

* **Dimension:** latency and invalidation.
* **Round:** New in round 2.
* **Contradiction:** G9's binding to one head, base and policy commit versus a judgement that takes
  minutes (GreenLight allows 37, lessons:81) and is voided by every merge to `main`.
* **Challenge:** up-to-date branches (`design:664-668,672-675`, Alt-17) mean each update makes a new
  head stage 4 must judge, and any policy or refit merge changes the policy commit for every pull
  request. At 100 a week merges can arrive faster than re-judging finishes, so a pull request chases
  `main` indefinitely, and cost scales with open pull requests times merges.
* **Pattern:** Preliminary Action (memoise the verdict on the pull request's own change: patch-id
  plus a hash of the base contents of touched files, like the human path's carry-over,
  `design:640-645`); Segmentation (cheap rule stages first, the model only for candidates).
* **Secondary costs:** a base change outside the touched files can still change behaviour, so carry
  over only when no reached symbol changed; the memo must be unforgeable (IC-1).
* **Next step:** key stage 4 on (patch-id, touched-file base hash, classifier policy hash, model id)
  and stage 3 on the table hash; G9's single "policy commit" becomes one hash per stage; a merge
  queue only if livelock is measured.

### IC-11. Staging as the landing delay puts a reviewer-owned hold inside the team's deploy pipeline (Major)

* **Dimension:** where the cushion sits.
* **Round:** New in round 2.
* **Contradiction:** a pre-merge delay (stage 6) versus a post-merge staging soak (:391-394), while
  `reviewer` does not deploy (OD13) and the pipeline is a track it does not own (OD19).
* **Challenge:** on a linear `main` that deploys every merge, one held merge holds every later one;
  the hold must be enforced by a deploy job `reviewer` does not own; a pre-merge delay needs
  re-evaluation with no event (`design:630-632`), and a scheduled re-run of a required workflow is
  unverified.
* **Pattern:** Intermediary (the deploy job reads one published fact: unreviewed merges in this
  range and their age, and applies its own policy); Beforehand Cushioning (the soak becomes pipeline
  policy, separate from stage 6).
* **Secondary costs:** two delays to configure; production waits sit outside this design.
* **Next step:** keep stage 6 pre-merge and owned by the gate; publish the listing; sandbox-test
  how the gate re-runs when a delay ends.

### IC-12. Tripwires in batched releases: an ambiguous event either never trips or always trips (Major)

* **Dimension:** attribution.
* **Round:** Round-1 unresolved (contradiction J, round-1 IC-13); partly resolved by round 2's
  deploy definition.
* **Contradiction:** tripwires act on the first bad outcome "linked to an unreviewed merge" (:318,
  :462-463) versus batches that link an event only to a set (:385-388).
* **Challenge:** round 2 does not choose between every batch event pausing the class (noisy) and
  only a revert or a person's judgement tripping (never trips in batched repositories).
* **Pattern:** Blessing in Disguise: a pause from an ambiguous event resumes only once a person
  records the attribution, so every such pause yields a labelled case.
* **Secondary costs:** pauses from unrelated incidents; a person's time per event; attributions
  can be wrong, so record their source.
* **Next step:** any severe event in a deploy containing an unreviewed merge pauses that class in
  that repository until an attribution is recorded; "not this pull request" resumes it; record the
  order in which suspects were shown.

### IC-13. The refit pull request asks a person to approve statistics; machine checks and fresh test windows should carry most of it (Major)

* **Dimension:** review of learned changes.
* **Round:** New in round 2.
* **Contradiction:** a person reviews every refit versus refits frequent enough to track drift
  without being rubber-stamped.
* **Challenge:** the listed content is heavy (:467-481). "Held-out results" names no test set, and
  reusing one across refits overfits it (round-1 proof item 4). Replay of merged revisions shows
  after-review outcomes; the counterfactual that matters is the revision first presented for review,
  against L7 (changed after review), with decision-time inputs (IC-5).
* **Pattern:** Self-Service (CI checks acceptance criteria on the refit pull request);
  Segmentation (a test window after the training cut-off, used once per model version).
* **Secondary costs:** fewer test cases per refit; slower adoption; the criteria need one review.
* **Next step:** the refit pull request's CI fails unless every author feature is monotone, the
  upper bound on the miss rate in the fresh window is at or below target, no newly qualifying pull
  request has a severe outcome, and the newly qualifying share is under a cap. Replay scores the
  first-reviewed revision. The person reads at most N newly qualifying diffs. A refit and a threshold
  widening never share a pull request.

### IC-14. Exact replay versus model variance, and the model can change without a pull request (Major)

* **Dimension:** replaying a stochastic stage.
* **Round:** New in round 2; round-1 K partly addressed.
* **Contradiction:** every change reaches production only through a reviewed pull request versus a
  provider model that varies, drifts and is eventually retired.
* **Challenge:** a list of disagreements (:478) says what to read, not what to decide. A moving
  model alias changes stage 4 with no pull request; a retired pinned model removes stage 4 and stops
  the funnel. Replay cost is unestimated (lessons:99-102).
* **Pattern:** Segmentation (k runs, all required to pass; replay reports each pull request's pass
  rate); Beforehand Cushioning (plan model replacement before retirement).
* **Secondary costs:** k times the cost per decision; a borderline pass rate falls to p^k.
* **Next step:** pin a dated model identifier in the policy file; a change is a classifier pull
  request with replay; judge a classifier change on the shift in pass-rate distribution and canary
  recall (IC-2); estimate cost per run before committing to shadow on every pull request.

### IC-15. Percentile thresholds per repository and source need a live distribution and mean little at low volume (Major)

* **Dimension:** generalisation versus customisation.
* **Round:** Round-1 contradiction C partly resolved; this form is new.
* **Contradiction:** thresholds that adapt per repository (:437-438) versus a gate that decides only
  from the policy file and GitHub, and versus tiny samples.
* **Challenge:** "safest X%" (:314) needs the recent score distribution at decision time, another
  store read on the merge path; at 5 pull requests a quarter it is noise; it admits a fixed share
  however risky the population.
* **Pattern:** Preliminary Action: turn pooled percentiles into absolute cut-offs per class at refit
  and write them into the policy file.
* **Secondary costs:** the admitted share drifts with the population and needs a monitor and
  periodic threshold pull requests.
* **Next step:** absolute cut-offs plus a condition that the calibrated upper bound at the cut-off
  is below the class target; per-repository adjustment only as a bounded offset learned in the
  organisation pool.

### IC-16. Per-person records in stage 1 contradict OD9 and reopen contradiction L (Major)

* **Dimension:** personal data.
* **Round:** Round-1 unresolved (contradiction L, round-1 IC-17, agreement 7).
* **Contradiction:** a clean record per accountable person (:312) versus OD9's "roles and agents, not
  people" (:526).
* **Challenge:** per-person revert and rejection rates in a team of ten are an engineer performance
  record; the labels behind them are weak (`hotfixed` unaudited, judged plausible on 20 of 29 titles,
  `baseline:75-90`, and shaped by agents); a nightly recompute can grant without review when a person
  crosses the minimum count.
* **Pattern:** Segmentation (records for bot identities only); Inversion (automatic changes may only
  remove eligibility).
* **Secondary costs:** weaker selection among person accounts; pressure towards bot accounts, which
  IC-9 wants anyway.
* **Next step:** no rates for people; person accounts use role and membership plus deny-only
  tripwires; onboarding is a policy pull request.

### IC-17. The public-data prior's transfer test has no power where it is meant to help, and changes no decision for the first user (Major)

* **Dimension:** working on install.
* **Round:** New in round 2 (OD10 changed).
* **Contradiction:** a prior is needed on day one versus a prior that has to be validated on local
  history.
* **Challenge:** the deciding test runs on low-volume repositories (:418-421), with few failures and
  after-review outcomes. Fix-word labels vary with title conventions (`baseline:71-73`), so an AIDev
  model partly learns commit-title habits. The prior only shadows; this team has a backfill, and the
  organisation pool already serves as its new repositories' prior, so AIDev matters only to an
  organisation with no history at all. Labelling cost is unestimated (:425-426).
* **Pattern:** Inversion: ship the competitor that needs no training, the size-and-path rule as a
  hand-set monotone table, and keep the AIDev model as an offline benchmark.
* **Secondary costs:** a cruder shadow ranking for zero-history installs; the AIDev work deferred,
  not lost.
* **Next step:** the day-one prior is a hand-set table in the policy file; pool within volume bands
  for any test; build the AIDev labeller only when a zero-history organisation needs it.

### IC-18. Round 2 still rests on nothing measured on team data, and "assume yes" is not an answer to Q4 (Major)

* **Dimension:** preliminary action.
* **Round:** Round-1 unresolved (B4, B6).
* **Contradiction:** committing to a seven-stage design now versus the evidence that would size it.
* **Challenge:** PR-60 is still a pilot on other repositories (`baseline:4-8,170-178`); the target
  sheet OD1 cites does not exist; Q4 is "assume yes" (:287-288, :511-513) but G7 has not run
  (`design:148-151`); classifier cost per run, shadow load (100 a week times pushes times k runs) and
  the replay budget are unestimated.
* **Pattern:** Preliminary Action: run the sandbox tests and measure before building.
* **Secondary costs:** weeks of calendar time before any build.
* **Next step:** the order of work below.

### IC-19. Two exclusions sit on the wrong side of the rules-versus-learning line (Nit)

* **Dimension:** rules versus learning.
* **Round:** New in round 2.
* **Contradiction:** stage 2's rule of "never" versus judgements no rule can make.
* **Challenge:** "cannot be reverted cleanly" (:313) is a rule only for paths such as migrations;
  external contract changes and deletion of persisted state (`design:188-189`) fall silently to stage
  4, which can be talked out of them (IC-2). A person's approval moves the pull request to the human
  path, where an agent's approval under a person's account counts as human (`outcomes.go:382-395`),
  a limit inherited from the design.
* **Pattern:** Segmentation: a path rule compiled into the gate (`design:653`) plus a reject reason
  in stage 4's closed list, labelled as learned.
* **Secondary costs:** none material.
* **Next step:** the funnel table marks which part of each stage is a rule and which rests on stage
  4.

### IC-20. One policy file carries rules, table, register, thresholds and snapshot, so every concern invalidates every pass (Nit)

* **Dimension:** coupling.
* **Round:** New in round 2.
* **Contradiction:** one reviewed file at the base commit (simple) versus independent change rates
  (refits, onboarding, thresholds, class allowlists).
* **Challenge:** any merge to the file changes the policy commit, voiding every open pass under G9,
  and all changes queue behind one file and one reviewer.
* **Pattern:** Segmentation: one file per concern, a hash per stage.
* **Secondary costs:** more files; checks that they agree.
* **Next step:** split the files and bind each stage to its own file's hash (pairs with IC-10).

**Round-1 contradictions A to L (inventive).** A partly (rules cover day one, but stage 4 has
authority on day one with no local validation). B partly (delay, tripwires and holdout added; no
caps; cheaper bad merges only a parallel track). C partly (organisation pool added; per-repository,
per-source percentiles bring small samples back). D partly (recorder and classifier outside the pull
request; the lane still reads instructions from the head; monotone is not one-way). E partly
(resolved for the score; open for the classifier). F partly (tiers defined; `hotfixed` audit not
done). G partly (the holdout's review is the label; blinding leaks). H partly (no service; the store
is on the merge path; supersessions unlisted). I reopened (the gate reads the store). J partly
(deploys defined; batch tripwire semantics undefined). K open (no version scoping, re-certification
cadence or provider-drift cover). L reopened (per-person rates in stage 1).

**Round-1 blockers (inventive).** B1 partly (store on the merge path; G7 not run; allowlist and
NFR amendments unwritten). B2 partly (public table; the delay reveals eligibility; the trigger can
be gamed). B3 partly (lane instructions from the head; history cap; author features not one-way;
agent-shaped labels in stage 1). B4 partly (OD1 defaults; no target sheet). B5 open. B6 open.

**Ideal Final Result (inventive).** The pinned `merge-gate` is the only authority. It decides from
three inputs the pull request cannot write: the reviewed policy files at the base commit (rules, a
score table with absolute cut-offs, a source register, a team snapshot and caps); GitHub's live
state (approvals, checks, timers, and deny-only pause issues); and a classifier verdict produced
inside the gate's own run, from a diff fetched through the API with no checkout, memoised on the
patch, sticky on any rejection, required on all k runs and self-tested with canaries. Nothing in the
store can grant. The store is the learning copy, filled by a scheduled recorder with sealed
commit-reveal inputs, keyed holdout draws made once per change, shadow verdicts and deploys. It
feeds refit pull requests whose acceptance criteria CI checks before a person reads a bounded sample
of newly qualifying diffs. Labels arrive as a side effect of normal work: the holdout's first
decisive review, blind audits of a mixed sample, and pauses that lift only when someone records the
attribution. Records exist for bot identities, not people. There is no App, no service, no model
server, and no change GitHub's settings could not roll back in one step.

**Order of work (inventive).** 1: no code: G7; the Q1 team case; a `GITHUB_TOKEN` team read; a
branch workflow trying to read and write the recorder's store; PR-60 with audit; target sheet. 2:
fix the existing lane (configuration, guidance and prompts at the merge base). 3: funnel replay in
`reviewer outcomes` (which rule stages each past pull request passes, at the first-reviewed
revision, against L7 and post-merge outcomes). 4: read-only release listing. 5: scheduled recorder
copying what GitHub deletes, as a learning copy only, with tested identities. 6: stage 4 in shadow
on every pull request (API diff, k runs, canaries, sticky rejections logged, commit-reveal after the
first decisive review). 7: `merge-gate` PR-61 to PR-65 with ownership from the snapshot, docs-only
plus rule stages, caps, deny-only tripwires, keyed holdout, verdict produced inside the gate's run.
8: score table as stage 3 with absolute cut-offs after a refit pull request passes its machine
checks; the prior only when a zero-history organisation needs it.

---

## Cross-lens summaries

### Round-1 blockers, by lens

| Blocker | design | codebase | zoom-out | comprehension | readiness | structural | inventive |
| --- | --- | --- | --- | --- | --- | --- | --- |
| B1 No safe path from a score to a merge | partly | partly | partly | partly | partly | partly | partly |
| B2 Shown numbers spoil the labels | partly | partly | partly | partly | partly | partly | partly |
| B3 A pull request writes its own evidence | partly | partly | partly | partly | partly | partly | partly |
| B4 Target undefined; history measures the wrong thing | open | partly | open | partly | partly | partly | partly |
| B5 The store has no data model | open | open | open | open | open | open | open |
| B6 Nothing rests on team data | open | open | open | open | open | open | open |

### Rules versus learning, by lens

"Cond." means conditional. Each lens's reason is in its findings above.

| Stage or loop | design | codebase | zoom-out | comprehension | readiness | structural | inventive |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 Author and source | cond. | cond. | cond. | cond. | cond. | cond. | cond. |
| 2 Hard exclusions | yes | cond. | yes | yes | yes | yes | cond. |
| 3 Risk score | cond. | cond. | no (v1) | cond. | cond. | cond. | yes |
| 4 Change classifier | cond. | cond. | cond. | cond. | cond. | cond. | cond. |
| 5 Exact-commit checks | yes | yes | yes | yes | yes | yes | yes |
| 6 Landing, pre-merge hold | yes | yes | yes | yes | yes | yes | yes |
| 6 Landing, staging soak variant | no | no | no | no | no | no | no |
| 7 Tripwires | yes | cond. | yes | cond. | yes | yes | yes |
| Loop: risk-score refit | yes | yes | cond. | cond. | yes | yes | yes |
| Loop: classifier policy | yes | yes | yes | yes | yes | yes | cond. |
| Loop: source records | no | cond. | bots yes, people no | no | cond. | cond. | bots yes, people no |
| Loop: finding confidence | yes | yes | yes (out of scope) | yes | yes | yes (out of scope) | yes |
| Loop: thresholds | cond. | yes | yes if absolute | yes if absolute | yes | cond. | yes |
