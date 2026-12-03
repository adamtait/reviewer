<!-- SPDX-License-Identifier: MIT -->
# reviewer

Automated code review that comments on a pull request the way a careful colleague
would: about the lines you changed, with a reason, and never about anything it
cannot point at.

It runs two lanes. The **deterministic lane** is the product — types, lint,
layering, secrets, dead code, vulnerable dependencies, type coverage, failing
tests, and your own conventions written as patterns. The **model lane** is the
addition, for the things a pattern matcher cannot see, and it is off until you turn
it on.

It never fails your build. Whatever it finds, and whatever fails while it looks, it
exits 0.

## Install

```
go install github.com/adamtait/reviewer/cmd/reviewer@latest
```

Or download a binary from [Releases](https://github.com/adamtait/reviewer/releases)
and verify it against the published checksums.

## Set it up in a repository

From the root of the repository you want reviewed:

```
reviewer init --dry-run     # see exactly what it would write, and why
reviewer init               # write it
```

`init` inspects the repository once and writes plain, tracked files: a
`.review/config.yaml` describing what runs, a GitHub Actions workflow, and an
agent skill. Every value it writes was detected, and a wrong one is a one-line fix
rather than a bug report against a heuristic.

It prints what it could not work out, and what each gap costs — "no ESLint flat
config: the eslint analyzer declines rather than inventing rules" — because the
failure mode of an installer is an install that looks successful and reviews less
than you expect.

Then do the two things it tells you to: install the plugin devDependency it names,
and fill in the release version and checksum in the generated workflow.

## Use it

```
reviewer --staged              # what you are about to commit
reviewer --base main           # a branch, against its merge base
reviewer --pr 42               # a pull request, posting comments
```

Nothing is ever reported outside the lines you changed. A pre-existing problem two
lines away is real and is not this change's to fix, and reporting it is the fastest
way to teach a team to ignore the tool.

To measure what happened to the pull requests that merged, without writing
anything to GitHub:

```
reviewer outcomes --since 90d --allowlist docs/                   # a summary in markdown
reviewer outcomes --allowlist docs/ --allowlist guides/ --format csv   # one row per pull request
reviewer outcomes --only-unreviewed                               # the merges nobody reviewed
reviewer outcomes --by-bot --agents .review/agents.yaml           # one row per bot account
reviewer outcomes --since 180d --recompute-risk                   # risk labels for older merges too
```

It reports the median and 90th percentile hours from ready for review to the first
human approval; how many pull requests only touched the `--allowlist` directories
(a directory, never a file extension), counted strictly (only added or modified
files) and natively (every changed path, removals and renames included); whether
each was `reverted` (a later pull request whose title or description says it
reverts this one, by GitHub's convention or a title starting "Revert #N", and whose
content undoes it: every file, or part of one and nothing else there; a title the
content does not bear out is counted apart and not as reverted), `modified-later` (a pull
request merged within 14 days removed or changed a line that GitHub's blame, at
that pull request's merge base, credits to a commit this one introduced, whether it
was squashed, rebased or merged with a merge commit), `hotfixed` (modified later by
a pull request with a word such as fix, bug or revert in its title or branch, or a
phrase such as "fixes #N" naming this one in its description), `not-checked` (the
merge base, the blame or a commit's pull request could not be read, or the run
reached its bound of 200 commit lookups) or `clean`. A line changed again in between counts
against the change in between, and a later pull request branched before this one
merged never saw its lines and does not count. It reports whether the first human
review was followed by changes to the files it commented on
(`changed-after-review`, `unchanged-after-review`, `no-review`). It also lists the
merged pull requests with no `<!-- rv:risk -->` comment from this tool, and, per
`risk/` label, how often it fired, the median hours to first approval with and
without it, and how many of the pull requests it fired on were reverted, hotfixed
or modified later. The labels are the ones in the hidden list of this tool's own
risk comment, not the pull request's labels, which anybody can set; without
`github.selfLogin` (or a token that can say who it is) no list is trusted and none
is read. `--recompute-risk` computes the labels for each pull request without such
a comment (one merged before the risk job ran, from a fork, or whose job failed)
at its merge base, as `reviewer risk` would have: that commit's risk map,
CODEOWNERS, file history and index, with this version's rules. That is up to
about 30 more API calls per such pull request. A label whose input could not be
read, such as reach once the index has expired, is reported as undecided rather
than absent.

Per pull request it also reports the author's account type, the head and merge
commits, the CI conclusion at the merge commit (`failure` if any check run or
status failed, `success` if every one succeeded, otherwise `none`; `unknown` if the
token cannot read checks or statuses), and whether rule stages 1 and 2 of
`merge-gate` would have admitted it at the revision a person first reviewed
(`pass` or a reason code). Stage 1 needs the ownership snapshot and the agent
register, given with `--owners-snapshot FILE` and `--agents FILE`; a snapshot made
after the pull requests replays them all, and one more than 30 days older than a
revision is stale for it, as the gate would find. A replay cannot know write
permission at the time, the kill switch, pauses, incidents, caps, size limits or
drafts, and says so. For each pull request a person reviewed, it says whether that
reviewer's own merged pull requests in the window carry an agent's
`Co-authored-by` trailer. `--by-bot` prints one row per bot account instead: what
merged, what was reverted, hotfixed or modified later, and what a person sent
back. It reads the repository from config, or from `--repo OWNER/NAME`.

## What you get

```
src/domain/order.ts
       4  error    types/TS2322   Type 'number' is not assignable to type 'string'.
      12  warning  dead/unused-export  `formatTotal` is exported here and nothing
                   imports it. (medium confidence)
```

Two things decide how a finding is presented, and they answer different questions:

- **Confidence** decides how loudly. Only high-confidence findings become inline
  comments; everything else goes into one collapsed summary, which is the right
  place for anything arguable.
- **Lane** decides what kind of claim it is. A finding marked `model` came from a
  model reading your diff — frequently right, and a judgement. Everything else came
  from a compiler or a pattern match.

## The analyzers

| Analyzer | Needs | Reports |
|---|---|---|
| `gitleaks` | the `gitleaks` binary | credentials in the diff — and stops the model lane when it finds one |
| `opengrep` | the `opengrep` binary and your rules | your own conventions, written as patterns |
| `osv` | the `osv-scanner` binary | vulnerabilities **this change introduces**, by scanning the lockfile twice |
| `tsc` | a tsconfig | type errors, attributed to the lines you changed |
| `eslint` | a flat config | your lint rules, using your config |
| `dependency-cruiser` | its config | layering violations, on the import that creates them |
| `knip` | a knip config | exports and dependencies nothing uses |
| `type-coverage` | a tsconfig | a drop in typed-ness against a recorded baseline |
| `changed-tests` | vitest or jest | your own tests, for the files you changed |
| `model-review` | a configured provider | the rest — see [docs/providers.md](docs/providers.md) |

Every one of them declines with a reason rather than guessing. Nothing is bundled:
the TypeScript analyzers use *your* typescript, *your* eslint, *your* rules, so a
finding is one you can reproduce.

## Your own conventions

The review comments a team repeats are usually patterns, and a pattern is free to
check. Write them as [Opengrep rules](docs/writing-rules.md) in `.review/rules/`,
with a test case that matches and one that does not, and `reviewer rules test`
checks both.

## Risk labels

`reviewer risk` tells a reviewer where to look first. It attaches one comment,
updated in place on every push, and labels from a fixed set, each naming a reason
to look:

| Label | Set when |
|---|---|
| `risk/auth`, `risk/data`, `risk/ci`, `risk/deps`, `risk/infra` | a changed path, at either end of a rename, matches that label's patterns |
| `risk/wide` | the change crosses 3 or more CODEOWNERS groups, or more than 40 files change |
| `risk/reach` | a changed TypeScript symbol is used from 10 or more other files |
| `risk/history` | a changed file had a `Revert "…"` commit in the 180 days before the merge base |
| `risk/review-config` | the change touches `.review/`, `.github/` or a CODEOWNERS file |

```
reviewer risk --pr 42 --dry-run   # print the comment and the label changes
reviewer risk --pr 42             # post them
```

It is advisory: it decides nothing, blocks nothing, and exits 0 whatever it finds
or fails at, saying in the comment what it could not check. No label means no
rule matched; it does not mean the change is safe, and the comment says so every
time. Everything that decides the labels is read from the merge base, not the pull
request, so a pull request cannot change its own record: the built-in patterns
plus a repository's additions in `.review/risk.yaml` (which can add patterns to the
five path labels and nothing else), CODEOWNERS, the base branch's history, and the
index `review-index.yml` builds on every push (without it, `risk/reach` is not
available and the comment says why). History is read for the 20 most-changed
files; when there are more, the comment says so, a hidden
`<!-- rv:risk-incomplete history -->` line marks the record, and a
`risk/history` label set earlier is kept rather than removed.

