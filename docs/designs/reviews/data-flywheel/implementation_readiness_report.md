<!-- SPDX-License-Identifier: MIT -->
# Goldfish Review Report

**Target:** `/home/user/workspace/reviewer/.claude/worktrees/risk-flywheel/docs/designs/data-flywheel.md` (`L813-L1193`, Detailed Implementation Plan and Verification Plan). Lines `L1-L812` were read for context only. Findings cite them only as evidence.

**Stage:** 9, Implementation Readiness Test. Uninterrupted mode: one pass, no review loop. `Mode: REVIEW`. Date: 2026-11-29.

**Standard:** `/home/user/.claude/plugins/cache/egm/egm/0.1.1/resources/document_standards/implementation-readiness-standard.md`, used by the implementation readiness and codebase details lenses. The style lens used no standard.

**Context given to every reviewer:**
- `docs/designs/risk-gated-merge.md` (the parent design, "the design under #41")
- `docs/designs/briefs/data-flywheel-radar-lessons.md`
- `docs/designs/trials/risk-gated-merge-baseline.md`
- `docs/designs/briefs/data-flywheel-concepts_brief.md`

Code paths are relative to the repository root, `/home/user/workspace/reviewer/.claude/worktrees/risk-flywheel`. "Design line" means a line of the target outside the reviewed range.

## Reviewer Status

| Reviewer | Status | Reported (Blocker / Major / Nit) | Reviewer's verdict |
| --- | --- | --- | --- |
| `egm-implementation-readiness` | completed | 2 / 21 / 11 | Not ready |
| `egm-codebase-details` | completed | 1 / 21 / 10 | Does not meet the zero-decision rule |
| `egm-style` | completed | 2 / 21 / 25 | Two blockers |

Every reviewer completed on the first attempt, so none was retried.

**After deduplication:** 4 Blocker, 32 Major, 16 Nit. That is 52 findings from 114 reported. A finding raised by more than one lens names every lens that raised it. Its ID takes the prefix of the lens that raised it at the highest severity or in the most detail: IR (implementation readiness), CB (codebase details), STY (style). Where lenses gave a shared finding different severities, this report keeps the highest and adds a severity note. Blockers are ordered by seriousness. Major and Nit findings follow the plan's order.

**Verification notes:**
- **Re-checked against the files by the synthesizer.** These citations support findings below:
  - `internal/workspace/assistant/tools.go:36-74` (six tools, including `read_description`)
  - `internal/ghclient/stream.go:166-209` (`ListWorkflowRuns` requires `headSHA` and filters by event; three-page bound; per-run artifact listing)
  - `internal/diff/diff.go:116` (unexported `git`)
  - `action.yml:54-56`, `:64-74` (modes `review|risk` only; base-ref check)
  - `cmd/reviewer/main.go:52-63` (`exitCode` returns 0 for ordinary errors)
  - `cmd/reviewer/flags.go:134-157` (two-word subcommands require a verb)
  - `cmd/reviewer/outcomes.go:86-89`, `:114-125`, `:363-373`; `cmd/reviewer/riskcmd.go:486-513`
  - `internal/ghclient/write.go:13-20`; `internal/installer/write.go:26-29`
  - `docs/adr/0004-repo-specific-values-behind-config.md:2`; `Makefile:29`; `.github/workflows/release.yml:127`
  - Design lines 36, 143, 328, 368-395, 466, 767
- **Plan references the reviewers found accurate** (not findings):
  - `internal/builtin/laneb.go:48` (`req.Base`)
  - `cmd/reviewer/outcomes.go:307-311`
  - `cmd/reviewer/riskcmd.go:102`, `:319`, and the 180-day window (`riskcmd.go:35`)
  - `reporters.ParseRiskLabels` (`internal/reporters/risk.go:117`)
  - `internal/workspace/{source,gateway,scan,obs}` exist, and only `cmd/workspace` and `internal/workspace` import them
  - `serviceDirs` and the `model.NewConverser` rule exist in `internal/workspace/rules_test.go`
  - `deploy/gcp/main.tf:151-152`; ADR-0010; the PR-57a precedent
  - `make build`, `make test`, `make check` and `tools/checkadrs` exist. The new ADR numbers fit `checkadrs`' naming and gap rules (`tools/checkadrs/main.go:173-188`).
  - `internal/policy`, `cmd/merge-gate` and `merge-gate.yml.tmpl` are correctly described as files PR-61 to PR-66 create
- **Unverified.** No reviewer could check these from files:
  - GitHub behaviour: whether `id-token: write` is needed for keyless federation; run IDs across re-run attempts; whether a scheduled job can re-run a required check, and with what permission; a repository-level artifact listing by name; the pulls API permissions a read-only judge token needs; comparison paging past 250 commits.
  - Cloud behaviour: object versioning combined with a locked retention policy.
  - CLI behaviour: whether `codex exec` runs outside a git repository.

## Prioritized Findings (Blockers -> Major -> Nits)

### Blocker

#### IR-1. Jobs that must read the store have no read access and no step that reads it - Severity: Blocker
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L999-L1007` (item 21), `L1018-L1025` (item 23), `L1027-L1037` (item 24), `L1045-L1049` (item 26), `L1074-L1081` (item 30)
* **Discrepancy Description**:
  * Item 21 gives the workflow service account "object-create access only". It gives read access to named maintainers only (`L1005-L1006`).
  * Item 23 says `reviewer` writes files only and has no cloud client (`L1024-L1025`).
  * Several jobs still have to read the store or the bucket:
    * The scan reads "earlier draws from a downloaded copy of the store" (`L1032-L1033`). It also enforces a weekly cost ceiling, which needs past spend (`L1034`).
    * The trip job checks "that the retention lock holds and no rejection or holdout record has disappeared" (`L1036-L1037`). That needs bucket metadata and an object listing.
    * `reviewer judge record` must know whether an earlier head was rejected (design lines 389-392).
    * `judge report` and `refit report` read "a downloaded copy of the store" (`L1079`, `L1166`).
  * No item names a download or listing step, the identity that runs it, or the directory and flag that pass the copy to `reviewer`.
  * Part D's permission lists (design lines 371-380) have no `id-token: write`, and item 26 grants "only the permissions listed in Part D". Keyless federation normally needs `id-token: write` on the job (unverified). This repository already uses it for npm provenance (`.github/workflows/release.yml:127`). The plan does not say which jobs hold the identity.
* **Rationale & Recommendation**: Two of the plan's guarantees rest on these reads: a holdout draw is made once, and a rejection sticks (design lines 389-392). As written, neither can be built. For each job, state:
  * its access (for example create, get and list, but no delete or overwrite) and on which prefixes;
  * whether it gets `id-token: write`;
  * the workflow step that downloads which prefixes, and to which directory;
  * the `reviewer` flag that points `scan`, `trip`, `judge record`, `judge report` and `refit report` at that directory;
  * the file `trip` reads for the lock and listing check (for example saved `gcloud storage buckets describe` and `ls --json` output);
  * that a failed download means no dispatch and a non-zero exit.

  Update the Privacy requirement (design line 767, "readable by named maintainers only") to match.
* **Severity note:** `egm-implementation-readiness` rated this Blocker. `egm-codebase-details` (its M8, M12) and `egm-style` (its M9) rated parts of it Major.

#### IR-2. The workflow layout is undefined: one file or four, what the trust binding admits, and how the jobs get the binary - Severity: Blocker
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-style`, `egm-codebase-details`
* **Affected Scope:** `L844-L847` (item 1), `L1003-L1005` (item 21), `L1045-L1049` (item 26), `L1083-L1086` (item 31), `L1107-L1108` (item 34), `L1136-L1137` (item 39)
* **Discrepancy Description**:
  * Part D says "Four workflows on the default branch" (design line 368). Items 26 and 31 put the scan, trip, reveal, judge and record jobs into one `flywheel.yml.tmpl`. Item 1 refers to "a run of the judge workflow" (`L845`).
  * Two security checks filter by workflow file:
    * the identity provider "admits only ... the trusted workflow files" (`L1004`);
    * `artifact.go` "finds a run by workflow file, event, default branch and success" (`L1107`).

    With one file, a successful scan-only or trip-only run cannot be told apart from a record run, and the store identity cannot be limited to the jobs that should write. Artifacts are listed per run, not per job (`ListRunArtifacts`, `internal/ghclient/stream.go:194-209`), so the gate cannot tell which job uploaded `judge-<patch id>`.
  * "Dispatched by the scan" (`L1086`) dispatches a workflow, not a job. The plan does not specify the dispatch inputs (pull request number, patch identity, canary flag), how each job is selected, or how the judge's files reach the record job.
  * The jobs have no way to install `reviewer`. `action.yml` accepts only the modes `review` and `risk` (`action.yml:54-56`), and it fails without `origin/${base_ref}` (`action.yml:64-74`). `github.base_ref` is empty on schedule and dispatch events. No item changes `action.yml` or adds an install step.
  * The judge job runs the gateway's credential scan, which needs the gitleaks binary at start (`internal/workspace/scan/scan.go:71-83`). No install step is listed.
  * Logins are replaced by keyed hashes (item 22, `L1016`), but no secret is named for the key.
