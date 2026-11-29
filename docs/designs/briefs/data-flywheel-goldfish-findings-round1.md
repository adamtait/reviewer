<!-- SPDX-License-Identifier: MIT -->
# Data flywheel: reviewer findings, round 1

* **Author:** adamtait
* **Date:** 2026-11-28
* **Status:** Raw findings from the round 1 brainstorm, grouped by lens. Input to
  [`data-flywheel-concepts_brief.md`](data-flywheel-concepts_brief.md).
* **Read against:** `risk-merge/10-baseline` (pull request #41).

## Reviewer Status

| Reviewer | Role | Status | Blocker | Major | Nit | Total |
| --- | --- | --- | --- | --- | --- | --- |
| `egm-design` | Skeptical Architect Brainstormer | completed | 3 | 21 | 3 | 27 |
| `egm-codebase-details` | Codebase Accuracy Brainstormer | completed | 1 | 14 | 1 | 16 |
| `egm-zoom-out` | Simplicity and Scope Brainstormer | completed | 2 | 12 | 3 | 17 |
| `egm-comprehension` | Naive Reader Brainstormer | completed | 3 | 18 | 1 | 22 |
| `egm-implementation-readiness` | Implementation Readiness Brainstormer | completed | 5 | 18 | 2 | 25 |
| `egm-structural` | Structural Integrity Brainstormer | completed | 3 | 18 | 3 | 24 |
| `egm-inventive-catalyst` | Inventive Catalyst Brainstormer | completed | 3 | 16 | 1 | 20 |
| **All** | | 7 of 7 completed | **20** | **117** | **14** | **151** |

Every reviewer returned a full report on the first attempt. None was retried.

## How to read this file

* Findings are listed by lens, in the order and with the severity each reviewer gave. They are
  deduplicated only within a lens. The same point raised by two lenses appears twice; the brief
  merges them.
* IDs (DES-1, CB-1, ZO-1, CO-1, IR-1, ST-1, IC-1) are added here so the brief can point at a
  finding. Counts above count each numbered finding once, including findings that bundle several
  small points.
* Paths are relative to the repository root. `hypothesis` means
  `docs/designs/briefs/data-flywheel-hypothesis.md`, `inventory` means
  `docs/designs/briefs/data-flywheel-inventory.md`, `design` means
  `docs/designs/risk-gated-merge.md`, and `baseline` means
  `docs/designs/trials/risk-gated-merge-baseline.md`.
* "Unverified" marks GitHub or Google Cloud behaviour that no reviewer checked. Claims about
  public papers and datasets rest on the inventory's summaries; no reviewer could open them.
* The synthesizer re-read these citations and found them as stated: `cmd/reviewer/riskcmd.go:102`
  and `:319` (the history window starts from the run's clock), `riskcmd.go:296-316` (the history
  cap does not hold the label), `design:599-601` (gate import allowlist), `design:902` ("No model
  call happens anywhere on the merge path"), `deploy/gcp/main.tf:151-152`
  (`deletion_protection = false`), `internal/reporters/risk.go:27` (`NoLabelSentence`) and
  `cmd/reviewer/outcomes.go:388` (only `Type == "Bot"` is excluded from human reviews).

---

## egm-design (Skeptical Architect Brainstormer)

Read in full: both briefs, the design, the baseline, the 14 ADRs, `internal/risk`, `riskcmd.go`,
`internal/reporters/risk.go`, `fingerprint.go`, `obs/log.go`, `deploy/gcp/*`, `action.yml`. Read
in part: `outcomes.go`, `metrics.go`, `laneb`, other reporters, `router.go`.

### DES-1. No trustworthy way to get the score into `merge-gate` (Blocker)

* **Dimension:** trust boundary.
* **Challenge:** the hypothesis never says how the gate obtains the score. Each option breaks
  something. (a) The pull request's own risk or review job computes it: that job's definition is
  the pull request's workflow file (ADR-0035:58-59), and the review step runs the repository's own
  analyzers from the pull request's checkout (`action.yml:98-114`; ADR-0018:19-20), so the pull
  request can forge it. (b) The collector computes it and the gate reads the store: the store and
  the collector's identity become merge inputs, the gate needs a cloud credential, and the score
  lags each push by up to one schedule interval. (c) The gate computes it: the import allowlist
  (`design:600-601`) must widen to `internal/risk`, `codeowners`, `scip` and `scipfetch`, and reach
  downloads an index of up to 128 MiB (`riskcmd.go:43`) inside a 60-second budget
  (`design:915-916`).
* **Next step:** option (c), restricted. Features from the GitHub API and base-branch files only;
  no reach. Widen the allowlist only to pure packages (`internal/risk`, `internal/codeowners`).
  The model is a small coefficient table in a base-branch policy file, read by SHA. Extend G9 so a
  pass is bound to the model file's SHA, and have G11 name the model version. The store is never
  on the merge path.

### DES-2. Scheduled refits change what merges without a reviewed change (Blocker)

* **Dimension:** decision governance.
* **Challenge:** part 5's refits reverse Alt-15's "a policy change should be a reviewed pull
  request" (`design:846-848`), G9's binding of a pass to one policy commit (`:156`), and Alt-14's
  "a review release never changes what can merge" (`:838-839`) if the starting model ships in the
  binary. Training has no stated home; its output reaching each repository needs a
  cross-repository write credential, which Alt-5 and Alt-6 avoid.
* **Next step:** a refit produces a file and its held-out report and lands as a reviewed pull
  request in each repository, opened by that repository's own scheduled job with its own token
  (unverified whether pull requests opened with `GITHUB_TOKEN` trigger CI). The starting model is
  copied into the repository at install and reviewed there; the gate never reads it from the
  binary.

### DES-3. "May raise risk and never lower it" cannot be enforced in a fitted model (Major)

* **Dimension:** features the author controls.
* **Challenge:** sign constraints do not help, because absence lowers the score. Agents control
  size (by splitting pull requests; F4 is not only "counted by GitHub"), whether a model-lane
  finding fires (the diff can carry instructions, and the ADR-0023 judge reads the diff), titles
  and branches (F8, which also set the next pull request's L4), and CI content.
* **Next step:** score only Base features. Author-produced signals act only as fail-closed veto
  rules outside the score. Keep a feature registry in code tagging each feature Base, Author,
  Reviewer or After, guarded by a test, as ADR-0022 does for categories. The trainer refuses
  Author features for eligibility.

### DES-4. CI cannot be uploaded by the review and risk jobs; the risk record can be recomputed (Major)

* **Dimension:** data capture path.
* **Challenge:** those jobs run alongside CI, so other checks have not finished. The deterministic
  risk record is recomputable because `risk.Compute` is pure (`internal/risk/signals.go:87-88`),
  but two defects get in the way: the history window is measured from wall-clock time
  (`riskcmd.go:102`, `:319`), so recomputing an old pull request silently drops `risk/history`
  and skews training against live scoring; and reach depends on index artifacts that expire.
* **Next step:** the collector reads CI from the check-runs and workflow-runs API within
  retention. Measure the history window back from the merge-base commit time, and record "not
  computable" rather than absent. Only F6 and F7 then need run-time capture, and they are Author
  tier.

### DES-5. Risk labels read from the pull request, and two definitions of "revert" (Major)

* **Dimension:** integrity of features and labels.
* **Challenge:** `reviewer outcomes` reads `risk/` labels from the pull request's current labels
  (`outcomes.go:307-311`); anyone with triage access can set them (ADR-0035:55-57) and they can
  change after merge. `risk/history` counts only subjects starting `Revert "` (`riskcmd.go:327`);
  the outcome label also counts `Revert #N` (`outcomes.go:466-470`).
* **Next step:** read the tool's own hidden list (`internal/reporters/risk.go:117`, trusted by
  login as `riskcmd.go:494` does) or recompute. Give the feature and the label one shared revert
  definition.

### DES-6. Changing the comment marker breaks older binaries; one brief claim is wrong (Nit)

* **Dimension:** compatibility.
* **Challenge:** adding confidence or lane to the marker stops the regex at `fingerprint.go:53`
  from matching; older pinned binaries stop recognising their own comments (ADR-0016: the format is
  frozen). Separately, medium and low are already visible in the summary text
  (`internal/reporters/summary.go:64`), once per rule group, and `--reporter rdjson` already emits
  lane and confidence (`internal/reporters/rdjson.go:107-111`).
* **Next step:** put the prediction log in a separate hidden line whose tag is not hex. Correct
  the brief.

### DES-7. The labels measure "bad despite review", not "bad if unreviewed" (Blocker for authority)

* **Dimension:** what the label measures.
* **Challenge:** the team's history is fully reviewed (`design:12-13`); the 8 pilot repositories
  are unreviewed but not the team's (`baseline:28-32`); pull requests in shadow mode are reviewed
  too. Post-merge outcomes therefore understate the unreviewed rate.
* **Next step:** define "bad if unreviewed" as a post-merge negative outcome OR an audited,
  substantive change caught in review (L7), collected from reviewers who cannot see the score.

### DES-8. Shown shadow numbers contaminate the labels (Major)

* **Dimension:** label contamination.
* **Challenge:** part 6 shows the numbers on every pull request; part 7 needs reviewers not told
  the score. A low number contradicts G2, `internal/reporters/risk.go:27`, and ADR-0035's rejected
  alternative ("a number invites reading a low one as safe", `:71-72`). Risk labels already steer
  reviewers (inventory L7), so L6 to L9 trained against F1 is circular.
* **Next step:** in shadow, record the numbers in the store and do not display them. Assign the
  random holdout by a keyed hash so neither author nor reviewer can predict it. Use reviewer labels
  only from pull requests where the score was hidden.

### DES-9. The miss-rate target means nothing until "failure" is defined (Major)

* **Dimension:** definition of failure.
* **Challenge:** pilot base rates are 0.2% reverted (1 of 467) and 17% `hotfixed` (about 12% if
  the pre-screen's 70% holds). Under "revert only" almost any class passes a 1% target; under
  `hotfixed` a 1% class must be about 12 times cleaner than baseline. `hotfixed` ranges from 0% to
  26% across the pilot repositories (`baseline:38-45`), so a starting or pooled model would be off
  by large factors in individual repositories.
* **Next step:** Q6 fixes the failure definition and its audit before the target. The brief shows
  the sample size each definition needs.

### DES-10. At these volumes, ordered rules beat a classifier (Major)

* **Dimension:** approach.
* **Challenge:** a rule class has no fitted parameters, so every labelled case can be test data.
  A learned score needs a separate training set and a fresh test set after every refit; reusing a
  test set voids the Learn-then-Test guarantee. With about 300 clean cases for 1% (Alt-20), 100
  pull requests a week and about 30% eligible gives one test in about 10 weeks; at 10 a week it
  takes years. A 10-to-20-events-per-feature rule of thumb at a 1% positive rate means 10,000 to
  20,000 pull requests for 10 features.
* **Next step:** (1) rule classes measured against the dataset; (2) a few-feature score that only
  orders the human queue; (3) the score as one predicate inside a rule class, as in Meta's chain
  (per inventory summary), only after that class's bound passes.

### DES-11. The error bound's assumptions break here (Major)

* **Dimension:** assumptions behind the bound.
* **Challenge:** Learn-then-Test and conformal bounds assume independent, alike cases. Bursts from
  one agent session correlate errors; agent model or prompt upgrades shift the distribution; agents
  adapt to whatever gets auto-merged. The agent's version is not recorded (C1 has only the agent).
* **Next step:** cluster cases by session to get an effective sample size; record the agent
  version; have the gate turn a class off by itself by checking GitHub at decision time for reverts
  or hotfixes of pull requests the class merged in the last N days, failing closed, with no new
  credential.

### DES-12. Inventory gaps and mis-ranking (Major)

* **Dimension:** inventory completeness and ranking.
* **Challenge:** missing: right-censoring (`outcomes` counts `WindowOpen`, `outcomes.go:196-198`,
  but nothing says training excludes these); exposure (time to deploy, which deploy, feature flag);
  repository-level covariates for pooling; the gate's G11 records (the denominator for escapes);
  agent version; reverted-then-relanded changes; the repository's immutable ID as key.
  Mis-ranked: deploys and incidents (4th) should rank first with CI, since every day without them
  loses L1; the prediction log (1st) is mostly recomputable (DES-4) or Author tier. Not
  trustworthy: L4 depends on the next pull request's title and branch, written by agents with
  conventional `fix(...)` titles (`baseline:71-73`), and shares a source with F8.
* **Next step:** add the rows; move deploys, incidents and CI to the top; demote the prediction
  log.

### DES-13. "Confidence" is taken, and two numbers mean two thresholds (Nit)

* **Dimension:** naming and model shape.
* **Challenge:** "confidence" already means a finding's placement level (ADR-0017, ADR-0022).
* **Next step:** rename it, as the design renamed "category" to "merge class" (`design:219-221`).
  Better, replace both numbers with one conservative number (the upper bound on risk given the
  evidence) and make missing evidence a hard "not eligible" (G10), so there is one threshold to
  test.

### DES-14. The workspace project is an unsafe home (Major)

* **Dimension:** where the store lives.
* **Challenge:** the workspace takes traffic from anyone with the invoker check off
  (`deploy/gcp/main.tf:144-149`). Its deployers hold Owner or Storage Admin
  (`deploy/gcp/README.md:35-38`) and would likely inherit read access to any bucket (unverified).
  "The workspace service account cannot read it" (`main.tf:78-79`) is the narrow property, not the
  one that matters. The workspace "may be destroyed and created again" (`main.tf:150-152`). The
  usage-data argument is weak: the inventory ranks usage 7th.
* **Next step:** a separate project on the same billing account; at minimum a separate Terraform
  root and state, deletion protection, a bucket retention policy, and access for named groups.

### DES-15. Who can write rows, and poisoning (Major)

* **Dimension:** writers.
* **Challenge:** with one bucket and no per-repository prefix, one repository's collector can
  write rows claiming to be another's. A same-repository pull request can add `id-token: write` to
  its own workflow (unverified).
* **Next step:** pin the identity condition to the repository, default-branch ref, `schedule`
  event and workflow path (claim names unverified). Create-only writes under each repository's
  prefix; the trainer takes the repository from the enforced path, never from row contents. Bind
  each artifact to run metadata (head SHA, event, workflow path), parse it against a strict schema
  within size limits (reuse `scipfetch.Unzip`'s limits), data-only formats. Train only on the head
  that was merged.

### DES-16. Personal data (Major)

* **Dimension:** privacy.
* **Challenge:** the store would hold who approved, how fast, who resolved threads; F3, which for
  people is a per-engineer defect rate; `Co-authored-by` emails; possibly workspace request logs
  (`internal/workspace/obs/log.go:23-31`).
* **Next step:** pseudonymise logins with a hash keyed by an organisation-held secret; keep a role
  (human, agent, bot), not an identity; drop emails; F3 for agents only; set retention; no
  workspace logs in v1; name a data owner per organisation.

### DES-17. Installs outside this team (Major)

* **Dimension:** distribution.
* **Challenge:** A1 assumes every organisation has a cloud project, and means nothing is learned
  across organisations, so a small organisation's flywheel barely turns.
* **Next step:** define the store as a versioned append-only file format with pluggable backends
  (local directory, Cloud Storage, other object stores). No query service is needed at this
  volume. Make day-one value independent of the store: release record, rule classes, queue
  ordering.

### DES-18. Collector outages lose data that cannot be backfilled (Major)

* **Dimension:** operations.
* **Challenge:** CI records and artifacts expire after 90 days. Scheduled workflows can be delayed
  or disabled in inactive repositories (unverified), and low-volume repositories are the inactive
  ones. ADR-0008's "someone to page" returns.
* **Next step:** alert on the age of each repository's last successful write; idempotent,
  resumable runs; a catch-up mode that copies everything still within retention.

### DES-19. GitHub API quota for backfill and for gate re-evaluation (Major)

* **Dimension:** cost and quota.
* **Challenge:** a year at top volume is about 5,200 pull requests × about 15 calls plus blame and
  lookups, roughly 80,000 calls (`outcomes` caps lookups at 200 per run, `outcomes.go:644`). At
  about 1,000 calls an hour for `GITHUB_TOKEN` (unverified) that is 3 to 4 days, likely over a
  job's limit (unverified); `outcomes` stops at a rate limit and cannot resume. The gate makes
  about 6 calls today (`design:913-914`); live features add up to 20 history calls plus the index;
  each merge re-evaluates every open pull request: 30 open × 30 calls × 100 merges a week is about
  90,000 calls a week.
* **Next step:** checkpointed backfill; order the chain cheapest first; compute the score only for
  pull requests that passed the rule predicates with green CI; keep reach out of the gate.

### DES-20. Storage and compute are not the constraint (Nit)

* **Dimension:** cost.
* **Challenge:** about 50 to 200 KB per pull request, about 1 GB a year per repository at top
  volume; training on 10,000 to 100,000 rows fits in a CI job.
* **Next step:** do not store source or diffs (ADR-0030); fetch again by SHA. Write one object per
  run and compact periodically. Human audit time is the constraint.

### DES-21. Model-token cost, and a model reviewer on the merge path (Major)

* **Dimension:** cost; recorded decisions.
* **Challenge:** an LLM judge for L4 costs about 17 pairs a week per repository × about 20,000
  tokens, about 350,000 tokens a week. A Meta-style model reviewer on the merge path contradicts
  `design:902` and would run on every re-evaluation. DRS-OSS (per inventory summary) needs a GPU
  model server (ADR-0008, Alt-8), scores author text (Alt-3), and was trained on fix-traced labels
  that are about half wrong.
* **Next step:** cap and cache the judge by pair. If a model reviewer is adopted, run it once on
  the final head after all deterministic checks, cache by SHA, fail closed, and record a superseding
  decision. Use DRS-OSS only as an offline baseline.

### DES-22. Running cost is people's time (Major)

* **Dimension:** cost.
* **Challenge:** part 3's 30-item audit per label and per repository (base rates differ); G5b's
  weekly sample of 5 reaches 300 cases only after 60 weeks; part 7's holdout costs review time.
  A5 carries the most weight and has no number.
* **Next step:** state the audit budget in hours a week and derive how fast evidence can build.

### DES-23. The release record should ship first, from GitHub's own records (Major, do first)

* **Dimension:** smallest useful version.
* **Challenge:** no incident label exists until something records deploys and events.
* **Next step:** deploys: the team's deploy workflow names a GitHub environment, which creates
  deployment records (unverified on team repositories). A read-only `reviewer release` command
  takes a deployment, tag or SHA range and lists its pull requests via `PullRequestsForCommit`
  (`outcomes.go:110`), with risk labels from the tool's comment and how each merged; `--window`
  lists deploys in an incident window. Rollback: a workflow template dispatches the team's deploy
  workflow at an earlier ref, which shows as the SHA going backwards. Incidents: a labelled issue
  form (deploy, release or SHA; start; severity). This keeps ADR-0008 and ADR-0016, `reviewer`
  holds no deploy credential (ADR-0018), and L1 starts on day one.

### DES-24. A small service reverses ADR-0008 further than the workspace did (Major)

* **Dimension:** architecture.
* **Challenge:** a public endpoint that accepts writes and keeps state; forged events become forged
  labels in the strongest tier.
* **Next step:** justify it only if senders cannot hold a GitHub token, incidents span
  repositories, or events arrive faster than issues can carry. If built: workload-identity
  authentication, append-only rows tagged with the sender, threshold events not metric streams.
  Prefer "both" in this form: GitHub is where events are written; the collector copies them into
  the store for joins.

### DES-25. Attributing an event to one pull request (Major)

* **Dimension:** attribution.
* **Challenge:** a deploy can hold several pull requests.
* **Next step:** use deploy cadence: unreviewed merges deploy alone, or the record flags deploys
  holding exactly one unreviewed pull request. Otherwise the suspects are the pull requests in
  the range that touched the affected service's paths. Record attribution as a separate event with
  its source (person, revert or fix link, rollback). Train only on attributed events. Key the
  deploy on SHA plus environment, not tag.

### DES-26. The rollback command (Major)

* **Dimension:** release record.
* **Challenge:** "previous good" is undefined with no history.
* **Next step:** define it as the previous successful deployment with no linked open incident.
  Implement rollback as dispatching the team's workflow (needs `actions: write`, unverified) so
  `reviewer` stays read-only. Before a rollback, flag `risk/data` pull requests in the range, since
  migrations make rollback unsafe.

### DES-27. Reversals not yet listed (Major)

* **Dimension:** recorded decisions.
* **Challenge:** ADR-0016 (its revisit clause allows a read-only cache, not a new source of truth,
  `:59-61`); ADR-0024 (no database; L6 reverses "do not ask for feedback"); ADR-0035 (its revisit
  trigger fires, `:85-87`); G2 (a low number says "safe"); `design:902` if a model reviewer sits on
  the merge path; ADR-0022 if per-finding confidence is tuned automatically.
* **Next step:** a superseding ADR for each before any code.

**Other points from this lens (not counted).** Before any authority: failure defined and audited
at 90% on 30 items; test data collected with the score hidden and never used to fit; one test per
model version; upper bound below target (about 3 ÷ target clean cases); Q4 and Q7 answered; kill
switch, self-trip rule and G8's 4-week agreement check in place; random audit share after go-live
with the first escape turning the class off. Smallest first steps: release record (2 to 3 pull
requests), collector of expiring CI and merged-pull-request snapshots with the history fix (3 to 5),
rule classes measured against the data. Training, evaluation and gate integration add 4 to 6, the
gate part blocked on Q4.

---

## egm-codebase-details (Codebase Accuracy Brainstormer)

Read: the persona, both briefs, the design, the baseline, the 14 ADRs, the listed code, and
`pkg/finding`, `internal/ghclient`, `internal/config`, `cmd/reviewer/run.go`, the installer
templates, the workspace gateway and `docs/workspace.md`.

### Claim check (verdicts, not counted as findings)

| # | Claim in the briefs | Verdict | Evidence |
| --- | --- | --- | --- |
| A1 | Nine labels from a closed list; five by path, four by fixed tests (40 files, 3 owner groups, 10 files, 180 days) | Correct | `internal/risk/labels.go:17-34`, `internal/risk/signals.go:15-23,120-131,140`, `riskcmd.go:35` |
| A2 | `risk/history` is a revert on a changed file in 180 days | Correct, with unstated limits: only subjects starting `Revert "`; at most the 20 most-changed existing files; window from the run's clock | `riskcmd.go:31-33,102,299-319,327` |
| A3 | `.review/risk.yaml` adds patterns to the five path labels only | Correct | `internal/risk/riskmap.go:86-151` |
| A4 | "Everything that decides a label is read from the merge base" | Partly wrong: file list and patch come from the pull request; the history window uses the clock; the history cap ranks files by the pull request's own change counts | `riskcmd.go:175-188,306-319,386` |
| A5 | Confidence high/medium/low; high inline, rest in summary | Correct | `pkg/finding/finding.go:29-37`, `internal/reporters/github.go:159-168` |
| A6 | Eight model-lane categories, four capped at medium | Correct | `internal/laneb/categories.go:39-82` |
| A7 | A second pass removes candidates it can disprove | Correct; on by default, keeps everything if it fails; the model lane itself is off by default | `internal/laneb/invalidate.go:54-66,85-100`, `internal/config/config.go:138,140` |
| A8 | `metrics` row | Correct; `summarised` counts only markers in the current summary, which is rewritten each push | `metrics.go:94-125,156-167`, `summary.go:96-139` |
| A9 | `outcomes` row | Correct | `outcomes.go:113-130,1126-1195,1242-1280` |
| A10 | Workspace log line contents | Partly wrong: also request_id, method, status, label; pull request number only on `pull_view` and `question`; extra event lines (`navigation_reported_wrong` with a path; `model_call` and `question_not_sent` with user, commit, model, tokens, withheld paths) | `obs/log.go:82-91,115-125`, `api/pulls.go:101`, `api/assistant.go:83`, `api/nav.go:174-178`, `gateway/gateway.go:273,415,453` |
| A11 | The log "says which ... files ... a person requested" | Wrong about files: `file`, `definition` and `references` lines carry no path | `api/source.go:81-98`, `api/nav.go:85-126`, `obs/log.go:23-32` |
| A12 | Dropped candidates "leave no trace" | Partly wrong: counts and unknown category ids reach the job log; the dropped findings and reasons are discarded | `run.go:111-114`, `invalidate.go:85-113`, `laneb/review.go:138-142` |
| A13 | "`medium` and `low` cannot be told apart" | Partly wrong: the summary prints the confidence per rule group from its first finding; wrong only for mixed groups. Severity and lane are never shown | `summary.go:64`, `github.go:208-230` |
| A14 | "The hidden list names labels only" | True and worse: it holds the labels the tool owns, including held ones, and omits a matching label a person set | `reporters/risk.go:44-48,106-110`, `riskcmd.go:529-596` |
| A15 | The workspace does not read the risk record or findings | Correct | `api/router.go:76-91` |
| A16 | The workspace account reads only its own secrets | Correct for this Terraform; outside grants unverified | `main.tf:78-83,126-139` |
| A17 | "Cloud Logging already holds who opened which pull request" | The code would log it; no deployment is recorded and no query has run; unverified | `api/pulls.go:101`, `api/middleware.go:91-96`, `docs/workspace.md:328-329`, `README.md:234` |
| A18 | Inventory L8: `metrics` reads `isResolved` only | Wrong: also `isOutdated`; `resolvedBy` is not queried | `internal/ghclient/write.go:146-150`, `metrics.go:179-188` |
| A19 | Inventory F6: `--reporter rdjson` prints findings | True but not a log: no fingerprint; lane and confidence only for non-high or model-lane; one reporter per run | `rdjson.go:44-51,107-115`, `run.go:270-283`, `action.yml:33-36` |
| A20 | Inventory C4: versions not recorded | Correct | `reporters/risk.go:62-71`, `github.go:222-228` |
| A21 | F9 not collected; C2 reviewer type | F9 correct; C2 partly collected (review author type read, bots dropped) | `ghclient/client.go:41-70,147-150`, `outcomes.go:382-395` |
| A22 | No log retention; index artifact 90 days by default | No logging resource: correct. 90 days is GitHub default: unverified | `main.tf`, `review-index.yml.tmpl:51-55` |
| A23 | "Checked" GitHub fields (`resolvedBy`, `resolutionReason`, `REVIEW_DISMISSED_EVENT`, `HEAD_REF_FORCE_PUSHED_EVENT`, `run_attempt`, `userContentEdits`) | Unverified; `ghclient` reads none; the timeline read uses REST names | `client.go:338-352`, `stream.go:141-155` |

### CB-1. The prediction log would come from author-controlled jobs; F1's tier is wrong (Blocker)

* **Dimension:** data provenance and integrity.
* **Challenge:** both jobs run on `pull_request` from the pull request's own workflow file
  (`internal/installer/templates/review.yml.tmpl:14-18`; ADR-0018:24-26; ADR-0035:58-59;
  `design:939`). The review job runs the pull request's install command before `reviewer`
  (`review.yml.tmpl:41-47`), so pull request code can rewrite any file before upload.
  ADR-0030:20-21 already says "nothing a CI job produces can be taken as true". `findRiskComment`
  trusts any comment by the self login, which every workflow token posts as
  (`riskcmd.go:486-513`; `baseline:118`), so a pull request can post a forged risk comment and
  hidden list. An author can switch off `risk/history`: history is read for the 20 most-changed
  existing files, ranked by the pull request's own counts, and hitting the cap does not hold the
  label (`riskcmd.go:296-316`). Padding 20 other files pushes a recently reverted file out of the
  check without reaching `risk/wide` at 40 files. That breaks part 6's one-way rule.
* **Next step:** the collector computes F1 with `risk.Compute` (`signals.go:87-88`), after
  splitting the computing half of `riskJob.run` from the posting half (`riskcmd.go:132-235`) and
  passing a fixed time. Treat every artifact or comment from a `pull_request` run as Author tier;
  F6 and F7 may only raise risk. Make the history cap hold the label or set an "incomplete
  evidence" flag.

### CB-2. "Start with a year of history" does not hold against the code (Major)

* **Dimension:** backfill correctness.
* **Challenge:** `risk/history`'s window starts at `now - 180d` with `now` the run time
  (`riskcmd.go:102,319`), so it can never fire for pull requests merged more than 180 days ago (it
  does not leak future data, since commits are listed from the merge base, `client.go:469-471`).
  Reach needs an unexpired index for that exact merge base (`riskcmd.go:408-443`). L7 becomes
  `unknown` on a compare 404 or the 300-file cap (`outcomes.go:444-447,458-460`). Reverts are found
  only among pull requests merged in the same window (`outcomes.go:239-255,480-516`); the 14-day
  look-ahead is cut at the window's end and reported only as a total (`:283-285`); 200 commit
  lookups per run (`:644,771-774`); the run stops at the first read error with no resume
  (`:259-266`). Risk labels are read off the pull request at run time (`:307-311`). The CSV has no
  repository, head commit, merge commit, author, as-of time or window-open flag (`:1244-1246`), so
  rows cannot be keyed as part 1 says.
* **Next step:** a backfill mode that sets each pull request's evaluation time; overlapping
  windows and a resumable cursor; per-row `as_of`, `window_open` and commit columns; labels from
  the tool's hidden list; measure not-checked and unknown rates on one team repository first.

### CB-3. CI results cannot come from the review or risk jobs (Major)

* **Dimension:** design error.
* **Challenge:** the risk job "runs beside the review, not after it, so it has no `needs:`"
  (`review.yml.tmpl:83`). Both start while CI is still running and cannot see the base-branch
  build after merge (L3). `ghclient` has no check-run or status method; `WorkflowRun` has no
  `run_attempt` (`internal/ghclient/stream.go:141-155`).
* **Next step:** the scheduled collector reads checks for the head and `MergeCommitSHA`
  (`client.go:64-67`) on a cadence well inside retention (unverified); alert on lag.

### CB-4. Reuse gap for the prediction log (Major)

* **Dimension:** reuse.
* **Challenge:** `finding.Finding` already has JSON tags including the fingerprint
  (`pkg/finding/finding.go:53-82`), so a JSONL sink beside `--reporter github` is a small change in
  `run.go:270-283`. Dropped content is not available: `Invalidate` returns only what it kept
  (`invalidate.go:85-114`), the out-of-diff filter returns a count
  (`internal/sequencer/sequencer.go:72-73`), unknown categories become a warning
  (`laneb/review.go:138-142`). `risk.Record` lacks the held set (`riskcmd.go:163-172`) and
  structured warning codes. No version is stamped anywhere. The fingerprint is 6 hex characters
  (`fingerprint.go:23-26,106`) from the checked-out tree (`:127-141`), a temporary merge on
  `pull_request` runs (ADR-0034:21-23).
* **Next step:** add the file sink; make those functions return what they drop with a reason code;
  add the held set and warning codes; stamp binary version, risk-map hash, config hash, model and
  prompt ids, and `Trustworthy`, `Skipped`, `Timings` (`internal/reporters/reporter.go:20-45`); log
  `GITHUB_SHA` and the full digest.

### CB-5. L8 counts the tool's own resolutions and forged markers (Major)

* **Dimension:** label trust.
* **Challenge:** with `github.resolveStaleThreads` on, the tool resolves its own threads
  (`internal/reporters/resolve.go:12-65`; `config.go:121-123`), and `metrics` counts every resolved
  thread as accepted (`metrics.go:179-188`). Any workflow posts as the same identity and can add
  marker comments that `metrics` counts (`metrics.go:160-167,195-212`).
* **Next step:** query `resolvedBy` (not in `write.go:146-150`), sort resolvers into tool, author,
  other human or bot, and use L8 only when a human other than the author resolved it.

### CB-6. A feature and a label define "revert" differently (Major)

* **Dimension:** consistency.
* **Challenge:** `risk/history` counts `Revert "` only (`riskcmd.go:327`); `reverted` also accepts
  `Revert #N` (`outcomes.go:468-470,489-493`), a fix from the pilot (`baseline:69-70`) that the
  feature still misses.
* **Next step:** one shared revert detector, tested on the pilot's cases.

### CB-7. Store location and deploy tooling (Major)

* **Dimension:** operations.
* **Challenge:** `deploy.sh --destroy` destroys everything in its state (`deploy/gcp/deploy.sh:177-181`);
  `deletion_protection = false` because the service "holds nothing that is not read again from
  GitHub" (`main.tf:150-152`). Deployers need Owner or Storage Admin (`deploy/gcp/README.md:35-38`).
  Nothing for the store exists: no bucket, dataset, identities or workload identity pool;
  `deploy.sh` does not enable the BigQuery or token-exchange APIs.
* **Next step:** a separate Terraform root, preferably a separate project; deletion protection or
  a retention lock; versioning; no human writers; an append-only collector identity and a read
  identity for training.

### CB-8. A cloud client in the binary meets recorded decisions (Major)

* **Dimension:** dependencies.
* **Challenge:** `go.mod` has one dependency (`go.mod:5`). ADR-0028:27-31 requires the whole module
  graph to be inventoried. `TestNoEndpointsInTheSource` fails on any `http(s)://` literal outside
  tests (ADR-0004:29-30). The `ghclient` comment says "six calls" (`client.go:5-6`); there are about
  30.
* **Next step:** the binary writes JSONL only and the workflow uploads it with the provider's own
  tool; or a REST client with endpoints from configuration. Decide before building.

### CB-9. A score cannot simply be "a merge class inside `merge-gate`" (Major)

* **Dimension:** design fit.
* **Challenge:** the allowlist (`design:599-601`) and "no model call" (`:902`). A class passes
  "only if one enabled class allows every changed file" (`:655`): a path allowlist, not a
  threshold. The gate cannot trust pull request artifacts or comments (Q7 `:285-286`;
  `:681-683`). `cmd/merge-gate` and `internal/policy` do not exist yet.
* **Next step:** a score class is model weights plus feature code pinned at the base commit, with
  the policy naming the model hash; features from the base and the API only; F6 and F7 veto only;
  widen the allowlist explicitly; add the hash, feature vector and threshold to the G11 record.

### CB-10. Part 6 contradicts part 7, G2 and ADR-0035 (Major)

* **Dimension:** consistency.
* **Challenge:** the risk comment is visible to everyone (`internal/reporters/risk.go:57-111`), so
  a reviewer cannot be kept from a number placed there. ADR-0035:71-72 and `NoLabelSentence`
  (`risk.go:24-27`) forbid wording that implies safety; using the record in a merge decision
  triggers ADR-0035's revisit clause (`:85-87`). A visible score biases L7 and L9.
* **Next step:** keep shadow numbers in the store and job summary until the held-out test passes;
  record whether a reviewer could have seen the number.

### CB-11. Part 8 reverses decisions the brief does not list (Major)

* **Dimension:** recorded decisions.
* **Challenge:** a rollback that "redeploys" needs a write that starts a deploy. `Writer` has four
  verbs and "Nothing here can merge, approve, close, or push" (`internal/ghclient/write.go:13-28`;
  ADR-0018:32-33; design Non-Goals `:184-185`). `reviewer` always exits 0 (ADR-0009:26-34), but a
  rollback must fail loudly. An event API is a service that accepts writes (ADR-0008:24-29,43-44;
  Alt-8 `design:780-784`); the workspace has no database and makes no writes (ADR-0029:31-36), and
  its only sign-in is a pasted personal token plus a browser header check
  (`internal/workspace/api/middleware.go:71-92`; ADR-0032:33-38), so an error monitor cannot
  authenticate to it.
* **Next step:** list ADR-0008, Alt-8, ADR-0009, ADR-0016, ADR-0018 and ADR-0029/0032 as reversals;
  keep v1 GitHub-native and read-only.

### CB-12. Release record: what can be reused and what is missing (Major)

* **Dimension:** reuse.
* **Challenge:** reusable: `PullRequestsForCommit` (`client.go:354-372`), `MergeCommitSHA`,
  `findReverts`, fixes and blame (`outcomes.go:464-516,541-637,801-828`), workflow-run lookup and
  `Classify` (`stream.go:171-192`; `internal/scipfetch/scipfetch.go:37-51`), the workspace route
  table with its per-repository access test (`api/router.go:20-41`). Missing: listing releases,
  deployments and statuses; commits between two refs (`Compare` returns only the merge base,
  `stream.go:122`; `CompareFiles` at most 300 files, `client.go:374-395`); issues by label. A4
  conflates two things: releases give contents, not when, where or whether something deployed, and
  deploy runs expire (unverified).
* **Next step:** smallest version is a read-only listing per release range with the tool's own
  labels and outcomes; rollbacks recorded by the team's deploy workflow; attribution as its own
  row with a source.

### CB-13. Personal data in the store (Major)

* **Dimension:** privacy.
* **Challenge:** logins (authors, reviewers, mergers, workspace users, `obs/log.go:82`); names and
  emails from `Co-authored-by`; titles, descriptions, commit messages; file paths the secret scan
  withheld (`gateway.go:453`). `obs.Redactor` removes credentials only (`obs/redact.go:10-48`); no
  retention anywhere.
* **Next step:** classify every field; keyed hash per organisation for logins; no emails;
  retention per table; credential redaction on free text before storage.

### CB-14. The cost estimate omits new GitHub client work (Major)

* **Dimension:** cost.
* **Challenge:** new reads: check runs and statuses; releases and deployments; commits between refs;
  security alerts (L5); `merged_by`, `auto_merge`, additions and commits (`client.go:41-70`);
  `resolvedBy`; timeline actors (`client.go:338-345` reads name and time only); comment timestamps
  (`client.go:123-129`); `run_attempt` and actor. Each is a method, a test and a permissions review
  in a package whose purpose is that its token scopes can be read in one file (`client.go:5-10`).
* **Next step:** count these in the build estimate.

### CB-15. Observability gaps (Major)

* **Dimension:** operational debuggability.
* **Challenge:** only the risk comment links its run (`risk.go:68-70`). The collector's health
  figures are computed but only printed (`outcomes.go:185-199`). `deploy/gcp` has no monitoring.
* **Next step:** every prediction row carries repository, pull request, head and checked-out
  commits, run id and attempt, versions and hashes, `Trustworthy`, held labels, warning codes. The
  collector emits per-run health (read, unread, gap, hotfix-unchecked, window-open, cap hits,
  rate-limit stops) and alerts on lag against retention. Shadow scoring logs score, confidence,
  model hash, threshold and would-merge, with a weekly calibration table. The kill switch
  (`MERGE_GATE_CLASSES`, `design:676-679`) covers a score class. The release view works from
  GitHub alone when the store is down.

### CB-16. Smaller inaccuracies in the briefs (Nit)

* **Dimension:** accuracy.
* **Challenge:** L8 also reads `isOutdated`; the inventory names GraphQL events but the code reads
  the REST timeline; the `obs` package comment says "exactly one" line per request
  (`obs/log.go:6`) but event lines exist; the assistant logs per-call tokens and model
  (`docs/workspace.md:490-500`); ADR-0029, 0030, 0032 and 0034 are still Proposed.
* **Next step:** correct the briefs.

**Other points from this lens (not counted).** Reuse map: the collector as a `reviewer` subcommand
built on `measureOutcomes` (it lives in package `main`), `risk.Compute` and `scipfetch`, with
installer templates for the schedule; the prediction log from `finding.Finding`, `risk.Record` and
`reporters.Run`; nothing reusable for the store. Smallest first step: extend the `outcomes` CSV
(repository, head and merge commits, author and type, `merged_by`, `as_of`, `window_open`, the
tool's own labels), add a versioned JSONL sink, and do the 30-label audit.

---

## egm-zoom-out (Simplicity and Scope Brainstormer)

Read: the persona, both briefs, the design, the baseline, the 14 ADRs, `internal/risk`,
`internal/reporters/{risk,rdjson}.go`, `fingerprint.go`, `laneb/{categories,invalidate}.go`,
`obs/log.go`, `deploy/gcp/main.tf`, `action.yml`; parts of `riskcmd.go`, `outcomes.go`,
`metrics.go`, `flags.go`, `ghclient`, `router.go`, `README.md`.

### ZO-1. The miss-rate target and failure definition decide feasibility, and both are open (Blocker)

* **Dimension:** framing the problem.
* **Challenge:** with a severe label (revert, incident) at about 0.2% (`baseline:46`), merging
  everything already meets a 1% target in expectation; proving it needs about 300 clean cases
  holding about 0.6 expected reverts, so no model can show a gain. With a broad label (`hotfixed`
  at 17%, about 12% if the pre-screen holds), keeping 1% while merging half needs the held-back
  half to contain 96% of failures; the inventory's best published figure is 84.6% at Meta's scale
  (`inventory:145-148`, summary only). The rate of changed-after-review (L7) on a team repository
  is unknown, since all 467 pilot pull requests are `no-review`. The feasible middle is a small
  share accepted against a broad label, which rule classes already cover.
* **Next step:** a one-page target sheet before building: per label tier, the definition, target
  miss rate, share to accept, cases needed (about 3 ÷ target), weeks to reach at each volume, with
  base rates from one team repository. If the separation needed exceeds the evidence, take the
  learned model out of scope and tell the requester.

### ZO-2. Nothing rests on team data, and recent decisions are reversed without new evidence (Blocker)

* **Dimension:** evidence.
* **Challenge:** PR-60 has not run on a team repository and the 30-item audit is not done
  (`baseline:4-8,170-178`); `reviewer risk` has never run on a team repository's history; the
  workspace "has not yet been used by a team" (`README.md:234`). The concept reopens Alt-1, Alt-2,
  ADR-0016, ADR-0024 and a non-goal decided one to two days earlier; the reasons ("no labelled
  history", "miss rate cannot be shown at this volume", `design:709-728`) still hold. The only new
  fact is CI retention (unverified), which justifies capturing CI, not a model.
* **Next step:** step zero is finishing PR-60 on one team repository with the audit. Each reversal
  names the new fact behind it; where there is none, keep the old decision.

### ZO-3. Backfilled history measures the wrong counterfactual (Major)

* **Dimension:** evidence.
* **Challenge:** part 4 targets "if nobody reviews it"; every team pull request is reviewed, so a
  backfill fits outcomes after review and understates unreviewed risk by what review catches. Data
  on unreviewed merges only ever comes from the gate's own, selected merges.
* **Next step:** say history can only calibrate "changed after review OR failed after merge"; make
  L7 the main label for team repositories, audited first; drop the claim that a backfill calibrates
  the stated target.

### ZO-4. Four products in one concept, and the authority endpoint is blocked (Major)

* **Dimension:** YAGNI.
* **Challenge:** part 6 runs only inside `merge-gate`, a later stage gated on Q4 (`design:278-279`;
  A3), which has not been asked. Parts 1, 2, 4, 5 and 8 are each substantial and would be built
  before anything shows they are needed. One person runs the project for about ten users
  (ADR-0029:21-23).
* **Next step:** ask Q4 now. Cut v1 to ZO-10. Treat the model, the hosted store and the release
  service as later stages, each with its own trigger.

### ZO-5. The starting model from public data earns nothing (Major)

* **Dimension:** YAGNI.
* **Challenge:** it cannot have authority (that needs local held-out data); its only use is a
  shadow display, which the risk record already covers. Cross-project transfer is unreliable
  (Kamei; summary); ApacheJIT is human Java with labels about half wrong; AIDev has no post-merge
  outcome; few features "mean the same thing in every repository". It adds a training pipeline,
  model files and versioning to releases.
* **Next step:** drop it. "Works on install" means risk labels plus rule classes; "improves over
  time" means changing rules on evidence, as ADR-0024 does. A fitted model comes later only if it
  beats the rules.

### ZO-6. The confidence number duplicates a rule already designed (Major)

* **Dimension:** code minimisation.
* **Challenge:** "how much of the expected evidence was present" is G10 (missing evidence means
  not eligible, `design:158-160`), and the risk record already tracks missing inputs as `Warnings`
  and held labels (`signals.go:116-147`, `riskcmd.go:163-213`). "Seen pull requests like it" is a
  second, out-of-distribution model.
* **Next step:** replace it with a fail-closed yes/no, "every input was computed". Drop the novelty
  half unless a later model needs it.

### ZO-7. Showing shadow numbers contaminates the labels (Major)

* **Dimension:** risk.
* **Challenge:** ADR-0035 rejected a score because "a number invites reading a low one as safe"
  (`:71-72`); a label already "steers where that person looks" (`inventory:43`). A visible score
  biases L7, the main label.
* **Next step:** shadow means silent: job summary or store, never the pull request, until a class
  has authority.

### ZO-8. Most of "collect first" can be rebuilt, so the ranking is wrong (Major)

* **Dimension:** reuse.
* **Challenge:** the risk record is a pure function (`signals.go:87`) of merge-base inputs
  (`riskcmd.go:190-213`) with an injectable `now` (`riskcmd.go:125,319-322`), so labels for past
  pull requests can be rebuilt with a pinned binary and `now` set to the pull request's time;
  reach is the exception (unverified whether `pr.Base.SHA` on a merged pull request is the original
  merge base). C3 can be rebuilt the same way. The artifact path is the main forgery route and
  carries data that is recomputable or veto-only. Truly perishable: CI (90 days, unverified),
  post-deploy events, holdback and audit labels. Missing: the cost of one review and of one miss
  (time to detect, revert, redeploy), and review effort per pull request. F3's per-person track
  record is a privacy and HR liability.
* **Next step:** re-rank: (1) CI at head and merge commit; (2) holdback and audit labels once a
  gate exists; (3) post-deploy events. Move the prediction log to "recompute on demand". Leave
  F6/F7 out of v1. Keep track records for bot identities only.

### ZO-9. Weigh the alternatives against rule classes, not against nothing (Major)

* **Dimension:** contrarian.
* **Challenge:** rule classes are an explainable low-risk classifier with fewer free parameters,
  no retraining, and Alt-3 trivially true; a learned model needs per-feature monotone constraints
  and size is author-controlled. Learn-then-Test is a method, not an alternative. Meta's chain is
  already the `merge-gate` decision (`design:634-657`); the score is slot four. DRS-OSS scores
  author text (Alt-3) and needs an 8-billion-parameter server. Queue ordering at dozens a week is
  YAGNI.
* **Next step:** before authority, per class or score: failure and target written first (G12);
  label audited at 90% on 30; time-split held-out set from team repositories; the Learn-then-Test
  bound met; G7 and G8 passed; holdback live. A score must accept more pull requests than the best
  rule class on the same held-out set at the same bounded miss rate, or keep the rule.

### ZO-10. The collector is `reviewer outcomes` with more columns; that is the first step (Major)

* **Dimension:** reuse.
* **Challenge:** `outcomes` already reads reviews, timeline, files, blame and reverts and writes one
  row per pull request (`outcomes.go:1244-1246`); its per-label table joins only approval time
  (`:1139-1169`). Base-branch CI can be read with `ListWorkflowRuns` (`stream.go:177`).
* **Next step:** step 0: finish PR-60. Step 1, one pull request: `outcomes` gains rebuilt risk
  labels (reach "not available"), each label's outcome and changed-after-review rates, candidate
  rule-class columns, and the CI conclusion at the merge commit. Step 2: a weekly workflow template
  that saves the CSV durably. Then decide whether any class reaches the target.

### ZO-11. Build the release record from GitHub's own records, with no rollback in `reviewer` (Major)

* **Dimension:** scope and architecture.
* **Challenge:** a rollback command in `reviewer` contradicts ADR-0018:32-33. A service adds a
  public write endpoint, authentication, storage and on-call, and reverses ADR-0008 again; "both"
  creates two sources of truth (ADR-0024:92-93).
* **Next step:** deploys name a GitHub environment (unverified); rollback is a `workflow_dispatch`
  "redeploy tag X" input in the team's own workflow. A read-only `reviewer outcomes --release <tag>`
  or sibling lists the release's pull requests with labels, unreviewed flag and outcome so far,
  reusing `PullRequestsForCommit` (`client.go:362`) and `ListCommits` (`client.go:469`).
  Incidents are labelled issues with a form. Other systems post through GitHub's issues and
  deployment-status APIs (unverified). Do not automate attribution: strong label from a person or a
  revert or fix link; weak "shipped in a deploy that had an incident" kept separate. Deploy per
  merge or in small batches.

### ZO-12. The store is too big for the data, and tied to a trial (Major)

* **Dimension:** YAGNI.
* **Challenge:** 100 pull requests a week is about 5,200 rows per repository per year;
  ADR-0016's revisit rule says "a read-only cache is then the answer" (`:57-61`). The workspace is
  Proposed and on trial with two feedback weeks that can stop it (ADR-0029), with
  `deletion_protection = false` (`main.tf:150-152`). A store that needs a cloud project gives
  nothing to an organisation without one.
* **Next step:** a bucket of weekly CSV or JSONL objects written by one scheduled default-branch
  job; nothing from a pull request's workflow in v1; no query dataset until a query is slow; no
  training identity until a model exists; a project whose lifetime does not depend on the trial;
  the store optional.

### ZO-13. Per-repository recalibration cannot work at low volume (Major)

* **Dimension:** distribution.
* **Challenge:** 5 pull requests a week with half accepted needs about 120 weeks to reach 300
  cases. Borrowing means a hierarchical model whose bound holds for the pool, not the repository.
* **Next step:** decide each class at organisation level from pooled evidence; customise per
  repository through existing configuration (`.review/risk.yaml`, `.review/merge-policy.yaml`;
  Alt-15); fit no per-repository parameters.

### ZO-14. The cheaper alternative is under-weighted: make a bad merge cheaper (Major)

* **Dimension:** alternatives.
* **Challenge:** "the only recovery from a bad merge is a revert and another deploy"
  (`design:14-15`). A cheaper miss loosens the acceptable miss rate, which changes ZO-1's
  arithmetic more than any model; Meta's results rest on canary deploys and fast rollback
  (inventory summary).
* **Next step:** treat staged deploys and one-step rollback as a peer track to rule classes, ahead
  of model work.

### ZO-15. Do not collect workspace use (Nit)

* **Dimension:** YAGNI; privacy.
* **Challenge:** the log shows attention, not judgement, has no users yet, carries logins
  (`obs/log.go:82-90`), and has no retention set.
* **Next step:** leave it out of the flywheel.

### ZO-16. Capturing F7 needs model-lane changes for a veto-only feature (Nit)

* **Dimension:** YAGNI.
* **Challenge:** the disproof pass only counts drops (`invalidate.go:97-112`); rdjson carries lane
  and confidence (`rdjson.go:107-115`); the action takes one reporter (`action.yml:33-36`,
  `flags.go:169`).
* **Next step:** leave F6 and F7 out of v1.

### ZO-17. Part 7's holdback is a permanent review cost (Nit)

* **Dimension:** cost model.
* **Challenge:** a random share always goes to a person and unreviewed merges are audited forever.
* **Next step:** show it in the cost estimate. Use L7 on the holdback set as the human label
  instead of a separate request, which ADR-0024 says nobody grants twice; L6 then becomes mostly
  unnecessary.

**Other points from this lens (not counted).** Full build: Terraform, collector, artifact paths,
training pipeline and packaging, calibration harness, shadow display, holdback, release service,
API and rollback, on top of PR-61 to PR-66. Minimal path: one or two pull requests on existing code,
one workflow template, GitHub conventions for releases and incidents, one read-only report.

---

## egm-comprehension (Naive Reader Brainstormer)

Read every supplied file. Paraphrase test: parts 1, 2, 3, 5 and 7 can be restated; parts 4 (what
confidence is, how two numbers make one decision), 6 (how a score reaches the gate) and 8 (deploy
versus release, "previous good", the API contract) cannot.

### CO-1. Shadow display conflicts with blind review and with ADR-0035 (Blocker)

* **Dimension:** internal contradiction; UX.
* **Challenge:** part 6 (`hypothesis:200-201`) shows numbers on every pull request; part 7
  (`:205-207`) needs a person not told the score. Once reviewers have seen it, L7 to L9 describe
  reviewers who saw it. The risk record says "It does not mean the change is safe"
  (`internal/reporters/risk.go:27`); ADR-0035:71-72 rejected a score. The hypothesis lists ADR-0035
  as touched (`:90-91`) but not as reversed.
* **Next step:** write shadow numbers to the store and job summary, or show them only to a random
  group and record exposure (who saw what, at which commit). Name who sees them (suggested:
  operators). Showing a low number needs an ADR superseding ADR-0035's "never says safe".

### CO-2. The target, the negative event and "miss rate" are undefined (Blocker)

* **Dimension:** undefined terms; hidden assumption.
* **Challenge:** team history is reviewed, so post-merge outcomes are observed only with review.
  Part 3 ranks outcomes first while the inventory says only L6 answers the question
  (`inventory:47-49`). "Miss rate" is used for errors among accepted cases (`inventory:157-158`),
  Meta's recall figure (`:146-147`) and the design's precision target (`design:166`, Q6). Counting
  `hotfixed` (17%, unaudited) and `modified-later` (27%) or not changes the base rate tenfold. "The
  mix can change later" never says how tiers become one training target.
* **Next step:** a one-page target definition: population; negative event as a versioned list of
  tiers with windows; the estimand and how reviewed history is adjusted (or a plain statement that
  it is biased low); one definition of miss rate the team sets. A2's table follows from it.

### CO-3. The path from score to gate is undrawn (Blocker)

* **Dimension:** missing connection.
* **Challenge:** a merge class is a rule-checked file allowlist (`design:219-224,646-655`);
  `Evaluate(p Policy, files)` takes files only (`:1266-1268`); the import allowlist (`:599-601`)
  and no-model-call rule (`:902`) exclude computing a score in the gate. Reading from the store puts
  it on the merge path (G10 fail closed, G9 binding, a cloud credential); reading a comment or
  artifact can be forged (`action.yml:116-128`, ADR-0018:24-26; Q7 open). ADR-0035:85-87 says the
  record stops being advisory once it informs a merge.
* **Next step:** draw the decision-time path: who computes, from which inputs, where it is
  written, how the gate checks it is genuine and bound to the three commits; store unreachable
  means "not eligible"; list each gate statement this changes.

### CO-4. "Author features may only raise risk" has no meaning for a fitted model (Major; Blocker if any author feature is used)

* **Dimension:** vague claim hiding the poisoning defence.
* **Challenge:** almost every useful feature is author-shaped: paths (F1), size (F4), CI (F5),
  findings (F6, F7). A 1-line pull request scoring lower than a 500-line one is the size feature
  lowering risk.
* **Next step:** a per-feature table (excluded, veto-only, monotone-constrained, free) with the
  mechanism, and a test like G2's: moving an author feature in the "good" direction never lowers
  the score.

### CO-5. "Confidence" is two quantities, clashes with the existing term, and the merge rule is unstated (Major)

* **Dimension:** overloaded term; UX.
* **Challenge:** `confidence` already means placement (ADR-0017, ADR-0022,
  `laneb/categories.go:61-81`); "confidence: low" beside "high" findings will be misread. The rule
  combining the two numbers is never written. One combined number recreates "why 0.31"
  (`design:716-717`).
* **Next step:** rename the risk number ("unreviewed-merge risk"); replace confidence with named
  preconditions shown as a checklist ("evidence: CI yes, record yes, reach no"; "similar merged
  pull requests here: 42, needs N"); write the eligibility rule in one line.

### CO-6. "Prediction log" is undefined, and the pull request writes its own log (Major)

* **Dimension:** hidden assumption; data trust.
* **Challenge:** labels at merge may not describe the final head: held labels
  (`riskcmd.go:163-172`), the owned list differing from computed labels (`reporters/risk.go:44-48`),
  `outcomes` reading person-set labels (`outcomes.go:307-311`). Both jobs run from the pull
  request's workflow. "Marked as produced by the pull request" does not say what the mark changes.
  Artifacts expire after 90 days; the collector's schedule is not stated; nothing says which
  process computes shadow numbers.
* **Next step:** define the row schema (commits, versions, computed vs held vs owned labels,
  findings with lane and confidence, dropped counts, provenance). Rows from the pull request's
  workflow never lower risk and are never ground truth. Recompute from Base what can be. Collect
  more often than artifact retention.

### CO-7. The collector's scope is misstated and its trust condition is missing (Major)

* **Dimension:** inaccurate summary.
* **Challenge:** "recomputes sections 1 to 3" includes L1 (needs the release record), L5 (alert
  permissions), L6 (exists nowhere) and F6, F7, C3, C4 (not recomputable). "Read-only" applies to
  GitHub only. "Never from a pull request's workflow" is an intention; the enforcing condition is
  unstated (unverified).
* **Next step:** a per-row source table (computed, copied from an artifact, posted by the release
  record, entered by a person, not collected) with permissions; one sentence naming the trust
  condition and a test that a pull request branch cannot get the writer role; consider one
  collector per organisation.

### CO-8. "The store" mixes a cache with a system of record, and its home is fragile (Major)

* **Dimension:** hidden assumption; recorded decisions.
* **Challenge:** ADR-0016:57-61 allows a read-only cache; prediction logs, old CI, human labels and
  deploy events exist nowhere else, which reverses ADR-0016 and ADR-0024:92-93. "Append-only" has
  no enforcement and no correction path. The key does not fit deploys, reviews or check runs. The
  workspace Terraform has public ingress and deletion protection off; `deploy.sh --destroy` deletes
  "the service, its images, its secrets ... and its service account" (`deploy.sh:45-46`); the
  workspace ADRs are Proposed. "The service account cannot read it" says nothing about people.
* **Next step:** split a droppable cache from a durable record (retention-locked and backed up,
  unverified how); superseding rows for corrections; a key per entity; own Terraform state with
  deletion protection; name human readers; decide whether the store outlives a failed trial.

### CO-9. Personal data is not listed (Major)

* **Dimension:** hidden assumption.
* **Challenge:** F3 is a performance dataset about engineers; the workspace log holds the login on
  every request (`obs/log.go:82-90`), including "this was wrong" reports (`api/router.go:90`);
  approvals carry logins and timings; no retention; A1 covers organisations, not people.
* **Next step:** a personal-data column; decide whether per-person features are allowed
  (suggested: agent yes, human no or pseudonymised); retention, readers and deletion per table.

### CO-10. "Works when first installed" is undefined (Major)

* **Dimension:** UX; hidden assumption.
* **Challenge:** the public evidence undercuts the starting model (summaries only). Backfill lacks
  old CI, F6, F7 and most reach, so the model trains on different features than it runs on, and
  confidence is systematically low on backfilled rows.
* **Next step:** define day one observably (rule classes plus an uncalibrated shadow estimate with
  no authority); the starting model only orders and acts as a prior; train on features present in
  both backfill and live data, or carry missing-value indicators.

### CO-11. No volume arithmetic, and no unit of authority (Major)

* **Dimension:** unbacked promise.
* **Challenge:** about 300 clean cases per 1% bound; "too few rows" and "borrows" are undefined;
  the grain of authority (repository, organisation, class) is not stated; a bursty repository that
  borrows authority has an untested miss rate.
* **Next step:** a table now: volume tier × eligible share × target × weeks to first authority,
  with pilot base rates as placeholders. Borrowing shares parameters only, never authority.

### CO-12. Human labels and audits have no surface, and ADR-0024 is reversed silently (Major)

* **Dimension:** UX.
* **Challenge:** explicit labels and blind sampling have no surface or cost; ADR-0024:90-91 rejected
  asking; an agent on a person's token produces the same record; an agent that can predict the
  sample can game it; no audit protocol per tier.
* **Next step:** name the surface and its cost (GitHub-native, for example a weekly issue of N
  sampled pull requests with two checkboxes; a workspace button would reverse ADR-0029/0032); draw
  the sample from a seed the pull request cannot see; state audit size and agreement per tier.

### CO-13. Reversals of recorded decisions are not tabulated (Major)

* **Dimension:** comprehension.
* **Challenge:** missing: ADR-0008:26-29, ADR-0016, ADR-0024, ADR-0035, ADR-0018:32-33, the
  no-model-call line (`:902`) and the import allowlist (`:600-601`).
* **Next step:** a "Changes to recorded decisions" table like `design:942-948`, saying for each
  whether a smaller design avoids it.

### CO-14. Part 8 has no deploy model; "tracks main" is ambiguous; rollback semantics missing (Major)

* **Dimension:** undefined terms.
* **Challenge:** releases give commits and creation time, not deploy time, environment or success.
  Deploy runs expire like CI, contradicting A4. "Tracks main" could mean every merge deploys or
  periodic releases. Redeploying an older release leaves the bad commit on `main`, so the next
  deploy ships it again. "Previous good" is undefined. Dispatching a deploy is a new write
  (unverified).
* **Next step:** ask the deploy trigger and cadence per environment. Define a deploy (environment,
  commit, start, finish, status, actor, run) and a release (a GitHub release). Define "good".
  Rollback: record it, dispatch the team's workflow at the good ref, open a revert or set a freeze.
  Add deploy runs to collect-first.

### CO-15. The event API has no contract, and "both" has no source of truth (Major)

* **Dimension:** API ergonomics.
* **Challenge:** transport, authentication for an outside monitor, idempotency, fields per event
  type and the read side are open; "both" never says which record wins.
* **Next step:** one event shape `{type, ref: deploy | commit | release, occurred_at, source,
  idempotency_key, url, text}` with the commit SHA canonical; one source of truth for v1 (GitHub
  deployments plus labelled issues, unverified); the two reads people need ("what is in this
  deploy", "deploys in this window") as CLI output first.

### CO-16. Triage ordered by risk produces its own labels (Major)

* **Dimension:** hidden feedback loop.
* **Challenge:** a person who checks the top-ranked pull request first and stops when it looks
  plausible creates L1 labels that confirm the model.
* **Next step:** record the order shown and the blamed pull request's position; use merge-time
  order for a random share of incidents; require explicit "unattributed", "not code" and "several"
  answers; define and audit the automatic rule (a revert or fix naming a pull request within N
  days).

### CO-17. The alternatives have no comparison criteria and are not rivals (Major)

* **Dimension:** framing.
* **Challenge:** Meta's chain already combines rules, a score, a veto, checks and rollback; the
  hypothesis combines rules, a score and Learn-then-Test. A calibrated probability and a percentile
  are different contracts: a percentile gives no miss-rate bound. "Sooner or more safely" has no
  measure.
* **Next step:** a matrix: time to first unreviewed merge per volume tier, miss-rate bound,
  explainability of one decision, gameability, build and run cost, value with no authority. Present
  options as layers; reframe as "merge classes, one with a score condition".

### CO-18. The ranking's rationale is implicit, and perishable rows are missing (Major)

* **Dimension:** completeness.
* **Challenge:** no row is scored; the real driver is perishability. Missing: the feature snapshot
  and score at decision time with model version (recomputing F2/F3 later leaks); exposure; deploy
  runs; rollbacks by redeploy; gate decision records (G11); a population tag (dependency bot, agent,
  human). With about 90% agent authors, L8 (agent resolving its own threads) and approvals on a
  person's token (bot filter at `outcomes.go:388` cannot see this) cannot be trusted.
* **Next step:** a "perishable after N days" column; rank by perishability × value; add the rows;
  compute F2/F3 as of the merge base.

### CO-19. No installation journey for many repositories (Major)

* **Dimension:** UX.
* **Challenge:** each repository needs review and risk jobs, `review-index.yml`, three `.review/`
  files, a collector, a credential exchange, deploy hooks and sampling; scheduled workflows may be
  disabled in inactive repositories (unverified).
* **Next step:** two journeys (first repository with no store; the Nth with one), with commands and
  roles; a `reviewer init` option that writes the collector; a "last collected at" signal.

### CO-20. A score-class merge has no explanation and no decision-record content (Major)

* **Dimension:** UX.
* **Challenge:** the hypothesis reopens Alt-1 without meeting "why 0.31" (`design:716-717`) and says
  nothing about the G11 record for a score merge.
* **Next step:** the record holds model version, training snapshot, feature values, threshold and
  certificate, and a readable reason (top features or nearest past pull requests). State the kill
  switch.

### CO-21. No smallest first step is named (Major)

* **Dimension:** question 6 unanswered.
* **Challenge:** none of the eight parts is useful alone as written.
* **Next step:** a read-only `reviewer` view listing pull requests between two refs with risk
  records and outcomes (release notes, triage; no store, model or reversal); and the one perishable
  copy worth paying for now: CI and deploy runs before the 90-day expiry.

### CO-22. Nits (Nit)

* **Dimension:** comprehension.
* **Challenge:** "shadow" means both the gate's 4-week run (`design:691-692`) and indefinite
  scoring; "eligible" (`hypothesis:202`) versus the design's "qualify" (`design:222`); "flywheel"
  implies growing data, but review labels vanish for exactly the pull requests merged without
  review; "organisation" is undefined; "as Meta describes" has no link and several claims rest on
  unread abstracts.
* **Next step:** "gate shadow run" and "shadow scoring"; use "qualify"; state expected label yield
  per week after authority; define organisation; mark summary-only claims.

---

## egm-implementation-readiness (Implementation Readiness Brainstormer)

Read: the persona, the hypothesis, the inventory, the design, the baseline, the 14 ADRs and the
listed code.

### IR-1. The score cannot get authority inside `merge-gate` as designed (Blocker)

* **Dimension:** compatibility with the design; rollout.
* **Challenge:** import allowlist enforced by test (`design:599-601,1277-1279`); no model call
  (`:902`); predicates read only `compare(base...head)` and the policy at base (`:646-655`). Weights
  in the store mean a cloud credential and a changeable object at decision time; whoever writes it
  changes what merges, removing "a policy change is a reviewed pull request" (`:659-662`, Alt-15).
* **Next step:** (a) the scorer is a pure Go function in an allowlisted package; (b) coefficients,
  threshold and model hash live in `.review/merge-policy.yaml` at base, so every refit is a reviewed
  pull request that cannot qualify itself; (c) features only from reads the gate already makes or a
  snapshot whose hash the policy pins; (d) the model hash joins G9 and G11; (e) a superseding ADR
  for `:902` and the allowlist. If (c) cannot be met, the score stays queue ordering.

### IR-2. Every authority step waits on Q4 (Blocker)

* **Dimension:** rollout sequencing.
* **Challenge:** a pinned required workflow (Q4, A3) is unanswered (`design:278-279`) and the
  hypothesis does not plan around it.
* **Next step:** capture, the release record and shadow scoring do not depend on Q4. Parts 6 and 7
  start only when Q4 is answered yes, the same gate as PR-61 to PR-66 (`design:977`).

### IR-3. "A held-out test at a miss rate the team sets" has no protocol (Major)

* **Dimension:** testing and validation.
* **Challenge:** (a) F6, F7, C3, C4 cannot be backfilled, so a model using them can be tested only
  on live shadow data; (b) labels take 14 days to close (`outcomes.go:134`) and incident labels
  start at zero; (c) refits void a result unless the tested model is frozen; (d) agent and tool
  changes break exchangeability; (e) at 100 a week with half eligible, about 6 weeks of shadow plus
  2 of label lag for 300 cases, and a low-volume repository never gets there alone.
* **Next step:** freeze the model and record its hash before the window; test on pull requests
  merged after the freeze with final labels; a refit is a candidate that must pass its own test;
  state the bound per repository or stratum, with pooled results granting nothing below the
  minimum count; write down what happens after one miss; add A2's count table.

### IR-4. Shown scores reveal the sample and invite probing (Major)

* **Dimension:** rollout; gaming.
* **Challenge:** hiding the score only on sampled pull requests reveals which are sampled. A score
  on every head lets an author agent push until the number drops. A salt in a repository secret is
  readable by same-repository pull request workflows (unverified for required workflows);
  re-sampling on each run lets a push re-roll.
* **Next step:** in shadow, show the score only to reviewers in a job summary, never as a comment;
  sample once per pull request at first eligible evaluation and record it where the pull request
  cannot edit it (ties to Q7); on a blind-review pull request the score appears nowhere.

### IR-5. One key for six grains (Blocker)

* **Dimension:** schema.
* **Challenge:** predictions (head × attempt × tool version), CI (commit; head and post-merge base
  push), outcomes (merge commit), review activity (over time), deploys (environment and commit),
  events (deploy). Repository names change on rename or transfer.
* **Next step:** one table per grain joined on GitHub's numeric repository ID; on every row
  `schema_version`, producer (binary version, command, run ID and attempt), `observed_at`, source
  tier; a JSON Schema per table held by golden tests.

### IR-6. Labels change after first seen; no point-in-time view (Blocker)

* **Dimension:** point-in-time correctness.
* **Challenge:** `clean` is provisional for 14 days (`outcomes.go:134,283-285`); `not-checked` can
  resolve; the `hotfixed` rule changed twice (`baseline:63-70`). Weekly appends leave conflicting
  rows; F2 and F3 "from this dataset" leak future outcomes.
* **Next step:** each label row carries labeler version, `observed_at` and a `final` flag
  (`outcomes` already knows finality via `WindowOpen`, `HotfixUnchecked`, `Unread`,
  `outcomes.go:185-199`); training uses the latest final label as of a cutoff; F2 and F3 use only
  outcomes known before the merge.

### IR-7. Skew between live and backfilled features (Major)

* **Dimension:** training/serving skew.
* **Challenge:** `risk/history` backfill bug (`riskcmd.go:319-322` asks from `now − 180d`, not the
  merge base's time); reach mostly missing in backfill (`riskcmd.go:411-443`), so a model learns "no
  reach means old", and part 4's missing-evidence rule trains on the wrong missingness; backfill
  uses today's default patterns compiled into the binary (`design:412-417`).
* **Next step:** make the history anchor an input before any backfill; mark rows
  `provenance=backfill` with binary version; report live and backfill performance separately.

### IR-8. Append-only with no undo, and personal data (Major)

* **Dimension:** data rollback; privacy.
* **Challenge:** the collector will have bugs (`outcomes` had three label defects in one pilot,
  `baseline:63-70`). The store holds logins (`obs/log.go:82`), reviewer and author identities and
  F3 (employee performance data); erasure and retention conflict with append-only.
* **Next step:** a run ID per batch and a reviewed quarantine list that training excludes; keyed
  pseudonyms with the key elsewhere, so erasure deletes the mapping; retention per table; an
  explicit decision on F3.

### IR-9. Changing comment markers breaks pinned binaries (Major)

* **Dimension:** compatibility.
* **Challenge:** the finding marker regex (`fingerprint.go:53`) accepts a fingerprint and at most
  one rule token; a third token makes older binaries repost duplicates. `ParseRiskLabels` reads only
  the last line (`reporters/risk.go:117-122`). A new `risk/` label fails the G2 test
  (`internal/risk/labels.go:14-16`), older binaries drop unknown names (`reporters/risk.go:125-132`),
  and `outcomes` counts every `risk/` label (`outcomes.go:146-147,307-310`). Repositories pin
  versions separately (`action.yml:18-22`).
* **Next step:** leave markers unchanged; record confidence, lane and reasons in the prediction
  log; any shown score gets its own comment without `<!-- rv:risk -->`, never a `risk/` label;
  amend ADR-0035 under its revisit clause.

### IR-10. A new config key breaks older binaries (Major)

* **Dimension:** configuration compatibility.
* **Challenge:** a new key in `.review/config.yaml` makes older binaries reject the file
  (`internal/config/load.go:70-73`; Alt-16).
* **Next step:** collector settings in workflow inputs or environment; release settings in a
  separate versioned file read from the default branch, like `risk.yaml`.

### IR-11. Pull-request-produced artifacts can be forged (Blocker)

* **Dimension:** security; poisoning.
* **Challenge:** a `pull_request` run uses the pull request's workflow (ADR-0018:12-14;
  `design:86-89`); the generated review job runs the install command before `reviewer`
  (`review.yml.tmpl:47`). Any pull request can upload a fabricated shadow score or "no findings".
* **Next step:** the collector recomputes the risk record on `main` at merge time (pure function,
  `signals.go:87-88`) as the record of truth; the score is computed in the collector or gate, never
  read from an artifact; F6/F7 Author tier only; CI (F5) read from the API by app or workflow path
  and treated as Author tier (Alt-10 already notes checks matched by name can be forged).

### IR-12. No workload identity exists and its conditions are unwritten (Major)

* **Dimension:** credentials.
* **Challenge:** `deploy/gcp/main.tf` defines only the runtime service account (`:80-83`). A
  pull-request-added workflow can ask for `id-token: write`; without exact conditions it could mint
  a store credential (unverified).
* **Next step (unverified until tried in a sandbox):** bind to repository ID,
  `ref == refs/heads/<default>`, the collector's `workflow_ref`, and `schedule`/`workflow_dispatch`;
  one write principal per repository on its own prefix (prefix conditions unverified); create-only;
  a separate read identity for training; a G7-style sandbox test that a pull request adding
  `id-token: write` cannot write.

### IR-13. Isolation inside the workspace project is IAM only (Major)

* **Dimension:** operations.
* **Challenge:** deployers need Owner or equivalent (`deploy/gcp/README.md:35-38`); public traffic
  with invoker check off (`main.tf:144-149`); `deletion_protection = false` and `--destroy` deletes
  the root (`main.tf:150-152`; README `:166-176`).
* **Next step:** separate root and state at minimum, a separate project preferred; deletion
  protection and retention; the binary writes local JSONL and the workflow uploads it (no cloud
  SDK, ADR-0008 intact, works off Google Cloud).

### IR-14. Today's failure semantics would hide gaps (Major)

* **Dimension:** failure semantics.
* **Challenge:** exit 0 on failure (ADR-0009; `riskcmd.go:80-83`); `outcomes` stops at first error
  (`outcomes.go:258-266`); rate limits are errors with no retry (`ghclient/client.go:596-597,1259-1260`).
  Expiring CI would be lost silently.
* **Next step:** an ADR that the collector is not a review and exits non-zero on any gap; a
  resumable cursor per table; retry with backoff; a freshness check failing the job when the newest
  row is older than N days.

### IR-15. Four labels can be steered by the pull request or the tool (Major)

* **Dimension:** label integrity.
* **Challenge:** (a) L8 counts the tool's own resolutions (`metrics.go:179-187`;
  `resolve.go:48-62`), and since the fingerprint hashes the snippet (`fingerprint.go:98-107`) any
  edit near a finding counts as accepted; (b) `hotfixed` depends on author-written words
  (`outcomes.go:819-828`); (c) agents on a person's token count as human (`outcomes.go:388`); (d) an
  LLM judge for L4 reads author text and can be prompt-injected.
* **Next step:** record the source tier of every label; nothing based on author text enters
  training without a per-repository hand audit; the judge sees diffs only, its labels a separate
  tier; L8 needs `resolvedBy` and excludes the tool's login.

### IR-16. API budget (Major)

* **Dimension:** cost.
* **Challenge:** `outcomes` makes about 5 to 8 reads per pull request plus blame and commit lookups
  capped at 200 (`outcomes.go:644`); a year at 100 a week is tens of thousands of calls against
  about 1,000 an hour (unverified) and job time limits (unverified); the cap pushes busy repositories
  into `not-checked`.
* **Next step:** recompute only pull requests with open windows; checkpointed backfill over many
  runs; dry-run one team repository to measure calls per pull request.

### IR-17. Running across many repositories (Major)

* **Dimension:** scale.
* **Challenge:** `GITHUB_TOKEN` reaches only its own repository; an App or machine-user token is
  rejected (Alt-5, Alt-6; Q0).
* **Next step:** collect per repository with `GITHUB_TOKEN`; pool only inside the store through the
  training identity.

### IR-18. Cost to build and maintain (Major)

* **Dimension:** cost.
* **Challenge:** a collector about the size of `outcomes` (about 1,320 lines); new GitHub reads
  (none exist for checks, push runs, releases, deployments; `client.go:262-469`,
  `stream.go:177-195`); schemas and golden tests; Terraform with workload identity; a training
  toolchain (if Python, `make check` and licence tooling change); the gate scorer; release commands;
  6 to 10 ADRs. People's time dominates: 30-item audits per tier per repository, the weekly sample,
  refit reviews, freshness watching.
* **Next step:** a cost table marking which parts are useful if no model is trained.

### IR-19. ADR numbering and the list of supersessions (Nit)

* **Dimension:** recorded decisions.
* **Challenge:** the design reserves ADR-0037 to 0040 (`design:948`), so flywheel ADRs start at
  0041. Supersessions: ADR-0008, 0016 (`:57-60`), 0024, 0029/0032 if intake is via the workspace,
  0035, 0009 (exit codes), 0018 (new permissions), the design's Non-Goals (`:175-177,199-200`),
  `:902` and Future Improvements (`:966-967`).
* **Next step:** list them; `tools/checkadrs` enforces the status-block change.

### IR-20. Every intake path reverses something (Major)

* **Dimension:** compatibility.
* **Challenge:** workspace writes (ADR-0029:31-36, ADR-0032); a service (ADR-0008, Alt-8); issues
  need each outside system to hold a token that can write issues.
* **Next step:** GitHub records first: deployments (created when a job names an environment,
  unverified; read the team's workflows first); incidents, rollbacks and error spikes as labelled
  issues with a hidden marker naming the deployment or commit and an idempotency key; outside
  systems create such issues or deployment statuses; a service only if a feedback week shows this
  fails.

### IR-21. Attribution correctness (Major)

* **Dimension:** correctness.
* **Challenge:** the range must run from the previous successful deploy to the same environment,
  not the previous release: a rollback gives a backwards range, a redeploy an empty one, a branch
  hotfix breaks "tracks main". The commit-to-pull-request lookup is capped at 200
  (`outcomes.go:110,767-782`).
* **Next step:** write the resolution table into the brief; look up merge commit SHAs first
  (`outcomes.go:686-690`); key deploys by commit and environment, never by tag.

### IR-22. Rollback is a new production write (Major)

* **Dimension:** rollback safety.
* **Challenge:** "redeploy the previous good release" needs a dispatch or deployment write
  (`actions: write` or `deployments: write`, unverified); the write set is closed (ADR-0035,
  ADR-0018, `design:184-185`); exit 0 on a failed rollback is the worst case; "previous good" is
  undefined.
* **Next step:** v0 is read-only: print the last good deployment (success status, no incident
  issue within N hours) and the exact dispatch command for the team's workflow, which a person runs
  with their own token. A self-dispatching command comes later with its own ADR, non-zero exit, and
  only a person runs it.

### IR-23. Smallest useful release record (Major)

* **Dimension:** smallest version.
* **Challenge:** answer to question 7.
* **Next step:** `reviewer release diff <from> <to>` or `--deployment ID`, listing merged pull
  requests between two refs with recomputed risk records and outcomes, ordered by risk. One output
  for release notes, pre-deploy check and triage; read-only; no store; reuses `Compare`,
  `PullRequestsForCommit` and `risk.Compute`.

### IR-24. Build order (Major)

* **Dimension:** build order.
* **Challenge:** none given.
* **Next step:** step 0 (no code): run `outcomes` on one team repository, do the 30-item audit,
  check whether CI older than 90 days is readable, check whether deploy jobs create deployment
  records. Step 1: a scheduled default-branch collector writes schema v1 JSONL to a dedicated
  bucket through workload identity (checks on head and merge commits, review and timeline snapshot,
  recomputed risk record; no dataset, no model, no artifacts; fails loudly). Step 2: `release
  diff`. Step 3: `outcomes` as JSONL with provisional and final labels, plus audits. Step 4: rule
  classes measured against the store. Step 5: a transparent shadow score shown to reviewers only.
  Steps 1 to 3 are useful alone.

### IR-25. The prediction log as an output (Nit)

* **Dimension:** output format.
* **Challenge:** one reporter per run (`run.go:38,271-279`); rdjson carries confidence and lane only
  for some findings, as free text (`rdjson.go:107-115`), with no versions; disproved candidates
  survive only as a count (`invalidate.go:97-112`).
* **Next step:** a structured `--log FILE` side output with a schema version, written alongside
  the normal reporter, recording binary version (`main.go:26`), prompt hash and model id. Do not
  parse rdjson.

---

## egm-structural (Structural Integrity Brainstormer)

Read: the persona, five document standards, both briefs, the design, the baseline, the 14 ADRs;
in full `internal/risk`, `riskcmd.go`, `reporters/risk.go`, `fingerprint.go`, `laneb/categories.go`,
`obs/log.go`, `main.tf`; in part the rest.

### ST-1. The authority path goes around reviewed policy and the gate's limits (Blocker)

* **Dimension:** coupling.
* **Challenge:** refits (`hypothesis:196-199`) change what merges with no pull request, against
  "a pull request that changes [policy] never qualifies" (`design:659-662`), G9 (`:156-157`), the
  allowlist (`:598-601`) and no model call (`:902`). Computing the score in the gate breaks the
  allowlist; reading it hits Q7 (`:285-286`). A3 hides this.
* **Next step:** pin a model version by digest in `.review/merge-policy.yaml`; bind G9 to (head,
  base, policy, model digest); a refit only proposes a digest via a reviewed policy pull request;
  compute the score in a trusted job that never runs on the pull request and read it only through
  Q7's answer; say whether "model call" means a language-model call or amend the rule by ADR; no
  score class before Q4, Q5, Q7 and PR-61 to PR-65.

### ST-2. One key for many units, no time model (Blocker)

* **Dimension:** data model.
* **Challenge:** the key fits predictions and head CI, not pull-request-level labels, post-merge
  builds (merge commit), deploys (ranges), events, many-to-many attribution, multi-source labels,
  or versions. F2/F3 leak without as-of times; `modified-later` looks `clean` until its 14-day
  window closes (`outcomes.go:134`); the schema freezes as ADR-0016:42-43 describes for markers.
  The perishable rows are written in day-one shape.
* **Next step:** before the first collector: each entity with its key; per-row `schema_version`,
  producer and version, `observed_at`, `valid_as_of`; labels as append-only events with
  `supersedes` and a finalisation time; a "labels as of T" view; attribution as its own table.

### ST-3. Shown shadow numbers create a feedback loop and override ADR-0035 silently (Blocker)

* **Dimension:** order and decisions.
* **Challenge:** labels L7 to L9 are biased from day one and cannot be recovered; part 7's blind
  sample starts only after authority. The display contradicts G2 (`design:106-112`), ADR-0035
  (`:33-35`) and `NoLabelSentence` (`reporters/risk.go:24-27`).
* **Next step:** shadow means logged, not shown, or shown on a random share; store exposure as a
  column; any display on a separate surface under an ADR superseding ADR-0035 by name.

### ST-4. Irreplaceable data in a disposable deployment (Major)

* **Dimension:** coupling.
* **Challenge:** `deletion_protection = false` with "may be destroyed and created again"
  (`main.tf:150-152`); `deploy.sh --destroy` (`:177-179`); Terraform state in the same project
  (`versions.tf:13`); ADR-0029 Proposed with feedback weeks that can stop it; no team use yet, so
  "already holds usage data" has nothing behind it; project-wide roles may read both (unverified);
  the store must also work for organisations with no workspace.
* **Next step:** the same project is acceptable for this team; the same deployment unit is not.
  Own Terraform root and state (for example `deploy/store/`), deletion protection, retention on the
  primary tier; no reference from the workspace module; name who holds project-wide roles.

### ST-5. Split the store into a rebuildable cache and primary records (Major)

* **Dimension:** architecture.
* **Challenge:** ADR-0016's revisit clause allows only a cache (`:57-61`); ADR-0024 rejects a
  database (`:92-93`). Most of sections 1 to 3 is recomputable; the rest is not.
* **Next step:** two tiers: a derived cache (consistent with ADR-0016, free to change shape) and
  primary records (prediction log, CI copies, deploy and event records, human labels, shadow
  decisions) that alone need the new ADR, protection and the strict schema.

### ST-6. Part 8 is a separate product and should be its own design (Major)

* **Dimension:** scope.
* **Challenge:** it has its own users, API and open placement, and value without a model; bundled,
  one open decision blocks the other. It is last though it is the only source of L1. A redeploying
  rollback puts this repository on the deploy path (ADR-0018:32-33); an event API is the shape
  ADR-0008 rejected (`:43-44`).
* **Next step:** its own concept with a published event schema the flywheel consumes; it observes
  deploys and never performs them; start GitHub-native, add a service later behind the same schema;
  attribution as a many-to-many record with sources; smallest version a read-only CLI listing the
  pull requests in a deploy with risk records, plus deploys in an incident window.

### ST-7. The parts are not in dependency order and cannot ship alone (Major)

* **Dimension:** order.
* **Challenge:** the predecessor said "each part can ship, or be dropped, without the others"
  (`design:367-368`); here parts 4 to 7 depend on 1 to 3 and the audit, part 6 on Q4, part 8 feeds
  part 3 but comes last; no stop points.
* **Next step:** stages with pass tests and stop rules: S0 versioned decision records in the job
  summary or an artifact; S1 perishable capture; S2 measurement and label audits; S3 release record
  in parallel; S4 hidden shadow estimator; S5 advisory queue ordering; S6 authority (Q4, Q5, Q7,
  held-out test, failure policy). S0, S2, S3 useful alone.

### ST-8. Three names already mean something else here (Major)

* **Dimension:** terminology.
* **Challenge:** "confidence" (ADR-0017; `categories.go:30-31`), "model" (the language model,
  `design:902`), "risk" (an advisory record that never says safe); part 6 refers to "Part 4 of the
  design" while the hypothesis has its own part 4.
* **Next step:** a Terms section; rename (for example "estimated failure rate", "evidence
  coverage", "estimator"); stable IDs (H1 to H8, Alt-F1 onward).

### ST-9. "Confidence" bundles two things, one already in code (Major)

* **Dimension:** decomposition.
* **Challenge:** evidence completeness is deterministic and largely exists as `risk.Record.Warnings`
  (`signals.go:71-74`) and held labels (`riskcmd.go:163-172`); "seen pull requests like this" needs a
  model; how the gate combines the two numbers is unstated.
* **Next step:** split them; ship evidence coverage in S0 with no model; put the decision rule in
  the policy file, not inside the model.

### ST-10. The Influence column mixes timing with who shapes the data (Major)

* **Dimension:** inventory.
* **Challenge:** "After" is a time; L3 runs the merged pull request's own tests (author-shaped);
  L2 and L4 depend on the author's choice to revert or fix forward; F4 is already mixed.
* **Next step:** two columns: known at decision time (with maturity window); who can shape it, from
  a closed set (platform, base, author, reviewer, third party, external system).

### ST-11. Every row needs provenance from a closed set (Major)

* **Dimension:** trust boundary.
* **Challenge:** only artifacts are marked as pull-request-produced (`hypothesis:184-186`); the
  review and risk jobs run in a workflow the pull request controls (ADR-0035:58-59); event API posts
  have no stated identity.
* **Next step:** a provenance column guarded by a test, as `risk.All` is (`labels.go:29-30`);
  training and the gate filter by it; author features only under a raise-only constraint, which
  limits part 5's model types (an unstated link between parts 5 and 6).

### ST-12. The ranking mixes capture order with training use (Major)

* **Dimension:** inventory.
* **Challenge:** the criteria (`inventory:165`) omit perishability (section 6); workspace use is
  ranked weak yet cannot be backfilled; author text can be backfilled any time; sections 4 and 6
  overlap.
* **Next step:** two lists (capture first: perishability against cost; trust as evidence: validity
  against influence); a backfillable/retention column in sections 1 to 3, deriving section 6.

### ST-13. Missing inventory items (Major)

* **Dimension:** inventory.
* **Challenge:** (a) closed unmerged pull requests (`outcomes` reads merged only,
  `design:541-543`); (b) shadow decisions per candidate policy, threshold and model version; (c)
  exposure; (d) when each label becomes final; (e) merge method, merge commit SHA, direct pushes
  to `main`; (f) the ruleset in force at merge (history unverified); (g) authoring agent and model
  version over time; (h) risk-map version at merge base; (i) a sensitivity column (the "reported
  wrong" event logs a path and line, `api/nav.go:174-178`; every line carries the login,
  `obs/log.go:82-88`).
* **Next step:** add the rows; make (b), (c) and (d) primary-tier fields.

### ST-14. Collector layout and the training job's home are not stated (Major)

* **Dimension:** topology.
* **Challenge:** per-repository collectors mean N writers and credentials, duplicate rows on
  reruns, partial runs; organisation-wide jobs have no runner or identity; one collector for the
  organisation needs a credential reading every repository, which ADR-0030 rejected (`:87-88`).
* **Next step:** weigh both; give every row an idempotency key; name the refit runner, identity and
  output, writing nothing the gate reads without a reviewed pull request.

### ST-15. One feature-extraction path (Major)

* **Dimension:** shared code.
* **Challenge:** public-data training, backfill, collector and scorer would each compute features;
  any difference is training/serving skew.
* **Next step:** one pure package, following `internal/risk` (`signals.go:87-88`,
  `labels.go:6-8`), with a closed registry stating each feature's portability, provenance and
  decision-time availability.

### ST-16. Test at the grain you grant authority; a fallback ladder (Major)

* **Dimension:** volume.
* **Challenge:** about 300 clean cases per 1% (`design:885-886`); per-repository calibration cannot
  reach it in most repositories; the test's scope and the fallback are loose.
* **Next step:** declare the grain (for example organisation × merge class with per-repository
  opt-in) and test at it; a ladder (repository, organisation, public prior, rules only) with entry
  and exit conditions; rules only (risk record plus docs-only) is the install-day state.

### ST-17. Part 4's quantity does not match part 3's labels (Major)

* **Dimension:** consistency.
* **Challenge:** the pilot measures the right quantity on the wrong population; team history
  measures the right population for the wrong quantity (`baseline:28-32`; `inventory:47-49`).
* **Next step:** choose the quantity first and derive the label ranking; say L7 and L6 stand in for
  the unreviewed outcome.

### ST-18. No failure policy, drift monitoring or withdrawal rule for a score class (Major)

* **Dimension:** governance.
* **Challenge:** G12 requires a target, a failure definition and a failure policy per class
  (`design:166-168`); a kill switch exists (`:675-679`); part 7 has no trigger that withdraws
  authority.
* **Next step:** a policy-file entry with the three fields; automatic withdrawal on an audited
  miss, calibration drift on the holdout, or a change of agent or model; a named owner.

### ST-19. Alternatives answer different questions (Major)

* **Dimension:** alternatives.
* **Challenge:** what estimates risk (no model, open-source scorer, new model); what authority it
  gets (queue order, chain, merge class); how the threshold is set (Learn then Test); how a miss is
  made cheaper. Several are stages or complements.
* **Next step:** group by decision with IDs, as `design:707,748,794,813,857` does; queue ordering
  is S5, Learn then Test part of S6, cheaper rollback complementary to part 8; concrete reasons for
  each rejection (`feature-spec-standard.md:13-21`).

### ST-20. The list of recorded decisions touched is incomplete (Major)

* **Dimension:** decisions.
* **Challenge:** missing from `hypothesis:88-105`: ADR-0008's rejection of a webhook service;
  ADR-0016's revisit clause; ADR-0018 and ADR-0035 on permissions (identity-token, artifact read,
  maybe dispatch; names unverified); ADR-0035's revisit trigger (`:83-87`); the allowlist and
  no-model-call rule; Alt-19 (`design:874-880`); and the workspace non-goal (`:199-200`), which a
  store in the same project does not actually reverse, so the brief's claim (`hypothesis:158-159`)
  needs clarifying.
* **Next step:** a "Changes to recorded decisions" table naming the stage carrying each change.

### ST-21. The shipped starting model is a long-lived artifact with licence questions (Major)

* **Dimension:** upkeep.
* **Challenge:** licences unchecked for AIDev and DRS-OSS while the repository is meant to become
  public (ADR-0010:17); AIDev ends August 2025, so the model goes stale; the training pipeline (GH
  Archive or BigQuery, with query cost) has no home; under A1 installs never improve the shared
  model.
* **Next step:** a separate versioned artifact with a data card, licence check, refresh schedule
  and loader contract; or defer it and use rules only at install.

### ST-22. "Leave no trace" is overstated (Nit)

* **Dimension:** accuracy.
* **Challenge:** the disproof pass counts drops (`invalidate.go:107-113`); unknown categories are
  named (`laneb/review.go:139-142`); out-of-change findings are named (`review.go:191-192`). Only
  disproved content is lost.
* **Next step:** correct the brief.

### ST-23. Reuse existing structures for S0 (Nit)

* **Dimension:** reuse.
* **Challenge:** rdjson carries lane and confidence for some findings (`rdjson.go:107-111`);
  `risk.Record` has structured reasons (`signals.go:64-75`) that the comment escapes into text
  (`reporters/risk.go:77-92,137-150`), so parsing them back is a scrape ADR-0024 warns against
  (`:42-44`); the comment has no tool version (`risk.go:62-70`).
* **Next step:** serialise existing structures with a version field.

### ST-24. Document shape (Nit)

* **Dimension:** structure.
* **Challenge:** inventory sections 5 and 7 have no row IDs; summary-only claims lack a consistent
  marker; the hypothesis has no Cost, Timeline or Exams sections (`heilmeier-standard.md:26-30`).
* **Next step:** row IDs (P1 to P6); a "summary only" marker; follow the design's skeleton plus
  Cost, Timeline and Exams; journeys for install on a 2-a-week repository, a burst, multi-pull-
  request incident triage, a rollback, a refit that changes eligibility, a forged prediction
  artifact.

---

## egm-inventive-catalyst (Inventive Catalyst Brainstormer)

Read everything supplied plus `reporters/github.go`, `deploy/gcp/README.md`.

**Fixed limits, not contradictions.** The binomial bound (zero misses in n bounds the rate below
about 3/n at 95%; only the target, the unit certified or the cost of a miss changes n); what was
never recorded cannot be backfilled; an event naming a deploy of k pull requests is ambiguous among
k until more evidence arrives or batches shrink; under `pull_request`, whoever controls the commit
controls the workflow producing its evidence; GitHub cannot tell a person from an agent using that
person's token.

### IC-1. The learned score sits in the seat that grants eligibility (Blocker)

* **Dimension:** decision architecture.
* **Challenge:** part 6 trades coverage against a certifiable miss rate by compromise. A 1% target
  needs about 300 clean held-out cases per repository and threshold; pilot repositories merged 5 to
  116 per window (`baseline:38-45`); rules alone cover 3.2% (docs-only, `baseline:46`).
* **Next step:** invert the roles: rules grant; the model may only veto inside a class the rules
  allow, or order the queue. Separate learning from deciding: the model runs offline and proposes
  merge-class predicates that people enact in `.review/merge-policy.yaml` after a pooled audit; the
  classes the design ruled out (`design:192-197`: test-only, comment-only, inert-additive) are the
  candidates data could reopen. A granting score becomes a later stage that depends on IC-2.

### IC-2. The gate's input contract versus a score held in the store (Blocker)

* **Dimension:** merge-path integrity.
* **Challenge:** the gate imports only the allowlisted packages (`design:599-601`), makes no model
  call (`:902`), takes only the pull request number and fetches the rest (`:630-632`), and reads
  policy at base (`:648-649`). Artifacts or comments can be forged; the store puts a credential and
  a poisonable input on the merge path.
* **Next step:** fit offline and export the model as a small reviewed table in the base-branch
  policy file (points per feature, thresholds, per-bucket training counts for the "seen like it"
  part of confidence); the gate computes features from API data and evaluates the table; a refit is
  a policy pull request that never qualifies. Costs: interpretable models only; features limited to
  what the gate computes in about 6 calls and under 60 seconds (`:913-916`); refits wait on review.

### IC-3. Rich data versus a pull request that poisons its own rows (Blocker)

* **Dimension:** data provenance.
* **Challenge:** part 2 copies artifacts produced in the caller's `pull_request` job
  (`action.yml:98-128`; ADR-0018:12-14); the risk comment is trusted by login
  (`riskcmd.go:494-513`), which is `github-actions[bot]` for every workflow (`baseline:118-119`; Q7);
  `risk/` labels are triage-settable (ADR-0035:55-57) and read by `outcomes` (`outcomes.go:307-311`).
* **Next step:** extraction: the collector recomputes F1 with `risk.Compute` from merge-base inputs,
  backfillable across history except expired reach. Segmentation by provenance: every row tagged
  Base, Author, Reviewer or After plus producer identity, with one-way rules by tag. Pull-request
  artifacts are disposable hints that may only raise risk. Costs: double the risk record's API cost;
  reach needs rebuilt indexes; model-lane output stays raise-only and must never run in the collector,
  which holds the write credential.

### IC-4. Cheap labels versus labels the authoring agents shape (Major)

* **Dimension:** label integrity.
* **Challenge:** `hotfixed` turns on fix words (`outcomes.go:806-822`) that agents write for both
  defect and fix; follow-ups titled "refactor" turn hotfixes into `modified-later`; L3 runs the
  merged commit's own tests, so an unreviewed merge shapes its own L3; `humanReviews` excludes only
  bots (`:388`); a track-record feature rewards renaming fixes.
* **Next step:** an Influence column for labels with "After, shaped by the author"; L4 from blame
  credit alone (`outcomes.go:726-763`), fix words only to order audits; L3 only from tests whose
  files the pull request did not change; alarm if an agent's `hotfixed` rate falls while
  `modified-later` does not; separate agent identities (an organisation decision, Q0).

### IC-5. Confidence grants eligibility but has no one-way rule (Major)

* **Dimension:** contradiction.
* **Challenge:** part 6 limits only risk; if eligibility needs high confidence, confidence grants,
  and its inputs (artifacts present, jobs that ran, typical size and paths) can be produced or shaped
  by the pull request.
* **Next step:** author inputs may only lower confidence; confidence counts only trusted evidence
  (recomputed F1, CI from base-defined tests read by the collector, reviewer history). Cost: lower
  confidence, less coverage.

### IC-6. Visible shadow versus clean labels; this also reverses G2 (Major)

* **Dimension:** measurement validity.
* **Challenge:** "Risk 0.03" implies safe and anchors the reviewer; L6 to L9 become partly a
  function of the score while the held-out set is built.
* **Next step:** a hidden shadow; or show the score only after the reviewer submits, so each
  verdict-and-score pair is a side-by-side label at no extra click. Costs: no visible shadow value
  (a weekly owner report can cover it); a review-event trigger probably runs the pull request's
  workflow (Alt-10), tolerable for display; in a team of 10 people may infer the score.

### IC-7. More autonomy versus label supply and selection bias (Major)

* **Dimension:** feedback loop.
* **Challenge:** outcomes describe reviewed code; part 7's holdout needs an assignment log (which
  pull request, with what probability), captured only at decision time and absent from the
  inventory; ADR-0024 rejected asking for feedback.
* **Next step:** on a blinded holdout pull request the ordinary review is the label
  (`changed-after-review`, `outcomes.go:421-462`); for a candidate class, merge first and review
  within N hours; an adaptive holdout rate that never reaches zero, logged per pull request for
  inverse-propensity weighting. Costs: merge-then-review puts unread code into production; review
  debt; harder analysis.

### IC-8. Frequent labels versus meaningful ones; the miss target is the lever (Major)

* **Dimension:** label design and statistics.
* **Challenge:** reverted 1 in 467, `hotfixed` 17%, `modified-later` 27% (`baseline:46`); agent pull
  requests reportedly draw fixes at 1.62 times the odds (summary only). With a base rate near 10%, a
  1% target needs a subset about 10 times cleaner. The rule of three: 1% needs about 300 cases, 2%
  about 150, 5% about 60.
* **Next step:** cushion beforehand (staged deploys, one-step rollback; part 8's rollback is that
  cushion); segment by severity: train on frequent weak labels, certify on the blinded review
  verdict, watch severe events (L1, L2, L5) and turn the class off at the first one, as G5b does.

### IC-9. Per-repository fit versus small repositories (Major)

* **Dimension:** generalisation versus customisation.
* **Challenge:** the bound cannot be met in a repository with 5 merges in 90 days; part 6 does not
  say whether the test is per repository or pooled; transfer across projects is unreliable (summary).
* **Next step:** certify a rule-defined class pooled across the organisation, with only a bounded
  per-repository offset; add per-repository parameters as data grows (partial pooling); small
  repositories stay on rules plus veto; a public starting model only orders and never grants. Costs:
  pooling assumes alike repositories; the largest dominates; per-repository drift monitors.

### IC-10. The workspace project as the store's home (Major)

* **Dimension:** segmentation of trust.
* **Challenge:** public ingress with invoker check off (`main.tf:144-149`); project exempt from
  `run.managed.requireInvokerIam` (`deploy/gcp/README.md:39-41`); deployer holds Owner or Storage
  Admin (`README.md:36-38`); the operator can read or rewrite the store (unverified whether
  project-wide roles cover every bucket); the store's integrity would decide merges.
* **Next step:** its own project with a writing collector, a reading trainer and no inherited
  storage admin; with IC-2, a compromised store corrupts proposals, not merges. Cost: a second
  project and cross-project access; usage logs need an export to join (unverified).

### IC-11. Writer identity and an append-only store (Major)

* **Dimension:** writer control.
* **Challenge:** the identity-token exchange is unverified; its condition must pin repository,
  default-branch ref and collector workflow file.
* **Next step:** one identity and prefix per producer (collector, release recorder, external
  poster); a reconciliation job recomputes rebuildable rows and flags differences. Costs: more
  identities; retention locks clash with erasing personal data; destroyable per-person keys resolve
  that at a key-management cost.

### IC-12. Ledger versus cache: more reversal of ADR-0016 and ADR-0024 than stated (Major)

* **Dimension:** recorded decisions.
* **Challenge:** weekly recomputed outcomes are a cache, consistent with ADR-0016 (`:57-60`) and
  ADR-0024 (`:92-93`); the prediction log, CI copies, events, human labels and the assignment log are
  new sources of truth that supersede both.
* **Next step:** two tiers: a droppable cache whose recompute doubles as an integrity check, and an
  append-only ledger with provenance, backup and retention. Costs: two schemas and policies; ADRs
  that supersede rather than amend.

### IC-13. Release record attribution and undercounting (Major)

* **Dimension:** attribution.
* **Challenge:** the ambiguity among k pull requests is unresolved; a rollback by redeploy creates
  no revert pull request, so L2 (`outcomes.go:480-515`) undercounts.
* **Next step:** merges in the unreviewed class deploy alone; a rollback is a bisection step;
  record events against a suspect set (pull requests in the window) as weak labels never promoted
  without a revert or fix link or a person; record rollbacks as events. Cost: about 20 deploys a day
  at 100 pull requests a week.

### IC-14. An event API is an open write path and a hosted service (Major)

* **Dimension:** intermediary.
* **Challenge:** it is a label-poisoning path and a service ADR-0008 (`:26-29`) and Alt-8
  (`design:780-784`) reject.
* **Next step:** GitHub as the event bus: the deploy job writes deployments and statuses; incidents
  are issues with a fixed label accepted only from named accounts; outside systems post through
  `repository_dispatch` (unverified) to a workflow on `main` that validates and appends; external
  events tagged and never per-pull-request labels without attribution. Costs: rate limits; issues
  forgeable by triage users; posters need a GitHub credential; deployment record retention
  unverified; incident text may carry customer data into GitHub.

### IC-15. A stable distribution versus agents and tools that keep changing (Major)

* **Dimension:** drift.
* **Challenge:** Learn-then-Test needs new cases to resemble held-out ones; agents, prompts and
  this tool all change; C4 is not kept.
* **Next step:** monthly re-certification on a fresh blinded holdout with an automatic kill switch
  (CUJ 8, `design:356-363`) when the bound crosses the target; certificates scoped to agent
  platform, agent model version and tool version, with a version change returning the class to
  shadow. Costs: eligibility can flip; unreliable agent version detection; more holdout work.

### IC-16. Autonomy versus splitting changes to game the rules (Major)

* **Dimension:** dynamics.
* **Challenge:** `risk/wide` fires above 40 files or at 3 owner groups (`signals.go:15-23`); a risky
  change split into small pull requests passes both.
* **Next step:** a budget of unreviewed merges per author or agent and per path per period;
  features over the cumulative unreviewed change on those paths since the last human review. Costs:
  a throughput ceiling; bursty repositories starved; tuning.

### IC-17. Rich features versus personal data (Major)

* **Dimension:** data minimisation.
* **Challenge:** F3 is a performance record of people; logins are logged with no retention; in a
  team of 10 pseudonyms re-identify.
* **Next step:** features per agent platform, keyed pseudonyms with the key held apart; the identity
  join table under tighter access and its own retention. Costs: weaker features; key management;
  conflict with append-only (IC-11); legal duties unverified.

### IC-18. Corrections to the inventory (Major)

* **Dimension:** completeness and ranking.
* **Challenge:** rank 1 mixes recomputable F1 with perishable F6, F7, C3, C4 and CI; F1 should never
  be read from GitHub labels (`outcomes.go:307-311`); L3 is mis-tagged.
* **Next step:** split rank 1; recompute F1; re-tag L3. Add, since they cannot be backfilled: the
  holdout assignment and probability; G11 records; features at the first-reviewed revision; stack
  membership (stacked follow-ups inflate `modified-later` despite `outcomes.go:724-725`); rollbacks
  with no revert; deploy time and exposure window; tests the pull request deleted or skipped; the
  model-lane drop count (`invalidate.go:107-112`). Move L6 up as the certifying label when it comes
  from the blinded holdout.

### IC-19. The smallest useful first step needs no store (Major)

* **Dimension:** ideal final result.
* **Challenge:** answer to question 6.
* **Next step:** (a) join outcomes to the per-label table (today only approval time,
  `outcomes.go:1139-1169`); (b) a minimal release record: a rollback workflow that redeploys the
  previous release and records a deployment status or issue, plus a "what is in this deploy" step;
  (c) a weekly copy of check results before the 90-day expiry. Cost: (c) needs the writer identity
  early, so keep it to one prefix.

### IC-20. Two numbers versus one decision (Nit)

* **Dimension:** presentation.
* **Challenge:** a number called "risk" beside a record that never says safe meets ADR-0017's "why
  0.31" (`:51-52`).
* **Next step:** show one decision ("qualifies under class X" or "does not qualify", with reasons);
  keep the numbers internal.

### Contradictions, patterns, secondary costs (from this lens)

| # | Contradiction | Resolving patterns | Secondary costs |
| --- | --- | --- | --- |
| A | Must work on first install vs. needs labelled data to be safe | Inversion (rules grant, model vetoes or orders); preliminary action (backfill F1 and outcomes from git and GitHub); beforehand cushioning | Coverage limited to what rules allow; vetoes cost throughput |
| B | More autonomy vs. fewer missed bad merges | Cushioning (staged deploy, one-step rollback, solo deploy); merge then review; adaptive holdout; budgets per author and path | New deploy infrastructure; production exposure; review debt; harder analysis |
| C | Per-repository fit vs. too little data in small repositories | Pooled rule-class certificates with a per-repository offset; partial pooling as data grows | Assumes alike repositories; largest dominates; per-repository drift checks |
| D | Rich data vs. a pull request poisoning its own rows | Trusted recompute on `main`; provenance tags with one-way rules on both numbers; pull request artifacts may only raise risk | Double API cost; reach needs rebuilt indexes; model lane stays raise-only |
| E | Learned patterns vs. explainability and testability | Model proposes rules, people enact; model exported as reviewed policy data at base | Slower; interpretable models only; refits need review |
| F | Frequent labels vs. meaningful labels | Train on weak labels, certify on the blinded verdict, kill switch on severe events | Definitions and audits |
| G | Labels needed vs. "a request nobody grants twice" | Blinded holdout's ordinary review is the label; show the score after review | Blinding is hard in a team of 10 |
| H | Central store vs. no service and no state | Cache and ledger tiers; GitHub as event bus; scheduled CLI, no service | Two tiers; ADRs to supersede; GitHub limits |
| I | Convenient home vs. a trust boundary | Own project; merge decision not read from the store | Second project; cross-project access |
| J | Attributing an incident to one pull request vs. batched deploys | Solo deploys for the unreviewed class; rollback as bisection; suspect sets as weak labels | More deploys; weak labels |
| K | Stable distribution vs. changing agents and tools | Monthly re-certification with automatic kill switch; certificates scoped by version | Eligibility flips; holdout work |
| L | Rich features vs. personal data | Agent-level features; keyed pseudonyms; separate identity table | Weaker features; keys clash with append-only |

**Ideal Final Result (this lens).** The team's own work produces every label as a side effect:
deploy and rollback workflows record themselves, a small blinded share of ordinary reviews supplies
verdicts, and reverts and fixes that name a pull request settle attribution. One scheduled job on
the trusted branch is the only writer, and nothing a pull request produces can lower its risk or
raise its confidence. What decides a merge is a reviewed, explainable policy file at the base SHA,
evaluated by the existing pinned gate from API data alone. The learned part lives offline and only
proposes classes, orders the queue or vetoes. Unreviewed merges deploy so each is cheap to undo and
easy to attribute. No new hosted service exists and nobody runs a model server.
