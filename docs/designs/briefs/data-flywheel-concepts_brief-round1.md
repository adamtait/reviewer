<!-- SPDX-License-Identifier: MIT -->
# Data flywheel for risk and confidence

* **Author:** adamtait
* **Date:** 2026-11-28
* **Status:** Brainstorm brief, round 1. Not a design.

## Overview

**The concept.** `reviewer` would keep a record of what it predicts about each pull request, how
people review that pull request, and what happens after it merges and deploys. Each organisation
would keep the record in a store in its own cloud project, filled by a scheduled job that only reads
from GitHub. From the store, two numbers would be fitted for each pull request: a risk number (how
likely the merge is to go badly if nobody reviews it) and a confidence number (how far that estimate
can be trusted for this pull request). A starting model fitted to public data would be adjusted to
each repository's own history. The numbers would first run in shadow and decide nothing. Later they
could let a pull request merge without review, but only as a merge class inside the `merge-gate`
design, and only after a test on held-out pull requests shows a miss rate the team accepts. A small
record of deploys and what happened after them (part 8) would supply the strongest labels and help
people release and roll back.

**Who it is for.** Teams whose pull requests are mostly written by coding agents and who spend
review time on changes that rarely go wrong. The first user is this team: about 10 engineers, dozens
of pull requests a week, more than 90% written by agents, across many repositories whose volume
ranges from a few pull requests in a burst to about 100 a week.

**What it is meant to achieve.** Merge low-risk pull requests without a human review, with a miss
rate that has been measured rather than assumed. Work on the day it is installed and get better as
data builds up, with some sharing across repositories and some fitting to each one. Give people a
record of deploys that helps with releasing and rolling back even if no model is ever trained.

**What this brief is.** Seven reviewers, each with a different lens, read the hypothesis
([`data-flywheel-hypothesis.md`](data-flywheel-hypothesis.md)), the data inventory
([`data-flywheel-inventory.md`](data-flywheel-inventory.md)), the design it builds on
([`../risk-gated-merge.md`](../risk-gated-merge.md)), the baseline trial, 14 ADRs and the code.
Their 151 findings are in [`data-flywheel-goldfish-findings-round1.md`](data-flywheel-goldfish-findings-round1.md).
IDs such as DES-1 or IR-11 point there. This brief merges them and decides nothing.

### Reviewer status

| Lens | Short name used below | Status | Blocker | Major | Nit |
| --- | --- | --- | --- | --- | --- |
| `egm-design` | design | completed | 3 | 21 | 3 |
| `egm-codebase-details` | codebase | completed | 1 | 14 | 1 |
| `egm-zoom-out` | zoom-out | completed | 2 | 12 | 3 |
| `egm-comprehension` | comprehension | completed | 3 | 18 | 1 |
| `egm-implementation-readiness` | readiness | completed | 5 | 18 | 2 |
| `egm-structural` | structural | completed | 3 | 18 | 3 |
| `egm-inventive-catalyst` | inventive | completed | 3 | 16 | 1 |
| **All** | | **7 of 7** | **20** | **117** | **14** |

### Where the lenses agree

1. **Do not show the shadow numbers on pull requests.** (7 of 7) A number beside the risk record
   steers the reviewers whose verdicts are meant to test it, cannot be un-shown later, and reads as
   "safe", which G2 and ADR-0039 forbid. Shadow should mean recorded and hidden.
2. **There is no safe path yet from a score to a merge.** (7 of 7) The `merge-gate` design cannot
   take in a score without breaking its own rules, and scheduled refits would change what can merge
   without a reviewed pull request. All authority also waits on the design's Q4, which has not been
   asked.
3. **A pull request can write much of its own evidence.** (7 of 7) The prediction log, the risk
   comment and the `risk/` labels can all be produced or changed by the pull request or its
   workflow. A trusted job on the default branch must recompute what it can, and every row must say
   who produced it.
4. **The store must not live inside the workspace's deployment.** (7 of 7) That deployment is built
   to be destroyed and recreated, and its operators hold broad roles. The store would hold data that
   cannot be rebuilt.
5. **Build the release record first, from GitHub's own records, and keep it read-only.** (7 of 7) A
   command that lists the pull requests in a deploy is useful on its own. Rollback belongs to the
   team's own deploy workflow, not to `reviewer`. An event service should wait.
6. **The smallest useful first step needs no store and no model.** (7 of 7) The lenses differ on
   which step comes first, but each names one that stands alone.
7. **Do not keep per-person track records.** (7 of 7) Keep a role (person, agent, bot), replace
   logins with keyed hashes, and set retention.
8. **The concept changes more recorded decisions than the hypothesis lists.** (7 of 7) At least
   ADR-0008, 0009, 0016, 0018, 0024 and 0039, and two rules of the `merge-gate` design.
9. **The inventory is ranked by the wrong measure.** (7 of 7) Rank what to capture by how soon it
   disappears. Most of the prediction log can be rebuilt later. CI results, deploys, post-deploy
   events, holdout assignments and what a reviewer could see cannot.
10. **The store needs a data model before the first row is written.** (6 of 7; zoom-out argues for
    plain weekly files instead) Keys per kind of record, when each fact was known, when a label
    becomes final, and who produced each row.
11. **The target is undefined, and the team's history measures the wrong thing.** (6 of 7) Every
    team pull request is reviewed today, so past outcomes show what goes wrong after review, not
    without it. "Failure" and "miss rate" need one written definition before anything is built.
12. **At these volumes, rule-based merge classes reach a proven miss rate sooner than a learned
    model.** (6 of 7) A model is safer when it can only veto, order the review queue, or propose new
    rules for people to adopt.
13. **"Confidence" already means something else here, and the proposed number hides two different
    things.** (5 of 7) Part of it already exists as the risk record's warnings.

## Analysis

Severity below is the highest any lens gave. Code references are relative to the repository root.
Each was checked by at least one lens; the findings file lists the ones the synthesizer re-checked.
"Unverified" marks GitHub or cloud behaviour nobody checked. Claims about public papers rest on the
inventory's summaries.

### Blockers

#### B1. No safe path from a score to a merge

Raised by design (DES-1, DES-2), codebase (CB-9), comprehension (CO-3), readiness (IR-1, IR-2),
structural (ST-1), inventive (IC-2) and zoom-out (ZO-4).

The `merge-gate` design decides from two things: the files a pull request changes and a policy file
read at the base commit. A test limits its imports to `ghclient`, `diff`, `glob`, `policy` and the
standard library (`docs/designs/risk-gated-merge.md:599-601`). The design says "No model call
happens anywhere on the merge path" (`:902`). A merge class passes only if it allows every changed
file (`:655`); it is a list of paths, not a threshold. A score has to come from somewhere, and each
source breaks something:

* If the pull request's own job computes it, the pull request can forge it, because that job runs
  from the pull request's own workflow file.
* If the gate reads it from the store, the store and the collector's credential decide merges, and
  the design's Q7 (how the gate knows a record is genuine when every workflow posts as the same bot)
  is still open.
* If the gate computes it, the import list must widen, and the reach signal alone downloads an index
  of up to 128 MiB inside a 60-second budget.

Scheduled refits make it worse. They would change what can merge with no reviewed pull request,
against G9 (a pass is bound to one policy commit) and Alt-15 (a policy change is a reviewed pull
request). And every step that grants authority waits on Q4 (can an organisation owner pin a required
workflow), which has not been asked.

Four lenses propose the same way out (design, codebase, readiness, inventive; structural is close).
Fit the model offline and export it as a small table (weights or points per feature, a threshold and
a hash) into the policy file at the base commit. The gate computes features from the GitHub API and
base-branch files only, leaving reach out, and evaluates the table. G9 binds a pass to the table's
hash and the G11 decision record names it. A refit becomes a policy pull request, which never
qualifies, so a person reviews every model change. The cost: only simple, readable models fit;
features are limited to what the gate can read in its budget; refits wait for review; and an ADR
must amend `:902` and the import list. Readiness adds that if the features cannot be computed in the
gate, the score stays a queue-ordering signal and never becomes a merge class.