* **Rationale & Recommendation**: An implementer cannot tell how many template files to write, and both trust checks depend on that answer. Choose a layout, name the file paths once, and use those names in items 1, 21, 26, 31, 34 and 39. There are two options:
  * Separate files, for example `flywheel-scan.yml`, `flywheel-judge.yml` (judge and record jobs), `flywheel-trip.yml` and `flywheel-reveal.yml`. Give each its triggers, `workflow_dispatch` inputs, permissions and secrets.
  * One file that selects jobs by a dispatch input. The trust checks must then also check that input.

  Also add:
  * an install mechanism: new `action.yml` modes that skip the base-ref check, or a pinned install step with a checksum, as `action.yml:76-96` does;
  * a pinned gitleaks install;
  * the name of the secret that holds the hash key.
* **Severity note:** `egm-implementation-readiness` and `egm-style` rated this Blocker. `egm-codebase-details` rated it Major (its M12, M13).

#### STY-1. "Turns the stage off" can be read as fail-open, and closing a pause issue resumes a class without review - Severity: Blocker
* **Reviewer Lens:** `egm-style`, `egm-implementation-readiness`
* **Affected Scope:** `L1035-L1036` (item 24), `L1039-L1043` (item 25), `L1103-L1104` (item 34), `L1139` (item 39)
* **Discrepancy Description**:
  * Item 39 says "An open pause issue for stage 4 (from a canary) turns the stage off." Stage 4 is a veto ("Learned, may only reject", design line 36). Turning a veto off removes its rejections, so a failed canary would make more pull requests eligible. F8 says a canary pass "suspends it" (design line 143), which is just as ambiguous.
  * No item defines the pause issue's title, label or body. The gate has nothing to parse to learn which class, repository or stage a pause names.
  * The gate reads "open pause issues ... compared with `resumed_at`" (`L1103-L1104`). So whoever closes the issue resumes the class. The design says resuming needs a reviewed policy change (design line 466).
  * Part F's resume rule uses a class's `resumed_at`. A stage-4 pause names a stage, not a class, so it has no way to resume.
* **Rationale & Recommendation**: Read literally, the canary safety path fails open. Fix it in four steps:
  * State: "While a stage-4 pause issue is open, stage 4 fails for every class that requires it, and those pull requests get 'waiting: needs a human review'."
  * Define the issue format: a label, a title, and a line a program can parse that names the class or the stage.
  * Count every matching issue opened after the relevant `resumed_at`, open or closed, so that closing an issue resumes nothing.
  * Give stage 4 its own `resumed_at`, or state how it resumes.
* **Severity note:** `egm-style` rated this Blocker. `egm-implementation-readiness` rated it Major (its M12).

#### CB-1. Item 18 describes the assistant's tools wrongly - Severity: Blocker
* **Reviewer Lens:** `egm-codebase-details`, `egm-implementation-readiness`, `egm-style`
* **Affected Scope:** `L981-L986` (item 18)
* **Discrepancy Description**:
  * The assistant has six tools, not five: `search_text`, `read_file`, `find_definition`, `find_references`, `list_changed_files` and `read_description` (`internal/workspace/assistant/tools.go:36-74`). `assistant_test.go:111-124` checks all six, in order.
  * The plan says the assistant "keeps `find_definition` and `find_references` and imports the other three". That leaves `read_description` with no home, and the judge needs the description as untrusted data (item 28, `L1059-L1060`).
  * `list_changed_files` reads `Subject.Pull` (`tools.go:368-386`; types at `internal/workspace/assistant/assistant.go:70-82`), not a commit. `source.Commit` holds only entries, kinds, text and size (`internal/workspace/source/archive.go:45-50`), so "working over an `internal/source.Commit`" cannot serve this tool.
  * The tools that move and the tools that stay share helpers: `spec` (`tools.go:86`), `arguments` (`:92`), `textOf` (`:104`), `shown` (`:119`), `numbered` (`:203`) and the constants at `:21-29`.
  * Neither `assistant.go` nor `assistant_test.go` is in the file list. `assistant_test.go:138-313` tests the tools that move.
* **Rationale & Recommendation**: FW-7's judge depends on these tools, and the step as written needs design decisions before it can start.
  * Give `internal/codetools` an input type (`Commit` plus a `Pull` type moved from `assistant.go:70-82`) and a constructor signature, for example `codetools.Tools(commit *source.Commit, pull *Pull) []gateway.Tool`.
  * Decide where `read_description` goes.
  * Export the shared helpers rather than copy them.
  * List `assistant.go` and `assistant_test.go` (Modify) and name the codetools test file.
  * Keep the tool order that `assistant_test.go:124` checks.
* **Severity note:** `egm-codebase-details` rated this Blocker. `egm-implementation-readiness` (its M8) and `egm-style` (its M8) rated it Major.

### Major

#### IR-3. Reading guidance at the base commit: a private helper, a staged-mode regression, and a contradiction with Part A - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L855-L869` (items 2 and 3)
* **Discrepancy Description**:
  * **Private helper.** "`internal/diff`'s existing git helper" is the unexported `git` (`internal/diff/diff.go:116`), which `internal/laneb` cannot call. A new exported function is needed, and `internal/diff/diff.go` and `diff_test.go` are not listed. `diff.HasCommit` (`diff.go:229-232`) already answers whether the base is available.
  * **Contradiction.** Part A says guidance is read "through the contents API" (design line 328), which means `ghclient.GetContentsAt` (`internal/ghclient/client.go:405`). The plan says `git show`.
  * **Staged runs.** These reach `Gather` with an empty base (`cmd/reviewer/run.go:192-195`; `internal/builtin/laneb.go:38` lets them through). As written, every pre-commit and agent run loses its guidance and gets a warning.
  * **Bounds.** `readUnder` checks containment, accepts regular files only, and caps reads at 1 MiB (`internal/laneb/gather.go:60-125`). `git()` reads its whole output into memory (`diff.go:119`).
  * **The path list.** It comes from `cfg.Guidance`, loaded from the checkout (`internal/config/load.go:41`, `gather.go:39`). The plan does not say whether the list is also read at the base.
  * **An existing test will fail.** `TestGatherReadsOnlyWhatConfigNames` writes the guidance file into the working tree without committing it, and expects it in the prompt (`internal/laneb/assemble_test.go:163-185`). There is no `gather_test.go`; Gather's tests are in `assemble_test.go:159-236`.
* **Rationale & Recommendation**:
  * Add `internal/diff/diff.go` with a stated signature, for example `ShowFile(ctx, root, rev, path string, max int64) (string, bool, error)`.
  * Choose git or the contents API, and align Part A.
  * Read at `HEAD` in staged mode, and add a staged-mode test.
  * Say where the guidance list is read from.
  * Keep the 1 MiB bound and the "outside the repository" refusal that `assemble_test.go:219` checks.
  * Name `assemble_test.go` and say how the existing test changes.

#### IR-4. Item 4's empty working directory: CLI behaviour and relative tool paths - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
* **Affected Scope:** `L871-L875` (item 4)
* **Discrepancy Description**:
  * The codex provider runs `exec --json --model ...` (`internal/model/clisub.go:64-69`). Whether `codex exec` refuses to run outside a git repository without an extra flag is unverified.
  * The planned test only checks that the directory is empty, using fake scripts (`clisub_test.go:20, 38`). It would not catch a refusal, which would show only as a "lane did not run" warning.
  * A relative `tools.*.path` (`internal/config/config.go:64-67`; `clisub.go:48-51, 75`) is found by `LookPath` from the process directory. Once `cmd.Dir` is set, Go resolves a relative path against the new directory. This is Go's documented behaviour; no reviewer ran it.
  * The directory's mode, and its removal on the kill path (`clisub.go:108-113`), are not stated.
