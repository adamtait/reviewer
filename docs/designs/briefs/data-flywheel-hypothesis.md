<!-- SPDX-License-Identifier: MIT -->
# Data flywheel for risk and confidence: brainstorm input

* **Author:** adamtait
* **Date:** 2026-11-28
* **Status:** Input to a brainstorm. Not a brief and not a design. Round 1 (2026-11-28) was
  reviewed in [`data-flywheel-concepts_brief-round1.md`](data-flywheel-concepts_brief-round1.md). Round 2
  (2026-11-29), at the end of this file, replaces round 1's working hypothesis and has not been
  reviewed.
* **See also:** [`data-flywheel-inventory.md`](data-flywheel-inventory.md), the data that could
  be collected; [`data-flywheel-radar-lessons.md`](data-flywheel-radar-lessons.md), what published
  systems do.
* **Read against:** `risk-merge/10-baseline` (pull request #41), the top of the risk-gated merge
  stack.

## The ask

Collect data from the predictions `reviewer` makes and from how people use the reviewer tools,
and use it to feed back into, train and improve the risk and confidence predictions.

## What "prediction" means in the stack today

Two things in the stack could be called a prediction. Neither is a number, and neither is
learned.

1.  **The risk record** (`reviewer risk`, `internal/risk`). Nine GitHub labels from a closed
    list, each set by a rule: five by path patterns (`risk/auth`, `risk/data`, `risk/ci`,
    `risk/deps`, `risk/infra`), and four by fixed tests (`risk/wide`: more than 40 files or 3 or
    more owner groups; `risk/reach`: a changed symbol used from 10 or more other files;
    `risk/history`: a revert on a changed file in the last 180 days; `risk/review-config`). A
    repository can add patterns to the five path labels in `.review/risk.yaml` and can change
    nothing else. Everything that decides a label is read from the merge base. The record says
    where to look; it never says a change is safe (goal G2 of
    [`../risk-gated-merge.md`](../risk-gated-merge.md), ADR-0035).
2.  **A finding's confidence** (`pkg/finding`): `high`, `medium` or `low`, set by the analyzer
    that produced it. Confidence decides placement and nothing else: `high` is posted inline,
    the rest go into one collapsed summary comment (ADR-0017). The model lane has eight
    categories; four are capped at `medium` in code (`internal/laneb/categories.go`, ADR-0022),
    and a second model pass removes candidates it can disprove before anything is posted
    (ADR-0023).

The earlier brainstorm started from a third thing, a risk number and a confidence number per
pull request. The design rejected it (Alt-1, Alt-2) until it "passes a recall test on a corpus of
known-bad pull requests built from `reviewer outcomes` data".

## What is already measured

| Command or source | What it records | Where it lives |
| --- | --- | --- |
| `reviewer metrics` (ADR-0024) | Per rule id: inline threads resolved, open and outdated, and findings that went to the summary. Acceptance is resolved ÷ (resolved + open). | Recomputed from GitHub thread state on each run. Nothing stored. |
| `reviewer outcomes` (pull requests #30, #32) | Per merged pull request: an outcome label (`reverted`, `hotfixed`, `modified-later`, `not-checked`, `clean`), a first-review label (`changed-after-review`, `unchanged-after-review`, `no-review`, `unknown`), hours to first approval, and its `risk/` labels. Per label: how often it fired, and median hours to approval with and without it. | Recomputed from GitHub on each run. Printed as markdown or CSV. |
| The workspace request log (`internal/workspace/obs`) | One line per request: user, repository, pull request, commit, route name, duration, outcome. A "this was wrong" report on a navigation result is a log line too. No source, search text or conversation text. | The platform's log. Only the operator reads it. |

So two feedback loops exist already, both closed by a person: read the `metrics` table and
delete a rule; read the per-label table and delete a label that fires on more than half of pull
requests for 4 weeks (G6b).

## What nothing records today

*   **Whether a risk label was right.** `outcomes` joins labels to approval time, not to
    outcome labels. Both are columns in its CSV, so the join is possible by hand.
*   **Whether a summarised finding was right.** A summary comment has no thread, so the four
    capped model categories have a count and no outcome. ADR-0024 names this as its sharpest
    limit and offers no signal for it.
*   **What the tool decided not to say.** Candidates removed by the disproof pass, findings
    outside the changed lines, and findings in an unknown category are dropped and leave no
    trace. There is no data about misses.
*   **The level a finding was posted at.** The comment marker carries a fingerprint and a rule
    id, not confidence or lane. Inline or summary can be read from where the marker sits;
    `medium` and `low` cannot be told apart.
*   **Why a label fired, in a form a program can read.** The reasons are in the comment's
    visible text. The hidden list names labels only.
*   **Any link from workspace use to a prediction.** The workspace does not read or show the
    risk record or the tool's findings. Its log says which pull requests, files and lookups a
    person requested, and nothing about what they concluded.

## What the numbers are today

*   The pilot (`../trials/risk-gated-merge-baseline.md`) read 467 merged pull requests across 8
    repositories, none of them the team's: 1 reverted, 80 `hotfixed` (17%), 127 `modified-later`
    (27%), 13 `not-checked`, 246 `clean`.
*   All 467 are `no-review`. There is no approval time and no first-review label anywhere yet.
*   `hotfixed` has not been audited. A read of titles and branch names found 20 of 29 pairs
    plausible.
*   `reviewer risk` has run on one scratch repository and three dry runs. No repository has
    `risk/` labels on its history, so the per-label table is empty everywhere.
*   The workspace "has not yet been used by a team" (README).
*   The team is about 10 engineers and dozens of pull requests a week, more than 90% written by
    coding agents (the design's Overview; not measured here).

## Recorded decisions this idea touches

*   **G2, ADR-0035.** The label set is a fixed list, a test fails if a name is added, and a pull
    request cannot change its own record.
*   **Alt-1, Alt-2, ADR-0017.** No combined or learned score, because "why did this score 0.31"
    has no answer and a miss rate cannot be shown at this volume.
*   **Alt-3.** Evidence a pull request produces may raise risk and never lowers it.
*   **Part 3 of the design.** No outcome label feeds a merge decision until a hand-audited sample
    of 30 agrees with it at 90% or better.
*   **Non-Goals of the design.** "Collecting outcome labels inside the review workspace."
*   **ADR-0022.** Ceilings are in code and only cap; nothing promotes a finding. Its "revisit
    when" is a taste category whose acceptance in `reviewer metrics` matches `correctness/bug`.
*   **ADR-0024.** Rejected: storing outcomes in a database, and counting reactions or asking
    reviewers for feedback ("a request nobody grants twice").
*   **ADR-0008, ADR-0016.** The CLI keeps no state between runs; GitHub comments are the store.
*   **ADR-0029, ADR-0032.** The workspace has no database and makes no writes.
*   **ADR-0010.** No repository, organisation, file or symbol name from a team repository enters
    this repository's history.

## Questions the hypothesis depends on

Asked in chat on 2026-11-28; answers go under "Context from the requester" below.

1.  Which predictions: the `risk/` labels, the finding confidence levels, or the risk and
    confidence numbers the design set aside? What decision should change when they improve?
2.  What may change without a person approving it? Is "train" a model, or a person changing a
    rule on evidence?
3.  Which uses of the tools count as signal, and who produces them, people or agents?
4.  Where may the collected data live, given the CLI and the workspace store nothing?
5.  What counts as proof that a label or a confidence level was right?
6.  Which repositories, at what volume, and by when must the first decision rest on this data?

## Context from the requester

Answers given on 2026-11-28, quoted with light punctuation added.

1.  **Which predictions.** "The per-pull-request risk and confidence numbers. The automated
    merge decision."
2.  **What may change, and what "train" means.** "We want the system to be able to confidently
    merge low risk PRs without human review. I was expecting to train a classification model
    but we should also consider alternatives to reach the goals."
3.  **Which signals.** "We need a review of all data available to be collected from our repos
    on GitHub, the reviewer tools and from other public data sources. Once we have an inventory
    then we can rank, iterate on data quality and determine the training mix."
4.  **Storage.** "This data would benefit from central storage. Would the GCP project where the
    reviewer workspace suffice?"
5.  **Proof.** "Ideally, the model is calibrated against outcomes after merging so reverts or
    changes that require fixing forward. Any other measure of negative events including
    downtime, errors or customer feedback. As a proxy, human labels might work including
    directly collected labels or side-by-side, also comments and approvals on PRs."
6.  **Volume.** "We plan to run this tool on many repos with varying volumes. Some repos will
    have low average volumes and bursts; others will have sustained weekly rates. At the top
    end, 100 PRs in a week feels reasonable."
7.  **Distribution.** "The automated PR merge tool should both work when first installed and
    improve over time, so it needs some generalization across many repos and some
    customization."
8.  **Deploys, incidents, errors and customer feedback** (answered later the same day).
    *   "We tend to deploy using GitHub Actions and cut releases in GitHub that record included
        commits." Deployed code tracks `main`.
    *   "We do not currently have a common system for recording runtime incidents or rollbacks
        or downtime. A lightweight system for recording deploys and post-deploy events can be
        included in this design. An API for collecting data from other systems could also be
        included."
    *   "We do not currently have a common error monitoring system or relationship to a release.
        A lightweight system and/or API can be included in this design. Ideally, the API or
        lightweight system would have user value beyond feedback data, like facilitating the
        release or rollback process."
    *   "Currently no customer feedback is directly attributable to a release." An internal
        feedback system might do this in the future (its name is kept out of this public
        repository, ADR-0010).

These answers reopen Alt-1 (a score) and Alt-2 (a learned model), which the design under #41
rejected two days earlier. The author made that choice; this file records that it is a reversal.
They do not ask for labels to be collected inside the workspace, which the design lists as a
non-goal; an earlier draft of this file said they did (corrected after the review).

## On the storage question

The workspace's project can hold the store for this team, with conditions. The workspace is a
public-facing service that does its own sign-in, and its service account can read its own
secrets and nothing else (`deploy/gcp/main.tf`). That should stay true: the store is a separate
bucket and dataset that the workspace's service account cannot read, written by a collector
identity and read by a training identity. The project's Cloud Logging already holds who opened
which pull request, so the project is already where usage data sits.

It does not answer distribution. Another organisation that installs the tool has no such
project, so "central" has to mean one store per organisation unless the author wants installs to
send data to a shared service (assumption A1 below).

## Working hypothesis, round 1 (replaced by round 2 below)

1.  **One store per organisation.** A bucket of append-only files and a query dataset over
    them, in the organisation's own cloud project. Rows are keyed by repository, pull request
    and head commit.
2.  **A collector apart from review.** A new read-only command, run on a schedule from each
    repository's default branch and never from a pull request's workflow, recomputes sections
    1 to 3 of the inventory from GitHub and appends them. It reaches the store with a
    short-lived credential exchanged for the workflow's identity token, so no key is stored
    (unverified). What cannot be recomputed (the prediction log, CI results) is uploaded by the
    review and risk jobs as a workflow artifact, copied by the collector, and marked as produced
    by the pull request.
3.  **Labels in tiers, each kept with its source.** Outcomes after merge first (incidents tied
    to a deploy, reverts, a failed build of the base branch, audited fix-forward), then explicit
    human labels, then review activity as a proxy. The mix can change later because no label is
    merged into another. No label is trained on before a person has audited a sample of it.
4.  **Two numbers per pull request.** Risk is the estimated chance that the merge is followed
    by a negative outcome if nobody reviews it. Confidence is how far that estimate can be
    relied on for this pull request: how much of the expected evidence was present, and whether
    the model has seen pull requests like it in this repository. Missing evidence lowers
    confidence and never lowers risk.
5.  **A starting model and a local one.** The tool ships with a starting model fitted to public
    data, using only features that mean the same thing in every repository. At install, a
    backfill of the repository's own history recalibrates it, and scheduled refits follow. A
    repository with too few rows borrows from the organisation's other repositories.
6.  **Shadow first; authority only through the gate already designed.** The numbers are shown
    on every pull request beside the risk record and decide nothing. A score can make a pull
    request eligible to merge unreviewed only as a merge class inside `merge-gate` (Part 4 of
    the design), under its fixed exclusions, after a held-out test at a miss rate the team sets.
    A feature the author controls may raise risk and never lower it.
7.  **Labels keep arriving after it starts merging.** A random share of pull requests the model
    would merge still goes to a person who is not told the score, and a random share of
    unreviewed merges is audited afterwards. Without both, the only new evidence comes from
    pull requests the model already trusted.
8.  **A release record that people use for releasing and rolling back.** The strongest label
    (a merge followed by an incident, an error spike or a rollback) does not exist today,
    because nothing records what happened after a deploy. A small record of deploys and
    post-deploy events fills that gap, and earns its upkeep by helping with the release itself:
    *   **What it records.** Each deploy: the environment, the release or commit it shipped,
        the commit range since the previous deploy, and who or what started it. Each event
        after a deploy: a rollback, an incident opened or closed, downtime, an error-rate
        change, or a note, each pointing at a deploy. Because deployed code tracks `main`, a
        deploy's commit range names the merged pull requests it shipped.
    *   **What people get from it.** Before a deploy: the pull requests in it, with their risk
        records and numbers. During an incident: the deploys in the window and the pull
        requests in each, ordered by risk, so triage starts with the likeliest. A rollback
        command that redeploys the previous good release and records the rollback in the same
        step, so the record is a side effect of doing the work.
    *   **How other systems feed it.** An event API that accepts a deploy, a commit or a release
        as the reference, so an error monitor or a customer-feedback system can post later without a change to
        the record.
    *   **Where it lives** is open: GitHub's own deployment and release records with incidents
        as issues, or a small service and table in the organisation's store, or both.
    *   **Attribution.** An event points at a deploy, and a deploy can hold several pull
        requests. Which one caused it is a separate judgement, made by a person or read from a
        later revert or fix that names a pull request, and recorded with its source.

**Alternatives the author asked to have weighed.**

*   No learned model: more rule-based merge classes, each measured from the same dataset.
*   Rules decide eligibility; a score only orders the human review queue.
*   A chain of checks as Meta describes: source and eligibility rules, a score against a
    percentile, a model reviewer that can only reject, then deterministic checks.
*   Adopt an existing open-source risk scorer in place of a new model.
*   Make a bad merge cheaper (staged deploys and fast rollback) so less has to be predicted.
*   Pick the threshold from held-out cases with a stated error bound, in place of a fixed one.

## Assumptions made in round 1

*   **A1. No data leaves an organisation.** Each organisation runs its own store. The shipped
    starting model is fitted to public data only, so nothing from a team repository enters this
    repository or its releases (ADR-0010).
*   **A2. The miss-rate target is open** (the design's Q6). The brief will show how many
    labelled cases each candidate target needs.
*   **A3. Enforcement is unchanged.** The gate still needs a pinned required workflow and an
    organisation owner (the design's Q4). This brainstorm does not redesign it.
*   **A4. Releases give deploy history; nothing gives incident history.** Past releases and
    `main` can be read back to say which pull requests shipped together and when. No incident,
    rollback, downtime or error record exists for any past deploy, so those labels start at
    zero on the day the release record ships (answer 8).
*   **A5. People will label a small weekly sample.** How many, and for how long, is not known.

## Round 2: the author's responses to the review (2026-11-29)

Quoted with light punctuation added.

1.  **The refit as a reviewed pull request.** "The refit as a pull request for review feels like a
    great design addition. It would be helpful if the pull request could contain some data on the
    changes to the fit and examples of any pull requests that would now qualify but didn't
    before."
2.  **When the score is shown.** "I agree that biasing both the human and AI reviewers carries a
    risk of changing the quality of the reviews and any potential labels to be collected. Showing
    the score after reviews have been submitted feels like an acceptable solution. There could be
    cases where a human wants to see the score before reviews have been submitted, so we should
    include a contingency but set it as lower priority."
3.  **Rules and learning.** "Merge classes and rule-based systems have a part in automated review
    but also have limits. You need to highlight how deterministic and machine learning are used in
    the design."
4.  **Reference designs.** The author pointed to Meta's RADAR and PyTorch's open-source GreenLight
    and asked that this design learn from them. What they do, and what this design takes, is in
    [`data-flywheel-radar-lessons.md`](data-flywheel-radar-lessons.md).
5.  **Who authors agent pull requests.** "Agents can open PRs under both [the engineer's own
    account and bot accounts]. I've most commonly seen the engineer's own GitHub account, but both
    are possible. Currently, humans are accountable."
6.  **How environments deploy.** "We have both automated deploys directly to a staging environment
    and production, also batched releases with manual deploys. Our designs should flexibly support
    both."
7.  **Organisation owner.** "Assume yes to both [a pinned required workflow, and GitHub Apps
    allowed], but adding a GitHub App is a slow path requiring many reviews and approvals."
8.  **Question asked.** Why was the starting model fitted on public data deferred? Answered under
    "The starting model from public data" below; the default for OD10 changed as a result.

## Working hypothesis, round 2

**In one paragraph.** A pull request merges without a human review only if it passes every stage
of a funnel, as RADAR's does. Rules decide who may use the funnel and what it may never touch.
Two learned parts judge the change itself: a risk score that ranks how likely the change is to go
wrong, and a model reviewer that can only reject. The model reviewer runs outside the pull request, as GreenLight's
does, so the pull request cannot forge it. Rules then check the exact commit, hold the merge for a
short window anyone can use to stop it, and pause a source after a bad outcome. A data loop
records every stage's output and what happened afterwards. It retrains the learned parts offline,
and every retrained model or widened threshold reaches production only as a pull request a person
reviews, with a report of what changed and which pull requests would now qualify. Scores and
verdicts are hidden from reviewers until they have submitted their review.

### The funnel: which stages are rules and which are learned

Every stage must pass. A stage that fails, errors or lacks its input sends the pull request to a
person, as today.

| # | Stage | What it decides | Kind | What it reads | How it changes |
| --- | --- | --- | --- | --- | --- |
| 1 | Author and source | An accountable person owns the pull request: the account that opened it, or, for a bot account, the person the agent register names. That person must be able to approve every changed path through a CODEOWNERS team (the rule PyTorch states for GreenLight). The person's record, or the bot's, is clean: no severe failure, revert and rejection rates under a limit, and a minimum number of merged pull requests, over a lookback window | Rules over measured counts | CODEOWNERS and the agent register in the policy file at the base commit; per-account counts from the store | Policy pull request; counts recomputed nightly |
| 2 | Hard exclusions | Never: the never-allowlist, `risk/data` paths (migrations), `risk/review-config`, changes that cannot be reverted cleanly, forks, drafts, more than a set number of files or lines (checked before any model call, as GreenLight does), a person's request for changes or approval (people come first), an open incident or freeze, the kill switch | Rules | The policy file at the base commit, the pull request's file list | Policy pull request; kill switch without one |
| 3 | Risk score | The change is among the safest X% for its source and repository | Learned, evaluated by rules | Features fixed before the pull request (paths, history, owners, reach, the source's record) plus author-shaped features constrained so they can only raise the score | A refit pull request (below) |
| 4 | Change classifier | Every part of the change falls in a named safe category; any risk category rejects. Its verdict is a pass or one reason from a closed list, and only a pass may carry "clean" | Learned (a language model), can only reject | The diff and the head checkout as data, in a job on the default branch, with the pull request's own AI instruction files removed (below) | A pull request to its policy or category table, with a replay |
| 5 | Exact-commit checks | Required checks passed on this head; the branch is up to date; the pass is bound to one head, one base and one policy commit | Rules | GitHub's API | None |
| 6 | Landing | Merge after a delay anyone can use to stop it (RADAR has one; GreenLight does not); withdraw the pass on a new push, a later "no", or a person's request for changes | Rules | Timers, review events | Policy pull request |
| 7 | Tripwires | A revert, rollback or incident linked to an unreviewed merge pauses that source and that merge class, and bars that pull request for good | Rules | The release record, reverts | Automatic; re-enabled by a pull request |

**Why both kinds.** Rules can be read, tested and explained, and they cannot be talked out of a
decision, so they hold the boundaries: who may use the funnel, what it may never touch, which
commit was judged, and what happens after a failure. They cannot rank the many ordinary changes
that no rule names. Learning ranks those (stage 3) and reads what a rule cannot, such as whether a
change alters behaviour (stage 4). Neither learned stage can approve alone: each is one condition
among seven, and stage 4 can only say no.

**Where each learned part runs.** The risk score is fitted offline and exported as a readable
table (for example an Explainable Boosting Machine: one lookup table per feature, summed). The
table sits in the policy file at the base commit, and the gate evaluates it with lookups and
addition, so no model server sits on the merge path.

The change classifier is a model call, and it runs the way GreenLight runs its reviewer:

*   **Outside the pull request.** A scheduled job on the default branch finds pull requests whose
    head has not been judged and starts a review for that exact head. The pull request's own
    workflow file never runs it, so the pull request cannot replace it or forge its output (the
    brief's B3).
*   **Split privileges.** The model job holds a read-only token and may only read files and write
    its verdict. A second job checks the verdict against its schema and is the only job holding
    the credential that records it.
*   **The pull request's instructions removed.** Before the model reads the checkout, files that
    steer coding agents (`CLAUDE.md`, `AGENTS.md`, `.claude/`, `.cursorrules` and similar) are
    deleted, and the job fails if the model loaded any instruction file from the pull request.
    This repository's existing model lane should get the same guard.

**Where a pass is recorded.** GreenLight's merge guard reads one thing: the ledger row for the
exact head commit, which only its recording job can write. That is one answer to the design's Q7
(how a record is shown to be genuine when every workflow posts as the same bot). This round
proposes the same: the recording job writes each stage's result for a head commit to the store,
and `merge-gate` (a pinned required workflow, Q4) reads that row and the policy file, and passes
only if every stage passed for this head, base and policy commit. This is the first path, because
the author expects a pinned required workflow to be available. A GitHub App (Q0) is allowed but
slow to obtain, so an App approval, which GreenLight uses, stays a later option and nothing in the
first version depends on it.

**The rule this changes.** The `merge-gate` design says "No model call happens anywhere on the
merge path"; RADAR and GreenLight both put a model reviewer on that path. This round proposes
amending it to "a model on the merge path may only reject, runs outside the pull request, and its
failure or absence means not eligible", and asks the review to test that.

### Telling agents from people

Agents open pull requests under engineers' own accounts as well as bot accounts, and a person is
accountable for each. GitHub cannot tell an agent using a person's account from that person, and
the signs that an agent wrote a pull request (a `Co-authored-by` trailer, a branch prefix, a line
in the description) are written by the author. So:

*   **Eligibility rests on the account, not on who typed.** Stage 1 treats a pull request opened
    from a person's account as that person's, whoever wrote it, and holds the person to their own
    record.
*   **A bot account must name its accountable person** in the agent register, and gets its own
    record and its own threshold, as RADAR gives each runbook.
*   **Agent signs may only tighten.** A pull request that says an agent wrote it may face a
    stricter threshold; one that says nothing is not treated as human-written for that reason.
*   **Separate bot accounts for agents are encouraged, not required.** They give each agent its own
    record, which is the evidence a wider threshold needs.

### Deploys of both kinds

The team deploys automatically to staging and production from `main`, and also cuts batched
releases that a person deploys. The release record supports both with one definition:

*   **A deploy** is an environment, the commit deployed, start and finish times, its result, who or
    what started it, and the run. A release tag is a property of a deploy, not its key.
*   **What a deploy shipped** is every commit since the previous successful deploy to the same
    environment. An automated per-merge deploy ships one or a few pull requests, so an event after
    it points at few suspects. A batched release ships many, so an event after it is a weak label
    against a set of pull requests until a revert, a fix or a person names one.
*   **Staging counts.** A failure on staging after a merge is an earlier, cheaper outcome than one
    in production, and is recorded as its own label tier.
*   **The landing delay can follow the deploy path.** Where a repository deploys every merge to
    staging, stage 6 can hold an unreviewed merge's production deploy until staging has run it
    for a set time without an event. Where it deploys in batches, an unreviewed merge waits for the
    next release like any other, and the release listing marks it as unreviewed.

### The starting model from public data

Round 1 deferred it, following the review: it could not be given authority without a test on the
team's data; the public sources did not match (human-written Java with labels about half wrong,
or agent pull requests with no outcome after merge); defect models carry over poorly between
projects; AIDev's licence was unchecked; and it would add a training pipeline to maintain.

Two of those reasons no longer hold, and the author's goals weigh the other way:

*   AIDev is published under CC BY 4.0 (its Hugging Face card), so a model fitted to it may ship
    with attribution.
*   AIDev's curated set includes each pull request's commits, reviews and timeline. The rules
    `reviewer outcomes` already uses (reverted, fixed forward, changed after review) can compute
    outcome labels for those pull requests from GitHub, which turns it into agent pull requests
    with outcomes: the data the review said was missing.
*   The author wants the tool to work on installation in repositories and organisations with no
    history. A prior is what a quiet repository borrows from until it has its own.

So this round keeps it, in a narrow role, behind a test:

*   **Role.** A prior the organisation's model starts from and is pulled towards, and a ranking in
    shadow. It never grants eligibility.
*   **The transfer test.** Fit it on a sample of AIDev pull requests, using only features that mean
    the same in every repository. Test it on the team's own backfill, by time, against a simple
    size-and-path rule and against a model fitted on the team's data alone, per volume band. Ship
    it only if it beats both on low-volume repositories.
*   **Known gaps.** AIDev's pull requests are open-source and mostly from one agent (Codex wrote
    21,799 of the 33,596 curated ones); this team's main agent is not among the five. Outcomes of
    pull requests that were reviewed say what happened after review (the selective labels
    problem). Computing blame-based labels for thousands of public pull requests costs many API
    calls (not estimated).
*   **Order.** After the extended `reviewer outcomes` exists, because the test needs the team's
    backfilled labels from it.

### What works on the day of installation, and what improves

*   **Day one, with no data.** The risk record, the release record, rule-based merge classes such
    as docs-only, stages 1, 2, 4, 5, 6 and 7, and a backfill of the repository's history. The
    score runs in shadow from the first day.
*   **Generalisation and customisation.** One model per organisation, fitted on all its
    repositories, with a per-repository adjustment that a small repository borrows from the pool
    until it has enough history of its own. Thresholds are percentiles within each repository and
    source, so a busy repository and a quiet one each admit their own safest share.
*   **Improvement.** A source, a repository or a merge class earns authority stage by stage:
    shadow, then a narrow threshold (RADAR began at the safest 5% to 25%), then wider ones, each
    widening a reviewed pull request backed by holdout evidence.

### The data loop

| What learns | From what | How a change reaches production |
| --- | --- | --- |
| Risk score (stage 3) | Outcomes after merge (reverts, incidents, rollbacks, audited fix-forward), blinded holdout reviews, shadow verdicts on pull requests people still reviewed | A refit pull request (below) |
| Change classifier (stage 4) | Its verdicts compared with blinded human reviews and with outcomes, per category and per reason; "report a wrong verdict" issues | A pull request that changes its policy, categories or reasons, with a replay that runs each sampled pull request several times, because its verdicts vary (GreenLight runs three) |
| Source records (stage 1) | Counts of outcomes per agent and per accountable person's agents | Recomputed nightly by rules; a source is onboarded or removed by a pull request |
| Finding confidence (the existing review) | Whether each finding's thread was resolved, by whom, and whether the same pull request changed the lines it named (Uber counts this as "addressed") | ADR-0017 and ADR-0022 already require a deliberate change to raise a category's ceiling; this supplies the evidence |
| Thresholds (stages 3 and 4) | Holdout miss rate at each threshold, replayed over history | A pull request that widens or narrows a threshold, with the same report as a refit |

**Shadow on every pull request.** Stages 3 and 4 run on every pull request, including those that
go to a person anyway, and every row says whether it was shadow, with no default value. Each
shadow verdict later meets a person's review of the same pull request: a side-by-side label at no
extra cost. (GreenLight's ledger supports this; its scan does not do it today.)

**The holdout.** A fixed share of pull requests that would qualify still go to a person, who is
not told they were eligible. Their reviews are the labels that measure what the funnel would have
let through, which outcomes after a reviewed merge cannot show (the selective labels problem).

**Tripwires do not wait for learning.** Stage 7 acts on the first bad outcome. A refit or a
threshold change waits for review.

### The refit pull request

Opened by the training job, never merged by the funnel (it changes the policy file, which never
qualifies). It contains:

*   the new table and its hash, and the data window and row counts per label tier;
*   per-feature changes, drawn as before-and-after tables, so a reviewer sees which signal moved;
*   held-out results: the share of failures caught at each share held back, the miss rate among
    accepted pull requests with its upper bound, and calibration, old model beside new;
*   a replay of the last N weeks: pull requests that would now qualify and did not before, and
    those that no longer would, each with a link, its score under both models, and its outcome so
    far;
*   any threshold change, with the same replay;
*   for a change to the change classifier, the same replay over a sample of past pull requests, each run several times, with disagreements listed for a person to read.

A person reads the newly qualifying examples before approving. The replay is computed by the
same rules the gate runs, so it shows what the gate would have done.

### When scores and verdicts are shown

*   **Hidden until review.** The score and the classifier's verdict are computed when the head
    commit is pushed and stored with a hash of their inputs. They are posted on the pull request
    only after the first human review is submitted, or when it merges or closes. The posted
    record includes the stored hash, so it cannot be recomputed to fit the review.
*   **Not given to the model reviewers.** The existing model lane, and any agent reviewing the
    pull request, never receives the score or the verdict.
*   **The `risk/` labels stay visible.** They point at what to read and say nothing about safety
    (G2). Whether a reviewer saw them is recorded with each label.
*   **Revealing early (lower priority).** A person can ask to see the score before reviewing. The
    request records who asked and when, and that pull request leaves the blinded label set.
*   **A way to say it is wrong.** Every posted record links to "report a wrong verdict", which
    opens an issue that becomes a labelled case, as GreenLight's does.
*   **Eligible pull requests show nothing either.** A holdout pull request looks like any other,
    so reviewers cannot tell which reviews are labels.

## Open decisions: defaults taken, and what is asked

The brief listed 20 open decisions. The author answered three. This round takes a default for
the other 17, recorded here so the author can override any one.

**Answered by the author on 2026-11-29** (responses 5 to 7 above)

*   **OD17, who authors agent pull requests.** Both kinds of account; people are accountable.
    Applied in stage 1 and "Telling agents from people".
*   **OD14, how environments deploy.** Automated per-merge deploys and batched manual releases.
    Applied in "Deploys of both kinds".
*   **OD4 and Q0, the organisation owner.** Assume a pinned required workflow and GitHub Apps are
    both available; an App is slow to obtain. The first path is the required workflow reading the
    ledger.

**Defaults taken**

| Decision | Default |
| --- | --- |
| OD1 Failure and miss rate | Severe: a revert, rollback or incident linked to the pull request. Minor: an audited fix-forward within 14 days. Miss rate: severe failures among unreviewed merges. The target is set per merge class from the target sheet. |
| OD2 What a score may do | One condition among the seven stages, never alone (author's response 3). |
| OD3 How a score reaches the gate | A readable table in the policy file, pinned by hash (author's response 1). |
| OD5 Who sees scores | Nobody until a review is submitted; early reveal recorded (author's response 2). |
| OD6 Where the store lives | Its own Terraform root, state and deletion protection, in a project separate from the workspace's. |
| OD7 What the store holds | Rows that would otherwise be lost (CI, deploys, events, holdout assignments, sealed scores, what reviewers could see), plus a cache of what can be recomputed. |
| OD8 How rows are written | One scheduled collector per repository on the default branch; nothing from a pull request's workflow can lower risk. |
| OD9 Personal data | Roles and agents, not people; logins replaced by keyed hashes; retention per table. |
| OD10 Starting model from public data | Kept as a prior for pooling and shadow ranking, never granting, if it passes the transfer test against the team's backfill ("The starting model from public data"). Changed from "deferred" after the author's question. |
| OD11 Grain of authority | Organisation, per source and per merge class, with per-repository thresholds. |
| OD12 Release record placement | GitHub's own records first: deployments, releases, incident issues. |
| OD13 Rollback | Through the team's own deploy workflow; `reviewer` lists and records, and does not deploy. |
| OD15 Label budget | Labels come from the holdout's ordinary reviews; the share is set from the target sheet. |
| OD16 Model-lane output | Captured from day one as a versioned log; it may only veto. |
| OD18 Release record as its own design | Yes, as a sibling brief that publishes an event shape this one reads. |
| OD19 Cheaper bad merges | A parallel track owned by the team's pipeline. |
| OD20 Data stays in the organisation | Confirmed as an assumption (A1). |

## After round 2 (2026-11-29)

The round-2 review is in [`data-flywheel-concepts_brief.md`](data-flywheel-concepts_brief.md). The
author accepted the lenses' lean on all eight open decisions (D1 to D8) and the defaults those
leans imply; they are recorded under "Decided by the author" in that brief, which is the input to
`/egm-draft`.
