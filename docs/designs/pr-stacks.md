<!-- SPDX-License-Identifier: MIT -->
# Stacked pull requests in the review workspace

*   **Author:** adamtait
*   **Status:** Proposed (second revision, after the review in
    [`reviews/pr-stacks/`](reviews/pr-stacks/consolidated_review_report.md))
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

This is the second half of the work. The first half fixed the CLI's GitHub Action, which on a
stacked pull request also reviewed every pull request below it. That fix is pull request #43. This
design is stacked on #43 and its implementation starts after #43 merges.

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
| Comparison point | The commit a layer is compared against to find its own change: the head of the open layer below it, or, for the bottom open layer, the trunk's tip. |
| Layer base commit | merge-base(comparison point, layer head). This is where GitHub's own diff for the pull request starts (sandbox §8). |
| Own change | The diff from a layer's base commit to its head: the files and lines GitHub shows on that pull request. |
| Up to date | A layer is up to date when it contains the head of the open layer below it, so that its layer base commit is that head. A layer that is not is *out of date*: the author changed or rewrote a layer below and has not restacked this one. The bottom open layer is always up to date, whatever the trunk has done since. |
| Left behind | A merged layer whose changes did not reach the trunk the layer above was rebased onto, as after a rebase that failed on a conflict (sandbox §6). The open layer above it reads "needs a rebase". |
| Tip | The head of the top open layer. It contains every open layer's changes only when every layer is up to date. |
| Trunk merge base | The bottom open layer's base commit. When every layer is up to date, it is also merge-base(trunk, tip). |
| Combined diff | The diff from the trunk merge base to the tip: the whole stack as one change. |
| Snapshot | The stack at one moment: the trunk, the trunk merge base, the tip, and each layer's number, state, head, layer base commit, and whether it is up to date or left behind. |
| Identity | A short fingerprint of the stack's layers and their heads, used to tell whether GitHub's stack still matches a snapshot. |
| Review page | One layer's page, read within a snapshot. |
| Layer label | Which layer last changed a line: "#N", "already merged (#N)", "trunk", or "unknown" with the reason. |

The review lenses named in Alternatives Considered are the independent reviewers of the concept
brief's two rounds and of this design's review (design, codebase, zoom-out, comprehension,
implementation readiness, structural, catalyst). Experiments E4 to E10 are the measurements under
Open Questions.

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
*   Reading the whole stack as one change means GitHub's combined view, which loses the layers.

The team the workspace serves writes most changes with coding agents, and agents produce long
stacks: one pull request per task, each on the last. The author has seen stacks of 50 layers; the
design is sized for that.

## Goals

Each goal names a check. The Verification Plan maps each check to a test or a hand check.

1.  **See the stack from any of its pull requests.** Opening any layer of a stack shows every layer,
    bottom to top, with its title, state (open, draft, merged), and whether it is up to date or
    needs a rebase. Merged layers appear as "already merged". Moving to another layer keeps the
    reader in the workspace. *Checked by:* a handler test with a fake GitHub for each fixture state
    (all merged; open and up to date; out of date; amended below; left behind; merged with a merge
    commit).
2.  **Read each layer's own diff in the workspace.** A layer's page shows the same files and lines
    GitHub's diff for that pull request shows. *Checked by:* for each fixture layer, the layer base
    commit the snapshot computes equals the merge base the fake's GitHub diff uses, including for
    out-of-date and amended layers.
3.  **Label every changed line with the layer that last changed it.** Every line of every layer's
    own change, and of the combined diff, carries a layer label, available when the page opens, not
    only for files the reader has opened. A label is never a wrong layer: when the data does not
    settle it, the label is "unknown" with the reason. *Checked by:* experiment E4: labels compared
    line by line with `git blame` on a local clone. Pass: no wrong labels; unknown lines at most 2%
    of all labelled lines per stack on stacks where every layer is up to date; in the out-of-date,
    amended, left-behind and merge-commit states, every line is either right or "unknown".
4.  **Find uses across the stack.** Find-references on a layer's page also lists uses that higher
    layers add or change, grouped by the layer that added them, each opening at the tip. *Checked
    by:* a test in which a function added in layer 1 is called only in layer 3, and find-references
    on layer 1 lists the call, labelled #3, opening at the tip.
5.  **Ask the assistant about the stack.** On a layer's page, the assistant answers from that
    layer's commit and can also read the tip. Every excerpt it is given names its commit and layer,
    and is scanned for secrets against the whole file at that commit; an excerpt whose file cannot
    be read for the scan is withheld. *Checked by:* tests with a scripted model: a question reaches
    an answer through a tip excerpt; the excerpt is scanned against the tip's file, not the layer's;
    a planted credential in a tip-only file is caught; an excerpt whose file cannot be read is
    withheld.
6.  **Read the whole stack as one change.** A combined view shows the diff from the trunk merge
    base to the tip, with layer labels. *Checked by:* a test that its file list equals `git diff
    --no-renames --name-status` of the same commits, recorded from a local clone. Never GitHub's
    combined compare, which silently dropped about 100 of 232 patches on a 9-layer stack (sandbox
    §5).
7.  **Hold a 50-layer stack within today's limits.** Opening a stack costs one stack read plus one
    Compare per open layer, one more per out-of-date layer, and one to three for a merged layer
    directly below the bottom open layer; labels cost no further calls. A view never holds more than three repository archives and two navigation indexes,
    whatever the number of layers. *Checked by:* GitHub calls and the peak number of archives and
    indexes held per view, logged on a generated 50-layer stack.
8.  **Leave existing deployments and pull requests as they are.** A configuration without the new
    stack setting starts as before and shows pages as before. A pull request outside a stack looks
    and behaves as it does today. *Checked by:* every existing workspace test case passes with no
    change to its assertions (new cases are added beside them), and a test that the shipped example
    configuration, which has the stack block commented out, starts with stacks off.
9.  **Measure whether it helps.** The success measures are that reviewers answer cross-stack
    questions in the workspace, and that review time per stack falls. *Checked by:* log fields that
    tie each page view and question to its stack and layer. The baseline is the same fields logged
    from S2 onward for stacked pull requests opened while stack support is off, which shows them as
    single pull requests. This goal has no pass mark.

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
*   Stacks that are not GitHub-native: branches based on each other without `gh stack`, and GitHub
    Enterprise Server, which has no stacks today.
*   Stacks that fork into trees. GitHub's stacks are chains.

## Open Questions

The design's decisions are made (see "Decisions this plan rests on"). What remains is what only
measurement can settle. Each has an owning stage and a fallback, so a bad result changes a stage,
not the design. Procedures are under the Verification Plan.

*   **E4 (S3): are composed labels right?** Pass mark under Goal 3. A wrong label is a defect in the
    composer, with no fallback: S4 to S6 wait until E4 passes. If unknown lines exceed 2% on
    up-to-date stacks, the fallback is whole-file reads with the comparison done in the browser
    (Future Improvements).
*   **E5 (S4): does a layer head's symbol match in the tip's index?** Fallback: match ignoring the
    package version, then text search at the tip, labelled.
*   **E6 (S2): does GitHub serve the archive of a commit a restack replaced?** Fallback: "this stack
    changed", with the reload.
*   **E7 (S2): does a token with exactly the workspace's four permissions read stacks?** GitHub's
    response headers say `pull_requests=read` suffices. Fallback: the sign-in page asks for one more
    permission.
*   **E8 (S1): how does GitHub's compare paginate its files, and where does it stop?** The design
    assumes at most 300 files per compare. Fallback below.
*   **E10 (after S6): is memory a problem?** Fallback: reuse identical file text between neighbouring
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
    layers that moved. It keeps showing what it has. Labels, references across the stack and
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
    `e1.ts` read "unknown: #26 is out of date with #25", here and at every layer above, and in the
    combined view. #26's own `e2.ts` lines read "#26".

### CUJ 7: A layer merged with a merge commit

*   **Given**: #28 was merged with a merge commit and GitHub rebased #29 (sandbox §9).
*   **When**: the reader opens #29.
*   **Then**: the strip shows #28 as merged and #29 as up to date. #28's lines are part of the trunk
    and nothing reads "needs a rebase".

### CUJ 8: A stack the workspace cannot hold

*   **Given**: a stack longer than `stacks.maxLayers`, or a deployment whose cache is too small for
    stack pages.
*   **When**: the reader opens one of its layers.
*   **Then**: the page is today's page, with one line saying why there is no stack view.

### CUJ 9: A pull request outside any stack

*   **Given**: an ordinary pull request.
*   **When**: the reader opens it.
*   **Then**: the page is today's page. No stack strip, no labels, and no GitHub calls beyond today's.