* **Rationale & Recommendation**:
  * Make the tool path absolute before setting `cmd.Dir`.
  * State any flags each CLI needs.
  * Add a manual run of both real CLIs to FW-0.
  * State the directory's mode and that it is removed on every exit path.
* **Severity note:** `egm-implementation-readiness` rated this Major. `egm-codebase-details` rated the relative-path part Nit.

#### IR-5. Revert detector: no matching rule, no expected results, and existing code not addressed - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L884-L891` (item 6), `L909` (item 8)
* **Discrepancy Description**:
  * **Matching rule.** "Patches invert ... file by file" does not say whether a partial inversion counts. It does not say how to compare patches whose line numbers come from different bases (line content, whitespace, renames).
  * **Expected results.** The tests name cases (a partial revert, a revert of a revert) but give no expected result.
  * **Missing patches.** These are not handled. GitHub omits patches for large diffs (`internal/ghclient/client.go:156-164`, `cmd/reviewer/outcomes.go:611-616`).
  * **Interface.** No signature or result type is given.
  * **Existing code.** The title and body hints already exist as `findReverts`, `revertBody` and `revertTitle` (`outcomes.go:464-516`); the plan neither moves nor removes them. `findReverts` works from the pull request list alone, including pull requests that were not read (`outcomes.go:253-255`). Content matching needs patches, and those exist only for pull requests that were read (`outcomes.go:257-268`).
  * **"One detector."** `reviewer risk` detects reverts by commit subject (`cmd/reviewer/riskcmd.go:326-331`), so "one revert detector" still leaves two.
* **Rationale & Recommendation**: This detector drives tripwire pauses, so its answers decide when a class pauses.
  * Give the signature, a result type (for example reverted, partial or unknown) and the matching rule.
  * Give an expected result for each test, and add a missing-patch test.
  * Say whether `findReverts` and the riskcmd subject check are replaced or kept as hints.

#### IR-6. `internal/funnel` has no interface, an incomplete stage 2, a third never-qualify list, and inputs that arrive in FW-8 - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L893-L900` (item 7), `L907` (item 8), `L1094-L1099` (item 33)
* **Discrepancy Description**:
  * No signatures, input types or reason-code list are given for `Author` and `Exclusions`.
  * Item 7's stage 2 inputs leave out four inputs defined elsewhere: drafts and forks (funnel table, design line 34), the kill switch (design lines 34 and 314), and the incomplete-history marker that item 9 says "stage 2 treats as not eligible" (`L918`).
  * A compiled never-qualify list already exists as `neverAllowlist` in package `main` (`cmd/reviewer/owners.go:24-36`), so it cannot be imported. PR-62 plans `policy.NeverQualify` and `Evaluate` (`docs/designs/risk-gated-merge.md:1262-1268`). The plan would add a third list.
  * Stage 1 needs inputs that arrive in later steps:
    * the snapshot and register readers (item 33, FW-8);
    * the snapshot command (item 36, FW-8);
    * the class allowlist type (PR-62).

    Yet FW-2 depends on nothing (`L824`), and item 8 reads "an ownership snapshot and register given by file" (`L907`).
  * Outcomes evaluates the stages "at the revision first reviewed". At that revision "people's reviews" always fail, and pauses and caps have no historical value. The plan does not say what outcomes supplies for these.
  * "Pusher accounts" have no API source: `PullRequest` carries only `User` (`internal/ghclient/client.go:41-70`).
  * Ownership matching also needs the CODEOWNERS rules (`internal/codeowners`) and a rule for a snapshot older than CODEOWNERS.
* **Rationale & Recommendation**:
  * Give the Go signatures and the closed reason list.
  * List every stage 2 input with its reason code.
  * Keep one never-qualify list in one importable package, and move `neverAllowlist` into it.
  * Move item 33's decoders into FW-2, or define the formats in funnel.
  * State which inputs outcomes supplies for past pull requests, and where pushers come from.

#### CB-2. Outcomes would trust a hidden risk-label list in anyone's comment - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-implementation-readiness`
* **Affected Scope:** `L902-L910` (item 8)
* **Discrepancy Description**:
  * Item 8 takes risk labels from "the tool's own hidden list (`reporters.ParseRiskLabels`)". But `ParseRiskLabels` leaves authorship to the caller (`internal/reporters/risk.go:114-117`).
  * Outcomes counts any author's marker when it does not know its own login (`cmd/reviewer/outcomes.go:86-89, 363-373`).
  * `findRiskComment` (`cmd/reviewer/riskcmd.go:486-513`) takes the opposite approach. It trusts the list only in a comment the token's own login wrote, and trusts no list when the login is unknown (`riskcmd.go:489-493`).
* **Rationale & Recommendation**: As written, anyone can post a forged `<!-- rv:risk-labels ... -->` line in a comment, and it feeds the target sheet. Reuse `findRiskComment`'s rule for item 8, or move the rule to a shared place. State that no list is trusted when the tool's own login is unknown.

#### IR-7. Outcomes columns are underspecified - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
* **Affected Scope:** `L902-L910` (item 8), `L922-L926` (item 10)
* **Discrepancy Description**:
  * `CheckRunsFor(sha)` and `CombinedStatus(sha)` have no return types. There is no rule for combining check runs and statuses into one conclusion (neutral, skipped, none). The token permissions they need are unverified.
  * `outcomeReader` (`cmd/reviewer/outcomes.go:100-111`) and its test fake must gain the two methods.
  * The snapshot and register file flags are not named, and `flags.go` is not listed. The parser rejects unknown flags (`cmd/reviewer/flags.go:187-193`).
  * The new CSV column names and their order are not given (the existing header is at `outcomes.go:1244-1246`). Nor is the per-label table's denominator. That table can reuse `riskLabelRows` (`outcomes.go:1139-1169`).
* **Rationale & Recommendation**: Specify the return types and the combination rule. Name the flags and list `flags.go`. Give the column names, their order, and the table's denominator.

#### STY-2. The later-problem labels do not match the code's labels - Severity: Major
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L909-L910` (item 8)
* **Discrepancy Description**:
  * Item 8 asks for "a per-label table of later problems (reverted, hotfixed, changed after review)". The code's later-problem labels are `reverted`, `hotfixed` and `modified-later` (`cmd/reviewer/outcomes.go:115-117`).
  * `changed-after-review` (`outcomes.go:123`) is a first-review label. It describes the review, not a problem after merge.
  * "The existing approval-time table" is the `## Risk labels` table (`outcomes.go:1180-1195`), but the plan does not name it.
* **Rationale & Recommendation**: Rewrite as "A per-label table of later problems (`reverted`, `hotfixed`, `modified-later`) beside the existing `## Risk labels` table of hours to first approval."

#### IR-8. Anchoring `reviewer risk` history and the incomplete marker: missing method, missing files, no reader - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L912-L920` (item 9)
* **Discrepancy Description**:
  * **No commit time.** No method returns a commit's time:
    * `Compare` returns only the merge-base SHA (`internal/ghclient/stream.go:120-138`).
    * `ghclient.Commit` holds only the SHA and message (`client.go:449-454`).

    Adding one changes the `riskGitHub` interface (`cmd/reviewer/riskcmd.go:57-72`), possibly `outcomeReader.Compare` (`outcomes.go:108`), and the test fakes. None is listed.
  * **Wording.** The window's end is already the merge base: `ListCommits` is called with the merge base as its ref (`riskcmd.go:322`). Only `since` (`riskcmd.go:319`) changes.
  * **Renderer files.** The marker is drawn by `reporters.RenderRisk` (`internal/reporters/risk.go:57-112`), which sees only `risk.Record`. `ParseRiskLabels` reads only the last line (`risk.go:114-123`), so the marker must sit above the labels line. `internal/reporters/risk.go`, `risk_test.go` and `testdata/golden/risk.md` are not listed.
  * **Format.** The marker's format is not stated against the existing `<!-- rv:risk-labels <list> -->` (`internal/reporters/risk.go:20`).
  * **Overlap with the existing warning.** A capped read already sets `HistoryUnavailable` (`riskcmd.go:204, 312-315`), which gives the "file history not available" warning (`internal/risk/signals.go:116-118`). The type of `HistoryIncomplete`, and how it relates to that field, are not stated, so a capped read may produce two warnings.
  * **Effect on the label.** Today a cap does not hold back the label (`riskcmd.go:296-298`). Whether an incomplete read now holds back `risk/history` is not stated.
  * **Backfill.** "A backfill computes the label" names no command. `reviewer risk --pr N` posts a comment and sets labels unless `--dry-run` is given (`riskcmd.go:567-571, 614-650`), and `--dry-run` prints prose only.
  * **No reader.** "Stage 2 treats as not eligible", but funnel does no I/O, and the gate's inputs (design line 314) leave out the risk comment. No component reads the marker.
  * **Tests.** "Padding past the cap" is jargon, and the backfill test leaves out its precondition.