#### B2. Showing shadow numbers spoils the labels meant to test them

Raised by all seven (DES-8, CB-10, ZO-7, CO-1, IR-4, ST-3, IC-6).

Part 6 shows the numbers on every pull request. Part 7 needs reviewers who are not told the score.
Both cannot hold. The inventory already notes that a risk label "steers where that person looks"
(`inventory:43`); a number steers harder. Once reviewers see it, the review-based labels (L6 to L9)
describe reviewers who saw the score, during the same weeks the held-out set is being built, and
that cannot be undone. A low number also reads as "safe", which G2, ADR-0039
(`docs/adr/0039-advisory-risk-record.md:71-72`) and the record's own sentence
(`internal/reporters/risk.go:27`) forbid. Hiding the number only on sampled pull requests reveals
which ones are sampled, and a visible number lets an agent keep pushing until it drops (readiness).

The lenses give four ways to run shadow without this: record it and show nothing (zoom-out, design,
structural); show it only to operators in the job summary (codebase, readiness); show it only to a
random group and store who could see it (comprehension, structural); or show it only after the
reviewer has submitted, which turns every review into a side-by-side label at no extra cost
(inventive). Any display needs a new ADR that supersedes ADR-0039 by name.

#### B3. A pull request can write its own evidence

Raised by codebase (CB-1), design (DES-1, DES-3, DES-4, DES-5), zoom-out (ZO-8), comprehension
(CO-4, CO-6), readiness (IR-11), structural (ST-11) and inventive (IC-3, IC-5).

The review and risk jobs run on the `pull_request` event, from the pull request's own workflow file
(ADR-0018; ADR-0039:58-59). The review job runs the pull request's install command before `reviewer`
starts (`internal/installer/templates/review.yml.tmpl:41-47`). So a pull request can upload any
artifact under the expected name, including a fake prediction log or a fake shadow score. There are
three more paths:

* The risk comment is trusted by the login that posted it, and every workflow in the repository
  posts as the same bot (`cmd/reviewer/riskcmd.go:486-513`). A pull request can post a forged risk
  comment.
* `risk/` labels can be set by anyone with triage access, and `reviewer outcomes` reads whatever
  `risk/` labels are on the pull request (`cmd/reviewer/outcomes.go:307-311`).
* An author can switch off `risk/history`. History is read only for the 20 most-changed files,
  ranked by the pull request's own change counts, and hitting that cap does not hold the label
  (`riskcmd.go:296-316`). Padding 20 other files pushes a recently reverted file out of the check
  without reaching `risk/wide` at 40 files (codebase; re-checked).

CI results cannot come from the review and risk jobs at all: those jobs run alongside CI, before the
other checks finish (design, codebase).

Part 6's safeguard ("a feature the author controls may raise risk and never lower it") does not hold
in a fitted model, because leaving a signal out lowers the score, and size, findings, titles and CI
are all shaped by the author (design, comprehension). Confidence has no one-way rule at all, so if
eligibility needs high confidence, an author can raise it (inventive).

The lenses propose: the collector, on the default branch, recomputes the risk record from the merge
base by calling `risk.Compute`, which does no I/O (`internal/risk/signals.go:87-88`), and reads CI
from the GitHub API. Everything a pull request's workflow produces is tagged Author and may only
raise risk or lower confidence. Every row carries its source from a closed list guarded by a test.
The model scores only Base features; author signals act as vetoes outside the score. The history cap
must hold the label or mark the evidence as incomplete.

#### B4. The target is undefined, and history measures the wrong thing

Raised by design (DES-7, DES-9), zoom-out (ZO-1, ZO-3), comprehension (CO-2), structural (ST-17),
inventive (IC-7, IC-8) and readiness (IR-3).

Risk is defined as the chance of a bad outcome "if nobody reviews it" (`hypothesis:191-193`). A
person reviews every team pull request today (`docs/designs/risk-gated-merge.md:12-13`). Backfilled
outcomes are therefore outcomes after review. They understate unreviewed risk by exactly what review
catches, which is the unsafe direction. The pilot had no review but was not the team's repositories:
one source has the right population, the other the right question.

