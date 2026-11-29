<!-- SPDX-License-Identifier: MIT -->
# Data flywheel for risk and confidence

* **Author:** adamtait
* **Date:** 2026-11-29
* **Status:** Brainstorm brief, round 2. Not a design. Round 1: `data-flywheel-concepts_brief-round1.md`.

## Overview

**The concept, as round 2 states it.** A pull request would merge without a human review only if
it passes every stage of a seven-stage funnel, a shape taken from Meta's RADAR and PyTorch's
GreenLight. Five stages are rules: who may use the funnel (an accountable person who can approve
every changed path through a CODEOWNERS team and has a clean measured record, or a bot account that
names such a person), what it may never touch, which exact commit was judged, a short landing delay
anyone can use to stop the merge, and tripwires that pause a source or class after a bad outcome.
Two stages are learned: a risk score fitted offline and stored as a readable lookup table in the
policy file at the base commit, and a language-model change classifier that can only reject. The
classifier runs from a scheduled job on the default branch, with split privileges and with the pull
request's own agent instruction files removed. A recording job is the only writer of each stage's
result for a head commit, and `merge-gate`, a pinned required workflow, reads that record. A data
loop keeps each stage's output and what happened after the merge. Every refit or threshold change
reaches production as a pull request a person reviews, with a fit report and a replay of which past
pull requests would newly qualify or stop qualifying. Scores and verdicts are computed at push
time, sealed with a hash of their inputs, and shown only after the first human review. A random
holdout of eligible pull requests still goes to people, and every pull request gets shadow
verdicts. Both kinds of deploy are supported. A starting model fitted on public data (AIDev) is
kept only as a prior, behind a transfer test. Seventeen open decisions take recorded defaults.

**Who it is for.** Teams whose pull requests are mostly written by coding agents and who spend
review time on changes that rarely go wrong. The first user is this team: about 10 engineers,
dozens of pull requests a week, more than 90% written by agents, across repositories ranging from a
few pull requests in a burst to about 100 a week.

**What it should achieve.** Merge low-risk pull requests without a human review, with a miss rate
that has been measured rather than assumed. Work on the day it is installed and improve as data
builds up, with some sharing across repositories and some fitting to each one.

**What this brief is.** Seven lenses read the round-2 hypothesis
([`data-flywheel-hypothesis.md`](data-flywheel-hypothesis.md)), the reference-design notes
([`data-flywheel-radar-lessons.md`](data-flywheel-radar-lessons.md)) and a copy of the GreenLight
source, the inventory, round 1's brief, the `merge-gate` design, the baseline trial, 13 ADRs and
the code. Their 140 findings are in
[`data-flywheel-goldfish-findings-round2.md`](data-flywheel-goldfish-findings-round2.md). A bare ID
such as DES-1 points there. A round-1 finding is written "round-1 DES-1". Round-1 blockers keep
their IDs B1 to B6; new round-2 blockers are N1 to N8. Severity below is the highest any lens gave.
"Unverified" marks GitHub or cloud behaviour nobody checked; cost and yield figures are the lenses'
estimates from stated assumptions. This brief merges the findings and decides nothing.

### Reviewer status

| Lens | Short name used below | Status | Blocker | Major | Nit | Total |
| --- | --- | --- | --- | --- | --- | --- |
| `egm-design` | design | completed | 5 | 13 | 2 | 20 |
| `egm-codebase-details` | codebase | completed | 2 | 14 | 2 | 18 |
| `egm-zoom-out` | zoom-out | completed | 3 | 14 | 4 | 21 |
| `egm-comprehension` | comprehension | completed | 4 | 17 | 1 | 22 |
| `egm-implementation-readiness` | readiness | completed | 4 | 13 | 1 | 18 |
| `egm-structural` | structural | completed | 4 | 16 | 1 | 21 |
| `egm-inventive-catalyst` | inventive | completed | 4 | 14 | 2 | 20 |
| **All** | | **7 of 7** | **26** | **101** | **13** | **140** |

Every lens returned a full report on the first attempt; none was retried.

### What round 2 resolved from round 1

* **B1, no safe path from a score to a merge: partly resolved (7 of 7).** Adopted: the score as a
  table in the base-commit policy file, refits as reviewed pull requests, and a named amendment to
  "no model call on the merge path". Open: who computes the score (N3), the store back on the merge
  path (N2), percentile thresholds that move without review, and Q4 and G7 assumed, not tested.
* **B2, shown numbers spoil the labels: partly resolved (7 of 7).** Scores are now hidden until
  review. Open: the table is public, the landing window reveals eligibility, the seal does not seal,
  and the reveal trigger is an oracle (N6). No ADR supersedes ADR-0035.
* **B3, a pull request writes its own evidence: partly resolved (7 of 7).** The classifier and the
  recorder run outside the pull request. Open: the history cap, title-based revert detection now
  feeding stages 1 and 7, labels read off the pull request, OD16's log produced by the pull
  request's own workflow, guidance files read from the head, and splitting.
* **B4, target undefined: partly resolved (5 of 7; design and zoom-out say open).** OD1 defines
  failure tiers and the holdout answers selective labels. Open: no target sheet; the holdout
  measures review verdicts, not OD1's severe failures; a severe-only miss rate cannot show a gain.
* **B5, the store has no data model: open (7 of 7), and larger.** Round 2 adds about ten kinds of
  record and makes a pinned gate read them.
* **B6, nothing rests on team data: open (7 of 7).** PR-60 has not run on a team repository, the
  Q1 team-owner case is untested, and Q4 is answered by assumption.

### Where the lenses agree

1. **"Can only reject" understates the classifier.** (7 of 7) In a funnel where every stage must
   pass, the classifier's pass is required, and it is the only stage that reads what a change does.
   A prompt injection that flips it leaves no trace. The amendment is acceptable only with added
   clauses (N1).
2. **The recording job as "only writer" has no mechanism, and the store is back on the merge
   path.** (7 of 7) Q7 moves from "every workflow posts as the same bot" to "who can write the
   store". Zoom-out, design and inventive would keep the store off the merge path (N2).
3. **Where each stage is computed, and what its record is keyed by, must be stated once.** (7 of
   7) The hypothesis gives three incompatible versions (N3).
4. **Stage 1's ownership rule cannot be computed on the first path and collides with native
   code-owner review.** (7 of 7) Run the Q1 team case and a token team read first; use a reviewed
   snapshot in the policy file if the read fails (N4).
5. **Per-person track records return, against OD9 and round 1's 7-of-7 agreement.** (6 of 7)
   Keep measured records for bot accounts only, or name the reversal (N5).
6. **Blinding as written cannot hold.** (7 of 7) The score table is readable, and a landing window
   anyone can veto must be visible. Only the classifier's verdict and holdout membership can be
   hidden; zoom-out would drop blinding entirely (N6).
7. **A hash of the inputs does not seal an output.** (7 of 7) Use commit-and-reveal, or rely on an
   append-only store written by one job.
8. **"After the first human review" is the wrong trigger.** (6 of 7) A comment review, or an agent
   under a person's account, triggers it, and once revealed the score becomes an oracle.
9. **Verdicts recorded per head can be re-rolled by pushing.** (6 of 7) Make rejections sticky,
   key verdicts to the change's patch, and draw the holdout once per pull request.
10. **Up-to-date branches plus per-head verdicts stall busy repositories.** (6 of 7) Reuse the
    human path's carry-over rule for updates that only merge the base.
11. **Use absolute score cut-offs in the policy file, not live percentiles.** (6 of 7)
12. **Exact replay needs feature vectors stored at decision time; classifier replay needs a cost,
    a bounded sample and a rule for what blocks a refit.** (7 of 7)
13. **One organisation model with one policy file per repository makes each refit N pull
    requests, and the training job has no way to open them.** (6 of 7)
14. **The staging run is a deploy hold after the merge, not a landing delay.** (7 of 7) It holds
    every later merge; keep stage 6 before the merge and give deploy holds to the team's pipeline.
15. **The public-data prior should be deferred or dropped.** (7 of 7) It shapes the granting model
    despite "never grants", and its test has no power on the low-volume repositories it must win.
16. **The existing model lane's real injection path is `guidance:`, read from the pull request's
    head, not agent instruction files.** (7 of 7) Fix it now, as its own pull request.
17. **Running the classifier on every head of every pull request is an unbounded cost.** (7 of 7)
    Run it last, on candidates plus a recorded sample, and pin the model version.
18. **Round 2 changes about twenty recorded decisions and names one.** (6 of 7)
19. **Step zero from round 1 still comes first,** with new sandbox tests: a team read, the Q1 team
    case, and whether a pull request's workflow can reach the recorder's credential. (7 of 7)

## Analysis

### Blockers

#### N1. The classifier's pass is a required grant, an injection flips it unseen, and pushing re-rolls it

Blocker for design (DES-1, DES-2) and inventive (IC-2); Major for comprehension (CO-10, CO-11),
readiness (IR-16), structural (ST-9), codebase (CB-13), zoom-out (ZO-10); inventive IC-6.