* **Rationale & Recommendation**:
  * Add a commit-read method with a signature, and list the interface and fakes it changes.
  * Place the marker above the labels line, and list the reporter files and golden file.
  * Define `HistoryIncomplete`'s type and its relation to `HistoryUnavailable`.
  * Name the backfill path and the component that reads the marker.
  * Rewrite the tests with their preconditions, for example: "a pull request whose merge base is more than 180 days old, with a revert on a changed path in the 180 days before it, gets `risk/history`; one with more pre-existing files than `historyFiles` gets the incomplete marker."
* **Severity note:** `egm-implementation-readiness` and `egm-codebase-details` rated this Major. `egm-style` rated its wording points Nit.

#### IR-9. The release listing and the deploy-record action are underspecified - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L945-L971` (items 13 to 16)
* **Discrepancy Description**:
  * **"How it merged".** `PullRequest` has no merge-method field (`internal/ghclient/client.go:41-70`), and the values and their source are not defined.
  * **"Outcomes so far".** Outcome measurement works over a time window (`cmd/reviewer/outcomes.go:229-294`), not over a set of pull requests.
  * **"The previous successful deployment".** There are no `Deployment` or `DeploymentStatus` types, and no algorithm for finding it.
  * **Paging test.** The `CommitsBetween` test "pins what is observed", but a unit test against a fake server observes nothing. The observation needs an FW-0 step.
  * **Unhandled cases.** Commits with no pull request, or with several, are not handled.
  * **Flags.** `--format` and `--repo` are accepted only for metrics and outcomes (`cmd/reviewer/flags.go:221-224, 237-239`).
  * **Deploy status.** A composite action runs as one step. Setting status "at the start and end of the deploy" therefore needs two calls: a mode input, plus the deployment ID passed back. The inputs, and the status on the failure path, are not named.
  * **Order.** Item 14 leaves out CUJ 6's "unreviewed ones first" ordering.
  * **Reuse.** Existing code is not named:
    * `PullRequestsForCommit` (`client.go:362`)
    * `humanReviews` (`outcomes.go:382`)
    * the outcome attribution code (`outcomes.go:229-294, 541-582`)
    * `findRiskComment`
* **Rationale & Recommendation**: Define each item above. Move the paging observation into FW-0, and have the unit test encode the result.
* **Severity note:** `egm-implementation-readiness` rated this Major. `egm-codebase-details` and `egm-style` rated their parts Major or Nit.

#### STY-3. The new `internal/scan` package collides with the scan job and command - Severity: Major
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L975` (item 17), `L1027-L1037` (item 24); also `L827`
* **Discrepancy Description**:
  * `internal/workspace/scan` is a credential scanner (`internal/workspace/scan/scan.go:3`).
  * In this plan "scan" is the job and the command `reviewer scan`, in `cmd/reviewer/scan.go`, which lists open pull requests.
  * After the move, `internal/scan` and `cmd/reviewer/scan.go` would share a name but do unrelated things.
* **Rationale & Recommendation**: Move the package to `internal/secretscan`. In FW-5's table row (`L827`), say "credential scanner".

#### CB-3. The workspace rules tests will fail after the move - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-implementation-readiness`, `egm-style`
* **Affected Scope:** `L988-L991` (item 19)
* **Discrepancy Description**:
  * `in()` uses `HasPrefix(path, pkg+"/")` on paths relative to each `serviceDirs` entry (`internal/workspace/rules_test.go:136-143`).
  * After the move, gateway and scanner files are reached as `../gateway/...` and `../scan/...`. Both the gateway rule (`:168-187`) and the scanner rule (`:147-163`; "only internal/workspace/scan may" at `:155`) then fail.
  * The plan updates only the provider rule. It does not say whether `internal/codetools` and `internal/judge` join `serviceDirs`.
* **Rationale & Recommendation**: Change `in()`. Update the scanner rule as well as the provider rule. State which new packages join `serviceDirs`.
* **Severity note:** `egm-codebase-details` rated this Major. `egm-implementation-readiness` and `egm-style` rated it Nit.

#### IR-10. The store schema, holdout draw, seal and patch-identity format are left to the implementer - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`
* **Affected Scope:** `L1009-L1025` (items 22 and 23), `L1031-L1034` (item 24)
* **Discrepancy Description**:
  * **Fields.** Item 22 lists the record kinds but not each kind's fields. F5 requires this schema to be fixed before the first row.
  * **Holdout.** The plan does not state:
    * whether the draw is per pull request or per class;
    * which share applies when several classes match, or none do;
    * the random source;
    * whether the draw probability is recorded;
    * what happens when the store cannot be read.
  * **Seal.** No hash algorithm, nonce length or canonical serialisation is given.
  * **Patch identity.** No canonical byte format or version is given, though two pinned binaries compute it and the store keeps it.
  * **Login hashing.** No keyed-hash algorithm or key source is given.
  * **Retention.** "Retention per kind" (`L1015`) conflicts with one locked, bucket-wide retention period (the bucket-wide behaviour is unverified).
  * **`shadow`.** "No default" needs a `*bool` or an enum in Go; the plan does not say which.
* **Rationale & Recommendation**: Put these in the plan, or in a schema section that FW-6 copies word for word.

#### CB-4. The patch identity ignores truncated patches and the 300-file cap - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1022-L1024` (item 23)
* **Discrepancy Description**:
  * D4 says "A missing or truncated patch means no identity" (design lines 308-309). Item 23 voids the identity only "if any patch is missing".
  * `CompareFiles` stops at `ghclient.MaxCompareFiles`, which is 300 (`internal/ghclient/client.go:374-395`). Outcomes already treats a 300-file list as possibly truncated (`cmd/reviewer/outcomes.go:458-460`).
* **Rationale & Recommendation**: Rewrite as "none if any file's patch is missing or truncated, or the file list reaches `ghclient.MaxCompareFiles`", reusing that constant.

#### CB-5. The store's object key cannot survive a re-run - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-implementation-readiness`
* **Affected Scope:** `L1014` (item 22)
* **Discrepancy Description**: The object path is `<kind>/<repository id>/<date>/<run id>.jsonl`. With create-only access and a locked retention policy, a re-run that keeps the same run ID cannot write its object. Whether GitHub keeps the run ID across attempts is unverified. The code reads `GITHUB_RUN_ID` (`cmd/reviewer/riskcmd.go:110`).
* **Rationale & Recommendation**: Add the attempt number and the job to the key.
* **Severity note:** `egm-codebase-details` rated this Major. `egm-implementation-readiness` rated it Nit.

#### STY-4. ADR-0004 does not support the claim it is cited for - Severity: Major
* **Reviewer Lens:** `egm-style`, `egm-implementation-readiness`, `egm-codebase-details`
* **Affected Scope:** `L1024-L1025` (item 23)
* **Discrepancy Description**: The plan says "so the binary has no cloud client (ADR-0004)". ADR-0004 is "Route every repository-specific value through Config" (`docs/adr/0004-repo-specific-values-behind-config.md:2`) and says nothing about cloud clients. The closest recorded rationale is ADR-0021: "The project has one non-test Go dependency and that is worth keeping" (`docs/adr/0021-six-model-paths-one-provider-interface.md:87-89`).
* **Rationale & Recommendation**: Cite ADR-0021, or record the rule in ADR-0042.
* **Severity note:** `egm-style` rated this Major. `egm-implementation-readiness` and `egm-codebase-details` rated it Nit.

#### IR-11. The scan, trip and reveal behaviours are not defined - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-style`
* **Affected Scope:** `L1027-L1037` (item 24)
* **Discrepancy Description**:
  * **Candidates.** "Candidates" is not defined. Nor is the "head stops changing" quiet period (design line 316), which is also missing from the target sheet list (`L937-L941`).
  * **Day-one ranking.** No file or values are given for the hand-set size-and-path table.
  * **Cost ceiling.** No method is given for computing spend against the ceiling.
  * **reveal.** It runs on a schedule, but there is no rule for finding newly closed pull requests, no marker that stops a second post, and no comment format.
  * **"Falls behind".** F5 requires the recorder to fail loudly when it falls behind (design line 127). No item implements that check.
  * **trip.** There is no watermark or source for "CI results and deployments copied".
  * **Reuse.** `ListOpenPullRequests` (`internal/ghclient/client.go:288`) is not named for the scan.
  * **Wording.**
    * The scan's entry is a list of nouns ("open pull requests, patch identities ...").
    * The trip's entry uses passives that hide who acts ("CI results and deployments copied").
    * "Because they are records" (`L1029`) is wrong: the commands write records.
    * "At merge or close" (`L1037`) is imprecise for a job that runs on a schedule.
