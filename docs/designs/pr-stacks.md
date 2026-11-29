<!-- SPDX-License-Identifier: MIT -->
# Stacked pull requests in the review workspace

*   **Author:** adamtait
*   **Status:** Proposed (third revision, after two review rounds:
    [round 1](reviews/pr-stacks/consolidated_review_report.md),
    [round 2](reviews/pr-stacks/round-2/consolidated_review_report.md))
*   **Date:** 2026-11-29

--------------------------------------------------------------------------------

## Overview

GitHub now lets a pull request sit on top of another pull request's branch, in a chain called a
stack. The bottom pull request targets the trunk (usually `main`); each one above targets the
branch of the one below. The `gh stack` command and GitHub's web pages create, rebase and merge
stacks, and GitHub's API reports a pull request's place in one.

The review workspace ([`review-workspace.md`](review-workspace.md)) shows one pull request at a
time. This design adds stacks to it. A reviewer who opens any pull request of a stack sees the
whole stack around it, reads each pull request as its own page with its own diff, sees which pull
request changed every line, follows code from one pull request into the others, and asks the
assistant questions that span the stack.

The design keeps the workspace's existing rules: the service stores nothing durable, reads
everything from GitHub as the signed-in user, never writes to GitHub, and never runs the code it
shows.

This is the second half of the work. The first half fixed the CLI's GitHub Action. The CLI
(`reviewer`, in this repository) runs analyzers on a pull request's changed lines and posts findings
as comments; its Action runs it in CI. On a stacked pull request it also reviewed every pull request
below. That fix is pull request #43. This design is stacked on #43, and its implementation starts
after #43 merges.

The workspace runs as one container on Cloud Run. Users sign in with a fine-grained GitHub token that
has read access to Contents, Pull requests, Metadata and Actions (the "four permissions"). Its
navigation uses SCIP indexes, a standard format for code symbols and their uses, built for
TypeScript by `scip-typescript` in each repository's CI. ADRs 0029 to 0034, which record the
workspace's own decisions, are on trial: they are Proposed, and the team is judging them through
the workspace's first feedback weeks of use before accepting them.

The concept, its reviews, and measurements of GitHub's behaviour are in
[`briefs/pr-stacks-concepts_brief.md`](briefs/pr-stacks-concepts_brief.md) and
[`briefs/pr-stacks-sandbox-results.md`](briefs/pr-stacks-sandbox-results.md), cited below as
"sandbox §N". The sandbox is a private repository in which stacks were built, rebased, amended and
merged with `gh stack` to see what GitHub does.

### Terms

"Base" has at least five meanings across GitHub's API and this code, so the design does not use it
alone.

| Term | Meaning |
| --- | --- |
| Stack | GitHub's native stack of pull requests in one repository, as `GET /repos/{o}/{r}/stacks/{n}` reports it. |
| Layer | One pull request in a stack, written "#N". Its position ("3 of 7") is extra information. |
| Trunk | The branch the bottom layer targets. |
| Layer head | A layer's head commit, as recorded in the snapshot. |
| Comparison point | The commit a layer is compared against to find its own change: the head of the layer whose branch the layer's `base.ref` names, or the trunk's tip when `base.ref` is the trunk. |
| Layer base commit | merge-base(comparison point, layer head). This is where GitHub's own diff for the pull request starts (sandbox §8). |
| Own change | The diff from a layer's base commit to its head: the files and lines GitHub shows on that pull request. |
| Up to date | A layer is up to date when it contains its comparison point, so that its layer base commit is that commit. A layer that is not is *out of date*: the author changed or rewrote a layer below and has not restacked this one. A layer compared against the trunk is up to date whatever the trunk has done since. |
| Left behind | A merged layer whose changes are not in the trunk the layer above was retargeted to, because GitHub could not rebase the layer above (sandbox §6). The layer above reads "needs a rebase". It is compared against the trunk, so it is also up to date: both apply. |
| Tip | The head of the top open layer. It contains every open layer's changes only when every layer is up to date. |
| Trunk merge base | The bottom open layer's base commit. When every layer is up to date, it is also merge-base(trunk, tip). |
| Combined diff | The diff from the trunk merge base to the tip: the whole stack as one change. |
| Snapshot | The stack at one moment: the trunk, the trunk merge base, the tip, and each layer's number, state, head, layer base commit, and whether it is up to date or left behind. |
| Identity | A short fingerprint of the stack's layers and their heads, used to tell whether GitHub's stack still matches a snapshot. |
| Review page | One layer's page, read within a snapshot. |
| S1 to S5 | The stages of the implementation, each one pull request (Detailed Implementation Plan). |
| Layer label | Which layer last changed a line: "#N", "already merged (#N)", "trunk", or "unknown" with the reason. |

The review lenses named in Alternatives Considered are the independent reviewers of the concept
brief's two rounds and of this design's review (design, codebase, zoom-out, comprehension,
implementation readiness, structural, catalyst). Experiments E4 to E8 and E10 are the measurements
under Open Questions; there is no E9.

## The Problem

A stack splits one large change into a chain of small ones so that each can be read on its own.
GitHub shows each layer's diff by itself, which is what makes the layers small. It is also what
makes them hard to review: the reason for a change in layer 2 is often in layer 4, and a type
added in layer 1 matters for how layers 3 to 7 use it.

Today a reviewer in the workspace sees one layer and nothing of the rest:

*   Nothing on the page says the pull request is part of a stack, which layers sit above and below,
    or which of them are merged or out of date. The reviewer moves between layers through GitHub.
*   Find-references runs at the layer's own head, so it cannot find uses that a higher layer adds.
    A function added in layer 1 shows no callers, because its callers arrive in layer 3.
*   Nothing says which layer a line came from. In a layer that is out of date or needs a rebase,
    GitHub's diff includes lines from another layer, or from an earlier version of one, as if they
    were this layer's change (sandbox §6, §8). Nothing marks them.
*   The assistant answers about one commit. "What in this stack uses the type #101 adds?" has no
    answer it can reach.

The team the workspace serves writes most changes with coding agents, and agents produce long
stacks: one pull request per task, each on the last. The author has seen stacks of 50 layers; the
design is sized for that.

## Goals

Each goal names a check. The Verification Plan maps each check to a test or a hand check.

1.  **See the stack from any of its pull requests.** Opening any layer of a stack shows every layer,
    bottom to top, with its title, state (open, draft, merged), and whether it is up to date or
    needs a rebase. Merged layers appear as "already merged". Moving to another layer keeps the
    reader in the workspace. *Checked by:* a handler test with a fake GitHub for each fixture state
    (all merged; open and up to date; out of date; amended below; left behind, with one and with two
    merged layers; merged with a merge commit; merged and cascaded; closed without merging).
2.  **Read each layer's own diff in the workspace.** A layer's page shows the same files and lines
    GitHub's diff for that pull request shows. *Checked by:* each fixture records GitHub's own
    `/pulls/N` and `/pulls/N/files` beside its Compares; for each fixture layer, the page's file
    list and the snapshot's layer base commit match GitHub's recorded diff, including a layer whose
    `base.sha` lags (sandbox §2) and out-of-date and amended layers.
3.  **Label every changed line with the layer that last changed it.** Every line of every layer's
    own change carries a layer label, available when the page opens, not
    only for files the reader has opened. A label is never a wrong layer: when the data does not
    settle it, the label is "unknown" with the reason. *Checked by:* experiment E4: labels compared
    line by line with `git blame` on a local clone. Pass: no wrong labels; unknown lines at most 2%
    of all labelled lines per stack on stacks where every layer is up to date; in the out-of-date,
    amended, left-behind and merge-commit states, every line is either right or "unknown", and a
    line an out-of-date layer inherited from an older version of the layer below counts as right only
    if it reads "unknown".
4.  **Find uses across the stack.** Find-references on a layer's page also lists uses that higher
    layers add or change, grouped by the layer that added them, each opening at the tip. *Checked
    by:* a test in which a function added in layer 1 is called only in layer 3, and find-references
    on layer 1 lists the call, labelled #3, opening at the tip.
5.  **Ask the assistant about the stack.** On a layer's page, the assistant answers from that
    layer's commit and can also read the tip. Every excerpt it is given names its commit and layer,
    and is scanned for secrets against the whole file at that commit; an excerpt whose file cannot
    be read for the scan is withheld. *Checked by:* tests with a scripted model: a question reaches
    an answer through a tip excerpt; the excerpt is scanned against the tip's file, not the layer's;
    a planted credential in a tip-only file is caught; an excerpt that names a file with no text to
    scan is withheld.
6.  **Deferred: read the whole stack as one change.** A combined view is in Future Improvements
    until there is evidence readers need it beyond the layer pages and the strip.
7.  **Hold a 50-layer stack within today's limits.** Opening a stack costs the calls given by the
    one formula under "The snapshot": 52 for a 50-layer stack whose layers are all up to date. A view
    never holds more than three repository archives and two navigation indexes, whatever the number
    of layers. *Checked by:* `stack_loaded`'s call count, and the `archive_fetched` and
    `index_loaded` lines carrying `stack` and `layer`, on a generated 50-layer stack.
8.  **Leave existing deployments and pull requests as they are.** A configuration without the new
    stack setting starts as before and shows pages as before. A pull request outside a stack looks
    and behaves as it does today, with one exception, from S5 on: an assistant excerpt that names a
    file whose whole text the service does not hold (a file over the size limit, or a binary file
    named by a lookup result) is withheld instead of sent with only its own lines scanned. *Checked by:* every existing workspace test case passes with no
    change to its assertions (new cases are added beside them), and a test that the shipped example
    configuration, which has the stack block commented out, starts with stacks off.
9.  **Measure whether it helps.** The success measures are that reviewers answer cross-stack
    questions in the workspace, and that review time per stack falls. *Checked by:* log fields that
    tie each page view and question to its stack and layer, and to a hash of the reader's login.
    Review time per stack is the time from a reader's first `pull_view` of any layer of a stack to
    their last, within one day. The baseline is the same measure from S2 onward for stacked pull
    requests opened while stack support is off. This goal has no pass mark: it informs the decisions
    under Future Improvements.

## Non-Goals

**Left to GitHub**

*   Creating, rebasing, reordering or merging stacks, and every other write. Where the reader needs
    one of these (for example "rebase this stack"), the page says so and links to GitHub.

**Left to the CLI**

*   Reviewing each layer on its own in CI. Pull request #43 does this.
*   `reviewer watch` diffing against the local `HEAD`: a defect for every pull request, not only
    stacked ones, recorded as its own fix.

**Not in this version**

*   Computing what the code will look like after a merge or a rebase that has not happened.
*   One archive or one navigation index per layer, or merging indexes.
*   Showing a merged layer's content line by line. Merged layers appear as entries in the stack,
    and their lines as "already merged (#N)" where they show up in an open layer.
*   The assistant reading layers other than its own and the tip.
*   A store that shares file text between commits. Deferred until memory is measured (E10).
*   Stacks longer than the configured `stacks.maxLayers`: their pages are today's pages.
*   A combined view of the whole stack (Future Improvements).
*   Stacks that are not GitHub-native: branches based on each other without `gh stack`, and GitHub
    Enterprise Server, which has no stacks today.
*   Stacks that fork into trees. GitHub's stacks are chains.

## Open Questions

The design's decisions are made (see "Decisions this plan rests on"). What remains is what only
measurement can settle. Each has an owning stage and a fallback, so a bad result changes a stage,
not the design. Procedures are under the Verification Plan.

*   **E4 (S3): are composed labels right?** Pass mark under Goal 3. S4 and S5 wait until E4 passes.
    A wrong label is first a defect to fix in the composer. If one cannot be fixed before S4 is due,
    the fallback is file-level labels, which are exact from file lists alone. If unknown lines exceed
    2% on up-to-date stacks, the fallback is whole-file reads compared in the browser, which needs an
    ADR for a second read path (Future Improvements).
*   **E5 (start of S4): does a layer head's symbol match in the tip's index?** If the exact lookup
    misses on a version bump, S4 adds a lookup that ignores the package version. Either way the last
    fallback is text search at the tip, labelled.
*   **E6 (S2): does GitHub serve the archive of a commit a restack replaced?** Fallback: "this stack
    changed", with the reload.
*   **E7 (S2): does a token with exactly the workspace's four permissions read stacks?** GitHub's
    response headers say `pull_requests=read` suffices. Fallback: the sign-in page asks for one more
    permission.