"Miss rate" is used for three different things: the share of unreviewed merges that go bad, the
share of bad pull requests let through (Meta's 84.6% is this kind), and the design's precision
target. Which failures count changes the base rate by ten times or more. In the pilot, 0.2% were
reverted, 17% `hotfixed` (about 12% if the pre-screen's 70% holds) and 27% `modified-later`, and
`hotfixed` ranged from 0% to 26% across the pilot repositories.

Zoom-out works the numbers. With "reverted" as failure, merging everything already meets a 1% target
and no model can show a gain at this volume. With `hotfixed`, keeping 1% while merging half the pull
requests needs the held-back half to contain 96% of failures. The best published figure the
inventory cites is 84.6%, at Meta's scale (summary only).

The lenses propose a one-page target sheet before any build, filled in from one team repository: the
population, the failure tiers with their time windows, one meaning of miss rate, what exactly is
being estimated, the cases needed (about 3 divided by the target, if none fail), and the weeks to
reach that at each volume. History can support "changed after review, or failed after merge" (L7
plus post-merge failures). The label that certifies a class should be the review verdict on a
blinded random holdout.

#### B5. The store has no data model

Raised as Blocker by structural (ST-2) and readiness (IR-5, IR-6); as Major by comprehension
(CO-8), codebase (CB-2) and design (DES-12, DES-15).

The proposed key (repository, pull request, head commit) fits predictions and CI on the head. It
does not fit outcomes (per merge commit), review activity (over time), deploys (per environment and
commit range), events (per deploy) or attribution (many pull requests to many events). Repository
names change. Nothing records when a fact became known, so per-file and per-author history would
leak future outcomes into training. Labels change after they are first seen: `clean` is provisional
for 14 days (`outcomes.go:134`), and the `hotfixed` rule has already changed twice. Once many pinned
binaries write a format, it freezes, as ADR-0016 records for the comment marker. And the rows that
cannot be backfilled will be written in whatever shape exists on day one.

The lenses propose: one table per kind of record, joined on GitHub's numeric repository ID; on every
row a schema version, the producer and its version, the run ID, when it was observed, the time it is
valid as of, and its source tier; labels stored as append-only events with a "replaces" link and a
final flag; a "labels as of time T" view; attribution as its own table; and a run ID on every batch
with a reviewed list of bad runs that training skips.

#### B6. Nothing yet rests on team data

Raised by zoom-out (ZO-2, ZO-4), readiness (IR-2, IR-24) and structural (ST-7).

PR-60 has not run on a team repository and its 30-item audit is not done. `reviewer risk` has never
run over a team repository's history. The workspace has not been used by a team. The concept reopens
Alt-1, Alt-2, ADR-0016 and ADR-0024, which were decided one to two days earlier, and the reasons for
them ("no labelled history", "a miss rate cannot be shown at this volume") still hold. What changed
is the goal, not the evidence. The one new fact, shorter CI retention (unverified), argues for
copying CI results, not for a model.

The lenses propose that step zero is finishing PR-60 on one team repository with its audit, and
asking Q4. Each reversal of a recorded decision should name the new fact behind it.

### Major risks, by theme

#### Labels

* **Labels the authoring agents shape.** (inventive IC-4, readiness IR-15, codebase CB-5, design
  DES-12, comprehension CO-18) `hotfixed` turns on fix words in the next pull request's title or
  branch (`outcomes.go:806-822`), and agents write those. The first build after a merge (L3) runs
  the merged commit's own tests, so an unreviewed merge shapes its own L3. A review counts as human
  unless the account type is `Bot` (`outcomes.go:388`), so an agent using a person's token approves
  as a human. `reviewer metrics` counts threads the tool resolved itself as accepted
  (`cmd/reviewer/metrics.go:179-188`), and any workflow can add marker comments it counts. An LLM
  judge for L4 reads author text and can be steered by it. Fixes: store the source of every label;
  take L4 from blame and use fix words only to choose which items to audit; take L3 only from tests
  the pull request did not change; read `resolvedBy` and count L8 only when a person other than the
  author resolved the thread; let the judge see diffs only.
* **Two definitions of "revert".** (design DES-5, codebase CB-6) The feature counts only subjects
  starting `Revert "` (`riskcmd.go:327`); the outcome also counts `Revert #N`
  (`outcomes.go:468-470`). Use one shared detector.
* **Fewer labels as autonomy grows.** (inventive IC-7, zoom-out ZO-17, comprehension CO-22) Once pull
  requests merge unreviewed, their review labels disappear. Part 7's random holdout is the answer,
  but it needs an assignment log (which pull request was held out, with what probability) written at
  decision time, and the inventory does not list one. On a blinded holdout pull request the ordinary
  review is the label, which meets ADR-0024's objection to asking reviewers for feedback. The holdout
  is a permanent review cost.
* **Triage order creates its own labels.** (comprehension CO-16) If the incident view orders pull
  requests by risk and people stop at the first plausible one, the labels confirm the model. Record
  the order shown, use merge order for a random share of incidents, and allow "unattributed", "not
  code" and "several" as answers.
* **No surface for human labels.** (comprehension CO-12, inventive IC-7) Who labels, where, at what
  cost, and from a sample the pull request cannot predict, are all open.
* **Drift.** (inventive IC-15, design DES-11, readiness IR-3) The error bound assumes new pull
  requests resemble the tested ones. Agent upgrades, prompt changes and this tool's releases break
  that, and a burst from one agent session is not a set of independent cases. Scope each pass to
  agent and tool versions, re-test on a schedule, and turn a class off automatically when its bound
  crosses the target.

#### Features and who controls them

* **One-way rules need a stated mechanism.** (design DES-3, comprehension CO-4, structural ST-11,
  inventive IC-5) A table that marks each feature as excluded, veto only, constrained to only raise
  risk, or free; and a test that moving an author feature in the "good" direction never lowers the
  score. Confidence needs the mirror rule: author inputs may only lower it.
* **Splitting a change to pass the rules.** (inventive IC-16; design DES-3) `risk/wide` fires above
  40 files or at 3 owner groups (`internal/risk/signals.go:15-23`). A risky change split into small
  pull requests passes both. Options: a budget of unreviewed merges per agent and per path; features
  computed over all unreviewed change on a path since the last human review.
* **Backfilled features differ from live ones.** (readiness IR-7, codebase CB-2, design DES-4,
  structural ST-15) `risk/history` measures its 180 days back from the moment the job runs
  (`riskcmd.go:102`, `:319`), so in a backfill it can never fire for pull requests older than 180
  days (re-checked). Reach is mostly missing for old merge bases because index artifacts expire. A
  backfill labels all history with today's default patterns. A model would learn that "no reach"
  means "old". Fixes: make the history start time an input; mark backfilled rows; report backfill
  and live results separately; compute features in one pure package shared by every path.
* **"Confidence".** (design DES-13, zoom-out ZO-6, comprehension CO-5, structural ST-8 and ST-9,
  inventive IC-20) In this repository, confidence already means where a finding is posted (ADR-0017,
  ADR-0022). The proposed number bundles two things: whether the expected evidence was present
  (already tracked as the risk record's warnings and held labels, `signals.go:116-147`,
  `riskcmd.go:163-172`) and whether similar pull requests have been seen (a second model). The rule
  that combines risk and confidence into one decision is never written. Options: a yes/no "every
  input was computed" check (zoom-out); a checklist of named preconditions (comprehension); one
  cautious number, the upper bound on risk given the evidence, with missing evidence meaning not
  eligible (design). In every option the decision rule lives in the policy file.

#### The store and the collector

* **Where it lives.** (all seven: DES-14, CB-7, ZO-12, CO-8, IR-13, ST-4, IC-10) The workspace's
  Terraform turns deletion protection off because the service "holds nothing that is not read again
  from GitHub" (`deploy/gcp/main.tf:150-152`), and `deploy.sh --destroy` removes everything it
  manages. Its deployers hold Owner or Storage Admin (`deploy/gcp/README.md:35-38`). The service
  accepts traffic from anyone, with the invoker check off. ADR-0029 is still Proposed, on a trial
  that can stop it. The service account being unable to read the store is true but narrow; people
  with project roles probably can (unverified). The lenses split on how far to separate it:
  structural and comprehension accept the same project with its own Terraform root, state and
  deletion protection; design, codebase, readiness and inventive prefer a separate project; zoom-out
  asks for a home whose lifetime does not depend on the workspace trial.
* **Cache or ledger.** (structural ST-5, inventive IC-12, comprehension CO-8, zoom-out ZO-12) Rows
  that can be rebuilt from GitHub are a cache, which ADR-0016's revisit clause allows. Rows that
  exist nowhere else (CI copies past retention, deploy and event records, human labels, holdout
  assignments, shadow decisions) are a new source of truth, which supersedes ADR-0016 and ADR-0024.
  Only that ledger needs protection, backup and a strict schema. Recomputing the cache doubles as a
  check that nobody has tampered with it.
* **Who can write.** (readiness IR-12, design DES-15, inventive IC-11, comprehension CO-7) No
  workload identity setup exists. A pull request can add `id-token: write` to its own workflow
  (unverified). The credential exchange must be pinned to the repository ID, the default-branch ref,
  the collector's workflow file, and scheduled or manual runs (claim names unverified), with one
  write identity per repository on its own prefix, create-only, and a separate read identity for
  training. A sandbox test should show that a pull request cannot write.
* **One collector per repository, or one per organisation.** (structural ST-14, comprehension CO-7,
  readiness IR-17) `GITHUB_TOKEN` reaches only its own repository, and an organisation-wide read
  credential is what ADR-0030 rejected. The lenses lean to per-repository collection, with pooling
  only inside the store.
* **Failing quietly.** (readiness IR-14, design DES-18, codebase CB-15) The house rule is exit 0 on
  failure (ADR-0009); `outcomes` stops at its first error with no resume; rate limits count as
  errors; scheduled workflows may be paused in quiet repositories (unverified). Data that expires
  would be lost with no signal. The collector needs its own exit rule (fail loudly), a resumable
  cursor, retry with backoff, and an alert when the newest row is too old.
* **GitHub API budget.** (design DES-19, readiness IR-16, codebase CB-14) A one-year backfill at 100
  pull requests a week is roughly 80,000 calls against about 1,000 an hour (unverified), so it must
  run in resumable batches. Score features computed in the gate would add up to about 90,000 calls a
  week from re-evaluating open pull requests after each merge. About a dozen new GitHub reads are
  needed (checks, releases, deployments, commits between refs, `resolvedBy`, `merged_by` and others).
* **Compatibility with pinned binaries.** (readiness IR-9 and IR-10, design DES-6) Older binaries
  parse comment markers and the risk comment's last line; a new `risk/` label fails the G2 test; a
  new key in `.review/config.yaml` makes older binaries reject the whole file
  (`internal/config/load.go:70-73`). Keep new data out of comments, labels and that config file.
* **A cloud client in the binary.** (codebase CB-8, readiness IR-13) `go.mod` has one dependency,
  ADR-0028 requires an inventory of the module graph, and a test fails on any URL in the code
  (ADR-0004). The binary should write JSONL files and the workflow should upload them.
* **Personal data.** (all seven: DES-16, CB-13, ZO-8, CO-9, IR-8, ST-13, IC-17) A per-person track
  record (F3) is a defect rate per engineer. Approvals, thread resolutions, `Co-authored-by` emails
  and workspace logs carry identities. The workspace's redactor removes credentials only, and no
  retention is set. In a team of ten, pseudonyms re-identify people. The lenses agree on features
  per agent, not per person; logins as keyed hashes with the key held elsewhere; no emails;
  retention per table; and a named data owner. Append-only storage conflicts with erasure unless the
  key mapping can be deleted.
* **Installs elsewhere.** (design DES-17, zoom-out ZO-12, comprehension CO-19) An organisation with
  no cloud project gets nothing from a design that depends on the store, and A1 means no learning
  across organisations. Keep the store optional, as a versioned file format with several backends,
  and write install journeys for the first repository and the tenth.

#### The release record (part 8)

* **It is a separate product.** (structural ST-6; zoom-out ZO-11) It has its own users and is useful
  with no model. Bundled with the flywheel, an open decision in one blocks the other. The lenses
  suggest writing it as its own concept that publishes an event shape the flywheel reads.
* **The smallest version people would use.** (design DES-23, readiness IR-23, comprehension CO-21,
  codebase CB-12, zoom-out ZO-11, structural ST-6, inventive IC-19) A read-only command that lists
  the merged pull requests between two refs, or in one deployment, with their risk records, how each
  merged, and outcomes so far. One output serves release notes, a check before deploying, and
  incident triage. It reuses `PullRequestsForCommit`, the revert and fix detectors, and blame. It
  needs a new "commits between two refs" read, because `Compare` returns only the merge base and
  `CompareFiles` stops at 300 files.
* **"Deploy" is not defined.** (comprehension CO-14, codebase CB-12, readiness IR-21) A release says
  which commits it holds, not when, where or whether it deployed. Deploy runs expire like CI
  (unverified), which contradicts A4. "Tracks `main`" could mean every merge deploys, or periodic
  releases. Redeploying an older release leaves the bad commit on `main`, so the next deploy ships it
  again. The lenses want the deploy trigger and cadence asked per environment, and a deploy defined
  as environment, commit, start, finish, status, actor and run.
* **Rollback.** (readiness IR-22, design DES-26, zoom-out ZO-11, structural ST-6, codebase CB-11) A
  `reviewer` command that redeploys would break "Nothing here can merge, approve, close, or push"
  (`internal/ghclient/write.go:13-28`; ADR-0018:32-33), and the exit-0 rule is the wrong one for a
  rollback. Version 0 prints the last good deployment (succeeded, with no incident linked within N
  hours) and the exact command to rerun the team's own deploy workflow at that ref, and a person
  runs it. Alternatively, the team's workflow gains a "redeploy this tag" input and records the
  deployment itself. Either way, flag `risk/data` pull requests in the range first, because
  migrations make rollback unsafe.
* **How other systems post.** (comprehension CO-15, inventive IC-14, readiness IR-20, design DES-24,
  codebase CB-11) A service reverses ADR-0008 and Alt-8, and forged events would become forged
  labels in the strongest tier. The workspace has no way for a machine to sign in
  (`internal/workspace/api/middleware.go:71-92`). The lenses prefer GitHub as the place events are
  written: deployments and deployment statuses from the deploy job; incidents as issues with a fixed
  label and a hidden marker naming the deploy or commit; outside systems create such issues or
  statuses, or send a dispatch event to a workflow on `main` that checks and records it (all
  unverified). They suggest one event shape: type, reference (deploy, commit or release), time,
  source, an idempotency key, a link and text. A service only if senders cannot hold a GitHub token,
  incidents span repositories, or volume exceeds what issues can carry.
* **Attribution.** (readiness IR-21, design DES-25, inventive IC-13, zoom-out ZO-11, comprehension
  CO-16) A deploy's range runs from the previous successful deploy to the same environment, not from
  the previous release; a rollback gives a backwards range and a redeploy an empty one. Key deploys
  by commit and environment, never by tag. Record an event against the set of pull requests that
  could have caused it, as a weak label. Promote it to one pull request only on a revert or fix link
  or a person's judgement, and keep the source. The strongest lever is operational: deploy
  unreviewed merges alone, so attribution needs no judgement. At 100 pull requests a week that is
  about 20 deploys a day.

#### First-install behaviour and volume

* **The starting model from public data earns little.** (zoom-out ZO-5, comprehension CO-10,
  structural ST-21, inventive IC-9) It cannot be given authority, because that needs a test on local
  data. The public sources do not match, per the inventory's summaries: ApacheJIT is human-written
  Java with fix-traced labels that are about half wrong, AIDev has no outcome after merge, and defect
  models do not carry over well between projects. Licences are unchecked, this repository is meant to
  become public (ADR-0010), and AIDev stops in August 2025. Day one can instead be "rules only": the
  risk record plus the docs-only class, which needs no data.
* **How many cases are needed.** (design DES-10, zoom-out ZO-13, comprehension CO-11, readiness
  IR-3, structural ST-16, inventive IC-1 and IC-9) To show a miss rate below a target when no
  failures are seen takes about 3 divided by the target in accepted cases: about 300 for 1%, 150 for
  2%, 60 for 5%. Assuming no failures and before about 2 weeks of label lag:

  | Volume | Share accepted | Weeks to 300 cases (1%) | Weeks to 60 cases (5%) |
  | --- | --- | --- | --- |
  | 100 a week | 50% | about 6 | about 1.2 |
  | 100 a week | 30% | about 10 | about 2 |
  | 10 a week | 30% | about 100 | about 20 |
  | 5 a week | 50% | about 120 | about 24 |

  A learned model also needs separate training data and a fresh test after every refit, so a rule
  class gets there sooner (design). Test at the grain where authority is granted: the lenses suggest
  organisation by merge class, with each repository opting in (structural, zoom-out, inventive).
  Borrowing across repositories may share settings, never authority (comprehension). A fallback
  ladder runs repository, organisation, public prior, rules only (structural).
* **Quiet repositories.** (comprehension CO-19, design DES-18) Scheduled workflows may be paused in
  repositories with no recent activity (unverified), which are the low-volume ones. Show when each
  repository was last collected.

#### Proof before authority

What the lenses say must be shown before any number has authority over merging (design, zoom-out,
readiness, structural, inventive, comprehension):

1. Q4 and Q7 answered, and the `merge-gate` pull requests PR-61 to PR-65 landed.
2. The failure definition and target written down before the test (G12), and each label tier
   audited: 30 cases agreeing at 90% or better (Part 3 of the design).
3. A held-out set from team repositories, split by time, collected with the score hidden, never used
   to fit, and with labels that are final.
4. The model frozen and its hash recorded before the test window; one test per model version.
5. The bound met at the grain where authority is granted, with cases from one agent session counted
   together where they move together.
6. More pull requests accepted than the best rule class on the same held-out set at the same bound,
   or keep the rule (zoom-out).
7. A policy entry with target, failure definition and failure policy; a kill switch; automatic
   withdrawal on an audited miss, drift on the holdout, or a change of agent or tool version; a
   named owner.
8. G7 and G8 passed (the sandbox test, and four weeks agreeing with human approvals); the random
   holdout running; the first severe escape turning the class off.
9. The G11 decision record naming the model version, feature values, threshold and a readable
   reason.

#### Cost and upkeep

* **Scope.** (zoom-out ZO-4) The full concept is four products (store, model, authority path,
  release service) on top of the planned `merge-gate` pull requests PR-61 to PR-66, maintained by
  one person for about ten users (ADR-0029).
* **Build.** (readiness IR-18, codebase CB-14, design) A collector about the size of `outcomes`
  (about 1,320 lines); about a dozen new GitHub reads, each a method, a test and a permissions
  review; schemas and golden tests; a Terraform root with workload identity; a training toolchain
  the repository does not have (if it is Python, `make check` and licence tooling change); the scorer
  in the gate; release commands; 6 to 10 ADRs, numbered from 0045 because the design reserves 0041
  to 0044. Design's rough count: release record 2 to 3 pull requests, collector 3 to 5, training,
  evaluation and gate 4 to 6 more, with the gate part blocked on Q4.
* **Run.** (design DES-20 to DES-22, zoom-out ZO-17) Storage is small (about 1 GB a year per
  repository at top volume). An LLM judge for L4 costs about 350,000 tokens a week per repository.
  The main cost is people: 30-item audits per label tier and repository, the weekly sample (5 a week
  reaches 300 only after 60 weeks), the permanent holdout, reviewing refits, and watching collector
  freshness. A5 has no number and should be stated in hours a week.
* **The minimal path.** (zoom-out, codebase) One or two pull requests on existing code, one workflow
  template, GitHub conventions for releases and incidents, and one read-only report.

#### Recorded decisions this would change

| Decision | What in the concept changes it | Raised by |
| --- | --- | --- |
| ADR-0008: a CLI, no service, no state between runs | A store; an event service | design, codebase, comprehension, readiness, structural, inventive |
| ADR-0009: always exit 0 | The collector and any rollback must fail loudly | codebase, readiness |
| ADR-0016: GitHub comments are the store; revisit allows only a read-only cache | The ledger tier | all seven |
| ADR-0018: nothing can merge, approve, close or push | A rollback that redeploys; new permissions such as `id-token: write` (names unverified) | codebase, comprehension, readiness, structural, zoom-out |
| ADR-0024: no database; do not ask reviewers for feedback | The ledger; explicit human labels (L6) | all seven |
| ADR-0039 and G2: no score; never says safe; revisit when the record informs a merge | Shown numbers; a score class | all seven |
| ADR-0029, ADR-0032: the workspace has no database and makes no writes | Only if labels or events come in through the workspace | codebase, comprehension, readiness |
| ADR-0022: confidence ceilings live in code | Only if per-finding confidence is tuned automatically | design |
| ADR-0028, ADR-0004: dependency inventory; no URLs in code | A cloud client in the binary | codebase |
| Design `:902` (no model call), import allowlist `:599-601`, G9, Alt-14, Alt-15 | A score in the gate; refits; a starting model in the binary | design, codebase, comprehension, readiness, structural, inventive |
| Design non-goal "collecting outcome labels inside the review workspace" | A store in the same cloud project is not inside the workspace, so the hypothesis's claim that this is reversed needs checking | structural |

#### Terms

(structural ST-8, comprehension CO-22, design DES-13) "Confidence" already means a finding's
placement. "Model" means the language model in this repository. "Risk" means an advisory record that
never says safe. "Shadow" also names the gate's 4-week trial run. The design says "qualify" where
the hypothesis says "eligible". "Organisation" could mean a GitHub organisation, a company or a
cloud organisation. "Flywheel" suggests data grows as the system runs, but review labels disappear
for exactly the pull requests that merge unreviewed. The lenses ask for a Terms section and stable
IDs for the hypothesis's parts and alternatives.

### Contradictions, inventive patterns and the Ideal Final Result

The inventive lens first separates fixed limits, which no design removes, from real contradictions.

**Fixed limits.** Seeing no misses in n accepted cases bounds the miss rate below about 3/n; only
the target, the unit being certified, or the cost of a miss changes the n needed. What was never
recorded cannot be backfilled. An event naming a deploy of k pull requests is ambiguous among those
k until more evidence arrives or deploys get smaller. Under `pull_request`, whoever controls a pull
request's commit controls the workflow that produces its evidence. GitHub cannot tell a person from
an agent using that person's token.

**Contradictions and the patterns that resolve them.**

| # | Contradiction | Pattern | Secondary cost | Other lenses that reached the same answer |
| --- | --- | --- | --- | --- |
| A | Must work on first install, but needs labelled data to be safe | Invert the roles: rules grant, the model only vetoes or orders; backfill what git and GitHub hold | Coverage limited to what rules allow; vetoes cost throughput | design, zoom-out, structural |
| B | More autonomy, but fewer missed bad merges | Make a miss cheaper first (staged deploys, one-step rollback, solo deploys); merge then review; holdout rate that adapts; budgets per agent and path | New deploy infrastructure; unread code in production; review backlog | zoom-out |
| C | Fit each repository, but small repositories have too little data | Certify a rule class pooled across the organisation with a bounded offset per repository; add per-repository settings as data grows | Assumes repositories are alike; the largest dominates; drift checks per repository | zoom-out, structural |
| D | Rich data, but a pull request must not poison its own rows | Recompute on `main`; tag every row's source with one-way rules on both numbers; pull request artifacts may only raise risk | Double API cost; reach needs rebuilt indexes; model-lane output stays raise-only | codebase, readiness, structural, design |
| E | Learned patterns, but explainable and testable decisions | The model proposes rules that people adopt; the model is exported as reviewed policy data at the base commit | Slower; only readable models; refits wait for review | design, readiness, codebase |
| F | Frequent labels, but meaningful labels | Train on frequent weak labels; certify on the blinded review verdict; turn a class off on the first severe event | Definitions and audits per tier | design |
| G | Labels needed, but asking reviewers is "a request nobody grants twice" | The holdout's ordinary review is the label; show the score after review | Blinding is hard in a team of ten | zoom-out |
| H | A central store, but no service and no state | Cache and ledger tiers; GitHub as the event bus; scheduled CLI, no service | Two tiers; ADRs to supersede; GitHub limits | structural, comprehension, readiness |
| I | A convenient home, but a trust boundary | Own project; the merge decision never reads the store | A second project; cross-project access | design, codebase, readiness |
| J | Blame one pull request, but deploys hold several | Solo deploys for the unreviewed class; a rollback as a bisection step; suspect sets as weak labels | More deploys; weak labels | design, zoom-out |
| K | A stable test, but agents and tools keep changing | Re-certify monthly with an automatic kill switch; scope each pass by version | Eligibility can flip; more holdout work | design, readiness |
| L | Rich features, but personal data | Features per agent; keyed pseudonyms; identity table kept apart | Weaker features; key handling clashes with append-only | all seven |

**Ideal Final Result.** The team's own work produces every label as a side effect: deploy and
rollback workflows record themselves, a small blinded share of ordinary reviews supplies verdicts,
and reverts and fixes that name a pull request settle attribution. One scheduled job on the trusted
branch is the only writer, and nothing a pull request produces can lower its risk or raise its
confidence. What decides a merge is a reviewed, readable policy file at the base commit, evaluated
by the existing pinned gate from GitHub data alone. The learned part lives offline and only proposes
classes, orders the queue or vetoes. Unreviewed merges deploy so that each is cheap to undo and easy
to attribute. There is no new hosted service and no model server.

### The data inventory: what to add, remove or re-rank

#### Corrections to what the briefs say the code does

From codebase's claim check (findings file, table A1 to A23), structural ST-22 and design DES-6:

* "Everything that decides a label is read from the merge base" is partly wrong. The file list comes
  from the pull request, the history window from the clock, and the history cap ranks files by the
  pull request's own change counts (`riskcmd.go:175-188,306-319`).
* Dropped candidates "leave no trace" is partly wrong. Counts and unknown category names reach the
  job log; only the dropped findings and their reasons are lost.
* "`medium` and `low` cannot be told apart" is partly wrong. The summary prints a confidence for each
  rule group (`internal/reporters/summary.go:64`).
* The workspace log saying "which ... files" a person requested is wrong. File and lookup lines carry
  no path. The log does have extra event lines with paths, model names and token counts.
* Inventory L8, "`metrics` reads `isResolved` only": it also reads `isOutdated`.
* Inventory F1 as "Base" holds only if a trusted job recomputes it; as recorded today it is produced
  by the pull request's workflow.
* Part 2's "CI results uploaded by the review and risk jobs" cannot work; those jobs run alongside
  CI.
* Section 6's "start with a year of history" does not hold with today's code (CB-2).
* A4's "releases give deploy history" gives contents, not when, where or whether a deploy ran.
* The GitHub fields the inventory marks "checked" (`resolvedBy`, `REVIEW_DISMISSED_EVENT` and others)
  are read by no code here; treat them as unverified.

#### Re-tag who can shape each row

(structural ST-10, inventive IC-4, readiness IR-15, design DES-3 and DES-12) Split the Influence
column in two: "known at decision time" (with when the row becomes final), and "who can shape it",
from a closed list (platform, base, author, reviewer, third party, outside system). Then:

* L3 is author-shaped: it runs the merged commit's own tests.
* L4 is author-shaped: it turns on fix words the next author writes.
* L8 counts as a reviewer label only when a person other than the author resolved the thread.
* L9 cannot tell a person from an agent using that person's token.
* F1 is Base only when the collector recomputes it; never read it from GitHub labels.
* F4 is author-controlled: size is chosen, for example by splitting.
* F5 is author-controlled: the pull request's own workflow and tests produce it.

#### Re-rank

* **Split the ranking into two lists.** (structural ST-12, comprehension CO-18) What to capture
  first, ordered by how soon it disappears against cost; and what to trust as evidence, ordered by
  validity against who can shape it. Add a "can be backfilled / retention" column to sections 1 to 3
  and derive section 6 from it.
* **Capture first.** (design, zoom-out, comprehension, readiness, inventive) CI results on the head
  and the merge commit (F5, L3); deploy runs and post-deploy events (L1); holdout assignments, shadow
  decisions and exposure once they exist. Move deploys and incidents up from 4th to sit with CI
  (design DES-12).
* **Recompute on demand.** (zoom-out, design, inventive, codebase) The F1 part of the prediction log.
  What is truly perishable in it is model-lane output and versions (F6, F7, C3, C4).
* **As evidence.** L7 becomes the main label for team repositories (zoom-out, design). L6, taken from
  the blinded holdout, becomes the label that certifies a class (inventive).

#### Add

| Row | Why | Raised by |
| --- | --- | --- |
| Holdout assignment and its probability | Corrects for selection; exists only at decision time | inventive, design |
| Shadow decision for each candidate policy, threshold and model version | To judge a policy that was never run | structural |
| Exposure: what the reviewer could see, at which commit | Detects label contamination | structural, comprehension, inventive, codebase |
| When each label becomes final; pull requests still inside their window | Prevents leakage and false "clean" labels | structural, readiness, design |
| Gate decision records (G11) | The denominator for escapes | design, comprehension, inventive |
| Deploy runs and statuses; deploy time; time exposed; feature flag | L1 and attribution | comprehension, inventive, design |
| Rollbacks with no revert pull request | L2 undercounts without them | comprehension, inventive |
| Closed, unmerged pull requests | The clearest cases where review was needed | structural |
| Merge method, merge commit SHA, direct pushes to `main` | Deploy ranges contain them | structural |
| The ruleset in force at merge (history unverified) | Context for what merging required | structural |
| Agent and agent model version over time; tool, rule-set, prompt and model versions | Drift and re-certification | design, structural, codebase, inventive |
| Risk-map version at the merge base | Backfill skew | structural, codebase |
| Features at the first-reviewed commit; stack membership | Stacked follow-ups inflate `modified-later` | inventive |
| Tests the pull request deleted or skipped (may only raise risk) | Gaming the post-merge build | inventive |
| Population tag: dependency bot, agent or person | Reading every other row | comprehension |
| Numeric repository ID; repository traits for pooling | Names change; pooling needs covariates | design, readiness |
| Reverted, then landed again | Outcome accuracy | design |
| Cost of one review and cost of one miss; review effort per pull request | No threshold can be set without them | zoom-out |
| A personal-data column on every row | Retention and erasure | structural, comprehension |

#### Remove or hold back

* **F3 for people.** Drop it; keep track records for agent identities only (zoom-out, design,
  comprehension, readiness, inventive).
* **Workspace use (rank 7).** Zoom-out and design say leave it out of v1: it has no users yet and
  carries logins. Structural notes it is the one weak source that cannot be backfilled. Lean: leave
  it out.
* **F6 and F7.** Zoom-out says leave them out of v1, since they can only veto and are costly to
  capture. Codebase and readiness say add a structured, versioned log output now, because they cannot
  be backfilled. Not settled.
* **Public datasets as training data (rank 9).** Use them as offline test data only (zoom-out,
  comprehension, structural).
* **Author-written text (F8).** Keep it out of features; it can carry instructions to a model
  (inventory, design).

## Goals vs. Non-Goals

**Goals for a first version, as the lenses argue them.**

1. Write the target sheet: population, failure tiers with time windows, one meaning of miss rate,
   and the cases needed for each target at each volume (B4).
2. Show on one team repository whether the existing risk labels predict outcomes: finish PR-60 and
   its audit, and join outcomes to the per-label table (zoom-out, inventive, codebase).
3. Copy what disappears: CI results on head and merge commits, and deploy runs, from a scheduled job
   on the default branch, before GitHub deletes them (comprehension, inventive, readiness, design).
4. Recompute the risk record on the trusted side from the merge base, with the history window
   anchored there, instead of reading it from pull request artifacts, comments or labels (codebase,
   design, inventive, readiness).
5. Make every stored row say what it is, who produced it, with which version and when it was known,
   and make labels say when they become final (structural, readiness).
6. Ship a read-only release listing, incidents as labelled GitHub issues, and rollback through the
   team's own deploy workflow (all seven).
7. Measure candidate rule-based merge classes against the data (design, zoom-out, inventive,
   readiness).
8. Define "works on install" as the risk record plus rule classes, which need no data (structural,
   zoom-out, comprehension).
9. Fail loudly when collection falls behind (readiness, design, codebase).

**Non-goals for a first version, as the lenses argue them.**

1. No learned model with authority over merging, and no starting model shipped in releases.
2. No score shown on pull requests.
3. No event service, and no `reviewer` command that deploys or rolls back.
4. No per-person features, and no workspace logs in the store.
5. No row from a pull request's own workflow that can lower risk or raise confidence.
6. No parameters fitted per repository; per-repository fit goes through the existing `.review/`
   files.
7. No data leaving an organisation (A1 kept).
8. No query dataset until a query is slow, and no training identity until a model exists (zoom-out).
9. No change to comment markers, `risk/` label names or `.review/config.yaml` keys.
10. No redesign of how `merge-gate` is enforced (A3 kept); authority work waits for Q4.

## Alternatives Weighed

The author has rejected none of these. Each is open. "Lenses' recommendation" gives the reviewers'
view, with dissent where there is any.

### H0. The working hypothesis: a learned score that can grant eligibility as a merge class

* **Status:** Open: not decided by the author.
* **For:** matches what the requester expected; could cover more pull requests than hand-written
  rules; one approach for every repository.
* **Against:** B1 to B5. Past labels measure outcomes after review; per-repository tests are slow or
  impossible at these volumes; a refit changes what can merge without review; author features
  cannot be made one-way in a fitted model; four products to build and run.
* **Lenses' recommendation:** do not build the granting score first. Keep the merge class as the
  stable interface and let a score enter later as one condition inside a class that has already
  passed its test (design, zoom-out, structural, comprehension, inventive, readiness).

### Alt-F1. No learned model: more rule-based merge classes, each measured from the dataset

* **Status:** Open: not decided by the author.
* **For:** a rule has no fitted parameters, so every labelled case can be test data; each decision
  can be explained; it fits `merge-gate` as designed; author evidence cannot lower risk by
  construction; it works on install.
* **Against:** coverage may stay small (docs-only was 3.2% of pilot merges); the design ruled out
  test-only and comment-only classes; rules start to interact; "about half merged unreviewed" may
  never be reached.
* **Lenses' recommendation:** the first route (design, zoom-out, inventive, readiness; structural and
  comprehension as the interface). Data may reopen the classes the design ruled out.

### Alt-F2. Rules decide eligibility; a score only orders the human review queue

* **Status:** Open: not decided by the author.
* **For:** no authority; useful from day one; can sit beside ADR-0039 if the order never says "safe".
* **Against:** at dozens of pull requests a week the labels already sort the list (zoom-out); the
  order still steers reviewers and so affects labels; nothing merges without review.
* **Lenses' recommendation:** split. Design and structural keep it as an optional later stage;
  inventive allows a model to order; zoom-out would not build it.

### Alt-F3. A chain of checks, as Meta describes

* **Status:** Open: not decided by the author.
* **For:** it is already the shape of the `merge-gate` decision (source and eligibility rules, a
  list that never qualifies, class rules, a model lane that can only veto, CI); the score is one slot
  and can be added last.
* **Against:** a score against a percentile gives no bound on the miss rate (comprehension); a model
  reviewer on the merge path contradicts `:902` and would run on every re-evaluation; Meta's results
  rest on its scale and on canary deploys and fast rollback, and compare picked changes with others
  rather than testing them (inventory summary).
* **Lenses' recommendation:** adopt the structure; fill the score slot last, after its class's bound
  passes; any model reviewer only vetoes, runs once on the final commit, is cached and fails closed,
  under a superseding ADR.

### Alt-F4. Adopt an existing open-source risk scorer

* **Status:** Open: not decided by the author.
* **For:** it exists, with retraining scripts and a GitHub integration.
* **Against:** it scores the diff and commit message, which the author writes (Alt-3); it needs an
  8-billion-parameter model server, which is a service (ADR-0008, Alt-8); it was trained on
  fix-traced labels about half wrong; its licence is unchecked.
* **Lenses' recommendation:** an offline comparison at most (zoom-out, design).

### Alt-F5. Make a bad merge cheaper (staged deploys and fast rollback)

* **Status:** Open: not decided by the author.
* **For:** a cheaper miss justifies a looser target, which changes the cases needed more than any
  model does (1%: about 300, 5%: about 60); Meta's results rest on it; part 8's rollback is this
  cushion; solo deploys also make attribution free.
* **Against:** new deploy infrastructure owned by the team's pipeline, not this tool; a looser target
  lets more defects reach `main`; solo deploys at 100 pull requests a week mean about 20 deploys a
  day.
* **Lenses' recommendation:** a peer track, started before any model work (zoom-out, inventive;
  structural pairs it with part 8).