* **Rationale & Recommendation**: Specify each behaviour, its inputs, and the exit status when it fails. Use verbs: "`scan` lists ..., computes ...; `trip` copies ...". Write "because they write records, not reviews" and "on the first run after the pull request merges or closes".
* **Severity note:** `egm-implementation-readiness` rated this Major. `egm-style` rated the wording Nit.

#### IR-12. The CLI flags and exit codes are not specified, and the planned command lines cannot be parsed - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
* **Affected Scope:** `L902-L910`, `L951-L958`, `L1027-L1030`, `L1074-L1081`, `L1115-L1119`, `L1164-L1169`
* **Discrepancy Description**:
  * **Exit codes.**
    * `exitCode` returns 0 for every error except usage and check errors (`cmd/reviewer/main.go:52-63`), and the usage text says "exits 0 whatever it finds" (`cmd/reviewer/flags.go:115-117`). Item 24's "exiting non-zero on failure" has no mechanism.
    * Items 30 and 43 say nothing about exit status, yet item 34 trusts record runs that "succeeded".
  * **`judge`.** `reviewer judge --pr N` cannot coexist with `judge record` and `judge report`.
    * If "judge" is registered in `twoWordSubcommands`, a verb is required (`flags.go:134-157`).
    * If it is not, "record" is rejected as a stray argument (`flags.go:190-193`).
  * **Missing files.**
    * `owners snapshot` needs "snapshot" added at `flags.go:134-137` and dispatch in `main.go:89-91`.
    * `refit report` needs a new subcommand and a `--table` flag.

    Neither item lists `flags.go` or `main.go`.
  * **Unnamed flags.** The outcomes snapshot and register files; the store directory for several commands. `--patch`, `--from`, `--to` and `--deployment` also need validation (`flags.go:202-231`) and usage text (`flags.go:45-118`).
* **Rationale & Recommendation**:
  * Name a new error type and exit code in `main.go`.
  * Give each command's flags, validation rules and exit codes.
  * Give `judge` explicit verbs, for example `judge run`, `judge record` and `judge report`.
  * List `flags.go` and `main.go` in every item that needs them.

#### IR-13. Installer: `write.go` and the destination path are missing, and existing tests will fail - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1045-L1049` (item 26), `L1083-L1086` (item 31)
* **Discrepancy Description**:
  * **`write.go`.** Templates are embedded by explicit `//go:embed` lines and mapped from paths in `renderOne` (`internal/installer/write.go:26-29, 119-144`). An unmapped path renders nothing, silently (`write.go:142-143`). `write.go` is not listed.
  * **`plan_test.go`.** It checks "8 files to create" and "7 files to create" (`internal/installer/plan_test.go:40, 57`), so it will fail.
  * **Destination.** The destination path and the condition for writing it are unnamed. Compare `IndexWorkflowPath` (`plan.go:25-29`) and its TypeScript-only condition (`plan.go:125-134`).
  * **"Commented out, as it does the risk job".** This is a different pattern. The risk job is a commented-out job inside `review.yml` (`plan.go:114`, `workflow_test.go:94-148`), not a wholly commented-out file.
  * **Markers.** Goldens live in the repository-root `testdata/golden/` (`workflow_test.go:40`). "(Modify or Create)" should be stated per file: `plan.go` and `workflow_test.go` exist, `testdata/golden/flywheel.yml` does not.
* **Rationale & Recommendation**: Add `write.go` and `plan_test.go` to the item. Name the destination path, its condition and the golden path. Say what the test asserts for a wholly commented-out file.
* **Severity note:** `egm-implementation-readiness` and `egm-codebase-details` rated this Major. `egm-style` rated the marker point Nit.

#### CB-6. The ADR items are empty, ADR-0045 is undefined, and this ADR log does not allow "amends" - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-style`, `egm-implementation-readiness`
* **Affected Scope:** `L1051` (item 27), `L1088` (item 32), `L1126-L1130` (item 38), `L1171` (item 44)
* **Discrepancy Description**:
  * Items 27, 32 and 44 are headings with no Proposed Changes.
  * ADR-0045 (`L1171`) is not in the "Changes to recorded decisions" table (design lines 508-513), which stops at ADR-0044.
  * The design says ADR-0042 "amends" ADR-0016 and ADR-0024, and ADR-0043 amends ADR-0035 (design line 511). All three are Accepted (`docs/adr/README.md:33, 41, 52`). In this log:
    * accepted ADRs are superseded, never edited (`docs/adr/0000-record-architecture-decisions.md:25-26`);
    * `tools/checkadrs` allows only status-block edits to accepted ADRs (`tools/checkadrs/main.go:251-279`);
    * it requires supersession links in both directions (`main.go:190-219`).

    No status-block edits are listed.
* **Rationale & Recommendation**: Give each ADR item one Proposed Changes line with its decision, its status, and what it supersedes, or "supersedes nothing". List the affected ADR files with their markers, for example "`docs/adr/0016-github-comments-as-the-store.md` (Modify: status block, Superseded by ADR-0042)". Add ADR-0045 to the table.
* **Severity note:** `egm-codebase-details` and `egm-style` rated this Major. `egm-implementation-readiness` rated it Nit.

#### IR-14. The judge's output contract and configuration are undefined - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1055-L1081` (items 28 to 30), `L937-L941` (item 12)
* **Discrepancy Description**:
  * **Output.** `model.ConvRequest` has no structured-output field (`internal/model/converse.go:80-92`). The gateway's answer text arrives only as `Delta` events (`internal/workspace/gateway/gateway.go:395-398`). The plan does not choose between three options:
    * parsing the final text, reusing `laneb.extractJSON` (`internal/laneb/review.go:268`);
    * a submit tool;
    * a new request field, which would touch `internal/model` (not listed).
  * **Verdict schema.** The closed reason list is not given, and `clean` is undefined. There is no rule for naming hunks or matching them for coverage, and missing patches are not handled.
  * **Two configuration locations.**
    * The plan names `.review/judge/` (`L1064`) and `.review/judge.yaml` (`L1079`). The Compatibility section (design lines 782-783) lists only `.review/judge.yaml`.
    * The files under `.review/judge/` are unnamed, and `GetContentsAt` refuses directories (`internal/ghclient/client.go:420-423`).
    * The plan does not say whether the compiled defaults apply when a file is absent, when it is invalid, or both.
  * **Missing settings.** `.review/judge.yaml` lacks:
    * the base URL that `NewConverser` needs (`converse.go:174-182`; precedent in `internal/config/config.go:83-88`);
    * `CallTimeout` and `MaxWait` (`gateway.go:125-138`);
    * the source archive limits (`internal/workspace/source/archive.go:71-77`).

    Item 12 has a "per-run timeout", while item 30 has turn and token limits and no timeout. Some values appear in both the target sheet and `judge.yaml`, with no rule for which governs.
  * **Construction.** How `cmd/reviewer` builds the gateway is not stated: `gateway.Connect` (`gateway.go:165-177`) from `config.Secrets` (`config.go:229`).
  * **Reuse.** Existing code is not named:
    * turn and token limits map onto `gateway.Limits`, and the gateway already stops at its limits (`gateway.go:374-381, 436-439`) and refuses unknown tools (`gateway.go:532-533`);
    * tests can use `gateway.Scripted`, `Asks`, `Says` and `FakeScanner` (`internal/workspace/gateway/fake.go:14-123`).
* **Rationale & Recommendation**:
  * Choose the output mechanism.
  * Give the reason list, define `clean`, and give the hunk-naming rule.
  * Name the files under `.review/judge/`. State that an absent file uses the compiled default from `internal/judge/defaults/`, and that a present but invalid file makes every run return "needs a person".
  * Add the missing settings, and pick either a timeout or turn and token limits, in both places.
  * State that `.review/judge.yaml` takes its shared values from the target sheet.
  * Name how the gateway is built, and reuse `gateway.Limits` and the gateway fakes.
