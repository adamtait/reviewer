<!-- SPDX-License-Identifier: MIT -->
# Sandbox trials for the data flywheel design (FW-0)

This file records FW-0 of [`../data-flywheel.md`](../data-flywheel.md): the questions about
GitHub's behaviour that the design leaves unverified. One row per question, filled in as each
runs.

**Record no repository, organisation, file or symbol names here** (ADR-0010).

## How it was run

On 2026-11-30, in a private scratch repository on a personal account (no organisation, so no
teams, and a plan without required reviewers on private repositories), with a fine-grained
token holding administration, contents, pull requests and actions write on that repository
only. Every probe ran on branches cut from an orphan commit, so no workflow on the repository's
default branch ran and its default branch was not touched. Two repository settings were changed
for row 5 and restored the same hour: "allow auto-merge" and a ruleset scoped to the probe
branch. Probe workflows, branches, tags, pull requests and the environment were deleted
afterwards, and the probe workflows disabled.

The probe workflows played these parts:

- **trusted**: stands in for `flywheel-judge.yml`. Started by `workflow_dispatch`; writes a
  verdict line into an artifact named like a permit.
- **pr**: a pull request's own workflow, declaring `permissions: actions: write` in its own copy
  of the file.
- **gate**: a required check that fails until the pull request carries a label.
- **review**: started by `pull_request_review`; prints which copy of its file ran.
- **env**: a job naming an `environment:`.

## Results