### Alt-F6. Pick the threshold from held-out cases with a stated error bound

* **Status:** Open: not decided by the author.
* **For:** gives a stated bound on the miss rate; applies to rule classes as well as scores.
* **Against:** it is a method, not a rival (zoom-out, structural); it assumes new cases resemble the
  tested ones, which agent and tool changes and bursts break; reusing a test set across refits voids
  it; it needs about 3 divided by the target in clean cases.
* **Lenses' recommendation:** use it as the test for any class, with a frozen model, a fresh test
  per version, session clustering, and a pass scoped to versions.

### Release record placement

#### R1. GitHub's own records only (deployments, releases, labelled issues)

* **Status:** Open: not decided by the author.
* **For:** no service, no new store, no new write endpoint; keeps ADR-0008 and ADR-0016; L1 starts
  on day one; other systems can post with GitHub's existing APIs (unverified).
* **Against:** every outside poster needs a GitHub token; anyone with triage access can forge an
  issue; incident text, possibly with customer data, lands in GitHub; rate limits; deployment-record
  retention and querying are unverified; error-rate series do not fit as issues.
* **Lenses' recommendation:** start here (zoom-out, readiness, design, structural, inventive,
  comprehension, codebase).

#### R2. A small service and table in the store's project

* **Status:** Open: not decided by the author.
* **For:** accepts posters that cannot hold a GitHub token; can take events that span repositories
  or arrive often.
