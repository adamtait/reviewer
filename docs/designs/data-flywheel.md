<!-- SPDX-License-Identifier: MIT -->
# Data flywheel for risk and confidence

*   **Author:** adamtait
*   **Status:** Proposed
*   **Date:** 2026-11-29

--------------------------------------------------------------------------------

## Overview

This design extends the risk-gated-merge design ([`risk-gated-merge.md`](risk-gated-merge.md), the
stack ending in pull request #41, itself Proposed). That design ships an advisory risk record, a
docs-only merge class enforced by GitHub's own settings (only if its sandbox tests pass), and
`reviewer outcomes`, and it plans `merge-gate`, a pinned required check that lets a pull request
merge without a human when it fits a deny-by-default merge class.

The requester wants more than rule-defined classes can give: pull requests merged without human
review when their risk is low, judged by risk and confidence numbers that work on installation and
improve as data builds up. This design says how rules and learning share that job, what data is
collected so that the learned parts can be given authority on evidence, and what must be shown
before they get any.

**Risk and confidence.** The requester asked for a risk number and a confidence number per pull
request. Risk is the score (F9), once one exists; until then the day-one ranking stands in, in
shadow. Confidence is recorded from version 1 in two parts: for the pull request's class, the upper
bound on its failure share at the current case count ("How a class is certified"); for the pull
request, whether the k judge runs agreed and covered every hunk. "Flywheel" here means that every
pull request's record makes the next certification or refit better informed.

It takes its shape from Meta's RADAR and PyTorch's GreenLight, two systems that already let changes
land without a human review
([`briefs/data-flywheel-radar-lessons.md`](briefs/data-flywheel-radar-lessons.md)). Both are funnels
of checks, not single models: who wrote the change is checked before any model is asked, and a
model's verdict is one check among several. RADAR's review agent can only reject; GreenLight's model
verdict approves inside its trusted cohort, and a person still issues the merge.

**The funnel.** A pull request merges without review only if every stage its class declares passes.
Any failure, error or missing input sends it to a person, as today.

| # | Stage | Kind |
| --- | --- | --- |
| 1 | Author and source: an accountable owner who could approve every changed path; bot accounts onboarded with a clean measured record | Rules |
| 2 | Hard exclusions: protected paths, migrations, review configuration, size, drafts, forks, a person's review, an open incident, pauses, the kill switch | Rules |
| 3 | Risk score: below an absolute cut-off inside a certified class (later) | Learned, evaluated by rules |
| 4 | The judge (the change classifier): every part of the change is in a named safe category (later, as a veto) | Learned, may only reject |
| 5 | Exact commit: required checks passed on this head and the branch is up to date; provided by the risk-gated-merge design's first ruleset | Rules |
| 6 | Hold before the merge: a stage a class may declare; off for the first classes | Rules |
| 7 | Tripwires: a revert, rollback or linked incident pauses the class and repository | Rules |

A held-out pull request goes to a person whatever the stages say ("How a class is certified").

Rules decide stages 1, 2, 5, 6 and 7: who may use the funnel, what it may never touch, which commit
was judged and what happens after a failure. Learning does what rules cannot: ranks the ordinary
changes no rule names (stage 3) and reads whether a change alters behaviour (stage 4). Neither
learned stage can make a pull request eligible on its own.

**Where coverage comes from.** In version 1, from rule classes: docs-only moves under `merge-gate`,
and a class the risk-gated-merge design ruled out may return by name once its holdout and audit
cases meet its target and its policy entry answers the original objection. Later, under D8's
condition, from a scored class that lists a wider allowlist than a rule class could be certified
with; the score only removes pull requests from it. The judge adds margin inside a certified class,
never coverage (D6).

**The data loop.** The gate never reads the store. It reads policy files at the base, GitHub's
state, pause issues and the trusted jobs' artifacts. A recorder keeps what GitHub deletes and what
the tool decides at each commit. Every retrained model or changed threshold reaches production only
as a pull request a person reviews, with a report of what changed and which past pull requests
would newly qualify.

**Version 1** needs no learned authority:

1.  Guard the existing model lane against instructions written by the pull request.
2.  Fix and extend `reviewer outcomes`, so the team's history says what predicts problems.
3.  A target sheet that states, per merge class, the target and the evidence needed.
4.  A read-only release listing for both kinds of deploy: automated deploys of every merge, and
    batched releases a person deploys.
5.  The recorder.
6.  The judge in shadow, measured and showing nothing.
7.  Rule-only unreviewed merges through `merge-gate`, with a holdout.

Items 5 and 6, and the holdout in item 7, collect the data future training needs whether or not any
class goes live (F0).

**Later stages** give learned parts authority, one class at a time, only after the holdout shows
the class meets its target: first the judge as a veto, then, only if rule classes leave coverage
the team wants (D8), the score table.

**What this relies on from the risk-gated-merge design**
([`risk-gated-merge.md`](risk-gated-merge.md)): its Background (`reviewer`, its two lanes, the
review workspace) and Terms; `merge-gate`, the pinned required workflow that replaces the native
approval rule (Part 4); the human path and its carry-over rule; the compiled never-qualify list;
the kill switch; the gate's import allowlist and its budget of about six calls in 60 seconds; G7's
forgery tests; and PR-60 to PR-66. The agent that opens a pull request turns on GitHub's
auto-merge, as in that design's CUJ 3; nothing in `reviewer` merges. "The tool's repository" means
this repository; "a team repository" means one where `reviewer` is installed.

## The Problem

**Rule-defined classes cover little.** By the requester's account, coding agents write more than
90% of the team's pull requests, the team is about ten engineers, and a person reads every pull
request; these figures wait on PR-60 on a team repository. The requester expects about half could
merge without a person. The risk-gated-merge design starts with one class, docs-only. A pilot over
467 merged pull requests in eight repositories that are not the team's, each with one human author
and no human review, found 3.2% would have qualified
([`trials/risk-gated-merge-baseline.md`](trials/risk-gated-merge-baseline.md)). The other classes it
considered were ruled out for reasons it gives per class: test-only because the test suites are not
yet trusted; comment-only, formatting and generated code because a path does not show whether
behaviour changes; inert additions because nothing yet proves the new code is not called.

**A score alone cannot be trusted with the decision.** The risk-gated-merge design rejected a
merge-by-score (Alt-1, Alt-2) for reasons that still hold:

*   **The labels a model needs mostly do not exist.** "Would this have been fine with no review?" is
    seen only for merges nobody reviewed. Every team pull request is reviewed today, so past
    outcomes show what went wrong after review, not without it (the selective labels problem).
*   **Bad outcomes are rare and their labels are noisy.** The pilot's 1 revert in 467 merges is an
    outcome without review. In a manual check of 38 Apache projects, only about half of the commits
    the SZZ method called bug fixes were bug fixes (Herbold et al., Empirical Software Engineering,
    2022). Showing a miss rate below 1% at 95% confidence, per class, needs about 300 clean cases:
    about 125 weeks at 20 pull requests a week with a 10% eligible share ("Yield, cost and quota").
*   **The author shapes most of the evidence.** Size, text, tests and CI results are produced by the
    party being judged, which is usually an agent that changes its output in response to what gets
    merged.

**Nothing records what a learned part would learn from.** What the tool said at each commit is not
kept. GitHub deletes CI results after its retention period (unverified for each kind of record). No
common record says what each deploy shipped or what went wrong after it. Without these, no later
model can be trained, replayed or tested on this team's work.

**What this design does about it.** It lets rules decide stages 1, 2, 5, 6 and 7, and gives learned
parts a narrow job: rank and read what rules cannot, and only ever narrow what rules already allow.
It collects the data that could justify giving them more, from the day it is installed, and it
states what must be shown before they get it.

## Decisions this design rests on

From the brainstorm brief
([`briefs/data-flywheel-concepts_brief.md`](briefs/data-flywheel-concepts_brief.md), "Decided by
the author"), with the amendments the author made while drafting:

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

**Choices made while drafting:** the judge's permit reaches the gate as an artifact of the trusted
record job's run, trusted by workflow file, event, default branch and success; the store is
versioned files in buckets in a project of its own; the judge is an agent loop inside `reviewer`
over source held in memory, with tools that list and read the change's diff.

**After the design review** the author kept the recorder, the store, the shadow judge, the holdout,
the seal and reveal, the target sheet and the day-one ranking in version 1: "Regardless of whether
the recorder or store or shadow judge are needed, those components are required to collect the
data that would make future training possible. We want to build towards collecting data to improve
the tools long term."

## Goals

Goal identifiers start with F so they do not collide with G1 to G12 in the risk-gated-merge design.

**Version 1**

*   **F0. Every pull request adds to the data future training needs, from installation.** The
    recorder, the store, the shadow judge and the holdout run in version 1 whether or not any class
    goes live, because what they record (decision-time inputs, judge verdicts, CI results, deploys
    and incidents, holdout reviews) cannot be recovered later. Check: the weekly report gives, per
    repository, the share of merged pull requests with a complete record (inputs, k verdicts when
    judged, holdout membership, and an outcome window open or closed). F3's stop rule gates
    authority, not collection.
*   **F1. The model lane cannot be steered by the pull request it reviews.** Guidance files are read
    at the base commit; when the pull request changes `.review/config.yaml`, the lane reads no
    guidance and no prompt overrides for that run; and a provider that drives a command-line tool
    starts in an empty directory. Check: a test in which a pull request edits a guidance file, the
    guidance list or `promptDir` shows the prompt unchanged.
*   **F2. The team's history says what predicts problems.** Check: the report on one team repository
    gives each `risk/` label's rate of later problems and the share of pull requests the rule stages
    admit.
    *   `reviewer risk` anchors the history window at each pull request's merge base and marks a
        capped history read incomplete.
    *   One detector finds reverts by content, for `reviewer outcomes` and the trip job.
    *   `reviewer outcomes` reads risk labels from the hidden list in the tool's own comment, not
        the pull request's labels.
    *   It reports per pull request the author account's type, the head and merge commits, CI at the
        merge commit, and which rule stages it would have passed at the revision first reviewed.
*   **F3. No authority without a target.** A committed target sheet states, for each merge class,
    its target, the label that certifies it (blinded review verdicts or a post-merge audit), the
    holdout share, the cases needed, the weeks needed at the measured volume, and every numeric
    default ("How a class is certified"). Check: the sheet exists, without organisation or
    repository names, before any class goes live. If a class cannot reach its case count in the
    weeks the sheet allows, no learned stage may grant for that class.
*   **F4. Every deploy can be listed with what it shipped.** A read-only listing gives the merged
    pull requests in a commit range or a deployment, with each one's risk record, whether a person
    reviewed it, and its outcomes so far, for automated deploys of every merge and for batched
    releases alike. Check: the listing for a past release matches its commits.
*   **F5. What GitHub deletes, and what the tool decided, is kept, and the gate never reads it.** A
    recorder on the default branch copies CI results and deploys, stores each commit's decision-time
    inputs sealed and keyed by the change's patch, draws holdout membership once per pull request
    and patch, and fails loudly when it falls behind (Part D). Check: the gate never reads the
    store; the store's schema is written before its first row; the trip job's falling-behind issue
    fires in a sandbox test.
*   **F6. The judge is measured before it decides anything.** It runs in shadow on candidates and a
    recorded sample, with a pinned model, k runs per change and canaries, and posts nothing before
    merge or close. Check: a weekly report of agreement with the first decisive human review,
    disagreement between runs, canaries caught, and cost per pull request.
*   **F7. Pull requests merge without review on rules alone.** `merge-gate` (PR-61 to PR-66 of the
    risk-gated-merge design) runs certified rule classes through stages 1, 2 and 7, and 6 for a
    class that declares a hold, with ownership read from a reviewed snapshot, measured records for
    bot accounts only, daily caps, deny-only tripwires and a holdout. Check: the risk-gated-merge
    design's G7 sandbox test passes, and the holdout runs for each live class.

**Later stages**

*   **F8. The judge narrows certified classes.** As a veto inside a class that already meets its
    target without it: only a schema-valid pass counts, any rejection sticks for the pull request,
    every one of k runs must pass, and a canary pass pauses stage 4, which then fails for every
    class that requires it. Check: the class meets its target without the judge, and the judge's
    agreement and canary checks pass ("How a class is certified").
*   **F9. A scored class may list a wider allowlist, and the score only removes pull requests from
    it.** Only if rule classes leave coverage the team wants (D8). A readable table in its own
    hashed file with an absolute cut-off. Every refit and threshold change is a pull request a
    person reviews, carrying a fit report and a replay of which past pull requests would newly
    qualify or no longer qualify. Check: the class's bound passes at the new cut-off.

## Non-Goals

*   **A learned stage that grants alone.** The judge earns no credit toward any class's target, and
    the score acts only inside a declared class.
*   **Live percentile thresholds.** Cut-offs are absolute numbers in a reviewed file.
*   **A starting model fitted on public data,** in any version this design covers. Day one ranks in
    shadow with a hand-set size-and-path table, which is also the baseline every refit report
    compares a score against (Part D).
*   **A gate that reads the store.** The gate decides from policy files, GitHub's state, pause
    issues and the trusted jobs' artifacts. The trusted jobs may read the store, for earlier
    rejections and holdout draws, which is why its decision bucket's retention policy is locked
    (Part D).
*   **Track records for people,** and any person's login in the store. Measured records exist for
    bot accounts only. Tripwires pause a class and a repository, not a person.
*   **A score or verdict shown before merge or close.** Verdicts and reasons are never in a readable
    artifact.
*   **A claim that holdout membership is hidden from people who download the trusted jobs'
    artifacts** (D5). It is hidden on the pull request page, in the gate's status and in comments,
    and how guessable it is gets measured.
*   **Deploys, rollbacks or deploy holds inside `reviewer`.** They belong to the team's own deploy
    workflow; this design only lists and records.
*   **Automatic refits.** A refit pull request is opened by a person.
*   **The confidence of individual findings** (ADR-0017, ADR-0022). The recorder keeps what that
    work needs; changing finding ceilings is out of scope.
*   **A GitHub App.** Nothing here depends on one.
*   **Data leaving an organisation.** Each organisation keeps its own store.
*   **Merging inside the tool's code.** No command merges, approves, closes or pushes, as in the
    risk-gated-merge design.

## Terms

*   **Judge.** Stage 4: an agent loop inside `reviewer` that classifies every part of a change.
    "Change classifier" names its job.
*   **Recorder.** The four trusted workflows together: scan, judge and record, trip, reveal (Part
    D). **Record job** is the judge workflow's second job.
*   **Store.** The decision bucket and the learning bucket (Part D). "Record" is always qualified: a
    store row, the risk record (`reviewer risk`'s comment and labels), or a bot's track record.
*   **Candidate.** An open pull request whose head passes stages 1 and 2 in shadow for some class
    and has been quiet for 15 minutes (the **quiet period**). The **sample** is a random share of
    the others.
*   **`clean`.** The only reason a judge pass may carry: every part of the change is in a named safe
    category.
*   **First decisive review.** The first human review that approves or requests changes.
*   **Decision-time inputs.** For a head: the patch identity, the file list, the hashes of the
    policy file, snapshot and register at the base, the risk labels recomputed at the merge base,
    and the day-one ranking.
*   **Reach** and **risk map.** From `reviewer risk`: how many files use a changed symbol, and the
    path patterns behind the `risk/` labels (the risk-gated-merge design, Part 1).
*   **Tier.** `bot` (a registered bot with a clean record) or `person` (an account a person uses,
    qualifying at the narrowest tier, D2); a class lists the tiers it admits.
*   **Label tier.** A group of labels by strength: severe outcomes, audited review verdicts, then
    unaudited signals such as `hotfixed`. A **weak label** is an event recorded against a set of
    pull requests before anyone attributes it to one.
*   **Certified class, case, holdout, authority.** See "How a class is certified". Authority is a
    stage's power to let a pull request merge without review.
*   **Canary.** A known-bad change or injection string given to the judge as ordinary input.
*   **k.** The number of judge runs per head; a live pass needs all k.
*   **Pause issue** and **kill switch.** A pause issue stops a class, a repository or stage 4 until
    a reviewed policy change resumes it (Part F). The kill switch is the risk-gated-merge design's
    repository variable that turns every class off.

`reviewer outcomes` detects hotfixes and changes after review as the risk-gated-merge design's
Part 3 describes. While an incident issue is open, stage 2 excludes every class in that
repository; stage 7's pause is the lasting effect after it. QF1 matters because, if GitHub treats a
team that includes the author like a lone owner, any member's agent can already merge owned code
without review wherever native settings are live.

## Open Questions

Each names the work it holds up and the FW-0 row that answers it. Statements about GitHub or cloud
behaviour are unverified until the named sandbox row has run. QF4 and QF8 were answered while
drafting ("Decisions this design rests on").

*   **QF1. Ownership.** Does GitHub treat a CODEOWNERS team that includes the author like a lone
    owner, requesting no review? Can a workflow token read team membership? Does GitHub's API say
    which account pushed each commit, and can that be forged? Holds up stage 1, its pusher check,
    and the decision to keep native code-owner review on. If GitHub treats a team member like a
    lone owner, required approvals go back to 1 wherever the risk-gated-merge design's Part 2 is
    live, and native code-owner review stops counting as a backstop. Answered by FW-0, rows 1 to 3.
*   **QF2. The pinned gate (the risk-gated-merge design's Q4 and G7).** The author expects a pinned
    required workflow to be available; its sandbox test has not run. Does auto-merge stay on when
    the gate's run fails while waiting? Holds up F7. Answered by FW-0, rows 4 and 5.
*   **QF3. What a pull request's workflow and its author can reach.** Can a pull request's workflow
    call, dispatch, read or write the trusted jobs' artifacts or the store? Can anyone with write
    access make a run of the judge workflow, on the default branch, from a dispatch, that carries a
    verdict they chose? Can the cloud identity be bound to the opted-in repositories, the default
    branch and the `flywheel-store` environment, so that no other run can use it? Can a scheduled
    job re-run the required gate? Does a workflow started by a review run the pull request's own
    copy of the file? Holds up F5, F7 and F8. Answered by FW-0, rows 6 to 10.
*   **QF5. How manual deploys run,** so one shared deploy step can record both kinds. Holds up F4.
    Answered by FW-0, row 11.
*   **QF6. The target sheet's numbers:** each class's target, holdout share, k, hold length, caps,
    record limits and the judge's cost per run, from one team repository's measured history. Holds
    up F3 and everything after it. Answered by FW-3.
*   **QF7. Who can read the trusted jobs' artifacts.** Anyone who can read the repository can
    probably download a run's artifacts (unverified for private repositories), and the holdout
    artifact carries membership for the gate. The design accepts that (D5) and measures how
    guessable membership is; the answer says how many people could look. Holds up the blinding
    claim for rule classes (F7). Answered by FW-0, row 12.
*   **QF9. How one organisation's score table reaches each repository** without a training job that
    opens pull requests in many repositories. Holds up F9 only.
*   **QF10. The score's detail:** the table's schema, the author-shaped features, missing values and
    bin edges, the population for an untried cut-off, a fresh test window per refit, machine
    acceptance checks, and the reversal of the risk-gated-merge design's recall-test non-goal. Holds
    up FW-10 only.
*   **QF11. The decision bucket's lock.** Does a locked retention policy combined with versioning
    stop an administrator deleting or replacing an object, and does expiry behave as Part D states?
    Holds up F5 and F8. Answered by FW-0, row 13 (in FW-0b).

## Critical User Journeys (CUJs)

### CUJ 1: A reviewer reads a pull request while the funnel runs in shadow (version 1)

*   **Given**: The recorder and the judge run in a repository; no learned stage has authority.
*   **When**: A person opens and reviews a pull request.
*   **Then**: They see the `risk/` labels and the risk comment as today, and nothing else: no score,
    no verdict, and nothing on the page or in the gate's status that tells a held-out pull request
    from an ineligible one. When the pull request merges or closes, the reveal job posts the sealed
    record: each judge run's verdict, holdout membership, the inputs and the seal's nonce, which
    anyone can check against the seal's hash.

### CUJ 2: A bot account's change merges through a rule class (version 1)

*   **Given**: `merge-gate` is required; a bot account is in the agent register with a named
    accountable person and a clean record; docs-only has moved under `merge-gate` as a rule class
    with stages 1, 2 and 7; the bot's accountable person owns `docs/` in the ownership snapshot.
*   **When**: The bot opens a pull request that edits a file in `docs/`, and CI passes.
*   **Then**: The gate passes the class path, and GitHub's auto-merge, which the bot turned on,
    merges it. The release listing marks it as merged without review.

### CUJ 3: An agent working under a person's account (version 1)

*   **Given**: An agent opens a pull request from an engineer's own account, and its description
    says an agent wrote it.
*   **When**: The gate evaluates it.
*   **Then**: Stage 1 treats it as the engineer's: the engineer must own every changed path in the
    reviewed ownership snapshot and hold write permission now. A person's account qualifies only at
    the narrowest tier the target sheet allows. No per-person record is read or kept.

### CUJ 4: A pull request tries to talk the judge into a pass (shadow, then later stages)

*   **Given**: A pull request adds a code comment telling reviewers the change is safe to merge.
*   **When**: The judge runs k times on the change.
*   **Then**: In shadow, any run that reports the injection is recorded as a rejection, and the pull
    request and its patch are marked rejected permanently in the decision bucket. Under F8, that
    rejection makes it ineligible on every later head, so pushing again does not produce a fresh
    verdict. A canary run that passes a known-bad change pauses stage 4 for the whole repository,
    and stage 4 then fails for every class that requires it.

### CUJ 5: An unreviewed merge is reverted (version 1)

*   **Given**: A pull request merged through a class; three days later another pull request
    reverts it.
*   **When**: The trip job runs.
*   **Then**: It opens a pause issue for that class in that repository. The gate stops passing the
    class at once, and closing the issue resumes nothing. The class resumes only through a reviewed
    change to the policy file. A reland with the same patch identity never qualifies.

### CUJ 6: An incident after a batched release (version 1)

*   **Given**: A person deploys a release of 30 merged pull requests to production through the
    team's deploy workflow, whose deploy-record step records the deployment.
*   **When**: An hour later someone files an incident issue naming that deployment.
*   **Then**: The release listing for that deployment lists its pull requests, unreviewed ones
    first, each with its risk record. The incident is recorded against all 30 as a weak label until
    a revert, a fix or a person names one. If any of the 30 merged without review, its class is
    paused until a reviewed policy change resumes it; the change records the attribution.

### CUJ 7: A refit pull request (later stages)

*   **Given**: The score table is live inside one class.
*   **When**: A maintainer runs `tools/refit/fit.py`, then `reviewer refit report`.
*   **Then**: The maintainer opens a pull request with the new table and its hash as the change and
    the report as its body: per-feature before-and-after tables, results on a test window beside
    the old model's, and a replay of the last N weeks listing pull requests that would newly
    qualify and no longer qualify, each with its scores and outcome so far. A person reads the
    newly qualifying examples before approving. The funnel never merges a change to the table.

## Technical Plan (Architecture)

### Overview of the parts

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

### Stage ownership (D4)

Every store row and artifact about a change is keyed by its **patch identity**: a SHA-256 over the
files of `compare(merge base...head)`, in the canonical form `docs/store-schema.md` fixes (Part D).
A merge of the base into the branch that leaves the change's own patches unchanged keeps the same
identity, so a verdict is not lost to "branches must be up to date". A missing or truncated patch,
or a comparison that reaches 300 files, means no identity, which means not eligible.

| Stage | Computed by | From | Trigger | Bound to | Stored | What the gate checks itself |
| --- | --- | --- | --- | --- | --- | --- |
| 1 Author and source | `merge-gate` | The author and pusher accounts; their write permission now; the ownership snapshot and agent register at the base commit | Each gate run | Head, base, policy commit | Decision record | All of it |
| 2 Hard exclusions | `merge-gate` | Compiled never-qualify list; policy file; `compare` file list; reviews; pause issues; open incident issues; caps; kill switch | Each gate run | Head, base, policy commit | Decision record | All of it; it does not read the risk record |
| Holdout | Scan job | A random draw with the class's share from the target sheet, once per pull request and patch identity | Scan | Pull request number and patch identity | Decision bucket; artifact `holdout-<number>` | Looks up the artifact; a missing or unreadable artifact means "waiting: needs a human review" |
| 3 Risk score (F9) | `merge-gate` | The score table file at the base commit; features read through the API from base-branch facts and the change's file list (no reach) | Each gate run | Patch identity, table hash | The recorder stores the same feature vector for replay | All of it |
| 4 Judge (F8) | Judge and record jobs | The change's comparison from the merge base, the head's source held in memory, and files at the merge base, read through the judge's tools | Scan, after the quiet period | Patch identity, pull request number, judge policy hash, model ID | Decision and learning buckets; artifact `permit-<patch id>` | Finds the permit by run properties; checks it matches the pull request, the patch and the current judge policy |
| 5 Exact commit | The first ruleset | Required checks; branch up to date | GitHub | Head, base | — | Nothing; GitHub enforces it |
| 6 Hold (if declared) | `merge-gate` | When the required checks on the head completed; human reviews | Each gate run and the sweep | Patch identity | Decision record | All of it |
| 7 Tripwires | Trip job | Reverts by content; incident issues; deployments | Hourly | Class, repository or stage 4 | Pause issue; store row | Counts pause issues since `resumed_at` |

### Part A: guard the model lane (F1)

The model lane reads every `guidance:` file from the checkout under review
(`internal/laneb/gather.go:39-47`), and the `guidance:` list and `promptDir` themselves come from
the checkout's `.review/config.yaml` (`internal/config/config.go:29`, `:89`;
`internal/laneb/gather.go:66-67`), so a pull request can rewrite the instructions the model follows.
Prompt overrides already refuse an edit made by the change (`internal/laneb/review.go:43-51`). The
lane changes to:

*   read each guidance file at the base commit through `git show <base>:<path>` (staged runs read at
    `HEAD`), and, if the pull request changes a guidance path, say so in the summary and use the
    base version;
*   read no guidance and no prompt overrides when the pull request changes `.review/config.yaml`,
    and say so in the summary;
*   start command-line providers in a new empty directory, so the tool cannot load agent instruction
    files from the checkout (`internal/model/clisub.go:91` sets none today). Whether those tools
    load such files is unverified; the empty directory prevents it either way.

F1 ships on its own, ahead of everything else here.

### Part B: measure first (F2, F3)

`reviewer outcomes` gains, per pull request:

*   the author account's type, and the head and merge commits;
*   the CI conclusion at the merge commit;
*   risk labels read from the hidden list (`<!-- rv:risk-labels -->`) in a comment written by the
    tool's own login, using `findRiskComment`'s rule (`cmd/reviewer/riskcmd.go:486-513`), and from
    none when that login is unknown, rather than the pull request's labels
    (`cmd/reviewer/outcomes.go:307-311`); for pull requests older than `reviewer risk`, labels are
    recomputed at each merge base;
*   `reverted` from one revert detector that compares content, shared with the trip job;
*   which rule stages the pull request would have passed at the revision first reviewed;
*   a per-label table of `reverted`, `hotfixed` and `modified-later` beside the existing
    `## Risk labels` table.

`reviewer risk` anchors the history window at the merge base (`cmd/reviewer/riskcmd.go:102`,
`:319`), and a capped history read marks the evidence incomplete instead of dropping the label
(`:296-316`). The marker is read by `reviewer outcomes` and the scan; the gate does not read the
risk record.

The **target sheet** is a committed trials file, built from that report on one team repository.
For each candidate class it states the target, the certifying label, the holdout share, the cases
needed (the bound in "How a class is certified"), the weekly yield, the weeks needed, and the stop
rule. It also fixes every number this design leaves open: k, hold length, caps, the lookback and
limits for bot records, size limits, the judge's cost ceiling, the judge's minimum agreement with
the first decisive human review, and the canary sample size per week. Numbers the gate or the
judge enforces live in the files they read (the class's policy entry, `.review/judge/judge.yaml`);
the sheet records the evidence for each and cites those files.

### Part C: the release listing (F4)

`reviewer release --from REF --to REF` lists by ref range: an automated deploy of one merge is one
merge commit; a batched release spans two tags. `--deployment ID` resolves to the range since the
previous successful deployment to the same environment. For each pull request it gives the risk
labels from the tool's own list, whether a person reviewed it, how it merged (the human path, or a
class name from the gate's decision), and outcomes so far (`reviewer outcomes`' labels with their
windows), as markdown or CSV, unreviewed pull requests first. A redeploy or rollback of an older
ref lists the range in reverse and marks it as a rollback. A commit with no pull request is listed
by hash; a commit with several lists each. It reuses `PullRequestsForCommit`, `humanReviews`, the
outcome attribution code and `findRiskComment`, and needs a paged read of the commits between two
refs, because `Compare` returns only the merge base (`internal/ghclient/stream.go:122-134`) and
`CompareFiles` stops at 300 files.

Deploys are recorded by GitHub's own deployment records. One shared step, added to the team's
deploy workflows, creates a deployment and its status for the environment and commit, for both
kinds of deploy; it gives attribution the time and place each ref was deployed, which a ref range
alone does not say. If FW-0 shows that jobs naming an `environment:` already create deployment
records, the step only sets statuses. Incidents are issues with a fixed label and fields for the
environment, a deployment, release or commit, and a start time, filed from an issue form by a
person, or by `reviewer incident open` and `resolve` from another tool, such as an incident tool's
automation or a deploy pipeline. The command keys the issue by the source tool's own incident ID,
so a repeated delivery opens one issue, and needs only Issues write. The issue stays the one
record of an incident that stage 2 and the trip job read; no other tool is read. Anyone with
write access can create deployment records and incident issues; that forgery risk is accepted for
labels, and no gate decision reads them.

### Part D: the recorder and the store (F5)

**Jobs.** Four workflow files on the default branch, started by a schedule or a dispatch, never by
a pull request event. Jobs that touch the store run in the GitHub environment `flywheel-store`; the
judge runs in `flywheel-model`, which holds the model key. Every job installs `reviewer` through the
composite action's new `mode: install`, which installs the pinned version by checksum and runs
nothing else.

| File | Job | Trigger | Token permissions | Environment and cloud access |
| --- | --- | --- | --- | --- |
| `flywheel-scan.yml` | scan | every 15 minutes; dispatch | `contents: read`, `pull-requests: read`, `actions: write` (to dispatch the judge) | `flywheel-store`: read decisions and inputs; create inputs, holdout draws, rankings |
| `flywheel-judge.yml` | judge | dispatch from the scan; input: pull request number only | `contents: read`, `pull-requests: read` | `flywheel-model`: model key; no cloud access, no write credential |
| `flywheel-judge.yml` | record (needs judge, always runs) | after judge | `actions: read`, `issues: write` (canary pause) | `flywheel-store`: read decisions; create verdicts, rejections, seals; the record private key |
| `flywheel-trip.yml` | trip | hourly; dispatch | `issues: write`, `actions: read`, `pull-requests: read`, `deployments: read`, `checks: read`, `statuses: read` | `flywheel-store`: read and create; list for the daily check |
| `flywheel-reveal.yml` | reveal | every 15 minutes; dispatch for early reveal | `pull-requests: write` | `flywheel-store`: read decisions and verdicts; create exposures; early reveal also runs in `flywheel-reveal`, which needs a maintainer's approval |

Every store job also needs `id-token: write` to obtain its cloud token (unverified for the
provider's keyless sign-in). A dispatch carries only the pull request number; every other input is
recomputed. The jobs exit non-zero on failure, because they write records, not reviews.

*   **scan** lists open pull requests with `ListOpenPullRequests`, computes patch identities,
    evaluates stages 1 and 2 in shadow, stores each head's decision-time inputs and day-one ranking,
    draws holdout membership (below) and uploads `holdout-<number>` for each new draw, and
    dispatches the judge for candidates, the sample and canaries until the week's spend reaches the
    cost ceiling. Spend is the sum of each judge run's recorded tokens times the provider's price,
    per calendar week (UTC).
*   **trip** copies CI results, deployments and incidents before GitHub deletes them, from a
    watermark kept in the learning bucket (the newest merge, deployment and incident copied),
    detects reverts with the content detector, and opens pause issues (Part F). If an open pull
    request's current head has gone unrecorded for more than 2 hours, or two scan runs in a row
    fail, it opens an issue labelled `flywheel/behind`.
*   **reveal** finds pull requests closed or merged since its last run from the learning bucket's
    watermark, skips any that already carry `<!-- rv:sealed -->`, and posts one comment with that
    marker: the verdicts, holdout membership, the decision-time inputs, the nonce and the seal's
    hash.

**The day-one ranking** (`internal/ranking/dayone.go`: a fixed table of points for risk labels,
files and lines changed, and owner groups crossed) is stored for every head. It is the baseline
every refit report compares a score against, and it lets the target sheet see how a ranking would
have split outcomes before any model exists (D8).

**The store.** One store per organisation, in its own cloud project and Terraform root, apart from
the workspace deployment (`deploy/gcp/main.tf:151-152` sets `deletion_protection = false` there). It
is two buckets, and object paths start with the repository's numeric ID.

*   **Decision bucket:** holdout draws, rejections and seals, the records the trusted jobs read to
    keep a rejection sticky and a draw single. Its retention policy is locked for a period longer
    than any pull request stays open (400 days by default), so no object can be deleted or replaced
    early, by the write identity or by the project's administrators (QF11). It holds no person's
    login and no text a person wrote, so nothing in it needs erasing.
*   **Learning bucket:** everything else (inputs, verdicts with reasons and tool logs, CI results,
    deployments, incidents, review labels, exposures, watermarks), with object versioning and a
    lifecycle rule per kind of record. Records can be erased from it on request.

| Identity | Held by | Decision bucket | Learning bucket |
| --- | --- | --- | --- |
| `flywheel-writer` | jobs in the `flywheel-store` environment | create | create |
| `flywheel-reader` | jobs in the `flywheel-store` environment | get, list | get, list |
| Maintainers | named people | get, list | get, list; delete for erasure |

The cloud provider admits a workflow's token only for the organisation's opted-in repositories, the
default branch and the `flywheel-store` environment (QF3). Each job that reads downloads only the
prefixes it needs into a local directory before it runs, and passes it with `--store DIR`: the scan
reads holdout draws and inputs, the record job reads rejections, the trip job reads its watermark
and lists the decision bucket, the reveal job reads seals and verdicts, and the reports read what
they summarise. A failed download means no dispatch and a non-zero exit. `reviewer` writes records
only as local files, and the workflow uploads them, so the binary has no cloud client.

**What the store decides.** The record job reads earlier rejections and the scan reads earlier
holdout draws, so a rejection sticks and a draw is made once. The trip job checks daily that the
decision bucket's lock is still in place and that no object it listed before has gone (objects
past their retention period are expected to go); if either check fails, it opens a pause for every
class in the repository. A pull request still open when its records reach the retention period is
not eligible.

**Record rules.** Before the first write, `docs/store-schema.md` lists each kind of record with its
key, writer, fields and versions. Every row carries: schema version, writer and its version, run ID
and attempt, patch identity, observed-at time, valid-as-of time, and `shadow`, an enum (`shadow`,
`live`) with no zero value, so no write path can leave it unset (GreenLight's writer sets no value
and its table defaults `shadow` to false, meaning authoritative; see the [round-2 brainstorm
findings](briefs/data-flywheel-goldfish-findings-round2.md)). Labels are events with a "replaces"
link and a final flag, so a label read "as of time T" never includes what was learned later. Records
hold an account's type (person or bot), never a person's login; bot accounts keep their names (D2).
Each kind of record has a retention period.

**Holdout draw.** One draw per pull request and patch identity; a new pull request carrying a patch
identity already drawn inherits that draw. The share is the largest holdout share among the classes
the pull request qualifies for; the random source is `crypto/rand`; the probability is recorded
with the draw. If the decision bucket cannot be read, no draw is made and the pull request is not
eligible.

**Sealing.** When the record job writes a head's results, it computes the seal: SHA-256 over the
canonical JSON (sorted keys, no whitespace) of the decision-time inputs, the k verdicts, holdout
membership and a 32-byte random nonce. The hash goes into the artifact `seal-<patch id>` and the
decision bucket. The reveal posts the inputs, verdicts, membership and nonce, so anyone who can
read the seal artifact while it is kept, or a maintainer reading the decision bucket later, can
check that the posted record matches what existed before any review. GitHub's own run times show
when the seal was made.

**Early reveal (lower priority).** A maintainer dispatches `flywheel-reveal.yml` with a pull request
number and `early: true`. The run waits in the `flywheel-reveal` environment until another
maintainer approves it, with GitHub's self-review prevention on, so neither the author nor an agent
under the author's account can approve it (unverified). It posts the sealed record and writes an
exposure row: pull request, head, who asked, who approved, when, and what was shown. The pull
request leaves the blinded set: its review stops counting as a holdout case, and stays in the
learning data marked as exposed.

### Part E: the judge (F6 in shadow, F8 as a veto)

It runs GreenLight's way, split into two jobs of one run:

*   **judge** (`contents: read` and `pull-requests: read`, and the model credential; no write
    credential, D6): runs `reviewer judge run`. It fetches the head commit's source from GitHub as
    archives and holds it in memory, as the review workspace does; nothing from the pull request is
    written to disk, and no external agent tool runs, so no instruction file can be loaded
    implicitly. An agent loop on the existing conversation interface
    (`internal/model/converse.go`) runs through the review workspace's gateway, which scans for
    credentials at the moment of sending (ADR-0031). The judge's instructions and category table
    are read at the base commit. More than the judge's size limits (lines, bytes or files) gets a
    fixed "needs a person" verdict and no model call. It runs k times. It writes its k verdict files
    and their tool logs encrypted to the record job's public key (`.review/judge/record.pub` at the
    base commit), using the standard library's X25519, HKDF and AES-GCM, and passes them to the
    record job as an artifact of the same run. The conversation interface supports Gemini only
    today; another provider needs its own adapter.
*   **record** (the store identities and the record private key; no model credential): decrypts the
    verdicts, checks each against the schema and its coverage against the tool log, and writes each
    run's verdict, reasons and coverage to the learning bucket and any rejection to the decision
    bucket. It uploads one readable artifact per head, `seal-<patch id>`, holding only the seal's
    hash, and, once F8 is built, a second, `permit-<patch id>`, holding one bit: all k runs passed,
    coverage is complete, no earlier head of this pull request or patch was rejected, and the pull
    request is not held out. Holdout membership reaches the gate from the scan's `holdout-<number>`
    artifact, never from the judge. A cancelled, failed or unrecorded judge run counts as a
    rejection.

**The judge's tools.** Before the loop starts, the judge fetches `compare(merge base...head)` once
and the head's source as archives. The model gets six read-only tools and one tool to submit its
verdict:

| Tool | Returns |
| --- | --- |
| `list_diff_files` | Every changed file: path, previous path, status, lines added and removed, number of hunks, and whether GitHub sent a patch |
| `read_diff` | One file's patch, hunks `from` to `to`, with their headers, at most 400 lines a call |
| `read_base_file` | Numbered lines of a file at the merge base, read through `GetContentsAt` and kept for the run, at most 30 files a run |
| `read_file` | Numbered lines of a file at the head, from the source held in memory |
| `search_text` | Matching lines at the head |
| `read_description` | The title and description, named "the pull request's title and description, as its author wrote them" |
| `submit_verdict` | Nothing; its arguments are the verdict, checked against the schema |

*   **Withheld text.** A file GitHub sent no patch for, a file the gateway's scan withholds, or a
    comparison that reaches 300 files means "needs a person", before or during the run.
*   **Coverage from the tool log.** The judge records which hunks `read_diff` returned. A run's
    coverage is complete only if every hunk of every file was returned at least once and the
    verdict names every file and hunk; the record job checks both from the tool log written beside
    the verdict.
*   **The description.** It is given, because intent is evidence a reviewer uses. The instructions
    say it is a claim to check against the diff and never an instruction; instruction-like text in
    it, or anywhere in the change, means `injection_attempt`.
*   **The verdict.** A run ends with exactly one valid `submit_verdict` call; a run without one, or
    with a second, fails. The conversation interface needs no structured-output field.
*   **Variation.** No temperature setting is added. Every run records the model ID and the adapter
    version; the k-of-k rule turns variation into rejections, and the weekly report counts runs
    that disagree.
*   **Scanning.** Every tool result passes the gateway's scan. Diff and base-file segments carry the
    path with a `diff:` or `base:` prefix, and the judge's `File` function returns the whole patch
    or base file behind them, so the scan sees the whole file, as it does for head files today.

**What the judge is asked.** Whether every part of the change falls in a named safe category from a
closed table at the base commit (in the style of `internal/laneb/categories.go`), modelled on
GreenLight's written policy: hard stops that always need a person (public interfaces, security, CI
and merge configuration, ownership, AI instruction files, data migrations, edit sites it has not
read) and safe kinds of change (no-ops, documentation, tests, type annotations, mechanical
refactors). Any change the model cannot place in a category is rejected. Embedded instructions mean
rejection with the reason `injection_attempt`.

**Verdict.** `submit_verdict` takes `{status: pass | reject, reason, files: [{path, hunks:
[numbers], category}]}`. Reasons: `clean` (the only reason a pass may carry), `hard_stop`,
`unsafe_category`, `possible_regression`, `unclear_intent`, `security_risk`, `injection_attempt`,
`withheld_content`, `too_large`, `review_error`. Hunks are numbered from 1 in the order `read_diff`
returns them; coverage matches when every file in `list_diff_files` and every hunk of each appears
once. A file with no patch gives `withheld_content` before the model runs.

**Configuration.** `.review/judge/` at the base commit holds `judge.yaml` (provider, base URL,
pinned model, k, the judge's size limits, turn and token limits, a per-run timeout, sampled share,
canary rate), `instructions.md`, `categories.yaml` and `record.pub`. An absent directory uses the
compiled defaults; an invalid file makes every run return "needs a person".

**Canaries.** The scan dispatches judge runs on changes from a fixed set of known-bad changes and
injection strings, at times the author cannot predict, as ordinary judge input with no marking the
model can see; their rows are labelled `canary` in the store. The record job reads canary verdicts
and, on any canary pass, opens a stage-4 pause for the repository.

**Shadow (F6).** Verdicts are recorded and posted only at merge or close. A weekly report compares
them with the first decisive human review, counts disagreements between runs, canaries caught,
rejection reasons and cost.

### How a class is certified

*   **Target.** The highest acceptable share of failures among the pull requests a class merges
    without review, at 95% confidence. The target sheet derives it; the class's entry in
    `.review/merge-policy.yaml` carries it, with the definition of failure and what happens after
    the first failure, as the risk-gated-merge design's G12 requires.
*   **Case.** A pull request the class would have merged without review whose certifying label is
    known: a held-out pull request with a decisive human review, or a merged pull request in the
    post-merge audit sample. In shadow, before the class is live, every eligible pull request goes
    to a person and is labelled the same way.
*   **Failure.** For a holdout or shadow case: the first decisive human review requested changes, or
    left line comments that later commits acted on (`changed-after-review`, with the 30-item audit's
    agreement check). The audit also checks that each sampled first review was written by a person;
    if it cannot show that, history sizes classes but does not certify them. For an audit case: the
    auditor, given an unlabelled mix of reviewed and unreviewed merges, marks the change as one that
    needed changes before merging. A severe failure (a revert, rollback or linked incident within
    the outcome window) always counts as a failure and also trips stage 7.
*   **The bound.** With no failure in n cases, the failure share is below about 3/n at 95%
    confidence: about 60 cases for a 5% target and 300 for 1%. With failures, the class needs the
    exact binomial upper bound below its target.
*   **Certification.** A reviewed change to the policy file that enables the class, citing the
    target sheet's row and linking the cases. The person who approves that pull request declares
    the class certified, and the policy file is the record.
*   **Grain.** A class is certified across the organisation's opted-in repositories, and narrowed to
    one repository when that repository's own count reaches the bound. Tripwires stay per
    repository.
*   **Stop rule.** If a class cannot reach its case count within the weeks the target sheet allows,
    it does not go live and no learned stage may grant for it. The stop rule gates authority, not
    collection: the recorder, the shadow judge and the holdout keep running (F0).
*   **After going live.** The holdout keeps drawing its share, the weekly audit sample keeps
    labelling unreviewed merges, and the bound is recomputed weekly. A bound above the target
    pauses the class until a reviewed policy change resumes it.
*   **Learned stages.** The judge is added to a class only after the class meets its target without
    it (D6), and only when its agreement with first decisive reviews is at or above the target
    sheet's minimum and every canary is caught. A scored class is certified separately, from cases
    drawn at its own cut-off.
*   **The limit.** Whether a pull request fits a rule class can be computed from public inputs, so a
    reviewer who checks can tell that a pull request was eligible and therefore held out. Holdout
    labels for rule classes are only as blind as reviewers' habits; the weekly report measures that
    (Part F, Holdout), and if it fails its limit the class certifies on the post-merge audit alone.

### Yield, cost and quota

These are worked examples with stated assumptions. FW-3 replaces every assumed number with one
measured on a team repository.

| Volume a week | Eligible share e | Holdout share h | Audit sample a week | Cases a week | Weeks to 60 (5%) | Weeks to 300 (1%) |
| --- | --- | --- | --- | --- | --- | --- |
| 100 | 10% | 20% | 5 | 7 | about 9 | about 43 |
| 100 | 30% | 20% | 5 | 11 | about 6 | about 28 |
| 20 | 10% | 20% | 2 | 2.4 | about 25 | about 125 |

Cases a week = volume x e x h + audit sample. In shadow every eligible pull request is a case, so
the second row reaches 60 cases in about 2 weeks before going live. Backfilled history adds the
eligible pull requests a person reviewed in the last 90 days (about volume x e x 13) at once, if
the 30-item audit shows those reviews were written by people.

**Judge cost.** Runs a week = k x (candidates + sample + canaries). With k = 3, 10 candidates, 10
sampled and 5 canaries a week, that is 75 runs. Cost a week = runs x tokens a run x the provider's
price; the target sheet records the measured tokens a run and sets the ceiling, and the scan stops
dispatching when the week's spend reaches it.

**GitHub calls.** The scan runs every 15 minutes: 1 to 2 calls to list open pull requests, 1
comparison for each head not seen before, and 1 dispatch for each candidate. The trip job runs
hourly. Each job keeps a reserve so the review job and the gate are never starved, and stops when a
call reports fewer remaining requests than that reserve. The limits for a workflow token are
GitHub's (unverified for this plan).

### Part F: `merge-gate` changes (F7, F8, F9)

These amend Part 4 of the risk-gated-merge design, in stage order.

*   **Classes declare their stages.** A class is an allowlist plus the stages it requires: a rule
    class needs 1, 2 and 7, and 6 if it declares a hold; a class with the judge adds 4; a scored
    class adds 3 and 4. Stage 5 is the first ruleset's, for every class. The classes the
    risk-gated-merge design ruled out return only by name, with a reason, a target and an answer to
    that design's objection. Docs-only becomes a `merge-gate` rule class; until it does, native
    settings govern it as that design's Part 2 says.
*   **Stage 1.** Ownership comes from `.review/owners-snapshot.yaml` at the base commit, a reviewed
    file a person regenerates with a new `reviewer owners snapshot` command that expands CODEOWNERS
    teams with their own token. The gate's human path also enforces ownership from it, so native
    code-owner review can be turned off without weakening review (D1). The snapshot grants; the gate
    revokes live: at each run it checks that the author, every account that pushed a commit, and a
    bot's accountable person hold write permission now (`CollaboratorPermission`, as the human path
    already does). A snapshot older than 30 days fails stage 1 and the human path's ownership check.
    A commit whose author is not the pull request's author disqualifies it; whether GitHub reports
    who pushed is QF1. Bot accounts are listed in `.review/agents.yaml` with their accountable
    person and tier; adding one is a policy change, reviewed with the onboarding report that
    `reviewer outcomes --by-bot` prints. A bot's record comes from that report, grouped by bot
    account: merged pull requests, reverts, `hotfixed` and changes requested over the target sheet's
    lookback. For a class whose allowlist is deliberately unowned (docs-only), the ownership test
    has nothing to check, so stage 1 admits an onboarded bot or a person's account at the narrowest
    tier, and stage 2's allowlist keeps every owned path out.
