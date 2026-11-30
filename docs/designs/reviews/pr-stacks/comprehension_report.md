<!-- SPDX-License-Identifier: MIT -->
# Stage 6: Comprehension Test

*   **Target:** `docs/designs/pr-stacks.md` (FeatureRange lines 1-830, DetailedRange lines 831-1185)
*   **Reviewer:** `egm-comprehension`, fresh context, no document standard, target document only
*   **Date:** 2026-11-29

# Paraphrase of the feature specification (lines 1-830)

**What this proposes.** GitHub now supports native stacks: a chain of pull requests where each
targets the branch of the one below, and the bottom one targets the trunk. The review workspace
today shows one pull request at a time, so a reviewer cannot see stack position, cannot find callers
that a higher layer adds, cannot tell which layer a line came from, and cannot ask the assistant
about the stack as a whole. Coding agents produce stacks of up to 50 layers, which makes this worse.

The design keeps one page per layer at today's address. When a reader opens a layer:

*   The browser asks for a "snapshot": the stack's layers, heads, states, up-to-date status, the
    trunk merge base and the tip. It keeps the snapshot in sessionStorage for that tab, so every view
    in the tab shows the same moment. The snapshot's identity is a hash of the stack number and each
    layer's (number, state, head).
*   A stack strip lists the layers. Each layer's own diff is drawn exactly as GitHub draws it.
*   Every changed line gets a "layer label" saying which layer last changed it. The service computes
    labels by replaying GitHub's per-pull-request patches in order. When the data does not settle a
    line, the label says "unknown" and gives the reason. A label is never a guess.
*   Find-references adds uses from higher layers, by looking the clicked symbol up by name in the
    tip's SCIP index.
*   The assistant still answers about the layer's commit. New tools let it read other layers and the
    tip. Each excerpt carries its own commit and is scanned for secrets at that commit.
*   A combined view shows the trunk merge base to the tip as one diff, with labels.

Every stack-wide request carries the snapshot identity. The service checks it against GitHub's
current stack (a cached copy is reused for up to 15 seconds) and answers 409 stack_changed on a
mismatch. The browser also polls every 60 seconds. On a change, the page pauses stack-wide features
and offers a reload. The feature is off unless an optional `stacks: {maxLayers}` config block is
present and the cache can hold three archives and two indexes. Each decision is recorded in a new
ADR (0035 to 0038), each narrowing a named clause of an older ADR.

**How the existing system works, per this document.** The workspace is a stateless service. It reads
GitHub as the signed-in user, never writes, and never runs code. Its pull request page (`pull_view`)
reads the pull request and draws diffs through file routes addressed by commit, using downloaded
repository archives held in a byte-bounded cache with two load slots. Navigation uses CI-built SCIP
indexes for the commit on screen. An assistant "gateway" scans excerpts for secrets against the
question's commit. A recorded rule says "the service computes no diff". The CLI's GitHub Action had
a stacked-PR defect, fixed separately in PR #43.

# Paraphrase of the implementation plan (lines 831-1185)

The work ships as six stages, each keeping `make check` green and working with stacks on or off.

*   **S1**: plumbing only, with no user-visible change.
    *   GitHub client: stack types, a `GetStack` call, a patchless `CompareStatus`, a paginated
        files-with-patches call that reports truncation at 3,000 files, and `Retry-After` handling.
    *   A pure, standard-library-only `stackmap` package: the snapshot type, identity, the
        reference-commit rule, the layer window, and the label composer.
    *   An architecture test that keeps `stackmap` pure, the `stacks` config block with a cache-size
        check, fake-GitHub support for stacks, ADR-0035, and an architecture doc entry.
*   **S2**: a `stacks` service package (`Load` builds the snapshot, `Guard` checks identity using
    the 15-second copy, `Fresh` bypasses the copy), the API types, `pull_view` gaining `stack`, the
    `stack_view` and `stack_check` routes, a guarded wrapper, start-up logging, a browser snapshot
    store with the 60-second poll, the stack strip and change notice, and operator docs.
*   **S3**: label composition in the service, wrapped by two guard checks and cached by identity. A
    guarded `labels` route, a label gutter in the diff and code views, ADR-0036, and experiment E4,
    which compares labels with `git blame`.