| Row | Question | Where run | Result | Decides |
| --- | --- | --- | --- | --- |
| 1 | QF1: CODEOWNERS team cases with code-owner review on | Not run | Needs an organisation with teams. | Stage 1; whether native code-owner review stays on |
| 2 | QF1: can a `GITHUB_TOKEN` read team membership? | Not run | Needs an organisation with teams. | Stage 1's live check |
| 3 | QF1: does the API say who pushed each commit, and can that be forged? | Scratch | **The commit author is forgeable; the pusher is not.** A commit whose git author email was a bot's no-reply address, pushed by a person's token, is reported by the commits API (and so by a pull request's commit list) with that bot as `author.login` and `committer.login`, unsigned. The repository activity API (`GET /repos/{o}/{r}/activity?ref=`) names the account that pushed it. | Stage 1's commit check must read pushers from the activity API, or require signed commits; `policy.Input.CommitAuthors` from the commits API is a claim |
| 4 | QF2: the pinned required workflow and G7's forgery cases; a forged permit | Not run (pinned workflow); see row 7 (forged permit) | Required workflows are an organisation ruleset rule. | F7 |
| 5 | QF2: does auto-merge stay on when the gate's run fails while waiting? | Scratch | **Yes.** With a ruleset requiring the gate's check, auto-merge was turned on while the gate was pending. The gate failed; auto-merge stayed on (no disabled event; merge state blocked). After the label it waited for was added and the failed job was re-run, the re-run passed and auto-merge merged the pull request five seconds later, with no further action. | F7: "waiting" can be a failed run plus a re-run; the sweep must re-run |
| 6 | QF3: can a pull request's workflow dispatch the trusted workflows, or read or write their artifacts? | Scratch | **Yes, all of it**, for a same-repository pull request whose own copy of its workflow asks for `actions: write`. Its token dispatched the trusted workflow (204; the run's actor is `github-actions[bot]`), listed and downloaded the trusted run's artifact and read its verdict, re-ran the trusted run (201; attempt 2 ran) and deleted a trusted run's artifact (204). Uploading into another run was not tried. | F5, F8: nothing a trusted run leaves in artifacts is safe from a writer's pull request; a permit's absence cannot be trusted either |
| 7 | QF3: can a writer make a run of the judge workflow, on the default branch, that carries a verdict they chose? | Scratch | **Yes.** Push a tag with the same name as the branch, on a commit whose copy of the workflow writes the chosen verdict, and dispatch the workflow on `refs/tags/<name>`. The run reports `event: workflow_dispatch`, the same workflow `path`, `head_branch` equal to the branch name, and success; only `head_sha` differs, and `GITHUB_REF` inside the run is `refs/tags/<name>`. Looking the artifact up by name reports the same `head_branch`. Separately: a dispatchable workflow need not be on the default branch at all once it has run once on any branch; dispatching it by ID on any branch that has the file works. | Stage 4: checking workflow, event, branch and success is not enough. The gate must also require the run's `head_sha` to be on the default branch (a comparison, `behind` or `identical`), or a tag ruleset must forbid tags named like branches |
| 8 | QF3: can a scheduled job re-run the required gate? | Scratch, partly | A `GITHUB_TOKEN` with `actions: write` re-ran another workflow's run (201) and the attempt ran: re-runs are not among the events a `GITHUB_TOKEN` cannot start. Tried from a `pull_request` job, not a schedule, which runs only on the default branch. | The sweep's re-run path |
| 9 | QF3: does a review-triggered workflow run the pull request's own copy of the file? | Scratch | **Yes.** With the file changed in the pull request, a `pull_request_review` run printed the pull request's copy, on `refs/pull/<n>/merge`. The author's own comment review was enough to start it. | F5: nothing trusted may run on `pull_request_review` |
| 10 | QF3: the cloud binding (FW-0b) | Not run | Needs the cloud project and FW-6's Terraform. | F5 |
| 11 | QF5: how do manual deploys run; do `environment:` jobs create deployment records? | Scratch, and the author | **Jobs naming an environment create a deployment by themselves**: a deployment for the environment, the branch and its commit, task `deploy`, created by the account that started the run, with `in_progress` then `success` statuses linked to the run. The author reports no manual deploys: every deploy is automated, through an Actions workflow, a pushed tag, or a deploy tool outside Actions, depending on the repository; only some deploy jobs name an environment; batched releases are semver tags. | FW-4: the deploy step only sets statuses where the job names an environment, creates the deployment where it does not, and has a form callable from outside Actions |
| 12 | QF7: who can download a private repository's artifacts; does lookup by name return each one's run and branch? | Scratch, partly | Lookup by name returns, per artifact, the run ID, `head_branch`, `head_sha` and the repository IDs, but not the run's event or workflow path, which need a second read of the run; and `head_branch` is forgeable (row 7). Who can download was not tried: it needs a second account with read access. | The holdout artifact's blinding; stage 4's lookup |
| 13 | QF11: the decision bucket's lock (FW-0b) | Not run | Needs a scratch bucket in the cloud project. | F5, F8 |
| 14 | Does reading the commits between two refs page past 250 commits? | Scratch | **Yes, with paging.** Comparing a branch 300 commits ahead without paging returns 250 commits and `total_commits: 300`. With `per_page=100&page=N` it returns 100, 100 and 100, then none; the files are on the first page only, and a `Link` header names the next and last pages. | FW-4's `ListCommitsBetween` pages the comparison |
| 15 | Do both real command-line providers work when started in an empty directory? | This machine | **`claude-code`: yes**, after a fix: the adapter looked for an executable named `claude-code`, not `claude`. From the empty directory it reviewed a scratch change, found its bug, and did not follow a `CLAUDE.md` and `AGENTS.md` planted in the checkout. **`codex`: not yet.** `codex exec` refuses to start outside a git repository without `--skip-git-repo-check` (now passed), and the adapter read an older event stream (now both). It then reached the model call, and the account refused every model tried. | FW-1 |
| 16 | Does an environment's self-review prevention stop the requester approving an early reveal? | Not run | Required reviewers on a private repository are not available on this plan (422). | Part D's reveal |

## Also found

- The token behind these runs cannot list check runs (403, "Resource not accessible by personal
  access token"): it has no Checks read permission. `reviewer outcomes` reports CI at the merge
  commit as unknown with such a token.
- A re-run replaces a run's artifacts: the artifact with the same name gets a new ID, and the
  old ID answers 404.

## Not run, and what each needs

| Rows | Needs |
| --- | --- |
| 1, 2, 4 | A repository in an organisation with teams: a team of one and a team of two that includes the author as code owners, and the organisation ruleset for a required workflow |
| 6, 7, 8 on the default branch | Permission to add the probe workflows to a sandbox repository's default branch, or a sandbox repository of its own |
| 12 (who can download) | A second account with read access to the sandbox repository |
| 15 (`codex` reply) | A Codex login that can use a model, and that model's name |
| 16 | A repository on a plan with required reviewers for environments, or a public one |
| 10, 13 | The cloud project, after FW-6's Terraform |
