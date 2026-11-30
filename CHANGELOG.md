<!-- SPDX-License-Identifier: MIT -->
# Changelog

Notable changes, newest first. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## Versioning

Two version numbers, deliberately independent (ADR-0026):

- **The product version** — what a tag says, what `reviewer --version` prints,
  and what `@adamtait/reviewer-plugin-typescript` is published as. The binary and
  the plugin always share it: `reviewer init` pins the plugin devDependency to the
  binary's own version, so they are installed as a pair, and the release refuses a
  tag that disagrees with the plugin's `package.json`.
- **The plugin protocol version** — what a plugin author needs to know, printed
  by `reviewer --version` alongside the product version. Adding a frame type, an
  optional field, or a `Finding` field does not bump it. Removing or renaming
  anything, or changing what a field means, does.

The product version is semver over the command line, the configuration file, and
the finding schema. A new analyzer, a new rule, or a new finding from an existing
rule is a minor change, not a breaking one — a review that says more than it did
last week is the tool working.

Prereleases (`v0.1.0-rc.1`) are published like any other release. A snapshot
build is not: it carries a deliberately non-semver version, so `init` from one
prints that it cannot pin the plugin rather than pinning to something unpublished.

## [Unreleased]

### Fixed

- **A pull request in a GitHub stack is reviewed on its own.** For a stacked pull
  request, the `pull_request` event's `base_ref` is the stack's trunk, not the
  branch below it, and the Action passed it as `--base`. Each layer was reviewed
  together with every layer below it, and a finding in a lower layer was posted
  again on every pull request above. The review is now measured from the first
  parent of GitHub's test merge commit when the checkout is that commit and
  `--base` names the pull request's own base branch or its stack's trunk. An
  ordinary pull request is reviewed exactly as before. Comment threads already
  posted on upper layers about lower layers' lines stay open, and are not posted
  again; with `github.resolveStaleThreads` on, the next run resolves them.
  To pick this up, update the `version:` and the `uses:` ref together. A workflow
  that calls the binary directly with `--base origin/${{ github.base_ref }}` is
  fixed by the new binary, with no change to the workflow.

### Changed

- **`reviewer outcomes` confirms a revert by its content.** A pull request is
  `reverted` only when the later pull request its title or description names
  undoes it in content: every file, or part of one and nothing else there.
  One titled as a revert whose content does not bear it out, or that was not
  read, is counted apart and judged like any other later change.
- **`reviewer outcomes` reads risk labels from the tool's own comment.** The
  per-label tables count the labels in the hidden list of the risk comment by
  this tool's login, not the pull request's labels, which anybody can set.
  Without the login, no list is trusted and the report says so.
- **`reviewer risk` reads history as it was at the merge base.** The 180 days
  in which a revert sets `risk/history` now end when the merge base was made,
  not when the job runs, so a record computed for an older pull request, as a
  backfill is, reads the history that pull request had. When more than 20
  changed files have history, the comment says only the 20 most-changed were
  read, a hidden `<!-- rv:risk-incomplete history -->` line marks the record
  for `reviewer outcomes`, and a `risk/history` label set earlier is kept
  rather than removed: the revert may be in a file that was not read.
- **The minimum Go version is now 1.26.** Go 1.24 and 1.25 no longer receive
  security fixes, and CI now tests the two supported releases, 1.26 and 1.27.
  Building `reviewer` from source needs Go 1.26 or newer; the released binaries
  are unaffected.
  The pinned `staticcheck` moves to 2026.2.2, which supports both.

### Added

- `reviewer release --from REF --to REF` and `--deployment ID`: the merged pull
  requests a deploy shipped, unreviewed first, with risk labels and outcomes so
  far; a rollback is listed in reverse and said. The `deploy-record` action
  records a deploy from a job that names no `environment:`, and
  `examples/incident.yml` is an incident issue form
  (`docs/release-record.md`; `docs/designs/data-flywheel.md`, FW-4).
- `reviewer incident open` and `reviewer incident resolve`: another tool, such
  as an incident tool's automation, opens and closes the incident issue, keyed
  by its own incident ID so a repeated delivery opens one issue. Needs a token
  with Issues write; exits 1 if it could not write the record.
- `reviewer outcomes` reports, per pull request, the author's account type, the
  head and merge commits, CI at the merge commit, rule stages 1 and 2 replayed
  at the revision first reviewed (`--owners-snapshot FILE`, `--agents FILE`),
  the risk labels from the tool's own comment, whether the first reviewer's own
  pull requests carry an agent's `Co-authored-by` trailer, and what the content
  says of a titled revert; a per-label table of reverted, hotfixed and
  modified-later; and, with `--by-bot`, one row per bot account
  (`docs/designs/data-flywheel.md`, FW-2).