Every stage of a conjunctive funnel "can only reject". Stage 4 is the only one that reads what the
change does, and its pass asserts that every part is in a named safe category: a positive claim
made by a reader of text the author wrote. Removing agent instruction files closes one channel;
instruction-like text in comments, strings, test names and added Markdown remains (inventive calls
this a fixed limit). The schema check confirms the verdict's form, not its truth. An injected pass
looks the same as an honest one. If stage 3's threshold is widened on evidence that includes stage
4's filtering, an injected change is then protected by stage 3 alone, which cannot see behaviour.
GreenLight still has a person issue every merge (lessons:83); round 2 removes that act. The existing
lane fails open: a provider error becomes "found nothing" (`internal/laneb/review.go:95-105`), so an
adapter that reads "no risk finding" as a pass turns the veto off on any failure (zoom-out).

Verdicts vary between runs and are recorded per head, so a borderline change that passes with
probability p passes after k pushes with probability 1-(1-p)^k. Agents push until something merges
as a habit. Retried runs and a holdout drawn per head re-roll the same way (design, inventive,
comprehension, structural).

**On the requester's question.** All seven accept a model on the merge path only with more clauses
than the proposed wording:

* **No credit** (design, inventive, structural): each class's target is met without stage 4, which
  only narrows an already-certified population; against an injected author stage 4 counts for zero.
* **Positive pass only** (zoom-out, readiness, comprehension): only a schema-valid pass from a
  closed safe-category list counts; silence, error, timeout, schema failure, a failed instruction
  check or a reject on any earlier head means not eligible; no disproof pass.
* **Rules check coverage** (design): the verdict names every changed file and hunk; the recorder
  rejects a verdict whose coverage differs from the API's file list.
* **Canaries** (inventive, design, readiness): known-bad hunks and injection strings, on runs the
  author cannot predict and in every replay; one canary pass suspends stage 4.
* **Sticky and repeated** (design, inventive, comprehension, structural, zoom-out): any rejection
  bars the pull request; a live pass needs k of k runs; every attempt is a row.
* **Measured exposure** (readiness): every refit reports the share that passes all other stages and
  that stage 4 rejects.

Design's wording: "A model on the merge path may only reject. Its pass earns no credit toward any
target. Rules check its output for completeness. It runs outside the pull request and holds no
write credential. Its failure, absence or incomplete coverage means not eligible."

#### N2. "The recording job is the only writer" has no mechanism, and the store is on the merge path

Blocker for design (DES-5), codebase (CB-2), readiness (IR-2), structural (ST-3), inventive (IC-1);
Major for zoom-out (ZO-6), comprehension (CO-21).

Round 1 converged on "the merge decision never reads the store" (round-1 contradiction I); round 2
makes a store row the authority without naming the reversal. **Writing:** no workload identity
exists (`deploy/gcp/main.tf`); the claims that would bind a write credential to the recorder, the
default branch and a scheduled event are unverified; a same-repository pull request workflow might
call or dispatch the recorder (unverified); people with project roles can write rows, and in a team
of ten they author the pull requests judged. Besides the recorder, at least five writers are named:
the collector, the verdict-checking job, the nightly cross-repository counts, the tripwire pause and
the training job. **Reading:** the gate would need a cloud credential and client, against its import
allowlist (`design:599-601`), its budget of about 6 calls in 60 seconds (`design:913-916`), ADR-0004
and ADR-0028; the read identity is also the blinding boundary. **The analogy:** GreenLight's jobs
run in a different repository from the pull requests they judge, its merge path holds no ledger
credential, it approves as an App, and a person merges (codebase, design, inventive). **What
remains of Q7:** which identity writes and reads, how an audit shows a row predates the merge, and
where G11 decision records live (still a job summary and a comment any workflow can imitate,
`design:681-687`).

