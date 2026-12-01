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
    settle it, the label is "unknown" with the reason. A layer's change is its whole diff, as GitHub
    shows it: the lines that diff adds are that layer's, however many commits the layer has. Where a
    line's text repeats in a file (a closing brace, a blank line), which copy is "the same" line is
    the diff's matching, which can differ from `git blame` walking the layer's commits one at a time.
    *Checked by:* experiment E4: labels compared line by line with `git blame` on a local clone, over
    a history made with one commit per layer (`stacklabelcheck -oracle layers`) where every layer is
    up to date, and over the real commits in the other states. Pass: no wrong labels; unknown lines
    at most 2% of all labelled lines per stack on stacks where every layer is up to date; in the
    out-of-date, amended, left-behind and merge-commit states, every line is either right or
    "unknown", and a line an out-of-date layer inherited from an older version of the layer below
    counts as right only if it reads "unknown". Disagreements with blame over the real commits on an
    up-to-date stack are reported, and must all be lines whose text repeats in the file.
    (Restated 2026-11-29, decision D7, after E4.)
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
    of layers. *Checked by:* `stack_loaded`'s call count, and the `archives` and `indexes` fields on
    the request lines of one page open and one reference lookup, on a generated 50-layer stack.
8.  **Leave existing deployments and pull requests as they are.** A configuration without the new
    stack setting starts as before and shows pages as before. A pull request outside a stack looks
    and behaves as it does today, with one exception, from S5 on: an assistant excerpt that names a
    file whose whole text the service does not hold (a file over the size limit, or a binary file
    named by a lookup result) is withheld instead of sent with only its own lines scanned. *Checked by:* every existing workspace test case passes with no
    change to its assertions (new cases are added beside them), and a test that the shipped example
    configuration, which has the stack block commented out, starts with stacks off.
9.  **Measure whether it helps.** The success measures are that reviewers answer cross-stack
    questions in the workspace, and that review time per stack falls. *Checked by:* log fields that
    tie each page view and question to its stack and layer; the request line already names the
    reader.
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
`catalog.View` changes in two ways:

*   **It returns the stack with the view**, always: GitHub already sent it, so this costs nothing.
    The handler adds `stack: {number, position, size, trunk}` to the response when stack support is
    on, and `stackUnavailable: {reason}` when it is off for a reason readers should see (cache too
    small; stack longer than `maxLayers`). When the block is absent, the response carries neither,
    as today, but the log line still names the stack (Goal 9).
*   **For an open stacked pull request with stack support on, it measures from the base branch, not
    `base.sha`.** Today it compares `pr.Base.SHA...head` (`catalog/pulls.go:79`), and `base.sha` can
    lag the branch it names (sandbox §2). It compares `pr.Base.Ref...head` instead: the same one
    call, resolved by GitHub to the branch's current tip, which is where GitHub's own diff starts
    (sandbox §8). A merged or closed layer keeps today's call, because its base branch may have been
    deleted. An unstacked pull request keeps today's call.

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
*   **The snapshot is checked against it**, for an open, readable layer. When the snapshot arrives,
    the page compares the snapshot's head and layer base commit for this layer with `pull_view`'s.
    Both measure from the same place (`base.ref` and the comparison point name the same branch tip),
    so they match unless GitHub moved between the two reads. On a mismatch the page reloads the
    snapshot once. If they still differ, `pull_view` is the older of the two: the page shows the
    stack-changed notice with a "reload page" action and stops checking. The code view does the same
    with the head it reads. Merged, closed and unreadable layers have no layer base commit and are not
    checked.
*   **The stack strip** lists the layers bottom to top: number, title, draft or merged, up to date or
    not, "needs a rebase" where it applies, with the current layer marked. Merged layers read
    "already merged". Each entry links to that layer's page; "needs a rebase" also links to the pull
    request on GitHub. At 390 points wide, the strip shows each layer's number and state without
    horizontal page scrolling.
*   **Moving along the stack.** Arrows either side of the layer's position ("2 of 7") lead to the
    layers below and above, merged ones included, as do `{` and `}` (`[` and `]` already move
    between files). The code view draws the same strip. A long strip scrolls itself, never the page,
    to show the current layer.
*   **The reach line**, under the strip on a layer's page only, says from the snapshot how far
    go-to-definition, find-references and questions reach from here: down to the trunk at the
    layer's head; up through the tip for references from new lines (not to names local to one file)
    and for questions, on an open, readable layer; with the out-of-date layers that the tip may lag
    named; at the layer's own commits on a merged, closed or unreadable layer; and paused or failing
    while the stack notice says so.
    It names questions only when the repository has an assistant. The code view has no reach line,
    because its lookups stay at the commit it shows.
*   **The pull request list groups each stack**, bottom to top, from the `stack` object GitHub's
    list response already carries. A stack the workspace would not show (stack support off, or more
    than `maxLayers` layers) is not grouped.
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
| A layer whose Compare was too large to read | As unreadable, with the reason "too large for GitHub's compare". |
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
    every question asked from an open layer's page. Such a question passes the stack guard and is
    offered the stack tools. The layer it is about is its pull request number; its commit must be
    that layer's snapshot head. Without the field, or from a merged or closed layer's page, the
    question is today's question.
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

Compares in flight are held outside the cache until they are stored. Each Compare's pages together
are read with a limit of one eighth of `limits.archiveBytes`, so the eight that may be in flight hold
at most one archive's worth. A Compare over the limit is not retried: it is remembered as too large,
like an over-large archive, and that layer's files read "unknown: too large for GitHub's compare".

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

A rate-limited response fails at once rather than waiting inside the request: the stack routes and
stack questions answer `503 github_rate_limited` with the number of seconds until GitHub's limit
resets, taken from `Retry-After`, or from `X-RateLimit-Reset` when that is all GitHub sent. The page
says when to try again. `pull_view`, the file routes and every other existing route keep today's
502 for a rate limit (Goal 8). `ghclient` today recognises a rate-limited 403 by its message only; it
gains a `RateLimitError` for 403 and 429 that carries the wait.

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
Named events are emitted by the `stacks` package through its own logger, as the gateway emits its
own. Request fields are set by the handlers; the request line already logs the reader's login as
`user`.

| Line or field | When | Stage |
| --- | --- | --- |
| `stacks_enabled`, `stacks_disabled` (with reason) | start-up | S2 |
| `stack_loaded` | a snapshot is built: repository, stack, layers, merged, out-of-date, left-behind and unreadable counts, GitHub calls, time | S2 |
| `stack_changed` | the guard finds a mismatch: route, layers that moved | S2 |
| `stack` and `layer` (the pull request number) on the request line | every request about a stacked pull request, stack support on or off (Goal 9) | S2 |
| `archives` and `indexes` on the request line | the archives and indexes a handler used for its answer (Goal 7) | S2 |
| `labels_composed` | labels are composed: files, lines, unknown lines by reason, bytes cached | S3 |
| `cache_evicted` | an entry is dropped, with its kind and size; outside any request | S3 |
| `withheld: "no_text"` on the gateway's existing `tool_use` line | the gateway withholds a segment whose whole file it does not hold | S5 |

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
| D7 | 2026-11-29 | What "the layer that last changed a line" means for E4 | A layer's whole diff, as GitHub shows it, checked against blame over one commit per layer (chosen over per-commit blame, under which 76 repeated lines in one layer of stack 29 match differently, and over falling back to file-level labels). Sandbox results §13. |

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Five stages, S1 to S5, each one pull request, stacked with `gh stack` in that order on top of this
design's pull request, which is itself stacked on #43. A `gh stack` stack is a chain, so S4 and S5,
which do not depend on each other's code, are still stacked one on the other. S1 starts after #43
merges; until then it is built on top of #43's branch.

