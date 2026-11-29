<!-- SPDX-License-Identifier: MIT -->
# Data flywheel: data inventory, first pass

* **Author:** adamtait
* **Date:** 2026-11-28
* **Status:** Input to a brainstorm, beside
  [`data-flywheel-hypothesis.md`](data-flywheel-hypothesis.md). A first pass to rank and argue
  with, not a schema.
* **Read against:** `risk-merge/10-baseline` (pull request #41).

This lists what could be collected to train and test a per-pull-request risk number and
confidence number: from GitHub, from the reviewer tools, from the team's other systems, and from
public sources. "Checked" means read from this repository's code, from GitHub's API on
2026-11-28, or from the source's own page. Everything else is marked unverified.

Each row says what the data is for:

*   **Label**: evidence about what happened to a change. A model is trained and tested against
    labels.
*   **Feature**: something known when the decision is made.
*   **Context**: needed to read the other rows correctly, such as who wrote the pull request.

and who can influence it, because the design under #41 lets nothing a pull request controls
lower its own risk (Alt-3):

*   **Base**: fixed before the pull request existed.
*   **Author**: written or produced by the pull request's author, usually an agent.
*   **Reviewer**: produced by a person other than the author.
*   **After**: produced after the merge.

## 1. Labels

Ordered by how directly each one says "this merge was a mistake".

| # | Label | Source | Influence | History at install | Collected today | Known weakness |
| --- | --- | --- | --- | --- | --- | --- |
| L1 | A production incident, rollback, downtime, error spike or customer report traced to a deploy | A release record this design would add (section 5) | After | Which pull requests shipped in each release: full, from releases and `main`. Events: none | No | An event names a deploy, and a deploy holds several pull requests, so blaming one pull request is a separate judgement. Rare. |
| L2 | Reverted | `reviewer outcomes` | After | Full | Recomputed on demand | 1 in 467 in the pilot. Too rare to fit or test a rate on. |
| L3 | The first build of the base branch after the merge failed | GitHub workflow runs for the `push` event at the merge commit | After | About 90 days (see section 6) | No | Flaky tests. A red build caught before deploy is a cheaper failure than L1. |
| L4 | Fixed forward (`hotfixed`), or lines changed within 14 days (`modified-later`) | `reviewer outcomes` | After, but the fixing pull request's title and branch are Author | Full | Recomputed on demand | `hotfixed` is unaudited: 20 of 29 plausible on a read of titles. `modified-later` is 27% of merges and mostly ordinary follow-on work. |
| L5 | A security alert opened against lines the merge introduced | Code scanning, Dependabot and secret scanning alerts | After | Full while alerts are kept (unverified) | No | Needs the alerts enabled and a token that can read them. |
| L6 | A person's explicit judgement: "I would have merged this as it was" or "I would have asked for changes" | Nowhere yet | Reviewer | None | No | Costs reviewer time. ADR-0024 rejected asking for feedback. A person's token used by an agent produces the same record. |
| L7 | First review asked for changes, or files it commented on changed afterwards (`changed-after-review`) | `reviewer outcomes`; GitHub reviews and comparisons | Reviewer | Full | Recomputed on demand | Exists only for pull requests a person reviewed. A risk label steers where that person looks. |
| L8 | Review threads: count, who opened them, whether resolved and by whom | GraphQL `PullRequestReviewThread` has `isResolved`, `resolvedBy` and `resolutionReason` (checked) | Reviewer and Author | Full | `reviewer metrics` reads `isResolved` only | Resolved means someone clicked. `resolvedBy` separates a reviewer's click from the author's; `metrics` does not read it yet. |
| L9 | Approval given, time to approval, approval dismissed by a later push | GitHub reviews and timeline (`REVIEW_DISMISSED_EVENT`, checked) | Reviewer | Full | Partly, in `outcomes` | An approval says a person accepted it, not that they read it. |
| L10 | A finding was addressed: a later commit in the same pull request changed the lines it named | The pull request's commits and the finding's marker | Author | Full, for posted findings | No | Uber counts this automatically (65% of its comments). It also covers summarised findings, which have no thread (ADR-0024's sharpest limit). An agent may change lines without agreeing. |
| L11 | A person reported a verdict or score as wrong | A "report a wrong verdict" link on each posted record, opening an issue (as GreenLight does) | Reviewer | None | No | Low volume; reports skew to visible mistakes. |

L1 to L5 say what happened after a merge. L6 to L9 say what a person thought before it. Only
L6 answers the question the classifier is asked ("would this have been fine with no review?"),
and only for pull requests someone chose to label.

## 2. Features

| # | Feature | Source | Influence | History at install | Collected today |
| --- | --- | --- | --- | --- | --- |
| F1 | Paths against the risk map; owner groups crossed; a revert on the file in 180 days; reach of changed symbols | `reviewer risk` (`internal/risk`) | Base, apart from the list of changed paths | Paths, owners and reverts: full. Reach: only where an index artifact for the merge base still exists | In the risk comment's visible text. The hidden list names labels only. |
| F2 | Per-file history: age, churn, number of authors, past L2 to L4 outcomes on the file | Git history and this dataset | Base | Full | No |
| F3 | Per-author and per-agent track record: past outcomes of their merges | This dataset | Base | Full | No |
| F4 | Size and shape: files, lines added and removed, file types, commits, force pushes, pushes after review, time open, draft and ready events | Pull request and timeline APIs (`HEAD_REF_FORCE_PUSHED_EVENT`, `READY_FOR_REVIEW_EVENT`, checked) | Author, but counted by GitHub | Full | Partly, in `outcomes` |
| F5 | CI on the head commit: each check's result and `run_attempt` (a retry that passed) | Check runs and workflow runs (`run_attempt` checked) | Author: the pull request's own workflow file and tests produce it | About 90 days | No |
| F6 | The reviewer's findings on the head: rule, lane, confidence, severity; analyzers that declined | A `reviewer` run | Author for the evidence; Base for the rules | None: only posted comments survive, and the marker holds a fingerprint and a rule id | No. `--reporter rdjson` prints them; nothing keeps the output. |
| F7 | Model-lane candidates the second pass disproved, and findings dropped as outside the change or in an unknown category | Inside the run (`internal/laneb`) | Author | None | No. Dropped with a warning line. |
| F8 | Author-written text: title, description, commit messages, comments | Pull request API | Author, and may carry instructions to a model | Full | Titles and branches, in `outcomes` |
| F9 | Who merged, and whether GitHub's auto-merge did it | `merged_by`, `auto_merge`, `AUTO_MERGE_ENABLED_EVENT` (checked) | Author or Reviewer | Full | No |
| F10 | Repository state: open pull requests, time since last deploy, a freeze, an open incident | GitHub and the team's systems | Base | Partial | No |

## 3. Context

| # | Context | Source | Note |
| --- | --- | --- | --- |
| C1 | Whether an agent wrote the pull request, and which one | `user.type`, bot logins, `Co-authored-by` trailers, labels and branch prefixes | The AIDev dataset identifies agent pull requests by bot accounts, labels the agent platform adds, and commit metadata. An agent pushing with a person's token looks like that person. |
| C2 | Whether a person reviewed it, and whether the reviewer was another agent | Review author's `type` and login | The pilot's 467 pull requests had no human review. |
| C3 | What the risk record said at the commit a reviewer first saw | The risk comment is rewritten on every push. `IssueComment.userContentEdits` exists (checked); whether it returns earlier bodies of a bot's comment is unverified. | Without it, only the last record is known. |
| C4 | Which version of the rules, prompts and model produced a prediction | The run | Not recorded anywhere a later run can read. |

## 4. The reviewer tools

| Tool | Emits | Kept | Lost |
| --- | --- | --- | --- |
| `reviewer --pr` | Inline comments for `high` confidence, one summary comment for the rest | The comments on GitHub | Confidence, severity and lane of each finding; analyzers that declined; everything in F7; C4 |
| `reviewer risk` | One comment and up to nine labels | The last comment, and the labels | Earlier records (C3); reasons in a form a program can read |
| `reviewer outcomes` | L2, L4, L7, L9, the `risk/` labels, as markdown or CSV | Nothing | It is recomputed from GitHub each time, so nothing is lost except L3, which it does not read |
| `reviewer metrics` | Per rule: resolved, open, outdated, summarised | Nothing | `resolvedBy`; any outcome for summarised findings |
| Workspace request log | One line per request: user, repository, pull request, commit, route, duration, outcome; lookup labels; "this was wrong" reports | The platform's log, for as long as it keeps it. The deployment sets no retention. | Time spent; anything the reader concluded. No source, search text or conversation text is logged, by design. |
| Workspace assistant | Answers in the browser | Nothing | The questions and answers. Only that a question was asked, and how it ended. |
| `review-index.yml` | A SCIP index per push | A workflow artifact, 90 days by default | Reach for older merge bases |

The workspace does not read or show the risk record or the tool's findings today, so nothing in
its log refers to a prediction.

## 5. The team's other systems

Answered by the author on 2026-11-28:

| Question | Answer | What follows |
| --- | --- | --- |
| What deploys `main`, and does each deploy record what it shipped? | GitHub Actions deploys, and each release is cut in GitHub with the commits it includes. Deployed code tracks `main`. | Deploy history can be read back from releases: comparing a release with the one before it gives its commits, and each commit's pull request (the lookup `reviewer outcomes` already uses). Not checked on a team repository. A deploy job that names a GitHub environment also creates a GitHub deployment record (GitHub's documentation; not checked here). This repository has no deployments or releases recorded. |
| Where are incidents, rollbacks and downtime recorded? | Nowhere common. A lightweight record of deploys and post-deploy events, and an API for other systems, may be part of this design. | No incident history exists, so L1 starts at zero on the day a record ships (section 6). |
| Is there error monitoring tied to a release? | No. A lightweight system or API may be part of this design, ideally one that also helps with releasing and rolling back. | Same as above. Error-rate labels need a release marker sent at deploy time. |
| Can customer feedback be tied to a release? | Not today. An internal feedback system might later. | The event API should accept a release, deploy or commit as the reference, so a later feed needs no change to the record. |

## 6. What cannot be backfilled

*   **CI results.** GitHub's documentation says checks, workflow runs and commit statuses are
    deleted after the configured retention period from 2026-10-01: 90 days by default, at most
    400 on a private repository, at most 90 on a public one. L3 and F5 exist only for recent
    pull requests unless a collector copies them as they happen. Whether the change took effect
    on the stated date is unverified.
*   **Predictions.** F6, F7, C3 and C4: what the tool said at each commit, and with which
    version.
*   **Workspace use.** The request log.
*   **Holdout assignments, sealed scores and what each reviewer could see.** Which pull requests
    were held out, the score and verdict computed for each head, and whether anyone revealed them
    early. Without these, no review can serve as a blinded label.
*   **Incidents, rollbacks, downtime and error rates.** No common record exists today (section 5).
*   **Human labels (L6).** They do not exist until someone gives them.
*   **Index artifacts.** Reach for a merge base older than the artifact retention period.

Everything else in sections 1 to 3 can be recomputed from GitHub for past pull requests, which
is what lets a new installation start with a year of history instead of none.

## 7. Public sources

| Source | What it holds | Size | Labels | Use here | Limits |
| --- | --- | --- | --- | --- | --- |
| [ApacheJIT](https://arxiv.org/abs/2203.00101) | Commits from Apache projects, 2003 to 2019, with change metrics | 106,674 commits; 28,239 marked bug-inducing | Found by tracing bug-fix commits back to the lines they changed (the SZZ method) | A public benchmark to test a model's code against | Human-written Java commits, not agent pull requests. No review data. Labels are noisy (below). |
| [AIDev](https://arxiv.org/abs/2602.09185) | Pull requests written by five coding agents on GitHub, to August 2025 | 932,791 pull requests in 116,211 repositories; 33,596 in a curated subset with comments, reviews, commits and linked issues | Merged or closed. No outcome after merge. | The closest public match to this team's pull requests. Outcome labels would have to be computed, as `reviewer outcomes` does. | Open-source projects, and mostly one agent. CC BY 4.0 per its Hugging Face card (checked 2026-11-29): a derived model may ship with attribution. |
| [GH Archive](https://www.gharchive.org/) | The public GitHub event stream, queryable in BigQuery | Every public event since 2011 or 2012 (sources differ) | None | Raw material: pull request, review and push events for public repositories, to compute L2, L4, L7 and L9 at scale | Events only: no diffs, no blame. Reported gaps in some periods (unverified). Query cost. |
| [DRS-OSS](https://arxiv.org/abs/2511.21964) | An open-source diff-risk scoring tool: API, model service, GitHub integration, retraining scripts | A fine-tuned 8-billion-parameter language model as the default scorer | Trained and tested on ApacheJIT (reported ROC-AUC 0.895) | An existing tool to compare against, or adopt, before writing one | Scores the diff and commit message, which the author writes. Needs a model server. Licence not checked. |
| [JITMovingTarget](https://github.com/software-rebels/JITMovingTarget) | Changes from Qt and OpenStack, both reviewed in Gerrit; said to include review measures (not checked here) | 37,524 changes | SZZ | A candidate for joining review data to later fixes | A later study found over 40% of the OpenStack bugs could not be tied to an inducing change (reported; not read here). |
| CodeReviewer, CROP | Review comments paired with the code they were made on | 150,406 training examples; 50,959 reviews | None about outcomes | Low. They describe what reviewers say, not what went wrong. | Not read here; sizes as reported by others. |

What published work says about the approach, as distinct from the data:

*   **Labels made by tracing fixes are about half wrong.** A manual check across 38 Apache
    projects found that only half of the commits the SZZ method called bug fixes were bug
    fixes ([Herbold et al.](https://arxiv.org/abs/1911.08938)). L4 is the same kind of label.
*   **A link from a merge to its fix can be checked by a model and a person.** A study of 6,774
    merged agent pull requests verified candidate fixes with human annotators and a language
    model judge at 90% precision, and found merged agent pull requests drew verified fixes at
    1.62 times the odds of human ones in the same repositories
    (["Who Finishes the Job?", 2026](https://arxiv.org/abs/2609.26847)). That is a way to audit L4, and
    a base rate to expect.
*   **A model trained on other projects does not carry over reliably.** A study of 11 projects
    reports that how well a defect model does inside one project does not predict how well it
    does on another, and that more training data helped more than choosing similar projects
    (Kamei et al., Empirical Software Engineering 2016; as reported by its abstract and
    summaries, not read in full here).
*   **At Meta's scale a risk score sorts changes; it does not clear them.** Meta's first Diff
    Risk Score models caught 84.6% of severe incidents when holding back the riskiest half of
    changes, so the half let through still carried about 15% of them
    ([Meta, 2024](https://arxiv.org/abs/2410.06351)). Its later system for landing low-risk
    changes without review puts the score fourth in a chain: who wrote it and from which
    onboarded source, fixed eligibility rules, the score against a percentile each organisation
    sets, a language model reviewer that rejects on any risk sign, then deterministic checks. It
    reports a revert rate one third, and an incident rate one fiftieth, of other changes, over
    535,000 changes, with canary deploys and fast rollback behind it
    ([Meta, 2026](https://arxiv.org/abs/2605.30208)). Those are comparisons between changes
    the system picked and changes it did not, not an experiment.
*   **A threshold can be chosen with a stated error bound.** Given a held-out set of labelled
    cases, a threshold can be picked so that the miss rate among accepted cases is below a
    target with a stated probability, provided new cases resemble the held-out ones
    ([Angelopoulos et al., "Learn then Test"](https://arxiv.org/abs/2110.01052)). The bound
    needs the same order of clean cases as the rule of three in the design's Alt-20: about 300
    for 1%.

## 8. First-pass ranking

By value as evidence, cost to collect, and whether the author can shape it.

**Collect first. Cheap, objective, and lost if not copied.**

1.  A prediction log: for every head commit, the risk record with its reasons, every finding
    with rule, lane, confidence and severity, what was dropped, and the versions (F1, F6, F7,
    C3, C4).
2.  CI results on the head and on the base branch after the merge (F5, L3).
3.  A snapshot per pull request of reviews, threads with `resolvedBy`, and timeline events (L7
    to L9, F4, F9, C1, C2), plus `reviewer outcomes` labels recomputed weekly (L2, L4).

**Collect next. Higher value, needs new work or a decision.**

4.  Deploys and post-deploy events tied to releases (L1): deploy history read back from
    releases, events recorded from the day a release record ships (section 5).
5.  An audited fix-forward label (L4): a person reads a sample, as the design already
    requires, and a language model judge is tested against that sample before it labels the
    rest.
6.  Explicit human labels (L6), including labels on a random sample of pull requests the model
    would have merged.

**Weak or risky. Record, and do not train on without a reason.**

7.  Workspace use. It shows attention, not judgement, and there is none yet.
8.  Author-written text (F8). The author controls it and it can carry instructions.
9.  Public defect datasets as training data. Different authors, languages and labels; useful
    for testing code and for a starting point, not as proof about this team's repositories.