## Technical Plan (Architecture)

### Decisions this plan rests on

| # | Question | Choice | Decided by |
| --- | --- | --- | --- |
| 1 | What a reader reviews | One page per layer, at today's pull request address, read within a snapshot of the stack. | Author |
| 2 | Where a layer's own diff starts | At merge-base(comparison point, layer head), taken from the layer's Compare. That is where GitHub's own diff starts (sandbox §8), so a layer reads as it does on GitHub, out-of-date layers included, and an out-of-date layer is marked. | Author (Goal 2) |
| 3 | What happens when the stack changes during a review | The service checks every stack-wide request against GitHub's current stack, read at most once per 15 seconds per stack, and answers "stack changed" on a mismatch. Labels, references across the stack and questions pause until the reader reloads. | Author |
| 4 | Where layer labels are computed | In the service, from each layer's Compare as GitHub sends it, composed in order, once per snapshot, shared by every reader of the stack. | Author |
| 5 | Which commit navigation uses | Go-to-definition at the layer's head. Find-references at the layer's head, plus uses that higher layers add, found in the tip's index by symbol and checked against the tip's text. | Author |
| 6 | Which commit the assistant uses | The layer's head, with tools that can also read the tip. Every excerpt carries its own commit and is scanned against the whole file at that commit, or withheld. | Author |
| 7 | How the feature is turned on | An optional `stacks` block in the configuration. Absent means off. | Default the author asked to be set |
| 8 | How the decisions are recorded | New ADRs from 0035, each landing with the code that first implements it. ADRs 0029 to 0034 and `review-workspace.md` are on trial in the workspace's feedback weeks and are not edited; each new ADR quotes the clause it narrows. The stack work does not wait for those weeks: it changes no trial record, it is off unless configured, and each stage can be reverted alone. | Author |

### What is new, in one picture