The ways out (Alternatives A1 to A4): the recorder's result as an artifact of its own run, trusted
by the run's workflow path, event, branch and conclusion, which `scipfetch.Classify` already does
for indexes (`internal/scipfetch/scipfetch.go:51-56`), though `WorkflowRun` lacks a branch field
(`internal/ghclient/stream.go:141-155`) (zoom-out, design; readiness's option A); the classifier
verdict produced inside the gate's own run (inventive); signed records checked against a public key
in the policy file (structural, readiness); or a cloud store with create-only, per-repository write
identities, a separate gate read identity and a sandbox test that a pull request's workflow can
neither read nor write (codebase, structural; readiness's option B). Codebase adds a second key in
every option: the gate recomputes the deterministic stages itself.

#### N3. Where each stage is computed, and what its record is keyed by, is stated three ways

Blocker for readiness (IR-1), structural (ST-2); Major for codebase (CB-3), zoom-out (ZO-7),
design (DES-8), comprehension (CO-16); inventive IC-1, IC-10.

The gate "evaluates [the table] with lookups and addition" (hypothesis:327-330); the recorder
writes each stage's result and the gate reads it (:346-351); scores are computed at push time and
stored (:485-487). The key is "a head commit" (:349) and "head, base and policy commit" (:316). If
the gate computes features, `internal/risk` brings yaml and `codeowners`, history costs up to 20
calls, and reach needs an index of up to 128 MiB (`cmd/reviewer/riskcmd.go:43`): none fits the
allowlist or budget. If the recorder computes them, the policy-file table is never evaluated on the
merge path. Stages 5 and 6 depend on time and cannot be recorded at push time. A head-only key is
GreenLight's accepted risk ("no author's base commit is bound", design).

The lenses agree on the need and split on the answer: the recorder computes stages 1 to 4 and
stores the feature vector, and the gate re-sums the table on that vector and evaluates 5 to 7 live
(readiness, codebase, structural); the gate computes stage 3 itself from base-branch facts, without
reach (design); or the gate computes every rule stage live and the recorder writes only what the
gate cannot compute (zoom-out, inventive). All ask for a stage-ownership table (producer, inputs,
trigger, binding, storage, what the gate re-checks), reach out of anything the gate reads, a key
built on the change's patch identity, and an ADR amending `design:902` and the allowlist, numbered
from 0041.

#### N4. Stage 1's ownership rule cannot be computed on the first path and collides with code-owner review

Blocker for codebase (CB-1), design (DES-3), inventive (IC-8), comprehension (CO-3), readiness
(IR-3); Major for structural (ST-7), zoom-out (ZO-8).

The rule needs team membership. `internal/codeowners` returns owners as written
(`codeowners.go:183-191`), `ghclient` has no team read, GreenLight expands teams with an App token
holding organisation members read access (`greenlight/src/greenlight/merge_authz.py:5`), and whether
a workflow token can read teams is unverified. The baseline found that GitHub requests no review
when the author is the only code owner (`baseline:140-144`); a team that includes the author is
untested (`baseline:166-168`), and that is stage 1's normal case. Either answer breaks something
(comprehension): if GitHub still asks the team, native code-owner review blocks every funnel merge
on owned paths, and turning it off leaves the gate's human path needing any writer, not an owner
(`design:638-645`), which is weaker than today (`design:689`); if GitHub treats a member like a lone
owner, today's settings already let any member's agent merge owned code unreviewed, with no funnel.
With `* @team` in a team of ten, the test admits everyone (zoom-out, structural). GreenLight does
not enforce the per-path rule (`greenlight/TRUSTED_AUTHORS.md:112`). Here "accountable" means the
account whose agent wrote the change, not a maintainer who read it (comprehension).

Next: sandbox the team case (a team of one, a team of two that includes the author) and a token
team read; decide in writing whether native code-owner review stays on; if the read fails, keep a
reviewed ownership snapshot in the base-commit policy file, and make the human path enforce
ownership from it before native review is removed; require at least two human members besides the
author in each owning team (design).

#### N5. Per-person track records return, on the merge path

Blocker for comprehension (CO-4) and readiness (IR-3, in part); Major for zoom-out (ZO-9),
structural (ST-8), inventive (IC-16), design (DES-12).

Stage 1 "holds the person to their own record" (hypothesis:312, :368-370). OD9 says "roles and
agents, not people" (:526), and round 1's lenses agreed 7 of 7. In a team of ten a revert and
rejection rate per account is a defect rate per engineer; keyed hashes re-identify, and the key
would sit in the gate. "Rejection rate" is undefined: if it counts changes requested, reviewers have
a reason to hold back, bending the labels the loop learns from (comprehension). At a 0.2% revert
rate everyone has zero until their first, which then bars them (zoom-out). An account's record mixes
its owner's work with every agent version they used (inventive, design). A nightly recount can
grant eligibility with no review. Lenses: keep measured records for bot accounts only; person
accounts qualify by a fixed rule at the narrowest tier; tripwires pause a class and repository, not
a person; automatic recounts only narrow. Otherwise name the reversal with an ADR, owner, retention
and appeal.

#### N6. Blinding as written cannot hold

Blocker for comprehension (CO-1, CO-2), inventive (IC-4); Major for design (DES-6), codebase
(CB-8), readiness (IR-8), structural (ST-6), zoom-out (ZO-12, ZO-13).

The score table and its thresholds sit in a file every reviewer and agent can read, and the
features are base-branch facts, so stage 3 can be computed, and tuned against, before a push.
"Never given to model reviewers" is advisory. A delay "anyone can use to stop" must be visible,
against "eligible pull requests show nothing" (:497-498); the gate's status reason codes
(`design:618-622`) and decision comment reveal it too. Among pull requests that pass the public
stages and still go to a person, the share that are held out is h / (h + (1-h)·r), where h is the
holdout share and r the classifier's reject rate; when r is small, a reviewer knows their review is
a label (inventive). Visible `risk/` labels mark excluded pull requests. GitHub records no views, so
"whether a reviewer saw them" cannot be recorded (comprehension, structural). Neither reference
system blinds (zoom-out).

Most lenses would hide only the classifier's verdict and holdout membership, make holdout and
ineligible pull requests identical in every public output, and measure how guessable the holdout is
rather than assume it is blind (codebase, comprehension, design, readiness, inventive, structural).
Zoom-out would post nothing in shadow and certify on a random post-merge audit instead; structural
would treat the whole shadow period as a 100% holdout. Posting any score needs an ADR superseding
ADR-0035.

#### N7. The funnel replaces deny-by-default classes, and "day one" contradicts "every stage must pass"

Blocker for structural (ST-1); Major for zoom-out (ZO-4, ZO-21), comprehension (CO-13), readiness
(IR-18).

The design's gate qualifies a pull request only if one class allows every changed file
(`design:223-224,655`). Round 2's stage 2 is a deny list and stage 3 admits any other path that
scores low, so the test-only, comment-only, formatting, generated and inert-additive classes the
design ruled out for stated reasons (`design:192-197`) come back unnamed. Day one runs stages 1, 2
and 4 to 7 with the score in shadow (:432-434), while a stage that lacks its input sends to a person
(:307-308): either nothing merges through the funnel on day one, or a language model alone judges
behaviour and the record is "clean" only because no incident data exists yet. Docs-only runs
through native settings, a second unreviewed path with different author rules. Everything waits on
PR-61 to PR-65, rollout step 3 and G8's four-week shadow. Structural's fix: each class is an
allowlist plus a declared set of required stages (docs-only: 1, 2, 5, 6, 7; a scored class adds 3
and 4), and each ruled-out class returns by name with a reason.

#### N8. A larger build for one maintainer, and a funnel that shrinks the population to certify

Blocker for zoom-out (ZO-1, ZO-2); Major for zoom-out (ZO-3), comprehension (CO-8); design
(DES-18) and inventive (fixed limits) give yield figures.

Round 2 has about sixteen parts to build and run, on top of PR-61 to PR-66, for a project "run by
one person for about ten users" (ADR-0029). GreenLight alone is about 6,200 lines across 38 modules
and covers only four of those parts. Several defaults pick the larger option (OD6, OD7, OD16).

With no failures seen, a bound below a target needs about 3 divided by the target in accepted cases.
Seven conjunctive stages shrink the stream those cases come from. Yield estimates, all assumed:

| Lens | Assumptions | Labels a week | Weeks to 60 (5%) | Weeks to 300 (1%) |
| --- | --- | --- | --- | --- |
| zoom-out | 100 a week; stages 1, 2, 4 pass 90%, 60%, 50%; stage 3 at 20%; all reviewed in shadow | about 5.4 | about 11 | about 56 |
| zoom-out | as above, stage 3 at 5% | about 1.4 | about 44 | about 220 |
| zoom-out | after go-live, 10% holdout | about 0.5 | about 120 | about 600 |
| inventive | 100 a week; 30% eligible; 20% holdout | about 6 | about 10 | about 50 |
| design | 50 a week team-wide; 20% eligible; 20% holdout | about 2 | about 30 | about 150 |

Under OD1's severe-only definition (1 revert in 467 pilot merges, `baseline:46`), merging everything
already meets 1% in expectation, and 300 cases hold about 0.6 expected severe events, so no ranking
can show a gain (zoom-out). The holdout produces review verdicts, not severe failures (structural,
comprehension). Per-source and per-repository cells split every count again.

#### B4 and B6 (round 1, still open): no target sheet and nothing measured on team data

Blocker for design (DES-18) and zoom-out (ZO-17); Major for inventive (IC-18), readiness (IR-12,
IR-18); all seven mark B6 open. OD1's target and OD15's holdout share are "set from the target
sheet", which does not exist. PR-60 has not run on a team repository (`baseline:170-178`). Q4 is
"assume yes" and G7's sandbox test has not run. Round 2 adds reversals on reference-system evidence:
RADAR rests on 535,000 diffs, a score used for years before it gated, staged rollout and no random
assignment. Its mechanisms transfer (privilege split, schema-checked verdict, revert guard, people
first, size gate); its thresholds and safety ratios do not (zoom-out). Readiness lists the missing
numbers: lookback, revert and rejection limits, minimum count, size limits, X%, model and timeout,
delay length, the "linked" window, holdout share, replay window and sample, refit cadence, daily
caps, and each class's target.

#### B5 (round 1, still open and larger): the ledger has no data model

Blocker for readiness (IR-13), structural (ST-4); open for all seven. New kinds of record: stage
results, feature vectors, commitments and reveals, holdout draws with probability, delay starts and
vetoes, pauses, register and count snapshots, per-run classifier verdicts, deploys and events. OD7
lists contents but no keys, writers, as-of times, finality or versions. Once a pinned gate reads a
format it freezes (ADR-0016). GreenLight's ledger needed hand-applied migrations, including a key
change, and its table defaults `shadow` to false, meaning authoritative
(`greenlight/sql/005_alter_greenlight_pr_state_add_shadow.sql:40`). A holdout keyed per head
re-draws. Without as-of snapshots, replay and stage 1 include the judged pull request's own outcome.
Next: a ledger-schema sibling before any writer; required fields with no defaults (`shadow`,
producer and version, schema version, `observed_at`, `valid_as_of`, numeric repository ID, source
tier); a strict decoder that fails closed; readers accept versions N and N-1.

### Major risks, by theme

#### The funnel and the rules-versus-learning split

| Stage or loop | Kind | What it can do | What it cannot do | Lenses' verdict on its side of the line |
| --- | --- | --- | --- | --- |
| 1 Author and source | Rules over counts | Limit the funnel to accountable owners and onboarded bots | Read teams without an App (unverified); tell an agent from its owner | Right kind, conditional (7): needs a snapshot or team read, bots-only records, push actors, recounts that only narrow |
| 2 Hard exclusions | Rules | Keep paths, size, drafts, forks, incidents and people's reviews out | Detect "cannot be reverted cleanly" beyond `risk/data` paths | Right side (5); conditional (2): the revert part is really stage 4's job |
| 3 Risk score | Learned, evaluated by rules | Rank ordinary changes no rule names | Stay hidden; resist splitting; show a gain under severe-only labels | Conditional (5): absolute cut-off, sealed or base-only features, one evaluator; right (1); not in v1 (zoom-out) |
| 4 Change classifier | Learned, reject-only | Read whether a change alters behaviour | Resist text the author wrote; repeat its own verdict | Conditional (7): no credit, positive pass only, sticky, canaries, pinned model |
| 5 Exact-commit checks | Rules | Bind a pass to one head, base and policy | Survive base-only updates without carry-over | Right side (7) |
| 6 Landing, pre-merge hold | Rules | Bound the damage of a wrong pass | Stay invisible; end without a re-run trigger | Right side (7); must be visible |
| 6 Staging soak variant | Rules | Catch failures before production | Avoid holding every later merge; be enforced by the gate | Wrong place (7): a pipeline control |
| 7 Tripwires | Rules | Act on the first bad outcome | Attribute a batched event; resist title-based reverts | Right side (5); conditional (2); needs "linked" defined and content-based revert detection |
| Loop: risk-score refit | Offline fit, reviewed pull request | Move stage 3 on evidence | Replay exactly without stored vectors; certify without fresh windows | Right side (5); conditional (2) |
| Loop: classifier policy | People edit policy, replay checks | Change categories and prompt on evidence | Replay a varying model exactly; survive a silent model change | Right side (6); conditional (1): pin the model |
| Loop: source records | Nightly recount by rules | Remove a source after failures | Grant without review; be kept per person | Five lenses: acceptable only if it only narrows; zoom-out and inventive: bots only |
| Loop: finding confidence | Person changes a ceiling | Supply evidence | Affect the merge decision | Right side (7); out of scope here (zoom-out, structural) |
| Loop: thresholds | Reviewed pull request | Widen or narrow a cut-off | Work as a live percentile | Right side as reviewed pull requests (7); six require absolute cut-offs |

* **Inputs the author still shapes.** (design DES-10, structural ST-15, codebase CB-14,
  comprehension CO-1, inventive IC-7) The history cap ranks files by the pull request's own counts
  and does not hold the label (`cmd/reviewer/riskcmd.go:296-316`); the window starts from the
  clock (`:319`); two revert detectors disagree; `monotonize` after fitting does not stop
  splitting; whether interaction terms can lower the sum is unverified. Fix: the cap holds the label
  or marks the evidence incomplete (not eligible); no interaction terms with author features; a
  property test; stage 2 reads a recomputed record, never labels.
* **No caps and no defence against splitting.** (zoom-out ZO-4, inventive IC-7, design DES-10,
  structural ST-9, readiness IR-12) RADAR caps each source's daily volume (lessons:30); round 2
  dropped it. Daily caps per source and repository, a budget of unreviewed lines per owner group,
  and size scored over all unreviewed change on a path since its last human review.
* **The classifier's shape is not chosen.** (readiness IR-9, zoom-out ZO-10, design DES-15,
  structural ST-16, codebase CB-6) An agent reading a checkout, as GreenLight does, or a single
  completion over the diff, as this repository's lane does (`internal/laneb/review.go:84-94`). A
  default-branch job reading untrusted content while holding the model key resembles what ADR-0018
  refuses for `pull_request_target`; ADR-0012's secrets scan is not mentioned; a trusted job that
  runs `reviewer` with the pull request's checkout as root would read its `.review/config.yaml`,
  which sets the API base URL and plugin commands (`internal/config/config.go:25-47,104-108`). Lean:
  a single completion on a diff fetched through the API, with no checkout and no tools; secrets scan
  first; the root is always the default-branch checkout.
* **The existing lane's live injection path.** (all seven: CB-5, IC-3, DES-15, ST-16, ZO-20, IR-9,
  CO-11) `guidance:` entries and contents come from the pull request's working tree
  (`internal/laneb/gather.go:39-47`); only prompt overrides are refused when the change edits them
  (`review.go:43-51`); CLI providers start with no working directory
  (`internal/model/clisub.go:91`), so may load the checkout's agent files (unverified). Read
  guidance at the base commit or refuse changed guidance; start CLI providers in an empty directory.