* **Severity note:** all three lenses rated this Major. `egm-implementation-readiness` and `egm-codebase-details` rated the configuration-location point Nit.

#### CB-7. The canary path is incomplete - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-implementation-readiness`
* **Affected Scope:** `L1032-L1043` (items 24 and 25), `L1055-L1072` (items 28 and 29), `L1134-L1139` (item 39)
* **Discrepancy Description**:
  * **No job can open the canary pause issue.**
    * Item 25 limits issue creation to the trip job.
    * The record job has no issues permission.
    * Trip's duties do not include reading canary verdicts.
  * **A canary is not a commit.** A canary is a fixed change, but the judge reads a head commit's archive (design lines 419-420). A `source.Commit` can be built only from an archive with `source.Unpack`, because its fields are unexported (`internal/workspace/source/archive.go:45-50, 86-94`), or fetched by SHA (`internal/workspace/source/store.go:66`).
  * **Labelling.** How canary runs are labelled in store rows is not stated.
* **Rationale & Recommendation**: Name the job that reads canary verdicts and opens the pause, and give it the permission. Choose between a real canary branch and a new in-memory constructor. State how canary rows are labelled.

#### IR-15. The gate cannot find the judge and holdout artifacts with the lookup the plan names - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1033` (item 24), `L1077-L1078` (item 30), `L1101-L1113` (items 34 and 35), `L1134-L1139` (item 39)
* **Discrepancy Description**:
  * **Head SHA filter.** `ListWorkflowRuns(ctx, repo, workflowFile, headSHA, event)` already filters by event, and it always filters by head SHA (`internal/ghclient/stream.go:171-192`). Scan and record runs carry the default-branch tip, not the pull request's head, and the gate does not know that SHA. Item 35's "filters by event and branch" describes the change wrongly.
  * **Search depth and budget.** `wrapped` reads at most 3 pages (`stream.go:166-169`), about 300 runs, and the run holding `judge-<patch id>` or `holdout-<number>` may be older. Listing artifacts per run (`stream.go:194-209`) costs one call per run, against the gate's budget of about six calls (design line 773). No search window is given.
  * **Callers.** Changing the signature breaks callers that are not listed:
    * `cmd/reviewer/riskcmd.go:64, 411` and `riskcmd_test.go:105`
    * `internal/workspace/navigation/fetch.go:64, 131` and `fetch_test.go:60`
    * `internal/ghclient/stream_test.go:196, 234`
  * **Artifacts.**
    * Duplicate artifact names are not handled.
    * A missing `holdout-<number>` artifact has no meaning: held out or not?
    * The file inside the zip and its JSON fields are not defined.
    * `<number>` is undefined.
    * The judge job's output has no name, while the record job's is `judge-<patch id>`.
  * **Reuse.** `scipfetch.Classify` binds to push events and the head SHA (`internal/scipfetch/scipfetch.go:51-81`), so it cannot be reused as it is. `scipfetch.Unzip` (`scipfetch.go:86-118`) can. A repository-level list of artifacts by name might avoid scanning runs (unverified).
* **Rationale & Recommendation**:
  * Add a new filtered method, or a lookup of artifacts by name, then check the run's properties. For example, `WorkflowRun` gains `HeadBranch`, and the method takes a branch filter and accepts an empty `headSHA`.
  * Within the call budget, give the search window, the tie-breaks, what a missing artifact means, and the artifact schema.
  * Name the artifacts: for example, the scan uploads `holdout-<pull request number>`, the judge job uploads `verdicts-<patch id>`, and the record job downloads it and uploads `judge-<patch id>`.
  * List the callers and fakes.

#### IR-16. The gate's import allowlist is extended only for `internal/funnel` - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1018-L1025` (item 23), `L1101-L1108` (item 34), `L1134-L1139` (item 39), `L1143-L1155` (items 40 and 41)
* **Discrepancy Description**:
  * #41 limits the gate to `ghclient`, `diff`, `glob`, `policy` and the standard library, enforced by `imports_test.go` (`docs/designs/risk-gated-merge.md:599-601, 1277-1279`). Item 34 adds only `internal/funnel`.
  * The gate needs more than that:
    * Stage 4 needs the patch identity, which item 23 puts in `internal/ledger`, a package that also writes files.
    * Stage 4 also needs a decoder for the judge artifact. `internal/judge` reaches the model through the gateway.
    * `cmd/merge-gate/score.go` needs `internal/scoretable` and `internal/features`, which use the risk map and owner groups (`internal/risk`, `internal/codeowners`).
  * `imports_test.go` is in no file list.
* **Rationale & Recommendation**: Put the patch identity and the artifact decoder in pure packages. List every allowlist addition per step, and add `imports_test.go` to the file lists.

#### IR-17. FW-8's data shapes and gate behaviours are underspecified - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
* **Affected Scope:** `L1094-L1119` (items 33 to 36)
* **Discrepancy Description**:
  * **Class fields.** The new fields (stage list type, `target`, `resumed_at` format) are not reconciled with PR-62's fields (`docs/designs/risk-gated-merge.md:1264-1266`). No version bump is stated, though the decoder is strict and versioned.
  * **Register and snapshot.** `tier` values are not enumerated, and the snapshot layout (nested teams, individual owners) is undefined.
  * **Caps.** They are "counted from the day's passing gate runs", but a run's conclusion does not say which class or bot passed. The day's time zone is not stated.
  * **Human path.** The ownership rule is undefined.
  * **`reviewer owners snapshot`.**
    * It needs a team-members `ghclient` method, and none exists (`internal/ghclient/client.go:253-472`).
    * It needs a new verb (`cmd/reviewer/flags.go:134-137`) and dispatch (`cmd/reviewer/main.go:89-91`).
    * None of these files is listed.
    * Reuse `codeowners.Locations` with `GetContentsAt`, as `riskcmd.go:267-288` does. `RepoInfo` has no default branch (`client.go:79-85`).
* **Rationale & Recommendation**: Specify each item above, and list the missing files.

#### STY-5. The scheduled re-run depends on QF3, with no fallback - Severity: Major
* **Reviewer Lens:** `egm-style`, `egm-implementation-readiness`
* **Affected Scope:** `L1123-L1124` (item 37)
* **Discrepancy Description**:
  * Item 37 adds the re-run "(if QF3 shows a scheduled job can re-run the gate)".
  * Stage 6 and CUJ 2 depend on this re-run. If QF3 says no, no hold ever ends, and no alternative is named.
  * Re-running a check through the API probably needs `actions: write`, but the template adds only `actions: read` (unverified).
* **Rationale & Recommendation**: Move the condition into FW-0 and FW-8's dependency: "FW-8 starts only if QF3 confirms a scheduled job can re-run the required gate; otherwise <named fallback>." Name the permission the re-run needs, then delete the parenthesis.

#### IR-18. The order of work contradicts the table and contains dependency cycles - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L815-L832` (order of work), `L836-L851` (FW-0), `L934-L941` (FW-3), `L999-L1007` and `L1027-L1037` (FW-6), `L1143-L1169` (FW-10)
* **Discrepancy Description**:
  * **The parallelism sentence.** `L817` says "FW-1, FW-2 and FW-4 can run in parallel after FW-0". The table says FW-1, FW-2 and FW-5 depend on nothing. FW-8's dependency on PR-61 to PR-66 sits in the "What" column, not "Depends on".
  * **"Each step is useful if nothing after it is built" (`L817`).** FW-0 and FW-5 produce no usable result on their own. FW-6's scan dispatches the judge (FW-7, item 31) "within the cost ceiling" (FW-3, item 12), yet FW-6 depends only on FW-0 and FW-2 (`L828`).
  * **FW-0 and FW-6.** QF3's identity-binding check and the bucket-lock check (`L844-L849`) need the pool and bucket that item 21 creates. Item 21's README gives "the QF3 checks to run after them" (`L1006-L1007`). But FW-6 depends on FW-0.
  * **FW-0 and FW-7.** QF3's judge-forgery case needs the FW-7 workflow.
  * **FW-3 and FW-7.** FW-3 must state the judge's cost ceiling (`L940-L941`). The judge is FW-7, which depends on FW-3.
  * **FW-2 and FW-8.** See IR-6.
  * **FW-6 and FW-10.** FW-10 replays "stored feature vectors" from "FW-6 history" (`L832`, `L1168`). But:
    * `internal/features` is created in FW-10;
    * FW-6's scan stores only the day-one ranking;
    * `cmd/reviewer/scan.go` is not in FW-10's files.