- Questions across a stack in the review workspace (`docs/designs/pr-stacks.md`,
  stage S5): from a layer's page the assistant can read the stack's tip and
  list the stack's layers and which layer a line came from; every excerpt
  names the commit it was quoted from and is scanned for secrets there
  (ADR-0038). The conversation is kept for the stack across its layers' pages.

### Changed

- The assistant withholds a tool result that quotes a file the question does
  not hold as text (over the size limit, or not text), where before it scanned
  and sent the quoted lines alone. The reader is told why.
- References across a stack in the review workspace
  (`docs/designs/pr-stacks.md`, stage S4): on a layer's page, find-references
  also lists the uses that layers above add or change, found at the stack's
  tip and grouped by layer, each opening at the tip (ADR-0037). New route:
  `GET .../stacks/{n}/references`. A layer that changes the package version no
  longer hides uses: the lookup falls back to symbols without the version.
- Layer labels in the review workspace (`docs/designs/pr-stacks.md`, stage
  S3): on a layer's page, every line of every changed file says which layer of
  the stack it came from, or "?" with the reason when that cannot be known.
  New route: `GET .../stacks/{n}/labels?layer=N`. `tools/stacklabelcheck`
  compares the labels with `git blame` (experiment E4).
- Stack support in the review workspace (`docs/designs/pr-stacks.md`, stage
  S2), off unless the configuration has a `stacks` block. A pull request in a
  GitHub stack shows the stack: every layer, which are merged, out of date or
  need a rebase, and a link to each. It is measured from its base branch, as
  GitHub's own diff is. When the author pushes during a review, the page says
  which layers moved and pauses stack-wide features until the reader reloads the
  stack. New routes: `GET .../stacks/{n}` and `GET .../stacks/{n}/check`. See
  `docs/workspace.md`, "Stacks".
- The groundwork for reviewing GitHub stacks of pull requests in the workspace
  (`docs/designs/pr-stacks.md`, stage S1). Nothing a user sees changes yet, and
  stack support stays off unless the configuration has a `stacks` block. The
  GitHub client reads a stack, a branch's tip and a compare with its patches,
  and reports how long a rate limit asks it to wait; `stackmap` plans a stack's
  compares and labels each changed line with the layer that changed it, or
  "unknown" with a reason (ADR-0035, ADR-0036); `tools/recordstack` records a
  live stack as a test fixture, and ten recorded stacks check the labels
  against GitHub's own diffs.
- `deploy/gcp`: Terraform and a script that deploy the review workspace to
  Cloud Run in any Google Cloud project, with its image repository, a runtime
  service account and its secrets in Secret Manager. No key passes through
  Terraform's state. See `deploy/gcp/README.md`.
- `cmd/workspace`, the skeleton of the review workspace service described in
  `docs/designs/review-workspace.md`: configuration, logging and a health
  address, with a container image. It does nothing for a user yet. See
  `docs/workspace.md` (ADR-0029).
- Sign-in for the workspace service with a fine-grained personal access token,
  sealed into the session cookie and not stored, and an access check that asks
  GitHub as the user and refuses public repositories (ADR-0032).
- The workspace service reads a repository as the signed-in user: its open pull
  requests, one pull request with its merge base and changed files, the files
  of a commit, and literal text search at a commit. A commit's files come from
  GitHub as one archive and are held in memory, bounded by configured limits
  and keyed by repository and commit together (ADR-0030).
- The workspace's web application, in `web/` and embedded in the service: sign-in,
  the list of open pull requests, a pull request's description and diff in two
  columns or one, a code view for any file at a commit, text search, keyboard
  shortcuts with a touch route for each, and links to GitHub for commenting. It
  is served under a content security policy that allows scripts and requests
  from the service alone. `THIRD_PARTY_LICENSES.md` gains its packages, and
  `tools/checklicenses` reads them from the web application's lockfile.
- An assistant in the workspace. A reader asks about the code on screen, or about
  lines they select, and the answer streams in from the model provider configured
  for that repository, with the model's name and a link to every run of lines the
  model was given. The model reads the commit through six read-only tools.
  Everything sent is scanned for credentials at the moment of sending: one in
  the question or the selection stops the question, and one in a file the model
  asked for withholds that file and says so (ADR-0031). The first provider is
  Google's Gemini API (ADR-0033). A pull request's description and every answer
  are drawn as Markdown with raw HTML and images off and links shown with their
  address. A question says which pull request and file the reader has open,
  and the lines the model was given are listed by file under each answer.
- The workspace can serve a public repository when the configuration allows it
  by name with `allowPublic`. That requires `allowedLogins`, the list of GitHub
  accounts that may sign in, because GitHub lets every account read a public
  repository. The default is unchanged: a public repository is refused.
- Go-to-definition and find-references in the workspace, for TypeScript, from
  the index the `review-index.yml` workflow builds. The service decodes the
  index itself, checks it against the commit's files, and follows a definition
  only where the text at the target is the same word. Every result is labelled
  with where it came from: the CI-built index, text search, a package outside
  the repository, or not found. A commit with no index, or one whose index job
  is still running or failed, falls back to text search and says so. A result
  can be reported as wrong, which writes a log line.

