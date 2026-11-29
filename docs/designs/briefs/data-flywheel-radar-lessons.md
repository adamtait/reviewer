<!-- SPDX-License-Identifier: MIT -->
# Data flywheel: lessons from RADAR, GreenLight and others

* **Author:** adamtait
* **Date:** 2026-11-29
* **Status:** Research input to round 2 of the brainstorm. Not a design.
* **Read with:** [`data-flywheel-hypothesis.md`](data-flywheel-hypothesis.md) and
  [`data-flywheel-concepts_brief-round1.md`](data-flywheel-concepts_brief-round1.md).

This file records what published systems that let changes merge without a human review do, and
what this design should take from them. Each fact names its source. Meta's figures come from its
own paper and are observational: changes were not assigned to automation at random.

## 1. RADAR at Meta

Source: Meta, "Automating Low-Risk Code Review at Meta: RADAR, Risk Calibration, and Review
Efficiency", 2026 ([arXiv 2605.30208](https://arxiv.org/abs/2605.30208)), and
[InfoQ, November 2026](https://www.infoq.com/news/2026/11/uber-agent-spend-steady/).

**Why it exists.** Lines changed per human-landed diff rose 105.9% in a year and diffs per
developer per month rose 51%, with more than 80% of the rise put down to coding agents. The share
of diffs reviewed within 24 hours fell.

**What it is.** A funnel, not a model. Every stage must pass, and any failure sends the change to
a person:

| Stage | What decides | Kind |
| --- | --- | --- |
| 1. Who or what wrote it | Human or bot; for bots, which automation source. Deterministic codemods are approved as a class ("Blanket AutoAccept") and skip per-diff AI review. AI-written codemods and agent runbooks go through every stage below. | Rules |
| 2. Source and author eligibility | A runbook needs a clean 60-day record: zero production incidents, a low revert rate, a low human rejection rate, and a minimum number of landed diffs. Daily caps per runbook (10 to 2,000). A human author needs an eligible role, an on-call rotation, and tenure. | Rules over measured history |
| 3. Hard exclusions | Not open source, not regulated code, not code that needs extra review, file and phrase blocklists, CI in an allowed state, latest version, not work in progress. | Rules |
| 4. Diff Risk Score | A learned score, read as a percentile. Thresholds: the safest 50% for allowlisted runbooks, 20% for other bots, 5% for human-written diffs. Each organisation sets its own. | Machine learning |
| 5. Review agent | A language model reads the change and puts each part into safe categories (refactor with no behaviour change, dead code removal, logging, tests, formatting, docs) or risk categories (logic errors, security, performance, high review effort). It approves only when every part is safe and its confidence is at least 8 of 10. Any risk sign rejects. | Machine learning, used to reject |
| 6. Landing | Approved bot diffs land after a configurable delay (24 hours in the paper's diagram), during which a person can still reject. | Rules |
| 7. Operations | Feedback loops monitor the funnel and tune thresholds; automation is paused for any use case that causes a safety incident. | People and rules |

For human-written diffs there are two steps: "verification" lets the author land now with a
deferred human review afterwards; "approval" waives the review entirely under stricter criteria.

**The score.** Diff Risk Score predicts whether a diff will cause a production incident. It is
tuned for recall at a fixed share flagged, for example catching 60% of incident-causing diffs by
flagging 10%. It powers about 20 features at Meta, including code-freeze exceptions and reviewer
recommendation, so it was trained and used for years before it gated anything. Its first paper
reports a logistic regression catching 84.6% of severe incidents while holding back the riskiest
half of diffs ([Meta, 2024](https://arxiv.org/abs/2410.06351)).

**Results reported.** 535,000 diffs reviewed and 331,000 landed. Moving the threshold from the
25th to the 50th percentile raised the approval rate to 60.31%. Reverts among RADAR-reviewed diffs
ran at one third, and production incidents at one fiftieth, of the rate for other diffs. Median
time to close fell by "over 330%" and review wall time by 35%.

**Limits the authors state.** Results come from a monorepo with high test automation and staged
rollout. Diffs were not randomly assigned, so the safety comparison is not causal. Reverts and
incidents are proxies, and attribution is imperfect when several changes land close together.
The line between AI-written and human-written diffs is blurred. Review also spreads knowledge;
the authors say that trade-off is favourable now and "may shift as automation coverage expands".

## 2. GreenLight at PyTorch

Source: the GreenLight source in `pytorch/test-infra` (commit `558da4ea`, 2026-11-27), its README,
the InfoQ article above, and PyTorch's
[AI coding playbook devlog](https://docs.pytorch.org/devlogs/ai-agents/2026-05-30-ai-coding-playbook/)
(2026-05-30).

PyTorch said in May 2026 it would rebuild RADAR in the open, and set the rule GreenLight follows:
"RADAR is predicated on trust of the author, so RADAR approves will be limited to PyTorch
maintainers who otherwise already have approval rights on the files being changed." The stated aim
"is not to relax PyTorch's PR landing standard; instead, it is to just remove friction around PRs
that are already easy to review." The same devlog says "unreviewed code does not mean unowned
code".

What the code does (paths are under `greenlight/` in `pytorch/test-infra` unless they start with
`.github/` or `.claude/`):

| Stage | What decides | Kind |
| --- | --- | --- |
| 1. Scan | A scheduled job outside the pull request (every 5 minutes) lists open pull requests and drops drafts, stale ones, and authors outside the cohort: everyone an approval rule in the repository's merge rules names (`cohort.py`, `pr_listing.py`) | Rules |
| 2. Human first | A pull request already approved by an authorised person, or with changes requested by any person, is skipped (`review_gate.py`) | Rules |
| 3. Revert guard | A pull request labelled `Reverted`, or with any recorded revert, loses greenlight's approval and is excluded for good (`revert_guard.py`, `state.py:166-189`) | Rules |
| 4. Size gate | More than 2,000 diff lines, 500,000 bytes or 200 files gets a fixed "needs a human" verdict and no model call (`.github/workflows/greenlight-pr-review.yml`) | Rules |
| 5. Review | A language model (Claude Code with Opus 5.5, high effort, tools limited to Read, Glob, Grep and Write, 37-minute limit) answers one question from a written policy: is this "safe and trivial enough to land unreviewed"? The policy lists hard stops (public API, numerics, security, CI privilege, merge authorisation, code ownership, AI instruction files, and more) and trivial classes (no-ops, docs, tests, type annotations, mechanical refactors, single-cause bug fixes). It must fail safe (`.claude/skills/greenlight-review/SKILL.md`) | Machine learning |
| 6. Record | A separate job checks the verdict against a schema (`LAND` or `NO_LAND`, one of 13 reason codes; a `LAND` may only carry `clean`), re-reads the pull request, and marks the verdict shadow if the head moved or the author is no longer eligible. It writes a row, then approves as the GreenLight GitHub App, or withdraws any earlier approval on a `NO_LAND` or a shadow verdict (`verdict.py`, `constants.py:36-58`) | Rules |
| 7. Merge | A person still issues the merge. A guard in PyTorch's merge script reads the ledger and refuses unless the latest verdict is a `LAND` for the exact head commit (README) | Rules |

**Mechanisms worth copying.**

*   **Privilege split.** The model job holds only a read-only token. The job that records and
    approves holds the write credentials and checks the verdict's schema first. The App key never
    reaches the model job.
*   **The pull request's own AI instructions are removed.** Before the model runs, the checkout is
    stripped of `CLAUDE.md`, `AGENTS.md`, `.claude/`, `.cursorrules` and similar files, and a check
    afterwards fails the job if any instruction file from the pull request was loaded. Hooks limit
    what the model may read and allow it to write only its verdict file.
*   **A ledger is the authority.** Every stage writes an append-only row (to ClickHouse) with the
    head commit, status, reason, a run number and a `shadow` flag that has no default value. The
    merge guard reads the ledger, not a label or a comment. Labels are for display and no decision
    reads them.
*   **People come first.** Any authorised approval or any request for changes stops the bot.
*   **A policy change is replayed before it merges.** A change to the reviewer's policy triggers a
    replay of 20% of past decisions (at most 1,000), under the old and new policy, three times each
    because model verdicts vary, and posts the comparison on the pull request. Its README calls a
    disagreement "a pull request to go read, not a measured policy effect".
*   **A way to say it was wrong.** Each verdict links to "Report a wrong verdict", which files an
    issue for triage. Dashboards track coverage, latency, the share of merges with a GreenLight
    approval and no human one, and a revert rate.

**What GreenLight does not have.** No risk score, no confidence threshold, no delay before
landing, and nothing that tunes the policy from outcomes automatically. Its approval needs a
GitHub App. Its stated accepted risks include that the merge rules' paths do not limit
eligibility, and that an approval can outlive eligibility. InfoQ says pull requests from authors
outside the cohort are "reviewed in shadow mode"; at this commit the scan does not send them to
review at all (`review.py:252-253`), and shadow rows come only from a verdict downgraded at record
time or a run with `--shadow`.

## 3. Others

*   **OpenAI, ChatGPT Ads** (InfoQ above, from a QCon San Francisco 2026 talk). Approval depends
    on the kind of change: routine changes are approved once required checks pass; critical
    changes must pass a sandbox run against a copy of production traffic, then a person decides.
    The team tunes its reviewer weekly: engineers read past approvals, blocks and missed
    breakages, then test new thresholds against history. "When too many bad PRs open, they fix
    the agent. When bad PRs keep merging, they fix the checker."
*   **Uber, uReview** ([Uber, 2025](https://www.uber.com/blog/ureview/)). An AI reviewer that
    posts comments, not approvals. A second model pass scores each comment, thresholds are tuned
    per assistant, language and category, and categories with a poor record are suppressed.
    Developers can mark a comment useful or not; an automatic check counts a comment as addressed
    when the same change fixes it (65% on average, against 51% for human comments). Usefulness is
    reported above 75%. This is the same problem as this repository's finding confidence
    (ADR-0017, ADR-0022, ADR-0024), with one more label this repository does not collect.
*   **Selective labels** (Lakkaraju et al., "The Selective Labels Problem", KDD 2017,
    [PDF](https://www.cs.cornell.edu/home/kleinber/kdd17-selective.pdf)). When an outcome is seen
    only for cases a person chose to let through, ordinary accuracy on the labelled cases misleads.
    It is the formal name for the brief's B4: merged-after-review outcomes do not say what would
    have happened without review.
*   **Readable models.** An Explainable Boosting Machine (InterpretML) is a sum of one lookup table
    per feature, plus an intercept, with per-feature bins (`bins_`, `term_scores_`, `intercept_`)
    and a JSON export (`to_jsonable`). Its documentation recommends applying one-way (monotone)
    constraints after fitting, with `monotonize`
    ([API](https://interpret.ml/docs/python/api/ExplainableBoostingClassifier.html)). Such a model
    can be stored as a table in a policy file and evaluated by code that only looks up and adds,
    and a constraint can force an author-controlled feature to only raise risk.

## 4. What this design should take

Ordered by how much each changes the round-1 hypothesis.

1.  **Trust the author before scoring the change.** Both RADAR and GreenLight decide eligibility
    by who wrote the change before any score is read. PyTorch states the rule plainly: approval is
    "limited to PyTorch maintainers who otherwise already have approval rights on the files being
    changed". For this team that means a pull request can qualify only if an accountable person
    who could approve those paths, or an agent onboarded under such a person, wrote it.
    "Unreviewed code does not mean unowned code" (devlog).
2.  **Track record per source, with caps and an automatic pause.** RADAR onboards each automation
    source on a measured 60-day record (zero incidents, low revert and rejection rates, a minimum
    count), caps its daily volume, and pauses it after an incident. This is the per-agent budget
    and the automatic kill switch the brief's lenses proposed (L-K, L-L), with numbers.
3.  **The score is one gate of several, read as a percentile, tightened by source.** No published
    system lets a score approve on its own. RADAR reads the score as a percentile per source and
    per organisation, starts conservative (5% for people, 20% for unknown bots) and widens it as
    evidence builds (25% to 50%).
4.  **A model reviewer that can only reject, with a closed list of safe categories.** RADAR's
    review agent approves only when every part of a change falls in a named safe category. This
    repository already has a closed category table with ceilings in code (ADR-0022); a "safe
    change" table is its mirror image.
5.  **Shadow verdicts on pull requests that still get human review.** GreenLight's ledger can mark
    any verdict as shadow, and a shadow verdict never approves. Reviewing every pull request that
    still goes to a person this way (which GreenLight's scan does not do today) pairs each verdict
    with that person's review: a side-by-side label at no extra cost.
6.  **A delay and a withdrawal.** RADAR lands approved bot diffs after a delay a person can use to
    reject. GreenLight has no delay, but withdraws its approval when a later verdict says no, and
    its merge guard checks the exact head commit. Both bound the damage of a wrong approval
    without needing a better model.
7.  **A reverted change loses its path for good.** GreenLight drops a reverted pull request from
    every path permanently; RADAR pauses a source after an incident. Deterministic tripwires do
    not wait for a refit.
8.  **Replay every change to a learned part before it merges.** GreenLight replays a sample of
    past decisions under the old and new policy and posts the comparison on the pull request;
    OpenAI's team replays new thresholds against history weekly. That is the refit pull request
    the author asked for. A readable score table replays exactly; a model reviewer needs several
    runs per pull request because its verdicts vary.
9.  **Measure what Meta could not.** Meta's safety numbers compare chosen changes with unchosen
    ones. A small random holdout of eligible pull requests that still go to a person gives a fair
    comparison, at a cost this team can set.
10. **Know what does not transfer.** Meta has staged rollout, fast rollback, years of labelled
    incidents and a score in production before it gated anything. This team has none of those
    yet. RADAR's thresholds and safety ratios are not evidence for this team's repositories.
11. **Run the judging outside the pull request, and split privileges.** GreenLight's scan and
    review run from a scheduled job and a dispatched workflow on code the pull request cannot
    change; the model job can only read; a separate job holds the credentials that approve. That
    answers the brief's B3 (a pull request writing its own evidence) for the learned stages.
12. **Strip the pull request's own AI instructions before a model reads it.** This applies to this
    repository's model lane today, not only to a future reviewer.
13. **Let the ledger, not a label or comment, carry authority.** GreenLight's merge guard reads
    only the ledger row for the exact head commit. This is one answer to the design's Q7 (how a
    record is shown to be genuine): only one job holds the credential that writes the ledger.