* **Rationale & Recommendation**:
  * Make the sentence match the table, and move PR-61 to PR-66 into FW-8's "Depends on" cell.
  * Split FW-0 into a no-code part and a part run after the FW-6 apply, and name a scratch bucket for the lock test.
  * Give FW-3 a provisional cost ceiling.
  * Either have FW-6 make no dispatches until FW-7, or state the dependency.
  * Either have FW-6 store raw inputs from which features can be recomputed, or modify `scan.go` in FW-10 and say that replay starts from that date.
* **Severity note:** the cycles were rated Major by all three lenses. `egm-implementation-readiness` and `egm-codebase-details` rated the parallelism sentence Nit; `egm-style` rated it Major.

#### IR-19. The FW-10 score table is undefined - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-style`, `egm-codebase-details`
* **Affected Scope:** `L1143-L1162` (items 40 to 42)
* **Discrepancy Description**:
  * **Author-shaped features.** Item 40 does not mark which features are author-shaped. Item 41's property test and item 42's constraint both need that list.
  * **"The source's tier".** This means the `tier` field of `.review/agents.yaml` (item 33). But in this range "source" also means `internal/source` and stage 1's author source.
  * **Undefined terms.** "Risk map" and "No reach" are defined only in code: `.review/risk.yaml` (`internal/risk/labels.go:33`) and the `risk/reach` signal (`internal/risk/labels.go:24`).
  * **Table format.**
    * No JSON schema is given.
    * "The table's hash" sits inside the file it hashes.
    * There is no pass rule (is it a score below the cut-off?), no missing-value rule and no bin-edge rule.
    * "Sums it" is vague.
  * **"One-way".** This is a new name for Part G's "constrained to raise the score only". "Made one-way after fitting" gives no method.
  * **`fit.py`.** Its inputs, outputs, Python version, test and EBM version pin are not given. "Held-out results" and the replay window are undefined.
  * **Reuse.** Existing code is not named:
    * `risk.Map.Match` (`internal/risk/riskmap.go:62`)
    * `ownerGroups` (`internal/risk/signals.go:168-198`, to be exported)
    * `diff.FromPatches` and `diff.TotalLines` (`internal/diff/diff.go:181, 235`)
* **Rationale & Recommendation**:
  * Mark each feature as author-shaped or not.
  * Define the schema, with a `hash` field computed over every other field.
  * State the pass, missing-value and bin-edge rules.
  * Replace "one-way" with "monotonically non-decreasing in every author-shaped feature", and give the method.
  * Give `fit.py`'s inputs, outputs, versions and test.
  * Name the reused functions.
* **Severity note:** `egm-implementation-readiness` and `egm-style` rated this Major. `egm-codebase-details` rated the reuse point Nit; `egm-style` rated its term and hash points Nit.

#### STY-6. The two refit tools do not match "the refit command" - Severity: Major
* **Reviewer Lens:** `egm-style`, `egm-codebase-details`
* **Affected Scope:** `L1157-L1169` (items 42 and 43)
* **Discrepancy Description**: Part G (design lines 488-491) and CUJ 7 (design lines 267-268) say one refit command "opens a pull request". This range has two tools, `tools/refit/fit.py` and `reviewer refit report`, and neither opens one. Item 43 ends "written as the body of a pull request a person opens".
* **Rationale & Recommendation**: Rewrite as "Refitting is two steps a maintainer runs: `tools/refit/fit.py` writes `.review/score-table.json`, and `reviewer refit report --table FILE` writes the pull request body. The maintainer opens the pull request; no tool pushes (item 25)." Part G and CUJ 7 are outside this range and need the same change.
* **Severity note:** `egm-style` rated this Major. `egm-codebase-details` rated it Nit.

#### IR-20. Most steps name no test cases - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`
* **Affected Scope:** `L922-L926`, `L945-L1049`, `L1074-L1139`, `L1164-L1169`
* **Discrepancy Description**:
  * The standard requires named happy-path and edge cases. Items 10, 13, 14, 15, 18, 21, 24, 25, 26, 30, 33, 34, 35, 36, 39, 40, 42 and 43 name none.
  * The safety-critical gaps:
    * draw-once and sticky rejection (item 24);
    * the artifact filters (items 34 and 39);
    * the gate truth tables and error paths that `docs/designs/risk-gated-merge.md:1274-1276, 1326-1328` requires.
  * The forged-artifact cases appear only as a manual sandbox step (`L1182-L1184`), not as unit tests of `artifact.go`.
* **Rationale & Recommendation**: List the cases for each file. Two examples:
  * `artifact.go`: a run on a non-default branch, a `pull_request` event, a failed run, a wrong workflow path, a duplicate artifact name, an expired artifact.
  * scan: an existing draw is not redrawn; a failed store download means no dispatch and a non-zero exit.

#### CB-8. Create and Modify markers are ambiguous, and test files are unnamed - Severity: Major
* **Reviewer Lens:** `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L834-L1171`
* **Discrepancy Description**:
  * **Combined markers.**
    * Item 26 says "Modify or Create" (see IR-13).
    * Item 34 says "Modify or Create": PR-63 creates `decide.go` and `human.go` (`docs/designs/risk-gated-merge.md:1270`), and `artifact.go` is new.
    * Item 38: `docs/merge-classes.md` exists, and ADR-0041 does not.
  * **A directory instead of files.** Item 33 names the directory `internal/policy`. PR-62 creates `policy.go` and `predicates.go` (`risk-gated-merge.md:1262`).
  * **Unnamed test files.** Items 2, 9, 18, 23 to 25, 28, 30, 34, 35 and 39 to 41 say "and tests" or "its tests". Some of the implied names do not exist: there is no `internal/laneb/gather_test.go` and no `internal/ghclient/write_test.go`.
* **Rationale & Recommendation**: Give one exact path per file, each with one marker.
* **Severity note:** `egm-codebase-details` rated this Major. `egm-style` rated the marker point Nit.