Every stage:

*   leaves `make check web-test` green;
*   leaves the service working with the `stacks` block present or absent, and an unstacked pull
    request exactly as today (S5's one named exception aside, Goal 8);
*   adds its entry under "Unreleased" in `CHANGELOG.md`;
*   registers every route it adds with `Repo: true` whether stack support is on or off, so the
    existing route walk (`TestNoRouteShowsARepositoryToAUserWithoutAccess`) covers it; each stack
    handler answers "not found" when stack support is off. It adds the route's row to
    `TestTheRouteTableMarksWhatNeedsASession`, handler tests, and the response's types to
    `web/src/api/types.ts`, `client.ts` and `examples.test.ts`;
*   lands each ADR with the first code that implements it. An ADR's "Implemented by" field names the
    stage until its pull request is opened, then that pull request.

```text
S1 plumbing ─▶ S2 snapshot, strip, guard ─▶ S3 labels (E4 gate) ─▶ S4 references ─▶ S5 assistant
```

**The one coordinate rule.** Inside `stackmap` and the gateway, lines are counted from 1 and a range's
end line is included, as `gateway.Segment` counts them. At the API, lines are counted from 0 and a
range's end is excluded, as the API already counts. Only the handlers convert.

**The three families of stack types.** GitHub's shapes live in `ghclient` (`Stack`, added by #43, on a
pull request; `StackResource` and `StackPull` from the stacks API; `CompareResult`). `stackmap` has
its own plain types (`Stack`, `StackLayer`, `CompareResult`, `Snapshot`, `Layer`), because it imports
only the standard library. `stacks/convert.go` is the one place that turns the first into the second.
`apitypes` has the wire shapes (`StackRef`, `StackView`, `StackLayer`). Where a name repeats, the
package says which is meant.

### S1. Plumbing: GitHub calls, the cache, configuration, the pure stack package, fixtures

#### 1. Experiment E8, first

*   **Type / Scope**: Measurement, done by hand before item 3.
*   **Proposed Changes**: build a sandbox pair with more than 300 changed files (a branch that adds
    350 small files on `stacks/trunk`) and one with 150. Call GitHub's compare on each, with and
    without `per_page` and `page`. Record in the sandbox results whether files page, the page size,
    and where they stop. Item 3 is written to what was recorded.

#### 2. `internal/ghclient/client.go`, `client_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:

    ```go
    // GetStack reads GET /repos/{o}/{r}/stacks/{n}. A method on REST, like GetRepo,
    // not on the Client interface.
    func (c *REST) GetStack(ctx context.Context, repo Repo, number int) (StackResource, error)

    type StackResource struct {
        Number       int         `json:"number"`
        Open         bool        `json:"open"`
        Base         Ref         `json:"base"` // only Ref is set
        PullRequests []StackPull `json:"pull_requests"`
    }
    type StackPull struct {
        Number   int        `json:"number"`
        Title    string     `json:"title"`
        State    string     `json:"state"`
        Draft    bool       `json:"draft"`
        MergedAt *time.Time `json:"merged_at"`
        Head     Ref        `json:"head"`
        Base     Ref        `json:"base"`
    }

    // GetBranchTip reads GET /repos/{o}/{r}/git/ref/heads/{branch}; a "/" in the
    // branch name stays a path separator.
    func (c *REST) GetBranchTip(ctx context.Context, repo Repo, branch string) (string, error)

    // RateLimitError is returned for a 429, and for the 403 do already recognises
    // as a rate limit. errors.Is(err, ErrRateLimited) matches it, in the same way
    // statusError.Is matches its kinds (client.go:164-170).
    type RateLimitError struct{ RetryAfter time.Duration }
    var ErrRateLimited = errors.New("GitHub rate limit")
    ```

    `RetryAfter` comes from `Retry-After` (seconds or an HTTP date, as
    `internal/model/interactions.go:370-390` parses it; copied, because `ghclient` must not import
    `model`), else from `X-RateLimit-Reset` minus now, else zero. The existing message text is kept.
    Tests: a stack shaped like stack 3 (this repository) and sandbox stack 13, with each layer's
    `base`; the tip of a branch named `stacks/trunk`; `RateLimitError` from a 429 with
    `Retry-After`, from a 403 with only `X-RateLimit-Reset`, and with neither.

#### 3. `internal/ghclient/stream.go`, `stream_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:

    ```go
    // CompareFiles reads GET /repos/{o}/{r}/compare/{base}...{head} with files, paging as E8
    // recorded. base and head are full commit hashes. maxBytes bounds all pages together;
    // past it the call returns ErrCompareTooLarge (read with a limit of maxBytes+1 so that
    // overflow is reported, as navigation/fetch.go:274-285 does).
    func (c *REST) CompareFiles(ctx context.Context, repo Repo, base, head string, maxBytes int64) (CompareResult, error)

    type CompareResult struct {
        Status    string // "ahead", "behind", "identical", "diverged"
        AheadBy   int
        BehindBy  int
        MergeBase string
        Files     []ChangedFile
        Truncated bool // GitHub's file limit was reached
    }
    var ErrCompareTooLarge = errors.New("compare response too large")
    ```

    `Compare` is unchanged; its comment is corrected: `per_page=1` sends at most one file and its
    patch. Tests beside `TestCompareReturnsTheMergeBase`: each status; paging; truncation; a file
    with no patch; a response one byte over `maxBytes`.

#### 4. `internal/workspace/source/cache.go`, `source_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:
    *   `Add(key Key, value Sized)`: stores a value built elsewhere, without a load slot.
    *   Replace-on-add lives in the private `add`, which both `Add` and `run` call: if the key is
        already held, the old entry's size leaves `used` and it leaves the list before the new one is
        put in, so no stale entry stays counted. Then entries are evicted, used longest ago first,
        until `used` fits.
    *   `OnEvict func(key Key, size int64)`: an exported field, set after `NewCache`, like
        `Store.Observe`, so no existing caller changes. Evictions are collected while the lock is
        held and `OnEvict` is called after it is released.
    *   Lookups that must not load use the existing `Peek`.
    *   Tests: an added value is found by `Peek` and by `Get` without calling its loader; adding the
        same key twice leaves `used` equal to the second value's size; adding past the limit evicts
        and calls `OnEvict` outside the lock (a callback that calls `Stats` does not deadlock).