* **OD16's veto comes from the pull request's own workflow.** (codebase CB-13, comprehension CO-16)
  A forged clean log removes it, and an ADR-0012 secrets hit switches the lane off; a missing log
  must mean not eligible, and the log must come from the trusted job.

#### Authority and the ledger

* **Pause state has no home.** (readiness IR-10, structural ST-14, design DES-11) A tripwire writes
  a pause into the store; its release is a pull request in the policy file; which wins is undefined,
  and an old release could cancel a newer pause. One state machine per source, class and repository;
  pauses append-only, keyed by incident; a release names the pauses it clears; deny always wins.
* **The kill switch turns on without a pull request.** (design DES-20) A repository variable set to
  `on` enables classes (`design:646-647`). Off should need nothing; on should also need a policy
  entry.
* **Nothing wakes the gate when a delay ends.** (readiness IR-4, codebase CB-12, design DES-7,
  inventive IC-11) Events are only a doorbell (`design:630-632`); re-running a required workflow on
  a schedule is unverified; the veto is undefined. Define the veto as a changes-requested review by
  a writer who is not the author, and sandbox-test the re-run.
* **Observability against blinding.** (codebase CB-16, comprehension CO-21) Triage needs each
  stage's inputs and run IDs; "why didn't my pull request merge?" cannot be answered without
  revealing eligibility, so the maintainer becomes the help desk. Operator-only per-stage rows,
  alerts on recording lag and classifier errors, reasons shown for stages 1, 2, 5 and 6, and one
  "needs a person" reason for the rest.
* **GreenLight claims to correct.** (codebase CB-17) Its land gate also needs an App approval; it
  does not bound eligibility by path and uses its merge rules, not CODEOWNERS; the replay figures
  (20%, at most 1,000, three runs) are not in the copy and remain unverified.

#### Hidden scores and the holdout

* **The seal.** (codebase CB-7, readiness IR-7, structural ST-5, comprehension CO-6, inventive
  IC-5, zoom-out ZO-12, design DES-6) A hash of the inputs proves which inputs were used, not when
  the output was fixed; GreenLight's input hash is change detection, "not a secrecy mechanism"
  (`greenlight/src/greenlight/pr_hash.py:3-4`). Commit-and-reveal: at computation time post
  H(nonce, score, verdict, table hash, classifier version, input hash) on every pull request,
  eligible or not, and reveal the values and nonce later. Keep a separate input hash as the G9 land
  guard. Codebase lists what the input record must hold, including the time used as "now".
* **The trigger.** (comprehension CO-5, inventive IC-5, readiness IR-7, structural ST-6, design
  DES-6, zoom-out ZO-12) The only human test is "not a Bot account and not the author"
  (`cmd/reviewer/outcomes.go:382-395`). A one-line comment review stays in the funnel (stage 2
  excludes only changes requested or approval), so the agent tunes later pushes; one reveal reveals
  every later head; a review-triggered workflow probably runs the pull request's own file
  (unverified). Options: reveal at merge or close (design, structural); or on the first approval or
  request for changes by a writer who is not the author, posted by a scheduled job (comprehension,
  inventive, readiness). Any person's review removes the pull request from the funnel for good.
* **Early reveal.** (comprehension CO-7, readiness IR-7, inventive IC-5) Who asks and how are
  undefined, and the author's agent could ask, push and ask again. Allow it only to a writer who is
  not the author, through a default-branch dispatch, with the pull request losing eligibility for
  good; or serve it to operators from the store.
* **Holdout yield and metric.** (comprehension CO-8, design DES-18, zoom-out ZO-2, structural ST-12)
  See N8's table. Reveals teach reviewers what eligible looks like. OD1 has no metric that uses
  holdout verdicts. Add one, and give a per-volume table of blinded labels a week.
* **"Report a wrong verdict."** (comprehension CO-22, structural ST-15, design DES-13) An agent can
  file one under a person's account, the issue shows the verdict to everyone, and ADR-0024 rejected
  asking reviewers for feedback. A person confirms each report before it becomes a label.

#### Refits and replay

* **Exact replay needs stored inputs.** (zoom-out ZO-15, readiness IR-6, codebase CB-10, structural
  ST-12, comprehension CO-9, inventive IC-13, design DES-13) Recomputed features drift (clock
  window, expiring index artifacts, nightly counts). Store the feature vector, table hash and score
  per decision; replay re-evaluates stored vectors with no API calls; older rows are approximate.
* **One refit, N pull requests, and no one to open them.** (zoom-out ZO-14, readiness IR-5,
  structural ST-11, comprehension CO-9, codebase CB-10, design DES-13) `Writer` has no push or
  open-pull-request verb (`internal/ghclient/write.go:13-28`) and ADR-0018 forbids pushing; a pull
  request opened with `GITHUB_TOKEN` may start no checks (unverified); the strict policy decoder
  makes pinned older gates reject new keys and fail closed; files over 1 MB cannot be read. Keep the
  table in its own file, pinned by hash, with policy version 2; one canonical organisation table; a
  person runs a command to open the pull requests, or each repository's workflow fetches a signed
  table.
* **What a person can approve.** (comprehension CO-9, inventive IC-13, design DES-13, structural
  ST-12) Held-out numbers barely move ("0 of 40 failed, upper bound about 7%"), the newly qualifying
  list is uncapped, and "outcome so far" is after review and provisional for 14 days. Machine checks
  in the refit pull request's CI: one-way property, upper bound at or below target on a fresh time
  window used once, no newly qualifying pull request with a severe outcome or a review that changed
  it, newly qualifying share under a cap. The person reads at most about 10 examples. A refit and a
  threshold widening never share a pull request.
* **Classifier replay.** (readiness IR-6, design DES-14, inventive IC-14, comprehension CO-10,
  structural ST-12, zoom-out ZO-15) GreenLight's pattern is up to 6,000 runs (unverified); scaled to
  this team, about 1,440 to 1,560. No token figure exists; a provider model change between arms
  confounds the result; no rule says what blocks. Pin a dated model ID in the policy; a fixed
  stratified set of 100 to 200 (every known-bad, canary and holdout case) or a golden set of about
  50; block on any known-bad or canary that newly passes; state a token and hour budget.

#### Accounts and agents

* **Agents count as human reviewers.** (design DES-4, comprehension CO-5, zoom-out ZO-12, codebase
  CB-14) Machine-user accounts are of type `User` (unverified), and the human path accepts any
  non-bot, so two agent accounts could approve each other outside the funnel, and holdout labels can
  be an agent's. The agent register should double as a deny list for the human path and for labels.
* **Stage 1 binds to the author, not the pusher.** (codebase CB-4) Anyone with write access can
  push to an eligible person's branch, and `TimelineEvent` reads no actor. Require every push on the
  head to come from the accountable account or a bot registered under it. Count only human-reviewed
  merges above a size towards a record (codebase, structural).
* **Incentives.** (comprehension CO-17) "Agent signs may only tighten" teaches teams to strip
  trailers; a new bot has no record while a personal account qualifies at once; fix-forward never
  trips. Tighten on each bot's measured record; let a new bot inherit its owner's record for a
  trial; make an audited fix-forward pause the class.