```yaml
# .review/risk.yaml
version: 1
add:
  risk/auth: ["src/session/**", "src/tokens/**"]
  risk/data: ["db/**"]
```

It removes only a label it set itself, named in its own earlier comment, and never
one a person set. To know which comments are its own it needs the token's login:
GitHub tells a personal token, but not a workflow's `GITHUB_TOKEN`, so set
`github.selfLogin: github-actions[bot]` in `.review/config.yaml`; without it, it
only adds labels. `reviewer init` writes the job into `review.yml` commented out,
with its own permissions (`contents: read`, `pull-requests: write`, and `actions:
read` for the index) and skipping drafts. A workflow token with only
`pull-requests: write` may create and remove labels on a pull request from the
same repository (checked on github.com); a fork's token is read-only, so a fork's
pull request gets no record. See ADR-0039.

## Docs-only merges

A repository can let pull requests that change only documentation merge without
an approval, using GitHub's own settings: CODEOWNERS owns every path except a list
of documentation directories, and the ruleset requires code-owner review with 0
approvals. A wrong CODEOWNERS file then removes review with no visible sign, so
the setup makes this lint a required check:

```
reviewer owners check
```

It fails, and exits 1, unless the first rule owns `*`, CODEOWNERS owns itself,
every rule with no owner is a directory, and nothing a model, an agent or the build
reads is left unowned: agent instruction files, `.github/`, `.review/`, the
model lane's guidance and prompts, and files a `//go:embed` directive names. It is
a check, not a review, which is why it can fail (ADR-0040). Read
[docs/merge-classes.md](docs/merge-classes.md) before changing a ruleset: the
GitHub behaviour it depends on is unverified until its sandbox steps have run.