#### 5. `internal/workspace/stackmap/` (Create: `stackmap.go`, `input.go`, `planner.go`, `runs.go`, `compose.go`)

*   **Type / Scope**: Go library, standard library only, no I/O; never imports `ghclient`.
*   **Proposed Changes**:

    ```go
    // stackmap.go
    type Kind int // KindTrunk (zero), KindLayer, KindAlreadyMerged, KindUnknown
    type Reason string
    const (
        ReasonOutOfDate      Reason = "out_of_date"
        ReasonNoPatch        Reason = "no_patch"
        ReasonTooManyFiles   Reason = "too_many_files"
        ReasonTooLarge       Reason = "too_large"
        ReasonMalformedPatch Reason = "malformed_patch"
        ReasonUnreadable     Reason = "unreadable"
        ReasonClosedUnmerged Reason = "closed_unmerged"
        ReasonBrokenChain    Reason = "broken_chain" // a left-behind link whose merge base is not its start
    )
    type Label struct {
        Kind   Kind
        Number int    // the layer, for KindLayer and KindAlreadyMerged
        Reason Reason // for KindUnknown
        Layers []int  // the layers the reason names
    }

    // input.go
    type Stack struct {
        Number   int
        Trunk    string // branch name
        TrunkTip string // commit
        Layers   []StackLayer
    }
    type StackLayer struct {
        Number                       int
        Title, State, BaseRef, HeadRef, Head string
        Draft, Merged                bool
    }
    type Compare struct{ Base, Head string } // both commits; every planned Compare has files
    type CompareResult struct {
        Status            string
        AheadBy, BehindBy int
        MergeBase         string
        Files             []FilePatch
        Truncated         bool
        Failed, TooLarge  bool
    }
    type FilePatch struct{ Path, PreviousPath, Status, Patch string }

    // planner.go
    func NewPlanner(s Stack) *Planner
    func (p *Planner) Next() []Compare                  // needed and not yet given; empty when done
    func (p *Planner) Give(c Compare, r CompareResult)
    func (p *Planner) Snapshot() (Snapshot, error)      // once Next is empty
    func Identity(s Stack) string                      // hex SHA-256 of "stack <n>\n" then
                                                       // "<number> <state> <base ref> <head>\n" per layer
    type Snapshot struct {
        Number                          int
        Trunk, TrunkMergeBase, Tip, Identity string
        Layers                          []Layer
        Compares                        []PlannedCompare // every Compare the planner made
    }
    type Layer struct {
        Number                                              int
        Title, State                                        string
        Draft, Merged, LeftBehind, NeedsRebase, UpToDate, Readable bool
        Head, LayerBase                                     string
        ChangedFiles                                        int
        MovedBelow                                          []string
    }
    type Role int // RoleOwn, RoleMovedBelow, RoleProbeTrunk, RoleProbeOpen, RoleChain, RoleClosed
    type PlannedCompare struct{ Compare; Role Role; Layer int }

    // runs.go
    type Run struct{ Start, End int; Label Label } // End included
    type FileLabels struct{ Default Label; Runs []Run }

    // compose.go
    func Compose(s Snapshot, results map[Compare]CompareResult) *Labels
    type LayerLabels struct{ Default Label; Files map[string]FileLabels }
    func (l *Labels) ForLayer(n int) LayerLabels
    func (l *Labels) AtTip() LayerLabels
    func (l *Labels) Size() int64
    ```

    The planner's rules are the six under "The snapshot", in order; `Snapshot.Compares` lists every
    Compare it made, probes included. `runs.go` applies one unified-diff patch (hunk headers,
    context, removed and added lines) to a `FileLabels` and reports a malformed patch. `Compose`
    implements the composition table. Line text is never held.

#### 6. `internal/workspace/stackmap/*_test.go` (Create)

*   **Type / Scope**: Unit tests on hand-built inputs.
*   **Proposed Changes**: `planner_test.go`: every rule, with hand-built Compare results; identity
    changes with a head, a state or a base ref and not with the trunk's tip; a failed result makes
    that layer and those above unreadable; a too-large result is not asked for again. `runs_test.go`:
    a patch applied to runs (added, removed, context, two hunks, a malformed patch). `compose_test.go`:
    one layer; three layers changing one file; a rename; a delete and re-add; `copied`; no patch
    (lines added above still labelled); a truncated layer; an out-of-date layer, including files it
    did not touch; one and two left-behind layers; a broken chain link; a closed layer.

#### 7. `internal/workspace/stacks/convert.go`, `convert_test.go`, `fixtures_test.go`, `testdata/` (Create)

*   **Type / Scope**: Go package (the rest of `stacks` arrives in S2), recorded fixtures.
*   **Proposed Changes**:
    *   `convert.go`: `StackInput(r ghclient.StackResource, trunkTip string) stackmap.Stack` and
        `CompareInput(r ghclient.CompareResult, err error) stackmap.CompareResult`. The one converter,
        used by S2's `Load`, the fixture tests, `tools/recordstack` and `tools/stacklabelcheck`.
    *   `testdata/<owner>-<repo>-<stack>/` per stack, named:

        | File | Holds |
        | --- | --- |
        | `stack.json` | `GET /stacks/{n}` |
        | `trunk.json` | `GET /git/ref/heads/{trunk}` |
        | `compare/<base>...<head>.json` | each Compare the planner asked for, by commit hashes |
        | `pulls/<n>.json`, `pulls/<n>-files.json` | GitHub's own `GET /pulls/N` and `GET /pulls/N/files` |
        | `github-diff/<n>.json` | `GET /compare/{base.ref}...{head}` for each open layer: the call GitHub's own diff uses (sandbox §8) |
        | `labels.json` | the expected labels for every layer, checked by hand once |

    *   `fixtures_test.go`: for each fixture, runs the planner against the recorded Compares through
        `convert.go`; checks the expected layer states; checks, for each open layer, that the file set
        (path and status) of the planner's own Compare equals `pulls/<n>-files.json`, and that the
        layer base commit equals `github-diff/<n>.json`'s merge base (Goal 2); and checks `Compose`
        against `labels.json` (Goal 3).
    *   Stacks: `adamtait-reviewer-3`, `-29`, `-38`; sandbox `13`, `16`, `27`, `30`, and the three
        built by item 8.

#### 8. `tools/recordstack/main.go` (Create); `docs/designs/trials/make-stack-states.sh`, `record-stack-fixtures.sh`, `README.md` (Create / Modify)

*   **Type / Scope**: Go command and scripts, each with an SPDX header.
*   **Proposed Changes**:
    *   `tools/recordstack`: given a repository, a stack number and an output directory, it reads the
        stack and the trunk's tip with `ghclient` (the token from `GH_TOKEN`), runs
        `stackmap.NewPlanner` through `convert.go`, fetches and writes every Compare the planner asks
        for, then the `pulls/` and `github-diff/` files. It needs the network and is not run by `make
        check`.
    *   `make-stack-states.sh` builds, with `gh stack` on the sandbox's `stacks/trunk`, the states not
        yet there: a lower layer pushed and the layer above not restacked; three layers whose bottom
        two are merged together and both left behind, so the top layer needs a rebase; a layer closed
        without merging below an open one.
    *   `record-stack-fixtures.sh` runs `tools/recordstack` for every fixture stack.
    *   `docs/designs/trials/README.md` indexes the scripts and says what they need (`gh`, `gh stack`,
        Go).