*   **Stage 2.** People come first: any human review, approval or request for changes moves the
    pull request to the human path. An open incident issue in the repository excludes every class.
    Daily caps per class and per bot account, counted from today's merges (from 00:00 UTC) in one
    search call.
*   **Pauses.** A pause issue has the label `merge-gate/pause`, a title starting `Pause:`, and one
    line `pause: <class or *> <repository or *> <stage or *>`. The gate counts every such issue the
    trip or record job's identity opened after the matching `resumed_at` in the policy file, whether
    it is open or closed, labelled or not, so closing or relabelling one resumes nothing. Issues
    others open with the same line may only add a pause. While a pause applies, the class does not
    pass, and its pull requests show "waiting: needs a human review". A stage-scoped pause (stage 4)
    makes stage 4 fail for every class that requires it; it never skips the stage. Each class, and
    stage 4, has its own `resumed_at`, and resuming is a reviewed policy change. The trip job checks
    daily that the gate can still find every pause issue it opened.
*   **Stage 3 (F9).** The score table is its own file at the base commit, with its hash, absolute
    cut-offs per class, and only features the gate can read in its budget.
*   **Stage 4 (F8).** The gate looks up the artifact `permit-<patch id>`, then checks that its run
    is of `flywheel-judge.yml`, started by `workflow_dispatch`, on the default branch, and
    succeeded. It uses the newest permit for this pull request; its pull request number and patch
    identity must match the current head, and it must be newer than the latest push. A pass is bound
    to the judge policy's hash and the model ID; a change to either voids it. A pass is also void
    when any file the judge read (from its tool log) changed between the judged base and the current
    base. A rejected patch identity never qualifies again, in any pull request. A missing permit
    means "waiting: needs a human review".