* **Identity tiers.** (inventive IC-9, structural ST-8, design DES-12) Person-account pull requests
  at the narrowest tier only; widening needs a bot identity with its own record; a change of agent
  version sends a source back to shadow. Inventive adds optional owner attestation by a commit
  signed with a key needing a physical touch (GitHub's verification unverified).

#### Deploys and attribution

* **Staging is a label tier, not the landing delay.** (all seven: ZO-16, IR-11, CB-12, ST-13,
  CO-18, IC-11, DES-16) Holding one merge's production deploy holds every later merge, is enforced
  by a deploy job `reviewer` does not own, and contradicts OD13 and OD19. A deploy hold, if any,
  belongs to the pipeline, reading a published list of unreviewed merges in the range.
* **Tripwires over batches.** (readiness IR-10, structural ST-13, inventive IC-12, design DES-16,
  comprehension CO-18, zoom-out ZO-16) "Linked" is undefined, so either every batch event pauses
  everything or nothing ever trips. The lenses converge: a severe event in a deploy containing an
  unreviewed merge pauses that class in that repository until a person records attribution; trip
  automatically only on evidence naming one pull request; record the order suspects were shown;
  state the expected pause rate.
* **The deploy contract.** (readiness IR-11, codebase CB-12, CB-15) Manual deploys outside Actions
  may record nothing (unverified); there is no commits-between-refs read (`Compare` returns only the
  merge base, `internal/ghclient/stream.go:122-138`); "staging failure" is undefined. One shared
  deploy step for every deploy job, a paged commit-range read, and a closed list of staging events.
* **Zoom-out's limit.** In version 1, only repositories that deploy every merge get unreviewed
  merges (ZO-16).

#### The public-data prior

(All seven: ZO-5, IR-15, CB-11, ST-19, CO-20, IC-17, DES-17.) "Never grants" is false once the
granting model "starts from and is pulled towards" it, and an EBM has no native prior. The test is
decided on low-volume repositories, which have the fewest failures, using outcomes after review;
"beats" and the bands are undefined. Transferable one-way features reduce to size and path, which
is the test's own baseline. Every AIDev row gets `risk/history` false (the window runs from the
clock), and reach and CODEOWNERS are mostly absent publicly. Labelling cost is roughly 0.3 to 1
million API calls (design; unverified). For this team, its own backfill is the pool, so AIDev
matters only to an organisation with no history. The licence question is settled per the
hypothesis. Recommendation: defer or drop; ship the size-and-path rule as a hand-set table; if
kept, pre-register metric, minimum failure count, margin and "a null result means drop", and keep
it out of the granting table.

#### First install and volume

* **Percentile thresholds.** (design DES-9, structural ST-10, comprehension CO-12, inventive IC-15,
  zoom-out ZO-14, readiness IR-5) A live percentile changes eligibility with no pull request, breaks
  G9 and exact replay, needs a store read on the merge path, gives riskier sources looser cut-offs
  and means nothing at 5 a week. Absolute cut-offs per class, chosen at refit, checked against the
  bound; below a minimum count the class is closed and falls back to the organisation pool, then
  rules only.
* **Authority split too finely.** (zoom-out ZO-2, comprehension CO-12) OD11's per-source,
  per-class, per-repository cells will mostly never fill. Grant at organisation by class; sources
  may only tighten.
* **Busy repositories stall.** (design DES-7, inventive IC-10, comprehension CO-19, structural
  ST-2, readiness IR-4, codebase CB-9) At about two merges an hour, every merge forces an update, a
  new head, a restarted delay and a new model run. Reuse the human path's carry-over
  (`design:638-645`): keep stage 3 and 4 results and the delay across base-only updates when the
  patch is unchanged and no touched file changed on the base.

#### Cost and upkeep

* **Scope.** (zoom-out ZO-1) About sixteen parts; each part beyond the first version should wait
  for a written trigger.
* **Classifier cost.** (design DES-14, all assumed) 300 to 1,500 runs a week per top repository,
  about 30 to 450 million tokens and 3,000 to 15,000 runner minutes; a 5-minute scan alone is about
  2,000 runs a week per repository; shadow on every pull request doubles it. Run stage 4 last, on
  candidates plus a recorded share; a `workflow_run` trigger plus a slow sweep (unverified); a
  weekly token budget that fails closed.
* **API calls.** (readiness IR-4) About 30 reads per head and base across about 300 heads a week,
  plus base moves: tens of thousands of calls a week per busy repository against about 1,000 an
  hour (unverified).
* **New GitHub reads.** (codebase CB-15) Team membership, collaborator permission, timeline actors,
  additions and deletions, issues by label, check runs, deployments and statuses, releases, commits
  between refs, a workflow re-run, `merged_by`, `auto_merge`, review author association, and branch
  and pull-request creation for refits. Each is a method, a test and a permissions review.
* **Training toolchain.** (readiness IR-14) EBM fitting is a Python library; it needs its own
  directory or repository and licence check, with Go reading only the JSON table, and tests for the
  one-way property, determinism and a round trip through the Go evaluator.

#### Recorded decisions this changes

| Decision | What in round 2 changes it | Named in the hypothesis? | Raised by |
| --- | --- | --- | --- |
| `design:902`, no model call on the merge path | Stage 4 | Yes | all seven |
| `design:599-601`, import allowlist; 60-second budget | Gate evaluates stage 3 or reads the store | No | all seven |
| Deny-by-default classes (`design:223-224,655`); ruled-out classes (`:192-197`) | Stage-2 deny list plus stage-3 score | No | structural |
| Non-goal "merging by risk score" (`design:175-177`) | Stage 3 | In part | structural, design, readiness, codebase, comprehension |
| Alt-3, "the model lane may veto and never approve" | Stage 4's required pass | In part | structural, inventive |
| G9 and G11 | Stage records, table hash, snapshots | In part | structural, design, readiness |
| Q4, Q7 | "Assume yes"; a store row as authority | In part | all seven |
| Alt-10, Alt-14, Alt-15, Alt-19 | Reveal on review; classifier on the merge path; organisation model; store as decision record | No | structural |
| Gate rulesets (`design:664-670`); G8 | Code-owner review against stage 1 | No | codebase, design, comprehension, inventive, structural |
| ADR-0008, ADR-0016, ADR-0024 | A ledger as source of truth; wrong-verdict reports | No | structural, readiness, codebase, comprehension |
| ADR-0009 | Recorder, classifier and training must fail loudly | No | design, readiness, structural, codebase |
| ADR-0012 | A new model call on the head checkout | No | design, readiness, structural |
| ADR-0018 | Training pushes; a key beside an untrusted checkout; `id-token` | No | design, codebase, readiness, structural |
| ADR-0035 and G2 | Scores posted after review; "safest X%" reads as safe | No | design, codebase, comprehension, readiness, structural |
| OD9 and round-1 agreement 7 | Per-person records in stage 1 | No | six lenses |
| Round-1 contradiction I and L-A | The gate reads the store | No | structural, inventive, design, comprehension |

New ADRs start at 0041; the design reserves 0037 to 0040.

#### Terms

(comprehension CO-14, CO-15; structural ST-17, ST-21) "Source", "eligible", "qualify", "shadow",
"record", "ledger", "store", "policy file", "landing", "merge class" and "safest" each carry two or
more meanings, some clashing with the design's. The requester's confidence number has disappeared
without being named; structural and comprehension suggest "every input was computed, otherwise not
eligible" (round-1 L-F), said to the requester. Both ask for a Terms section, stable IDs for stages
and loops, round 1 moved to an appendix, and siblings for the funnel, the ledger schema, the
classifier and the release record.

### Contradictions, inventive patterns and the Ideal Final Result

**Fixed limits (inventive).** No misses in n cases bounds the miss rate below about 3/n. GitHub
cannot tell a person from an agent using that person's account. The author writes the text the
classifier reads. A table in a file everyone can read can be computed by everyone. A model verdict
is not exactly repeatable. What was never recorded cannot be backfilled. An event after a deploy of
k pull requests is ambiguous among them. A veto window must be visible to those who could use it.

