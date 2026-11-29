<!-- SPDX-License-Identifier: MIT -->
# PR stacks: sandbox test results

Run on 2026-11-27 and 2026-11-28 in two parts.

**Read-only, against `adamtait/reviewer`.** The repository already holds three GitHub-native
stacks:

| Stack | Layers | State | Pull requests, bottom to top |
| --- | --- | --- | --- |
| 38 | 4 | open | #31, #36, #37, #42 |
| 29 | 10 | open, all drafts | #26, #28, #30, #32, #33, #34, #35, #39, #40, #41 |
| 3 | 9 | all merged by squash, 2026-09-14 | #1, #2, #4, #5, #6, #8, #9, #10, #11 |

**With writes, against `adamtait/reviewer-sandbox`.** Another session was using the sandbox's
`main` at the same time, so these tests use their own trunk, `stacks/trunk`, and branches under
`stacks/`. The trunk holds a small TypeScript project and two workflows:

- `review-index.yml`: the workspace's index workflow, triggered by `push` to any branch.
- `pr-probe.yml`: the same trigger as reviewer's `self-review.yml` (`pull_request` with the default
  activity types). It prints what `reviewer --base "origin/${{ github.base_ref }}"` would review,
  without running reviewer: `base_ref`, `base_sha`, the commits and the changed files.

| Stack | Layers | Pull requests | Used for |
| --- | --- | --- | --- |
| 13 | 3 | #10 `a1-order` → #11 `a2-pricing` → #12 `a3-api` | tests 2, 3, 7 |
| 16 | 2 | #14 `b1-config` → #15 `b2-feature` | test 6 |

Both stacks were built and merged with `gh stack` 0.3.0 (`init`, `add`, `submit`, `rebase`,
`push`, `merge --squash`).

The token was the session's fine-grained `GH_TOKEN`, which holds more permissions than the
workspace's four. Where the permission matters, the result relies on GitHub's
`X-Accepted-GitHub-Permissions` response header, which names what the endpoint requires.

Test numbers 1 to 6 match "Sandbox experiments" in
[`pr-stacks-concepts_brief.md`](pr-stacks-concepts_brief.md). Test 7 was not planned; it came
out of test 3's probe logs.

## Summary

| # | Test | Result |
| --- | --- | --- |
| 1 | Discovery and permission | **Answered.** Works under the client's pinned API version and needs only `pull_requests=read`. An unstacked PR costs no extra call. |
| 2 | `base.sha` semantics | **Answered.** `base.sha` does not follow the base branch, and no refresh rule could be pinned down. An ancestry check through `Compare` catches a stale layer straight away. |
| 3 | Index runs after a cascade | **Answered: yes.** GitHub's cascade force-pushes fire `push` events, and the rebased heads got successful index runs within 3 seconds. |
| 4 | Rate cost | **Answered.** About 2.4 calls per layer to open a stack. Not a constraint if only the tip's index is polled. |
| 5 | Compare limits | **Answered, and worse than assumed for combined ranges.** No adjacent-layer compare lost a patch. The combined compare of a 9-layer stack lost about 100 of 232. |
| 6 | CLI after a squash merge | **Answered.** A successful cascade is reviewed correctly. A failed cascade leaves the PR retargeted, unrebased and conflicted, and GitHub runs no `pull_request` workflow until the conflict is resolved. |
| 7 | `github.base_ref` on stacked PRs | **New, and a defect in reviewer today.** For a PR in a stack, the event's `base_ref` is the stack's trunk, not the parent branch. reviewer's Action passes it as `--base`, so every upper layer is reviewed together with every layer below it. Of three candidate fixes, only diffing against the test merge commit's first parent (`HEAD^1`) was correct (7a). |
| 8 | A lower layer amended, the layer above not restacked | **Answered.** GitHub's diff for the layer above starts at merge-base(current lower head, head) and then includes the lower layer's earlier version. `Compare(current lower head...head)` returns exactly GitHub's diff. |
| 10 | E8: how compare returns files | **Answered.** Files do not page; one call returns up to 300 files whatever `per_page` says, and 300 is the only sign of truncation. |
| 11 | E6: does GitHub serve a replaced commit? | **Answered: yes.** Archives of three replaced commits were served; the page showed "stack changed" from the guard and recovered with "reload stack". Run on a local workspace against live GitHub, not on Cloud Run. |
| 12 | E7: a token with exactly the four permissions | **Pass.** A token with only Actions, Contents, Metadata and Pull requests read-only signs in, reads the stack and the `stack` field, and every stack route answers; the sign-in page needs no fifth permission. |
| 13 | E4: are composed labels right? | **Pass, under Goal 3 as restated (D7).** Blamed one commit per layer, 85,289 lines across 10 stacks are right or "unknown" (0 wrong). Blamed over the real commits, stack 29 has 76 lines (×3 views) whose text repeats in the file (`}`, blank lines) where blame and the layer's whole diff match lines differently. |
| 14 | Goal 7: calls and memory on a 50-layer stack | **Pass.** 52 calls to open it; a page open and a reference lookup read 2 archives and 1 index. |
| 15 | E5: does a layer head's symbol match in the tip's index? | **No, after a version bump.** scip-typescript writes the package version into every symbol; with `package.json` at 0.1.0 in the layer above, `e5helper` is `reviewer-sandbox 0.1.0 …` at the tip and `0.0.0` at its own layer. S4 builds the version-free lookup. |
| 16 | E10: heap against charged sizes for a view | **Pass: 1.37×**, under 1.5×. Three ~60 MB archives of a public TypeScript repository at 1.07×, two dense synthetic indexes at 1.45×. No reuse of file text between commits is planned. |
| 9 | A layer merged with a merge commit | **Answered.** GitHub rebases the layer above, as after a squash. The merged head is an ancestor of both the trunk and the layer above, so "an ancestor of the layer above" alone does not mean "left behind". |

