<!-- SPDX-License-Identifier: MIT -->
# Stacked pull requests in the review workspace

*   **Author:** adamtait
*   **Status:** Proposed
*   **Date:** 2026-11-28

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

The design keeps the workspace's existing rules: the service stores nothing, reads everything from
GitHub as the signed-in user, never writes to GitHub, and never runs the code it shows.

This document is the second half of the work. The first half was a defect in the CLI's GitHub
Action: on a stacked pull request it reviewed every pull request below as well, and posted their
findings again on each pull request above. That is fixed separately, in pull request #43, and is
described here only where the workspace depends on what was learned from it.

The concept, its two rounds of review, and measurements of GitHub's behaviour are in
[`briefs/pr-stacks-concepts_brief.md`](briefs/pr-stacks-concepts_brief.md) and
[`briefs/pr-stacks-sandbox-results.md`](briefs/pr-stacks-sandbox-results.md) ("sandbox §N"
below).

### Terms

"Base" has at least five meanings across GitHub's API and this code, so the design does not use it
alone.

| Term | Meaning |
| --- | --- |
| Stack | GitHub's native stack of pull requests in one repository, as `GET /repos/{o}/{r}/stacks/{n}` reports it. |
| Layer | One pull request in a stack, written "#N". Its position ("3 of 7") is extra information. |
| Trunk | The branch the bottom layer targets. |
| Layer head | A layer's head commit, as recorded in the snapshot. |
| Layer base commit | Where a layer's own diff starts: the commit GitHub's own diff for that pull request starts from. |
| Own change | The diff from a layer's base commit to its head. What GitHub shows on that pull request's page. |
| Tip | The head of the top open layer. It contains every open layer's changes. |
| Trunk merge base | The commit the trunk and the tip share. |
| Combined diff | The diff from the trunk merge base to the tip: the whole stack as one change. |
| Snapshot | The stack as it was when the reader opened it: the trunk, the trunk merge base, and each layer's number, state and head commit. Held by one browser tab. |
| Review page | One layer's page, read within a snapshot. |
| Up to date | A layer is up to date when it contains the head of the layer below it. A layer that is not up to date is *out of date*: the author has changed a layer below and not yet rebased this one. |
| Layer label | Which layer last changed a line: "#N", "already merged (#N)", "in the trunk", or "unknown" with the reason. |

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
*   Nothing says which layer a line came from. In a layer that is out of date, or one left behind
    by a failed rebase, lines from other layers appear as this layer's change, with no sign that
    they are.
*   The assistant answers about one commit. "What in this stack uses the type #101 adds?" has no
    answer it can reach.

The team the workspace serves writes most changes with coding agents, and agents produce long
stacks: one pull request per task, each on the last. Stacks of 50 layers have been seen.

The reviewer's alternative today is to read the stack's combined diff on GitHub, which loses the
layers, or to read each layer on GitHub and keep the rest in their head.

## Goals

Each goal names a check. The Verification Plan maps each check to a test or a hand check.

1.  **See the stack from any of its pull requests.** Opening any layer of a stack shows every layer,
    bottom to top, with its title, state (open, draft, merged), and whether it is up to date. Merged
    layers appear as "already merged". Moving to another layer keeps the reader in the workspace.
    *Checked by:* a test with a fake GitHub serving stacks shaped like sandbox stacks 3, 13 and 16
    (merged, open, and left behind by a failed rebase).
2.  **Read each layer's own diff in the workspace.** A layer's page shows the same files and lines
    GitHub's diff for that pull request shows. *Checked by:* a test that the file list equals
    GitHub's `/pulls/N/files` for each layer of the fixtures, including an out-of-date layer.
3.  **Label every changed line with the layer that last changed it.** Every line of every layer's
    own change, and of the combined diff, carries a layer label, available when the page opens, not
    only for files the reader has opened. A label is never a wrong layer: when the data does not
    settle it, the label is "unknown" with the reason. *Checked by:* comparing labels with a local
    git computation of the same stack (experiment E4): no wrong labels, and at most 2% unknown, on
    sandbox stacks 29 and 38 and a generated 50-layer stack.
4.  **Find uses across the stack.** Find-references on a layer's page also lists uses that higher
    layers add or change, grouped by the layer that added them, each opening at the commit it is
    in. *Checked by:* a test in which a function added in layer 1 is called only in layer 3, and
    find-references on layer 1 lists the call, labelled #3, opening at the tip.
5.  **Ask the assistant about the stack.** On a layer's page, the assistant answers from that
    layer's commit and can read every layer up to the tip. Every excerpt it is given names its
    commit and layer, and is scanned for secrets against the file at that commit. *Checked by:*
    tests with a scripted model: a question reaches an answer through a tip excerpt; the excerpt is
    scanned against the tip's file, not the layer's; a planted credential in a tip-only file is
    caught.
6.  **Read the whole stack as one change.** A combined view shows the diff from the trunk merge
    base to the tip, with layer labels. *Checked by:* a test that its file list equals a local git
    diff of the same commits, never GitHub's combined compare (which silently dropped about 100 of
    232 patches on a 9-layer stack, sandbox §5).
7.  **Hold a 50-layer stack within today's limits.** Opening a stack costs at most 3 GitHub calls
    per layer (measured: 2.4, sandbox §4), plus about 1 call per 100 changed files per layer for
    labels. A page never holds more than three repository archives in memory, whatever the
    number of layers. *Checked by:* call counts and peak archive count logged on a generated
    50-layer stack.
8.  **Leave existing deployments and pull requests as they are.** A configuration without the new
    stack setting starts as before and shows pages as before. A pull request outside a stack looks
    and behaves as it does today. *Checked by:* the existing workspace tests pass unchanged, and a
    test that the example configuration without the new block starts with stacks off.
9.  **Measure whether it helps.** The success measures are that reviewers answer cross-stack
    questions in the workspace, and that review time per stack falls. *Checked by:* log fields that
    tie each page view and question to its stack and layer, so both can be counted. This goal has no
    pass mark.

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
*   A store that shares file text between commits. Deferred until memory is measured (E10).
*   Stacks that are not GitHub-native: branches based on each other without `gh stack`, and GitHub
    Enterprise Server, which has no stacks today. A fallback that follows base branches may come
    later.
*   Stacks that fork into trees. GitHub's stacks are chains.

## Open Questions

The design's decisions are made (see "Decisions this plan rests on"). What remains is what only
measurement can settle. Each has a fallback in the plan, so a bad result changes a stage, not the
design.

*   **E4: are composed labels right at scale?** Pass mark: no wrong labels and at most 2% unknown
    against a local git computation, on sandbox stacks 29 and 38 and a generated 50-layer stack.
    Fallback if unknown labels exceed 2%: whole-file reads with the comparison done in the browser
    (Future Improvements). There is no fallback for a wrong label: it is a defect in the composer.
*   **E5: does a layer head's symbol match in the tip's index?** Fallback: match ignoring the
    package version, then text search at the tip, labelled.
*   **E6: does GitHub serve the archive of a commit a restack replaced?** Fallback: "this stack
    changed", with the reload.
*   **E7: does a token with exactly the workspace's four permissions read stacks?** GitHub's
    response headers say `pull_requests=read` suffices. Fallback: the sign-in page asks for one more
    permission.
*   **E10: is memory a problem?** Fallback: reuse identical file text between neighbouring commits.