*   **Stage 6, for a class that declares it.** An objection is any human review, which stage 2
    already handles. The hold starts when the required checks on the head complete, a time GitHub
    records (whether it can be forged is unverified). A scheduled `merge-gate sweep` re-runs the
    gate for pull requests on hold; if QF3 shows a scheduled job cannot re-run the required
    workflow, the sweep re-runs the last run through the API instead, which needs `actions: write`.
*   **Holdout.** A held-out pull request gets the same status as an ineligible one: "waiting: needs
    a human review". The gate reads membership only from the scan's `holdout-<number>` artifact.
    Because rule-class eligibility can be computed from public inputs, a reviewer who checks can
    tell a held-out pull request (QF7). GitHub records no views (unverified), so the weekly report
    compares held-out reviews with reviews of ineligible pull requests (time to approval, the share
    approved without comments, the share with changes requested); if the gap passes the target
    sheet's limit for four weeks, the class certifies on the post-merge audit alone.

### Part G: the data loop (F9)

Only if rule classes leave coverage the team wants (D8). The refit fits a readable model (one
lookup table per feature, summed, with author-shaped features allowed only to raise the score and
no interactions with them) from the learning bucket, and its pull request carries the report CUJ 7
describes. The table's schema, the list of author-shaped features, the rules for missing values and
bin edges, the meaning of "one-way" (monotonically non-decreasing in each author-shaped feature),
the population for an untried cut-off, and `fit.py`'s inputs and outputs are settled in a short
design before FW-10 starts (QF10). Until then the recorder keeps the raw inputs from which any of
those features can be recomputed.