## 1. Discovery and permission

- `GET /repos/{o}/{r}/stacks`, `GET /stacks?pull_request=N` and `GET /stacks/{n}` all return 200
  under both `X-GitHub-Api-Version: 2022-11-28` (the version `internal/ghclient` pins) and
  `2026-03-10`. Responses are identical under both.
- Every stacks response carries `X-Accepted-GitHub-Permissions: pull_requests=read`. That is
  within the four read permissions the workspace's sign-in asks for (Contents, Pull requests,
  Metadata, Actions).
- `GET /pulls/N` for a stacked PR carries a `stack` object under **both** versions:

  ```json
  "stack": {"base": {"ref": "main", "sha": "d1fa551d…"}, "id": 4230424, "number": 38,
            "position": 2, "size": 4}
  ```

  For an unstacked PR (#27) the `stack` key is absent, and `GET /stacks?pull_request=27` returns
  200 with `[]`, not 404.
- GraphQL `PullRequest.stack` and `PullRequest.stackEntry` resolve.
- A merged layer stays in the stack. After #10 merged, `GET /stacks/13` still listed it, with
  `state: closed` and `merged_at` set, and #11 still reported `position: 2`.

**What this changes in the brief.** The objection "stack discovery cannot run, because the client
pins 2022-11-28" is wrong: no per-request version header is needed. The workspace already calls
`GetPullRequest` on every open, so discovery is one field on a response it already reads. An
unstacked PR costs nothing extra, and a stacked PR costs one `GET /stacks/{n}`. The fallback to the
single-PR view still matters for errors, but it is a smaller job than staged in S1. Merged layers
come back from the API in order, so "show merged layers, labelled as base" needs no extra lookup.

Not tested: a token holding exactly the four workspace permissions. The header is GitHub's own
statement of the requirement; a direct test needs the user to make such a token.

## 2. `base.sha` semantics

From the existing stacks:

- The bottom layer's `base.sha` is a snapshot of the trunk taken when the PR last synced, not the
  trunk's current tip. Stack 29's bottom PR #26 reports 143d98c while `main` is at d1fa551.
- PR #26's head is **not** built on its own `base.sha`: compare 143d98c…c2739e8 is `diverged`
  (merge base 286856a).
- After squash merges (stack 3), every adjacent pair of recorded heads compares as `diverged`,
  with 57–110 files: the merged layers' recorded heads are their last pre-merge heads.

From the sandbox (stack 13):

| Step | #11's `base.sha` | Lower head (#10) | `Compare` lower…#11 |
| --- | --- | --- | --- |
| Built with `gh stack submit` | 5002070 | 5002070 | `ahead` 1, `behind` 0 |
| Pushed a commit to #10 with plain `git push`, no restack | 5002070, unchanged after 80 s and again after 3 min | 1f99949 | **`diverged`** 1/1 |
| `gh stack rebase` and `gh stack push` | 018f960 | 018f960 | `ahead` 1, `behind` 0 |

GitHub's own diff for #11 stayed correct throughout (`src/pricing.ts` only), because it uses the
merge base.

**What this changes in the brief.**

- `base.sha` did not follow the base branch. It moved on a restack (`gh stack push` force-pushes
  every layer) and did **not** move on a plain push to the upper layer: after #11 gained 06217a6
  and #12 was pushed normally (606c41a), #12's `base.sha` stayed at c2e4950 for over an hour.
  Neither GitHub's documentation nor these runs give a rule for when it refreshes, so the brief
  should not rely on one.
- In every case run, the equality check (`base.sha` ≠ lower head) and the ancestry check agreed.
  The ancestry check is still the one to use: it asks the question directly ("does this layer
  contain the layer below?") and does not depend on when GitHub refreshes a field.
- The ancestry check (`Compare` lower head…upper head is `ahead` with `behind_by` 0) caught the
  stale layer at once and does not depend on when GitHub refreshes anything. Use it.
- An open layer whose lower neighbour is merged must be measured from the trunk's merge base, not
  from the merged layer's recorded head. Compare 018f960 (#10's recorded head)…c2e4950 (#11 after
  the cascade) is `diverged` 2/2.

## 3. Index runs after a cascading rebase

In stack 13, squash-merging #10 at 00:06:09 led to:

| Time | Event |
| --- | --- |
| 00:06:11 | #11 `automatic_base_change_succeeded` (retargeted to `stacks/trunk`) |
| 00:06:14 | #11 and #12 `head_ref_force_pushed` (GitHub's cascade rebase), new heads c2e4950 and fa320e6 |
| 00:06:14 | `review-index` `push` runs start on both new heads; both succeeded |
| 00:06:16 | `pr-probe` `pull_request` (`synchronize`) runs start on both new heads |

A local `gh stack rebase` + `gh stack push` also gave every new head one index run and one probe
run.

**What this changes in the brief.** The risk "the tip may have no index after a server-side
cascade" does not happen in the normal case. The tip has no index only for the minute or so while
CI builds it, the same as after any push, and the workspace already shows "CI is still building the
index" for that.

## 4. Rate cost

Reading stacks 29 and 38 (14 layers) took 34 calls: one stack read, one bottom-PR read, one
`Compare` and one index-run lookup per layer. That is about 2.4 calls per layer, so about 120
calls to open a 50-layer stack. A user's token allows 5,000 an hour.

The "12,000 calls an hour" risk in the brief comes from polling the index status of all 50 layers
every 15 seconds. Under the tip-only design only the tip's index is used, so only the tip needs
polling, which is the same one poll a single PR costs today.

## 5. Compare limits

- Adjacent-layer compares: of 21 compares across the three stacks in `adamtait/reviewer` (up to
  110 files and 13,405 changed lines each), none lost a patch. The only patch-less entries were
  four pure renames (status `renamed`, 0 changes), which never carry a patch.
- Combined compare: stack 3's trunk merge base to its tip (14 commits, 232 files) returned
  **about 100 files with no patch and `changes: 0`**, all with status `added`. GitHub stopped
  sending patches part-way through. The response has no field saying so, and no pagination
  (`Link` holds only `rel="first"`).
- Stack 29's combined range (71 files) lost no patches.

**What this changes in the brief.** Any attribution or rendering built on GitHub's patches must
treat "no patch, 0 changes, status not `renamed`" as **unknown**, never as "unchanged". A combined
diff should be drawn from file text at two commits, as the workspace's `DiffView` already does for
a single PR, and not from a combined compare's patches. Adjacent compares were reliable in this
sample, but 21 compares is a sample, not a guarantee.

## 6. CLI after a squash merge

**When the cascade succeeds** (stack 13, and stack 3 in `adamtait/reviewer`): the retarget and the
force-push arrive about 3 seconds apart. Only the rebased head triggers a `pull_request` run: a
retarget alone sends `edited`, which the default trigger ignores. The rebased head no longer holds
the merged layer's commits, so the merged layer's lines are not in the review. (Test 7 shows a
separate problem for every layer that is not at the bottom.)

**When the cascade fails** (stack 16): `stacks/trunk` was given a commit adding a `src/feature.ts`
that conflicts with #15's, then #14 was squash-merged.

| Time | Event |
| --- | --- |
| 00:04:41 | #15 `automatic_base_change_succeeded`: retargeted to `stacks/trunk` |
| — | No force-push. #15's head stayed at 8f01017, `mergeable: false`, `mergeable_state: dirty` |
| — | No `pull_request` run |
| 00:05:02 | A new commit pushed to #15 without rebasing (288f203). `review-index` ran on it. **No `pr-probe` run**, still none 5 minutes later |

GitHub's own file list for #15 then showed `src/config.ts` as well as `src/feature.ts`, so the
merged layer's file appears as part of #15's change.

**What this changes in the brief.**

- The Action cannot report a merged layer's lines again while a failed cascade is unresolved,
  because GitHub runs no `pull_request` workflow on a conflicted PR. When the author resolves it
  with `gh stack rebase`, the rebased head no longer holds the merged layer's commits.
- `reviewer watch` does not depend on workflow triggers. It polls by `updated_at` and would review
  #15 in this state, measured from #15's REST `base.sha` (`cmd/reviewer/run.go:216-218`). Whether
  that includes `config.ts` depends on whether that base contains the squash commit. Not tested.
- The workspace's single-PR view of #15 in this state would show `config.ts` as changed, because it
  uses GitHub's file list and the merge base. A stack view should label such a file as already in
  the base (merged in #14).

## 7. `github.base_ref` on stacked pull requests

Every probe run, with the event's own values:

| PR (real base branch) | Action | `base_ref` in the event | `base_sha` in the event | Files a `--base origin/<base_ref>` review would cover |
| --- | --- | --- | --- | --- |
| #11 (`a1-order`) | `opened`, before it joined the stack | `stacks/a1-order` | 5002070 (#10's head) | `pricing.ts` |
| #11 (`a1-order`) | `synchronize` after restack | **`stacks/trunk`** | 018f960 (#10's head) | `order.ts`, `pricing.ts` |
| #12 (`a2-pricing`) | `opened` | **`stacks/trunk`** | 0dc156e (#11's head) | `order.ts`, `pricing.ts`, `api.ts` |
| #12 (`a2-pricing`) | `synchronize` after restack | **`stacks/trunk`** | f227cef (#11's head) | `order.ts`, `pricing.ts`, `api.ts` |
| #12 (`a2-pricing`) | `synchronize` after cascade | **`stacks/trunk`** | c2e4950 (#11's head) | `pricing.ts`, `api.ts` |
| #15 (`b1-config`) | `opened` | **`stacks/trunk`** | f192db2 (#14's head) | `config.ts`, `feature.ts` |

Meanwhile `GET /pulls/12` reports `base.ref: stacks/a2-pricing`. For a PR in a stack, the
`pull_request` event's `base_ref` names the stack's trunk, while `base_sha` stays the head of the
layer below. This is presumably how GitHub makes CI that targets the default branch run on every
layer of a stack.

reviewer passes that value straight through:

- `action.yml:51,82`: `BASE_REF: ${{ inputs.base || github.base_ref }}`, then
  `--base "origin/${BASE_REF}"`.
- `.github/workflows/self-review.yml:49`: `--base "origin/${{ github.base_ref }}"`.
- `cmd/reviewer/run.go:214-218`: an explicit `--base` wins over the PR's own `base.sha`.
- `.github/workflows/ci.yml:96,121,144` do the same for the eslint, ADR and history checks.

**Effect today.** On a GitHub-native stack, reviewer's Action reviews layer N against the trunk,
so it covers layers 1 to N. Every finding in a lower layer is posted again on every PR above it.
Under a 50-layer stack, a finding in layer 1 is posted 50 times. The diff filter (ADR-0007) does
not help, because the lower layers' lines are inside the range it is given.

**Fix.** Review against the test merge commit's first parent (`HEAD^1`), as measured in 7a below,
not against `github.base_ref` or `base.sha`. This is a CLI and Action change that needs no stack
model, and it can land before any workspace work.

### 7a. What the Action actually diffs: the test merge commit

The probe in test 7 diffed against the PR's head SHA. The Action does not: `actions/checkout` on a
`pull_request` event checks out GitHub's test merge commit (`refs/pull/N/merge`), and
`internal/diff/diff.go:67-68` runs `git diff --merge-base <base> HEAD` against that commit.

For stacked PRs, GitHub builds each layer's test merge commit **on top of the test merge commit
of the layer below**, not on the trunk:

| Ref | Commit | First parent | Second parent |
| --- | --- | --- | --- |
| `refs/pull/11/merge` | 62b7335 | 539c8ae (`stacks/trunk` tip) | c2e4950 (#11 head) |
| `refs/pull/12/merge` | 7b1c5a2 | **62b7335 (#11's test merge commit)** | fa320e6 (#12 head) |

`git diff --name-only 7b1c5a2^1 7b1c5a2` lists only `src/api.ts`, which is #12's own change.

GitHub did not rebuild either test merge commit when the trunk moved (d7afff8, adding
`src/trunk-only.ts`). Each was rebuilt only when that PR's head was pushed. After pushing #11 and
then #12, the refs were:

| Ref | Commit | First parent | Second parent |
| --- | --- | --- | --- |
| `refs/pull/11/merge` | 23a8f94 | d7afff8 (new trunk tip) | 06217a6 (#11 head) |
| `refs/pull/12/merge` | 3445b82 | 23a8f94 (#11's test merge commit) | 606c41a (#12 head) |

Three ways to choose the base, run against `refs/pull/12/merge` (3445b82). #12's own change is
`src/api.ts`:

| Base | Files reviewed | Verdict |
| --- | --- | --- |
| `--merge-base origin/stacks/trunk` (what the Action does today) | `api.ts`, `pricing.ts` | Wrong: includes #11's layer |
| `--merge-base <base.sha>` (c2e4950, the event's and the REST value) | `api.ts`, `trunk-only.ts` | Wrong: includes a trunk change that is in no layer |
| `HEAD^1` (#11's test merge commit) | `api.ts` | Right |

The same three bases on a stack's bottom layer and on an unstacked control PR (#24, opened against
`stacks/trunk`), each after the trunk had moved past the PR's fork point:

| PR | Own change (`/pulls/N/files`) | Today | `base.sha` | `HEAD^1` |
| --- | --- | --- | --- | --- |
| #11, bottom of stack 13 | `pricing.ts` | `pricing.ts` | `pricing.ts`, `trunk-only.ts` | `pricing.ts` |
| #24, unstacked | `control.ts` | `control.ts` | `control.ts`, `trunk-later.ts` | `control.ts` |

`HEAD^1` gives today's result wherever today's result is right, and fixes the upper layers.
`base.sha` lagged on both, unstacked PR included, so it is wrong as a review base for any PR.

`HEAD^1` only means "the base" when `HEAD` is GitHub's test merge commit, which is what
`actions/checkout` gives on a `pull_request` event. A workflow that checks out the head SHA, or a
run from `reviewer watch` or a terminal, must not use it.

**What this changes in the fix.** Inside the Action's checkout, `HEAD^1` is "the trunk plus every
layer below, merged". So `--base HEAD^1` scopes a review to the layer's own change, and for an
unstacked PR `HEAD^1` is the base branch's tip, which matches what `--merge-base origin/<base>`
gives today. Swapping in `github.event.pull_request.base.sha` is wrong, as the table shows: when `base.sha` is
behind, the review picks up trunk changes. It is also mechanically broken:
`action.yml:45` and `:82` prefix `BASE_REF` with `origin/`, so a SHA there breaks both the history
check and `--base`. The checkout also needs the parent commits (`fetch-depth` of at least 2 for
`HEAD^1`).

## 8. A lower layer amended and force-pushed, the layer above not restacked

Stack 27: #25 `stacks/e1-amend` (adds `src/e1.ts`) → #26 `stacks/e2-above` (adds `src/e2.ts`, using
`e1`). #25's only commit was amended (a59f31a → 2c6fe9f, changing `e1.ts`) and force-pushed. #26
was not touched (head a1e9465, still built on a59f31a).

| Question | Answer |
| --- | --- |
| #26's `base.sha` | 2c6fe9f: it followed the branch below at once this time (compare §2, where a plain push did not move it) |
| GitHub's own diff for #26 (`/pulls/26/files`) | `src/e1.ts` (added, #25's **old** version) and `src/e2.ts` |
| `Compare(2c6fe9f...a1e9465)`, the current lower head | `diverged` 2/1, merge base 2ca3013 (the trunk), files `e1.ts`, `e2.ts`: the same as GitHub's diff |
| `Compare(a59f31a...a1e9465)`, the old lower head | `ahead` 1/0, merge base a59f31a, files `e2.ts` only |
| #26's merge state | `dirty`: GitHub cannot merge it, so it runs no `pull_request` workflow (§6) |

**What this settles.** GitHub draws a layer's diff from merge-base(current head of the branch below,
layer head). After a lower layer is rewritten, that is an older commit, and GitHub's diff for the
layer above includes the lower layer's earlier version as if it were this layer's change.
`Compare(current lower head...layer head)` returns exactly GitHub's diff, so the snapshot's per-layer
Compare gives both the layer base commit and the file list, with no use of `base.sha`. Lines that
come from the earlier version of the layer below belong to no current layer.

## 9. A layer merged with a merge commit

Stack 30: #28 `stacks/f1-mergecommit` → #29 `stacks/f2-above`. #28 merged with `gh stack merge 28
--merge` (merge commit 5d2da24).

| Time | Event |
| --- | --- |
| 03:17:28 | #28 merged with a merge commit |
| 03:17:30 | #29 `automatic_base_change_succeeded` (retargeted to `stacks/trunk`) |
| 03:17:32 | #29 `head_ref_force_pushed`: GitHub rebased it (61b09c5 → 44a4bc3), as after a squash |

| Question | Answer |
| --- | --- |
| GitHub's diff for #29 | `src/f2.ts` only |
| #28's recorded head daa4805 vs the trunk | the trunk is `ahead` of it: it is in the trunk |
| #28's recorded head vs #29's head | #29 is `ahead` of it: it is also an ancestor of #29 |
| `Compare(trunk...#29)` | `ahead`, merge base 5d2da24 (the trunk tip), files `f2.ts` |

**What this settles.** After a merge-commit merge, the merged layer's recorded head is an ancestor of
the layer above **and** of the trunk, even though GitHub rebased the layer above. "The merged
neighbour's head is an ancestor of this layer" therefore does not mean "left behind". It means left
behind only when that head is not also an ancestor of the trunk merge base. Here it is, so #28's
lines are part of the trunk.

## 10. Experiment E8: how compare returns files (2026-11-29)

Two plain branches off `stacks/trunk`, each adding small files in one commit: `stacks/e8-350` (350
files) and `stacks/e8-150` (150 files). `GET /compare/<trunk>...<branch>` with different query strings:

| Query | 350-file branch | 150-file branch |
| --- | --- | --- |
| none | 300 files, no `Link` header | 150 files, no `Link` header |
| `per_page=100` | 300 files, `Link: rel="first"` | 150 files |
| `per_page=100&page=2` | 0 files, 0 commits | 0 files, 0 commits |
| `per_page=300` | 300 files | 150 files |
| `per_page=1` | 300 files | 150 files |

**What this settles.** Compare does not page its files. `per_page` and `page` page the commit list
only; every request's first page carries all the files GitHub will send, up to 300, and later pages
carry none. Nothing in the response says the list was cut: 300 files is the only sign. So
`CompareFiles` makes one call, with `per_page=1` to keep the commit list short, and treats exactly 300
files as truncated. The existing comment on `ghclient.Compare` ("per_page=1: only the merge base is
wanted, and without it GitHub sends up to 300 files") is wrong: `per_page=1` still sends every file
and its patch.

## 11. Experiment E6: does GitHub serve a commit a restack replaced? (2026-11-29)

**Where.** No review workspace is deployed: `deploy/gcp` has only been tried against stubs, and this
machine's Google Cloud account has the Cloud Run API turned off. E6 ran on the S2 build (#47) started
locally, `stacks: {maxLayers: 50}`, connected to live GitHub with the session's token, the page in
headless Chromium. Everything the design asks of E6 is the service's and GitHub's, not Cloud Run's.

**Steps and results** (sandbox stack 27, #25 → #26, #26 out of date since §8):

| Step | Result |
| --- | --- |
| Open #26 | The strip showed #25 and #26, "Out of date" on #26 |
| Archive of a59f31a, #25's head before §8's amend | Served: 200, 12 entries |
| Archive of 018f960, #10's head, squash-merged and its branch rebased | Served: 200, 9 entries |
| Amend #25 again and force-push (2c6fe9f → 4ff7725, then → 7a790dc) | GitHub's stack showed the new head within 3 s |
| Archive of the head just replaced | Served: 200, 12 entries |
| The page's minute check, within 15 s of the page's own stack read | `{"current": true}`: the guard's 15-second copy, as designed |
| The page's minute check, after 16 s | The notice: "This stack changed on GitHub: #25 moved. …"; the log has `stack_changed` |
| "Reload stack" | New snapshot (3 compares fetched), notice gone, same page |

**What this changes.** Nothing in the design. GitHub serves replaced commits, at least within hours of
the replacement, so the "not found means stack changed" fallback is rarely reached; it stays as
written. A change is seen within 60 s of the page's clock plus up to 15 s of the guard's copy, which
the design already states.

**Also checked, read-only, on `adamtait/reviewer` stack 45** (#43, #44, #46, #47; the repository is
public, so the local configuration set `allowPublic` with `allowedLogins`): all four layers up to date
and readable; #47's `pull_view` merge base and the snapshot's layer base were the same commit, with
the same 43 files, so the page check matched; a second load fetched no compares.

## 12. Experiment E7: a token with exactly the four permissions (2026-11-29)

The design owner made a fine-grained token for `adamtait/reviewer-sandbox` alone, with Actions,
Contents, Metadata and Pull requests read-only and nothing else, expiring in 7 days.

**GitHub, called directly with it.**

| Call | Answer |
| --- | --- |
| `GET /stacks/95` | 200, 3 layers |
| `GET /pulls/94`, its `stack` field | 200, stack 95 |
| `GET /git/ref/heads/stacks/trunk` | 200 |
| `GET /compare/stacks/trunk...stacks/e5-use` | 200, `ahead` |
| `GET /actions/workflows/review-index.yml/runs` | 200 |
| `POST /git/refs` (a write, as a probe) | 403, needs `contents=write`: the token cannot write |
| `GET /issues` (a fifth permission, as a probe) | 403, needs `issues=read`: the token has only the four |

**Through the workspace** (the S5 build, local, only the sandbox connected, headless Chromium): sign-in
204; `pull_view` of #94 carries `stack: {number: 95, position: 3, size: 3}`; `stack_view` reads all
three layers, up to date and readable; `stack_check` `{"current": true}`; `stack_labels` for #94;
`stack_references` from #92's `e5helper` finds its two uses in #94 through `index_without_version`,
across #93's version bump, which is S4's E5 fallback working on real CI-built indexes; #94's page shows
the strip and a label in every gutter cell.

**What this changes.** Nothing: the sign-in page and `docs/workspace.md` already ask for these four.

For the record, what GitHub names as required, from `X-Accepted-GitHub-Permissions`:

| Call | Permission GitHub names |
| --- | --- |
| `GET /repos/{o}/{r}/stacks/{n}` | `pull_requests=read` |
| `GET /repos/{o}/{r}/git/ref/heads/{trunk}` | `contents=read` |
| `GET /repos/{o}/{r}/compare/{base}...{head}` | `contents=read` |
| `GET /repos/{o}/{r}/pulls/{n}` (with its `stack` field) | `pull_requests=read; contents=read` |

All are within the workspace's four (Contents, Pull requests, Metadata, Actions, each read-only).

## 13. Experiment E4: are composed labels right? (2026-11-29)

`tools/stacklabelcheck` composes a recorded stack's labels from the recorded responses, as the
service does, and compares every labelled line, in each open layer's view and at the tip, with
`git blame` on a local clone. Two oracles:

- **commits**: blame over the real history, from where the stack left the trunk to the view's head.
  A commit maps to the layer whose own compare range holds it, a left-behind layer's chain link to
  "already merged", a closed layer's compare to "unknown, closed".
- **layers**: blame over a history made with one commit per layer (each layer's tree on the layer
  below's): the granularity the labels claim. Stacks whose layers are all open and up to date only.

Stack 91 is new: 50 layers built by `make-long-stack.sh`, every layer after the first editing two of
five shared files full of `}` and blank lines at moving places, every fifth layer in two commits.

| Stack | State | Lines | commits: right / wrong / unknown | layers: right / wrong |
| --- | --- | --- | --- | --- |
| reviewer 29 | 10 layers, up to date | 57,008 | 56,780 / **228** / 0 | 57,008 / 0 |
| reviewer 38 | 4 layers, up to date | 20,877 | 20,877 / 0 / 0 | 20,877 / 0 |
| sandbox 91 | 50 layers, up to date | 7,404 | 7,404 / 0 / 0 | 7,404 / 0 |
| sandbox 13 | merged bottom, retargeted | 22 | 22 / 0 / 0 | — |
| sandbox 16 | left behind, needs a rebase | 20 | 20 / 0 / 0 | — |
| sandbox 27 | lower layer amended, out of date | 8 | 6 / 0 / 2 | — |
| sandbox 30 | merged with a merge commit | 4 | 4 / 0 / 0 | — |
| sandbox 33 | lower layer pushed, out of date | 6 | 4 / 0 / 2 | — |
| sandbox 37 | two layers left behind | 6 | 6 / 0 / 0 | — |
| sandbox 40 | closed below open | 3 | 3 / 0 / 0 | — |

(reviewer 3 has no open layer and labels nothing.) Unknown lines are 0% on every up-to-date stack,
within Goal 3's 2%. In the out-of-date, amended, left-behind, merge-commit and closed states every
line is right or "unknown"; for stack 27, the line #26 inherited from #25's earlier version reads
"unknown", as Goal 3 requires (given to the checker with `-inherited 26=a59f31a`).

**The 228.** All in `cmd/reviewer/outcomes.go`, in #32's change, seen in #32's, #41's and the tip's
views: 76 lines whose text appears more than once in the file. By count: `}` 111, blank 33,
`continue` 18, `},` 12, `//` 9, and five repeated test-table lines 6 each. #32 is four commits. Blame
walks them one by one; GitHub's patch for the layer, which the composer replays, is one diff of the
whole layer, and git's own diff of the whole layer adds exactly the same 685 lines as GitHub's. Both
are valid ways to match identical lines; they disagree about which `}` is "the same" `}`. No line of
another layer's text, and no trunk line, is involved; the layers oracle, which blames each layer as
one change, finds no wrong line in 85,289. Re-run with the checker counting a disagreement on a
repeated line apart (D7), stack 29 reads 0 wrong and 228 repeated.

**What this changes.** Under Goal 3 as first written ("compared line by line with `git blame`;
pass: no wrong labels"), E4 did not pass on stack 29. On 2026-11-29 the design owner restated Goal 3
at layer granularity (decision D7): a layer's lines are those its whole diff adds, as GitHub shows
it, checked against blame over one commit per layer, with per-commit disagreements reported and
required to be repeated lines. Under it E4 passes, and line labels stay; file-level labels (S3 item
7) are not needed. ADR-0036 records the caveat. The composer cannot tell a repeated line from a
unique one: it never holds text.

## 14. Goal 7 hand check on the 50-layer stack (2026-11-29)

The S3 build, local, against live GitHub, opening #65 (layer 25 of 50) and making one reference
lookup at its head:

| Measure | Result | Pass at |
| --- | --- | --- |
| `stack_loaded` | 50 compares fetched, plus the stack and the trunk: 52 calls, 2.2 s | 52 |
| Archives read (page open and lookup) | 2: the head and the merge base | at most 3 |
| Indexes read | 1 | at most 2 |
| `labels_composed` | 161 KB, 5 ms, no compare fetched again | — |
| Gutter | 54 cells on the page, none empty | — |

## 15. Experiment E5: a symbol across a version bump (2026-11-29)

Sandbox stack 95: #92 adds `src/e5/lib.ts` with `export function e5helper`, #93 changes
`package.json`'s version from 0.0.0 to 0.1.0, #94 adds `src/e5/use.ts`, which calls `e5helper`. The
index workflow ran on all three heads (push runs, success). From #92's and #94's artifacts:

| Index | `e5helper`'s symbol |
| --- | --- |
| #92's head (6e7d8b7) | ``scip-typescript npm reviewer-sandbox 0.0.0 src/e5/`lib.ts`/e5helper().`` |
| #94's head, the tip (56a371a) | ``scip-typescript npm reviewer-sandbox 0.1.0 src/e5/`lib.ts`/e5helper().``, defined in `lib.ts` and used in `use.ts` |

**What this changes.** The exact lookup from #92 finds nothing at the tip. S4 builds the lookup that
leaves the version out (`scip.WithoutVersion`, the index's version-free map), used only when the
exact lookup finds nothing, and the answer says so (`index_without_version`).

## 16. Experiment E10: memory for a view (2026-11-29)

**Question.** With a view's three archives and two indexes loaded, is Go's heap more than 1.5 times
what the cache charges for them? If so, plan sharing identical file text between neighbouring
commits.

**How.** No ~50 MB repository with CI-built indexes is connected, so: three neighbouring commits of a
public TypeScript repository (excalidraw, `master` and its two parents; `git archive` gives 60 MB of
tar each, 1,497 entries), unpacked with `source.Unpack` under the example configuration's limits; and
two indexes built with `navigation.Build` from a synthetic SCIP index with one global occurrence for
every identifier in every `.ts`, `.tsx` and `.js` file, 1.26 million occurrences in all, more than
scip-typescript writes. Heap is `runtime.MemStats.HeapAlloc` after two collections, before and after
each set is loaded and held.

| Held | Charged | Heap | Heap ÷ charged |
| --- | --- | --- | --- |
| Three archives | 43.6 MB | 46.6 MB | 1.07 |
| Two indexes | 168.4 MB | 244.6 MB | 1.45 |
| The view | 212.1 MB | 291.2 MB | 1.37 |

**What this changes.** Nothing: the view is under 1.5×, so file text is not shared between commits.
Indexes are the closer of the two to the threshold; if a real index measures above it, raise the
charge per occurrence (`navigation.occurrenceCost`, 96 bytes) before anything else. The archives'
charge counts text only: the repository's images and fonts are listed and not held.

## Still open

- Whether `reviewer watch` would review a lower layer's lines on a PR left retargeted by a failed
  cascade (test 6, last point).
- A token holding exactly the workspace's four permissions (test 1).
- The fix inside a real Action run. It has been run with the real binary, outside Actions, on the
  sandbox's own test merge commits, with the Action's arguments (`--pr N --base
  origin/stacks/trunk`). A recorder plugin captured what each binary handed to analyzers:

  | PR | Today's binary | Fixed binary (branch `fix/stacked-pr-base`) |
  | --- | --- | --- |
  | #12, top of stack 13 | `api.ts`, `pricing.ts`, base `origin/stacks/trunk` | `api.ts`, base 23a8f94 (`HEAD^1`), with a note saying why |
  | #24, unstacked | `control.ts`, base `origin/stacks/trunk` | `control.ts`, base 2ca3013 (`HEAD^1`) |

  A run inside Actions needs a release, because the Action downloads a released binary.

## Sandbox state

Left in place for inspection in `adamtait/reviewer-sandbox`: stack 13 (#10 merged, #11 and #12
open), stack 16 (#14 merged, #15 open and conflicted), stack 27 (#25 amended, #26 open and
conflicted), stack 30 (#28 merged with a merge commit, #29 open), and unstacked control #24, with
branches `stacks/trunk`, `stacks/control`, and `stacks/a1-order` to `stacks/f2-above`.
The other session's `main` and `q1*`/`e2e-risk` branches were not touched.