```text
 browser tab                             workspace service                           GitHub
 ───────────                             ─────────────────                           ──────

 open #104 ─── GET pulls/104 ──────────▶ pull_view (today's) ── GET /pulls/104 ────▶ carries "stack"
           ◀── view, diff files,                                ── Compare, files ──▶
               stack {number, position}
 draws the diff at once, as today

 ───────────── GET stacks/13?current=104 ▶ stack_view ───────── GET /stacks/13 ─────▶
                                           one Compare with files per open layer ──▶ (cached by
                                           (+1 per out-of-date or left-behind layer)    commit pair)
           ◀── snapshot + identity         snapshot kept in the cache by identity
 checks the page's head and layer base
 commit against the snapshot's

 labels ────── GET stacks/13/labels ─────▶ stack guard ─────────── GET /stacks/13 ─────▶ (≤ 1 per 15 s)
               X-Workspace-Stack: 13:<id>  same identity? else 409 with the current layers
                                           composer: the snapshot's Compares, in order
           ◀── runs of lines, by layer     (no further GitHub calls)

 references ── GET stacks/13/references ─▶ guard; symbol at the click in #104's index;
           ◀── uses at #104; uses above,   its uses in the tip's index, checked against the
               by layer, at the tip        tip's text; labels

 question ──── POST commits/<head>/questions { stack: {number, identity}, ... }
                                         ▶ guard; tools read #104's head or the tip; the
           ◀── stream; each excerpt names  gateway scans each excerpt against the whole file
               its commit                  at its own commit, or withholds it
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
    A stack with more layers than `maxLayers` gets today's page and one line saying why (CUJ 8).
*   **At start-up**, with the block present, the service checks that `limits.cacheBytes` holds three
    archives at `limits.archiveBytes` plus two indexes at `limits.indexBytes` (one view's worst
    case). If it does not, stack support stays off, the start-up log says why, and every stacked page
    carries that reason. The service still starts: the shipped example configuration must keep
    working. Snapshots, Compares and labels share the same cache, so the operating guide recommends
    headroom above the minimum.
*   **The example configuration** ships the block commented out, with the explanation, because its
    `cacheBytes` meets the minimum exactly.
*   **Rollback**: an older version rejects the unknown `stacks` key, so the rollback note says to
    remove the block first.

### Finding the stack

GitHub's pull request resource carries a `stack` object when the pull request belongs to a stack:
the stack's number, its size, this pull request's position, and the trunk (sandbox §1). The
workspace already reads that resource on every open, and pull request #43 added it to
`ghclient.PullRequest`.

*   `pull_view` adds `stack: {number, position, size, trunk}` when GitHub sent one and stack support
    is on, and `stackUnavailable: {reason}` when stack support is off for a reason the reader should
    see (cache too small; stack longer than `maxLayers`). An unstacked pull request costs no extra
    call (CUJ 9).
*   The page asks for the snapshot when `stack` is present and the tab holds no snapshot for that
    stack whose identity is still current.

### The snapshot

`GET /api/v1/repos/{owner}/{repo}/stacks/{n}?current=N` (`stack_view`) builds it.

1.  **Read the stack.** `GET /repos/{o}/{r}/stacks/{n}` lists every layer bottom to top with number,
    title, state, draft flag, merge time and head (API notes). If it has more than `maxLayers`
    layers, the route answers that, and the page keeps today's view.
2.  **Compare each open layer.** For each open layer from the bottom, one Compare from its comparison
    point to its head, with files and patches: the head of the open layer below, or, for the bottom
    open layer, the trunk. GitHub's compare is three-dot, so the response gives the layer base commit
    (`merge_base_commit`) and the layer's own change (its files), the same as GitHub's diff for that
    pull request (sandbox §8). Its status says whether the layer is up to date.
3.  **Handle the cases in the table below**, which cost one or two more Compares in two of them.

| Case | How it is recognised | Comparison point | Extra Compares | What the snapshot records |
| --- | --- | --- | --- | --- |
| Bottom open layer | no open layer below | the trunk (its tip at the time of the call) | none | up to date; its base commit is the trunk merge base |
| Up to date | the Compare's status is `ahead` or `identical`, and its merge base is the comparison point | head of the open layer below | none | up to date |
| Out of date (the layer below moved or was rewritten) | status `diverged` | head of the open layer below | Compare(layer base commit...head of the layer below), files only: the files that changed below since this layer was built | out of date, with that file list ("moved below") |
| Merged layer directly below the bottom open layer, in the trunk | the merged head is an ancestor of the trunk's tip (Compare(merged head...trunk) is `ahead` or `identical`) | — | that one Compare | merged |
| Merged layer directly below the bottom open layer, left behind | the merged head is an ancestor of the bottom open layer's head and not of the trunk's tip (sandbox §6, §9) | — | Compare(merged head...trunk), and Compare(merged head...open head) and Compare(trunk merge base...merged head) with files, for labels | merged and left behind; the open layer above "needs a rebase" |
| Other merged layers | merged, further down | — | none | merged |
| Closed without merging | state closed, no merge time | — | none | closed; skipped by comparison points |
| No open layer | every layer merged or closed | — | none | no tip, no trunk merge base, no combined view; the strip only |

A merge-commit merge leaves the merged head an ancestor of both the trunk and the layer above
(sandbox §9). The "not of the trunk's tip" condition is what keeps that case from reading as left
behind.

If any Compare fails, the snapshot is not built and the page keeps today's view with the reason. A
partial snapshot is never returned.

**The response** has the stack number, the trunk, the trunk's tip as resolved by the bottom
Compare, the trunk merge base, the tip, the identity, and the layers in order. Each layer has
number, title, state, draft flag, merged flag, left-behind flag, head, layer base commit, up-to-date
flag, and its changed-file count.

**The identity** is the hex SHA-256 of a fixed text form: the stack number, then one line per layer
in GitHub's order with its number, state and head. The trunk's own tip is left out, so a push to the
trunk does not mark every stack changed.

**What the service keeps.** Every Compare is kept in the existing in-memory cache, keyed by
repository and the pair of commits it compared; a Compare between two fixed commits never changes.
The snapshot is kept under its identity. Both are charged at their size and dropped like any cache
entry. Nothing survives a restart, as today.

**What the browser keeps.** The snapshot and its identity, in `sessionStorage`, keyed by repository
and stack number, as it already keeps closed files (`web/src/nav/closed.ts`). Moving between layers
in the tab reuses it. A new tab, or a link opened fresh, takes a new one. Snapshots are not put in
the address: fifty commit hashes would add about 2 KB, and a shared link should show the stack as it
is now.

**Cost.** One stack read and one Compare per open layer, plus one per out-of-date layer and at most
three for a left-behind layer. For a 50-layer stack with every layer up to date, 51 calls. A reload
after a change repeats only the Compares whose pair of commits changed; a restack of every layer
repeats them all. The 2.4 calls per layer measured in sandbox §4 counted a different set of calls
(one Compare and one index lookup per layer) and is not the basis of this figure.

### A layer's page

A layer's page is today's pull request page, with a stack strip and layer labels:

*   **It draws at once, as today.** `pull_view` gives the head, the merge base and the file list, and
    the diff is drawn from them without waiting for the snapshot.
*   **The snapshot is checked against it.** When the snapshot arrives, the page compares the
    snapshot's head and layer base commit for this layer with `pull_view`'s. If they match, the two
    describe the same commits, so GitHub's file list and the snapshot's Compare agree. If they
    differ, GitHub moved between the two reads: the page shows the stack-changed notice and reloads
    the snapshot. The code view does the same with the head it reads.
*   **The stack strip** lists the layers bottom to top: number, title, draft or merged, up to date or
    not, "needs a rebase" where it applies, with the current layer marked. Merged layers read
    "already merged". Each entry links to that layer's page; "needs a rebase" also links to the pull
    request on GitHub. At 390 points wide, the strip shows each layer's number and state without
    horizontal page scrolling.
*   **Layer labels** beside every changed line (below). Until they arrive the gutter says "labels
    loading". Once they arrive no gutter cell is empty.

If the snapshot cannot be built (an error, a rate limit, a stack longer than `maxLayers`, a cache too
small), the page is today's page with one line saying why. A failure in stack data never makes the
page fail.

### The stack guard

Decision 3. Every stack-wide route (labels, references across the stack, the combined view's file
list, and questions that name a stack) carries the snapshot's identity in a header,
`X-Workspace-Stack: <number>:<identity>`. Questions name their stack in a request field instead
(below). Before answering, the service:

1.  reads `GET /stacks/{n}` with the user's token, or uses the copy read for that repository and
    stack within the last 15 seconds (only after the request's own access check, so a remembered copy
    is only ever served to a user GitHub lets read the repository);
2.  computes the identity. If it differs, it answers `409 stack_changed` with GitHub's current
    layers: number, state and head for each. The browser compares them with its snapshot and names
    the layers that moved.
3.  If it matches, it takes the snapshot from the cache under that identity, or rebuilds it with the
    stack read it just made and the Compares already cached by commit pair. A rebuild after eviction
    makes calls only for Compares that were evicted too.

Routes addressed by commit (files, trees, search, go-to-definition, a layer's own references) are not
guarded: a commit's content never changes.

On `409 stack_changed` the page keeps showing what it has and shows: "This stack changed on GitHub:
#102 and #104 to #107 moved. Labels, references across the stack and questions are paused until you
reload the stack." Reloading takes a new snapshot without leaving the page and keeps the assistant
conversation; its earlier excerpts keep their commits and still open the code they quoted.

While the tab is visible, the browser also asks `GET stacks/{n}/check` every 60 seconds, so a reader
who is only reading learns of a change too (CUJ 4). It answers `{"current": true}` or the 409 above,
and costs at most one GitHub call per 15 seconds per stack, however many readers have it open.

**What this costs when the author keeps pushing.** Every push to any layer changes the identity, so
cross-stack features pause on every push until the reader reloads, and each reload repeats the
Compares for the layers that moved. An agent that pushes every few minutes makes the reader reload
every few minutes. The `stack_changed` log line counts how often this happens. A mode that does not
pause (keeping answers for the old commits, which never change, and marking them as older) is a
future improvement, to build if the counts show the pauses cost more than the reloads.

### Layer labels

Decision 4. A new package, `internal/workspace/stackmap`, standard library only and with no I/O,
composes them.

**Input.** The snapshot's Compares, in order from the bottom: each open layer's own change, with
files and patches, and the extra Compares for out-of-date and left-behind layers. No further GitHub
calls are made: the Compares are already cached.

**Why the composition is exact.** Each up-to-date layer's Compare starts at the head of the layer
below (the table above checks this from the Compare's merge base). So applying the Compares in order
replays exactly the commits from the trunk merge base to each head. This chaining is checked from
commit hashes, not assumed. Where it does not hold, the affected files are "unknown", as set out
below.

**How a file's labels are held.** For each file, an ordered list of runs, each a range of lines and
one label, in the coordinates of the head reached so far. Lines not in any run are "trunk": the
composer reads only patches and never needs a file's length. Applying a layer's patch: the lines a
hunk removes leave their runs; its context lines keep their labels and move to their new line
numbers; its added lines become a run labelled with the layer; lines between hunks move by the
running difference in line count. A patch whose hunks overlap, go backwards, or whose line counts
disagree with their own headers is malformed, and the file becomes unknown. These checks catch bad
input. They are not what makes the labels right; the chaining is.

**Each case.**

| Case | What the composer does |
| --- | --- |
| Up to date | Apply the layer's patch. |
| Out of date | Every file in the "moved below" list becomes unknown ("#N is out of date with #M") at this layer's head and at every head above, whether or not this layer touched it. Other files: apply the patch. Their content at the layer base commit equals their content at the head below, so the chaining holds for them. This covers a lower layer amended or force-pushed (sandbox §8): its earlier version's files are in the list. |
| Left behind | Start at the trunk merge base. Apply Compare(trunk merge base...merged head), labelled "already merged (#M)". Then apply Compare(merged head...open head), labelled with the open layer. This replaces the open layer's own Compare against the trunk, which already contains the merged layer's files (sandbox §6). |
| A file with no patch and a status other than `renamed` | Unknown ("GitHub sent no patch for this file") at this layer and above. The `changes` count is not trusted: GitHub sets it to 0 when it drops patches (sandbox §5). |
| A pure rename | Its runs move to the new path. |
| `copied` | As a new file. |
| A layer whose Compare lists 300 files (GitHub's limit) | The page's file list still comes from `pull_view` (up to 3,000 files). Every line of every file at this layer's head and above is unknown ("too many files for GitHub's compare"), except lines that layers above add, which keep their labels. |
| Once a file is unknown | Lines that later layers add to it are still labelled with those layers: their patches say exactly which lines they added. All its other lines stay unknown. |

**Output.** `GET stacks/{n}/labels?layer=N` (guarded) returns, for every file in layer N's own change,
runs of lines with a label each, in the coordinates of layer N's head. `?layer=combined` returns the
same for the combined diff, at the tip. Lines are counted from 0 with an exclusive end, as the API
already counts. Lines not covered by any run are "trunk".

**Cost.** None beyond the snapshot. The result is kept in the cache under the snapshot's identity,
charged at its size, and shared by every reader of that snapshot. Composition runs under the bound on
small GitHub loads (below), not in one of the cache's two archive load slots.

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
2.  **Added or changed above, at the tip**: the symbols at the clicked position in #N's index, looked
    up in the tip's index by symbol, not by position. SCIP keys a global symbol without a path
    (`navigation/load.go:166-171`), so no line mapping between commits is needed.
    *   Each use is checked against the tip's text: the text at the use must equal the clicked word,
        as go-to-definition checks its targets. Uses that fail are dropped.
    *   Each remaining use keeps only if its line's label at the tip is a layer above N. Uses on
        lines labelled N or below, or "trunk", are already in group 1 and are not repeated. Uses on
        "unknown" lines are kept and marked unknown.
    *   Uses are grouped by that layer and carry the tip's commit.

The tip's index and the tip's archive load on the first such request. The archive is what the text
check reads; it is the third archive the start-up check allows for. The tip must be indexed by CI
like any other pushed commit: the index workflow runs on every push, and GitHub's own rebases
trigger it too (sandbox §3). While the tip has no index yet, group 2 says so and offers the text
matches at the tip.

**When a layer above N is out of date**, group 2 says so: the tip may lack that layer's newest
version of the code below it.

**When the symbol lookup misses (experiment E5).** scip-typescript writes a package's name and version
into each symbol. A layer that changes a `package.json` version changes that package's symbols
between #N's head and the tip, and the lookup finds nothing. The route then retries ignoring the
version part of the symbol, and if that finds nothing either, falls back to a whole-word text search
at the tip, labelled as such. An empty result never reads "no uses above this layer".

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
    question's commit. The function the gateway uses to read a whole file takes a commit as well as a path. The
    gateway scans the whole file behind each excerpt at that excerpt's own commit, and stamps the
    excerpt event with it, so the reader's list of what the model saw names each commit.
*   **It fails closed.** Today, when the gateway cannot read the whole file behind an excerpt, it
    scans only the excerpt's own lines and sends them (`gateway.go:307-309, 549-552`), though a
    credential can lie just outside the lines quoted, which is why the whole file is scanned. An excerpt from another commit makes that
    more likely: the commit's archive may have been evicted, or fail to load. From this change on, an
    excerpt whose whole file cannot be read is withheld, the reader is told why, and the log says so.
    This applies to every excerpt, not only stack excerpts.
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

### The combined view

A page at `/{owner}/{repo}/stack/{n}`, the same path GitHub uses for a stack, shows the diff from the
trunk merge base to the tip with `?layer=combined` labels, and the stack strip. It answers the last
problem in The Problem: reading the stack as one change without losing which layer each line came
from. It is the last stage (S6) and is built only if the Goal 9 logs show readers use stack pages.

Its file list is not GitHub's combined compare (sandbox §5). The service compares the two archives'
file lists and lists the paths that were added, removed, or whose content differs. Text files are
compared by their text; binary and over-large files, which the archive reader keeps only as marks
today, gain a content hash at unpack time so they can be compared too. That compares whole files for
equality and is not a line diff; the browser draws each file's diff as today.

### Memory

| View | Archives held | Indexes held |
| --- | --- | --- |
| A layer's page | 2: layer base commit and layer head, as a pull request page today | the layer head's |
| ...after a reference across the stack, or an assistant read at the tip | 3: plus the tip's | 2: plus the tip's |
| The combined view | 2: trunk merge base and tip | the tip's |

The bound is per view. The cache is shared by every reader of the service, as it is today: two
readers on different stacks need two views' worth, and the cache drops the entry used longest ago
when it is full. The start-up check makes sure one view fits.

Snapshots, Compares and labels are small next to archives and share the same cache. No store that
shares file text between commits is built. If E10 shows memory pressure, the cheaper step is to
reuse an identical file's text from a neighbouring commit of the same repository at unpack time,
still charging each commit its full size.

### GitHub calls and rate limits

Stack reads, Compares and description reads are small and must not wait behind archive downloads in
the cache's two load slots (`source/cache.go:41-47`). They go through their own bound: at most eight
at once per service, created at start-up. Eight is a starting value with one aim: a 50-layer
snapshot loads several layers at a time (about seven rounds of Compares) while other readers' calls
still get through. It is a constant beside the cache's two load slots, with that reason in its
comment, and the `stack_loaded` timings show whether it needs changing.

A rate-limited response fails at once rather than waiting inside the request: the route answers `503
github_rate_limited` with the number of seconds until GitHub's limit resets, taken from
`Retry-After`, or from `X-RateLimit-Reset` when that is all GitHub sent. The page says when to try
again. `ghclient` already recognises a rate-limited 403; it learns 429 and these headers.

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
| Stack membership, order, layer states and heads | GitHub's stacks API, read with the user's token | Trusted. Used for the strip, the snapshot and the guard. |
| Each layer's own change and base commit | GitHub's compare, between two named commits | Trusted, as the merge base and file list are today. |
| Uses found in the tip's index | The tip's CI-built index | Not verifiable, as today, and bounded the same way. Checked against the tip's text. Results carry the "from the CI-built index" label and the tip's commit; on a layer page they may come from an index built by whoever pushed the tip. |

`review-workspace.md` binds an index to "the commit on screen": "An index is accepted only from a
run that GitHub reports as a push run of the index workflow file for the commit on screen." ADR-0037
narrows "the commit on screen" to "the commit the result is located in".

### Logs

| Line or field | When | Stage |
| --- | --- | --- |
| `stack_loaded` | a snapshot is built: repository, stack, layers, merged, out-of-date and left-behind counts, GitHub calls, time | S2 |
| `stack_changed` | the guard finds a mismatch: route, layers that moved | S2 |
| `stack` and `layer` on `pull_view` | every view of a stacked pull request, stack support on or off (the Goal 9 baseline) | S2 |
| `labels_composed` | labels are composed: files, lines, unknown lines by reason, bytes cached | S3 |
| `cache_evicted` and the peak archives and indexes per view | an entry is dropped; a view loads its third archive | S3 |
| `stack` and `layer` on `question` | every question from a stack page | S5 |
| `excerpt_withheld_unreadable` | the gateway withholds an excerpt whose file it could not read | S5 |

## Alternatives Considered

Grouped by the decisions in the Technical Plan. "Rejected by author" marks a choice the author made,
recorded in the concept brief's "Decisions made" section
([`briefs/pr-stacks-concepts_brief.md`](briefs/pr-stacks-concepts_brief.md)) or during this
design's drafting. Otherwise the entry names the review lens that raised it, or the measurement that
settled it.

### Decision 1: what a reader reviews

#### The whole stack in one session, at the tip

*   **Pros**: one archive pair and one index for the whole stack; every answer at one commit.
*   **Cons**: the reader loses each layer's page, which is what makes a stack readable; a line on a
    lower layer may not exist at the tip, so navigation from a layer's own diff breaks.
*   **Reason for Rejection**: Rejected by author. Each pull request keeps its own page; the tip
    remains the source for uses added above a layer.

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
*   **Reason for Rejection**: raised by zoom-out. Rejected by author in choosing a snapshot. This
    review's zoom-out found it removes only a small `sessionStorage` module and none of the label
    findings.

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
*   **Reason for Rejection**: Rejected by author.

### Decision 3: when the stack changes during a review

#### The browser detects the change; a notice that does not block

*   **Pros**: the cheapest; the reader is never interrupted.
*   **Cons**: labels and cross-stack answers rest on the browser's copy alone; a reader who ignores the
    notice reviews old commits.
*   **Reason for Rejection**: Rejected by author in favour of the service's check. The cost of that
    choice, a pause on every push, is under "The stack guard".

#### The browser detects the change; the page blocks until reloaded

*   **Pros**: no one reviews an old moment by accident.
*   **Cons**: an agent-written stack is pushed often, so the reader is interrupted often, and each
    reload lost the assistant conversation.
*   **Reason for Rejection**: Rejected by author.

#### Up to date from `base.sha` equality

*   **Pros**: no extra call.
*   **Cons**: `base.sha` is unreliable (above).
*   **Reason for Rejection**: raised in the brief's first round; the sandbox showed `base.sha`
    unreliable. Ancestry from the layer's Compare asks the question directly.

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
*   **Reason for Rejection**: Rejected by author.

#### Labels only for files the reader opens

*   **Pros**: the least work.
*   **Cons**: references can land in files nobody opened, and could not be labelled.
*   **Reason for Rejection**: Rejected by author: every file is labelled when the page opens.

#### File-level labels as the end state

*   **Pros**: exact from file lists alone; no composition.
*   **Cons**: does not say which layer changed a given line.
*   **Reason for Rejection**: Rejected by author. Kept as the fallback if E4 finds wrong line labels
    that cannot be fixed in time.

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
*   **Reason for Rejection**: Rejected by author.

#### Map line positions from the layer head to the tip

*   **Pros**: a position-based lookup could run at the tip.
*   **Cons**: needs every intermediate text or patch for the file; wrong wherever a higher layer
    rewrote the line.
*   **Reason for Rejection**: raised by the readiness lens as a fallback. Not needed: global SCIP
    symbols carry no path.

#### Trust the tip's index without checking its text

*   **Pros**: no tip archive for a lookup; matches today's find-references, which does not check.
*   **Cons**: a false index from whoever pushed the tip can list lines that are not uses.
*   **Reason for Rejection**: Rejected by author while finishing this design's draft, at the cost of
    loading the tip's archive on the first lookup.

### Decision 6: the assistant

#### The assistant at the tip, with selections moved to it

*   **Pros**: no change to the gateway.
*   **Cons**: a selection from a file a higher layer rewrote must be refused; answers are about the
    tip, not the reader's layer.
*   **Reason for Rejection**: raised by the zoom-out, catalyst and readiness lenses. Rejected by
    author.

#### The assistant reading any layer

*   **Pros**: answers about a middle layer with its own text.
*   **Cons**: a fourth archive and a third index in a view, beyond what the start-up check sizes for.
*   **Reason for Rejection**: narrowed in this revision after this review's zoom-out and critic lenses.
    `"this"` and `"tip"` cover CUJ 3. A future improvement.

#### Serve another layer's read from an archive already held

*   **Pros**: no extra archive.
*   **Cons**: the secret scan's correctness would rest on the label logic deciding two files are the
    same.
*   **Reason for Rejection**: raised by this review's first zoom-out; rejected by its second.

### Decision 7 and memory

#### Required new `limits` keys

*   **Pros**: the same shape as every other bound.
*   **Cons**: every existing configuration fails to start after an upgrade, and after a rollback.
*   **Reason for Rejection**: raised by the readiness lens.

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

#### A store that shares file text between commits

*   **Pros**: three near-identical archives would cost about one plus their differences.
*   **Cons**: shared text needs reference counting and a new cache contract; nothing measured asks for
    it.
*   **Reason for Rejection**: deferred by every lens until E10.

### Decision 8: how the decisions are recorded

#### Amend ADR-0031 in place, new ADRs only for new decisions

*   **Pros**: one record per rule; a reader of ADR-0031 sees the current rule.
*   **Cons**: changes a record mid-trial, so the trial judges something other than what was proposed.
*   **Reason for Rejection**: Rejected by author.

#### Wait for ADRs 0029 to 0034 to be accepted, then supersede

*   **Pros**: uses the log's checked, two-way supersession links.
*   **Cons**: blocks the stack work behind the feedback weeks, and restates a whole ADR to change one
    clause.
*   **Reason for Rejection**: Rejected by author.

### The CLI and Action

#### A stack model in the CLI, or an ADR replacing ADR-0007

*   **Pros**: the CLI would know each layer's base explicitly.
*   **Cons**: more code than the defect needed.
*   **Reason for Rejection**: made unnecessary by pull request #43, which measures each layer from its
    test merge commit's first parent (sandbox §7a). That restores ADR-0007's own rule: "The diff is
    taken against the merge base rather than the base branch tip, so work that landed on the base
    branch after this branch diverged is not attributed to this pull request."

## Risks

| Risk | Where it is handled |
| --- | --- |
| Pauses on every push make busy stacks tiresome to review | "The stack guard": counted by `stack_changed`; a non-pausing mode is a future improvement |
| E4 finds wrong labels | S4 to S6 wait; fallback to file-level labels (Alternatives, Decision 4) |
| GitHub changes how stacks, compares or test merges behave; the feature is new | Every behaviour relied on is dated in the sandbox results; the sandbox stacks stay in place, and S1 re-runs their checks |
| Layers with more than 300 files are common | Labels for those layers and above are unknown; E8 measures GitHub's limit; Goal 3's 2% bound shows it |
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
    exists only at the tip is caught even though the question is about a lower layer.
*   **The tip's index is untrusted**, checked against the tip's text, and labelled.

### Performance and cost

*   **GitHub calls.** Opening a 50-layer stack whose layers are all up to date: 51 calls (one stack
    read, one Compare per layer). Each out-of-date layer adds one; a merged layer directly below the
    bottom open layer adds one, or three if it was left behind. Labels add none. The guard adds at most one call per 15 seconds per stack. A user's token allows 5,000 an
    hour.
*   **Memory.** At most three archives and two indexes per view (table under Memory).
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
    | 29 | `adamtait/reviewer` | 10 layers, open, up to date |
    | 38 | `adamtait/reviewer` | 4 layers, open, up to date |
    | 13 | sandbox | 3 layers; bottom merged by squash, the rest cascaded |
    | 16 | sandbox | 2 layers; bottom merged, top left behind by a conflict |
    | 27 | sandbox | 2 layers; bottom amended and force-pushed, top not restacked |
    | 30 | sandbox | 2 layers; bottom merged with a merge commit, top rebased |

*   [`briefs/pr-stacks-github-api-notes.md`](briefs/pr-stacks-github-api-notes.md): GitHub's stacks
    API ("API notes" above).
*   [`reviews/pr-stacks/`](reviews/pr-stacks/consolidated_review_report.md): this design's review.
*   [`review-workspace.md`](review-workspace.md): the workspace this extends.
*   Pull request #43: the CLI and Action fix for stacked pull requests.

## Future Improvements

*   **A mode that does not pause on every push**, keeping answers for the old commits and marking
    them as older, if `stack_changed` counts show the pauses cost more than reloads.
*   **The assistant reading any layer**, with the memory bound restated.
*   **Fewer unknown labels for large files**: read the file at the two commits and compare them in the
    browser with the diff library the page already uses (`@codemirror/merge`). Needs an ADR for the
    second read path.
*   **"Removed above"**: references that a higher layer deletes, by layer.
*   **Stacks that are not GitHub-native**, by following base branches, and GitHub Enterprise Server
    once it has stacks.
*   **Shared file text between commits**, if E10 shows memory pressure.
*   **Comment from the combined view**, which has no single pull request to comment on.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Six stages, S1 to S6, each one pull request, stacked with `gh stack` on top of this design's pull
request, which is itself stacked on #43. S1 starts after #43 merges.

Every stage:

*   leaves `make check web-test` green;
*   leaves the service working with the `stacks` block present or absent, and an unstacked pull
    request exactly as today;
*   adds its entry under "Unreleased" in `CHANGELOG.md`;
*   lands each ADR with the first code that implements it. An ADR's "Implemented by" field names the
    stage until its pull request is opened, then that pull request.

```text
S1 plumbing ─▶ S2 snapshot, strip, guard ─▶ S3 labels (E4 gate) ─┬─▶ S4 references across the stack
                                                                 ├─▶ S5 assistant
                                                                 └─▶ S6 combined view (if Goal 9 logs show use)