* **Against:** a public endpoint that accepts writes and keeps state, with sign-in, storage and
  someone to page; reverses ADR-0008 and Alt-8 further than the workspace did; forged events become
  forged labels in the strongest tier.
* **Lenses' recommendation:** later, only if R1 fails a feedback week or one of the three conditions
  above holds (design, readiness, zoom-out, structural).

#### R3. Both

* **Status:** Open: not decided by the author.
* **For:** GitHub stays where events are written, and the collector copies them into the store for
  joins (design).
* **Against:** two records can disagree, and nothing says which wins (zoom-out, comprehension).
* **Lenses' recommendation:** acceptable only with one named source of truth (GitHub) and the store
  as a copy.

### Alternatives the lenses added

#### L-A. The model as a reviewed table in the base-branch policy file

* **Status:** Open: not decided by the author.
* **For:** no store, model server or new credential on the merge path; every refit is a reviewed
  pull request; G9 and G11 can name the model hash (design, codebase, readiness, structural,
  inventive).
* **Against:** only readable models (points or weights); features limited to what the gate can read
  in about 6 calls and 60 seconds; an ADR must amend `:902` and the import list.
* **Lenses' recommendation:** the only path to a granting score the lenses accept.

#### L-B. The model proposes new rule classes offline; people adopt them