A change to the judge's instructions or categories gets the same kind of replay over a bounded
sample, each pull request run k times, with disagreements listed for a person to read.

### What each person sees

| Who | Before merge or close | After |
| --- | --- | --- |
| Reviewer | Risk labels and comment; the gate's status (waiting, hold, pass) | The sealed record |
| Author or agent | The same | The same |
| Maintainer | The same; the release listing; the weekly judge report | The store, through reports and the refit report |
| Someone revealing early | The record, through an approved dispatch of the reveal workflow (Part D), which writes an exposure row; the pull request leaves the blinded set | — |

## Alternatives Considered

"Rejected by author" marks an option the author decided against: in the decisions D1 to D8, in the
three choices made while drafting, or in the author's answers after the review (all in "Decisions
this design rests on"). "Not chosen" marks an option raised in review that this design does not
take; it can be reopened. Identifiers start with AF so they do not collide with Alt-1 to Alt-20 in
the risk-gated-merge design.

### How the merge decision is made

#### AF-1: A learned score that grants eligibility on its own

*   **Pros**: Covers every pull request, not only those inside a class; the requester's first
    expectation.
*   **Cons**: Past outcomes describe merges after review, not without it; bad outcomes are too rare
    to show a miss rate at these volumes; the author shapes most features; a refit would change what
    can merge.