*   **S4**: symbol lookup across indexes with a retry that ignores the package version, a guarded
    `stack_references` route, results that carry their own commit, a two-group references UI, and
    ADR-0037.
*   **S5**: per-segment commits in the gateway, a stack subject with layer-aware tools for the
    assistant, guarded stack questions, a conversation kept per stack within the tab, and ADR-0038.
*   **S6**: a combined file list built by comparing two archives' file maps for equality, a guarded
    `stack_files` route, and a new `/stack/{n}` page.

S4, S5 and S6 each depend only on S3. A verification table maps each of the nine goals to tests or
hand checks.

# Findings

**CO-01 (Major)**: lines 337-338, 374-380, 385-387, 560, 958, 971.
*   **Problem:** the 409 response is said to include "the numbers of the layers whose head or state
    changed", and the browser's notice names them ("#102 and #104 to #107 moved"). But the request
    carries only `<number>:<identity>`, and the identity is a hash. The service stores nothing. From
    a hash alone it can tell that something changed, but not which layers changed. As written, this
    cannot work.
*   **Fix:** say how the changed layers are found. Either the browser sends its (number, state, head)
    list, or the 409 returns the current layers and the browser compares them with its snapshot.

**CO-02 (Major)**: lines 272-284, 399-403, 432-439, 491-493, 1034-1037, 1118-1127.
*   **Problem:** the labels, references and question routes need snapshot contents, not just its
    identity: the layer list; which merged layers were "left behind" and which reached the trunk;
    the trunk merge base and the tip; each layer's description and file list ("from the snapshot
    instead of `catalog.View`"). `Labels(ctx, gh, repo, snapshot, guard)` takes a snapshot, but the
    service stores nothing and the request carries only the hash. The document never says how a
    handler gets the snapshot. Does the browser send it? Does the service rebuild it with the
    Compares again? If it rebuilds, the cost model in Goal 7 and line 437 ("one files call per 100
    files") leaves those calls out.
*   **Fix:** add a short "how a stack-wide route gets the snapshot" paragraph, show it in the picture
    at lines 259-285, and update the call counts.

**CO-03 (Major)**: line 49 vs line 54; also lines 449-461 and 510-517.
*   **Problem:** "Tip" is defined as the head of the top open layer that "contains every open
    layer's changes". "Out of date" is defined as a layer below having changed without this one
    being rebased. In an out-of-date stack, the tip does not contain the newer commits of lower
    layers. References above (looked up only in the tip's index) and the combined view (trunk merge
    base to tip) then silently miss them. Nothing explains what either feature does in that case.
*   **Fix:** qualify the Tip definition ("when every layer is up to date"). State how references
    above and the combined view behave, and how they are labelled, when a layer is out of date.

**CO-04 (Major)**: lines 47, 249, 322-332, 884-888.
*   **Problem:** in step 2, the layer base commit comes "from a second Compare ... only when the
    reference and the base commit differ". The common case, where they are equal, is never stated;
    presumably the layer base commit is then the merge base returned by the first Compare, but the
    reader has to infer it. The text uses both "the layer's base commit" (GitHub's `base.sha`) and
    "layer base commit" (a defined term with a different meaning), the "base" ambiguity the Terms
    section promises to avoid. The reference rule says "the head of the layer below", but the bottom
    layer has none.
*   **Fix:** rename GitHub's value (for example "the pull request's recorded base SHA"), and give the
    full rule in one place, including the equal case and the bottom layer (presumably the trunk).

**CO-05 (Major)**: lines 114-117, 301-303, 498-500, 521-529, 783.
*   **Problem:** "No view needs more than three archives" and "at most three archives and two indexes
    per view" conflict with the Memory table. After a cross-stack reference (3 archives), the row
    "...after the assistant or the reader opens a file at another layer: plus that commit's" makes 4.
    The assistant's `find_references` with a `layer` argument needs that layer's index, a third
    index, while the start-up check sizes for two. "Per view" versus a service-wide cache shared by
    concurrent readers is not explained.
*   **Fix:** either say that loading another layer evicts something, or restate the bound and the
    start-up check, and say whether the bound is per view or per service.

**CO-06 (Major)**: lines 226-233 vs lines 349-351 (and line 889).
*   **Problem:** CUJ 7 says that for a stack longer than the maximum, "the page shows that pull
    request as the workspace does today, with a line saying why the stack view is not shown", then
    also that "the strip shows the layers nearest the open one". The snapshot section describes only
    the windowed behaviour. What "tip" and the combined view mean when the top layer is outside the
    window is unclear.
*   **Fix:** separate the long-stack case (windowed strip) from the cache-too-small case (today's
    page), and define tip, trunk merge base and the combined view under a window.

**CO-07 (Major)**: lines 412-417, 425, 891-898.
*   **Problem:** the label list "starts as 'in the trunk' for every line of the file at the trunk
    merge base", but the composer reads only patches, which do not give a file's total line count.
    Hunk line numbers are "checked against the list", but the list holds labels, not text; what makes
    a hunk "not fit" is undefined. The unknown case "an out-of-date layer touched a file that a layer
    below it changed after it was built" needs to know which lower-layer changes postdate the layer's
    base, but the composer's inputs (`LayerFiles {Number, Merged, UpToDate, Truncated, Files}`) carry
    nothing that says so. These steps underpin the "never a wrong label" guarantee, and a reader
    cannot follow how it holds.
*   **Fix:** say what the list stores (labels with implicit runs for unseen regions?), what the fit
    check compares, and what extra input (for example per-file Compare results) identifies the
    out-of-date case.

**CO-08 (Major)**: lines 405-410 vs lines 328-329 and 645-651.
*   **Problem:** pinning claims "equal identities mean ... every files call answered for the
    snapshot's commits". The identity covers only (number, state, head). The document says GitHub
    refreshes `base.sha` unpredictably (sandbox §2), and a pull request's files diff starts from its
    base. A base change with the head unchanged would change the patches without changing the
    identity, so the conclusion does not follow.
*   **Fix:** include the layer base commit in the identity, or explain why a base refresh cannot
    change the files response.

**CO-09 (Major)**: lines 281-282, 494, 503, 1121, 1126.
*   **Problem:** "A question that names the stack" / "when the question names a stack" is undefined.
    It could mean the browser always sends the stack identity on a stack page, the reader's text
    mentions the stack, or a toggle. The phrase decides whether the stack tools are offered and
    whether the guard runs.
*   **Fix:** define it as a request field and state when the browser sets it.

**CO-10 (Major)**: lines 100-103, 455-461, 1087-1088.
*   **Problem:** the "Added or changed above" group drops only uses in files no higher layer touched.
    A use in a touched file, on a line no higher layer changed, survives; its label would be "#N", a
    lower layer, or "in the trunk", and it is also in group 1. The response groups uses by layer
    (`Above []LayerGroup {Number}`), so which group such a use goes in, and whether it appears twice,
    is unclear. Goal 4's "opening at the commit it is in" reads like the adding layer's head, while
    lines 461 and 103 say the tip.
*   **Fix:** filter group 2 by the line's label (keep only labels above N), or state the
    de-duplication rule, and reword Goal 4 to "opening at the tip".

**CO-11 (Major)**: lines 210-217, 325-326, 362-363, 400-402, 884-886, 969-971.
*   **Problem:** "left behind by a failed rebase" is applied both to the merged layer (#14, line 401)
    and to the open layer above it (#15, CUJ 5 and line 362). The strip's "needs a rebase" state has
    no field in `Snapshot.Layer` or `StackLayer` and no derivation rule, and it is never said whether
    "needs a rebase" counts as "out of date".
*   **Fix:** one term per layer; add the field, or state how the strip derives it (for example, "the
    merged neighbour's head is an ancestor").

**CO-12 (Major)**: lines 255, 441-444, 475-478, 484-488, 546-555, 687-688, 752-757, 821, 1103, 1139.
*   **Problem:** the existing system is assumed rather than described. Rationales depend on ADR text
    that is never quoted: ADR-0007's "own rule" (the reason to reject a CLI stack model), ADR-0030's
    rejected "second read path" (the reason to reject whole-file reads), ADR-0031's clause, and the
    navigation rule's source (line 554 names no ADR; line 1103 implies ADR-0034). "The trust rule",
    "the 'from the CI-built index' label", "the gateway", "the source store", "the navigation
    service", "`catalog.View`" and "the workspace's feedback weeks" are used without definition. How
    CI produces and delivers an index for a commit (needed for "the tip must be indexed by CI like any
    other pushed commit") is never explained.
*   **Fix:** add a short "Existing system" section that quotes each ADR clause narrowed or relied on,
    states the current trust rule, and says in one sentence each what the gateway, the index
    pipeline and the feedback weeks are.

**CO-13 (Major)**: lines 91-93, 357-360, 1020, 1167.
*   **Problem:** where a layer page's file list comes from is not stated. The diff is drawn "through
    today's file routes" from snapshot commits. Goal 2 checks the list against GitHub's
    `/pulls/N/files`, which answers for the current head. If the list comes from that call, it breaks
    "every part of the page shows the same moment". If it comes from comparing archives (as the
    combined view does), the document should say so.
*   **Fix:** state the source of the file list and how it is pinned to the snapshot.

**CO-14 (Nit)**: lines 568-570, 588, 596, 604, 610, 620, 650, 681, 714, 724, 734, 740, 748, 809, 1185,
254.
*   **Problem:** "review lens", "structural / codebase / comprehension / catalyst / readiness /
    zoom-out lenses", "round 1", "Goldfish", "EGM" and "Default set for the author" (Decision 7) are
    undefined.
*   **Fix:** one sentence on the review process and its lenses; reword Decision 7's "Decided by".

**CO-15 (Nit)**: lines 33-34, 89-90, 98-99, 323, 1166-1168.
*   **Problem:** "sandbox §N", "sandbox stacks 3, 13, 16, 29, 38" and "(API notes)" point to an
    external file. The shapes of stacks 29 and 38 are never described, and "(API notes)" is resolved
    only in the resource list at line 808.
*   **Fix:** one line per fixture stack's shape; expand "(API notes)" inline.

**CO-16 (Nit)**: line 204 vs lines 391-393.
*   **Problem:** CUJ 4 promises detection "within 60 seconds". A 60-second poll answered from a copy
    up to 15 seconds old can take up to about 75 seconds.
*   **Fix:** state the true bound.

**CO-17 (Nit)**: lines 886, 970.
*   **Problem:** `UpToDate Tristate` / "unknown" is introduced, but no text says when up-to-date is
    unknown (merged layers? the bottom layer? a failed Compare?).
*   **Fix:** define the unknown case.

**CO-18 (Nit)**: lines 559-564 vs lines 997, 1038, 1174.
*   **Problem:** `stack_loaded`, `stack_changed`, `cache_evicted`, and the `stack`/`layer` fields on
    `pull_view` and `question`, are not assigned to any stage's file list, while the verification
    table expects S2 and S5 log tests.
*   **Fix:** add them to the relevant stage items.

**CO-19 (Nit)**: lines 324-326, 888-890, 954, 982.
*   **Problem:** "Reference" means both the commit a layer is measured from and find-references
    results. The `open` parameter (the opened layer) collides with the open state and with
    `StackResource.Open`.
*   **Fix:** rename, for example "comparison point" and `current`.

**CO-20 (Nit)**: lines 26-29, 852.
*   **Problem:** S1 relies on `PullRequest.Stack` "already exists (pull request #43)", but the
    Overview says only that #43 is "fixed separately". Whether #43 must merge first is not stated.
*   **Fix:** state that #43 is a prerequisite.

**CO-21 (Nit)**: lines 104-105, 283, 498-500.
*   **Problem:** Goal 5 says the assistant "can read every layer up to the tip"; the diagram says "any
    layer's head". The `layer` argument's handling of merged layers and layers outside the window is
    not stated.
*   **Fix:** make the range explicit.

**CO-22 (Nit)**: line 891.
*   **Problem:** the label kind `MergedBase` does not match the user-facing term "already merged
    (#N)".
*   **Fix:** rename it `AlreadyMerged`, or note the mapping.

**CO-23 (Nit)**: lines 1087-1088.
*   **Problem:** a line break splits "`AtLayer References`", which garbles the response shape.
*   **Fix:** rejoin the line.

**Totals:** 0 Blocker, 13 Major, 10 Nit.