## Critical User Journeys (CUJs)

### CUJ 1: Open a layer in the middle of a stack

*   **Given**: a repository with a 7-layer stack, layers #101 to #107, all open and up to date. The
    workspace has the new stack setting on.
*   **When**: the reader opens #104 from the list of pull requests.
*   **Then**: the page shows #104's own diff, as GitHub would. Above it, a stack strip lists #101 to
    #107 with titles and states, #104 marked as current. Every changed line carries a layer label,
    and #104's lines read "#104". The reader moves to #105 from the strip without leaving the
    workspace.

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
    is listed with its commit and was scanned against the file at that commit.

### CUJ 4: The author rebases the stack during the review

*   **Given**: the reader is on #104's page. The author pushes a change to #102 and rebases the layers
    above it.
*   **When**: the workspace learns that the stack on GitHub no longer matches the snapshot.
*   **Then**: within 60 seconds, or at the reader's next label, reference or question request, the
    service finds that GitHub's stack no longer matches the snapshot. The page keeps showing the
    snapshot it was opened with and shows a notice naming the layers that moved. Labels, references
    across the stack and questions pause until the reader reloads the stack. Reloading keeps the page
    and the assistant conversation.

### CUJ 5: A layer is left behind by a failed rebase

*   **Given**: #14 was squash-merged; GitHub moved #15 onto the trunk but could not rebase it because
    of a conflict (sandbox §6).
*   **When**: the reader opens #15.
*   **Then**: the strip shows #14 as merged and #15 as needing a rebase. Files that came from #14 read
    "already merged (#14)" and are collapsed, under a notice telling the reader to ask the author to
    rebase.

### CUJ 6: A layer that is out of date

*   **Given**: the author pushed a commit to #11 and did not rebase #12 (sandbox §2).
*   **When**: the reader opens #12.
*   **Then**: #12's diff matches GitHub's for #12, and the strip marks #12 as out of date with the
    layer below.

### CUJ 7: A stack the workspace cannot hold

*   **Given**: a stack longer than the configured maximum, or a deployment whose cache is too small
    for a stack page.
*   **When**: the reader opens one of its layers.
*   **Then**: the page shows that pull request as the workspace does today, with a line saying why the
    stack view is not shown. For a long stack, the strip shows the layers nearest the open one and
    says the stack was cut short.

### CUJ 8: A pull request outside any stack

*   **Given**: an ordinary pull request.
*   **When**: the reader opens it.
*   **Then**: the page is exactly today's page. No stack strip, no labels, no extra GitHub calls
    beyond today's.

## Technical Plan (Architecture)

### Decisions this plan rests on

| # | Question | Choice | Decided by |
| --- | --- | --- | --- |
| 1 | What a reader reviews | One page per layer, at today's pull request address, read within a snapshot of the stack held by the browser tab. | Author |
| 2 | Where a layer's own diff starts | Where GitHub's diff for that pull request starts: the merge base of the pull request's base commit and its head, as today's pull request page computes it. An out-of-date layer is shown as GitHub shows it, and marked out of date. | Author (Goal 2) |
| 3 | What happens when the stack changes during a review | The service checks every stack-wide request against GitHub's current stack, remembered for 15 seconds, and answers "stack changed" on a mismatch. A layer's own diff and code views are addressed by commit and keep working. | Author |
| 4 | Where layer labels are computed | In the service, from each layer's file list and patches as GitHub sends them, once per snapshot, shared by every reader of the stack. | Author |
| 5 | Which commit navigation uses | Go-to-definition at the layer's head. Find-references at the layer's head, plus uses that higher layers add, found in the tip's index by symbol. | Author |
| 6 | Which commit the assistant uses | The layer's head, with tools that read any layer up to the tip. Every excerpt carries its own commit and is scanned against the file at that commit. | Author |
| 7 | How the feature is turned on | An optional `stacks` block in the configuration. Absent means off. | Default set for the author |
| 8 | How the decisions are recorded | New ADRs from 0035, each landing with the code that first implements it. ADRs 0029 to 0034 and `review-workspace.md`, on trial in the workspace's feedback weeks, are not edited; each new ADR names in prose the clause it narrows. The stack work does not wait for the feedback weeks. | Author |

### What is new, in one picture

```text
 browser tab                                        workspace service                        GitHub
 ───────────                                        ─────────────────                        ──────
 open #104 ───── GET pulls/104 ───────────────────▶ pull_view (today) ── GET /pulls/104 ───▶ (carries "stack")
           ◀──── view + stack {number, position} ──
 no snapshot
 for stack 13 ── GET stacks/13 ───────────────────▶ stack_view ──────── GET /stacks/13 ────▶
                                                     one Compare per open layer ──────────▶ (layer base commit,
           ◀──── snapshot: trunk, trunk merge base,                                          up to date or not)
                 layers [#, state, head, layer base commit, up to date]
 keeps it in sessionStorage
 draws #104's own diff from its layer base commit and head (today's file routes, by commit)

 labels ──────── GET stacks/13/labels?layer=104 ──▶ stack guard ─────── GET /stacks/13 ────▶ (≤ once per 15 s)
                 X-Workspace-Stack: 13:<identity>    same identity? else 409 stack_changed
                                                     composer ───────── GET /pulls/N/files ─▶ (each layer, once
           ◀──── runs of lines per file, by layer    (cached per identity)                    per snapshot)

 references ──── GET stacks/13/references ────────▶ guard; symbol at the click in #104's index;
                 ?layer=104&path&line&character      its uses in the tip's index; labels
           ◀──── uses at #104, uses above by layer, each with its commit

 question ────── POST commits/<#104 head>/questions ▶ guard (when the question names the stack);
                 { stack identity, ... }              tools read #104's head and, on request, any
                                                      layer's head; gateway scans each excerpt at
           ◀──── stream; each excerpt names its commit its own commit
```

### Turning it on

A new optional block in the service's configuration:

```yaml
stacks:
  maxLayers: 50
```

*   Absent: stack support is off. `pull_view` carries no stack, the stack routes answer "not found",
    and every page is today's page. An existing configuration therefore starts and behaves as before
    after an upgrade.
*   Present: `maxLayers` is required and must be greater than zero, like every other bound in the
    configuration, because the service does not choose values that bound memory or GitHub calls.
*   At start-up, with the block present, the service checks that `limits.cacheBytes` can hold three
    archives at `limits.archiveBytes` and two indexes at `limits.indexBytes`. If it cannot, stack
    support stays off and the service logs why. It does not refuse to start: the shipped example
    configuration must keep working.
*   Rollback: an older version rejects the unknown `stacks` key, so the rollback note says to remove
    the block first.

### Finding the stack

GitHub's pull request resource carries a `stack` object when the pull request belongs to a stack:
the stack's number, its size, this pull request's position, and the trunk (sandbox §1). The
workspace already reads that resource on every open.

*   `pull_view` adds a `stack` field, `{number, position, size, trunk}`, when GitHub sent one and
    stack support is on. An unstacked pull request costs no extra call (CUJ 8).
*   When the browser has no snapshot for that stack in this tab, it asks for one.

### The snapshot

A new route, `GET /api/v1/repos/{owner}/{repo}/stacks/{n}` (`stack_view`), builds it:

1.  `GET /repos/{o}/{r}/stacks/{n}` returns every layer bottom to top with its number, title, state,
    draft flag, merge time, head commit and base commit (API notes).