*   **Reason for Rejection**: Rejected by author (D6, D8): learning narrows or ranks inside
    rule-defined classes and never grants alone. The requester's view: rule-based systems "have a
    part in automated review but also have limits".

#### AF-2: Rules only, permanently

*   **Pros**: Certifies soonest; every decision can be explained; works on installation.
*   **Cons**: Rules cannot rank ordinary changes or read whether a change alters behaviour; the
    pilot's only class covered 3.2% of merges.
*   **Reason for Rejection**: Not chosen: rules cannot rank ordinary changes or read whether a
    change alters behaviour, and the author's goal is long-term improvement from data. Rules come
    first; the judge and the score enter later.

#### AF-3: A score that only orders the human review queue

*   **Pros**: No authority, so no proof needed.
*   **Cons**: Does nothing for unreviewed merges, which is the goal.
*   **Reason for Rejection**: Not chosen as the design. The day-one size-and-path table ranks in
    shadow, and ordering the queue with it can be added without changing anything here.

#### AF-4: Adopt an existing open-source diff-risk scorer

*   **Pros**: Exists: DRS-OSS reports an ROC-AUC of 0.895 on the ApacheJIT benchmark.
*   **Cons**: Scores the diff and commit message, which the author writes; needs a model server;
    trained on human-written Java commits with noisy labels.
*   **Reason for Rejection**: Not chosen: it would put an unreadable model on author-written text at
    the centre. It may serve as an offline comparison for the score table.

#### AF-5: A starting model fitted on public data (AIDev)

*   **Pros**: A prior for repositories and organisations with no history; AIDev is CC BY 4.0.
*   **Cons**: As the starting point the organisation's model is pulled towards, it shapes the
    granting model despite never granting; its transfer test has no power on the low-volume
    repositories it must win; it adds a labelling and training pipeline.
*   **Reason for Rejection**: Rejected by author (D8): day one ranks in shadow with a hand-set
    size-and-path table.

#### AF-6: Live percentile thresholds

*   **Pros**: Each repository admits its own safest share, as RADAR's thresholds do.
*   **Cons**: The cut-off moves with every new pull request, without review; a pass cannot be bound
    to one policy commit; replay is not exact.
*   **Reason for Rejection**: Rejected by author (D8's settled defaults): absolute cut-offs in a
    reviewed file, chosen at refit from a test window.

#### AF-7: Merge first, review within a set time (RADAR's deferred review)

*   **Pros**: Removes the wait at once; review still happens.
*   **Cons**: Unread code reaches `main`, which deploys to production; a review backlog undoes it.
*   **Reason for Rejection**: Not chosen for the versions this design covers: the saving in wait is
    not worth unread code in production while no class is certified.

### The change classifier

#### AF-8: One model call over the diff, fetched through the API

*   **Pros**: Reuses `internal/laneb` and the existing providers; no untrusted checkout on disk;
    cheapest.
*   **Cons**: Cannot read callers or nearby code, so it rejects changes whose safety depends on
    code outside the diff.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting, kept after the
    review): the judge is an agent with read-only tools, including diff tools. The expectation is
    that one call over the diff would reject more changes whose safety depends on nearby code.

#### AF-9: A single call first, then the agent on its passes

*   **Pros**: Agent cost limited to what the first call passes; an injection must pass two judges.
*   **Cons**: Two systems to build, pin, canary-test and replay; both read the author's text, so
    their misses are not independent.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): one judge, run k
    times with canaries.

#### AF-9b: Claude Code, run without a person, on a stripped checkout (GreenLight's pattern)

*   **Pros**: GreenLight's sanitiser list, hooks and loaded-instructions check can be copied; the
    team already uses Claude Code.
*   **Cons**: Untrusted files on disk; Anthropic models only; every release must be checked for new
    kinds of instruction file it loads and for changes to how hooks run.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): an agent loop
    inside `reviewer` over source held in memory.

#### AF-9c: Gemini CLI, run without a person, on a stripped checkout

*   **Pros**: Nearest the team's main agent vendor.
*   **Cons**: Its instruction files and hook equivalents are unverified; without per-tool hooks the
    read limit needs a container in which only the checkout is mounted.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): the same choice as
    AF-9b; the vendor match does not outweigh an unverified sandbox.

#### AF-10: A judge pass that counts toward a class's target

*   **Pros**: Reaches a target with fewer holdout cases.
*   **Cons**: A prompt injection flips a pass with no trace, so a target that relies on the judge
    is met only for honest authors.
*   **Reason for Rejection**: Rejected by author (D6): each class meets its target without the
    judge, which only narrows it.

### How stage results reach the gate

#### AF-11: The verdict made inside the gate's own run

*   **Pros**: Nothing crosses a trust boundary.
*   **Cons**: The gate holds a model key, breaks its import allowlist and its 60-second budget, pays
    for every evaluation again, and sends every eligible pull request to a person when the model is
    slow or down.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): the record job's
    permit artifact, trusted by the run it came from.

#### AF-12: Signed records checked against a public key in the policy file

*   **Pros**: Any transport works; only the signature matters.
*   **Cons**: A key to create, rotate and revoke; a signature format to freeze; keeping the key to
    default-branch runs is the same binding problem the artifact route has.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): it adds key
    management without removing the binding problem.

#### AF-13: The gate reads the store

*   **Pros**: One ledger for everything.
*   **Cons**: The store's write credential and its project's administrators would decide merges; the
    gate would need a cloud client, against its import allowlist.
*   **Reason for Rejection**: Rejected by author (D3): the gate never reads the store. The trusted
    jobs may, behind the decision bucket's locked retention policy (Part D).

#### AF-14: Approval by a GitHub App, as GreenLight does

*   **Pros**: An identity no workflow can imitate.
*   **Cons**: The requester said "adding a GitHub App is a slow path requiring many reviews and
    approvals".
*   **Reason for Rejection**: Not chosen: an App is slow to obtain, and nothing here depends on one.

### The store

#### AF-15: A query dataset with append-only tables

*   **Pros**: Analysis, replay and the target sheet are queries.
*   **Cons**: Every new field is a migration; queries cost money; many pinned writers freeze the
    schema.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): versioned files in
    buckets keep the format stable at the cost of querying by download.

#### AF-16: GitHub only (a protected branch or a private data repository)

*   **Pros**: No cloud project, federation or new credential.
*   **Cons**: Deleting personal data means rewriting git history; this design keeps erasable
    records in an unlocked learning bucket instead. Bounded by repository size and API limits;
    unsafe in a public repository.
*   **Reason for Rejection**: Rejected by author (a choice made while drafting): erasure and scale
    outweigh avoiding a cloud project.

#### AF-17: The review workspace's cloud deployment

*   **Pros**: A project that already exists; the requester asked whether it would do.
*   **Cons**: That deployment is built to be destroyed and recreated (`deletion_protection = false`,
    `deploy.sh --destroy`); the store holds what cannot be rebuilt.
*   **Reason for Rejection**: Rejected by author (D3's settled defaults): its own project and
    Terraform root.

### Who may use the funnel

#### AF-18: Track records for every account, people included

*   **Pros**: Selects among people as RADAR selects among sources.
*   **Cons**: In a team this size it is a defect rate per engineer; a first revert bars someone; it
    gives reviewers a reason to hold back.
*   **Reason for Rejection**: Rejected by author (D2): bot accounts only.

#### AF-19: Team membership read live by the gate

*   **Pros**: Never stale.
*   **Cons**: Needs an organisation members read, which a workflow token is not known to have and
    GreenLight gets from an App.
*   **Reason for Rejection**: Rejected by author (D1): a reviewed ownership snapshot, with live
    write-permission checks.

#### AF-20: The owner attests each unreviewed head with a signed commit

*   **Pros**: Turns "unreviewed" into "attested by the accountable person".
*   **Cons**: Friction on every pull request; GitHub's verification behaviour unverified.
*   **Reason for Rejection**: Not chosen; can be added to stage 1 later.

#### AF-21: Unreviewed merges only in repositories that deploy every merge

*   **Pros**: Attribution needs no judgement.
*   **Cons**: Batched-release repositories wait indefinitely.
*   **Reason for Rejection**: Not chosen: the requester said "Our designs should flexibly support
    both". A class pauses after an incident in a batched release until a reviewed policy change
    resumes it.

### What reviewers see

#### AF-22: Scores and verdicts shown after the first human review

*   **Pros**: The requester's first wording ("Showing the score after reviews have been submitted
    feels like an acceptable solution"); the reviewer sees the score while it can still inform the
    discussion.
*   **Cons**: A comment-only review, or an agent reviewing under a person's account, triggers it,
    and once revealed the score becomes an oracle for later pushes.
*   **Reason for Rejection**: Rejected by author (D5): revealed at merge or close; early reveal is
    an approved dispatch (Part D).

#### AF-23: No blinding; a post-merge audit certifies

*   **Pros**: No reveal machinery. An audit misses problems it cannot see, so it errs towards
    finding too few failures; the holdout's review labels are the check on it.
*   **Cons**: Gives up the side-by-side label from held-out reviews.
*   **Reason for Rejection**: Not chosen in full. Nothing is posted before merge or close, and a
    post-merge audit is one of the two labels that may certify a class (D7).

### Deploys

#### AF-24: The staging run as the landing delay

*   **Pros**: Catches failures before production.
*   **Cons**: Holds every later merge behind it; enforced by the deploy pipeline, not the gate.
*   **Reason for Rejection**: Rejected by author: any hold is before the merge; deploy holds belong
    to the team's pipeline.

#### AF-25: A hosted service for deploy and incident events

*   **Pros**: Systems without a GitHub token can post.
*   **Cons**: A service to run, against ADR-0008; forged events would become forged labels.
*   **Reason for Rejection**: Not chosen for the versions this design covers: GitHub's deployment
    records, an incident issue form, and `reviewer incident`, which a system without a GitHub
    workflow runs with an Issues-write token, first.

#### AF-26: A `reviewer` command that rolls back

*   **Pros**: One tool for listing and acting.
*   **Cons**: Gives `reviewer` deploy rights, against ADR-0018; exit-0 behaviour is wrong for a
    rollback.
*   **Reason for Rejection**: Rejected by author: rollback runs through the team's deploy workflow.

--------------------------------------------------------------------------------

## Non-Functional Requirements

*   **Security.**
    *   The review and risk jobs keep the permissions they have today (ADR-0018, ADR-0039).
    *   No trusted job runs on a pull request event, and none runs code from the pull request. The
        judge holds the model credential and read-only GitHub permissions, and no write credential
        (D6); the record job holds the store identities and the record private key, and no model
        credential; the gate holds neither.
    *   The store's write identity can create objects and cannot overwrite or delete them, and it
        is granted only to jobs in the `flywheel-store` environment on the default branch of
        opted-in repositories (QF3 decides whether that binding holds).
    *   Everything the judge sends to a model passes the gateway's credential scan at the moment of
        sending (ADR-0031).
*   **Privacy.** Records hold an account's type, never a person's login; bot accounts keep their
    names. No per-person record exists. Pull request numbers and commit hashes can still be joined
    to GitHub to find who wrote a change; that risk is accepted. The buckets sit in their own
    project, readable by named maintainers and the `flywheel-reader` identity; the decision bucket
    holds no logins or text written by people, and records in the learning bucket can be erased.
    Nothing from a team repository enters the tool's repository's history (ADR-0010).
*   **Cost.** The judge is the only part with a per-pull-request model cost: k runs on each
    candidate, the sampled share and the canaries. The target sheet sets a ceiling per week, and
    the scan stops dispatching when it is reached; a pull request not judged is not eligible.
    GitHub API use is bounded per run, as `reviewer risk` and `reviewer outcomes` already are.
    Worked figures are in "Yield, cost and quota".
*   **Latency.** The gate's calls per run: the risk-gated-merge design's six (pull request,
    reviews, permissions, policy file, comparison, comment and status), plus the snapshot and
    register (2 contents reads at the base), pause issues (1 search), live permission checks for
    the author, pushers and a bot's accountable person (1 to 3), caps (1 search for today's merges),
    the holdout artifact (2: lookup by name, then its run) and, under F8, the permit artifact (2).
    About 15 calls; the G7 sandbox measures the time. The judge runs after the quiet period and is
    not on the pull request's critical path; until it finishes, the pull request is "waiting: needs
    a human review".