*   **E8 (start of S1): how does GitHub's compare paginate its files, and where does it stop?** The
    design assumes at most 300 files per compare; a layer over the limit is handled by the "too many
    files" row of the composition table.
*   **E10 (after S4): is memory a problem?** If heap use with a view's three archives and two indexes
    loaded exceeds 1.5 times their charged size, reuse identical file text between neighbouring
    commits.

## Critical User Journeys (CUJs)

### CUJ 1: Open a layer in the middle of a stack

*   **Given**: a repository with a 7-layer stack, layers #101 to #107, all open and up to date. The
    workspace has the stack setting on.
*   **When**: the reader opens #104 from the list of pull requests.
*   **Then**: the page shows #104's own diff, as GitHub would, as soon as today's page would. Above
    it, a stack strip lists #101 to #107 with titles and states, #104 marked as current. Every
    changed line carries a layer label, and #104's lines read "#104". The reader moves to #105 from
    the strip without leaving the workspace.

### CUJ 2: Follow a type into the layers that use it

*   **Given**: #101 adds a type `Order`; #103 and #106 use it.
*   **When**: the reader, on #101's page, asks for references to `Order`.
*   **Then**: the results are grouped: uses at #101's head, then uses added above, "#103 (2), #106
    (1)". Opening a #106 use shows that line at the tip, with the commit named, and its label reads
    "#106".

### CUJ 3: Ask a question that spans the stack

*   **Given**: the reader is on #102's page with an assistant configured for the repository.
*   **When**: they ask "what in this stack calls `withTax`?"
*   **Then**: the answer cites each use with its layer and commit. Every excerpt the model was given
    is listed with its commit and was scanned against the whole file at that commit.

### CUJ 4: The author rebases the stack during the review

*   **Given**: the reader is on #104's page. The author pushes a change to #102 and rebases the layers
    above it.
*   **When**: the workspace learns that the stack on GitHub no longer matches the snapshot.
*   **Then**: within about 75 seconds (a 60-second check answered from a copy at most 15 seconds old),
    or at the reader's next label, reference or question request, the page shows a notice naming the
    layers that moved, and the assistant panel says questions are paused. It keeps showing what it has. Labels, references across the stack and
    questions pause until the reader reloads the stack. Reloading keeps the page and the assistant
    conversation, and re-reads only the layers that moved.

### CUJ 5: A layer that needs a rebase

*   **Given**: #14 was squash-merged; GitHub moved #15 onto the trunk but could not rebase it because
    of a conflict (sandbox §6).
*   **When**: the reader opens #15.
*   **Then**: the strip shows #14 as merged and #15 as needing a rebase. #15's diff matches GitHub's,
    which includes #14's files. Those lines read "already merged (#14)" and are collapsed, under a
    notice telling the reader to ask the author to rebase.

### CUJ 6: A layer built on an older version of the layer below

*   **Given**: the author amended #25's commit and force-pushed it, and did not restack #26 (sandbox
    §8). GitHub's diff for #26 now includes #25's earlier version of `e1.ts`.
*   **When**: the reader opens #26.
*   **Then**: #26's diff matches GitHub's. The strip marks #26 as out of date with #25. The lines of
    `e1.ts` read "unknown: #26 is out of date with #25", here and at every layer above, including
    at the tip. #26's own `e2.ts` lines read "#26".

### CUJ 7: A layer merged with a merge commit

*   **Given**: #28 was merged with a merge commit and GitHub rebased #29 (sandbox §9).
*   **When**: the reader opens #29.
*   **Then**: the strip shows #28 as merged and #29 as up to date. #28's lines are part of the trunk
    and nothing reads "needs a rebase".

### CUJ 8: A merged layer's page

*   **Given**: #10 of a stack is merged; #11 and #12 are open.
*   **When**: the reader opens #10.
*   **Then**: the page is today's page for #10, with the stack strip, #10 marked as current and
    merged. It has no layer labels: #10's changes are now part of the trunk.

### CUJ 9: A stack the workspace cannot hold

*   **Given**: a stack longer than `stacks.maxLayers`, or a deployment whose cache is too small for
    stack pages.
*   **When**: the reader opens one of its layers.
*   **Then**: the page is today's page, with one line saying why there is no stack view.

### CUJ 10: A pull request outside any stack

*   **Given**: an ordinary pull request.
*   **When**: the reader opens it.
*   **Then**: the page is today's page. No stack strip, no labels, and no GitHub calls beyond today's.

## Technical Plan (Architecture)

### Decisions this plan rests on

| # | Question | Choice | Decided by |
| --- | --- | --- | --- |
| 1 | What a reader reviews | One page per layer, at today's pull request address, read within a snapshot of the stack. | Author (brief) |
| 2 | Where a layer's own diff starts | At merge-base(comparison point, layer head). That is where GitHub's own diff starts (sandbox §8). The page and the snapshot both measure from there, so a layer reads as it does on GitHub, out-of-date layers included, and an out-of-date layer is marked. | Author (Goal 2) |
| 3 | What happens when the stack changes during a review | The service checks every stack-wide request against GitHub's current stack, read at most once per 15 seconds per stack, and answers "stack changed" on a mismatch. Labels, references across the stack and questions pause until the reader reloads. | Author (D1) |
| 4 | Where layer labels are computed | In the service, from each layer's Compare as GitHub sends it, composed in order, once per snapshot, shared by every reader of the stack. | Author (D2) |
| 5 | Which commit navigation uses | Go-to-definition at the layer's head. Find-references at the layer's head, plus uses that higher layers add, found in the tip's index by symbol and checked against the tip's text. | Author (brief; D5) |
| 6 | Which commit the assistant uses | The layer's head, with tools that can also read the tip. Every excerpt carries its own commit and is scanned against the whole file at that commit, or withheld. | Author (brief) |
| 7 | How the feature is turned on, and memory | An optional `stacks` block in the configuration; absent means off. At most three archives and two indexes per view. | Defaults the author asked to be set (D3) |
| 8 | How the decisions are recorded | New ADRs from 0035, each landing with the code that first implements it. ADRs 0029 to 0034 and `review-workspace.md` are on trial and are not edited; each new ADR quotes the clause it narrows. The stack work does not wait for the feedback weeks: it changes no trial record, it is off unless configured, and each stage can be reverted alone. | Author (D4) |

"Brief" means the concept brief's "Decisions made"; D1 to D6 are the decisions made while drafting,
recorded under "Record of decisions" near the end of this document.

### What is new, in one picture

```text
 browser tab                            workspace service                          GitHub
 ───────────                            ─────────────────                          ──────

 open #104 ── GET pulls/104 ──────────▶ pull_view ───────────── GET /pulls/104 ───▶ carries "stack"
          ◀── view, diff files,         (stacked: Compare by     Compare base.ref...head
              stack {number, position}   base.ref, not base.sha)  + files ───────────▶
 draws the diff at once

 ──────────── GET stacks/13 ──────────▶ stack_view ──────────── GET /stacks/13 ────▶
                                        trunk tip ─────────────── GET git/ref ──────▶
                                        planner asks for Compares; each fetched once ▶ (cached by
          ◀── snapshot + identity        snapshot kept in the cache by identity        commit pair)
 checks this layer's head and base
 against pull_view's

 labels ───── GET stacks/13/labels ───▶ guard ───────────────── GET /stacks/13 ────▶ (≤ 1 per 15 s)
              X-Workspace-Stack: 13:<id> same identity? else 409 with current layers
          ◀── runs and defaults, by layer composer over the snapshot's Compares

 references ─ GET stacks/13/references ▶ guard; symbol at the click in #104's index;
          ◀── uses at #104; uses above,  its uses in the tip's index, checked against the
              by layer, at the tip       tip's text; labels

 question ─── POST commits/<head>/questions { stack: {number, identity}, ... }
                                       ▶ guard; tools read #104's head or the tip; the gateway
          ◀── stream; each excerpt names scans each excerpt against the whole file at its own
              its commit                 commit, or withholds it
```

### Turning it on

A new optional block in the service's configuration:

```yaml
stacks:
  maxLayers: 50
```

*   **Absent**, or present with no value: stack support is off. `pull_view` carries no stack, the
    stack routes answer "not found", and every page is today's page. An existing configuration
    starts and behaves as before after an upgrade.
*   **Present**: `maxLayers` is required and must be greater than zero, as every other bound in the
    configuration is, because the service does not choose values that bound memory or GitHub calls.
    A stack with more layers than `maxLayers` gets today's page and one line saying why (CUJ 9).
*   **At start-up**, with the block present, the service checks that `limits.cacheBytes` holds three
    archives at `limits.archiveBytes` plus two indexes at `limits.indexBytes`: one view's archives and
    indexes. If it does not, stack support stays off, the start-up log says why, and every stacked
    page carries that reason. The service still starts. Snapshots, Compares and labels share the
    cache but are not part of the check, so the operating guide recommends headroom above it.
*   **The example configuration** ships the block commented out, with the explanation, because its
    `cacheBytes` meets the minimum exactly.
*   **Rollback**: an older version rejects the unknown `stacks` key, so the rollback note says to
    remove the block first.

### `pull_view` on a stacked pull request

GitHub's pull request resource carries a `stack` object when the pull request belongs to a stack:
the stack's number, its size, this pull request's position, and the trunk (sandbox §1). Pull request
#43 added it to `ghclient.PullRequest`, and the workspace already reads that resource on every open.
`catalog.View` changes in two ways, both only when stack support is on and GitHub sent a stack:

*   **It measures from the base branch, not `base.sha`.** Today it compares `pr.Base.SHA...head`
    (`catalog/pulls.go:79`), and `base.sha` can lag the branch it names (sandbox §2). For a stacked
    pull request it compares `pr.Base.Ref...head`: the same one call, resolved by GitHub to the
    branch's current tip, which is where GitHub's own diff starts (sandbox §8). An unstacked pull
    request keeps today's call.
*   **It returns the stack with the view**, so the handler can add `stack: {number, position, size,
    trunk}` to the response. When stack support is off for a reason readers should see (cache too
    small; stack longer than `maxLayers`), the response carries `stackUnavailable: {reason}`
    instead. When the block is absent, it carries neither, as today.

An unstacked pull request costs no extra call (CUJ 10).

### The snapshot

`GET /api/v1/repos/{owner}/{repo}/stacks/{n}` (`stack_view`) builds it. It is not guarded: it is
how a reader gets a current snapshot.

**What it reads.**

1.  `GET /repos/{o}/{r}/stacks/{n}`: every layer bottom to top, with number, title, state, draft
    flag, merge time, head and base (API notes). If it has more than `maxLayers` layers, the route
    answers that, and the page keeps today's view.
2.  `GET /repos/{o}/{r}/git/ref/heads/{trunk}`: the trunk's tip, so that every Compare names two
    commits.
3.  Compares, as the planner below asks for them, each with files and patches, each between two
    commits, each fetched at most once and kept in the cache by that pair.

**The planner.** `stackmap` decides which Compares to make, from what it knows so far, because some
depend on earlier answers. `stacks.Load` asks it for the next Compares, fetches them, hands the
results back, and repeats until the planner returns the snapshot. Its rules, in order:

1.  **Each open layer.** The comparison point is the head of the layer whose branch is this layer's
    `base.ref`, or the trunk's tip if `base.ref` is the trunk. Compare(comparison point...head).
    *   `ahead` or `identical` with merge base equal to the comparison point: up to date.
    *   `diverged` or `behind`: out of date. One more Compare, (layer base commit...comparison
        point), files only, lists the files that changed below since this layer was built ("moved
        below").
    *   The response's `merge_base_commit` is the layer base commit; its files are the layer's own
        change, the same as GitHub's diff (sandbox §8).
2.  **A layer whose `base.ref` names a layer closed without merging.** Its comparison point is the
    closed layer's head. The closed layer is compared against its own comparison point too, and its
    lines are labelled "unknown: #N was closed without merging".
3.  **Merged layers directly below the bottom open layer**, from the nearest down, while the previous
    one was left behind:
    1.  Compare(merged head...trunk tip). `ahead` or `identical`: the merged head is in the trunk
        (a merge-commit merge, sandbox §9). The layer is merged; stop.
    2.  Otherwise, Compare(merged head...open head). `ahead` or `identical`: the open layer still
        contains the merged head, which the trunk does not: left behind (sandbox §6). Record it and
        go on to the next merged layer down.
    3.  Otherwise the open layer was rebased after a squash or rebase merge (the usual case, stack
        13): merged, its changes in the trunk; stop.
4.  **Left-behind chain.** For the left-behind layers found in rule 3, oldest first, one Compare per
    link: (trunk merge base...oldest left-behind head), then each left-behind head to the next, then
    the newest to the open head. Each link's merge base must equal its starting commit; a link that
    fails makes its files "unknown".
5.  **Other merged layers**, further down: merged, no Compare.
6.  **No open layer**: no tip, no trunk merge base; the strip only.

**When a Compare fails.** It is retried once. If it fails again, that layer and every layer above it
are recorded as unreadable: the strip still shows them, their labels are "unknown: GitHub did not
answer", and the snapshot is not cached, so the next request tries again.

**The response** has the stack number, the trunk, the trunk merge base, the tip, the identity, and the
layers in order. Each layer has number, title, state, draft flag, merged flag, left-behind flag,
needs-a-rebase flag (the layer below is left behind), up-to-date flag, readable flag, head, layer base
commit, and changed-file count. The trunk's tip is used inside the service and not sent: it can move
without the identity changing.

**The identity** is the hex SHA-256 of a fixed text form: `stack <n>`, then one line per layer in
GitHub's order with its number, state, `base.ref` and head. The trunk's tip is left out, so a push to
the trunk does not mark every stack changed.

**What the service keeps.** Every Compare, in the existing cache, keyed by repository and the pair of
commits it compared; a Compare between two fixed commits never changes. The snapshot, under its
identity. Both are charged at their size and dropped like any cache entry. Nothing survives a restart,
as today.

**What the browser keeps.** The snapshot and its identity, in `sessionStorage`, keyed by repository
and stack number, as it already keeps closed files (`web/src/nav/closed.ts`). Moving between layers in
the tab reuses it. A new tab, or a link opened fresh, takes a new one. Snapshots are not put in the
address: fifty commit hashes would add about 2 KB, and a shared link should show the stack as it is
now.

**Cost: the one formula.** Opening a stack costs

    2 + L + O + M

calls: the stack read and the trunk read, one Compare per open layer (L), one per out-of-date layer
(O), and for the merged layers directly below the bottom open layer, 1 if the nearest is in the trunk,
2 if it was rebased, or 2 per left-behind layer plus one per link of the chain (M). A 50-layer stack
whose layers are all up to date costs 52. A reload repeats only Compares whose pair of commits
changed; a restack of every layer repeats them all. A rebuild after eviction repeats only evicted
Compares, plus the trunk read if the trunk moved. Labels add no calls unless their Compares were
evicted, in which case those are fetched again. Every other count in this document refers here.

### A layer's page

A layer's page is today's pull request page, with a stack strip and layer labels:

*   **It draws at once, as today**, from `pull_view`'s head, merge base and file list.
*   **The snapshot is checked against it.** When the snapshot arrives, the page compares the
    snapshot's head and layer base commit for this layer with `pull_view`'s. Both now measure from
    the same place (`base.ref` and the comparison point name the same branch tip), so they match
    unless GitHub moved between the two reads. Then the page shows the stack-changed notice and
    reloads the snapshot. The code view does the same with the head it reads.
*   **The stack strip** lists the layers bottom to top: number, title, draft or merged, up to date or
    not, "needs a rebase" where it applies, with the current layer marked. Merged layers read
    "already merged". Each entry links to that layer's page; "needs a rebase" also links to the pull
    request on GitHub. At 390 points wide, the strip shows each layer's number and state without
    horizontal page scrolling.
*   **Layer labels** beside every changed line (below). Until they arrive the gutter says "labels
    loading". Once they arrive no gutter cell is empty.
*   **A merged or closed layer's page** is today's page with the strip, its own entry marked, and no
    labels (CUJ 8).

If the snapshot cannot be built (a rate limit, a stack longer than `maxLayers`, a cache too small),
the page is today's page with one line saying why. A failure in stack data never makes the page
fail.

### The stack guard

Decision 3. These routes are guarded: `stack_check`, `stack_labels`, `stack_references`, and
`question` when its body names a stack. The three `stack_*` routes carry the snapshot's identity in
a header, `X-Workspace-Stack: <number>:<identity>`. A question carries it in its body, in a `stack`
field, because the question route already reads a body and its other fields describe the question.
Before answering, the service:

1.  reads `GET /stacks/{n}` with the user's token, or uses the copy read for that repository and
    stack within the last 15 seconds (only after the request's own access check, so a remembered copy
    is only ever served to a user GitHub lets read the repository);
2.  computes the identity. If it differs, it answers `409 stack_changed` with GitHub's current
    layers: number, state, base ref and head for each. The browser compares them with its snapshot
    and names the layers that moved.
3.  If it matches, it takes the snapshot from the cache under that identity, or rebuilds it with the
    stack read it just made and the Compares already cached.

Routes addressed by commit (files, trees, search, go-to-definition, a layer's own references) are not
guarded: a commit's content never changes. `stack_view` is not guarded: it builds a current snapshot.

On `409 stack_changed` the page keeps showing what it has and shows: "This stack changed on GitHub:
#102 and #104 to #107 moved. Labels, references across the stack and questions are paused until you
reload the stack." Reloading takes a new snapshot without leaving the page and keeps the assistant
conversation; its earlier excerpts keep their commits and still open the code they quoted.

While the tab is visible, the browser also asks `stack_check` every 60 seconds, so a reader who is
only reading learns of a change too (CUJ 4). It answers `{"current": true}` or the 409 above, and
costs at most one GitHub call per 15 seconds per stack, however many readers have it open.

**What this costs when the author keeps pushing.** Every push to any layer, and every layer an agent
adds on top, changes the identity, so cross-stack features pause for every reader of the stack until
they reload. The `stack_changed` log line counts it. A mode that does not pause (keeping answers for
the old commits, which never change, and marking them as older) is a future improvement, to build
when the median stack session sees more than one pause per ten minutes of reading over two weeks.

### Layer labels

Decision 4. A new package, `internal/workspace/stackmap`, standard library only and with no I/O,
composes them.

**Input.** The snapshot's Compares, in order from the bottom: each open layer's own change, with
files and patches, and the extra Compares the planner made for out-of-date, closed and left-behind
layers.

**Why the composition is exact.** Each up-to-date layer's Compare starts at its comparison point,
which is the head of the layer below; the planner checks this from the Compare's merge base. So
applying the Compares in order replays exactly the commits from the trunk merge base to each head.
This chaining is checked from commit hashes, not assumed. Where it does not hold, the affected files
are "unknown", as set out below.

**How a file's labels are held.** For each file, an ordered list of runs, each a range of lines and
one label, in the coordinates of the head reached so far, plus a default label for lines in no run,
which starts as "trunk". The composer reads only patches and never needs a file's length. Applying a
layer's patch: the lines a hunk removes leave their runs; its context lines keep their labels and
move to their new line numbers; its added lines become a run labelled with the layer; lines between
hunks move by the running difference in line count. A patch whose hunks overlap, go backwards, or
whose line counts disagree with their own headers is malformed, and the file's default becomes
unknown. These checks catch bad input; the chaining is what makes the labels right. The existing
patch parser in `internal/diff` is not reused: it counts context lines as changed and drops files
with no patch, which is right for the CLI's diff filter and wrong here.

**Each case.**

| Case | What the composer does |
| --- | --- |
| Up to date | Apply the layer's patch. |
| Out of date | Every file in the "moved below" list gets default and runs "unknown" (reason: out of date, with this layer and the layer below) at this layer's head and at every head above, whether or not this layer touched it. Other files: apply the patch; their content at the layer base commit equals their content at the comparison point, so the chaining holds for them. This covers a lower layer amended or force-pushed (sandbox §8): its earlier version's files are in the list. |
| Left behind | Apply the chain links in order: the merged layers' links labelled "already merged (#M)" with each layer's own number, then the link to the open head labelled with the open layer. This replaces the open layer's own Compare against the trunk, which already contains the merged layers' files (sandbox §6). |
| Closed without merging, below an open layer | Apply the closed layer's Compare with every added line labelled "unknown: #N was closed without merging". |
| A file with no patch and a status other than `renamed` | Default "unknown" (reason: no patch) at this layer and above. The `changes` count is not trusted: GitHub sets it to 0 when it drops patches (sandbox §5). |
| A pure rename | Its runs and default move to the new path. |
| `copied` | As a new file. |
| A layer whose Compare lists 300 files (GitHub's limit) | The layer's default for files not in its list becomes "unknown" (reason: too many files), at this layer and above; files in the list are composed as usual. The page's file list still comes from `pull_view`, up to 3,000 files. |
| A layer that was unreadable (a Compare failed twice) | The layer's default for every file becomes "unknown" (reason: GitHub did not answer), at this layer and above. |
| Once a file is unknown | Lines that later layers add to it are still labelled with those layers: their patches say exactly which lines they added. All its other lines stay unknown. |

**Output.** `GET stacks/{n}/labels?layer=N` (guarded) returns, for layer N's head: a default label for
the layer (for files with no entry); for every file in layer N's own change, its default label and
its runs. The page shows the run's label, else the file's default, else the layer's default. Lines
are counted from 0 with an exclusive end, as the API already counts. An unknown label carries a
reason code and the layer numbers it names, so the page renders "#26 is out of date with #25" (CUJ
6).

**Cost.** None beyond the snapshot, unless Compares were evicted. The result is kept in the cache
under the snapshot's identity, charged at its size, and shared by every reader of that snapshot.
Composition is local work: it runs outside the bound on GitHub calls, with at most one composition in
flight per identity, so concurrent readers of one snapshot wait for the same result.

**The recorded rule.** `review-workspace.md` says: "For each changed file, the browser asks for the
file's text at the merge base and at the head commit, and draws the diff from those two versions.
... The service computes no diff." ADR-0036 narrows the last sentence to: "The service computes no
diff of its own. It composes GitHub's patches into layer labels." The service still never compares
two texts line by line. `review-workspace.md` itself is not edited (decision 8).

### References across the stack

Decision 5. Go-to-definition is unchanged: it runs at the layer's head, whose index covers that
layer and every layer below it.

`GET stacks/{n}/references?layer=N&path&line&character` (guarded) answers in two groups:

1.  **At #N's head**: today's find-references at the layer head.
2.  **Added or changed above, at the tip**: the global symbols at the clicked position in #N's index,
    looked up in the tip's index by symbol, not by position. SCIP keys a global symbol without a path
    (`navigation/load.go:166-171`), so no line mapping between commits is needed.
    *   Local symbols (a function's own variables) are keyed by file and numbered per index run, so a
        local number at the tip can name a different variable. Group 2 is not offered for them.
    *   Each use is checked against the tip's text: the text at the use must equal the clicked word,
        as go-to-definition checks its targets. Uses that fail are dropped.
    *   A use is kept only if its line's label at the tip is a layer above N, or unknown (marked
        unknown). Uses on lines labelled N or below, "already merged", or "trunk" exist at N's head
        too, so group 1 has them.
    *   Uses are grouped by that layer and carry the tip's commit.

The tip's index and the tip's archive load on the first such request. The archive is what the text
check reads; it is the third archive the start-up check allows for. The tip must be indexed by CI
like any other pushed commit: the index workflow runs on every push, and GitHub's own rebases trigger
it too (sandbox §3). While the tip has no index yet, group 2 says so and offers the text matches at
the tip.

**When a layer above N is out of date**, group 2 says so: the tip may lack that layer's newest version
of the code below it.

**When the symbol lookup misses (experiment E5).** scip-typescript writes a package's name and version
into each symbol, so a layer that changes a `package.json` version changes that package's symbols. If
E5 shows the exact lookup misses in that case, S4 adds a lookup that ignores the version part. Either
way, when nothing is found, the route falls back to a whole-word text search at the tip, labelled as
such. An empty result never reads "no uses above this layer".

A navigation result today carries no commit, and the page opens every result at the commit on screen
(`web/src/nav/navigation.ts:72-82`). Results gain an optional `sha`, and the page opens a result at
its own commit when it has one. The code view names the commit it shows: "stack tip, head of #107",
not only a hash.

### The assistant

Decision 6.

*   **An excerpt carries its commit.** ADR-0031 says "the whole file is scanned behind any lines
    quoted from it", and `review-workspace.md` says the tools "act on the commit the question is
    about". ADR-0038 narrows the second: a tool may read the tip, and the whole file is scanned at
    the commit the lines were quoted from. `gateway.Segment` gains `SHA`, empty meaning the
    question's commit. The gateway reads whole files through a function that takes a commit and a
    path, and reads only from the commits the question already holds (the layer's, and the tip's
    once loaded); it never fetches. It stamps each excerpt event with the segment's commit.
*   **An excerpt with no whole file to scan is withheld.** Today, when the gateway cannot read the
    whole file behind a segment, it scans only the segment's own lines and sends them
    (`gateway.go:307-309, 549-552`). Today's tools read files the question's commit holds as text, so
    that happens only for a path held as a mark: a file over the size limit, or a binary file that a
    lookup result names. From S5 on, a segment that names a path whose whole text the question's
    commits do not hold is withheld, the reader is told why, and the log says so. Segments that name
    no path (the description, search summaries, the changed-file list) are not affected. This is the
    one change Goal 8 names.
*   **The question is still about the layer.** Its commit is the layer head. A selection must come
    from that commit, as today.
*   **A question names its stack** with a `stack: {number, identity}` field, which the browser sets on
    every question asked from a stack page. Such a question passes the stack guard and is offered
    the stack tools. Without the field, the question is today's question.
*   **The layer it is about comes from the snapshot.** Its title and file list come from the snapshot
    and its Compare. Its description comes from `GET /pulls/N`, accepted only if that response's head
    is the snapshot's head; otherwise the question answers "stack changed".
*   **New tools**, offered only on a question that names a stack:
    *   `stack_outline`: the layers with number, title, state, up to date or not, needs a rebase, and
        changed-file count. Not their descriptions: fifty descriptions of up to 20,000 characters
        each would exceed a question's token budget.
    *   `read_file`, `search_text`, `find_references` and `list_changed_files` gain a `layer` argument,
        `"this"` (the default) or `"tip"`. A file read at the tip comes back with the tip's commit.
    *   `layer_of`: the layer label of a range of lines, at the question's layer or the tip.

    Reading any other layer is a future improvement: it would add a fourth archive and a third index
    to a view.

The conversation stays in the page, as today. Within a tab it is kept across a snapshot reload and
across moves between layers of the same stack, keyed by stack, instead of being lost on every move.

### Memory

| View | Archives held | Indexes held |
| --- | --- | --- |
| A layer's page | 2: layer base commit and layer head, as a pull request page today | the layer head's |
| ...after a reference across the stack, or an assistant read at the tip | 3: plus the tip's | 2: plus the tip's |

The bound is per view. The cache is shared by every reader of the service, as it is today: two
readers on different stacks need two views' worth, and the cache drops the entry used longest ago
when it is full. The start-up check makes sure one view's archives and indexes fit; it does not
cover snapshots, Compares, labels, or other readers.

Compares in flight are held outside the cache until they are stored. Each response is read with a
limit of `limits.fileBytes`; a larger one is treated as a failed Compare. With at most eight in
flight, they hold at most eight times `limits.fileBytes`.

No store that shares file text between commits is built. If E10 shows memory pressure, the cheaper
step is to reuse an identical file's text from a neighbouring commit of the same repository at
unpack time, still charging each commit its full size.

### GitHub calls and rate limits

Stack reads, trunk reads, Compares and description reads are small and must not wait behind archive
downloads in the cache's two load slots (`source/cache.go:41-47`). They go through their own bound:
at most eight at once per service, created at start-up. Eight is a starting value with one aim: a
50-layer snapshot loads several layers at a time (about seven rounds of Compares) while other
readers' calls still get through. It is a constant beside the cache's two load slots, with that
reason in its comment, and the `stack_loaded` timings show whether it needs changing.

A rate-limited response fails at once rather than waiting inside the request: the route answers `503
github_rate_limited` with the number of seconds until GitHub's limit resets, taken from `Retry-After`,
or from `X-RateLimit-Reset` when that is all GitHub sent. The page says when to try again. `ghclient`
today recognises a rate-limited 403 by its message only; it gains a `RateLimitError` for 403 and 429
that carries the wait.

### When GitHub does not serve an old commit (experiment E6)

A snapshot names commits that a rebase may have replaced. If GitHub stops serving the archive or the
files of such a commit, the request fails as "not found" today. For a commit that is in the snapshot,
the browser reads that as "this stack changed", shows the notice, and offers the reload, rather than
showing "not found".

### The trust rule, extended

`review-workspace.md` relies on GitHub for a pull request's commits, base, files and source, and on
CI for the navigation index, which it treats as written by whoever pushed the commit. Stacks add:

| Data | Source | How far it is relied on |
| --- | --- | --- |
| Stack membership, order, layer states, base refs and heads | GitHub's stacks API, read with the user's token | Trusted. Used for the strip, the snapshot and the guard. |
| Each layer's own change and base commit | GitHub's compare, between two named commits | Trusted, as the merge base and file list are today. |
| Uses found in the tip's index | The tip's CI-built index | Not verifiable, as today, and bounded the same way. Checked against the tip's text. Results carry the "from the CI-built index" label and the tip's commit; on a layer page they may come from an index built by whoever pushed the tip. |

`review-workspace.md` binds an index to "the commit on screen": "An index is accepted only from a
run that GitHub reports as a push run of the index workflow file for the commit on screen." ADR-0037
narrows "the commit on screen" to "the commit the result is located in".

### Logs

| Line or field | When | Stage |
| --- | --- | --- |
| `stack_loaded` | a snapshot is built: repository, stack, layers, merged, out-of-date, left-behind and unreadable counts, GitHub calls, time | S2 |
| `stack_changed` | the guard finds a mismatch: route, layers that moved | S2 |
| `stack`, `layer` and a hash of the login on `pull_view` | every view of a stacked pull request, stack support on or off (Goal 9) | S2 |
| `stack` and `layer` on `archive_fetched`, and a new `index_loaded` line with the same fields | an archive or index is loaded for a stack page (Goal 7) | S2 |
| `labels_composed` | labels are composed: files, lines, unknown lines by reason, bytes cached | S3 |
| `cache_evicted` | an entry is dropped, with its kind and size | S3 |
| `stack` and `layer` on `question` | every question from a stack page | S5 |
| `excerpt_withheld_no_text` | the gateway withholds a segment whose whole file it does not hold | S5 |

## Alternatives Considered

Grouped by the decisions in the Technical Plan. "Rejected by author" marks a choice the author made:
either in the concept brief's "Decisions made" section
([`briefs/pr-stacks-concepts_brief.md`](briefs/pr-stacks-concepts_brief.md)), or while drafting this
design, recorded as D1 to D6 under "Record of decisions". Otherwise the entry names the review lens
that raised it, or the measurement that settled it. Every reason states the trade-off.

### Decision 1: what a reader reviews

#### The whole stack in one session, at the tip

*   **Pros**: one archive pair and one index for the whole stack; every answer at one commit.
*   **Cons**: the reader loses each layer's page, which is what makes a stack readable; a line on a
    lower layer may not exist at the tip, so navigation from a layer's own diff breaks.
*   **Reason for Rejection**: Rejected by author (brief): losing each layer's page costs more than the
    archives it saves. The tip remains the source for uses added above a layer.

#### One archive and one index per layer, or one merged index

*   **Pros**: every layer's text and symbols at hand.
*   **Cons**: 51 archives for a 50-layer stack against a cache sized for a few; a merged index has no
    single commit to check its positions against.
*   **Reason for Rejection**: raised in the brief's first round; rejected by every lens. A view needs
    at most three archives, and the tip's index covers every open layer.

#### No snapshot object; stack data as a field of the pull request view

*   **Pros**: the least new code.
*   **Cons**: moving between layers in one tab mixes moments of the stack, with labels from one and a
    diff from another.
*   **Reason for Rejection**: raised by zoom-out. Rejected by author (brief) in choosing a snapshot:
    mixed moments on one page cost more than a small `sessionStorage` module, which is all the option
    saves (round-1 review, Stage 8).

#### The snapshot held only by the service, with an id in the page

*   **Pros**: one copy, shared by every request.
*   **Cons**: the page would depend on state the service loses when Cloud Run stops an idle container,
    after about 15 minutes.
*   **Reason for Rejection**: raised and rejected by the structural lens. The design keeps the
    browser's copy as the page's record, and the service's copy only as a cache it can rebuild from
    GitHub.

#### The snapshot sent in every request body

*   **Pros**: the service needs no copy at all.
*   **Cons**: fifty layers' data on every request; the service would have to check every field it is
    given before trusting it, which costs the same calls as rebuilding it.
*   **Reason for Rejection**: raised in the brief's second round; replaced in this revision by
    rebuilding from cached Compares, which needs no request body.

#### The snapshot in the address

*   **Pros**: a link reproduces exactly what the sender saw.
*   **Cons**: about 2 KB of commit hashes for 50 layers; a shared link would show an old stack.
*   **Reason for Rejection**: rejected by the codebase, comprehension and catalyst lenses.

### Decision 2: where a layer's own diff starts

#### From the pull request's recorded `base.sha`

*   **Pros**: one field already on the pull request; today's page uses it.
*   **Cons**: `base.sha` did not move on a plain push to the layer above (sandbox §2) and did move at
    once when the layer below was force-pushed (sandbox §8); no rule for its refresh could be found.
    It also costs a second Compare per layer.
*   **Reason for Rejection**: the first draft of this design used it; this review's critic and
    zoom-out lenses showed it unreliable, and sandbox §8 showed the layer's Compare already gives
    GitHub's starting point.

#### Link out to GitHub for each layer's diff

*   **Pros**: no diff drawing beyond today's.
*   **Cons**: the reader leaves the workspace, and loses labels and navigation, on every layer.
*   **Reason for Rejection**: Rejected by author (brief): labels and navigation are the point of the
    feature, and today's page already draws one layer's diff.

#### Up to date from `base.sha` equality

*   **Pros**: no extra call.
*   **Cons**: `base.sha` is unreliable (above).
*   **Reason for Rejection**: raised in the brief's first round. Ancestry from the layer's Compare asks
    the question directly, at no extra cost, where `base.sha` gives a wrong answer whenever it lags.

### Decision 3: when the stack changes during a review

#### The browser detects the change; a notice that does not block

*   **Pros**: the cheapest; the reader is never interrupted.
*   **Cons**: labels and cross-stack answers rest on the browser's copy alone; a reader who ignores the
    notice reviews old commits.
*   **Reason for Rejection**: Rejected by author (D1): labels resting on an unchecked copy cost more
    than the pauses the service's check causes, which are counted and have a stated trigger for a
    non-pausing mode ("The stack guard").

#### The browser detects the change; the page blocks until reloaded

*   **Pros**: no one reviews an old moment by accident.
*   **Cons**: an agent-written stack is pushed often, so the reader is interrupted often, and each
    reload lost the assistant conversation.
*   **Reason for Rejection**: Rejected by author (D1): interrupting on every push of a busy stack costs
    more than the non-blocking notice the service's check uses.

#### A per-layer identity, so a push pauses only the layers that depend on it

*   **Pros**: a push to the top layer would not pause readers of lower layers.
*   **Cons**: a chain of identities, a dependency rule for each route, and partial reloads; more
    machinery than the evidence so far asks for.
*   **Reason for Rejection**: raised by round 2's zoom-out and catalyst lenses; rejected by its Stage 8
    in favour of counting pauses first, with the trigger under "The stack guard".

### Decision 4: layer labels

#### Each layer's file list from `GET /pulls/N/files`

*   **Pros**: up to 3,000 files per layer; the call today's page makes.
*   **Cons**: addressed by pull request number, so it answers for the current head, not the
    snapshot's. It needed a check of the stack before and after composing, which a stack that keeps
    changing can fail every time, and it fetched what the snapshot's Compares already had.
*   **Reason for Rejection**: the first draft of this design used it; this review's zoom-out and
    critic lenses rejected it. The Compares are addressed by commit and cached.

#### Compose the labels in the browser

*   **Pros**: keeps "the service computes no diff" word for word.
*   **Cons**: every reader downloads every layer's patches, several megabytes for a large 50-layer
    stack, phones included; nothing is shared between readers. It fixes none of the label
    correctness findings.
*   **Reason for Rejection**: Rejected by author (D2): every reader paying the download, with nothing
    shared, costs more than the service holding composed labels.

#### Labels only for files the reader opens

*   **Pros**: the least work.
*   **Cons**: references can land in files nobody opened, and could not be labelled.
*   **Reason for Rejection**: Rejected by author (brief, as amended on 2026-11-28): references and the
    assistant need labels for files nobody opened.

#### File-level labels as the end state

*   **Pros**: exact from file lists alone; no composition.
*   **Cons**: does not say which layer changed a given line.
*   **Reason for Rejection**: Rejected by author (brief): line labels answer "which layer changed this
    line", file labels do not. Kept as the fallback if E4 finds wrong line labels that cannot be fixed
    in time.

#### The touch-count split

*   **Pros**: a file touched by only one layer needs no composition: its file label is its line label.
*   **Cons**: a second path beside composition, needed only to save work that composition already does
    without extra calls.
*   **Reason for Rejection**: raised by the catalyst in the brief's second round. Composition over
    the snapshot's Compares makes no extra calls, so the split saves nothing.

#### GraphQL blame on the tip

*   **Pros**: one call per file; no composition code.
*   **Cons**: labels only in the tip's coordinates, not on a lower layer's diff; needs each layer's
    commit list; cost and token support unverified.
*   **Reason for Rejection**: raised in the concept. A layer's page needs labels in that layer's
    coordinates.

#### Whole-file reads where GitHub sends no patch

*   **Pros**: fewer unknown labels for large files.
*   **Cons**: the service would compare two texts line by line, and it reopens what ADR-0030 rejected:
    "per-file reads for the diff, archives for search — two read paths that must agree on which
    files are text."
*   **Reason for Rejection**: removed while drafting this design, after the author placed labels in
    the service. Kept as a future improvement, with the comparison in the browser.

#### Labels from GitHub's combined compare

*   **Pros**: one call for the whole stack.
*   **Cons**: dropped about 100 of 232 patches on a 9-layer stack with nothing in the response to say
    so (sandbox §5).
*   **Reason for Rejection**: settled by measurement.

### Decision 5: navigation

#### Navigation and references always at the tip

*   **Pros**: one index.
*   **Cons**: a line on a lower layer may not exist at the tip.
*   **Reason for Rejection**: Rejected by author (brief): a line on a lower layer may not exist at the
    tip, so navigation from that layer's diff would break.

#### Map line positions from the layer head to the tip

*   **Pros**: a position-based lookup could run at the tip.
*   **Cons**: needs every intermediate text or patch for the file; wrong wherever a higher layer
    rewrote the line.
*   **Reason for Rejection**: raised by the readiness lens as a fallback. Not needed: global SCIP
    symbols carry no path.

#### Trust the tip's index without checking its text

*   **Pros**: no tip archive for a lookup; matches today's find-references, which does not check.
*   **Cons**: a false index from whoever pushed the tip can list lines that are not uses.
*   **Reason for Rejection**: Rejected by author (D5): a false result from an unverifiable index costs
    more than loading the tip's archive on the first lookup.

### Decision 6: the assistant

#### The assistant at the tip, with selections moved to it

*   **Pros**: no change to the gateway.
*   **Cons**: a selection from a file a higher layer rewrote must be refused; answers are about the
    tip, not the reader's layer.
*   **Reason for Rejection**: raised by the zoom-out, catalyst and readiness lenses. Rejected by
    author (brief): answers should be about the reader's layer, and refusing selections from
    rewritten files costs more than one field on each excerpt.

#### The assistant reading any layer

*   **Pros**: answers about a middle layer with its own text.
*   **Cons**: a fourth archive and a third index in a view, beyond what the start-up check sizes for.
*   **Reason for Rejection**: narrowed in this revision after this review's zoom-out and critic lenses.
    `"this"` and `"tip"` cover CUJ 3. A future improvement.

#### Serve another layer's read from an archive already held

*   **Pros**: no extra archive.
*   **Cons**: the secret scan's correctness would rest on the label logic deciding two files are the
    same.
*   **Reason for Rejection**: raised by round 1's first zoom-out; rejected by its second, because a
    mistake in deciding two files are the same would send unscanned text to the model.

### Decision 7: turning it on, and memory

#### Required new `limits` keys

*   **Pros**: the same shape as every other bound.
*   **Cons**: every existing configuration fails to start after an upgrade, and after a rollback.
*   **Reason for Rejection**: raised by the readiness lens: breaking every existing deployment costs
    more than an optional block.

#### A hard minimum `cacheBytes` that stops the service

*   **Pros**: the operator learns of the problem at once.
*   **Cons**: rejects deployments that copied the example configuration.
*   **Reason for Rejection**: raised by the readiness lens. Stack support turns off instead, with a
    reason.

#### Show a window of the nearest `maxLayers` layers of a longer stack

*   **Pros**: some stack view for very long stacks.
*   **Cons**: the identity, the tip and the labels have no clear meaning for a window; lines from the
    layers left out would read "trunk", a wrong label.
*   **Reason for Rejection**: in the first draft; removed after this review's zoom-out, comprehension
    and readiness lenses.

#### A combined view of the whole stack, in this version

*   **Pros**: reads the stack as one change, with labels.
*   **Cons**: its build condition could not fail, it needs content hashes for binary files, and no
    stated problem is left that the layer pages and strip do not cover.
*   **Reason for Rejection**: deferred after round 2's zoom-out and critic lenses, to Future
    Improvements.

#### A store that shares file text between commits

*   **Pros**: three near-identical archives would cost about one plus their differences.
*   **Cons**: shared text needs reference counting and a new cache contract; nothing measured asks for
    it.
*   **Reason for Rejection**: deferred by every lens until E10: a new cache contract costs more than a
    saving nothing has measured.

### Decision 8: how the decisions are recorded

#### Amend ADR-0031 in place, new ADRs only for new decisions

*   **Pros**: one record per rule; a reader of ADR-0031 sees the current rule.
*   **Cons**: changes a record mid-trial, so the trial judges something other than what was proposed.
*   **Reason for Rejection**: Rejected by author (D4): changing what the trial judges costs more than a
    prose link from the new ADR.

#### Wait for ADRs 0029 to 0034 to be accepted, then supersede

*   **Pros**: uses the log's checked, two-way supersession links.
*   **Cons**: blocks the stack work behind the feedback weeks, and restates a whole ADR to change one
    clause.
*   **Reason for Rejection**: Rejected by author (D4): the delay costs more than an unchecked prose
    link, and the stack work changes no trial record.

### The CLI and Action

#### A stack model in the CLI, or an ADR replacing ADR-0007

*   **Pros**: the CLI would know each layer's base explicitly.
*   **Cons**: more code than the defect needed.
*   **Reason for Rejection**: made unnecessary by pull request #43, which measures each layer from its
    test merge commit's first parent (sandbox §7a). That restores ADR-0007's own rule: "The diff is
    taken against the merge base rather than the base branch tip, so work that landed on the base
    branch after this branch diverged is not attributed to this pull request."

## Risks and Limits

| Risk or limit | Where it is handled |
| --- | --- |
| A Compare fails | Retried once; then that layer and those above read "unknown: GitHub did not answer", the strip still shows, and the snapshot is not cached ("The snapshot") |
| A credential reaches the model through an excerpt from another commit | Scanned against the whole file at its own commit, or withheld (Security and privacy) |
| Limit: stacks longer than `stacks.maxLayers` | Today's page with a reason |
| Limit: three archives and two indexes per view | The assistant reads only its layer and the tip |
| Limit: GitHub Enterprise Server and stacks not native to GitHub | Not supported (Non-Goals) |
| Pauses on every push make busy stacks tiresome to review | "The stack guard": counted by `stack_changed`; a non-pausing mode is a future improvement |
| E4 finds wrong labels | S4 and S5 wait; fallback to file-level labels (Alternatives, Decision 4) |
| GitHub changes how stacks, compares or test merges behave; the feature is new | Every behaviour relied on is dated in the sandbox results; the sandbox stacks stay in place, and S1 re-runs their checks |
| Layers with more than 300 files are common | Files beyond GitHub's 300-file Compare limit read "unknown" at that layer and above; E8 measures the limit; Goal 3's 2% bound shows how often |
| The tip has no index yet, or a partial one | Text search at the tip, labelled (References across the stack) |
| Many readers at once evict each other's archives | `cache_evicted` and peak counts; E10; the operating guide's headroom note |
| A busy stack spends a reader's GitHub rate limit | Calls counted in `stack_loaded`; a rate limit fails at once with the reset time |

## Non-Functional Requirements

### Security and privacy

*   **No new access path.** Every stack route is under `/api/v1/repos/{owner}/{repo}/` and passes the
    existing access check before it reads anything. The guard's 15-second copy of a stack, the cached
    snapshots and the cached Compares are keyed by repository and only consulted after that check.
*   **No write call.** The stacks API's create, add and unstack endpoints are never called. A new test
    walks every route with stacks on and asserts that the fake GitHub saw only reads.
*   **Excerpts are scanned at their own commit, and withheld when they cannot be.** A credential that
    exists only at the tip is caught even though the question is about a lower layer. A segment that
    names a file whose whole text the question does not hold is withheld.
*   **The tip's index is untrusted**, checked against the tip's text, and labelled.

### Performance and cost

*   **GitHub calls.** The one formula under "The snapshot": 52 for a 50-layer stack whose layers are
    all up to date. The guard adds at most one call per 15 seconds per stack. A user's token allows
    5,000 an hour.
*   **Memory.** At most three archives and two indexes per view, and at most eight Compares in flight
    of at most `limits.fileBytes` each (Memory).
*   **Latency.** A layer's diff draws from `pull_view` as fast as today's page. The strip and labels
    arrive when the snapshot does; a 50-layer snapshot takes about seven rounds of Compares at eight
    at a time.

### Rollout and rollback

*   **Off by default.** Without a `stacks` block nothing changes.
*   **Turning it on** is adding the block and restarting. **Turning it off** is removing it and
    restarting.
*   **Rolling back** to a version without stack support: remove the block first, because the older
    version rejects the unknown key.
*   **Stages ship separately.** Each stage leaves the service working with stacks on or off, and can
    be reverted alone. Later features degrade to "no labels", "no references above" or "no stack
    tools", never to an error page.

## Additional Resources

*   [`briefs/pr-stacks-concepts_brief.md`](briefs/pr-stacks-concepts_brief.md): the concept after two
    rounds of review.
*   [`briefs/pr-stacks-sandbox-results.md`](briefs/pr-stacks-sandbox-results.md): GitHub's
    behaviour, measured. The stacks it names:

    | Stack | Repository | State |
    | --- | --- | --- |
    | 3 | `adamtait/reviewer` | 9 layers, all merged by squash |
    | 29 | `adamtait/reviewer` | 10 layers, open, all drafts |
    | 38 | `adamtait/reviewer` | 4 layers, open, up to date |
    | 13 | sandbox | 3 layers; bottom merged by squash, the rest cascaded |
    | 16 | sandbox | 2 layers; bottom merged, top left behind by a conflict |
    | 27 | sandbox | 2 layers; bottom amended and force-pushed, top not restacked |
    | 30 | sandbox | 2 layers; bottom merged with a merge commit, top rebased |
    | (to build in S1) | sandbox | a lower layer pushed and the layer above not restacked (plain out of date); three layers with two merged and left behind together; a layer closed without merging below an open one |

*   [`briefs/pr-stacks-github-api-notes.md`](briefs/pr-stacks-github-api-notes.md): GitHub's stacks
    API ("API notes" above).
*   [`reviews/pr-stacks/`](reviews/pr-stacks/consolidated_review_report.md): this design's review.
*   [`review-workspace.md`](review-workspace.md): the workspace this extends.
*   Pull request #43: the CLI and Action fix for stacked pull requests.

## Future Improvements

*   **A combined view of the whole stack**: the diff from the trunk merge base to the tip, with labels,
    at `/{owner}/{repo}/stack/{n}`. Its file list must come from comparing the two archives, with
    content hashes for binary files, never from GitHub's combined compare (sandbox §5). To build if
    the Goal 9 logs show readers moving through most layers of a stack in one sitting.
*   **A mode that does not pause on every push**, keeping answers for the old commits and marking
    them as older, on the trigger under "The stack guard".
*   **The assistant reading any layer**, with the memory bound restated.
*   **Fewer unknown labels for large files**: read the file at the two commits and compare them in the
    browser with the diff library the page already uses (`@codemirror/merge`). Needs an ADR for the
    second read path.
*   **"Removed above"**: references that a higher layer deletes, by layer.
*   **Stacks that are not GitHub-native**, by following base branches, and GitHub Enterprise Server
    once it has stacks.
*   **Shared file text between commits**, if E10 shows memory pressure.
*   **Comment from the combined view**, which has no single pull request to comment on.

## Record of decisions

Decisions the author made while drafting this design, after the concept brief. The Decisions table
and Alternatives Considered refer to them by number.

| # | Date | Question | Decision |
| --- | --- | --- | --- |
| D1 | 2026-11-28 | What happens when the stack changes during a review | The service checks each stack-wide request against GitHub's current stack and answers "stack changed" (chosen over a browser-only notice and a blocking reload). |
| D2 | 2026-11-28 | Where layer labels are composed | In the service, shared by readers (chosen over the browser). |
| D3 | 2026-11-28 | Memory and rollout | The author asked for defaults to be set: three archives and two indexes per view; an optional `stacks` block. |
| D4 | 2026-11-28 | How decisions are recorded | New ADRs only; ADRs 0029 to 0034 untouched (chosen over amending ADR-0031 in place, and over waiting to supersede). |
| D5 | 2026-11-28 | Whether uses from the tip's index are checked against the tip's text | Checked, loading the tip's archive (chosen over trusting the index). |
| D6 | 2026-11-28 | An out-of-date layer's lines that overlap a lower layer's later changes | "Unknown" (chosen over labelling from the trunk merge base, which can give a wrong layer). |

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Five stages, S1 to S5, each one pull request, stacked with `gh stack` in that order on top of this
design's pull request, which is itself stacked on #43. A `gh stack` stack is a chain, so S4 and S5,
which do not depend on each other's code, are still stacked one on the other. S1 starts after #43
merges.

Every stage:

*   leaves `make check web-test` green;
*   leaves the service working with the `stacks` block present or absent, and an unstacked pull
    request exactly as today (S5's one named exception aside, Goal 8);
*   adds its entry under "Unreleased" in `CHANGELOG.md`;
*   adds a row to `TestTheRouteTableMarksWhatNeedsASession` and handler tests for every route it adds,
    and the new types to `web/src/api/types.ts`, `client.ts` and `examples.test.ts` for every response
    it adds;
*   lands each ADR with the first code that implements it. An ADR's "Implemented by" field names the
    stage until its pull request is opened, then that pull request.

```text
S1 plumbing ─▶ S2 snapshot, strip, guard ─▶ S3 labels (E4 gate) ─▶ S4 references ─▶ S5 assistant
```

**The one coordinate rule.** Inside `stackmap` and the gateway, lines are counted from 1 and a range's
end line is included, as `gateway.Segment` counts them. At the API, lines are counted from 0 and a
range's end is excluded, as the API already counts. Only the handlers convert.

### S1. Plumbing: GitHub calls, the cache, configuration, the pure stack package

#### 1. Experiment E8, first

*   **Proposed Changes**: before `CompareFiles` is written, call GitHub's compare by hand on a sandbox
    pair with more than 300 changed files and on one with 150, with and without `per_page` and
    `page`. Record in the sandbox results whether files page, the page size, and where they stop.
    `CompareFiles` is then written to what was recorded.

#### 2. `internal/ghclient/client.go`, `client_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:
    *   `GetStack(ctx, repo Repo, number int) (StackResource, error)`, a method on `REST` like
        `GetRepo`, not on the `Client` interface. `StackResource {Number int \`json:"number"\`; Open
        bool \`json:"open"\`; Base Ref \`json:"base"\`; PullRequests []StackPull
        \`json:"pull_requests"\`}`, `StackPull {Number int \`json:"number"\`; Title string
        \`json:"title"\`; State string \`json:"state"\`; Draft bool \`json:"draft"\`; MergedAt
        *time.Time \`json:"merged_at"\`; Head Ref \`json:"head"\`; Base Ref \`json:"base"\`}`.
    *   `GetBranchTip(ctx, repo Repo, branch string) (string, error)`: `GET /repos/{o}/{r}/git/ref/heads/{branch}`,
        with the branch's `/` characters left as path separators.
    *   `RateLimitError {RetryAfter time.Duration}` and `ErrRateLimited`, both new. `do` returns a
        `*RateLimitError` for a 429 and for the 403 it already recognises as a rate limit, and
        `errors.Is(err, ErrRateLimited)` matches it. `RetryAfter` comes from `Retry-After` in seconds,
        else `X-RateLimit-Reset` minus now, else zero. The parsing follows the existing
        `Retry-After` handling in `internal/model/interactions.go:372`, copied rather than imported,
        because `ghclient` must not depend on `model`. The existing message text is kept.
    *   Tests: a stack shaped like sandbox stacks 3 and 13, with each layer's `base`; a branch tip for a
        branch named `stacks/trunk`; `RateLimitError` from a 429 with `Retry-After`, from a 403 with
        only `X-RateLimit-Reset`, and with neither.

#### 3. `internal/ghclient/stream.go`, `stream_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `CompareFiles(ctx, repo Repo, base, head string) (CompareResult, error)`,
    with `base` and `head` full commit hashes. `CompareResult {Status string; AheadBy, BehindBy int;
    MergeBase string; Files []ChangedFile; Truncated bool}`, decoded from `status`, `ahead_by`,
    `behind_by`, `merge_base_commit.sha` and `files`, paging as E8 recorded and setting `Truncated` at
    GitHub's limit. The response is read with a limit of `limits.fileBytes`, passed in by the caller;
    a larger one is an error. `Compare` is unchanged; its comment is corrected: `per_page=1` sends at
    most one file and its patch. Tests beside `TestCompareReturnsTheMergeBase`: `ahead`, `identical`,
    `diverged`, `behind`; paging; truncation; a file with no patch; the size limit.

#### 4. `internal/workspace/source/cache.go`, `source_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:
    *   `Add(key Key, value Sized)`: stores a value built elsewhere, without a load slot. If the key is
        already held, the old entry is replaced: its size leaves `used`, it leaves the list, and the new
        entry takes its place, so no stale entry stays counted. Then entries are evicted, used longest
        ago first, until `used` fits.
    *   `NewCache` takes an optional `OnEvict func(key Key, size int64)`. Evictions are collected while
        the lock is held and `OnEvict` is called after it is released, so the callback can log without
        deadlocking.
    *   `Get` keeps its rule of one load in flight per key.
    *   Tests: an added value is found by `Get` without calling its loader; adding the same key twice
        leaves `used` equal to the second value's size; adding past the limit evicts and calls
        `OnEvict` outside the lock (a callback that calls `Stats` does not deadlock).

#### 5. `internal/workspace/stackmap/` (Create: `stackmap.go`, `input.go`, `planner.go`, `runs.go`, `compose.go`)

*   **Type / Scope**: Go library, standard library only, no I/O. Its own types; it never imports
    `ghclient`.
*   **Proposed Changes**:
    *   `stackmap.go`: the package comment; `Kind` (`KindLayer`, `KindAlreadyMerged`, `KindTrunk`,
        `KindUnknown`); `Reason` (`ReasonOutOfDate`, `ReasonNoPatch`, `ReasonTooManyFiles`,
        `ReasonMalformedPatch`, `ReasonUnreadable`, `ReasonClosedUnmerged`); `Label {Kind; Number int;
        Reason Reason; Layers []int}`, where `Layers` are the layer numbers the reason names.
    *   `input.go`: `Stack {Number int; Trunk, TrunkTip string; Layers []StackLayer}`, `StackLayer
        {Number int; Title, State, BaseRef, HeadRef, Head string; Draft, Merged bool}`; `Compare {Base,
        Head string; FilesWanted bool}`; `CompareResult {Status string; AheadBy, BehindBy int;
        MergeBase string; Files []FilePatch; Truncated, Failed bool}`; `FilePatch {Path, PreviousPath,
        Status, Patch string}`. `stacks` converts `ghclient` types into these.
    *   `planner.go`: `NewPlanner(s Stack) *Planner`; `(*Planner).Next() []Compare`, the Compares it
        needs and has not been given, empty when done; `(*Planner).Give(c Compare, r CompareResult)`;
        `(*Planner).Snapshot() (Snapshot, error)` once `Next` is empty. The rules are the six under
        "The snapshot", in order. `Snapshot {Number int; Trunk, TrunkMergeBase, Tip, Identity string;
        Layers []Layer; Compares []PlannedCompare}`, `Layer {Number int; Title, State string; Draft,
        Merged, LeftBehind, NeedsRebase, UpToDate, Readable bool; Head, LayerBase string; ChangedFiles
        int; MovedBelow []string}`, `PlannedCompare {Compare; Role (Own | MovedBelow | Chain |
        Closed); Layer int}`. `Identity(s Stack) string`: hex SHA-256 of `"stack <n>\n"` and then
        `"<number> <state> <base ref> <head>\n"` per layer in GitHub's order.
    *   `runs.go`: a file's labels: ordered runs `{Start, End int; Label}` and a default label; applying
        one unified-diff patch (hunk headers, context, removed and added lines); reporting a malformed
        patch.
    *   `compose.go`: `Compose(s Snapshot, results map[Compare]CompareResult) *Labels`, the cases of
        the composition table. `(*Labels).ForLayer(n int) LayerLabels` with `LayerLabels {Default
        Label; Files map[string]FileLabels}` and `FileLabels {Default Label; Runs []Run}`;
        `(*Labels).AtTip()` the same at the tip, used by references; `(*Labels).Size() int64` for the
        cache. Line text is never held.

#### 6. `internal/workspace/stackmap/*_test.go`, `testdata/`, and `docs/designs/trials/` scripts (Create)

*   **Type / Scope**: Unit tests and recorded fixtures.
*   **Proposed Changes**:
    *   `docs/designs/trials/make-stacks.sh` builds the fixture states not yet in the sandbox, with
        `gh stack` on `stacks/trunk`: a lower layer pushed and the layer above not restacked; three
        layers with the bottom two merged together and the top left behind; a layer closed without
        merging below an open one.
    *   `docs/designs/trials/record-stack-fixtures.sh` records, with `gh api`, for each stack: `GET
        /stacks/{n}`, the trunk's tip, every Compare the planner asks for, and GitHub's own `GET
        /pulls/N` and `GET /pulls/N/files` for each layer. Stacks: 3, 29, 38 (this repository); 13, 16,
        27, 30 and the three above (sandbox). The sandbox is private, so the recordings are the
        fixtures, in `stackmap/testdata/<stack>/` as one JSON file per response.
    *   `planner_test.go`: each fixture produces the recorded Compares in order and the expected layer
        states; the identity changes with a head, a state or a base ref and not with the trunk's tip; a
        Compare that fails twice makes that layer and those above unreadable.
    *   `runs_test.go`, `compose_test.go`: one layer; three layers changing one file; a rename; a delete
        and re-add; `copied`; no patch (lines added above still labelled); a truncated layer (its
        default unknown); an out-of-date layer, including files it did not touch; one and two
        left-behind layers; a closed layer; a malformed patch; and for each fixture, the labels for
        every layer, checked by hand once and then kept as expected output.

#### 7. `internal/workspace/rules_test.go` (Modify)

*   **Type / Scope**: Architecture test.
*   **Proposed Changes**: `stackmap` imports only the standard library: no import whose first path
    element contains a dot.

#### 8. `internal/workspace/wsconfig/config.go`, `config_test.go` (Modify)

*   **Type / Scope**: Go configuration.
*   **Proposed Changes**: `Stacks *StacksConfig \`yaml:"stacks"\``, `StacksConfig {MaxLayers int
    \`yaml:"maxLayers"\`}`. A bare `stacks:` decodes to nil and means off. When present, `maxLayers`
    must be greater than zero, with the existing "has no default" message. `StacksEnabled(c Config)
    (enabled bool, reason string)`: false with an empty reason when the block is absent; false with a
    reason when `cacheBytes < 3 × archiveBytes + 2 × indexBytes`. Tests for absent, bare, present,
    zero, and too small a cache.

#### 9. `internal/workspace/testgithub/testgithub.go` (Modify)

*   **Type / Scope**: Test fake.
*   **Proposed Changes**: everything as recorded fixtures can drive it:
    *   `Pull.Stack *ghclient.Stack`, sent as `stack`;
    *   `SetStack(owner, name string, s ghclient.StackResource)`, callable again to change a stack
        between two calls;
    *   `SetBranchTip(owner, name, branch, sha string)`;
    *   `SetCompare(owner, name, base, head string, c Compare)` with `Compare {Status string; AheadBy,
        BehindBy int; MergeBase string; Files []File; FailTimes int}`, served at `base...head` by
        commit or by branch name, paging files as E8 recorded; `FailTimes` makes it fail that many
        times first;
    *   `File.Patch`;
    *   `SetRateLimited(retryAfter time.Duration)`;
    *   `LoadFixture(owner, name, dir string)`: loads a recorded fixture directory;
    *   every request recorded with its method and path, for the read-only walk.

    A Compare not set still answers 404, as today.

#### 10. `docs/adr/0035-stack-snapshot-checked-by-the-service.md`, `0036-layer-labels-composed-from-github-patches.md` (Create); `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADRs, Proposed, landing with `stackmap`'s planner and composer.
*   **Proposed Changes**: ADR-0035: the snapshot held by the browser and cached by the service; the
    comparison point from `base.ref` and the layer base commit (sandbox §8); the planner's rules; the
    service's check with a 15-second copy; the optional `stacks` block. ADR-0036: labels composed from
    the snapshot's Compares, exact by chaining checked from commit hashes, "unknown" in the cases set
    out, never guessed; quotes and narrows `review-workspace.md`'s "The service computes no diff."
    Index rows added.

#### 11. `docs/architecture.md` (Modify)

*   **Proposed Changes**: the package table gains `stackmap`, in the table's short-name style.

### S2. `pull_view`, the snapshot, the stack strip and the guard

#### 1. `internal/workspace/catalog/pulls.go`, `catalog_test.go` (Modify)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `View(ctx, gh, repo, number, webBase string, stacks bool) (apitypes.PullView,
    *ghclient.Stack, error)`. When `stacks` is true and GitHub sent a stack, the merge base comes from
    `Compare(pr.Base.Ref, pr.Head.SHA)` instead of `Compare(pr.Base.SHA, pr.Head.SHA)`, and the stack
    is returned. Otherwise the calls are today's and the stack is nil. Callers: `viewPull` and the
    assistant handler. `ghclient.Compare` escapes the branch name as it does today: GitHub resolved
    `stacks/trunk` both escaped (`stacks%2Ftrunk`) and not, in the sandbox on 2026-11-29. Tests: an
    unstacked pull request makes today's two calls; a stacked one whose `base.sha` lags gets the merge
    base of its base branch's tip; a base branch whose name contains `/`.

#### 2. `internal/workspace/stacks/` (Create: `stacks.go`, `guard.go`, `calls.go`, tests)

*   **Type / Scope**: Go service package.
*   **Proposed Changes**:
    *   `calls.go`: `Calls`, a bound of eight concurrent GitHub calls, created once in `serve.go`.
    *   `stacks.go`: `NewService(cache *source.Cache, calls *Calls, maxLayers int, fileBytes int64)
        *Service`. `GitHub` is the interface of `GetStack`, `GetBranchTip` and `CompareFiles`.
        `(*Service).Load(ctx, gh GitHub, repo ghclient.Repo, number int) (stackmap.Snapshot, error)`:
        reads the stack and refuses more than `maxLayers` layers (`ErrTooLong`); reads the trunk's tip;
        builds a `stackmap.Planner`; loops `Next`, fetching each Compare through `Calls` (first looking
        it up in the cache by repository and commit pair, `NewKey(owner, repo, base+"..."+head,
        "compare")`, else fetching, retrying once on failure, and storing it with `Add`) and `Give`;
        takes the snapshot; stores it under `NewKey(owner, repo, identity, "snapshot")` unless a layer
        was unreadable. It logs `stack_loaded`. Cached values wrap the results in types with a `Size()`
        method (the patch bytes plus a fixed amount per file).
    *   `guard.go`: `(*Service).Check(ctx, gh, repo, number int, identity string) (stackmap.Snapshot,
        error)`. Reads the stack, or uses the copy for that repository and stack read in the last 15
        seconds (a map with a mutex; entries older than 15 seconds dropped on access), and computes the
        identity. On a mismatch it returns `*Changed {Layers []stackmap.StackLayer}` and logs
        `stack_changed`. On a match it returns the cached snapshot, or calls `Load` with that stack
        read.
    *   Tests with the fake and every recorded fixture: the snapshot's layers; a 15-second copy reused
        and then re-read; a mismatch returns the current layers; an evicted snapshot rebuilt without
        re-fetching cached Compares; a Compare failing once then succeeding; failing twice making the
        layer unreadable and the snapshot uncached; a rate limit surfacing as `RateLimitError`.

#### 3. `internal/workspace/api/apitypes/types.go` (Modify)

*   **Type / Scope**: API types, JSON in the existing camelCase style; every new optional field
    `omitempty`, so existing recorded examples are unchanged.
*   **Proposed Changes**:
    *   `PullView.Stack *StackRef \`json:"stack,omitempty"\``, `StackRef {Number int
        \`json:"number"\`; Position int \`json:"position"\`; Size int \`json:"size"\`; Trunk string
        \`json:"trunk"\`}`; `PullView.StackUnavailable *StackUnavailable
        \`json:"stackUnavailable,omitempty"\``, `StackUnavailable {Reason string \`json:"reason"\`}`.
    *   `StackView {Number int; Trunk, TrunkMergeBase, Tip, Identity string; Layers []StackLayer}`
        (`trunkMergeBase`, `tip` omitted when there is no open layer); `StackLayer {Number int; Title,
        State string; Draft, Merged, LeftBehind, NeedsRebase, UpToDate, Readable bool; HeadSHA,
        LayerBaseSHA string; ChangedFiles int}` (`headSha`, `layerBaseSha`, `leftBehind`,
        `needsRebase`, `upToDate`, `changedFiles`).
    *   `StackChanged {Number int; Layers []StackLayerState}`, `StackLayerState {Number int; State,
        BaseRef, HeadSHA string}`; error codes `stack_changed`, `stack_too_long`,
        `github_rate_limited`.

**The HTTP contract for the stack routes and stack questions:**

| Case | Status | `error.code` | Added beside `error` |
| --- | --- | --- | --- |
| Stack support off, or no such stack | 404 | `not_found` | — |
| `X-Workspace-Stack` (or a question's `stack` field) missing or malformed, or its stack number not the path's; `?layer=` missing or not an open layer of the stack | 400 | `bad_request` | — |
| The stack has more layers than `maxLayers` | 422 | `stack_too_long` | — |
| The identity does not match GitHub's stack | 409 | `stack_changed` | `"stack": StackChanged` |
| GitHub's rate limit | 503 | `github_rate_limited` | `"retryAfterSeconds": n` |
| GitHub failed or timed out | 502 / 504 | today's codes | — |
| `stack_check`, identity matches | 200 | — | body `{"current": true}` |

A question's 409 and 503 are sent as these JSON responses before the event stream starts, as the
question route already sends its other refusals.

#### 4. `internal/workspace/api/router.go`, `pulls.go`, `stacks.go` (Modify / Create)

*   **Type / Scope**: HTTP handlers.
*   **Proposed Changes**:
    *   `router.go`: `Deps.Stacks *stacks.Service` (nil when off) and `Deps.StacksOff string` (the
        reason, when off for one readers should see); routes `stack_view` (`GET .../stacks/{n}`) and
        `stack_check` (`GET .../stacks/{n}/check`); a `guarded` wrapper that parses the header, runs
        `Check`, and writes the contract above. `stack_check` goes through `guarded`; `stack_view`
        does not.
    *   `pulls.go`: `viewPull` calls `catalog.View` with `stacks` set when `Deps.Stacks` is not nil.
        With a stack returned: if its size is above `maxLayers`, it sets `StackUnavailable` ("this stack
        has more layers than the workspace shows"); otherwise `Stack`. With no `Deps.Stacks` and a
        non-empty `Deps.StacksOff`, and GitHub sent a stack, it sets `StackUnavailable` with that
        reason. It adds `stack`, `layer` and the login hash to the log fields whenever GitHub sent a
        stack, on or off; for the off case that needs the stack, so `catalog.View` is called with
        `stacks` set to read it but the merge base stays today's.
    *   `stacks.go`: the two handlers.

#### 5. `internal/workspace/obs/log.go`, `log_test.go`; `cmd/workspace/serve.go`, `main_test.go` (Modify)

*   **Type / Scope**: Logging and wiring.
*   **Proposed Changes**: `Fields.SetStack(number, layer int)` and `Fields.SetReader(hash string)` (a
    SHA-256 of the login, cut to 16 hex characters); the `stack_loaded` and `stack_changed` lines;
    `stack` and `layer` on `archive_fetched`; a new `index_loaded` line with the same fields, logged by
    the navigation service. `serve.go` builds `stacks.Service` when `wsconfig.StacksEnabled` is true
    and logs `stacks_enabled` or `stacks_disabled` with the reason. Test: the shipped example
    configuration starts with stacks off.

#### 6. `internal/workspace/api/api_test.go`, `stacks_test.go`, `testdata/examples/` (Modify / Create)

*   **Type / Scope**: Handler tests and recorded examples.
*   **Proposed Changes**:
    *   `stacks_test.go` (Create): for every fixture, the stack view, and each layer's page file list
        and `layerBaseSha` against GitHub's recorded `/pulls/N/files` and merge base (Goal 2); every row
        of the HTTP contract; a remembered stack copy is not served before the access check; a merged
        layer's `pull_view` carries the stack.
    *   `api_test.go`: new rows in `TestNoRouteShowsARepositoryToAUserWithoutAccess` and
        `TestTheRouteTableMarksWhatNeedsASession`; no existing assertion changes. `TestEveryRouteIsReadOnly`
        (Create): with stack support on, every route is called and the fake recorded only GETs.
    *   Examples (Create): `stack_view.json`, `stack_changed.json`, `pull_view_stacked.json`;
        `pull_view.json` is unchanged.

#### 7. `web/src/api/types.ts`, `client.ts`, `examples.test.ts` (Modify)

*   **Type / Scope**: Web API layer.
*   **Proposed Changes**: the new types; a client that sends `X-Workspace-Stack` on guarded calls and
    returns typed results for `409 stack_changed` (with the current layers) and `503
    github_rate_limited` (with the seconds); the new examples in the two-way check.

#### 8. `web/src/nav/stack.ts`, `stack.test.ts` (Create)

*   **Type / Scope**: Web state.
*   **Proposed Changes**: the tab's snapshots in `sessionStorage`, keyed by owner, repository and stack
    number; take, reuse, replace; the 60-second check while the tab is visible, paused when hidden;
    which layers moved, from a 409's current layers; "a commit of this snapshot was not found" read as
    "stack changed".

#### 9. `web/src/components/StackStrip.tsx`, `StackStrip.test.tsx` (Create); `web/src/views/PullView.tsx`, `CodeView.tsx` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the strip; the stack-changed notice with a reload button; the rate-limit
    notice; the "no stack view because..." line. `PullView` draws from `pull_view` at once, then
    compares the snapshot's head and layer base commit for this layer with `pull_view`'s and shows the
    notice and reloads on a difference; a merged or closed layer shows the strip and no labels.
    `CodeView` does the same check for its head, finding its stack through the `pull` parameter it
    already carries and the tab's snapshots.

#### 10. `web/e2e/journeys.spec.ts`, `web/e2e/fake-api.ts` (Modify)

*   **Type / Scope**: Browser tests.
*   **Proposed Changes**: CUJ 1 (open a middle layer, move to the next from the strip), CUJ 4 (the
    notice after a 409; reload keeps the page), CUJ 8 (a merged layer's page), CUJ 10 (no strip), and
    the strip at 390 points wide without horizontal page scrolling.

#### 11. `docs/workspace.md`, `examples/workspace.config.yaml` (Modify)

*   **Proposed Changes**: the `stacks` block; what it costs (the formula) and in memory; the start-up
    check and the headroom recommendation; the rollback note; the example has the block commented out
    with that explanation.

#### 12. Experiments E6 and E7

*   **Proposed Changes**: E6: in a deployed workspace, open sandbox #26, amend #25 again, and ask for
    the archive of a replaced commit (a59f31a, 018f960); record whether it is served, and confirm the
    page shows "stack changed" if not. E7: the author creates a token with exactly the four
    permissions; `GET /stacks/{n}` and the `stack` field must be readable. Both recorded in the
    sandbox results.

### S3. Layer labels

#### 1. `internal/workspace/stacks/labels.go`, `labels_test.go` (Create)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `(*Service).Labels(ctx, gh, repo, snapshot) (*stackmap.Labels, error)`:
    looks up the labels under `NewKey(owner, repo, identity, "labels")`; otherwise gathers the
    snapshot's `Compares` from the cache (fetching any evicted ones through `Calls`), runs
    `stackmap.Compose` outside `Calls`, and stores the result with `Add`. At most one composition runs
    per identity: later callers wait for it. Logs `labels_composed`. Tests: every fixture's labels
    equal its expected output; two concurrent callers compose once.

#### 2. `internal/workspace/api/stacks.go`, `api_test.go`, `stacks_test.go`, `apitypes/types.go`, `testdata/examples/labels.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_labels` (`GET .../stacks/{n}/labels?layer=N`) with its
    route-table row and handler tests. `LayerLabels {Default LabelValue \`json:"default"\`; Files
    []FileLabels \`json:"files"\`}`, `FileLabels {Path string; Default LabelValue; Runs []LabelRun}`,
    `LabelRun {StartLine, EndLine int; Label LabelValue}`, `LabelValue {Kind string; Number int
    \`json:"number,omitempty"\`; Reason string \`json:"reason,omitempty"\`; Layers []int
    \`json:"layers,omitempty"\`}`. `Kind` is `"layer"`, `"already_merged"`, `"trunk"` or
    `"unknown"`; `Reason` is `"out_of_date"`, `"no_patch"`, `"too_many_files"`, `"malformed_patch"`,
    `"unreadable"` or `"closed_unmerged"`.

#### 3. `web/src/api/types.ts`, `client.ts`, `examples.test.ts` (Modify)

*   **Proposed Changes**: the label types and route.

#### 4. `web/src/components/DiffView.tsx`, `DiffView.test.tsx`, `CodePane.tsx` (Modify); `CodePane.test.tsx` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a label gutter on the head side, showing a line's run label, else its file's
    default, else the layer's default:

    | Label | Gutter text | Treatment |
    | --- | --- | --- |
    | The current layer | `#N` | plain |
    | Another layer | `#N` | highlighted |
    | Already merged | `merged #N` | muted; a file whose lines are all already merged collapses under the "needs a rebase" notice |
    | Trunk | `trunk` | muted |
    | Unknown | `?` | the reason as a sentence on hover and on focus, built from its code and layers ("#26 is out of date with #25") |
    | Labels not yet arrived | `…` | "labels loading" on hover |

    No gutter cell is empty once labels arrive.

#### 5. `cmd/workspace/serve.go`, `internal/workspace/obs/log.go` (Modify)

*   **Proposed Changes**: `labels_composed`; `cache_evicted` from the cache's `OnEvict`, with the
    entry's kind (the last part of its key) and size.

#### 6. `tools/stacklabelcheck/main.go`, `main_test.go` (Create), and experiment E4

*   **Type / Scope**: Go command and measurement.
*   **Proposed Changes**: given a recorded fixture directory and a local clone, it runs
    `stackmap.NewPlanner` and `stackmap.Compose` on the recorded responses (the same code the service
    runs), and compares every labelled line with `git blame <trunk merge base>..<layer head> --
    <file>`. Each blamed commit maps to the layer whose own Compare range (from its comparison point
    to its head) contains it; boundary (`^`) lines map to trunk. Lines in files an out-of-date layer
    inherited from an older version of the layer below pass only as "unknown", as Goal 3 says. It
    prints right, wrong and unknown counts per stack and state. E4 runs it on every fixture and on a
    50-layer stack generated in the sandbox by `docs/designs/trials/make-stack.sh` (Create;
    overlapping edits to shared files in most layers). Pass mark: Goal 3's. Results recorded in the
    sandbox results; S4 starts only after E4 passes.

#### 7. Goal 7 hand check

*   **Proposed Changes**: on the generated 50-layer stack, record `stack_loaded`'s call count and the
    `archive_fetched` and `index_loaded` lines for one page open and one reference lookup; pass at 52
    calls for an up-to-date stack and at most three archives and two indexes per view.

### S4. References across the stack

#### 1. Experiment E5, first

*   **Proposed Changes**: a sandbox stack whose second layer bumps `package.json`'s version and whose
    third layer uses a function from the first; record whether the exact symbol lookup at the tip
    finds the use. Item 2's version-free map is built only if it does not.

#### 2. `internal/workspace/navigation/load.go`, `query.go`, `navigation_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `GlobalSymbolsAt(ix *Index, path string, line, character int) []string`
    (local symbols excluded); `UsesOf(ix *Index, commit *source.Commit, symbols []string, word string)
    []Location`: uses by exact symbol, each kept only if the text at the use equals `word`, at most
    `MaxReferences`. If E5 requires it, `Build` also fills a map from each global symbol without its
    version to the symbols that share it, and `UsesOf` falls back to it. Tests: a symbol found across
    two indexes; a local symbol never joined; a use whose text differs dropped; and, if built, a
    version bump found through the map.

#### 3. `internal/workspace/api/stacks.go`, `nav.go`, `api_test.go`, `stacks_test.go`, `apitypes/types.go`, `testdata/examples/stack_references.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_references` with its route-table row and handler tests.
    `apitypes.Location` gains `SHA string \`json:"sha,omitempty"\`` and `Layer *LabelValue
    \`json:"layer,omitempty"\``, so `references.json` is unchanged. The response is
    `apitypes.StackReferences {AtLayer apitypes.References \`json:"atLayer"\`; Above []LayerGroup
    \`json:"above"\`; AboveFrom string \`json:"aboveFrom"\`; OutOfDateAbove []int
    \`json:"outOfDateAbove,omitempty"\`}`, `LayerGroup {Number int \`json:"number"\`; References
    []apitypes.Location \`json:"references"\`}`, with `AboveFrom` one of `"index"`,
    `"index_without_version"`, `"text_search"`, `"no_index_yet"`, `"local_symbol"`. Group 2 keeps a use
    whose tip label (from `Labels.AtTip`) is a layer above N, or unknown. The tip's archive and index
    load through the existing source store and navigation service.

#### 4. `web/src/api/types.ts`, `client.ts`, `examples.test.ts`; `web/src/nav/navigation.ts`, `navigation.test.ts`; `components/References.tsx` (Modify); `References.test.tsx` (Create); `views/CodeView.tsx` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a result opens at its own commit when it has one; references in two groups
    with counts per layer, the source of group 2, and the out-of-date note; the code view names its
    commit ("stack tip, head of #107") and shows the line's label.

#### 5. `docs/adr/0037-navigation-answers-from-another-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Proposed Changes**: references from the tip's index on a layer's page, checked against the tip's
    text; local symbols excluded; the text fallback; the trust table's new rows; quotes and narrows
    `review-workspace.md`'s "for the commit on screen" to "for the commit the result is located in".

#### 6. Experiment E10, after S4

*   **Proposed Changes**: on a ~50 MB repository, record heap use against the charged sizes with a
    view's three archives and two indexes loaded. If heap use exceeds 1.5 times the charged size,
    plan the reuse of identical file text between neighbouring commits.

### S5. The assistant across the stack

#### 1. `internal/workspace/gateway/gateway.go`, `gateway_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Segment.SHA`; `Call.File func(sha, path string) (text string, ok bool)`,
    which the handler builds over the commits the question holds and which never fetches; `Excerpt.SHA`;
    scanning and excerpt events use the segment's commit, defaulting to the question's; withheld items
    keyed by commit and path. A segment or selection that names a path for which `File` returns false
    is withheld with the reason "the whole file is not available to scan for secrets" and logged as
    `excerpt_withheld_no_text`; a segment with no path is unaffected. Tests: an excerpt from another
    commit is scanned against that commit's file; a credential present only there is withheld; a
    segment naming a file held only as a mark is withheld; a segment with no path and a segment
    without `SHA` behave as today.

#### 2. `internal/workspace/assistant/assistant.go`, `tools.go`, `assistant_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Subject.Stack *StackSubject {Snapshot stackmap.Snapshot; Labels
    *stackmap.Labels; Tip func(ctx context.Context) (*source.Commit, *navigation.Index, error)}`.
    `where()` says which layer the reader is on and that excerpts name their commit; the embedded
    system prompt is unchanged. When `Stack` is set: the four reading tools gain `layer` (`{"type":
    "string", "enum": ["this", "tip"]}`, default `"this"`); `stack_outline` and `layer_of` are added.
    When it is not, the six tools and their schemas are exactly today's, so
    `TestThereAreSixToolsAndEachSaysWhatItTakes` is unchanged, and a new test covers the stack set.

#### 3. `internal/workspace/api/assistant.go`, `assistant_test.go`, `apitypes/types.go`, `testdata/examples/` (Modify)

*   **Type / Scope**: HTTP handler.
*   **Proposed Changes**: `Ask.Stack *AskStack \`json:"stack,omitempty"\``, `AskStack {Number int;
    Identity string}`. A question with it passes the guard (409 and 503 as in the HTTP contract); its
    layer's title and files come from the snapshot and its Compare; its description from
    `GetPullRequest`, accepted only if the head is the snapshot's, else `409 stack_changed`. `File` is
    built over the layer's commit and, once loaded, the tip's. `apitypes.Excerpt` carries the segment's
    commit. The `question` log line gains `stack`, `layer` and the login hash.

#### 4. `web/src/api/stream.ts`, `types.ts`, `examples.test.ts`; `web/src/App.tsx`, `nav/conversation.ts`, `nav/excerpts.ts`, `components/AssistantPanel.tsx` (Modify); `AssistantPanel.test.tsx`, `conversation.test.ts` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: `stream.ts` sends the `stack` field and reads the 409 and 503 before the
    stream; the conversation store moves up to `App.tsx`, keyed by stack (or by pull request outside a
    stack), so it survives layer moves and snapshot reloads in the tab and is still lost on a page
    reload, as `conversation.ts` says today; each excerpt shows its layer and commit and opens there;
    the panel says questions are paused after a 409.

#### 5. `docs/adr/0038-excerpts-carry-their-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Proposed Changes**: per-excerpt commits; the whole file scanned at that commit, or the segment
    withheld; quotes `review-workspace.md`'s "act on the commit the question is about" and ADR-0031's
    "the whole file is scanned behind any lines quoted from it", and narrows the first.

### Verification Plan

| Goal | Check | Created in |
| --- | --- | --- |
| 1. See the stack | Stack view for every fixture state; strip rendering, including merged and "needs a rebase" | S2 `stacks_test.go` (api and service), `StackStrip.test.tsx`, browser journeys |
| 2. Each layer's diff | Page file list and `layerBaseSha` against GitHub's recorded diff for every fixture layer, including a lagging `base.sha` | S2 `catalog_test.go`, api `stacks_test.go` |
| 3. Line labels | `stackmap` table and fixture tests; E4 with `tools/stacklabelcheck` against `git blame` | S1 `compose_test.go`, `planner_test.go`; S3 E4 |
| 4. References across | A function added in layer 1, called only in layer 3, found from layer 1, labelled #3, opening at the tip; a local symbol not joined | S4 api `stacks_test.go`, `navigation_test.go` |
| 5. Assistant across | A scripted model reaches a tip excerpt; it is scanned against the tip's file; a tip-only credential is withheld; a segment naming a file with no text is withheld | S5 `gateway_test.go`, `assistant_test.go` |
| 6. (Deferred) | — | — |
| 7. 50 layers within limits | 52 calls for an up-to-date 50-layer stack; at most three archives and two indexes per view | S3 Goal 7 hand check |
| 8. Existing behaviour | Every existing test case passes with no change to its assertions; the shipped example configuration starts with stacks off; an unstacked pull request makes today's calls; `pull_view.json` and `references.json` unchanged | Every stage; S2 `main_test.go`, `catalog_test.go` |
| 9. Measure | `pull_view` and `question` log lines carry `stack`, `layer` and the login hash, with stacks on and off | S2 `log_test.go`, S5 `assistant_test.go` |

*   **Build**: `make web build` (the web assets first, because the binary embeds them).
*   **Gate for every stage**: `make check web-test`.
*   **Browser tests**: `make web-e2e`, from S2.
*   **Hand checks**: E8 (S1, first), E6 and E7 (S2), E4 and Goal 7 (S3), E5 (S4, first), E10 (after
    S4), each recorded in the sandbox results file.

--------------------------------------------------------------------------------

*Drafted with EGM*