## The model lane

Off by default. Six access paths — four APIs and two that drive a CLI you are
already signed in to — chosen at install. See [docs/providers.md](docs/providers.md).

Three things about it are worth knowing before you turn it on:

- **It cannot run when a credential is in the diff.** That is structural, not a
  check: the secrets scan runs first and the model lane is on the far side of it.
- **Every finding is disproved before it is emitted.** A second pass tries to show
  each one is wrong, and only findings that survive a *specific* refutation are
  posted.
- **Taste categories cannot claim high confidence.** That ceiling is in code, not
  in the prompt.

## Writing a plugin

Every analyzer reaches the core the same way, first-party ones included: a
subprocess speaking newline-delimited JSON over stdio. There is no SDK requirement
and no build step — the example plugin is forty lines of POSIX shell.

See [docs/plugin-protocol.md](docs/plugin-protocol.md).

## The review workspace

A second program in this repository, `cmd/workspace`, is a small web service for
the human half of a review. You sign in with a read-only GitHub token, open a pull
request, and read it with the whole repository at that commit to hand: the
description and the diff, any file, text search, go-to-definition and references
for TypeScript from an index your own CI builds, and an assistant you can ask about
the code on screen. It reads everything from GitHub as you, stores nothing, and
never runs the code it shows. Comments stay on GitHub.

It has not yet been used by a team. To deploy one, see
[docs/workspace.md](docs/workspace.md).

## Documentation

- [How it fits together](docs/architecture.md)
- [Running the review workspace](docs/workspace.md)
- [Writing convention rules](docs/writing-rules.md)
- [Docs-only merges](docs/merge-classes.md)
- [Model access paths](docs/providers.md)
- [The plugin protocol](docs/plugin-protocol.md)
- [Architecture decisions](docs/adr/) — every significant decision, why, and what
  was rejected
- [Contributing](CONTRIBUTING.md)

## Licence

MIT. See [LICENSE](LICENSE) and [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