```

Coordinates: inside `stackmap` and the gateway, lines are counted from 1 with an inclusive end, as
`gateway.Segment` counts them. At the API, lines are counted from 0 with an exclusive end, as the API
already counts. The handlers convert.

### S1. Plumbing: GitHub calls, the cache, configuration, the pure stack package

#### 1. `internal/ghclient/stream.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `CompareFiles(ctx, repo Repo, base, head string) (CompareResult, error)`.
    `CompareResult {Status string; AheadBy, BehindBy int; BaseSHA, MergeBase string; Files
    []ChangedFile; Truncated bool}`, decoded from `status`, `ahead_by`, `behind_by`,
    `base_commit.sha`, `merge_base_commit.sha` and `files`. It asks for 100 files a page and follows
    pages until one returns fewer than 100; at 300 files it stops and sets `Truncated` (E8 confirms
    the paging; if GitHub does not page compare files, one call without `per_page` returns up to
    300). `Compare` stays as it is for today's callers. Fix its comment: `per_page=1` sends at most
    one file and its patch.

#### 2. `internal/ghclient/client.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:
    *   `GetStack(ctx, repo Repo, number int) (StackResource, error)`: a method on `REST`, like
        `GetRepo`, not on the `Client` interface. `StackResource {Number int \`json:"number"\`;
        Open bool \`json:"open"\`; Base Ref \`json:"base"\` (only `Ref` is set); PullRequests
        []StackPull \`json:"pull_requests"\`}`, `StackPull {Number int; Title, State string; Draft
        bool; MergedAt *time.Time \`json:"merged_at"\`; Head Ref}`.
    *   `RateLimitError {RetryAfter time.Duration}`, returned for a 429 and for the 403 that `do`
        already recognises as a rate limit, matching `errors.Is(err, ErrRateLimited)`. `RetryAfter`
        comes from `Retry-After` in seconds, else from `X-RateLimit-Reset` minus now, else zero. The
        existing message text is kept.