#### 9. `internal/workspace/rules_test.go` (Modify)

*   **Type / Scope**: Architecture test.
*   **Proposed Changes**: `stackmap`'s non-test files import only the standard library: no import
    whose first path element contains a dot.

#### 10. `internal/workspace/wsconfig/config.go`, `config_test.go` (Modify)

*   **Type / Scope**: Go configuration.
*   **Proposed Changes**:

    ```go
    type StacksConfig struct {
        MaxLayers int `yaml:"maxLayers"`
    }
    // Config gains: Stacks *StacksConfig `yaml:"stacks"`
    func StacksEnabled(c Config) (enabled bool, reason string)
    ```

    A bare `stacks:` decodes to nil and means off. When present, `maxLayers` must be greater than
    zero, with the existing "has no default" message. `StacksEnabled` is false with an empty reason
    when the block is absent, and false with a reason when `cacheBytes < 3 × archiveBytes + 2 ×
    indexBytes`. Tests: absent, bare, present, zero, too small a cache, and
    `TestTheExampleConfigurationIsValid` gains `StacksEnabled(example) == false`.

#### 11. `internal/workspace/testgithub/testgithub.go` (Modify)

*   **Type / Scope**: Test fake.
*   **Proposed Changes**: routing uses `r.URL.EscapedPath()`, so branch names with `/` (escaped or not)
    reach the right handler.

    ```go
    // Pull gains: Stack *ghclient.Stack, sent as "stack".
    func (f *Fake) SetStack(owner, name string, s ghclient.StackResource)       // callable again to change it
    func (f *Fake) SetBranchTip(owner, name, branch, sha string)
    func (f *Fake) SetCompare(owner, name, base, head string, c Compare)        // base and head are commits
    func (f *Fake) SetRateLimited(retryAfter time.Duration)                     // every later call: 429 with Retry-After
    func (f *Fake) LoadFixture(owner, name, dir string) error                   // a stacks/testdata directory
    type Compare struct {
        Status            string
        AheadBy, BehindBy int
        MergeBase         string
        Files             []File // File gains Patch
        FailTimes         int    // fail with 502 this many times first
    }
    ```

    A Compare set with `SetCompare` wins over the one derived from a `Pull`'s SHAs. A request by
    branch name is resolved through `SetBranchTip` and then looked up by commits. A pair set by
    neither answers 404. Requests are already recorded and exposed through `Calls()`.

#### 12. `docs/adr/0035-stack-snapshot-checked-by-the-service.md`, `0036-layer-labels-composed-from-github-patches.md` (Create); `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADRs, Proposed, landing with `stackmap`'s planner and composer.
*   **Proposed Changes**: ADR-0035: the snapshot held by the browser and cached by the service; the
    comparison point from `base.ref` and the layer base commit (sandbox §8); the planner's rules; the
    stack guard; the optional `stacks` block. ADR-0036: labels composed from the snapshot's Compares,
    exact by chaining checked from commit hashes, "unknown" in the cases set out, never guessed;
    quotes and narrows `review-workspace.md`'s "The service computes no diff." Index rows added.

#### 13. `docs/architecture.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: the package table gains `stackmap` and `stacks`, in the table's short-name
    style.

### S2. `pull_view`, the snapshot, the stack strip and the guard

#### 1. `internal/workspace/catalog/pulls.go`, `catalog_test.go` (Modify)

*   **Type / Scope**: Go service.
*   **Proposed Changes**:

    ```go
    func View(ctx context.Context, gh GitHub, repo ghclient.Repo, number int, webBase string,
        measureFromBaseRef bool) (apitypes.PullView, *ghclient.Stack, error)
    ```

    `View` always returns `pr.Stack` (nil outside a stack). The merge base comes from
    `Compare(pr.Base.Ref, pr.Head.SHA)` when `measureFromBaseRef` is true, `pr.Stack` is not nil and
    `pr.State` is `"open"`; otherwise from today's `Compare(pr.Base.SHA, pr.Head.SHA)`. Today's three
    calls (`GetPullRequest`, `Compare`, `ListFiles`) are unchanged in number. `ghclient.Compare`
    escapes the branch name as it does today: GitHub resolved `stacks/trunk` both escaped and not
    (sandbox, 2026-11-29). Tests: an unstacked pull request makes today's calls; an open stacked one
    whose `base.sha` lags gets the merge base of its base branch's tip; a base branch named with a
    `/`; a merged stacked layer whose base branch is gone (the fake answers 404 for it) still opens,
    through today's call.

#### 2. `internal/workspace/stacks/` (Create: `stacks.go`, `guard.go`, `calls.go`, `labelsflight.go` placeholder for S3, tests)

*   **Type / Scope**: Go service package.
*   **Proposed Changes**:

    ```go
    // calls.go: a bound on concurrent GitHub calls for stacks, created once in serve.go.
    type Calls struct{ /* a buffered channel of size MaxCalls */ }
    const MaxCalls = 8

    // stacks.go
    type GitHub interface {
        GetStack(ctx context.Context, repo ghclient.Repo, number int) (ghclient.StackResource, error)
        GetBranchTip(ctx context.Context, repo ghclient.Repo, branch string) (string, error)
        CompareFiles(ctx context.Context, repo ghclient.Repo, base, head string, maxBytes int64) (ghclient.CompareResult, error)
    }
    func NewService(cache *source.Cache, calls *Calls, maxLayers int, compareBytes int64, log *obs.Logger) *Service
    func (s *Service) MaxLayers() int
    func (s *Service) Load(ctx context.Context, gh GitHub, repo ghclient.Repo, number int) (stackmap.Snapshot, error)
    func (s *Service) load(ctx context.Context, gh GitHub, repo ghclient.Repo, stack ghclient.StackResource) (stackmap.Snapshot, error)

    // guard.go
    func (s *Service) Check(ctx context.Context, gh GitHub, repo ghclient.Repo, number int, identity string) (stackmap.Snapshot, error)
    type Changed struct{ Layers []stackmap.StackLayer }      // returned as an error
    var ErrTooLong = errors.New("stack has more layers than maxLayers")
    ```

    `compareBytes` is `limits.archiveBytes / 8`. `Load` reads the stack and calls `load`, which
    refuses more than `maxLayers` layers (`ErrTooLong`), reads the trunk's tip, builds a planner, and
    loops `Next`. Each Compare is looked up with `Cache.Peek` under `NewKey(owner, repo,
    base+"..."+head, "compare")`; otherwise it is fetched through `Calls`, with one fetch in flight per
    key (a small single-flight map in `stacks`, so two concurrent loads fetch it once), retried once
    on failure but not on `ErrCompareTooLarge`, and stored with `Add` (a too-large result is stored
    too, as a failure, so it is not fetched again). The snapshot is stored under `NewKey(owner, repo,
    identity, "snapshot")` unless a layer was unreadable. Cached values are wrappers with a `Size()`
    of their patch bytes plus 256 bytes per file. `load` emits `stack_loaded`. `Check` uses a
    15-second copy per repository and stack (a map with a mutex, swept of old entries on each insert);
    on a stack longer than `maxLayers` it returns `ErrTooLong` before comparing identities; on a
    mismatch it returns `*Changed` and emits `stack_changed`; on a match it returns the cached
    snapshot or calls `load` with the stack it read.