* **Status:** Open: not decided by the author.
* **For:** every merge decision stays an explainable rule; data changes which rules exist, not how
  one pull request is judged (inventive).
* **Against:** coverage grows only as fast as people adopt and audit rules; proposals can overfit
  the store.
* **Lenses' recommendation:** inventive's first choice for using a model; compatible with Alt-F1.

#### L-C. The model may only veto inside a rule class

* **Status:** Open: not decided by the author.
* **For:** a badly calibrated veto costs throughput, never safety, so it is safe on install
  (inventive, design).
* **Against:** it still needs upkeep, and it adds nothing to coverage.
* **Lenses' recommendation:** acceptable as an early model role.

#### L-D. Show the score only after the reviewer submits

* **Status:** Open: not decided by the author.
* **For:** each verdict-and-score pair is a side-by-side label at no extra click (inventive).
* **Against:** needs a review-event trigger, which probably runs the pull request's own workflow
  (tolerable for display only); in a team of ten, people may still infer the score.
* **Lenses' recommendation:** one of the four ways to run shadow (B2).

#### L-E. Merge first, then review within N hours, for a candidate class

* **Status:** Open: not decided by the author.
* **For:** the review verdict is the label, and the agent is not blocked (inventive).
* **Against:** unread code reaches production, since deployed code tracks `main`; review backlog
  can build.