| # | Contradiction | Pattern | Secondary cost | Other lenses with the same answer |
| --- | --- | --- | --- | --- |
| IC-1 | One convenient store versus a merge path the pull request cannot reach | Inversion: the gate is the authority, the store a learning copy; Segmentation: grant-capable apart from deny-only signals | More gate work; the verdict needs another route; snapshots go stale | zoom-out, design, readiness |
| IC-2 | The classifier must read the change versus it must not be steerable by its author | Blessing in Disguise: canaries; Extraction: a rule confirms the category; Segmentation: per hunk | About twice the model calls on canary runs; canary upkeep | design, readiness, structural |
| IC-3 | Repository guidance versus guidance the pull request can write | Extraction: instructions from the base | Guidance changes apply only after merge | codebase, design, structural, zoom-out |
| IC-4 | An explainable public table and a visible veto versus hidden scores | Segmentation: hide only verdict and holdout; Extraction: blind audits | Audit time; a seeded band makes replay chance-dependent | comprehension, codebase, design, readiness |
| IC-5 | Proof before review versus exact replay | Preliminary Action: commit-reveal; seal the inputs themselves | Nonce handling; feature vectors widen personal data | codebase, readiness, structural, comprehension |
| IC-6 | Re-judging every head versus varying verdicts and draws | Blessing in Disguise: sticky rejection; Preliminary Action: draw once per patch | Fixed pull requests go to a person; rebases look like retries | design, comprehension, zoom-out |
| IC-7 | Judging each pull request alone versus split changes | Dynamics: budgets; Segmentation: total unreviewed change per path | Throughput ceiling; bursts starve | zoom-out, design |
| IC-8 | Ownership eligibility versus no App and G8 | Preliminary Action: reviewed snapshot; Extraction: human path enforces ownership | Snapshot staleness; drift check off the merge path | codebase, design, structural, readiness |
| IC-9 | Accountability by account versus agents acting alone | Extraction: a factor the agent lacks; Dynamics: thresholds by identity clarity | Owner friction; signing setup | structural, design |
| IC-10 | Exact-commit binding versus model latency and up-to-date branches | Preliminary Action: memoise on the patch; Segmentation: rules first | A base change elsewhere can still matter | design, comprehension, structural |
| IC-11 | A pre-merge delay versus a staging soak owned elsewhere | Intermediary: the deploy job reads a published fact | Two delays to configure | all seven |
| IC-12 | Trip on first outcome versus batched attribution | Blessing in Disguise: a pause lifts only when attribution is recorded | Pauses from unrelated incidents; a person's time | readiness, structural, design |
| IC-13 | A person reviews every refit versus frequent refits | Self-Service: CI checks acceptance; fresh windows once per version | Fewer test cases; slower adoption | design, structural |
| IC-14 | Reviewed change only versus provider model drift | Segmentation: k runs; Beforehand Cushioning: plan model replacement | k times the cost; pass rate falls to p^k | design, comprehension |
| IC-15 | Per-repository thresholds versus tiny samples and a policy-only gate | Preliminary Action: absolute cut-offs at refit | The admitted share drifts and needs a monitor | design, structural, comprehension, zoom-out |
| IC-16 | A clean record per person versus OD9 | Segmentation: bots only; Inversion: automatic changes only remove | Weaker selection among person accounts | comprehension, structural, design, zoom-out |
| IC-17 | A day-one prior versus validation on local history | Inversion: ship a hand-set size-and-path table | Cruder shadow ranking for zero-history installs | zoom-out, design, codebase |
| IC-20 | One policy file versus concerns that change at different rates | Segmentation: one file and hash per concern | More files; consistency checks | readiness, structural |

**Round-1 contradictions.** I (a convenient home against a trust boundary) and L (rich features
against personal data) are reopened. K (agents and tools keep changing) is open. A, B, C, D, E, F,
G, H and J are partly resolved.

**Ideal Final Result (inventive, round 2).** The pinned `merge-gate` is the only authority. It
decides from three inputs the pull request cannot write: reviewed policy files at the base commit
(rules, a score table with absolute cut-offs, a source register, a team snapshot and caps);
GitHub's live state (approvals, checks, timers and deny-only pauses); and a classifier verdict made
inside the gate's own run from a diff fetched through the API, memoised on the patch, sticky on any
rejection, required on all k runs and checked with canaries. Nothing in the store can grant. The
store is the learning copy: sealed commit-reveal inputs, holdout draws made once per change, shadow
verdicts and deploys. It feeds refit pull requests whose acceptance criteria CI checks before a
person reads a bounded sample. Labels arrive from normal work: the holdout's first decisive review,
blind audits, and pauses that lift only when someone records attribution. Records exist for bots,
not people. There is no App, no service and no model server.

### Changes to the data inventory

* **Add** (structural, readiness, codebase, inventive, design): stage records keyed by patch
  identity, base, policy and table hash; feature vectors as computed at decision time, with the time
  used as "now"; commitments, reveals and early-reveal requests; holdout draws once per pull request
  with their probability; exposure as "labels present when the review was submitted"; per-run
  classifier rows (model ID, prompt and category-table hashes, attempt, error); canary results;
  count and register snapshots; pause and release events; timeline actors (who pushed); review
  author association and account type; `merged_by` and `auto_merge`; deployments and statuses for
  both deploy kinds; a closed list of staging events; triaged wrong-verdict reports.
* **Re-tag:** reviews from person accounts are "person-account labels", since an agent can submit
  them (design); per-account counts become per-bot counts (six lenses).
* **Remove or move:** the finding-confidence loop to its own note (zoom-out, structural); OD16's
  log only from the trusted job (codebase, comprehension); AIDev rows deferred (all seven).
* **Still uncorrected from round 1:** "everything that decides a label is read from the merge base"
  is partly wrong (codebase claim check); `metrics` does not read who resolved a thread
  (comprehension, codebase).

## Goals vs. Non-Goals

**Goals for a first version, as the lenses argue them.**

1. Close the live injection path in the existing model lane: guidance read at the base commit, CLI
   providers in an empty directory (all seven).
2. Answer what only GitHub and team data can answer: the Q1 team case, a token team read, Q4 and G7
   with identity bindings, a scheduled re-run of the gate, PR-60 on a team repository, and a target
   sheet with the rule-eligible share and holdout yield (all seven).
3. Fix the code defects that will feed authority: the history window as an input anchored at the
   merge base, the cap holding its label, one content-based revert detector, labels from the tool's
   own list, and a human test that is not just "not a Bot" (codebase, design, structural,
   readiness).
4. Write the funnel down as classes with declared stages, a stage-ownership table, a ledger schema,
   Terms, a supersession table, and a table of what each person sees (structural, readiness,
   comprehension).
5. Keep what GitHub deletes, with sealed decision-time inputs, off the merge path (design,
   readiness, structural, inventive, codebase).
6. Run the classifier in shadow and measure agreement with people, split votes, injection exposure
   and cost (all seven).
7. Ship rule-only unreviewed merges through `merge-gate`: ownership from a reviewed snapshot,
   deny-only tripwires, daily caps, a visible pre-merge hold and a holdout (design, structural,
   inventive, zoom-out, readiness).
8. A read-only release listing and one shared deploy step (all seven).

**Non-goals for a first version, as the lenses argue them.**

1. No stage-3 score with authority, and no percentile thresholds (zoom-out would leave stage 3 out
   entirely; the others put it last).
2. No public-data prior (all seven).
3. No store read on the merge path (zoom-out, design, inventive; readiness offers it as one of two
   options; structural and codebase would allow the store with tested identities).
4. No per-person track records (six lenses).
5. No score posted before merge or before a decisive review, and no blinding claim beyond the
   classifier verdict and holdout (most lenses; zoom-out: post nothing).
6. No deploy hold or rollback inside `reviewer` (all seven).
7. No training job that opens pull requests, and no organisation model fanned out across
   per-repository policy files (six lenses).
8. No finding-confidence loop in this design (zoom-out, structural).
9. No dependency on a GitHub App; zoom-out would still file the request now, off the critical path.

## Alternatives Weighed

Every alternative below is open: the author's round-2 responses accept a refit pull request and a
post-review reveal in principle, and decide none of these. Response 3 says rule-based systems "have
a part ... but also have limits"; that is not a rejection of Alt-F1.

### Carried from round 1

| Alternative | Status | For | Against | Lenses' recommendation |
| --- | --- | --- | --- | --- |
| H2. The round-2 funnel as written | Open: not decided by the author (confirmed for review, not adopted) | Follows RADAR's shape; rules hold the boundaries; no learned part approves alone; refits reviewed | N1 to N8 and B4 to B6 | Keep the shape, change the parts: classes with declared stages, store off the merge path, a no-credit veto, bots-only records, absolute cut-offs |
| Alt-F1. Rules only: more measured rule classes | Open: not decided by the author | Certifies soonest at these volumes; explainable; works on install | Coverage may stay small (docs-only was 3.2% of pilot merges); the author sees limits | The first route to authority (zoom-out, design, structural, inventive, readiness); learning enters as a veto, then a score inside a certified class |
| Alt-F2. A score only orders the review queue | Open: not decided by the author | No authority | Not revisited in round 2 | Round 1's split view stands |
| Alt-F4. Adopt an existing open-source scorer | Open: not decided by the author | Exists | Not revisited in round 2 | Round 1's view stands: an offline comparison at most |
| Alt-F5. Make a bad merge cheaper (default OD19: a parallel track) | Open: not decided by the author | A cheaper miss justifies a looser target; deploy holds and solo deploys fit here | Owned by the team's pipeline, not this tool | Keep it parallel and move the staging soak into it (all seven) |
| Alt-F6. Threshold from held-out cases with a stated bound | Open: not decided by the author | A stated bound; applies to rules and scores | Needs a fresh window per model version | The way an absolute cut-off is chosen at refit (design, structural, inventive, comprehension) |
| R1 to R3. Release record placement (default OD12: GitHub records first) | Open: not decided by the author | R1 needs no service | New in round 2: the reads do not exist; manual deploys outside Actions may record nothing (unverified) | R1, with one shared deploy step for both kinds (readiness, codebase) |

### Added by the lenses in round 2