2.  For each open layer, one Compare from its reference commit to its head. The reference is the
    head of the layer below. If that layer is merged, the reference is its recorded head when that
    head is still an ancestor of this layer's head (a failed rebase, sandbox §6), and the trunk
    otherwise. The answer gives:
    *   whether the layer is **up to date**: the status is `ahead` with nothing behind (sandbox §2
        showed `base.sha` cannot be relied on for this);
    *   the **layer base commit**, from a second Compare of the layer's base commit to its head only
        when the reference and the base commit differ, which happens only for out-of-date and
        merged-neighbour layers.
3.  The **trunk merge base**: one Compare of the trunk to the tip.

The response is the snapshot: the stack number, the trunk, the trunk merge base, the tip, and the
layers in order with number, title, state, draft flag, merged flag, head, layer base commit and
up-to-date state. Its **identity** is a hash of the stack number and the ordered list of (number,
state, head). The trunk's own tip is left out of the identity, so a push to the trunk does not
mark every stack changed.

The browser keeps the snapshot in `sessionStorage`, keyed by repository and stack number, as it
already keeps closed files (`web/src/nav/closed.ts`). Moving between layers in the tab reuses it.
A new tab, or a link opened fresh, takes a new one. Snapshots are not put in the address: fifty
commit hashes would add about 2 KB, and a shared link should show the stack as it is now.

Cost: one stack read, one Compare per open layer, a few more for out-of-date layers, and one for
the trunk merge base. About 2.4 calls per layer were measured for this shape (sandbox §4).

Above `stacks.maxLayers` layers, the snapshot holds the `maxLayers` layers nearest the opened one
and says how many were left out. Labels for files that layers outside the window touched are
"unknown: the stack is longer than this workspace shows".

### A layer's page

A layer's page is today's pull request page with three changes:

*   **It draws from the snapshot.** The diff is drawn between the layer base commit and the layer
    head from the snapshot, through today's file routes, which are already addressed by commit.
    Today's page reads the pull request's current head; a layer page reads the snapshot's, so every
    part of the page shows the same moment.
*   **A stack strip** lists the layers bottom to top: number, title, draft or merged, up to date or
    not, with the current layer marked. Merged layers read "already merged". A layer left behind by
    a failed rebase reads "needs a rebase", with a link to the pull request on GitHub. Each entry is
    a link to that layer's page.
*   **Layer labels** beside every changed line (next section).

If the stack cannot be read (an error, a timeout, or a cache too small for stack pages), the page
is today's page with one line saying why there is no stack view. A failure to read the stack never makes the page fail.

### The stack guard

Decision 3. Every stack-wide route (labels, cross-stack references, the combined view's file list,
and questions that use stack tools) carries the snapshot's identity in a header,
`X-Workspace-Stack: <number>:<identity>`. Before answering, the service:

1.  reads `GET /stacks/{n}` with the user's token, or uses the copy it read for that repository and
    stack within the last 15 seconds (after the request's own access check, so a remembered copy is
    only ever served to a user GitHub lets read the repository);
2.  computes the identity, and answers `409 stack_changed` if it differs, with the numbers of the
    layers whose head or state changed.