#### 3. `internal/ghclient/client_test.go`, `stream_test.go` (Modify)

*   **Type / Scope**: Unit tests.
*   **Proposed Changes**: decoding a stack shaped like sandbox stacks 3 and 13; `CompareFiles` for
    `ahead`, `identical` and `diverged`, paging, truncation at 300, and a file with no patch, beside
    `TestCompareReturnsTheMergeBase`; `RateLimitError` from a 429 with `Retry-After`, from a 403 with
    only `X-RateLimit-Reset`, and with neither.

#### 4. `internal/workspace/source/cache.go`, `source_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Add(key Key, value Sized)`: stores a value that was built elsewhere,
    without taking a load slot, evicting as `Get` does. `NewCache` takes an optional `OnEvict(key,
    size)` callback. Tests: an added value is found by `Get` without calling its loader; adding past
    the limit evicts the entry used longest ago and calls `OnEvict`.

#### 5. `internal/workspace/stackmap/` (Create: `stackmap.go`, `snapshot.go`, `compose.go`, `runs.go`)

*   **Type / Scope**: Go library, standard library only, no I/O.
*   **Proposed Changes**:
    *   `stackmap.go`: the package comment (what a snapshot and a layer label are), and the label
        types: `Kind` (`KindLayer`, `KindAlreadyMerged`, `KindTrunk`, `KindUnknown`); `Label {Kind;
        Number int; Reason string}`; the unknown reasons as constants (`ReasonOutOfDate`,
        `ReasonNoPatch`, `ReasonTooManyFiles`, `ReasonMalformedPatch`).
    *   `snapshot.go`: `Snapshot {Number int; Trunk, TrunkTip, TrunkMergeBase, Tip, Identity string;
        Layers []Layer}`, `Layer {Number int; Title, State string; Draft, Merged, LeftBehind,
        UpToDate bool; Head, LayerBase string; ChangedFiles int; MovedBelow []string}`.
        `Identity(number int, layers []LayerState) string`, where `LayerState {Number int; State,
        Head string}`: hex SHA-256 of `"stack <number>\n"` followed by `"<number> <state> <head>\n"`
        per layer in GitHub's order. `Classify(...)`: the rules of the snapshot table, as a pure
        function of the stack resource and the Compare results, so `stacks.Load` only fetches.
    *   `runs.go`: a file's labels as ordered runs `{Start, End int; Label}` in 1-based inclusive
        lines, with uncovered lines meaning `KindTrunk`; applying one unified-diff patch (hunk
        headers, context, removed and added lines) to a run list, and reporting a malformed patch.
    *   `compose.go`: `Compose(in Input) *Labels`, with `Input {Layers []LayerInput}` in order from
        the bottom, `LayerInput {Number int; Kind Kind (KindLayer or KindAlreadyMerged); Files
        []FilePatch; MovedBelow []string; Truncated bool}`, `FilePatch {Path, PreviousPath, Status,
        Patch string}`. The cases of the composition table. `Labels.ForLayer(n) map[string][]Run`
        at layer n's head, `Labels.Tip() map[string][]Run`, and `Labels.Size() int64` for the cache.
        Line text is never held.