#### IR-21. The Verification Plan checks only the Go code and does not cover the goal checks - Severity: Major
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1173-L1184`
* **Discrepancy Description**:
  * **Go only.** `make test` runs Go only (`Makefile:84-85`), and CI runs make targets and npm (`.github/workflows/ci.yml:80-122`). Nothing validates `deploy/store/*.tf`, runs `tools/refit/fit.py`, or exercises `deploy-record/action.yml`.
  * **Goal checks.** No step covers F3 ("no names"), F4 ("listing matches commits") or F5 ("gate never reads the store", for example with an import test).
  * **Golden files.** `L1181` names no paths and no command.
    * A merge-gate workflow golden has no harness, because `reviewer init` does not install that workflow (`docs/designs/risk-gated-merge.md:1298`), and item 37 lists no golden.
    * `testdata/golden/risk.md` will change (IR-8) and is not mentioned.
    * The update command (`go test ./internal/installer -update`, `internal/installer/workflow_test.go:17`) is not given.
* **Rationale & Recommendation**: Add:
  * `terraform fmt -check` and `terraform validate` in `deploy/store`, then the README's QF3 checks after apply;
  * a `fit.py` run on a fixture store, compared with a known table;
  * one `deploy-record` run in the scratch repository;
  * a step for each goal check;
  * the golden file paths, and the commands that compare and update them.

#### STY-7. The shadow-measure criteria cannot be checked against the target sheet - Severity: Major
* **Reviewer Lens:** `egm-style`, `egm-implementation-readiness`
* **Affected Scope:** `L937-L941` (item 12), `L1079-L1081` (item 30), `L1185-L1187`
* **Discrepancy Description**:
  * The Verification Plan checks "the target sheet's agreement and cost thresholds", but item 12 lists no agreement threshold.
  * "Reaches ... cost thresholds" gets a ceiling backwards: a cost ceiling is a limit to stay under, not a level to reach.
  * "Stop rule" (`L939`) is never defined.
  * The "100%" canary catch rate has no sample size.
  * "No severe failure" is undefined. F3 and item 12 certify each class by its certifying label. The concepts brief treats severe outcomes as tripwires (`docs/designs/briefs/data-flywheel-concepts_brief.md:79, 818`).
* **Rationale & Recommendation**:
  * Add "the judge's minimum agreement with the first decisive human review" to item 12.
  * Define the stop rule, for example "the holdout ends without certifying when the weeks-needed limit passes".
  * Rewrite the check as "agreement at or above the sheet's minimum and weekly cost at or below its ceiling".
  * Give the canary sample size.
  * Replace the last clause with "each class's holdout reaches the target sheet's case count with failures under its certifying label within the sheet's stop rule, and no tripwire fired, before it goes live".

### Nit

#### IR-22. Item 3 describes a change the code already has - Severity: Nit
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L865-L869` (item 3)
* **Discrepancy Description**: `internal/builtin/laneb.go:48` already passes `req.Base` to `Gather`, which already takes `base` (`internal/laneb/gather.go:27, 30`).
* **Rationale & Recommendation**: Drop the item, or state the actual change, for example passing the staged flag (see IR-3).

#### IR-23. FW-0: the baseline file is unnamed, the goal column is incomplete, and the body is one sentence - Severity: Nit
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-style`
* **Affected Scope:** `L822`, `L836-L851` (FW-0)
* **Discrepancy Description**:
  * "Its own baseline file" is unnamed.
  * The Goal column leaves out QF7 (`L848`) and the bucket-lock check (`L848-L849`).
  * "The scratch repository" is used without being introduced. QF5 and the PR-60 baseline concern a team repository, not the scratch repository.
  * The body is one 12-line sentence, and "PR-60 ... is finished" hides who does it.
  * The heading "find out" says nothing.
* **Rationale & Recommendation**:
  * Heading: "FW-0: sandbox tests and team baseline".
  * Goal column: "QF1, QF2, QF3, QF5, QF7, bucket lock".
  * Replace the body with a table: Question | Where run | Result | Decides.
  * Write "A maintainer completes PR-60 on one team repository in `docs/designs/trials/<name>-baseline.md`."

#### IR-24. Lock file, licence headers and Python dependency licences are missing - Severity: Nit
* **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
* **Affected Scope:** `L999` (item 21), `L1157` (item 42)
* **Discrepancy Description**:
  * `deploy/gcp` commits a `.terraform.lock.hcl`, but item 21 does not list `deploy/store/.terraform.lock.hcl`.
  * The `.tf` files and `fit.py` need SPDX headers to pass `license-check` (`Makefile:21-25, 90-91`; `deploy/gcp/main.tf:1`).
  * `checklicenses` does not cover the Python dependency.
* **Rationale & Recommendation**: List the lock file, and say how the headers and the Python dependency's licence are checked.

#### IR-25. Object versioning with a locked retention policy (unverified) - Severity: Nit
* **Reviewer Lens:** `egm-implementation-readiness`
* **Affected Scope:** `L1002` (item 21)
* **Discrepancy Description**: Whether object versioning and a locked retention policy can coexist on one bucket, and how they interact, is provider behaviour and unverified. FW-0 checks only the lock (`L848-L849`).
* **Rationale & Recommendation**: Add the combination to FW-0's checks.

#### IR-26. The judge job's token permissions are not named (unverified) - Severity: Nit
* **Reviewer Lens:** `egm-implementation-readiness`
* **Affected Scope:** `L1085` (item 31)
* **Discrepancy Description**: The judge job gets a "read-only token", which the design gives as `contents: read` only. Reading a pull request's files and description through the pulls API may also need `pull-requests: read` (unverified).
* **Rationale & Recommendation**: Name the permissions.

#### CB-9. The `make check` description does not match the Makefile - Severity: Nit
* **Reviewer Lens:** `egm-codebase-details`, `egm-style`
* **Affected Scope:** `L1179-L1180`
* **Discrepancy Description**:
  * The target is `check: build plugin vet fmt-check test staticcheck license-check adrs licenses` (`Makefile:29`).
  * The plan mixes target names with a tool path (`tools/checkadrs`), and spells the `licenses` target "licences".
  * It leaves out build, plugin and test.
* **Rationale & Recommendation**: Write "(build, plugin, vet, fmt-check, test, staticcheck, license-check, adrs, licenses)".

#### CB-10. Item 17 does not list the importers it updates - Severity: Nit
* **Reviewer Lens:** `egm-codebase-details`
* **Affected Scope:** `L975-L979` (item 17)
* **Discrepancy Description**: The claim is correct: only `cmd/workspace` and `internal/workspace` import the moved packages. But the files are not listed:
  * `cmd/workspace/serve.go`
  * `internal/workspace/assistant/{assistant,tools,assistant_test}.go`
  * `internal/workspace/api/{nav,source,router,middleware,auth,pulls,assistant,api_test,assistant_test,source_test}.go`
  * `internal/workspace/navigation/{fetch,load,query,fetch_test,navigation_test}.go`
* **Rationale & Recommendation**: List them.

#### STY-8. "Labels start with FW" - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L818`
* **Discrepancy Description**: "Labels" clashes with risk labels and outcome labels. Design lines 99 and 521 use "identifiers".
* **Rationale & Recommendation**: "Step identifiers start with FW ...".

#### STY-9. The new `ghclient` methods break the package's naming - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L925` (item 10), `L947` (item 13)
* **Discrepancy Description**: `CheckRunsFor`, `CombinedStatus` and `CommitsBetween` do not follow the package's `List*` and `Get*` names (`internal/ghclient/client.go:262-469`). `ListDeployments` does.
* **Rationale & Recommendation**: Use `ListCheckRuns`, `GetCombinedStatus` and `ListCommitsBetween`.

#### STY-10. "A new, separate writer" is unnamed, and "close" is left out - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L1041-L1043` (item 25)
* **Discrepancy Description**: "A new, separate writer" is confusing next to the existing `Writer` interface (`internal/ghclient/write.go:20`). "No merge, approve or push method" leaves out "close", which the existing interface's comment lists (`write.go:18`).
* **Rationale & Recommendation**: Name the new interfaces, for example `Dispatcher` and `IssueOpener`, and say "no merge, approve, close or push method".

#### STY-11. The identity has three names, and "the identity step" is undefined - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L845`, `L1048`, `L1086`
* **Discrepancy Description**: The same identity is called "store identity" here (`L845`, `L1086`), "keyless identity" in Part D, and "write identity" in the NFRs. "The identity step" (`L1048`) is never defined.
* **Rationale & Recommendation**: Pick one term. Write "the cloud authentication step".

#### STY-12. "Failing safe" is vague - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L1071` (item 29)
* **Discrepancy Description**: "failing safe" does not say what happens.
* **Rationale & Recommendation**: "any change the model cannot place in a category is rejected".

#### STY-13. "Size gate" and "size limits" each name two things - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L899`, `L940`, `L1076`, `L1080`
* **Discrepancy Description**: Everywhere else, "gate" means `merge-gate`, but `L1076` calls the judge's size check "the size gate". "Size limits" names both the judge's limit and stage 2's class limit.
* **Rationale & Recommendation**: Write "the judge's size check (judge size limits)" for the judge, and "class size limits" for stage 2.

#### STY-14. FW-8 wording in items 33, 34 and 36 - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L1096-L1099` (item 33), `L1103-L1106` (item 34), `L1118-L1119` (item 36)
* **Discrepancy Description**:
  * Item 33 mixes prose with YAML keys ("its allowlist, its required stages, its target, `enabled` and `resumed_at`").
  * In item 34:
    * "People first" reads like a slogan.
    * "The holdout artifact found by run properties, giving the same status as ineligible" has a dangling modifier: the artifact does not give a status.
    * "The day's passing gate runs" does not say when a day starts.
  * Item 36's "writing `.review/owners-snapshot.yaml` for a pull request" is unclear.
* **Rationale & Recommendation**:
  * Give every key of the class format.
  * Item 34: "any human review sends the pull request to the human path; a held-out pull request gets the ineligible status; caps count passing gate runs since 00:00 UTC."
  * Item 36: "writes it to the working tree for the person to commit in a pull request".

#### STY-15. Formatting is inconsistent - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L834-L1172`
* **Discrepancy Description**:
  * Most items have no "Type / Scope" field, for example items 5, 11, 13, 16 to 20, 25 to 27, 29 to 39, 41, 43 and 44.
  * Headings mix sentence case ("Order of work") with title case ("Target Files to Create/Modify", "Verification Plan").
  * The FW-0 and FW-5 headings lack the goal tag that the other step headings carry.
* **Rationale & Recommendation**: Give every item a Type / Scope line, use one heading case, and tag every step heading with its goal.

#### STY-16. "EGM" is not expanded, and the provenance line is repeated - Severity: Nit
* **Reviewer Lens:** `egm-style`
* **Affected Scope:** `L1191-L1193`
* **Discrepancy Description**: "EGM" is never expanded, and the HTML comment repeats the italic line.
* **Rationale & Recommendation**: Expand "EGM" once, or drop one of the two lines.