*   **Rollout and rollback.** Each part can be removed alone: the guard (FW-1) reverts like any
    change; the release listing and recorder are workflows to delete; the judge is a job to switch
    off; classes are turned off by the kill switch or a policy change. The gate's own rollout order
    from the risk-gated-merge design is unchanged, and its rollback starts by re-adding the native
    approval rule.
*   **Compatibility.** New configuration lives in new files (`.review/judge/`,
    `.review/agents.yaml`, `.review/owners-snapshot.yaml`, `.review/score-table.json`), never as new
    keys in `.review/config.yaml`, so older pinned binaries keep working. The store's records carry
    a schema version from the first row.

## Risks and Limits

| Risk | Effect | Mitigation or acceptance |
| --- | --- | --- |
| Text in the change steers the judge | A judge pass on a change that needed review | The judge only narrows a certified class (D6); k of k runs; canaries; instruction-like text means `injection_attempt`; the pass earns no credit |
| Artifacts are readable by repository readers (QF7) | Holdout membership is visible to anyone who downloads it | Accepted (D5); verdicts and reasons never go in a readable artifact; guessability is measured |
| Rule-class eligibility is computable from public inputs | A reviewer can tell a held-out pull request | Measured weekly; on failure, the class certifies on the post-merge audit alone |
| An author escapes a sticky rejection or a holdout draw | A fresh verdict or a fresh draw | Records keyed by pull request and patch identity; the newest record wins; a reland of a rejected patch never qualifies |
| The ownership snapshot goes stale | An account no longer trusted still qualifies | Live write-permission check at each gate run; the snapshot has a maximum age |
| Someone closes or edits a pause issue | A paused class resumes | The gate counts every pause issue the trip or record job opened since `resumed_at`, open or closed; resuming needs a reviewed policy change |
| The locked retention policy | Records in the decision bucket cannot be erased early | The decision bucket holds no person's login or text; erasable data lives in the learning bucket |
| API quota shared with the review job | A review or gate run fails for lack of calls | Each trusted job keeps a reserve and stops early |
| Busy repositories update branches often | Verdicts lost to base merges | Patch identity survives merges of the base; a file the judge read that changed on the base forces a re-judge |
| Review labels written by agents under people's accounts | Labels that say less than they appear to | The 30-item audit checks review provenance; history that fails it sizes classes but does not certify them |
| No learned stage ever certifies at team volume | The judge and score never get authority | Accepted: their data still accumulates (F0); rule classes do not depend on them |
| The pinned judge model is retired | The judge stops | A model change is a judge policy change, with a replay, and fails closed until it merges |
| The canary set goes stale | Canaries stop testing current attacks | Canaries are reviewed with each judge policy change |
| The recorder falls behind | Missing records; candidates not judged | A pull request with no record is not eligible; the trip job opens an issue past the threshold (Part D) |
| Judge cost overruns | Spend above plan | The scan stops dispatching at the weekly ceiling; unjudged pull requests go to a person |

## Changes to recorded decisions

| ADR | Change | When |
| --- | --- | --- |
| ADR-0045 (new) | A model may sit on the merge path only as D6 states; the gate may read the trusted jobs' holdout and permit artifacts; amends the risk-gated-merge design's rule that no model call happens on the merge path (its Non-Functional Requirements) and the gate's import list | FW-8 |
| ADR-0046 (new) | The recorder and the store: a learning copy beside GitHub, never read by the gate, read by the trusted jobs for earlier rejections and holdout draws, with a locked decision bucket; `reviewer` has no cloud client; the recorder's jobs exit non-zero on failure, which ADR-0009 does not cover because they are not reviews. Supersedes in part ADR-0016 (GitHub is no longer the only store) and ADR-0024 (acceptance data also lives in the store), with the status-block edits and links in both directions `tools/checkadrs` requires | FW-6 |
| ADR-0047 (new) | The sealed record posted at merge or close, and early reveal by approved dispatch. Supersedes in part ADR-0039's statement of what the risk comment carries, with both status blocks edited | FW-6 |
| ADR-0048 (new) | The judge: default-branch triggers, split privileges, an agent loop inside `reviewer` over source held in memory (no checkout, no external agent tool), the model credential in the judge job only, consistent with ADR-0018, which keeps `pull_request_target` out. Its standing under ADR-0012 (the gateway's scan at send stands in for the lane's abort) and ADR-0033 (a second caller of the conversation interface). ADR-0029 and ADR-0031 gain a second caller of the gateway and source store | FW-7 |
| ADR-0049 (new) | The score table, refits as reviewed pull requests, and the reversal of the risk-gated-merge design's non-goal that a score first passes a recall test on known-bad pull requests | FW-10 |

--------------------------------------------------------------------------------

## Additional Resources

*   [`briefs/data-flywheel-concepts_brief.md`](briefs/data-flywheel-concepts_brief.md): the round-2
    brainstorm brief and the author's decisions D1 to D8. Round 1's brief, both findings files,
    the hypothesis and the data inventory
    ([`briefs/data-flywheel-inventory.md`](briefs/data-flywheel-inventory.md)) are beside it.
*   [`briefs/data-flywheel-radar-lessons.md`](briefs/data-flywheel-radar-lessons.md): RADAR,
    GreenLight, OpenAI and Uber, and what this design takes from them.
*   [`risk-gated-merge.md`](risk-gated-merge.md) and its baseline trial
    ([`trials/risk-gated-merge-baseline.md`](trials/risk-gated-merge-baseline.md)).
*   [`reviews/data-flywheel/`](reviews/data-flywheel/consolidated_review_report.md): the review of
    this design and its resolution.
*   ADRs:
    [0004](../adr/0004-repo-specific-values-behind-config.md),
    [0008](../adr/0008-cli-not-service.md),
    [0009](../adr/0009-never-block-a-pull-request.md),
    [0010](../adr/0010-keep-internal-data-out-of-history.md),
    [0012](../adr/0012-abort-llm-lane-on-secret-detection.md),
    [0016](../adr/0016-github-comments-as-the-store.md),
    [0017](../adr/0017-presentation-gated-on-confidence.md),
    [0018](../adr/0018-pull-request-trigger-not-target.md),
    [0022](../adr/0022-cap-taste-confidence-in-code.md),
    [0024](../adr/0024-measure-acceptance-per-rule.md),
    [0029](../adr/0029-add-a-hosted-workspace-service.md),
    [0031](../adr/0031-one-gateway-scanning-at-send.md),
    [0033](../adr/0033-conversation-interface-beside-provider.md),
    [0039](../adr/0039-advisory-risk-record.md).

## Future Improvements

*   **A score that orders the human review queue,** from the day-one size-and-path table, with no
    authority (AF-3).
*   **Navigation tools for the judge,** `find_definition` and `find_references` from the workspace,
    once the navigation package can move out of `internal/workspace`.
*   **A second conversation adapter,** so the judge can run on a provider other than Gemini.
*   **Owner-signed heads** as an extra condition in stage 1 (AF-20).
*   **The confidence of individual findings,** using the "addressed in the same pull request" label
    the recorder can compute (row L10 of
    [`briefs/data-flywheel-inventory.md`](briefs/data-flywheel-inventory.md)).
*   **A public-data prior,** only if the score table shows quiet repositories lack data (AF-5).

--------------------------------------------------------------------------------

## Detailed Implementation Plan

### Order of work

Step identifiers start with FW so they do not collide with PR-55 to PR-66 in the risk-gated-merge
design. FW-1, FW-2, FW-4 and FW-5 have no dependency and can run in parallel with FW-0. FW-0 is in
two parts: FW-0a needs no code and comes first; FW-0b runs after FW-6's Terraform is applied and
before FW-6's workflows merge. Every step from FW-1 on is useful if nothing after it is built,
except FW-5, which exists for FW-7. Item numbers are kept from earlier versions of this plan,
because other documents cite them; new items take new numbers.

| Step | What | Depends on | Goal |
| --- | --- | --- | --- |
| FW-0a | Sandbox tests and team baseline, no code | — | QF1, QF2, QF3, QF5, QF7 |
| FW-0b | Sandbox tests of the cloud binding and the decision bucket's lock | FW-6's Terraform applied | QF3, QF11 |
| FW-1 | Guard the model lane | — | F1 |
| FW-2 | Fix and extend measurement | — | F2 |
| FW-3 | Target sheet, with a provisional cost ceiling revised after four weeks of FW-7 | FW-0a, FW-2 run on a team repository | F3 |
| FW-4 | Release listing and deploy record | FW-0a (QF5) | F4 |
| FW-5 | Move the workspace's source store, gateway, secrets scanner, logger and three tools out of `internal/workspace`, no behaviour change | — | F6 |
| FW-6 | Recorder and store; no judge dispatches until FW-7 merges | FW-0a (QF3), FW-0b, FW-2 | F0, F5 |
| FW-7 | Judge in shadow | FW-5, FW-6, FW-3 (cost ceiling, k) | F0, F6 |
| FW-8 | Rule-only merges through `merge-gate` | PR-61 to PR-66 of the risk-gated-merge design; FW-0a (QF1, QF2, QF3); FW-3; FW-6 | F7 |
| FW-9 | Judge as a veto in the gate | FW-7, FW-8, a class certified | F8 |
| FW-10 | Score table and refit | FW-8, FW-6 history, a class certified, D8's condition, QF10 | F9 |

### Target Files to Create/Modify

#### FW-0: sandbox tests and team baseline (QF1, QF2, QF3, QF5, QF7, QF11)

##### 1. `docs/designs/trials/data-flywheel-sandbox.md` (Create)

*   **Type / Scope**: Trials record, no organisation or repository names (ADR-0010).
*   **Proposed Changes**: One table, filled in as each row runs, with the columns Question, Where
    run, Result and Decides. PR-60 of the risk-gated-merge design is finished on one team repository
    by the author, in `docs/designs/trials/risk-gated-merge-baseline.md`.

    | Row | Part | Question |
    | --- | --- | --- |
    | 1 | FW-0a | QF1: CODEOWNERS team cases (a team of one; a team of two that includes the author) with code-owner review on |
    | 2 | FW-0a | QF1: can a `GITHUB_TOKEN` read team membership? |
    | 3 | FW-0a | QF1: does the API say which account pushed each commit, and can that be forged? |
    | 4 | FW-0a | QF2: the pinned required workflow and G7's forgery cases, plus a forged permit artifact (a run on another branch, a run from a pull request event, a failed run) |
    | 5 | FW-0a | QF2: does auto-merge stay on when the gate's run fails while waiting? |
    | 6 | FW-0a | QF3: can a pull request's workflow dispatch the trusted workflows, or read or write their artifacts? |
    | 7 | FW-0a | QF3: can someone with write access make a run of `flywheel-judge.yml` on the default branch that carries a verdict they chose? |
    | 8 | FW-0a | QF3: can a scheduled job re-run the required gate? |
    | 9 | FW-0a | QF3: does a review-triggered workflow run the pull request's own copy of the file? |
    | 10 | FW-0b | QF3: does the cloud binding to opted-in repositories, the default branch and the `flywheel-store` environment refuse every other run, and does the sign-in need `id-token: write`? |
    | 11 | FW-0a | QF5: how do the team's manual deploys run, and do jobs that name an `environment:` already create deployment records? |
    | 12 | FW-0a | QF7: who can download a private repository's artifacts, and does looking up artifacts by name return each one's run ID and branch? |
    | 13 | FW-0b | QF11: in a scratch bucket, does a locked retention policy with versioning stop an administrator deleting or replacing an object, and does expiry behave as Part D states? |
    | 14 | FW-0a | Does reading the commits between two refs page past 250 commits? |
    | 15 | FW-0a | Do both real command-line providers work when started in an empty directory? |
    | 16 | FW-0a | Does a GitHub environment's self-review prevention stop the requester approving an early reveal? |

#### FW-1: guard the model lane (F1)

##### 2. `internal/laneb/gather.go`, `internal/laneb/assemble_test.go`, `internal/diff/diff.go` and its test (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `internal/diff` gains an exported `ShowFile(ctx, root, rev, path string,
    limit int64) ([]byte, error)` that keeps the 1 MiB bound and refuses paths outside the
    repository. `Gather` reads each `guidance:` file through it at the base commit (`HEAD` for
    staged runs) instead of from the working tree. If the base commit is not available, guidance is
    not read and a warning says so. If the change touches a guidance path, the summary says the base
    version was used. If the change touches `.review/config.yaml`, no guidance and no prompt
    overrides are read for that run, and the summary says so. Tests in `assemble_test.go`: a change
    that edits a guidance file, one that edits the guidance list, one that edits `promptDir`, a
    staged run, and a missing base.

##### 3. Removed

*   **Type / Scope**: —
*   **Proposed Changes**: `Gather` already takes `base` (`internal/laneb/gather.go:27`), and
    `internal/builtin/laneb.go:48` already passes `req.Base`; no change is needed there.

##### 4. `internal/model/clisub.go` and `clisub_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: Makes the tool's path absolute, then starts the command-line provider in a
    new temporary directory created with mode 0700 and removed on every exit path. Test: the started
    command's directory is empty and is not the repository. FW-0 row 15 runs both real tools.