#### 6. `internal/workspace/stackmap/*_test.go` and `testdata/` (Create)

*   **Type / Scope**: Unit tests and recorded fixtures.
*   **Proposed Changes**:
    *   `snapshot_test.go`: the identity changes with a head or a state and not with the trunk's tip;
        `Classify` for every row of the snapshot table, from fixtures: all merged (stack 3), up to
        date (29, 38), cascaded (13), left behind (16), amended below (27), merged with a merge commit
        (30), and a closed unmerged layer.
    *   `runs_test.go` and `compose_test.go`: one layer; three layers changing one file; a pure rename;
        a delete and re-add; `copied`; a file with no patch (lines added above it still labelled); a
        truncated layer; an out-of-date layer, including files it did not touch; a left-behind layer
        ("already merged" lines); a malformed patch. Each with its expected runs.
    *   `testdata/`: the JSON responses of `GET /stacks/{n}` and each Compare for the stacks above,
        recorded with `gh api` by `docs/designs/trials/record-stack-fixtures.sh` (Create), because
        the sandbox repository is private.

#### 7. `internal/workspace/rules_test.go` (Modify)

*   **Type / Scope**: Architecture test.
*   **Proposed Changes**: `stackmap` imports only the standard library: no import whose first path
    element contains a dot.

#### 8. `internal/workspace/wsconfig/config.go`, `config_test.go` (Modify)

*   **Type / Scope**: Go configuration.
*   **Proposed Changes**: `Stacks *StacksConfig \`yaml:"stacks"\``, `StacksConfig {MaxLayers int
    \`yaml:"maxLayers"\`}`. A bare `stacks:` decodes to nil and means off. When present, `maxLayers`
    must be greater than zero, reported with the existing "has no default" message.
    `StacksEnabled(c Config) (enabled bool, reason string)`: false when the block is absent, or when
    `cacheBytes < 3 × archiveBytes + 2 × indexBytes`, with the reason. Tests for absent, bare,
    present, zero, and too small a cache.

#### 9. `internal/workspace/testgithub/testgithub.go` (Modify)

*   **Type / Scope**: Test fake.
*   **Proposed Changes**: `Pull.Stack *ghclient.Stack` sent as `stack`; `SetStack(owner, name string,
    s ghclient.StackResource)`, callable again to change a stack between two calls; `SetCompare(owner,
    name, base, head string, c Compare)` with `Compare {Status string; AheadBy, BehindBy int;
    MergeBase string; Files []File}`, served by `base...head` with files paged 100 at a time;
    `File.Patch`; `SetRateLimited(retryAfter time.Duration)`. A Compare not set still answers 404, as
    today. Every request is recorded with its method, for the read-only walk.