| Alternative | Status | For | Against | Lenses' recommendation |
| --- | --- | --- | --- | --- |
| A1. The recorder's result as a workflow artifact, trusted by the run's own fields | Open: not decided by the author | No cloud credential on the merge path; reuses `scipfetch.Classify`'s binding | Artifacts probably readable by every repository reader (unverified); needs a branch field; whether a pull request's workflow can dispatch the recorder is unverified | Zoom-out and design; readiness's option A |
| A2. The classifier verdict produced inside the gate's own workflow run | Open: not decided by the author | Nothing outside the gate can grant; no store read | A model run of minutes inside the merge-path workflow, against the gate's 60-second budget (`design:913-916`; IC-10 on latency) | Inventive; not weighed by the others |
| A3. Signed stage records checked against a public key in the policy file | Open: not decided by the author | Neither bucket write access nor a forged comment produces a pass | Key handling; a key only default-branch runs can use is the same binding problem (unverified) | Worth weighing (structural, readiness) |
| A4. A cloud store on the merge path with tested identities (the hypothesis's path, made concrete) | Open: not decided by the author | One ledger; matches OD6 | Allowlist, budget, ADR-0004 and ADR-0028; unverified claims; project-role holders | Only with read and write sandbox tests, create-only writes, a retention lock, a daily audit and a second key (codebase, structural; readiness's option B) |
| A5. Who computes each stage | Open: not decided by the author | Options: the recorder computes 1 to 4 and the gate re-sums (readiness, codebase, structural); the gate computes rule stages live and the recorder writes only stage 4 (zoom-out, inventive); the gate computes stage 3 from base facts (design) | Each trades freshness, gate budget and a second implementation of the rules | Pick one; write the stage-ownership table first (all seven) |
| A6. A stage-4 veto with no credit, positive pass only, sticky, with canaries | Open: not decided by the author | The safety case holds with stage 4 deleted | More rejections; canary upkeep; about twice the calls on canary runs | All seven want some of these clauses as conditions of the amendment |
| A7. A single model completion on a diff fetched through the API, no checkout | Open: not decided by the author | Instruction files never present; reuses `internal/model` | Less context than an agent with file reads | Lean (zoom-out, readiness, inventive); a confined agent step otherwise |
| A8. Blind only the classifier verdict and holdout; accept a public score | Open: not decided by the author | Honest about what the table exposes; keeps the side-by-side label | Authors can tune against stage 3; holdout guessability must be measured | Most lenses (codebase, comprehension, design, readiness, inventive) |
| A9. No blinding: silent shadow, a visible landing window, a post-merge audit certifies | Open: not decided by the author (response 2 accepted a post-review reveal in principle; this would defer it) | No reveal machinery; the audit's bias is in the safe direction | Unread code reaches `main` before the audit | Zoom-out; related: structural's shadow as a 100% holdout, inventive's blind audits |
| A10. Commit-and-reveal, revealed at merge or close, or at the first decisive review | Open: not decided by the author | A reader can check the score existed before review | Nonce handling; reveals still teach reviewers | Commit-and-reveal (five lenses); trigger split: merge or close (design, structural), first decisive non-author review (comprehension, inventive, readiness) |
| A11. A reviewed ownership snapshot in the policy file in place of team reads | Open: not decided by the author | No organisation credential; reviewable; offboarding is a pull request | Goes stale; needs a drift check | All seven, if the token team read fails |
| A12. Measured records for bot accounts only | Open: not decided by the author | Keeps OD9; gives each agent its own evidence | Weaker selection among person accounts; pressure towards bot accounts | Six lenses |
| A13. Owner attestation by a hardware-signed head commit | Open: not decided by the author | Turns "unreviewed" into "attested by the owner" | Friction per pull request; GitHub's verification unverified | Inventive, as an option |
| A14. Absolute score cut-offs in the policy file | Open: not decided by the author | G9 and exact replay hold; no store read | The admitted share drifts and needs a monitor | Six lenses |
| A15. The score table in its own file; one canonical organisation table pinned by hash | Open: not decided by the author | Readable diffs; one review per refit; mechanical per-repository updates | The canonical table needs a home outside this repository (ADR-0010) | Readiness, structural, comprehension, inventive, zoom-out |
| A16. Refit pull requests opened by a person's command and checked by machine | Open: not decided by the author | No cross-repository write identity; the person reads examples, not tables | Slower; the acceptance criteria need one review | Codebase and readiness (who opens); inventive, design, structural, comprehension (checks) |
| A17. Version 1 without stage 3: rule stages plus the classifier veto, with caps | Open: not decided by the author | Certifies about five times sooner; no training toolchain or prior | No ranking of ordinary changes, which the author asked for | Zoom-out; the others put stage 3 last |
| A18. Classes as allowlists, each declaring the stages it requires | Open: not decided by the author | Keeps deny-by-default; day one means classes with no learned stage | Coverage grows class by class | Structural; consistent with design, zoom-out and inventive |
| A19. Daily caps per source and budgets per path | Open: not decided by the author | Blunts splitting; RADAR has them | A throughput ceiling; bursty repositories starve | Zoom-out, inventive, design, structural, readiness |
| A20. Unreviewed merges only in repositories that deploy every merge | Open: not decided by the author (response 6 asks that both deploy kinds be supported; this limits authority, not support) | Attribution needs no judgement | Batched repositories wait until attribution works | Zoom-out |
| A21. A hand-set size-and-path table in place of the AIDev prior | Open: not decided by the author | No training, labelling or transfer test | A cruder ranking for installs with no history | All seven, for early versions |

## Key Decisions & Staging for Next Steps

### Decided by the author

From "Context from the requester" (2026-11-28):

1. **Scope:** the per-pull-request risk and confidence numbers and the automated merge decision.
2. **Goal:** confidently merge low-risk pull requests without human review; the author expected a
   classification model and asked that alternatives be considered.
3. **Signals:** an inventory of all data from GitHub, the reviewer tools and public sources, then
   rank it and choose the training mix.
4. **Storage:** central storage is wanted; whether the workspace's cloud project suffices was asked,
   not decided.
5. **Proof:** ideally calibrated against post-merge outcomes and other negative events; human
   labels as a proxy.
6. **Volume:** many repositories, up to about 100 pull requests a week.
7. **Distribution:** work on install and improve, with some generalisation and some customisation.
8. **Deploys and events:** GitHub Actions and GitHub releases; no common incident, rollback or
   error record; a lightweight record and an API may be included.

From the round-2 responses (2026-11-29):

1. **Refit as a pull request:** "a great design addition", with data on changes to the fit and
   examples of pull requests that would now qualify.
2. **When scores are shown:** after reviews are submitted is "an acceptable solution", with a
   lower-priority contingency to see the score earlier.
3. **Rules and learning:** both have a part, and the design must show how each is used.
4. **Reference designs:** learn from RADAR and GreenLight.
5. **Agent accounts (OD17):** agents use engineers' own accounts and bot accounts; humans are
   accountable.
6. **Deploys (OD14):** automated deploys to staging and production, and batched manual releases;
   support both.
7. **Organisation owner (OD4, Q0):** assume a pinned required workflow and GitHub Apps are both
   available; an App is slow to obtain.

After this brief (2026-11-29), the author accepted the lenses' lean on every open decision
D1 to D8 below, and on the eleven challenged defaults that the leans imply. Recorded as decided:

1. **D1, ownership:** sandbox-test the Q1 team case and a workflow token's team read first; stage 1
   reads ownership from a reviewed snapshot in the base-commit policy file; native code-owner review
   stays on until the gate's human path enforces ownership from that snapshot.
2. **D2, records:** measured track records for bot accounts only. Person accounts qualify by a fixed
   rule at the narrowest tier, tripwires pause a class and repository rather than a person, and
   automatic recounts only narrow eligibility.
3. **D3, the store:** the merge decision never reads the store. The store is the learning copy. Amended by the author while drafting (2026-11-29): the gate never reads the store; the trusted jobs may read it for earlier rejections and holdout draws, with a locked retention policy and a daily check.
4. **D4, stage ownership:** one table states, for each stage, who computes it, from what, on which
   trigger, bound to what, stored where, and what the gate re-checks; records are keyed by the
   change's patch identity.
5. **D5, what is hidden:** only the classifier's verdict and holdout membership. Holdout and
   ineligible pull requests look the same in every public output. Records are revealed at merge or
   close. How guessable the holdout is gets measured, not assumed. Amended by the author while drafting (2026-11-29): the sameness holds on the pull request page, in the gate's status and in comments; the trusted jobs' artifacts, which repository readers can probably download, carry membership for the gate.
6. **D6, the amendment:** a model on the merge path may only reject; its pass earns no credit
   toward any target; only a schema-valid pass from a closed safe-category list counts; rules check
   that it covered every changed file; any rejection sticks for the pull request; a live pass needs
   every one of k runs; canaries test it; it runs outside the pull request and holds no write
   credential; its failure, absence or incomplete coverage means not eligible.
7. **D7, certification:** a merge class is certified on blinded review verdicts or a post-merge
   audit; severe outcomes (revert, rollback, linked incident) act as tripwires. A target sheet sets
   each class's target, the holdout share and the numeric defaults.