* **Lenses' recommendation:** only with Alt-F5 in place.

#### L-F. One decision instead of two numbers

* **Status:** Open: not decided by the author.
* **For:** one cautious number (upper bound on risk given the evidence) with missing evidence meaning
  not eligible leaves one threshold to test (design); a yes/no evidence check (zoom-out) or a
  checklist (comprehension) needs no model; showing only "qualifies under class X" avoids "why 0.31"
  (inventive).
* **Against:** drops the "seen similar pull requests" signal unless a later model needs it.
* **Lenses' recommendation:** replace the confidence number with one of these.

#### L-G. Certify pooled at organisation by merge class; customise through configuration

* **Status:** Open: not decided by the author.
* **For:** reaches the needed case count far sooner than per-repository tests; the same rule means
  the same thing everywhere (zoom-out, structural, inventive).
* **Against:** assumes repositories are alike; the largest repository dominates; needs drift checks
  per repository.
* **Lenses' recommendation:** the grain for any test; borrowing shares settings, never authority.

#### L-H. The store as plain versioned files, written by the binary and uploaded by the workflow

* **Status:** Open: not decided by the author.
* **For:** no cloud SDK in the binary (ADR-0028, ADR-0004); works on any cloud or none; spreadsheet
  volumes need no query service (design, codebase, readiness, zoom-out).
* **Against:** a query dataset may be needed later; many small files need compaction.
* **Lenses' recommendation:** the starting form of the store.

#### L-I. One collector per repository, or one per organisation

* **Status:** Open: not decided by the author.
* **For per repository:** works with `GITHUB_TOKEN`; no organisation-wide credential (readiness).
* **For per organisation:** one writer, one credential setup, no duplicate rows (structural,
  comprehension).
* **Against per organisation:** needs a credential reading every repository, which ADR-0030 rejected.
* **Lenses' recommendation:** per repository, with idempotency keys and pooling inside the store.

#### L-J. Solo deploys for the unreviewed class

* **Status:** Open: not decided by the author.
* **For:** attribution needs no judgement and rollback is precise (inventive, design, zoom-out).
* **Against:** about 20 deploys a day at top volume, with deploy minutes and queueing.
* **Lenses' recommendation:** pair with any authority; ask the team's deploy cadence first.

#### L-K. A budget of unreviewed merges per agent and per path

* **Status:** Open: not decided by the author.
* **For:** blunts splitting a risky change into small pull requests (inventive).
* **Against:** a ceiling on throughput; bursty repositories get starved; needs tuning.
* **Lenses' recommendation:** consider when a class gains authority.

#### L-L. The gate turns a class off by itself

* **Status:** Open: not decided by the author.
* **For:** at decision time the gate checks GitHub for reverts or hotfixes of pull requests the class
  merged in the last N days and fails closed, with no new credential (design).
* **Against:** depends on the revert and hotfix labels, which agents shape (IC-4).
* **Lenses' recommendation:** add to the withdrawal rules.