*   **Tests** (`stacks_test.go`, `guard_test.go`, `calls_test.go`), with the fake and every recorded
    fixture: the snapshot's layers; a 15-second copy reused, then re-read, and swept; a mismatch
    returns the current layers; a too-long stack; an evicted snapshot rebuilt without re-fetching
    cached Compares; two concurrent loads fetch a Compare once; a Compare failing once, then
    succeeding; failing twice (layer unreadable, snapshot uncached); a too-large Compare not retried;
    a rate limit surfacing as `RateLimitError`; no more than eight calls in flight.

#### 3. `internal/workspace/api/apitypes/types.go` (Modify)

*   **Type / Scope**: API types; every new optional field `omitempty`, so existing recorded examples
    are unchanged.
*   **Proposed Changes**:

    ```go
    // PullView gains:
    Stack            *StackRef         `json:"stack,omitempty"`
    StackUnavailable *StackUnavailable `json:"stackUnavailable,omitempty"`

    type StackRef struct {
        Number   int    `json:"number"`
        Position int    `json:"position"`
        Size     int    `json:"size"`
        Trunk    string `json:"trunk"`
    }
    type StackUnavailable struct{ Reason string `json:"reason"` }
    type StackView struct {
        Number         int          `json:"number"`
        Trunk          string       `json:"trunk"`
        TrunkMergeBase string       `json:"trunkMergeBase,omitempty"`
        Tip            string       `json:"tip,omitempty"`
        Identity       string       `json:"identity"`
        Layers         []StackLayer `json:"layers"`
    }
    type StackLayer struct {
        Number       int    `json:"number"`
        Title        string `json:"title"`
        State        string `json:"state"`
        Draft        bool   `json:"draft"`
        Merged       bool   `json:"merged"`
        LeftBehind   bool   `json:"leftBehind"`
        NeedsRebase  bool   `json:"needsRebase"`
        UpToDate     bool   `json:"upToDate"`
        Readable     bool   `json:"readable"`
        HeadSHA      string `json:"headSha"`
        LayerBaseSHA string `json:"layerBaseSha,omitempty"`
        ChangedFiles int    `json:"changedFiles"`
    }
    type StackLayerState struct {
        Number  int    `json:"number"`
        State   string `json:"state"`
        BaseRef string `json:"baseRef"`
        HeadSHA string `json:"headSha"`
    }
    type StackChanged struct {
        Number int               `json:"number"`
        Layers []StackLayerState `json:"layers"`
    }
    type StackChangedError struct {
        Error ErrorBody    `json:"error"`
        Stack StackChanged `json:"stack"`
    }
    type RateLimitedError struct {
        Error             ErrorBody `json:"error"`
        RetryAfterSeconds int       `json:"retryAfterSeconds"`
    }
    type StackCheck struct{ Current bool `json:"current"` }
    const (
        CodeStackChanged      = "stack_changed"
        CodeStackTooLong      = "stack_too_long"
        CodeGitHubRateLimited = "github_rate_limited"
    )
    ```

#### 4. The HTTP contract for stack routes and stack questions