#### 10. `docs/adr/0035-stack-snapshot-checked-by-the-service.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: the snapshot held by the browser and cached by the service under its
    identity; the comparison point and layer base commit (GitHub's starting point, sandbox §8); up to
    date by ancestry; left behind (sandbox §6, §9); the service's check with a 15-second copy; the
    optional `stacks` block. Index row added.

#### 11. `docs/architecture.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: the package table gains `stackmap`, in the table's short-name style.

#### 12. Experiment E8 (hand check)

*   **Proposed Changes**: run `CompareFiles` against a sandbox pair with more than 300 changed files,
    and against one with 150; record whether files page and where they stop, in the sandbox results.

### S2. The snapshot, the stack strip and the guard

#### 1. `internal/workspace/stacks/` (Create: `stacks.go`, `guard.go`, `calls.go`, tests)

*   **Type / Scope**: Go service package.
*   **Proposed Changes**:
    *   `calls.go`: `Calls`, a bound of eight concurrent GitHub calls, created once in `serve.go`;
        every call below goes through it.
    *   `stacks.go`: `Service {Cache *source.Cache; Calls *Calls; MaxLayers int}` and `Load(ctx, gh
        GitHub, repo ghclient.Repo, number int) (stackmap.Snapshot, error)`, with `GitHub` the
        interface of `GetStack`, `CompareFiles` and `GetPullRequest`. `Load` reads the stack, refuses
        more than `MaxLayers` layers (`ErrTooLong`), fetches the Compares the snapshot table calls for
        (each first looked up in the cache by repository and commit pair, else fetched and stored with
        `Add`), runs `stackmap.Classify`, and stores the snapshot under its identity. It logs
        `stack_loaded`. Any failed call fails the load.
    *   `guard.go`: `Check(ctx, gh, repo, number, identity) (stackmap.Snapshot, error)`. It reads the
        stack, or uses the copy for that repository and stack read in the last 15 seconds (a map with
        a mutex, entries dropped when older than 15 seconds), and computes the identity. On a mismatch
        it returns `*Changed {Layers []stackmap.LayerState}` and logs `stack_changed`. On a match it
        returns the cached snapshot, or rebuilds it with `Load` using that stack read.
    *   Tests with the fake: every snapshot table row; a 15-second copy is reused and then re-read;
        a mismatch returns the current layers; an evicted snapshot is rebuilt without re-fetching
        cached Compares; a rate limit surfaces as `RateLimitError`.

#### 2. `internal/workspace/api/apitypes/types.go` (Modify)

*   **Type / Scope**: API types.
*   **Proposed Changes**:
    *   `PullView.Stack *StackRef \`json:"stack,omitempty"\``, `StackRef {Number, Position, Size int;
        Trunk string}`; `PullView.StackUnavailable *StackUnavailable
        \`json:"stackUnavailable,omitempty"\``, `StackUnavailable {Reason string}`.
    *   `StackView {Number int; Trunk, TrunkTip, TrunkMergeBase, Tip, Identity string; Layers
        []StackLayer}`; `StackLayer {Number int; Title, State string; Draft, Merged, LeftBehind,
        UpToDate bool; HeadSHA, LayerBaseSHA string; ChangedFiles int}`; tags in the existing
        camelCase style (`headSha`, `layerBaseSha`, `upToDate`, `leftBehind`, `changedFiles`).
    *   Error codes `stack_changed`, `stack_too_long`, `github_rate_limited`; the 409 body adds a
        top-level `stack: {number, layers: [{number, state, headSha}]}` beside the usual `error`; the
        503 body adds `retryAfterSeconds`.

**The HTTP contract for the stack routes:**

| Case | Status | `error.code` | Added to the body |
| --- | --- | --- | --- |
| Stack support off, or no such stack | 404 | `not_found` | — |
| `X-Workspace-Stack` missing or malformed, its stack number not the path's, or `?layer=` / `?current=` missing or not an open layer of the stack | 400 | `bad_request` | — |
| The stack has more layers than `maxLayers` | 422 | `stack_too_long` | — |
| The identity does not match GitHub's stack | 409 | `stack_changed` | `stack` |
| GitHub's rate limit | 503 | `github_rate_limited` | `retryAfterSeconds` |
| GitHub failed or timed out | 502 / 504 | today's codes | — |
| `stack_check`, identity matches | 200 | — | `{"current": true}` |

#### 3. `internal/workspace/api/pulls.go`, `router.go`, `stacks.go` (Modify / Create)

*   **Type / Scope**: HTTP handlers.
*   **Proposed Changes**:
    *   `router.go`: `Deps.Stacks *stacks.Service` (nil when stack support is off) and
        `Deps.StacksOff string` (the reason, when off for a reason readers should see); routes
        `stack_view` (`GET .../stacks/{n}?current=N`) and `stack_check` (`GET .../stacks/{n}/check`);
        a `guarded` wrapper that parses the header, runs `Check`, and writes the contract above.
    *   `pulls.go`: `viewPull` sets `Stack` from `pr.Stack` after `catalog.View` returns, when stack
        support is on and the stack has at most `maxLayers` layers; otherwise sets `StackUnavailable`
        with "stack support is off: the cache is too small for stack pages" or "this stack has more
        layers than the workspace shows". It adds `stack` and `layer` to the log fields whenever
        GitHub sent a stack, on or off. `catalog.View` is unchanged.
    *   `stacks.go`: the two handlers.

#### 4. `internal/workspace/obs/log.go`, `log_test.go` (Modify)

*   **Type / Scope**: Logging.
*   **Proposed Changes**: `Fields.SetStack(number, layer int)`; the `stack_loaded` and `stack_changed`
    lines with their fields (Logs table).

#### 5. `internal/workspace/api/api_test.go`, `stacks_test.go`, `testdata/examples/` (Modify / Create)

*   **Type / Scope**: Handler tests and recorded examples.
*   **Proposed Changes**:
    *   `stacks_test.go` (Create): a stack view for each fixture state; each fixture layer's
        `layerBaseSha` equals the fake's merge base (Goal 2); every row of the HTTP contract; a
        remembered stack copy is not served before the access check.
    *   `api_test.go`: the access walk and the route table test gain the new routes (new rows; no
        existing assertion changes). New `TestEveryRouteIsReadOnly` (Create): with stack support on,
        every route is called and the fake saw only GETs.
    *   Examples: `stack_view.json`, `stack_changed.json`, and `pull_view_stacked.json` (Create);
        `pull_view.json` is unchanged, because the new fields are omitted when empty.

#### 6. `cmd/workspace/serve.go`, `main_test.go` (Modify)

*   **Type / Scope**: Service wiring.
*   **Proposed Changes**: build `stacks.Service` with the cache and the call bound when
    `wsconfig.StacksEnabled` is true; log `stacks_enabled` or `stacks_disabled` with the reason at
    start-up; pass the cache's `OnEvict` (S3). Test: the shipped example configuration starts with
    stacks off.

#### 7. `web/src/api/types.ts`, `client.ts`, `examples.test.ts` (Modify)

*   **Type / Scope**: Web API layer.
*   **Proposed Changes**: the new types; a client that sends `X-Workspace-Stack` on guarded calls and
    returns typed results for `409 stack_changed` (with the current layers) and `503
    github_rate_limited` (with the seconds); the new examples in the two-way check.

#### 8. `web/src/nav/stack.ts`, `stack.test.ts` (Create)

*   **Type / Scope**: Web state.
*   **Proposed Changes**: the tab's snapshots in `sessionStorage`, keyed by owner, repository and stack
    number; take, reuse and replace; the 60-second check while the tab is visible, paused when hidden;
    which layers moved, from a 409's current layers; "a commit of this snapshot was not found" read
    as "stack changed".

#### 9. `web/src/components/StackStrip.tsx`, `StackStrip.test.tsx` (Create); `web/src/views/PullView.tsx`, `CodeView.tsx` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the strip (number, title, draft or merged, up to date or not, "needs a
    rebase" with a link to GitHub, current layer marked, links to each layer's page); the stack-changed
    notice with a reload button; the rate-limit notice with its seconds; the "no stack view because..."
    line from `stackUnavailable`. `PullView` draws from `pull_view` at once, then compares the
    snapshot's head and layer base commit for this layer with `pull_view`'s and shows the notice and
    reloads on a difference. `CodeView` does the same for its head, finding its stack through the
    `pull` parameter it already carries and the tab's snapshots.

#### 10. `web/e2e/journeys.spec.ts`, `web/e2e/fake-api.ts` (Modify)

*   **Type / Scope**: Browser tests.
*   **Proposed Changes**: CUJ 1 (open a middle layer, move to the next from the strip), CUJ 4 (the
    notice after a 409, reload keeps the page), CUJ 9 (no strip), and the strip at 390 points wide
    without horizontal page scrolling.

#### 11. `docs/workspace.md`, `examples/workspace.config.yaml` (Modify)

*   **Type / Scope**: Operating guide and example.
*   **Proposed Changes**: the `stacks` block; what it costs in calls and memory; the start-up check and
    the headroom recommendation; the rollback note; the example has the block commented out with that
    explanation.

#### 12. Experiments E6 and E7 (hand checks)

*   **Proposed Changes**: E6: open sandbox #26 in a deployed workspace after amending #25 again, and
    ask for the archive of a replaced commit (a59f31a, 018f960); record whether it is served, and
    confirm the page shows "stack changed" if not. E7: the author creates a token with exactly the
    workspace's four permissions; `GET /stacks/{n}` and the `stack` field must be readable. Both
    recorded in the sandbox results.

### S3. Layer labels

#### 1. `internal/workspace/stacks/labels.go`, `labels_test.go` (Create)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `(*Service).Labels(ctx, snapshot) (*stackmap.Labels, error)`: builds the
    `stackmap.Input` from the snapshot's cached Compares (re-fetching through the call bound any that
    were evicted), composes, and stores the result with `Add` under the repository, the identity and
    `"labels"`. Logs `labels_composed`. Tests: labels for each fixture state equal the expected runs.

#### 2. `internal/workspace/api/stacks.go`, `apitypes/types.go`, `testdata/examples/labels.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_labels` (`GET .../stacks/{n}/labels?layer=N|combined`)
    returning `LayerLabels {Files []FileLabels \`json:"files"\`}`, `FileLabels {Path string; Runs
    []LabelRun}`, `LabelRun {StartLine, EndLine int; Kind string; Number int
    \`json:"number,omitempty"\`; Reason string \`json:"reason,omitempty"\`}`. `Kind` is `"layer"`,
    `"already_merged"` or `"unknown"`; lines in no run are trunk. Lines from 0, end exclusive.

#### 3. `web/src/components/DiffView.tsx`, `DiffView.test.tsx` (Modify); `CodePane.tsx` (Modify), `CodePane.test.tsx` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a label gutter on the head side:

    | Label | Gutter text | Treatment |
    | --- | --- | --- |
    | The current layer | `#N` | plain |
    | Another layer | `#N` | highlighted |
    | Already merged | `merged #N` | muted; a file whose lines are all already merged collapses under the "needs a rebase" notice |
    | Trunk | `trunk` | muted |
    | Unknown | `?` | the reason on hover and on focus |
    | Labels not yet arrived | `…` | "labels loading" on hover |

    No gutter cell is empty once labels arrive.

#### 4. `internal/workspace/obs/log.go`, `cmd/workspace/serve.go` (Modify)

*   **Type / Scope**: Logging.
*   **Proposed Changes**: `labels_composed`; `cache_evicted` from the cache's `OnEvict`. The archives
    and indexes a view holds are counted from the `archive_fetched` and index lines a page open
    produces, for the Goal 7 hand check.

#### 5. `docs/adr/0036-layer-labels-composed-from-github-patches.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: labels composed in the service from the snapshot's Compares; exact by
    chaining, checked from commit hashes; the cases in which a label is unknown, never guessed; quotes
    and narrows `review-workspace.md`'s "The service computes no diff."

#### 6. `tools/stacklabelcheck/main.go`, `main_test.go` (Create), and experiment E4

*   **Type / Scope**: Go command and measurement.
*   **Proposed Changes**: given a directory of recorded responses (S1 item 6) and a local clone, it
    composes the labels as the service does and compares every labelled line with `git blame
    <trunk merge base>..<layer head> -- <file>`, mapping each commit to the layer whose Compare range
    contains it, and boundary (`^`) lines to trunk. It prints right, wrong and unknown counts per
    stack and state. E4 runs it on stacks 29, 38, 13, 16, 27 and 30 and on a 50-layer stack generated
    in the sandbox by `docs/designs/trials/make-stack.sh` (Create; overlapping edits to shared files
    in most layers). The pass mark is Goal 3's. Results recorded in the sandbox results. S4 to S6
    start only after E4 passes.

#### 7. Goal 7 hand check

*   **Proposed Changes**: on the generated 50-layer stack, record GitHub calls from `stack_loaded` and
    the archives and indexes loaded per page open; pass at 51 calls for an up-to-date stack and at
    most three archives and two indexes per view.

### S4. References across the stack