#### L-M. Part 8 as its own design, mostly outside `reviewer`

* **Status:** Open: not decided by the author.
* **For:** it has its own users and value; separating it stops one open decision blocking another
  (structural, zoom-out).
* **Against:** two documents to keep consistent; the flywheel depends on its event shape.
* **Lenses' recommendation:** separate it, with a published event shape.

## Key Decisions & Staging for Next Steps

### Decided by the author

Only what "Context from the requester" in the hypothesis file records (answers given 2026-11-28).

1. **Scope.** The predictions in scope are the per-pull-request risk and confidence numbers and the
   automated merge decision.
2. **Goal.** The system should be able to confidently merge low-risk pull requests without human
   review. The author expected to train a classification model and asked that alternatives be
   considered.
3. **Signals.** Review all data that can be collected from the team's repositories on GitHub, the
   reviewer tools and public sources; then rank it, improve its quality and choose the training mix.
4. **Storage.** Central storage is wanted. Whether the workspace's cloud project would suffice was
   asked as a question; it is not decided.
5. **Proof.** Ideally the model is calibrated against outcomes after merging (reverts, changes that
   needed fixing forward) and other negative events (downtime, errors, customer feedback). Human
   labels may serve as a proxy: labels collected directly, side-by-side, and comments and approvals.
6. **Volume.** Many repositories of varying volume, some low with bursts, some steady; about 100
   pull requests a week at the top end.
7. **Distribution.** The tool should work when first installed and improve over time, with some
   generalisation across repositories and some customisation.
8. **Deploys and events.** Deploys run on GitHub Actions; GitHub releases record their commits;
   deployed code tracks `main`. There is no common record of incidents, rollbacks, downtime or
   errors, and none tied to a release. A lightweight record of deploys and post-deploy events, and
   an API for other systems, may be part of this design, ideally with value for releasing and
   rolling back. No customer feedback is tied to a release; an internal feedback system might do so later.
9. **Reversals.** The hypothesis file records that these answers reopen the design's Alt-1 and Alt-2
   and that this was the author's choice. They do not reverse the design's non-goal of collecting
   labels inside the workspace; the hypothesis file said they did until structural flagged it, and
   it has been corrected.

The working hypothesis was confirmed for review, not adopted. Assumptions A1 to A5 are not
confirmed.

### Open decisions for the author

| # | Decision | Options | What it blocks | Lenses' lean |
| --- | --- | --- | --- | --- |
| OD1 | What counts as failure, which meaning of miss rate, and the target (A2, design Q6) | Revert only; post-merge failures; plus changed-after-review; tiers | The target sheet, the feasibility check, label audits, any authority | Write the target sheet first, with base rates from one team repository |
| OD2 | What a score may do | Grant; veto inside a rule class; order the queue; propose rules | Model choice, gate integration, ADRs | Veto, order or propose first; grant later, if ever |
| OD3 | How a score reaches the gate | Reviewed table at the base commit; trusted job plus Q7; read from the store | Part 6; an ADR on `:902` and the import list | Reviewed table pinned by hash |
| OD4 | Ask the design's Q4 (pinned required workflow, organisation owner) | Ask now; wait | Every form of authority | Ask now |
| OD5 | Who sees shadow numbers | Nobody; operators only; a random group; after the review | Starting shadow scoring at all | Nobody, or after the review; record exposure either way |
| OD6 | Where the store lives, and whether it must outlive the workspace trial | Separate project; same project with its own Terraform root and state | The collector | At least its own root, state and deletion protection |
| OD7 | What the store holds | Ledger for perishable rows only; ledger plus cache; a query dataset | The schema; superseding ADR-0016 and ADR-0024 | Ledger for perishable rows; rebuild the rest; no dataset yet |
| OD8 | How rows get written | Per-repository collector; one per organisation; accept pull request artifacts or not | The identity design | Per repository; no artifact that can lower risk |
| OD9 | Personal data | Per-person features or not; keyed hashes; retention; a data owner | The schema | Agents only; keyed hashes; retention per table |
| OD10 | The starting model from public data | Ship; defer; drop | A training toolchain; licence checks | Defer or drop; rules only on install |
| OD11 | The grain where authority is granted | Per repository; organisation by class with opt-in | The held-out test design | Organisation by class |
| OD12 | Release record placement | R1, R2, R3 | Part 8 | R1 first |
| OD13 | Rollback | A `reviewer` command; print-only; a redeploy input in the team's workflow | Part 8; ADR-0018 | The team's workflow; `reviewer` stays read-only |
| OD14 | Deploy trigger and cadence per environment | Per merge; batched; solo deploys for the unreviewed class | Attribution design | Ask; solo deploys if authority comes |
| OD15 | Human label budget (A5) and where people label | Hours a week; a weekly issue; the holdout's ordinary review | Holdout and audit rates; time to authority | State the hours; use the holdout's ordinary review |
| OD16 | Capture model-lane output (F6, F7) now | A versioned log output now; leave out of v1 | Whether model-lane output can ever be a feature | Split (codebase and readiness for; zoom-out against) |
| OD17 | Separate GitHub identities for agents (design Q0) | Yes; no | Trusting human-review labels | Needed if review labels are to be trusted |
| OD18 | Part 8 as its own design | Yes; no | Document structure | Yes |
| OD19 | Make a bad merge cheaper as a parallel track | Yes; no | Whether a looser target is defensible | Yes, before model work |
| OD20 | Confirm A1 (no data leaves an organisation) | Confirm; allow a shared service | Learning across organisations; the starting model | Confirm |

### Suggested order of work

Each stage is useful if nothing after it is built. Stages 1 and 2 can run in parallel.

0. **Find out, with no code.** Finish PR-60 on one team repository, with its 30-item audit. Ask Q4.
   Write the target sheet (OD1). Check whether CI results older than 90 days can still be read on a
   team repository, and whether the team's deploy jobs create GitHub deployment records. Ask the
   deploy trigger and cadence. *Stop rule (zoom-out):* if the separation the target needs is beyond
   what the evidence shows, take the learned model out of scope and tell the requester.
1. **Measure (one or two pull requests).** Extend `reviewer outcomes`: repository, head and merge
   commits, author type, `merged_by`, as-of and window-open columns; the tool's own labels from its
   hidden list rather than the pull request's labels; risk labels recomputed for past pull requests
   with the history window anchored at the merge base; each label's outcome and changed-after-review
   rates; candidate rule-class columns; the CI conclusion at the merge commit; one shared revert
   detector. *Useful alone:* answers whether the risk labels predict anything (G6, G6b).
2. **Release record (two or three pull requests).** A read-only listing of the pull requests in a
   release, deployment or commit range, with risk records and outcomes; an incident issue form; the
   team's deploy workflow names an environment and gains a "redeploy this tag" input. *Useful alone:*
   release notes, a pre-deploy check, incident triage; L1 starts building.
3. **Capture what disappears (three to five pull requests).** A scheduled default-branch job writes
   versioned JSONL to a protected bucket through a pinned workload identity: CI results, deploy runs
   and statuses, review and timeline snapshots, recomputed risk records. Nothing from pull request
   artifacts. It fails loudly and alerts when it falls behind. Optionally, a versioned log output for
   model-lane findings (OD16). New ADRs for the ledger (superseding ADR-0016 and ADR-0024) and for
   the collector's exit rule (ADR-0009). *Useful alone:* the data GitHub would delete is kept.
4. **Rule classes.** Measure candidate classes against the stored data, pooled at organisation by
   class. Classes that pass go into `merge-gate` as it is designed, once Q4 is answered yes.
5. **Hidden shadow estimator.** Only if stage 4 leaves coverage the team wants. One pure feature
   package, Base features only, the score hidden or shown after review, the holdout assignment log
   running. Queue ordering is optional here.
6. **Authority.** Only after Q4, Q7, PR-61 to PR-65 and every item under "Proof before authority".

**In parallel, owned by the team's pipeline:** make a bad merge cheaper (staged deploys, one-step
rollback, smaller deploys for any unreviewed class).