- `reviewer init` writes a second workflow, `.github/workflows/review-index.yml`,
  into a repository with a root `tsconfig.json`. On every push it builds a
  navigation index of the TypeScript code and saves it as a workflow artifact,
  for the review workspace described in `docs/designs/review-workspace.md`
  (ADR-0034). An existing install gains this one file on its next `init`; every
  other file is left as it is. Deleting the workflow turns that navigation off
  and changes nothing else.
- `reviewer outcomes`, a read-only measurement of the pull requests merged in a
  window (default 90 days), for `docs/designs/risk-gated-merge.md`: the median
  and 90th percentile hours from ready for review to the first human approval,
  how many touched only the directories given with `--allowlist` (counted
  strictly, added or modified files only, and natively, every changed path),
  which were reverted, modified later or hotfixed afterwards, and whether the
  first human review led to changes in the files it commented on. A later
  change is a line the later pull request removed or changed that GitHub's
  GraphQL blame, at that pull request's merge base, credits to a commit GitHub
  says this pull request introduced, however it was merged. A line changed again
  in between counts against the change in between, and a later pull request
  branched before this one merged does not count; the output says both. A merge
  base, blame or commit lookup that cannot be read, or a run past its bound of
  200 commit lookups, leaves the pull request `not-checked` with the reason. It
  also lists merged pull requests with no `<!-- rv:risk -->` comment from this
  tool, and per `risk/` label how often it fired and the median hours to first
  approval with and without it.
  `--only-unreviewed` lists only the merges no human reviewed. Markdown or CSV;
  a partial read prints what it has and says what it could not read.
- `reviewer owners check`, a CODEOWNERS lint for the docs-only merge class in
  `docs/designs/risk-gated-merge.md`. It fails unless the first rule owns `*`,
  CODEOWNERS owns itself, every rule with no owner is a directory, every owner
  is a team rather than a person, no symbolic link sits on an unowned path, and
  nothing on the never-allowlist is unowned: agent instruction files, `.claude/`,
  `.github/`, `.review/`, `docs/adr/`, the `guidance:` paths and
  `laneB.promptDir`, and every file a `//go:embed` directive names. It lists
  every violation with its CODEOWNERS line. It is a check, not a review, so it
  exits 1 on a failure, as `rules test` does (ADR-0040).
  `docs/merge-classes.md` is the setup guide: the CODEOWNERS template, the
  ruleset settings, the lint as a required check, the sandbox steps that must
  pass first, the failure policy and the rollback.
- `reviewer risk --pr N`, the advisory risk record (ADR-0039): one comment,
  updated in place, and labels from a fixed set (`risk/auth`, `risk/data`,
  `risk/ci`, `risk/deps`, `risk/infra`, `risk/wide`, `risk/reach`,
  `risk/history`, `risk/review-config`), each naming a reason to look. It reads
  the risk map (built-in patterns plus `.review/risk.yaml`), CODEOWNERS, file
  history and the `review-index.yml` index at the merge base, so a pull request
  cannot change its own record. It removes only labels its own earlier comment
  lists, which needs `github.selfLogin` set for a workflow token. It decides
  nothing and exits 0 after its first API call whatever fails, saying what in
  the comment; a usage or configuration error exits 2. Drafts are skipped.
  `--dry-run` prints the comment and the label changes.
- The action's `mode` input: `review` (the default) or `risk`, which runs
  `reviewer risk` with the same install steps.
- `reviewer init` writes a `risk` job into `review.yml`, commented out, with its
  own permissions (`contents: read`, `pull-requests: write`, `actions: read`),
  skipping drafts. The workflow's trigger gains `ready_for_review`, so an
  existing install that re-runs `init --force` also re-reviews a draft when it
  is marked ready.

## [0.1.0] - 2026-09-16

### Added

- Deterministic lane: secrets (gitleaks), convention patterns (opengrep),
  vulnerable dependencies this change introduces (osv-scanner), and the
  TypeScript analyzers — types, lint, layering, dead code, type coverage, and the
  tests covering the files you changed.
- Model lane, off by default, behind a structural secrets gate: six model access
  paths chosen at install, every finding put back to be disproved before it is
  emitted, and taste categories capped in code rather than by asking nicely.
- A plugin protocol, spoken by every analyzer including the first-party ones, with
  a Go SDK and a worked example in POSIX shell.
- `reviewer init`, which inspects a repository and writes what it detected,
  printing what it could not work out and what each gap costs.
- Two CI surfaces: a GitHub Action and a local poller.
- `reviewer metrics`, reporting acceptance per rule, so a rule nobody acts on can
  be deleted on evidence.
- `tools/audithistory`, which scans every object in the history — not the working
  tree — for detail belonging to somewhere else and for files under a licence
  incompatible with MIT. Run on every pull request and on `main`.