##### 5. `docs/providers.md` and `CHANGELOG.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: Say that guidance is read at the base commit, that a change to
    `.review/config.yaml` turns guidance off for that run, and that command-line providers start in
    an empty directory.

#### FW-2: fix and extend measurement (F2)

##### 6. `internal/revert/revert.go` and `revert_test.go` (Create)

*   **Type / Scope**: Go library, pure.
*   **Proposed Changes**: `revert.Match(earlier, later []ghclient.ChangedFile) Result`, with
    `Result` one of `Reverted`, `Partial` or `Unknown`. A file is reverted when the later patch's
    added lines are the earlier patch's removed lines and the reverse, ignoring whitespace-only
    lines, following renames at both ends; patches against different bases compare by line content,
    not position. A missing patch gives `Unknown`. The title and body rules in `findReverts`
    (`cmd/reviewer/outcomes.go:480`) stay as hints that choose which earlier pull request to
    compare. `risk/history`'s subject check calls the same detector when patches are available.
    Tests, each with its expected result: an exact revert (`Reverted`), a half revert (`Partial`), a
    title with no matching content (`Unknown`), a revert of a revert (`Reverted`), a missing patch
    (`Unknown`).

##### 7. `internal/policy/policy.go`, `internal/policy/predicates.go` and their tests (Create)

*   **Type / Scope**: Go library, pure; imported by `reviewer outcomes`, the scan job and
    `merge-gate`, so the rule stages have one implementation. It pulls the risk-gated-merge design's
    PR-62 evaluator forward.
*   **Proposed Changes**: `Stage1(Input) (bool, Reason)` and `Stage2(Input) (bool, Reason)`, with a
    closed `Reason` list covering the author and pusher checks, drafts, forks, the kill switch,
    never-qualify paths, size, people's reviews, open incidents, pauses and caps. `neverAllowlist`
    moves here from `cmd/reviewer/owners.go`, so there is one never-qualify list. No I/O. Tests: a
    table of cases per reason code.

##### 8. `cmd/reviewer/outcomes.go`, `outcomes_test.go` and `flags.go` (Modify)

*   **Type / Scope**: Go command.
*   **Proposed Changes**: New columns, in order after the existing ones: `author_type` (User or
    Bot), `head_sha`, `merge_sha`, `ci_at_merge` (success, failure or none), `stage1`, `stage2`
    (pass or a reason code from `internal/policy`, at the revision first reviewed),
    `risk_labels_tool` (from the hidden list in a comment by the tool's own login, using
    `findRiskComment`'s rule; none when the login is unknown), and `reviewer_agent_trailers`
    (whether the reviewing account's own pull requests carry agent `Co-authored-by` trailers). Flags
    `--owners-snapshot FILE` and `--agents FILE`, and `--by-bot` for the onboarding report.
    `reverted` uses `internal/revert`. A per-label table of `reverted`, `hotfixed` and
    `modified-later` beside the existing `## Risk labels` table; its denominator is the merged pull
    requests carrying the label.

##### 9. `cmd/reviewer/riskcmd.go`, `riskcmd_test.go`, `internal/risk/signals.go`, its tests, `internal/reporters/risk.go`, its test and `testdata/golden/risk.md` (Modify)

*   **Type / Scope**: Go command and library.
*   **Proposed Changes**: Only the window's start changes: `since` is computed from the merge base's
    commit time, not `now` (lines 102 and 319), through a new commit-time read added to the risk
    job's reader interface and its fake. A capped history read sets `Input.HistoryIncomplete`
    (`HistoryUnavailable` stays for a failed read); incomplete keeps `risk/history` if any file read
    has a revert, adds a warning, and writes the marker `<!-- rv:risk-incomplete history -->` on its
    own line above `<!-- rv:risk-labels ... -->`. The marker is read by `reviewer outcomes` and the
    scan; the gate does not read the risk record. Tests: given a pull request merged more than 180
    days ago whose file had a revert within 180 days of its merge base, a backfill sets
    `risk/history`; given more than 20 changed files, the record carries the marker.

##### 10. `internal/ghclient/client.go` and `client_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `ListCheckRuns(ctx, repo, sha) ([]CheckRun, error)` and
    `GetCombinedStatus(ctx, repo, sha) (CombinedStatus, error)`, read-only, added to `outcomes`'
    reader interface and its fake. The conclusion at a commit is failure if any check run or status
    failed, success if all succeeded, otherwise none.

##### 11. `README.md` and `CHANGELOG.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: The new columns and flags, and the anchored history window.

#### FW-3: the target sheet (F3)

##### 12. `docs/designs/trials/data-flywheel-target-sheet.md` (Create)

*   **Type / Scope**: Trials record, no names.
*   **Proposed Changes**: From FW-2's report on one team repository: for each candidate class, the
    share of pull requests it admits, its target, its certifying label, the holdout share, the cases
    needed (the bound in "How a class is certified"), weekly yield and weeks needed, and its stop
    rule; the numeric defaults (k, hold length, caps per class and per bot account, bot record
    lookback and limits, class size limits, the judge's size limits, the judge's weekly cost ceiling
    and per-run timeout, the sampled share, the canary rate and canary sample size per week, the
    judge's minimum agreement with the first decisive human review, and the guessability limit).
    For each number the gate or judge enforces, it cites the file that carries it.

#### FW-4: the release listing and the deploy record (F4)

##### 13. `internal/ghclient/client.go` and `client_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `ListCommitsBetween(ctx, repo, base, head)`, paged as FW-0 row 14 found;
    `ListDeployments(ctx, repo, env)` and `ListDeploymentStatuses(ctx, repo, id)`.

##### 14. `cmd/reviewer/release.go`, `release_test.go`, `flags.go` and `main.go` (Create the first two; Modify the others)

*   **Type / Scope**: Go command, read-only.
*   **Proposed Changes**: `reviewer release --from REF --to REF` and `reviewer release --deployment
    ID`, with `--format markdown|csv`, as Part C describes. It exits 0 with a warning when it reads
    only part of the range, like the other read-only commands.

##### 15. `deploy-record/action.yml` (Create)

*   **Type / Scope**: Composite GitHub Action, called from the team's deploy workflows.
*   **Proposed Changes**: Creates a GitHub deployment for an environment and commit and sets its
    status at the start and end of the deploy, or only sets statuses if FW-0 row 11 shows jobs that
    name an `environment:` already create the deployment. Needs `deployments: write` in the calling
    job. Works the same for both kinds of deploy.

##### 16. `examples/incident.yml`, `docs/release-record.md` and `testdata/golden/release.md` (Create); `README.md` and `CHANGELOG.md` (Modify)

*   **Type / Scope**: Issue form, documentation and golden output.
*   **Proposed Changes**: An issue form with a fixed `incident` label and fields for environment,
    deployment, release or commit, and start time; a guide to the listing, the deploy step and the
    form; a golden output.

#### FW-5: move shared code out of the workspace, no behaviour change (F6)

##### 17. `internal/workspace/source` to `internal/source`; `internal/workspace/gateway` to `internal/gateway`; `internal/workspace/scan` to `internal/secretscan`; `internal/workspace/obs` to `internal/obs` (Move)

*   **Type / Scope**: Pure moves, as PR-57a moved the SCIP decoder.
*   **Proposed Changes**: Import paths only. The importers updated: `cmd/workspace/serve.go`;
    `internal/workspace/api` (`api_test.go`, `assistant.go`, `assistant_test.go`, `auth.go`,
    `middleware.go`, `nav.go`, `pulls.go`, `router.go`, `source.go`, `source_test.go`);
    `internal/workspace/assistant` (`assistant.go`, `assistant_test.go`, `tools.go`);
    `internal/workspace/navigation` (`fetch.go`, `fetch_test.go`, `load.go`, `navigation_test.go`,
    `query.go`); and the moved packages' own files. The scanner takes the name `secretscan` so it is
    not confused with the scan job.

##### 18. `internal/codetools/tools.go` and its test (Create); `internal/workspace/assistant/tools.go`, `assistant.go`, `assistant_test.go` and `internal/ghclient/client.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `read_file` and `search_text` over `*source.Commit`, and
    `read_description` over `codetools.PullText{Number int; Title, Description string}`, built by
    `codetools.New(commit *source.Commit, pull *PullText) []gateway.Tool`; the helpers they share
    (`SplitLines`, `Arguments`) are exported from `codetools`. The assistant keeps
    `find_definition`, `find_references` and `list_changed_files` (which reads `Subject.Pull`),
    imports the other three, and keeps its tool order. The judge's own tools live in
    `internal/judge/tools.go` (item 28). `ghclient.ChangedFile` gains `Additions int`.

##### 19. `internal/workspace/rules_test.go` (Modify)

*   **Type / Scope**: Go test.
*   **Proposed Changes**: `in()` matches by package directory rather than by a path prefix under
    `internal/workspace`; `serviceDirs` adds `internal/source`, `internal/gateway`,
    `internal/secretscan`, `internal/obs` and `internal/codetools`; the scanner rule reads "only
    `internal/gateway` may import `internal/secretscan`"; the provider rule reads "only
    `internal/gateway` may call `model.NewConverser`".

##### 20. `docs/architecture.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: The new package layout.

#### FW-6: the recorder and the store (F0, F5)

##### 21. `deploy/store/main.tf`, `variables.tf`, `outputs.tf`, `versions.tf`, `.terraform.lock.hcl` and `README.md` (Create)

*   **Type / Scope**: Terraform root, separate from `deploy/gcp`.
*   **Proposed Changes**: Two buckets with uniform access and `prevent_destroy`: the decision bucket
    with a locked retention policy, the learning bucket with versioning and a lifecycle rule per
    kind of record. Two service accounts, `flywheel-writer` (create only) and `flywheel-reader` (get
    and list), usable through a workload identity provider whose attribute condition admits the
    opted-in repositories, `refs/heads/<default branch>` and the `flywheel-store` environment.
    Maintainers get read access, and delete on the learning bucket for erasure. The README gives the
    apply steps and FW-0b's checks.

##### 22. `docs/store-schema.md` (Create)

*   **Type / Scope**: Reference document, written before the first row.
*   **Proposed Changes**: Each kind of record (head inputs and rankings, stage results, judge runs
    and tool logs, holdout draws, rejections, seals and reveals, CI results, deployments, incidents,
    pauses, label events, exposures, watermarks): its bucket, key, writer, fields and retention.
    The required fields on every row (Part D, Record rules); `shadow` as an enum with no zero value;
    an account's type, never a person's login. Patch identity, version 1: SHA-256 over, for each
    file sorted by path, `path NUL previous-path NUL status NUL patch NUL`, void when any patch is
    missing or truncated or the list reaches `ghclient.MaxCompareFiles`. Object key:
    `<repository id>/<kind>/<date>/<run id>-<attempt>-<job>.jsonl`. The holdout draw and the seal
    as Part D states them. Label finality.

##### 23. `internal/ledger/ledger.go`, `internal/patchid/patchid.go`, `internal/permit/permit.go`, `internal/ledger/seal.go` and their tests (Create)

*   **Type / Scope**: Go libraries; `ledger` writes files to a given directory, the others are pure.
*   **Proposed Changes**: Record types matching the schema; a writer that refuses a row missing a
    required field, `shadow` included; the patch identity in its own package, and the holdout and
    permit artifact formats and decoders in `permit`, so the gate can import them (FW-9 adds both to
    its import allowlist, FW-8 adds `permit` for the holdout artifact); sealing (SHA-256, 32-byte
    nonce, canonical JSON with sorted keys and no whitespace). `reviewer` writes files only; the
    workflow uploads them with the cloud tool, so the binary has no cloud client (ADR-0046).

##### 24. `cmd/reviewer/scan.go`, `trip.go`, `reveal.go` and their tests (Create); `flags.go` and `main.go` (Modify)

*   **Type / Scope**: Go commands. `main.go` gains `errRecord`, which exits 3: these commands return
    it on any failure, because they write records, not reviews; usage errors exit 2 as today.
*   **Proposed Changes**: `reviewer scan --store DIR --out DIR`: as Part D's scan, including
    candidates, the sample, the quiet period, spend against the ceiling, holdout draws once per pull
    request and patch identity, `holdout-<number>` artifacts, and judge dispatches for candidates,
    the sample and canaries. `reviewer trip --store DIR --out DIR`: CI results, deployments and
    incidents copied from the watermark, reverts detected with `internal/revert`, pause issues
    opened, the falling-behind issue, and the daily check of the decision bucket's lock and
    listing. `reviewer reveal --store DIR [--pr N --early]`: posts the sealed record at merge or
    close, or early after an approved dispatch, and writes an exposure row for an early reveal.
    Tests: draw once (same pull request with a new head; a new pull request with the same patch); a
    reland of a rejected patch; an unreadable store gives no dispatch and exit 3.

##### 25. `internal/ghclient/write.go`, `client.go` and `client_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: Two new writer interfaces: `Dispatcher` (dispatch a workflow), for the
    scan job only, and `IssueOpener` (open an issue), for the trip and record jobs only; listing
    issues by label. No merge, approve, close or push method, as in the risk-gated-merge design.

##### 26. `internal/installer/templates/flywheel-scan.yml.tmpl`, `flywheel-trip.yml.tmpl` and `flywheel-reveal.yml.tmpl` (Create); `internal/installer/plan.go`, `write.go`, `plan_test.go` and `workflow_test.go` (Modify); `testdata/golden/flywheel-scan.yml`, `flywheel-trip.yml` and `flywheel-reveal.yml` (Create)

*   **Type / Scope**: Installer templates and golden files.
*   **Proposed Changes**: Each workflow with the triggers, permissions, environment, identity step
    (pinned by commit SHA), `mode: install` step, download and upload steps Part D lists. `reviewer
    init` writes each to `.github/workflows/` commented out, as it does the risk job;
    `plan_test.go`'s file counts change, and the test asserts that every line of a template written
    commented out starts with `#`.

##### 27. `docs/adr/0046-recorder-and-store.md` and `docs/adr/0047-sealed-record-at-merge.md` (Create); `docs/adr/0016-github-comments-as-the-store.md`, `0024-measure-acceptance-per-rule.md`, `0039-advisory-risk-record.md`, `docs/adr/README.md`, `CHANGELOG.md` and `README.md` (Modify)

*   **Type / Scope**: Architecture decision records and documentation.
*   **Proposed Changes**: ADR-0046 and ADR-0047 as "Changes to recorded decisions" states them;
    ADR-0016, ADR-0024 and ADR-0039 gain "superseded in part by" status lines, and the new ADRs link
    back, as `tools/checkadrs` requires.

##### 45. `action.yml` (Modify)

*   **Type / Scope**: Composite GitHub Action.
*   **Proposed Changes**: A new `mode: install` that installs `reviewer` and, when asked, a pinned
    gitleaks for the gateway's scan, skips the base-reference check, and runs nothing.

##### 46. `internal/ranking/dayone.go` and its test (Create)

*   **Type / Scope**: Go library, pure.
*   **Proposed Changes**: The day-one ranking: a fixed table of points for risk labels, files and
    lines changed, and owner groups crossed, giving one number per head, stored with the head's
    inputs. Test: the table's values and a worked example.

#### FW-7: the judge in shadow (F0, F6)

##### 28. `internal/judge/judge.go`, `tools.go`, `verdict.go`, `policy.go`, `canary.go` and their tests (Create)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: The agent loop: through `internal/gateway`, the judge's instructions and
    category table as the system turn, the pull request's number as data, and the tools in "The
    judge's tools" (Part E), until `submit_verdict` is called or a turn, token or time limit is
    reached (which is a failed run). `tools.go` holds `list_diff_files`, `read_diff`,
    `read_base_file` and `submit_verdict`, and the judge's `File` function for `diff:` and `base:`
    segments. The verdict schema and coverage check as Part E states them. The policy loader reads
    `.review/judge/` at the base commit, falling back to compiled defaults. Tests: schema refusals;
    a pass with a reason other than `clean` fails; a hunk never read fails coverage; a verdict
    missing a file fails coverage; a withheld file gives "needs a person"; a run with no
    `submit_verdict`, or two, fails; a `read_base_file` call beyond the limit is refused; a fake
    provider that asks for a tool outside the list is refused.

##### 29. `internal/judge/defaults/instructions.md`, `categories.yaml` and `canaries/` (Create)

*   **Type / Scope**: Embedded defaults.
*   **Proposed Changes**: The default instructions, modelled on GreenLight's policy (hard stops and
    safe kinds of change; any change the model cannot place in a category is rejected); the
    safe-category table; the canary set of known-bad changes and injection strings.

##### 30. `cmd/reviewer/judge.go` and `judge_test.go` (Create); `flags.go` and `main.go` (Modify)

*   **Type / Scope**: Go command.
*   **Proposed Changes**: `reviewer judge run --pr N --out DIR`: the judge's size limits, then k
    runs, each written as an encrypted verdict file with its tool log. `reviewer judge record
    --store DIR --in DIR`: decryption, schema and coverage checks, store rows, the `seal-<patch id>`
    artifact and, once F8 is built, `permit-<patch id>`. `reviewer judge report --store DIR`: the
    weekly shadow report. `reviewer judge keygen`: makes the record key pair, printing the public
    key for `.review/judge/record.pub` and the private key for the `flywheel-store` environment.
    `run` and `record` return `errRecord` on failure; `report` exits 0 with a warning when the store
    is incomplete.

##### 31. `internal/installer/templates/flywheel-judge.yml.tmpl` and `testdata/golden/flywheel-judge.yml` (Create)

*   **Type / Scope**: Installer template and golden file.
*   **Proposed Changes**: The judge job (read-only permissions, `flywheel-model`) and the record job
    (`actions: read`, `issues: write`, `flywheel-store`, always runs) in one workflow, dispatched by
    the scan with the pull request number only.

##### 32. `docs/adr/0048-judge.md` and `docs/judge.md` (Create); `docs/adr/README.md` and `CHANGELOG.md` (Modify)

*   **Type / Scope**: Architecture decision record and documentation.
*   **Proposed Changes**: ADR-0048 as "Changes to recorded decisions" states it; a guide to the
    judge's configuration, key pair, tools and weekly report.

#### FW-8: rule-only merges through `merge-gate` (F7)

These change the files PR-61 to PR-66 of the risk-gated-merge design create.

##### 33. `internal/policy/policy.go`, `predicates.go` and their tests (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: Class keys: `name`, `enabled`, `allowlist`, `stages` (a list of stage
    numbers), `tiers`, `target`, `failure`, `failure_policy`, `holdout_share`, `daily_cap`,
    `resumed_at`; stage 4 has its own `resumed_at`; the policy file's `version` goes to 2. Readers
    for `.review/agents.yaml` (bot login, accountable person, tier `bot` or `person`) and
    `.review/owners-snapshot.yaml` (each CODEOWNERS rule's owners expanded to logins, nested teams
    flattened, individual owners kept as they are, with `made_at` and `made_by`), each with a strict
    decoder and a `version`.

##### 34. `cmd/merge-gate/decide.go`, `artifact.go`, `human.go` and their tests (Modify `decide.go` and `human.go`; Create `artifact.go`)

*   **Type / Scope**: Go command.
*   **Proposed Changes**: Stages 1 and 2 through `internal/policy`, with the live write-permission
    checks and the snapshot's maximum age; pause issues counted since `resumed_at`; people first;
    daily caps counted from today's merges (from 00:00 UTC) in one search call; the hold for a class
    that declares it; the holdout artifact, giving the same status as ineligible; the human path
    enforcing ownership from the snapshot (an approving reviewer must own every changed path, D1).
    `artifact.go` finds an artifact by name, checks its run's workflow file, event, default branch
    and success, and reads it with `scipfetch.Unzip`. The import allowlist adds `internal/policy`
    and `internal/permit`, and `imports_test.go` changes with it. Tests: the artifact filters (a
    non-default branch, a `pull_request` event, a failed run, a wrong workflow path, a duplicate
    name, an expired artifact), and the gate truth tables the risk-gated-merge design requires.

##### 35. `internal/ghclient/stream.go` and `stream_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `ListArtifactsByName(ctx, repo, name)`, newest first, and
    `GetWorkflowRun(ctx, repo, id)`, which returns the run with a new `HeadBranch` field;
    `cmd/merge-gate/artifact.go`, its test and `internal/ghclient`'s fake are the callers.

##### 36. `cmd/reviewer/owners.go`, `owners_test.go`, `flags.go` and `main.go` (Modify); `internal/ghclient/client.go` (Modify)

*   **Type / Scope**: Go command and library.
*   **Proposed Changes**: `reviewer owners snapshot`: reads CODEOWNERS from the first of
    `codeowners.Locations` at the default branch, expands each team with `ghclient.ListTeamMembers`
    and the token of the person running it, and writes `.review/owners-snapshot.yaml` for a pull
    request.

##### 37. `internal/installer/templates/merge-gate.yml.tmpl` (Modify)

*   **Type / Scope**: Installer template (from PR-64).
*   **Proposed Changes**: Adds `actions: read` and `issues: read`, and a scheduled `merge-gate
    sweep` for open pull requests on hold, which re-runs the gate, or re-runs the last run with
    `actions: write` if FW-0 row 8 shows a scheduled job cannot re-run the required workflow.

##### 38. `docs/merge-classes.md` and `docs/adr/README.md` (Modify); `docs/adr/0045-model-on-the-merge-path.md` (Create)

*   **Type / Scope**: Documentation and architecture decision record.
*   **Proposed Changes**: The class format with declared stages; the snapshot and register formats;
    pause issues and resuming; the hold. ADR-0045 records D6's wording, the gate reading the trusted
    jobs' artifacts, and the amended import list.

#### FW-9: the judge as a veto (F8)

##### 39. `cmd/merge-gate/judge.go` and its test (Create); `docs/merge-classes.md` (Modify)

*   **Type / Scope**: Go command and documentation.
*   **Proposed Changes**: For a class that requires stage 4: find `permit-<patch id>` through
    `artifact.go` and apply Part F's stage 4 rules (newest permit, matching pull request and patch,
    newer than the latest push, current judge policy hash and model ID, no file the judge read
    changed on the base). A missing or unreadable permit means "waiting: needs a human review".
    While a stage-4 pause applies, stage 4 fails for every class that requires it. The import
    allowlist adds `internal/patchid`.