8. **D8, version 1 scope:** no public-data prior; the score table comes last, after rule classes,
   and only if they leave coverage the team wants. Day one's shadow ranking uses a hand-set
   size-and-path table.

After the design review (2026-11-29), the author rejected the reviewers' proposals to shrink
version 1 (DEC-1 to DEC-3, DEC-5 and DEC-6 in `../reviews/data-flywheel/consolidated_review_report.md`):
"Regardless of whether the recorder or store or shadow judge are needed, those components are
required to collect the data that would make future training possible. We want to build towards
collecting data to improve the tools long term." Collecting that data is therefore a goal in its own
right, and the recorder, the store, the shadow judge, the holdout, the seal and reveal, the target
sheet and the day-one ranking stay in version 1. On DEC-4 the judge stays an agent loop inside
`reviewer` and gains tools that list the change's files and read their diffs.

These also settle the challenged defaults as the lenses argue them: OD1 (certify on review
verdicts or audits, severe outcomes trip), OD2 (a score only inside a declared class), OD3 (the
table in its own hashed file, absolute cut-offs), OD5 (as D5), OD6 and OD7 (the store kept off
the merge path, holding nothing until its schema exists), OD8 (the collector does not write stage
results), OD10 (as D8), OD11 (organisation by class; sources only tighten), OD15 (per-tier
numbers in the target sheet), and OD16 (model-lane output comes from the trusted job, or is left
out of version 1).

Response 8 was a question; OD10's default changed as a result, which is a default, not a decision.
The round-2 hypothesis is confirmed for review, not adopted, and its 17 defaults can be overridden.
The lenses accept responses 1 and 2 in principle and challenge their mechanics (refit fan-out and
replay; the reveal trigger and what can be hidden). On response 7, all seven still want Q4 and G7
tested in a sandbox before anything depends on them.

### Defaults the lenses challenge

| Default | What the lenses argue | Lenses |
| --- | --- | --- |
| OD1 Failure and miss rate | Severe-only cannot show a gain at 1 revert in 467; the holdout measures review verdicts. Certify on the blinded review verdict or a post-merge audit; use severe outcomes as tripwires; add a holdout metric | zoom-out, structural, comprehension, design |
| OD2 What a score may do | Leave stage 3 out of version 1; use a score only inside a declared class | zoom-out, structural |
| OD3 How a score reaches the gate | The table is public, so not hidden; put it in its own hashed file, one canonical organisation table, with absolute cut-offs | comprehension, inventive, design, codebase, readiness, structural |
| OD5 Who sees scores | The first-review trigger is an oracle; hide only the verdict and holdout; reveal at merge or close or at a decisive non-author review; zoom-out would post nothing | all seven |
| OD6 Where the store lives | Larger than needed if the store is kept off the merge path as plain files; identity bindings untested otherwise | zoom-out, design, structural |
| OD7 What the store holds | The cache adds scope; nothing is held until a schema exists | zoom-out, readiness, structural |
| OD8 How rows are written | Nightly cross-repository counts cannot come from a per-repository job; the collector must not write stage results | structural |
| OD10 Starting model from public data | Defer or drop; ship a hand-set size-and-path table | all seven |
| OD11 Grain of authority | Cells too fine to fill; organisation by class, sources only tighten | zoom-out, comprehension, design, inventive |
| OD15 Label budget | The share comes from a sheet that does not exist and yields under one label a week per repository; give per-tier numbers | comprehension, design, zoom-out, readiness |
| OD16 Model-lane output | From the pull request's own workflow it can be forged and cannot veto; produce it in the trusted job or drop it from version 1 | codebase, comprehension, zoom-out |

The lenses support OD9, OD13 and OD19 but say round 2 contradicts them: stage 1's per-person
records (OD9) and the staging hold (OD13, OD19).

### Open decisions for the author

Only those a lens says block the next step.

| # | Decision | What it blocks | Lenses' lean |
| --- | --- | --- | --- |
| D1 | Native code-owner review under the gate, and how stage 1 learns ownership | Stage 1; rollout step 3 | Test first; a reviewed snapshot; native review stays on until the human path enforces ownership (all seven) |
| D2 | Per-person records: name the reversal, or bots only | Stage 1; the schema | Bots only (six lenses) |
| D3 | Whether the gate reads the store | The recorder's identity; gate changes; Q7 | Off the merge path (zoom-out, design, inventive); readiness offers it as option A; structural and codebase accept the store with tested bindings |
| D4 | Who computes each stage, and the record key | The recorder; the gate; replay | A stage-ownership table and a patch-identity key (all seven) |
| D5 | What is hidden, and when it is revealed | Shadow scoring; the holdout; ADR-0035 | Verdict and holdout only; zoom-out: nothing posted |
| D6 | The amendment's wording, including whether stage 4 earns credit | The ADR; any stage-4 authority | No credit, positive pass only, sticky, canaries (all seven, in part) |
| D7 | The target sheet: target per class, the certifying label, holdout share, the defaults table | Any authority; the holdout | Blinded review verdict or post-merge audit certifies; severe outcomes trip |
| D8 | Whether version 1 includes stage 3 and the prior | Build scope | No prior (all seven); no stage 3 (zoom-out), or stage 3 last (the others) |

### Suggested order of work

Each stage is useful if nothing after it is built. Stages 1 to 3 can run in parallel. The lenses
split on whether stage 6 or stage 7 comes first (comprehension, readiness and zoom-out put the
shadow classifier first; design, structural and inventive put the rule-only gate first); neither
depends on the other.

0. **Find out, with no code.** PR-60 on one team repository with its 30-item audit. Sandbox tests:
   the Q1 team case (a team of one, a team of two that includes the author); a `GITHUB_TOKEN` team
   read; Q4 and G7; whether a pull request's workflow can call, dispatch, read or write the
   recorder's store or artifact; whether a scheduled job can re-run the required gate; whether a
   review-triggered workflow runs the pull request's own file. Write the target sheet with the
   rule-eligible share, the changed-after-review base rate and holdout yield. Ask how manual deploys
   run. File the App request (zoom-out). *Stop rule (design, zoom-out):* if the holdout cannot reach
   the target's case count in a stated number of weeks, no learned stage may grant.
1. **Guard the existing model lane (one pull request).** Guidance and prompts read at the base
   commit, or refused when the change touches them; CLI providers in an empty directory. *Useful
   alone:* closes a live injection path.
2. **Fix and extend `reviewer outcomes` (one or two pull requests).** History window as an input
   anchored at the merge base; the cap holds its label; one content-based revert detector; labels
   from the tool's own list; author login and type, head and merge SHAs, CI at the merge commit;
   columns for which rule stages each past pull request passes, at its first-reviewed revision.
   *Useful alone:* shows whether anything predicts outcomes and sizes the rule-only funnel.
3. **Write it down (no code).** The funnel as a revision of the design's Part 4 (classes with
   declared stages), a stage-ownership table, Terms, a ledger-schema sibling, a supersession table
   from ADR-0041, and a table of what each person sees. *Useful alone:* removes the contradictions
   before code.
4. **Release listing (two pull requests).** A read-only listing of the pull requests in a commit
   range or deployment, with a paged commit-range read and one shared deploy step for both deploy
   kinds. *Useful alone:* release notes, a pre-deploy check and incident triage.
5. **Recorder, off the merge path (three or four pull requests).** A scheduled default-branch job
   that copies CI results and deploys, stores sealed decision-time feature vectors keyed by patch
   identity, draws holdouts once per pull request, and fails loudly; ADRs superseding ADR-0016,
   ADR-0024 and ADR-0009 for it. *Useful alone:* keeps what GitHub deletes and makes exact replay
   possible later.
6. **Classifier in shadow (about three pull requests).** A trusted job, single completion on an
   API-fetched diff, secrets scan first, safe-category table and closed reasons, k runs, canaries,
   sticky rejections logged, model ID pinned, nothing posted; a weekly report on agreement with
   first decisive human reviews, split votes, injection exposure and cost. *Useful alone:* shows
   whether the classifier deserves any authority, with no blinding problem.
7. **`merge-gate` with rule classes (PR-61 to PR-66, after Q4 is answered yes and G7 passes).**
   Docs-only and measured rule classes; stage 1 from the reviewed snapshot, bot records only; stages
   2 and 5; a visible pre-merge hold with a scheduled re-run; deny-only tripwires; daily caps; the
   kill switch needing a policy entry to turn on; a holdout. *Useful alone:* the first unreviewed
   merges, on rules.
8. **The classifier as a no-credit veto inside a certified class.** Its verdict reaches the gate by
   the route D3 settles. *Useful alone:* narrows a class that is already certified.
9. **The score table.** First in shadow, then as an absolute cut-off inside a class once the
   holdout bound passes; refit pull requests opened by a person's command, with CI acceptance checks
   and replay over stored vectors. Only if stage 7 leaves coverage the team wants.
10. **The public-data prior.** Only if stage 9 shows quiet repositories lack data, or an
    organisation with no history installs the tool.

**In parallel, owned by the team's pipeline:** make a bad merge cheaper, including any deploy hold
or solo deploys for unreviewed merges.