#### 1. `internal/workspace/navigation/load.go`, `query.go`, `navigation_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Build` also fills a map from each global symbol without its version to the
    symbols that share it. `SymbolsAt(ix *Index, path string, line, character int) []string`;
    `UsesOf(ix *Index, commit *source.Commit, symbols []string, word string) ([]Location, bool)`:
    uses by exact symbol, then by the version-free map when there are none, each kept only if the
    text at the use equals `word`, at most `MaxReferences`; the bool says the version-free map was
    used. Tests: a symbol found across two indexes; a version bump found only through the version-free
    map; a use whose text differs is dropped.

#### 2. `internal/workspace/api/stacks.go`, `nav.go`, `apitypes/types.go`, `testdata/examples/stack_references.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_references`. `apitypes.Location` gains `SHA string
    \`json:"sha,omitempty"\`` and `Layer *LabelRun \`json:"layer,omitempty"\`` (only `Kind`,
    `Number`, `Reason` set), so `references.json` is unchanged. The response is `StackReferences
    {AtLayer apitypes.References \`json:"atLayer"\`; Above []LayerGroup \`json:"above"\`; AboveFrom
    string \`json:"aboveFrom"\`; OutOfDateAbove []int \`json:"outOfDateAbove"\`}`, `LayerGroup
    {Number int; References []apitypes.Location}`, and `AboveFrom` one of `"index"`,
    `"index_without_version"`, `"text_search"`, `"no_index_yet"`. Group 2 keeps a use only if its tip
    label is a layer above N, or unknown. The tip's archive and index load through the existing source
    store and navigation service.

#### 3. `web/src/nav/navigation.ts`, `navigation.test.ts` (Modify); `components/References.tsx`, `References.test.tsx` (Modify / Create); `views/CodeView.tsx` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a result opens at its own commit when it has one; references in two groups
    with counts per layer, the source of group 2, and the out-of-date note; the code view names its
    commit ("stack tip, head of #107") and shows the line's label.

#### 4. `docs/adr/0037-navigation-answers-from-another-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: references from the tip's index on a layer's page, checked against the tip's
    text; the version-free retry and text fallback; the trust table's new rows; quotes and narrows
    `review-workspace.md`'s "for the commit on screen" to "for the commit the result is located in".

#### 5. Experiment E5 (hand check)

*   **Proposed Changes**: a sandbox stack whose second layer bumps `package.json`'s version and whose
    third layer uses a function from the first; record whether the exact lookup misses and the
    version-free lookup finds the use.

### S5. The assistant across the stack

#### 1. `internal/workspace/gateway/gateway.go`, `gateway_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Segment.SHA`; `Call.File func(sha, path string) (string, bool)`;
    `Excerpt.SHA`; scanning and excerpt events use the segment's commit, defaulting to the question's;
    withheld items keyed by commit and path; a segment (or selection) whose whole file cannot be read
    is withheld with the reason "the whole file could not be read for the secrets scan" and logged as
    `excerpt_withheld_unreadable`. Tests: an excerpt from another commit is scanned against that
    commit's file; a credential present only there is withheld; an unreadable file withholds the
    excerpt; a segment without `SHA` behaves as today.

#### 2. `internal/workspace/assistant/assistant.go`, `tools.go`, `assistant_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Subject.Stack *StackSubject {Snapshot stackmap.Snapshot; Labels
    *stackmap.Labels; Tip func(ctx context.Context) (*source.Commit, *navigation.Index, error)}`.
    `where()` says which layer the reader is on and that excerpts name their commit; the embedded
    system prompt is unchanged. When `Stack` is set: the four reading tools gain `layer`
    (`{"type": "string", "enum": ["this", "tip"]}`, default `"this"`), and `stack_outline` and
    `layer_of` are added; when it is not, the six tools and their schemas are exactly today's, so
    `TestThereAreSixToolsAndEachSaysWhatItTakes` is unchanged and a new test covers the stack set.

#### 3. `internal/workspace/api/assistant.go`, `assistant_test.go`, `apitypes/types.go` (Modify)

*   **Type / Scope**: HTTP handler.
*   **Proposed Changes**: `Ask.Stack *AskStack \`json:"stack,omitempty"\``, `AskStack {Number int;
    Identity string}`. A question with it passes the guard; its layer's title and files come from the
    snapshot and its Compare, its description from `GetPullRequest` accepted only if the head is the
    snapshot's (else `409 stack_changed`). Excerpt events carry the segment's commit. The `question`
    log line gains `stack` and `layer`.

#### 4. `web/src/api/stream.ts`, `web/src/App.tsx`, `nav/conversation.ts`, `nav/excerpts.ts`, `components/AssistantPanel.tsx` (Modify); `AssistantPanel.test.tsx`, `conversation.test.ts` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: `stream.ts` sends the `stack` field; the conversation store moves up to
    `App.tsx`, keyed by stack (or by pull request outside a stack), so it survives layer moves and
    snapshot reloads in the tab and is still lost on a page reload, as `conversation.ts` says today;
    each excerpt shows its layer and commit and opens there.

#### 5. `docs/adr/0038-excerpts-carry-their-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: per-excerpt commits; the whole file scanned at that commit, or the excerpt
    withheld; quotes `review-workspace.md`'s "act on the commit the question is about" and ADR-0031's
    "the whole file is scanned behind any lines quoted from it", and narrows the first.

### S6. The combined view (built if the Goal 9 logs show readers use stack pages)

#### 1. `internal/workspace/source/archive.go`, `source_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: a binary or over-large entry keeps a SHA-256 of its content beside its mark,
    so two commits can be compared for it.

#### 2. `internal/workspace/stacks/files.go`, `files_test.go` (Create)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `CombinedFiles(trunkMergeBase, tip *source.Commit) []apitypes.ChangedFile`:
    paths added, removed, or whose text or content hash differs. No line comparison. Test against
    `git diff --no-renames --name-status` recorded from a local clone of a sandbox stack.

#### 3. `internal/workspace/api/stacks.go`, `testdata/examples/stack_files.json` (Modify / Create)

*   **Type / Scope**: HTTP handler.
*   **Proposed Changes**: guarded route `stack_files` (`GET .../stacks/{n}/files`), answering
    `{"files": [ChangedFile...]}`.

#### 4. `web/src/router.ts`, `router.test.ts`, `App.tsx` (Modify); `views/StackView.tsx`, `StackView.test.tsx` (Create); `web/e2e/journeys.spec.ts` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the address `/{owner}/{repo}/stack/{n}` and its place in `App.tsx`; the view
    draws the existing `DiffView` between the trunk merge base and the tip, with the combined labels
    and the stack strip; a link to it from every strip; a browser journey.

#### 5. Experiment E10 (hand check)

*   **Proposed Changes**: on a ~50 MB repository, record heap use against `Commit.Size()` with a view's
    three archives and two indexes loaded, and decide whether file text should be shared.

### Verification Plan

| Goal | Check | Where |
| --- | --- | --- |
| 1. See the stack | Stack view for every fixture state; strip rendering, including merged and "needs a rebase" | S2 `stacks_test.go`, `StackStrip.test.tsx`, browser journey |
| 2. Each layer's diff | Each fixture layer's `layerBaseSha` equals the fake's merge base; the page shows the notice when the snapshot and `pull_view` differ | S2 `stacks_test.go`, `PullView` test |
| 3. Line labels | `stackmap` table tests; E4 with `tools/stacklabelcheck` against `git blame` | S1 unit tests; S3 E4 |
| 4. References across | A function added in layer 1, called only in layer 3, found from layer 1, labelled #3, opening at the tip | S4 handler test |
| 5. Assistant across | Scripted model reaches a tip excerpt; scanned against the tip's file; tip-only credential withheld; unreadable file withheld | S5 gateway and handler tests |
| 6. Combined view | File list equals the recorded `git diff --no-renames --name-status` | S6 unit test |
| 7. 50 layers within limits | 51 calls for an up-to-date 50-layer stack; at most three archives and two indexes per view | S3 Goal 7 hand check |
| 8. Existing behaviour | Every existing test case passes with no change to its assertions; the shipped example configuration starts with stacks off; an unstacked pull request makes no new call; `pull_view.json` unchanged | Every stage; S2 `main_test.go` |
| 9. Measure | `pull_view` and `question` log lines carry `stack` and `layer`, with stacks on and off | S2 and S5 log tests |

*   **Build**: `make web build` (the web assets first, because the binary embeds them).
*   **Gate for every stage**: `make check web-test`.
*   **Browser tests**: `make web-e2e`, from S2.
*   **Hand checks**: E8 (S1), E6 and E7 (S2), E4 and Goal 7 (S3), E5 (S4), E10 (S6), each recorded in
    the sandbox results file.

--------------------------------------------------------------------------------

*Drafted with EGM*