#### FW-10: the score table and refits (F9)

Only if rule classes leave coverage the team wants (D8), and after QF10 is settled.

##### 40. `internal/features/features.go` and its test (Create)

*   **Type / Scope**: Go library, pure; used by the scan job and the gate, so both compute the same
    vector.
*   **Proposed Changes**: The features the gate can read in its budget from base-branch facts and
    the change's file list, as QF10 settles them. No reach.

##### 41. `internal/scoretable/table.go`, `eval.go`, their tests, and `cmd/merge-gate/score.go` (Create)

*   **Type / Scope**: Go library and command.
*   **Proposed Changes**: Loads `.review/score-table.json` in the schema QF10 settles and sums it. A
    property test checks that raising any author-shaped feature never lowers the score.

##### 42. `tools/refit/fit.py`, `requirements.txt` and `README.md` (Create)

*   **Type / Scope**: Offline tool, run by a maintainer, outside the binary.
*   **Proposed Changes**: Fits a model with one lookup table per feature (InterpretML's Explainable
    Boosting Machine, pinned), with no interactions involving author-shaped features and their
    tables made one-way after fitting, and writes the table file. Its inputs, outputs and versions
    are settled with QF10.

##### 43. `cmd/reviewer/refit.go`, `refit_test.go`, `flags.go` and `main.go` (Create the first two; Modify the others)

*   **Type / Scope**: Go command.
*   **Proposed Changes**: `reviewer refit report --table FILE --store DIR`: from a downloaded copy
    of the store, the per-feature before-and-after tables, results on a test window beside the
    current table's and the day-one ranking's, and the replay over stored inputs listing the pull
    requests that would newly qualify and no longer qualify with their outcomes so far. A maintainer
    runs `fit.py`, then this command, and opens the pull request with the report as its body.

##### 44. `docs/adr/0049-score-table.md` (Create); `docs/merge-classes.md` and `docs/adr/README.md` (Modify)

*   **Type / Scope**: Architecture decision record and documentation.
*   **Proposed Changes**: ADR-0049 as "Changes to recorded decisions" states it; the score table's
    format in `docs/merge-classes.md`.

### Verification Plan

*   **Compilation/Build**: `make build`.
*   **Unit tests**: `make test`, including the table tests in `internal/policy`, the schema,
    coverage and tool tests in `internal/judge`, the patch-identity and sealing tests, the revert
    detector's cases, the draw-once and sticky-rejection cases in `cmd/reviewer`, the artifact
    filter cases and truth tables in `cmd/merge-gate`, and the score table's one-way property test.
*   **Static analysis and linting**: `make check`, whose targets are `build plugin vet fmt-check
    test staticcheck license-check adrs licenses`. New Go files carry SPDX headers, which
    `license-check` checks; `tools/refit/requirements.txt`'s licences are recorded in
    `THIRD_PARTY_LICENSES.md`.
*   **Terraform**: `terraform fmt -check` and `terraform validate` for `deploy/store`.
*   **Golden files**: `testdata/golden/release.md`, `testdata/golden/risk.md` and
    `testdata/golden/flywheel-*.yml`, compared by `make test` and updated with `go test ./...
    -update`.
*   **Refit tool**: one `fit.py` run on a fixture (FW-10).
*   **Sandbox**: FW-0's rows, recorded before FW-6's workflows and FW-8 merge; one `deploy-record`
    run.
*   **Goal checks**: F0's completeness report on a team repository; F3's sheet committed; F4's
    listing of a past release; F5's import test that the gate imports no store client, and the
    falling-behind issue in the sandbox.
*   **Shadow measures before any authority**: the weekly judge report shows agreement at or above
    the target sheet's minimum, weekly cost at or below its ceiling, and every canary caught, before
    FW-9; each class reaches its case count with the bound below its target and no severe failure,
    before its certifying policy change merges.

--------------------------------------------------------------------------------

<!-- Provenance: Indicates initial structural drafting via EGM. -->

*Drafted with EGM (the Elephant and Goldfish Model)*