*   **Type / Scope**: Contract, implemented by `failStack` (item 5).
*   **Proposed Changes**:

    | Case | Status | Body |
    | --- | --- | --- |
    | Stack support off, or no such stack | 404 | today's `not_found` error |
    | `X-Workspace-Stack` (or a question's `stack` field) missing or malformed, or its stack number not the path's; `?layer=` missing or not an open layer of the stack; a question whose commit is not its layer's snapshot head | 400 | `bad_request` error |
    | The stack has more layers than `maxLayers` | 422 | `stack_too_long` error |
    | The identity does not match GitHub's stack | 409 | `StackChangedError` |
    | GitHub's rate limit | 503 | `RateLimitedError` |
    | GitHub failed or timed out | 502 / 504 | today's codes |

    Success bodies: `stack_view` a `StackView`; `stack_check` a `StackCheck` (`{"current": true}`). A
    question's errors are sent as these JSON responses before its event stream starts, as the question
    route already sends its other refusals. `pull_view` and every other existing route keep today's
    errors (Goal 8).

#### 5. `internal/workspace/api/router.go`, `pulls.go`, `stacks.go`, `assistant.go` (Modify / Create)

*   **Type / Scope**: HTTP handlers.
*   **Proposed Changes**:
    *   `router.go`: `Deps.Stacks *stacks.Service` (nil when off) and `Deps.StacksOff string` (the
        reason when off for one readers should see). Routes, always registered with `Repo: true`:
        `stack_view` (`GET /api/v1/repos/{owner}/{repo}/stacks/{n}`) and `stack_check` (`GET
        .../stacks/{n}/check`). A `guarded` wrapper parses the header and runs `Check`; `stack_check`
        goes through it, `stack_view` does not.
    *   `stacks.go` (Create): the two handlers, and `failStack`, which maps `*stacks.Changed`,
        `stacks.ErrTooLong` and `ghclient.ErrRateLimited` to the contract and otherwise calls
        today's `fail`. Used by `stack_view`, `stack_check`, `guarded`, and stack questions.
    *   `pulls.go`: `viewPull` calls `catalog.View` with `measureFromBaseRef` set to `Deps.Stacks !=
        nil`. With a stack returned: if stack support is on and its size is above
        `Deps.Stacks.MaxLayers()`, it sets `StackUnavailable` ("this stack has more layers than the
        workspace shows"); if on, `Stack`; if off with a non-empty `Deps.StacksOff`,
        `StackUnavailable` with that reason; if off without one, neither. Whenever a stack is
        returned, it sets the request's `stack` and `layer` fields.
    *   `assistant.go`: calls `catalog.View` with `measureFromBaseRef` set to `Deps.Stacks != nil`,
        the same as `viewPull`.

#### 6. `internal/workspace/obs/log.go`, `log_test.go`; `cmd/workspace/serve.go` (Modify)

*   **Type / Scope**: Logging and wiring.
*   **Proposed Changes**: `obs/log.go` gains only `Fields.SetStack(number, layer int)` and
    `Fields.SetLoads(archives, indexes int)`, written on the request line. Handlers that read a
    commit's archive or index count them and call `SetLoads`. `serve.go` builds `stacks.Service`
    (with the logger) when `wsconfig.StacksEnabled` is true, sets `Deps.StacksOff` from the reason,
    and logs `stacks_enabled` or `stacks_disabled`. `archive_fetched` is unchanged: it is logged
    outside any request.

#### 7. `internal/workspace/api/api_test.go`, `stacks_test.go`, `catalog` and `testdata/examples/` (Modify / Create)

*   **Type / Scope**: Handler tests and recorded examples.
*   **Proposed Changes**:
    *   `stacks_test.go` (Create): for every fixture, the stack view; every row of the HTTP contract; a
        remembered stack copy is not served before the access check; `pull_view` for each case of
        `stack` and `stackUnavailable` (on; too long; off with a reason; block absent, neither); the
        request line carries `stack` and `layer` with stacks on and off (Goal 9); a merged layer's
        `pull_view` carries the stack.
    *   `api_test.go`: new rows in `TestTheRouteTableMarksWhatNeedsASession`; the access walk covers
        the new routes once registered. `TestEveryRouteIsReadOnly` (Create): with stack support on,
        every route is called and the fake's `Calls()` holds only GETs.
    *   Examples (Create): `stack_view.json`, `stack_check.json`, `error_stack_changed.json`,
        `error_rate_limited.json`, `pull_view_stacked.json`. `pull_view.json` is unchanged.

#### 8. `web/src/api/types.ts`, `client.ts`, `examples.test.ts` (Modify)

*   **Type / Scope**: Web API layer.
*   **Proposed Changes**: the new types and error codes; a client that sends `X-Workspace-Stack` on
    guarded calls; two `ApiFailure` subclasses, `StackChanged` (carrying the current layers) and
    `RateLimited` (carrying the seconds), thrown as `ApiFailure` is today; the new examples in the
    two-way check.

#### 9. `web/src/nav/stack.ts`, `stack.test.ts` (Create)

*   **Type / Scope**: Web state.
*   **Proposed Changes**: the tab's snapshots in `sessionStorage`, keyed by owner, repository and
    stack number, and looked up by pull request number; take, reuse, replace; the 60-second check while
    the tab is visible, paused when hidden; which layers moved, from a `StackChanged`'s layers; a
    commit of this snapshot not found read as "stack changed"; the page check (once, then stop).

#### 10. `web/src/components/StackStrip.tsx`, `StackStrip.test.tsx` (Create); `web/src/views/PullView.tsx`, `web/src/views/CodeView.tsx` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the strip; the stack-changed notice with "reload stack" and, after a second
    mismatch, "reload page"; the rate-limit notice with its seconds; the "no stack view because..."
    line. `PullView` draws from `pull_view` at once; for an open, readable layer it compares the
    snapshot's head and layer base commit with `pull_view`'s, reloads the snapshot once on a
    difference, then shows the notice and stops. A merged or closed layer shows the strip and no
    labels. `CodeView` does the same check for its head, finding its stack through the `pull`
    parameter it already carries. Tests: match; one mismatch then match; two mismatches (notice, no
    third reload); a merged layer not checked.

#### 11. `web/e2e/journeys.spec.ts`, `web/e2e/fake-api.ts` (Modify)

*   **Type / Scope**: Browser tests.
*   **Proposed Changes**: CUJ 1 (open a middle layer, move to the next from the strip), CUJ 4 (the
    notice after a 409; reload keeps the page), CUJ 8 (a merged layer's page), CUJ 10 (no strip), and
    the strip at 390 points wide without horizontal page scrolling.

#### 12. `docs/workspace.md`, `examples/workspace.config.yaml` (Modify)

*   **Type / Scope**: Operating guide and example.
*   **Proposed Changes**: the `stacks` block; its cost (the formula) and memory; the start-up check and
    the headroom recommendation; the rollback note; the example has the block commented out with that
    explanation.

#### 13. Experiments E6 and E7

*   **Type / Scope**: Measurements, recorded in the sandbox results.
*   **Proposed Changes**: E6: in a deployed workspace, open sandbox #26, amend #25 again, and ask for
    the archive of a replaced commit (a59f31a, 018f960); record whether it is served, and confirm the
    page shows "stack changed" if not. E7: the author creates a token with exactly the four
    permissions; `GET /stacks/{n}` and the `stack` field must be readable. If E7 fails, the sign-in
    page (`web/src/views/SignIn.tsx`) and `docs/workspace.md` name the extra permission.

### S3. Layer labels

#### 1. `internal/workspace/stacks/labels.go`, `labels_test.go` (Create)

*   **Type / Scope**: Go service.
*   **Proposed Changes**:

    ```go
    func (s *Service) Labels(ctx context.Context, gh GitHub, repo ghclient.Repo, snap stackmap.Snapshot) (*stackmap.Labels, error)
    ```

    It looks the labels up with `Peek` under `NewKey(owner, repo, identity, "labels")`. Otherwise it
    joins the single composition in flight for that identity (a small single-flight map in
    `stacks`), or starts one: gather the snapshot's `Compares` with `Peek`, fetch any evicted ones
    through `Calls`, then run `stackmap.Compose` with no slot held, and store the result with `Add`.
    `Cache.Get` is not used, because its loader would hold one of the two archive load slots while
    waiting on GitHub. Emits `labels_composed`. Tests: every fixture's labels equal its `labels.json`;
    two concurrent callers compose once.

#### 2. `internal/workspace/api/stacks.go`, `api_test.go`, `stacks_test.go`, `internal/workspace/api/apitypes/types.go`, `testdata/examples/stack_labels.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_labels` (`GET .../stacks/{n}/labels?layer=N`).

    ```go
    type LayerLabels struct {
        Default LabelValue   `json:"default"`
        Files   []FileLabels `json:"files"` // sorted by path
    }
    type FileLabels struct {
        Path    string     `json:"path"`
        Default LabelValue `json:"default"`
        Runs    []LabelRun `json:"runs"`
    }
    type LabelRun struct {
        StartLine int        `json:"startLine"`
        EndLine   int        `json:"endLine"` // excluded
        Label     LabelValue `json:"label"`
    }
    type LabelValue struct {
        Kind   string `json:"kind"` // "layer", "already_merged", "trunk", "unknown"
        Number int    `json:"number,omitempty"`
        Reason string `json:"reason,omitempty"` // a stackmap.Reason
        Layers []int  `json:"layers,omitempty"`
    }
    ```

#### 3. `web/src/api/types.ts`, `client.ts`, `examples.test.ts` (Modify)

*   **Type / Scope**: Web API layer.
*   **Proposed Changes**: the label types and route.

#### 4. `web/src/components/DiffView.tsx`, `DiffView.test.tsx`, `web/src/components/CodePane.tsx` (Modify); `CodePane.test.tsx` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a label gutter on the head side, showing a line's run label, else its file's
    default, else the layer's default:

    | Label | Gutter text | Treatment |
    | --- | --- | --- |
    | The current layer | `#N` | plain |
    | Another layer | `#N` | highlighted |
    | Already merged | `already merged #N` | muted; a file whose lines are all already merged collapses under the "needs a rebase" notice |
    | Trunk | `trunk` | muted |
    | Unknown | `?` | the reason as a sentence on hover and on focus, built from its code and layers ("#26 is out of date with #25") |
    | Labels not yet arrived | `labels loading` | muted |

    No gutter cell is empty once labels arrive.

#### 5. `cmd/workspace/serve.go` (Modify)

*   **Type / Scope**: Wiring.
*   **Proposed Changes**: sets the cache's `OnEvict` to log `cache_evicted` with the entry's kind (the
    last part of its key) and size.

#### 6. `tools/stacklabelcheck/main.go`, `main_test.go` (Create), `docs/designs/trials/make-long-stack.sh` (Create), and experiment E4

*   **Type / Scope**: Go command, script, and measurement.
*   **Proposed Changes**: `stacklabelcheck`, given a fixture directory and a local clone, runs
    `stackmap.NewPlanner` and `stackmap.Compose` on the recorded responses through `convert.go`, and
    compares every labelled line with `git blame <trunk merge base>..<layer head> -- <file>`, over
    the real commits or (`-oracle layers`, Goal 3's check for up-to-date stacks) over a history made
    with one commit per layer. Each
    blamed commit maps to the layer whose own Compare range (comparison point to head) contains it;
    boundary (`^`) lines map to trunk; a line blamed to a left-behind layer M is right if it reads
    "already merged (#M)". Lines in files an out-of-date layer inherited from an older version of the
    layer below pass only as "unknown". It prints right, wrong and unknown counts per stack and state.
    `main_test.go` runs it on a small repository the test builds with git, as
    `navigation_test.go` builds its SCIP fixtures, so `make check` needs no network. E4 runs it on
    every fixture and on a 50-layer stack that `make-long-stack.sh` generates in the sandbox
    (overlapping edits to shared files in most layers). Pass mark: Goal 3's. Results recorded in the
    sandbox results.

#### 7. If E4 fails

*   **Type / Scope**: Conditional change before S3 merges.
*   **Proposed Changes**: a wrong label that cannot be fixed before S4 is due switches `Compose` to
    file-level labels: each file's default is its layer (or "unknown"), with no runs. The API and the
    gutter are unchanged, because they already show defaults. ADR-0036 is amended (it is Proposed)
    before S3 merges, and this design's Goal 3 is restated.

#### 8. Goal 7 hand check

*   **Type / Scope**: Measurement.
*   **Proposed Changes**: on the generated 50-layer stack, record `stack_loaded`'s call count and the
    `archives` and `indexes` fields on the request lines of one page open and one reference lookup;
    pass at 52 calls for an up-to-date stack and at most three archives and two indexes.

### S4. References across the stack

#### 1. Experiment E5, first

*   **Type / Scope**: Measurement, before item 2.
*   **Proposed Changes**: a sandbox stack whose second layer bumps `package.json`'s version and whose
    third layer uses a function from the first. Build both layers' indexes with the repository's
    index workflow, download the two `index.scip` artifacts, and look the function's symbol up in the
    tip's index with a scratch Go test over `navigation.Build`. Record whether the exact symbol is
    found. Item 2's version-free map is built only if it is not.

#### 2. `internal/workspace/navigation/load.go`, `query.go`, `navigation_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:

    ```go
    // GlobalSymbolsAt returns the global symbols at a position; local symbols are excluded.
    func GlobalSymbolsAt(ix *Index, path string, line, character int) []string
    // UsesOf returns uses of the symbols in another index, each kept only if the text at the use
    // equals the word at (path, line, character) in from, at most MaxReferences; truncated says
    // it stopped.
    func UsesOf(from *source.Commit, path string, line, character int, ix *Index, commit *source.Commit,
        symbols []string) (uses []Location, truncated bool)
    ```

    If E5 requires it, `Build` also fills a map from each global symbol without its version to the
    symbols that share it, and `UsesOf` falls back to it. Index fixtures are built by
    `scip-typescript` in the test, as `navigation_test.go:244` does today, from two small source
    trees in `testdata/`. Tests: a symbol found across two indexes; a local symbol never joined; a
    use whose text differs dropped; truncation; and, if built, a version bump found through the map.

#### 3. `internal/workspace/api/stacks.go`, `nav.go`, `api_test.go`, `stacks_test.go`, `internal/workspace/api/apitypes/types.go`, `testdata/examples/stack_references.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_references`
    (`GET .../stacks/{n}/references?layer=N&path&line&character`). `apitypes.Location` gains `SHA
    string` (`json:"sha,omitempty"`) and `Layer *LabelValue` (`json:"layer,omitempty"`), so
    `references.json` is unchanged.

    ```go
    type StackReferences struct {
        AtLayer        References    `json:"atLayer"`
        Above          []LayerGroup  `json:"above"`
        AboveMatches   []SearchMatch `json:"aboveMatches,omitempty"` // text matches at the tip, for "text_search" and "no_index_yet"
        AboveFrom      string        `json:"aboveFrom"`
        AboveTruncated bool          `json:"aboveTruncated,omitempty"`
        OutOfDateAbove []int         `json:"outOfDateAbove,omitempty"`
    }
    type LayerGroup struct {
        Number     int        `json:"number"` // 0 means the label is unknown
        References []Location `json:"references"`
    }
    ```

    `AboveFrom`: `"local_symbol"` when the clicked symbol is local (group 2 not offered);
    `"no_index_yet"` when the tip has no index (text matches given); `"index"` when the exact lookup
    found uses; `"index_without_version"` when only the version-free map did (if built);
    `"text_search"` when the tip has an index and neither found any (text matches given). A use is
    kept if its tip label (from `Labels.AtTip`) is a layer above N, or unknown.

#### 4. `web/src/api/types.ts`, `client.ts`, `examples.test.ts`, `web/src/nav/navigation.ts`, `navigation.test.ts`, `web/src/components/References.tsx`, `web/src/views/CodeView.tsx` (Modify); `web/src/components/References.test.tsx` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a result opens at its own commit when it has one; references in two groups
    with counts per layer, the source of the second group, and the out-of-date note; the code view
    names its commit ("stack tip, head of #107") and shows the line's label.

#### 5. `docs/adr/0037-navigation-answers-from-another-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: references from the tip's index on a layer's page, checked against the tip's
    text; local symbols excluded; the text fallback; the trust table's new rows; quotes and narrows
    `review-workspace.md`'s "for the commit on screen" to "for the commit the result is located in".

#### 6. Experiment E10, after S4

*   **Type / Scope**: Measurement.
*   **Proposed Changes**: on a ~50 MB repository, record heap use against the charged sizes with a
    view's three archives and two indexes loaded. If heap use exceeds 1.5 times the charged size,
    plan the reuse of identical file text between neighbouring commits.

### S5. The assistant across the stack

#### 1. `internal/workspace/gateway/gateway.go`, `gateway_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Segment.SHA` (empty meaning the question's commit); `Call.File func(sha, path
    string) (text string, ok bool)`; `Excerpt.SHA`, left empty when the segment has none, so
    `gateway_test.go`'s existing excerpt assertions are unchanged; scanning uses the segment's commit;
    withheld items are keyed by commit and path. A tool segment that names a path for which `File`
    returns false is withheld, with the reason "the whole file is not available to scan for secrets",
    and appears as `withheld: "no_text"` on the existing `tool_use` line. Selections are not affected:
    selections of non-text files are already refused (`assistant/assistant.go:140-144`). The test
    helper at `gateway_test.go:59` takes the new `File` signature. Tests: an excerpt from another
    commit is scanned against that commit's file; a credential present only there is withheld; a tool
    segment naming a file held only as a mark is withheld; segments with no path, and segments without
    `SHA`, behave as today.

#### 2. `internal/workspace/assistant/assistant.go`, `tools.go`, `assistant_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:

    ```go
    type StackSubject struct {
        Snapshot stackmap.Snapshot
        Labels   *stackmap.Labels
        Tip      func(ctx context.Context) (*source.Commit, *navigation.Index, error) // loads once, then cached
    }
    // Subject gains: Stack *StackSubject
    ```

    `assistant.Call` builds `File` from `Subject.Commit` and, when loaded, the tip that `Tip` cached;
    it never fetches. `where()` says which layer the reader is on and that excerpts name their commit;
    the embedded system prompt is unchanged. When `Stack` is set:
    *   `read_file`, `search_text`, `find_references` and `list_changed_files` gain `layer`, a string,
        `"this"` (default) or `"tip"`. `list_changed_files` with `"tip"` lists the top open layer's
        own change.
    *   `stack_outline` takes no arguments and returns one line per layer: `#N <title> — <state>[,
        draft][, out of date][, needs a rebase] — <changed files> files`.
    *   `layer_of` takes `{path, startLine, endLine, layer}` (`layer` as above) and returns one line
        per run: `lines A-B: #N` / `already merged #N` / `trunk` / `unknown (<reason sentence>)`.

    When `Stack` is not set, the six tools and their schemas are exactly today's, so
    `TestThereAreSixToolsAndEachSaysWhatItTakes` is unchanged, and a new test checks the stack set and
    both new tools' output.

#### 3. `internal/workspace/api/assistant.go`, `internal/workspace/api/assistant_test.go`, `internal/workspace/api/apitypes/types.go`, `testdata/examples/` (Modify)

*   **Type / Scope**: HTTP handler.
*   **Proposed Changes**: `Ask.Stack *AskStack` (`json:"stack,omitempty"`), `AskStack {Number int;
    Identity string}`. A question with it passes the guard; its layer is `body.PullNumber`, and its
    commit must be that layer's snapshot head (else 400). A merged or closed layer's question is
    today's question, without stack tools. The layer's title and files come from the snapshot and its
    Compare; its description from `GetPullRequest`, accepted only if its head is the snapshot's, else
    `409` with a `StackChangedError`. `apitypes.Excerpt.SHA` (it already exists) is filled from
    `gateway.Excerpt.SHA`, defaulting to the question's commit. The request line carries `stack` and
    `layer`. Tests: a stack question answered; 409 from the guard and from a head mismatch; 503; 400 for
    a commit that is not the layer's head; a merged layer's question without stack tools; the request
    line's fields (Goal 9).

#### 4. `web/src/api/stream.ts`, `stream.test.ts`, `types.ts`, `examples.test.ts`, `web/src/App.tsx`, `web/src/nav/conversation.ts`, `web/src/views/PullView.tsx`, `web/src/views/CodeView.tsx`, `web/src/components/AssistantPanel.tsx` (Modify); `AssistantPanel.test.tsx`, `conversation.test.ts` (Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: `stream.ts` sends the `stack` field and reads the 409, 400 and 503 before the
    stream. The conversation store moves from `PullView` and `CodeView`, which call `useConversation`
    today, up to `App.tsx`, keyed by stack (or by pull request outside a stack); `App` finds the stack
    key through `nav/stack.ts` by pull request number, and both views take the conversation as a prop.
    It survives layer moves and snapshot reloads in the tab, and is still lost on a page reload, as
    `conversation.ts` says today. Each excerpt shows its layer and commit; `nav/excerpts.ts`, which
    already keys on commit and path, is unchanged. The panel says questions are paused after a 409.

#### 5. `docs/adr/0038-excerpts-carry-their-commit.md` (Create), `docs/adr/README.md`, `docs/architecture.md` (Modify)

*   **Type / Scope**: ADR, Proposed; documentation.
*   **Proposed Changes**: ADR-0038: per-excerpt commits; the whole file scanned at that commit, or the
    tool segment withheld; quotes `review-workspace.md`'s "act on the commit the question is about"
    and ADR-0031's "the whole file is scanned behind any lines quoted from it", and narrows the first.
    `docs/architecture.md`: the assistant's tool row names the two new tools.

## Verification Plan

| Goal | Check | Created in |
| --- | --- | --- |
| 1. See the stack | Stack view for every fixture state; strip rendering, including merged and "needs a rebase" | S2 `stacks/stacks_test.go`, `api/stacks_test.go`, `StackStrip.test.tsx`, browser journeys |
| 2. Each layer's diff | The planner's file sets against GitHub's recorded `/pulls/N/files`, and layer base commits against GitHub's recorded `compare/{base.ref}...{head}`, for every fixture layer; a lagging `base.sha`; a merged layer whose base branch is gone | S1 `stacks/fixtures_test.go`; S2 `catalog_test.go` |
| 3. Line labels | Unit tests on hand-built inputs; every fixture against `labels.json`; E4 with `tools/stacklabelcheck` against `git blame` | S1 `runs_test.go`, `compose_test.go`, `fixtures_test.go`; S3 E4 |
| 4. References across | A function added in layer 1, called only in layer 3, found from layer 1, labelled #3, opening at the tip; a local symbol not joined | S4 `api/stacks_test.go`, `navigation_test.go` |
| 5. Assistant across | A scripted model reaches a tip excerpt; it is scanned against the tip's file; a tip-only credential is withheld; a tool segment naming a file with no text is withheld | S5 `gateway_test.go`, `assistant/assistant_test.go`, `api/assistant_test.go` |
| 6. (Deferred) | — | — |
| 7. 50 layers within limits | 52 calls for an up-to-date 50-layer stack; at most three archives and two indexes; at most eight calls in flight | S2 `calls_test.go`; S3 Goal 7 hand check |
| 8. Existing behaviour | Every existing test case passes with no change to its assertions; the example configuration has stacks off; an unstacked pull request makes today's calls; `pull_view.json` and `references.json` unchanged; existing routes keep today's rate-limit errors | Every stage; S1 `config_test.go`; S2 `catalog_test.go`, `api/stacks_test.go` |
| 9. Measure | The request lines of `pull_view` and `question` carry `stack` and `layer`, with stacks on and off | S2 `api/stacks_test.go`; S5 `api/assistant_test.go` |

*   **Build**: `make web build` (the web assets first, because the binary embeds them).
*   **Gate for every stage**: `make check web-test`.
*   **Browser tests**: `make web-e2e`, from S2.
*   **Hand checks**: E8 (S1, first), E6 and E7 (S2), E4 and Goal 7 (S3), E5 (S4, first), E10 (after
    S4), each recorded in the sandbox results file.

--------------------------------------------------------------------------------

*Drafted with EGM*