Routes addressed by commit (files, trees, search, go-to-definition, a layer's own references) are
not guarded: a commit's content never changes.

On `409 stack_changed` the browser keeps showing what it has, and shows a notice: "This stack
changed on GitHub: #102 and #104 to #107 moved. Labels, references across the stack and questions
are paused until you reload the stack." Reloading takes a new snapshot without leaving the page,
and keeps the assistant conversation: its earlier excerpts keep their commits and still open the
code they quoted.

While the tab is visible, the browser also asks a small guarded route, `GET stacks/{n}/check`,
every 60 seconds, so a reader who is only reading learns of a change too (CUJ 4). It costs at most
one GitHub call per 15 seconds per stack, however many readers have it open.

### Layer labels

Decision 4. A new package, `internal/workspace/stackmap`, standard library only, composes them.

**Input.** For each layer whose changes are not already in the trunk merge base, in order from the
bottom: its file list with patches, from `GET /repos/{o}/{r}/pulls/{N}/files` (100 files a page, up
to 3,000 files). That includes merged layers left behind by a failed rebase, which are labelled
"already merged (#N)". Merged layers whose changes reached the trunk are not read: their lines are
part of the trunk merge base, labelled "in the trunk".

**Pinning to the snapshot.** The files call is addressed by pull request number, not by commit, so
it answers for the pull request's current head. The composer therefore runs between two checks of
the stack guard: one before it starts, and one fresh read of `GET /stacks/{n}` after the last files
call. If the identity changed in between, the result is discarded and the request answers
`409 stack_changed`. Equal identities mean every layer's head is the snapshot's head, so every
files call answered for the snapshot's commits.

**Composition.** For each file, a list of labels, one per line, starts as "in the trunk" for every
line of the file at the trunk merge base. Each layer's patch is applied in order: removed lines
leave the list, added lines enter it labelled with that layer, context lines keep their labels.
After layer N, the list holds the label of every line of the file at layer N's head. Line numbers
in each patch are checked against the list as they are applied; a patch that does not fit marks the
rest of that file "unknown".

**What stays unknown, never guessed.**

| Case | Label |
| --- | --- |
| GitHub sent no patch for the file (too large, or binary) | unknown: GitHub sent no patch for this file |
| The layer's file list stopped at 3,000 files | unknown: GitHub lists at most 3,000 files per pull request |
| An out-of-date layer touched a file that a layer below it changed after it was built | unknown: #N is out of date with the layer below |
| A patch's line numbers do not fit the file as composed so far | unknown: the layers' changes to this file do not line up |
| The file is touched by a layer outside the `maxLayers` window | unknown: the stack is longer than this workspace shows |

A layer that is out of date is still labelled exactly in files no layer below it touched since it
was built, which is usually most of them.

**Output.** `GET stacks/{n}/labels?layer=N` returns, for every file in layer N's own change, runs of
lines with one label each, in the coordinates of layer N's head (the right-hand side of its diff).
`?layer=combined` returns the same at the tip, for the combined view. Runs keep the response small:
a 300-line file changed by two layers is a handful of runs.

**Cost.** One files call per 100 changed files per layer, once per snapshot. The result is held in
the service's cache, keyed by repository and snapshot identity, and charged at its size like an
archive. Every reader of the same snapshot shares it.

**The recorded rule.** `review-workspace.md` says "the service computes no diff". ADR-0036 narrows
it: "the service computes no diff of its own. It composes GitHub's patches into layer labels." The
service still never compares two texts line by line. `review-workspace.md` itself is not edited
(decision 8).

### References across the stack

Decision 5. Go-to-definition is unchanged: it runs at the layer's head, whose index covers that
layer and every layer below it.

A new guarded route, `GET stacks/{n}/references?layer=N&path&line&character`, answers in two
groups:

1.  **At #N's head**: today's find-references at the layer head.
2.  **Added or changed above**: the symbols at the clicked position in #N's index, looked up in the
    tip's index by symbol, not by position. SCIP keys a global symbol without a path
    (`navigation/load.go:166-171`), so no line mapping between commits is needed. Each use is
    checked against the tip's text, as go-to-definition already checks its targets. Uses in files
    that no layer above N touched are dropped, because those files are the same at N's head and
    at the tip, so group 1 already has them. Each remaining use carries the tip's commit and the
    layer label of its line.
The tip's index and the tip's archive load on the first such request, through the existing
navigation service and source store. The archive is what the check against the tip's text reads;
it is the third archive the start-up check allows for, and the first lookup waits for it. The tip
must be indexed by CI like any other pushed commit; GitHub's cascade rebases do start index runs
(sandbox §3). While the tip has no index yet, group 2 says so and offers the text matches at the
tip.

**When the symbol join misses (experiment E5).** scip-typescript writes a package's name and version
into each symbol. A layer that changes a `package.json` version changes the symbols of that package
between #N's head and the tip, and the lookup finds nothing. The route then retries ignoring the
version part of the symbol, and if that finds nothing either, falls back to a whole-word text search
at the tip, labelled as such. An empty result never reads "no uses above this layer".

A navigation result today carries no commit, and the page opens every result at the commit on
screen (`web/src/nav/navigation.ts:72-82`). Results gain an optional `sha`, and the page opens a
result at its own commit when it has one. The code view names the commit it shows: "stack tip,
head of #107", not only a hash.

### The assistant

Decision 6. Three changes, plus new tools.

*   **An excerpt carries its commit.** `gateway.Segment` gains `SHA`, empty meaning the question's
    commit. `Call.File` becomes `File(sha, path)`. The gateway scans the whole file behind each
    excerpt at that excerpt's own commit, as it scans the question's commit today, and stamps the
    excerpt event with it, so the reader's list of what the model saw names each commit. ADR-0038
    records this and names the clause of ADR-0031 it narrows.
*   **The question is still about the layer.** Its commit is the layer head. A selection must come
    from that commit, as today.
*   **The pull request comes from the snapshot.** On a stack page, the description and file list
    tools read the layer from the snapshot, not from a fresh `catalog.View`, so the assistant sees
    the same moment as the page.
*   **New tools**, offered only when the question names a stack:
    *   `stack_outline`: the layers with number, title, state, up to date or not, and changed-file
        count. Not their descriptions: fifty descriptions of up to 20,000 characters each would
        exceed a question's token budget.
    *   `read_file`, `search_text`, `find_references` and `list_changed_files` gain a `layer`
        argument, a layer number or "tip", defaulting to the question's layer. A file read at
        another layer comes back with that layer's commit.
    *   `layer_of`: the layer label of a range of lines.

A question that names the stack passes the stack guard. The assistant can read a layer's archive
that the page has not loaded; that load counts against the same cache and load slots as any other.

The conversation stays in the page, as today. Within a tab it is kept across a snapshot reload and
across moves between layers of the same stack, keyed by stack, instead of being lost on every move.

### The combined view

A new page address, `/{owner}/{repo}/stack/{n}`, the same path GitHub uses for a stack. It shows
the diff from the trunk merge base to the tip, with labels from `?layer=combined`.

Its file list is not GitHub's combined compare, which dropped about 100 of 232 patches without
saying so (sandbox §5). The service compares the two archives' file lists and lists the paths whose
text differs, added or removed. That compares whole files for equality and is not a line diff; the
browser draws each file's diff as today. A new guarded route, `GET stacks/{n}/files`, returns it.

### Memory

| View | Archives held | Indexes held |
| --- | --- | --- |
| A layer's page | 2: layer base commit and layer head, as a pull request page today | the layer head's |
| ...after a reference across the stack | plus the tip's, to check each use against its text (3) | plus the tip's |
| ...after the assistant or the reader opens a file at another layer | plus that commit's | — |
| The combined view | 2: trunk merge base and tip | the tip's |

No view needs more than three archives, whatever the number of layers. The start-up check under
"Turning it on" makes sure the cache can hold that.

Stack reads, Compares and files calls are small, and must not wait behind archive downloads in the
cache's two load slots (`source/cache.go:41-47`). They get their own bound, eight at once per
service, and honour GitHub's `Retry-After` on a rate limit, which `ghclient` does not read today.

A store that shares file text between commits is not built. If a measurement (E10) shows memory
pressure, the cheaper step is to reuse an identical file's text from a neighbouring commit of the
same repository at unpack time, while still charging each commit its full size.

### When GitHub does not serve an old commit (experiment E6)

A snapshot names commits that a rebase may have replaced. If GitHub stops serving the archive or the
files of such a commit, the request fails as "not found" today. For a commit that is in the
snapshot, the browser reads that as "this stack changed", shows the stack-changed notice, and offers
the reload, rather than showing "not found".

### The trust rule, extended

| Data | Source | How far it is relied on |
| --- | --- | --- |
| Stack membership, order, layer states and heads | GitHub's stacks API, read with the user's token | Trusted. Used for the strip, the snapshot and labels. |
| Each layer's file list and patches | GitHub's pull request files call | Trusted, within the snapshot check described above. |
| Uses found in the tip's index | The tip's CI-built index | Not verifiable, as today, and bounded the same way. A layer page's references can come from an index built by whoever pushed the tip, so they carry the "from the CI-built index" label and the tip's commit. |

ADR-0037 narrows the navigation rule "an index is accepted only from a run for the commit on
screen" to "for the commit the result is located in".

### Logs

*   `stack_loaded`: repository, stack, layers, merged and out-of-date counts, GitHub calls, time.
*   `stack_changed`: which route found it, which layers moved.
*   `labels_composed`: files, lines, unknown lines by reason, calls, time, bytes cached.
*   `cache_evicted`: what was dropped and its size, to see whether stack pages thrash the cache.
*   `pull_view` and `question` gain `stack` and `layer`, so review time and questions per stack can
    be counted (Goal 9).

## Alternatives Considered

Grouped by the decisions in the Technical Plan. "Rejected by author" marks a choice the author made.
Otherwise the entry says which review lens raised it and why it was not taken. The two rounds of
review are in [`briefs/`](briefs/).

### Decision 1: what a reader reviews

#### The whole stack in one session, at the tip

*   **Pros**: one archive pair (trunk merge base and tip) and one index for the whole stack; every
    reference and question answered at one commit.
*   **Cons**: the reader loses each layer's page, the thing that makes a stack readable; a line on
    a lower layer may not exist at the tip, so navigation from a layer's own diff breaks.
*   **Reason for Rejection**: Rejected by author: each pull request keeps its own page and diff.
    The tip remains the source for uses added above a layer.

#### One archive and one index per layer, or one merged index

*   **Pros**: every layer's text and symbols at hand; labels and references by direct lookup.
*   **Cons**: 51 archives for a 50-layer stack, against a cache sized for two at a time; a merged
    index has no single commit to check its positions against.
*   **Reason for Rejection**: raised in round 1; rejected by every lens. A view needs at most three
    archives, and the tip's index covers every open layer.

#### No snapshot object; stack data as a field of the pull request view

*   **Pros**: the least new code; nothing held in the browser.
*   **Cons**: moving between layers in one tab mixes moments of the stack, with labels from one and
    a diff from another.
*   **Reason for Rejection**: raised by zoom-out for a first version. Rejected by author in choosing
    a snapshot, so that every view on a page and across a tab shows the same moment.

#### The snapshot held by the service, with an id in the page

*   **Pros**: one copy, shared by every request.
*   **Cons**: the first session state in a service that stores nothing; lost when Cloud Run stops an
    idle container, after about 15 minutes.
*   **Reason for Rejection**: raised and rejected by the structural lens.

#### The snapshot in the address

*   **Pros**: a link reproduces exactly what the sender saw.
*   **Cons**: about 2 KB of commit hashes for 50 layers; a shared link would show an old stack.
*   **Reason for Rejection**: rejected by the codebase, comprehension and catalyst lenses. A link
    takes a fresh snapshot.

### Decision 2: where a layer's own diff starts

#### From the current head of the layer below

*   **Pros**: shares archives between neighbouring layers even when one is out of date.
*   **Cons**: differs from GitHub's diff for an out-of-date layer, and shows the lower layer's newer
    commits as this layer removing them.
*   **Reason for Rejection**: raised by the structural and codebase lenses. Rejected by author
    (Goal 2): a layer's diff matches GitHub's.

#### Link out to GitHub for each layer's diff

*   **Pros**: no diff drawing beyond today's.
*   **Cons**: the reader leaves the workspace, and loses labels and navigation, on every layer.
*   **Reason for Rejection**: Rejected by author: each layer's diff is drawn in the workspace.

### Decision 3: when the stack changes during a review

#### The browser detects the change; a notice that does not block

*   **Pros**: the cheapest; the reader is never interrupted.
*   **Cons**: labels and cross-stack answers rest on the browser's copy alone; a reader who ignores
    the notice reviews old commits.
*   **Reason for Rejection**: Rejected by author in favour of a check in the service.

#### The browser detects the change; the page blocks until reloaded

*   **Pros**: no one reviews an old moment by accident.
*   **Cons**: an agent-written stack is pushed often, so the reader is interrupted often, and each
    reload lost the assistant conversation.
*   **Reason for Rejection**: Rejected by author in favour of a check in the service.

#### Staleness from `base.sha` equality

*   **Pros**: no extra call: `base.sha` is on the pull request.
*   **Cons**: `base.sha` does not follow the base branch, and no rule for when GitHub refreshes it
    could be found (sandbox §2).
*   **Reason for Rejection**: raised in round 1 by the design, codebase, readiness and catalyst
    lenses; refuted by measurement. Ancestry by Compare asks the question directly.

### Decision 4: layer labels

#### Compose the labels in the browser

*   **Pros**: keeps the recorded rule "the service computes no diff" word for word; the service
    holds no label data.
*   **Cons**: every reader downloads every layer's patches, several megabytes for a large 50-layer
    stack, on every device, phones included; nothing is shared between readers.
*   **Reason for Rejection**: Rejected by author in favour of composing in the service.

#### Labels only for files the reader opens

*   **Pros**: the least work and the fewest calls.
*   **Cons**: up to 500 references can land in files nobody opened, and they could not be labelled.
*   **Reason for Rejection**: Rejected by author: every file is labelled when the page opens.

#### File-level labels as the end state

*   **Pros**: exact, from file lists alone.
*   **Cons**: does not say which layer changed a given line.
*   **Reason for Rejection**: Rejected by author: labels are per line.

#### GraphQL blame on the tip (method a)

*   **Pros**: one call per file; no composition code.
*   **Cons**: labels only in the tip's coordinates, not on a lower layer's diff; needs each layer's
    commit list; cost, limits and fine-grained token support unverified; a new GraphQL path in the
    workspace.
*   **Reason for Rejection**: raised in the concept; zoom-out preferred it for later. Not taken: a
    layer's page needs labels in that layer's coordinates.

#### Whole-file reads where GitHub sends no patch (method b)

*   **Pros**: fewer "unknown" labels for large files.
*   **Cons**: the service would compare two texts line by line, which the amended rule still
    forbids, and it reopens the second read path ADR-0030 rejected.
*   **Reason for Rejection**: removed while drafting this plan, after the author placed labels in
    the service. Those files read "unknown" with the reason. Kept as a future improvement, with the
    comparison done in the browser.

#### Labels from GitHub's combined compare

*   **Pros**: one call for the whole stack.
*   **Cons**: dropped about 100 of 232 patches on a 9-layer stack, with nothing in the response to
    say so (sandbox §5).
*   **Reason for Rejection**: refuted by measurement.

### Decision 5: navigation

#### Navigation and references always at the tip

*   **Pros**: one index.
*   **Cons**: a line on a lower layer may not exist at the tip.
*   **Reason for Rejection**: Rejected by author: go-to-definition runs at the layer head;
    references add the tip's uses.

#### Map line positions from the layer head to the tip

*   **Pros**: would let a position-based lookup run at the tip.
*   **Cons**: needs every intermediate text or patch for the file; wrong wherever a higher layer
    rewrote the line.
*   **Reason for Rejection**: raised by the readiness lens as a fallback. Not needed: global SCIP
    symbols carry no path, so the tip's index is searched by symbol.

### Decision 6: the assistant

#### The assistant at the tip, with selections moved to it

*   **Pros**: no change to the gateway or ADR-0031.
*   **Cons**: a selection from a file a higher layer rewrote must be refused; answers are about the
    tip, not the layer the reader is on.
*   **Reason for Rejection**: raised by the zoom-out, catalyst and readiness lenses. Rejected by
    author: the assistant works from the layer, and each excerpt carries its own commit.

### Decision 7 and memory

#### Required new `limits` keys

*   **Pros**: the same shape as every other bound.
*   **Cons**: every existing configuration fails to start after an upgrade; adding them and rolling
    back fails too.
*   **Reason for Rejection**: raised by the readiness lens. An optional `stacks` block instead.

#### A hard minimum `cacheBytes` that stops the service

*   **Pros**: the operator learns of the problem at once.
*   **Cons**: rejects deployments that copied the shipped example configuration.
*   **Reason for Rejection**: raised by the readiness lens. Stack support turns off instead, with a
    log line.

#### A store that shares file text between commits

*   **Pros**: three near-identical archives would cost about one plus their differences.
*   **Cons**: the cache charges each entry a size and frees it on eviction; shared text needs
    reference counting, a new cache contract and new sizing rules. Nothing measured asks for it.
*   **Reason for Rejection**: deferred by every lens until experiment E10 measures memory.

### The CLI and Action

#### A stack model in the CLI (`LayerBase`), or an ADR replacing ADR-0007

*   **Pros**: the CLI would know each layer's base explicitly.
*   **Cons**: more code than the defect needed.
*   **Reason for Rejection**: made unnecessary by pull request #43. On GitHub's test merge commit,
    the first parent is the layer's base (sandbox §7a), and that restores ADR-0007's own rule.

--------------------------------------------------------------------------------

## Non-Functional Requirements

### Security and privacy

*   **No new access path.** Every stack route is under `/api/v1/repos/{owner}/{repo}/` and passes the
    existing access check before it reads anything. The stack guard's 15-second copy of a stack is
    keyed by repository and stack number and is only consulted after that check, so it is never
    served to a user GitHub would refuse.
*   **No write call.** The stacks API's create, add and unstack endpoints are never called. The
    route-walking test that every route is read-only covers the new routes.
*   **Per-excerpt scanning.** An excerpt from another layer is scanned against the whole file at its
    own commit. A credential that exists only at the tip is caught even though the question is
    about a lower layer (Goal 5).
*   **The tip's index is untrusted.** Answers from it carry the tip's commit and the "from the
    CI-built index" label, exactly as answers from the layer's own index do.

### Performance and cost

*   **GitHub calls.** Opening a stack: about 2.4 per layer (sandbox §4). Labels: one per 100 changed
    files per layer, once per snapshot, shared by readers. Guard: at most one per 15 seconds per
    stack. A 50-layer stack with 20 files per layer opens in about 120 calls plus 50 for labels,
    against a token's 5,000 an hour.
*   **Memory.** At most three archives and two indexes per view (table under Memory). Label data
    is charged to the cache at its size.
*   **Latency.** A layer's diff needs only the snapshot and today's file routes, so it draws before
    labels arrive. Labels fill in when composed; the reader is shown "labels loading", never a blank
    gutter that could be read as "no label".

### Rollout and rollback

*   **Off by default.** Without a `stacks` block nothing changes.
*   **Turning it on** is adding the block and restarting. **Turning it off** is removing it and
    restarting.
*   **Rolling back** to a version without stack support: remove the block first, because the older
    version rejects the unknown key.
*   **Stages ship separately.** Each pull request below leaves the service working with stacks on or
    off. A stage can be reverted alone; the later stages degrade to "no labels", "no references
    above", or "no stack tools", never to an error page.

--------------------------------------------------------------------------------

### Additional Resources

*   [`briefs/pr-stacks-concepts_brief.md`](briefs/pr-stacks-concepts_brief.md): the concept after two
    rounds of review.
*   [`briefs/pr-stacks-sandbox-results.md`](briefs/pr-stacks-sandbox-results.md): GitHub's
    behaviour, measured.
*   [`briefs/pr-stacks-github-api-notes.md`](briefs/pr-stacks-github-api-notes.md): the stacks API.
*   [`briefs/pr-stacks-goldfish-findings.md`](briefs/pr-stacks-goldfish-findings.md) and
    [`briefs/pr-stacks-goldfish-findings-round2.md`](briefs/pr-stacks-goldfish-findings-round2.md):
    the raw review findings.
*   [`review-workspace.md`](review-workspace.md): the workspace this extends.
*   Pull request #43: the CLI and Action fix for stacked pull requests.
*   GitHub's documentation: "About stacked pull requests" and "REST API endpoints for stacked pull
    requests".

### Future Improvements

*   **Fewer unknown labels for large files.** Where GitHub sends no patch, read the file at the two
    commits and compare them in the browser with the diff library the page already uses
    (`@codemirror/merge`). Needs an ADR for the second read path that ADR-0030 rejected.
*   **"Removed above".** References that a higher layer deletes, by layer. Needs labels to track
    where a line went, not only which layer last changed it.
*   **Stacks that are not GitHub-native**, by following base branches, and GitHub Enterprise Server
    once it has stacks.
*   **Shared file text between commits**, if E10 shows memory pressure.
*   **Comment from the combined view**, which today has no single pull request to comment on.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Six pull requests, called S1 to S6 here so they are not confused with pull requests under review.
Each leaves `make check` green, the service working with the `stacks` block present or absent, and
an unstacked pull request exactly as today. Each ADR lands with the first code that implements it.
Each stage adds its entry under "Unreleased" in `CHANGELOG.md`.

```text
S1 plumbing ─▶ S2 snapshot, strip, guard ─▶ S3 labels ─┬─▶ S4 references across the stack
                                                       ├─▶ S5 assistant
                                                       └─▶ S6 combined view
```

S4, S5 and S6 depend on S3 (labels) and not on each other.

### S1. Plumbing: GitHub calls, configuration, the pure stack package

#### 1. `internal/ghclient/client.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:
    *   `PullRequest.Stack` already exists (pull request #43); no change to it.
    *   Add types for the stack resource: `StackResource {Number int; Open bool; Base Ref (ref
        only); PullRequests []StackPull}`, `StackPull {Number, Title, State, Draft, MergedAt *time,
        Head Ref, Base Ref}`.
    *   Read `Retry-After` on 403 and 429 rate-limit responses and expose it on the returned error
        (`RetryAfter() time.Duration`), so callers can wait and say why. Today only a 403 is
        recognised and the header is ignored.

#### 2. `internal/ghclient/stream.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**:
    *   `GetStack(ctx, repo, number) (StackResource, error)`: `GET /repos/{o}/{r}/stacks/{n}`.
    *   `CompareStatus(ctx, repo, base, head) (CompareResult, error)` with `CompareResult {Status
        string; AheadBy, BehindBy int; MergeBase string}`, requested with `per_page=1` like
        `Compare` so no patches are sent. `Compare` stays as it is for today's callers.
    *   `ListFilesWithPatches(ctx, repo, number) ([]ChangedFile, truncated bool, error)`: the
        existing paginated files call, 100 a page, reporting when it stopped at 3,000 files.
        `ChangedFile.Patch` already exists; add `Changes int` to tell an empty patch from an
        omitted one.

#### 3. `internal/ghclient/client_test.go` (Modify)

*   **Type / Scope**: Unit tests.
*   **Proposed Changes**: decoding of a stack resource shaped like sandbox stacks 3 and 13 (merged
    layers included); `CompareStatus` for `ahead`, `diverged` and `identical`; the files call's
    pagination and truncation; `Retry-After` read from 403 and 429.

#### 4. `internal/workspace/stackmap/` (Create: `stackmap.go`, `snapshot.go`, `compose.go`, tests)

*   **Type / Scope**: Go library, standard library only, no I/O.
*   **Proposed Changes**:
    *   `snapshot.go`: `Snapshot {Number int; Trunk, TrunkMergeBase, Tip string; Layers []Layer;
        Omitted int}`, `Layer {Number int; Title, State string; Draft, Merged bool; Head,
        LayerBase string; UpToDate Tristate}`. `Identity(s) string`: a hash over the number and the
        ordered (number, state, head) list. `Reference(layers, i, isAncestor)`: the commit layer i is
        measured from, by the rule in "The snapshot" (head below; a merged neighbour's head if it
        is an ancestor; else the trunk). `Window(layers, open, max)`: the `max` layers nearest the
        open one.
    *   `compose.go`: `Label {Kind (Layer | MergedBase | Trunk | Unknown); Number int; Reason
        string}`. `Compose(inputs []LayerFiles) Labels` where `LayerFiles {Number int; Merged,
        UpToDate bool; Truncated bool; Files []FilePatch}` in order from the bottom, and
        `FilePatch {Path, PreviousPath, Status string; Patch string; Omitted bool}`. For each path,
        start with "trunk" per line, apply each layer's hunks in order (removed lines leave,
        added lines enter with the layer's label, context lines keep theirs), and check each
        hunk's line numbers against the list; a mismatch turns the rest of the file unknown.
        Renames carry the list to the new path. The five unknown cases are in the Technical Plan.
    *   `Labels.ForLayer(n)` and `Labels.Tip()`: runs of `{StartLine, EndLine, Label}` per path, in
        that layer's head coordinates.
    *   Lines are counted from 1 here and converted at the API edge, as the gateway already does.

#### 5. `internal/workspace/stackmap/*_test.go` (Create)

*   **Type / Scope**: Unit tests, table-driven, with fixtures recorded from the sandbox.
*   **Proposed Changes**: identity changes when a head or state changes and not when the trunk's tip
    moves; `Reference` for up to date, out of date, merged and cascaded, and merged and left
    behind (stacks 13 and 16); `Compose` on a file changed by one layer, by three layers, renamed,
    deleted then re-added, with an omitted patch, past 3,000 files, and with an out-of-date layer;
    a hunk whose line numbers do not fit gives unknown, not a guess.

#### 6. `internal/workspace/rules_test.go` (Modify)

*   **Type / Scope**: Architecture test.
*   **Proposed Changes**: `stackmap` imports only the standard library. Today's rule checks only for
    a direct `os/exec` import; a package importing `internal/diff`, which runs git, would pass it.

#### 7. `internal/workspace/wsconfig/config.go` and `config_test.go` (Modify)

*   **Type / Scope**: Go configuration.
*   **Proposed Changes**: `Stacks *StacksConfig \`yaml:"stacks"\``, `StacksConfig {MaxLayers int}`.
    When present, `maxLayers` must be greater than zero (reported with the existing "has no
    default" message). `StacksEnabled(c) (bool, reason string)`: false when the block is absent, or
    when `cacheBytes < 3 × archiveBytes + 2 × indexBytes`, with the reason. Tests for absent,
    present, zero, and too small a cache.

#### 8. `internal/workspace/testgithub/testgithub.go` (Modify)

*   **Type / Scope**: Test fake.
*   **Proposed Changes**: `/repos/{o}/{r}/stacks/{n}`; `stack` on pull request resources; compares
    answered by any SHA pair with status, ahead and behind counts, merge base; files with patches,
    including omitted patches; a switch to change a stack between two calls (for the guard).

#### 9. `docs/adr/0035-stack-snapshot-checked-by-the-service.md` (Create) and `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: the snapshot held by the browser tab; its identity; the layer base rule
    (GitHub's); ancestry for up to date; the service's check with a 15-second copy; the optional
    `stacks` block. Index row added.

#### 10. `docs/architecture.md` (Modify)

*   **Type / Scope**: Documentation.
*   **Proposed Changes**: the package table gains `internal/workspace/stackmap` (pure: snapshot rules
    and label composition) and, from S2, `internal/workspace/stacks` (GitHub reads, the guard, the
    label cache).

### S2. The snapshot, the stack strip and the guard

#### 1. `internal/workspace/stacks/` (Create: `stacks.go`, `guard.go`, tests)

*   **Type / Scope**: Go service package.
*   **Proposed Changes**:
    *   `Load(ctx, gh, repo, number, open int, max int) (stackmap.Snapshot, error)`: the stack read,
        one `CompareStatus` per open layer from its reference, a second for the layer base commit
        only where it differs, and one for the trunk merge base. Runs the small calls through the
        small-load bound (eight at once per service).
    *   `Guard`: `Check(ctx, gh, repo, number, identity) (changed []int, err error)` with a copy per
        repository and stack held for 15 seconds; `Fresh(...)` bypasses the copy (used after label
        composition).
    *   Errors carry whether they mean "stack changed", "stack unreadable" or "rate limited, retry
        after N".

#### 2. `internal/workspace/api/apitypes/types.go` (Modify)

*   **Type / Scope**: API types.
*   **Proposed Changes**: `PullView.Stack *StackRef {Number, Position, Size int; Trunk string}`;
    `StackView {Number int; Trunk, TrunkMergeBase, Tip, Identity string; Omitted int; Layers
    []StackLayer}`; `StackLayer {Number int; Title, State string; Draft, Merged bool; HeadSHA,
    LayerBaseSHA string; UpToDate string ("yes" | "no" | "unknown")}`; `StackChanged {Layers
    []int}`; error code `stack_changed`; `StackUnavailable {Reason string}` on `PullView`.

#### 3. `internal/workspace/catalog/pulls.go` (Modify)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `View` copies `pr.Stack` into `PullView.Stack` when stacks are enabled. No
    new call.

#### 4. `internal/workspace/api/stacks.go` (Create) and `router.go` (Modify)

*   **Type / Scope**: HTTP handlers.
*   **Proposed Changes**: routes `stack_view` (`GET .../stacks/{n}?open=N`) and `stack_check` (`GET
    .../stacks/{n}/check`, guarded). A `guarded` wrapper reads `X-Workspace-Stack`, runs the guard,
    and answers `409` with `StackChanged`. With stacks disabled, both routes answer "not found".

#### 5. `internal/workspace/api/api_test.go`, `testdata/examples/stack_view.json`, `stack_changed.json` (Modify / Create)

*   **Type / Scope**: Handler tests and recorded examples.
*   **Proposed Changes**: the route walk covers the new routes (access refused, read-only); a stack
    view for the three fixture stacks; `409` when the fake's stack changes; a remembered copy is not
    served before the access check; stacks disabled gives "not found" and a `PullView` without
    `stack`.

#### 6. `cmd/workspace/serve.go` (Modify)

*   **Type / Scope**: Service wiring.
*   **Proposed Changes**: build the guard and the small-load bound; log `stacks_enabled` or
    `stacks_disabled` with the reason at start-up.

#### 7. `web/src/api/types.ts`, `client.ts`, `examples.test.ts` (Modify)

*   **Type / Scope**: Web API layer.
*   **Proposed Changes**: the new types; a client that sends `X-Workspace-Stack` on guarded calls
    and turns a `409 stack_changed` into a typed result; the new example files in the two-way check.

#### 8. `web/src/nav/stack.ts` and `stack.test.ts` (Create)

*   **Type / Scope**: Web state.
*   **Proposed Changes**: the tab's snapshots in `sessionStorage`, keyed by owner, repository and
    stack number, as `closed.ts` keeps closed files; take, reuse and replace; the 60-second check
    while the tab is visible, paused when hidden; "a commit of this snapshot was not found" read as
    "stack changed".

#### 9. `web/src/components/StackStrip.tsx` and test (Create); `web/src/views/PullView.tsx` (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the strip (number, title, draft or merged, up to date or not, current layer
    marked, links to each layer's page, "needs a rebase" with a link to GitHub); the stack-changed
    notice with a reload button that keeps the page; the "no stack view because..." line. The pull
    request page takes its head and layer base commit from the snapshot when there is one. Strip
    usable at 390 points wide.

#### 10. `docs/workspace.md` and `examples/workspace.config.yaml` (Modify)

*   **Type / Scope**: Operating guide and example.
*   **Proposed Changes**: the `stacks` block, what it costs in calls and memory, the cache check,
    the rollback note; the example sets `maxLayers: 50` with the explanation.

### S3. Layer labels

#### 1. `internal/workspace/stacks/labels.go` and test (Create)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `Labels(ctx, gh, repo, snapshot, guard) (*stackmap.Labels, error)`: check
    the guard, read `ListFilesWithPatches` for every layer whose changes are not in the trunk merge
    base, compose, then `Guard.Fresh`; discard and report "stack changed" if the identity moved.
    The result is cached in the existing cache under `NewKey(owner, repo, identity, "labels")`,
    charged at its size. Logs `labels_composed`.

#### 2. `internal/workspace/api/stacks.go`, `apitypes/types.go`, `testdata/examples/labels.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and type.
*   **Proposed Changes**: guarded route `stack_labels` (`GET .../stacks/{n}/labels?layer=N|combined`)
    returning `LayerLabels {Files []FileLabels}`, `FileLabels {Path string; Runs []LabelRun}`,
    `LabelRun {StartLine, EndLine int; Kind string; Number int; Reason string}`, lines from 0 with
    an exclusive end, as the API counts.

#### 3. `web/src/components/DiffView.tsx`, `CodePane.tsx` and tests (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a label gutter on the head side: "#N" (the current layer's own lines
    plain, others marked), "already merged (#N)", "in the trunk" left unmarked, "unknown" with its
    reason on hover; "labels loading" while the request runs; files whose lines all read "already
    merged" collapse under the failed-rebase notice (CUJ 5).

#### 4. `docs/adr/0036-layer-labels-composed-from-github-patches.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: labels composed in the service from GitHub's patches; pinned by two guard
    checks; never guessed (the five unknown cases); narrows `review-workspace.md`'s "the service
    computes no diff", named in prose.

#### 5. Experiment E4 (hand check, recorded in `docs/designs/briefs/pr-stacks-sandbox-results.md`)

*   **Type / Scope**: Measurement.
*   **Proposed Changes**: run the composer against sandbox stacks 29 and 38 and a generated
    50-layer stack, and compare every line with `git blame` limited to the stack's commits on a
    local clone. Record wrong and unknown counts and calls. Goal 3's pass mark applies.

### S4. References across the stack

#### 1. `internal/workspace/navigation/query.go` and `navigation_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `SymbolsAt(ix, path, line, character) []string` (the global symbols at a
    position, from today's `ix.at`); `UsesOf(ix, commit, symbols, filter func(path) bool)
    References` (uses by symbol, each checked against the commit's text, at most
    `MaxReferences`); `WithoutVersion(symbol) string` for the retry. Tests: a symbol found across
    two indexes; a version bump found only by the retry; a use whose text does not match is
    dropped.

#### 2. `internal/workspace/api/stacks.go`, `api/nav.go`, `apitypes/types.go`, `testdata/examples/stack_references.json` (Modify / Create)

*   **Type / Scope**: HTTP handler and types.
*   **Proposed Changes**: guarded route `stack_references`; `Location` gains `SHA string` (omitted
    when it is the request's commit) and an optional layer label (`Kind`, `Number`, `Reason`, as in
    `LabelRun`); the response has `AtLayer
    References` and `Above []LayerGroup {Number int; References}` plus the fallback label. The
    tip's index loads through `navigation.Service.Lookup`.

#### 3. `web/src/nav/navigation.ts`, `components/References.tsx`, `views/CodeView.tsx` and tests (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: a result opens at its own commit when it has one; references in two groups
    with counts per layer; the code view names its commit ("stack tip, head of #107") and shows the
    line's layer label.

#### 4. `docs/adr/0037-navigation-answers-from-another-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: references from the tip's index on a layer's page; the symbol join and its
    fallbacks; the trust rule's new rows; narrows "for the commit on screen" to "for the commit the
    result is located in", named in prose (ADR-0034 and `review-workspace.md` unedited).

### S5. The assistant across the stack

#### 1. `internal/workspace/gateway/gateway.go` and `gateway_test.go` (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Segment.SHA`; `Call.File func(sha, path string) (string, bool)`; scanning
    and excerpt events use the segment's commit, defaulting to the question's. Tests: an excerpt
    from another commit is scanned against that commit's file; a credential present only there is
    withheld; a segment without `SHA` behaves as today.

#### 2. `internal/workspace/assistant/assistant.go`, `tools.go`, `prompts/`, and tests (Modify)

*   **Type / Scope**: Go library.
*   **Proposed Changes**: `Subject.Stack *StackSubject {Snapshot; Labels; Commit func(sha)
    (*source.Commit, error); Index func(sha) (*navigation.Index, error)}`; the `layer` argument on
    the four reading tools; `stack_outline` and `layer_of`; the system prompt says which layer the
    reader is on and that excerpts name their commit. Tools are offered only when `Stack` is set.

#### 3. `internal/workspace/api/assistant.go`, `apitypes/types.go` (Modify)

*   **Type / Scope**: HTTP handler.
*   **Proposed Changes**: a question naming a stack is guarded; the layer's description and files
    come from the snapshot instead of `catalog.View`; excerpt events carry the segment's commit.

#### 4. `web/src/nav/conversation.ts`, `components/AssistantPanel.tsx` and tests (Modify)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the conversation keyed by stack within the tab, kept across layer moves and
    snapshot reloads; each excerpt shows its layer and commit and opens there.

#### 5. `docs/adr/0038-excerpts-carry-their-commit.md` (Create), `docs/adr/README.md` (Modify)

*   **Type / Scope**: ADR, Proposed.
*   **Proposed Changes**: per-excerpt commits; scanning at that commit; narrows ADR-0031's "the
    commit the question is about", named in prose (ADR-0031 unedited).

### S6. The combined view

#### 1. `internal/workspace/stacks/files.go` and test (Create)

*   **Type / Scope**: Go service.
*   **Proposed Changes**: `CombinedFiles(base, tip *source.Commit) []apitypes.ChangedFile`: paths
    added, removed, or whose kept text differs, by comparing the two commits' file maps for
    equality; marks (binary, too large) compared as marks. No line comparison.

#### 2. `internal/workspace/api/stacks.go`, `testdata/examples/stack_files.json` (Modify / Create)

*   **Type / Scope**: HTTP handler.
*   **Proposed Changes**: guarded route `stack_files` (`GET .../stacks/{n}/files`).

#### 3. `web/src/router.ts`, `views/StackView.tsx` and tests (Modify / Create)

*   **Type / Scope**: Web UI.
*   **Proposed Changes**: the address `/{owner}/{repo}/stack/{n}`; the view draws today's diff
    between the trunk merge base and the tip, with `?layer=combined` labels and the stack strip; a
    link to it from every layer's strip.

### Verification Plan

| Goal | Check | Where |
| --- | --- | --- |
| 1. See the stack | Stack view for fixture stacks 3, 13 and 16; strip rendering, including merged and "needs a rebase" | S2 handler and component tests |
| 2. Each layer's diff | File list equals the fake's `/pulls/N/files` for each fixture layer, out-of-date layer included | S2 handler test |
| 3. Line labels | `stackmap` table tests; E4 against `git blame` on stacks 29, 38 and a 50-layer stack: 0 wrong, ≤ 2% unknown | S1 unit tests; S3 hand check |
| 4. References across | A function added in layer 1, called only in layer 3, found from layer 1, labelled #3, opening at the tip | S4 handler test |
| 5. Assistant across | Scripted model reaches a tip excerpt; scanned against the tip's file; planted tip-only credential withheld | S5 gateway and handler tests |
| 6. Combined view | File list equals a local `git diff --name-status` of the same commits | S6 unit test |
| 7. 50 layers within limits | Calls and peak archives logged on a generated 50-layer stack: ≤ 3 calls per layer to open; ≤ 3 archives per view | Hand check after S3 and S6 |
| 8. Existing behaviour | All existing workspace tests unchanged; example config without `stacks` starts with stacks off; unstacked pull request makes no new call | Every stage |
| 9. Measure | `pull_view` and `question` log lines carry `stack` and `layer` | S2 and S5 log tests |

*   **Build**: `make build web`.
*   **Tests**: `make test web-test` (Go and the web application); `make web-e2e` for the strip and
    labels in a browser.
*   **Static analysis**: `make vet fmt-check staticcheck license-check adrs licenses`.
*   **Hand checks**: E4 (S3), E5 (S4), E6 and E7 (S2), E10 (after S6), each recorded in the sandbox
    results file.

--------------------------------------------------------------------------------

*Drafted with EGM*
