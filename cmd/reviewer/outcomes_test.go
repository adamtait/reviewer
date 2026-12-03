// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/reporters"
	"github.com/adamtait/reviewer/internal/risk"
)

// fakeOutcomes stands in for the GitHub reads outcomes makes. Anything not set
// answers empty.
type fakeOutcomes struct {
	// fakeRisk answers what a risk recomputation reads at a merge base. Nil
	// unless a test recomputes, so a read nobody expected panics.
	*fakeRisk
	prs           []ghclient.PullRequest
	files         map[int][]ghclient.ChangedFile
	reviews       map[int][]ghclient.Review
	comments      map[int][]ghclient.ReviewComment
	issueComments map[int][]ghclient.IssueComment
	timeline      map[int][]ghclient.TimelineEvent
	// compare is keyed "base...head".
	compare map[string][]ghclient.ChangedFile
	// mergeBase and mergeBaseErr are keyed "base...head". A merge base not
	// set is the base itself, as it is for a branch up to date with it.
	mergeBase    map[string]string
	mergeBaseErr map[string]error
	// blame and blameErr are keyed "sha:path". A blame asked for and in
	// neither fails, so an unexpected one shows up as not-checked.
	blame    map[string][]ghclient.BlameRange
	blameErr map[string]error
	// pulls maps a commit to the pull requests GitHub associates with it. A
	// commit not set has none, as one pushed straight to the branch does.
	pulls map[string][]int
	// commits are each pull request's commits, oldest first.
	commits map[int][]ghclient.PullCommit
	// checkRuns and statuses are keyed by commit; ciErr makes both fail.
	checkRuns map[string][]ghclient.CheckRun
	statuses  map[string]ghclient.CombinedStatus
	ciErr     error
	// failFilesOf makes reading that pull request's files fail with failErr.
	failFilesOf int
	failErr     error
	// compared, mergeBases, blamed and looked record every comparison,
	// merge base, blame and commit lookup asked for.
	compared   []string
	mergeBases []string
	blamed     []string
	looked     []string
}

func (f *fakeOutcomes) ListPullRequestCommits(_ context.Context, _ ghclient.Repo, n int) ([]ghclient.PullCommit, bool, error) {
	return f.commits[n], false, nil
}
func (f *fakeOutcomes) ListCheckRuns(_ context.Context, _ ghclient.Repo, sha string) ([]ghclient.CheckRun, bool, error) {
	return f.checkRuns[sha], false, f.ciErr
}
func (f *fakeOutcomes) GetCombinedStatus(_ context.Context, _ ghclient.Repo, sha string) (ghclient.CombinedStatus, error) {
	return f.statuses[sha], f.ciErr
}
func (f *fakeOutcomes) ListPullRequestsUpdatedSince(context.Context, ghclient.Repo, time.Time) ([]ghclient.PullRequest, error) {
	return f.prs, nil
}
func (f *fakeOutcomes) ListFiles(_ context.Context, _ ghclient.Repo, n int) ([]ghclient.ChangedFile, error) {
	if n == f.failFilesOf {
		return nil, f.failErr
	}
	return f.files[n], nil
}
func (f *fakeOutcomes) ListReviews(_ context.Context, _ ghclient.Repo, n int) ([]ghclient.Review, error) {
	return f.reviews[n], nil
}
func (f *fakeOutcomes) ListReviewComments(_ context.Context, _ ghclient.Repo, n int) ([]ghclient.ReviewComment, error) {
	return f.comments[n], nil
}
func (f *fakeOutcomes) ListIssueComments(_ context.Context, _ ghclient.Repo, n int) ([]ghclient.IssueComment, error) {
	return f.issueComments[n], nil
}
func (f *fakeOutcomes) ListTimelineEvents(_ context.Context, _ ghclient.Repo, n int) ([]ghclient.TimelineEvent, error) {
	return f.timeline[n], nil
}
func (f *fakeOutcomes) CompareFiles(_ context.Context, _ ghclient.Repo, base, head string, _ int64) (ghclient.CompareResult, error) {
	key := base + "..." + head
	f.compared = append(f.compared, key)
	files, ok := f.compare[key]
	if !ok {
		return ghclient.CompareResult{}, fmt.Errorf("%w (unexpected comparison %s)", ghclient.ErrNotFound, key)
	}
	return ghclient.CompareResult{Files: files, Truncated: len(files) >= ghclient.CompareFileLimit}, nil
}
func (f *fakeOutcomes) Compare(_ context.Context, _ ghclient.Repo, base, head string) (string, error) {
	key := base + "..." + head
	f.mergeBases = append(f.mergeBases, key)
	if err := f.mergeBaseErr[key]; err != nil {
		return "", err
	}
	if sha, ok := f.mergeBase[key]; ok {
		return sha, nil
	}
	return base, nil
}
func (f *fakeOutcomes) PullRequestsForCommit(_ context.Context, _ ghclient.Repo, sha string) ([]int, error) {
	f.looked = append(f.looked, sha)
	return f.pulls[sha], nil
}
func (f *fakeOutcomes) Blame(_ context.Context, _ ghclient.Repo, sha, path string) ([]ghclient.BlameRange, error) {
	key := sha + ":" + path
	f.blamed = append(f.blamed, key)
	if err := f.blameErr[key]; err != nil {
		return nil, err
	}
	ranges, ok := f.blame[key]
	if !ok {
		return nil, fmt.Errorf("unexpected blame of %s", key)
	}
	return ranges, nil
}

var (
	outcomesRepo = ghclient.Repo{Owner: "owner", Name: "name"}
	// day0 is when the first pull request in each test merges.
	day0 = time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	// outcomesNow is well past every window, unless a test says otherwise.
	outcomesNow   = day0.AddDate(0, 2, 0)
	outcomesSince = day0.AddDate(0, 0, -30)
)

// mergedPR is a pull request alice opened two days before it merged, from a
// branch of the repository itself. Its merge commit is merge<n> and its base
// commit base<n>.
func mergedPR(number int, title, body string, merged time.Time) ghclient.PullRequest {
	return ghclient.PullRequest{
		Number: number, Title: title, Body: body, State: "closed",
		User:      ghclient.User{Login: "alice", Type: "User"},
		Head:      ghclient.Ref{SHA: fmt.Sprintf("head%d", number)},
		Base:      ghclient.Ref{SHA: fmt.Sprintf("base%d", number)},
		CreatedAt: merged.Add(-48 * time.Hour), UpdatedAt: merged, MergedAt: merged,
		MergeCommitSHA: fmt.Sprintf("merge%d", number),
	}
}

func file(name, status, patch string) ghclient.ChangedFile {
	return ghclient.ChangedFile{Filename: name, Status: status, Patch: patch}
}

func reviewBy(id int64, login, state, commit string, at time.Time) ghclient.Review {
	return ghclient.Review{ID: id, User: ghclient.User{Login: login, Type: "User"},
		State: state, CommitID: commit, SubmittedAt: at}
}

func query(t *testing.T, allow ...string) outcomeQuery {
	t.Helper()
	return outcomeQuery{Since: outcomesSince, Now: outcomesNow, Allow: mustAllow(t, allow...)}
}

func measure(t *testing.T, f *fakeOutcomes, allow ...string) map[int]prOutcome {
	t.Helper()
	report := measureOutcomes(context.Background(), f, outcomesRepo, query(t, allow...))
	if report.Gap != nil {
		t.Fatalf("unexpected gap: %v", report.Gap)
	}
	byNumber := map[int]prOutcome{}
	for _, p := range report.PRs {
		byNumber[p.Number] = p
	}
	return byNumber
}

func markdown(t *testing.T, f *fakeOutcomes, q outcomeQuery) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if err := reportOutcomes(context.Background(), f, outcomesRepo, q, "markdown", &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	return stdout.String()
}

// edit is a change that adds one line to a new file of its own, and undo the
// change that takes it out again: a revert, by content.
func edit(name string) []ghclient.ChangedFile {
	return []ghclient.ChangedFile{{Filename: name, Status: "added", Changes: 1, Patch: "@@ -0,0 +1 @@\n+content of " + name}}
}

func undo(name string) []ghclient.ChangedFile {
	return []ghclient.ChangedFile{{Filename: name, Status: "removed", Changes: 1, Deletions: 1, Patch: "@@ -1 +0,0 @@\n-content of " + name}}
}

// reverting gives each pull request named a change, and each revert named
// with it the undoing of that change.
func reverting(pairs map[int]int) map[int][]ghclient.ChangedFile {
	files := map[int][]ghclient.ChangedFile{}
	for target, by := range pairs {
		name := fmt.Sprintf("src/f%d.go", target)
		files[target] = edit(name)
		if by != 0 {
			files[by] = undo(name)
		}
	}
	return files
}

func TestARevertIsRecognised(t *testing.T) {
	f := &fakeOutcomes{prs: []ghclient.PullRequest{
		mergedPR(1, "Add widget", "", day0),
		mergedPR(2, `Revert "Add widget"`, "Reverts owner/name#1\n\nIt broke the build.", day0.AddDate(0, 0, 1)),
		// The short form a person writes by hand.
		mergedPR(3, "Add gadget", "", day0.AddDate(0, 0, 2)),
		mergedPR(4, `Revert "Add gadget"`, "Reverts #3", day0.AddDate(0, 0, 3)),
	}, files: reverting(map[int]int{1: 2, 3: 4})}
	got := measure(t, f)
	if p := got[1]; p.Outcome != outcomeReverted || p.By != 2 {
		t.Errorf("#1 = %s by #%d, want reverted by #2", p.Outcome, p.By)
	}
	if p := got[3]; p.Outcome != outcomeReverted || p.By != 4 {
		t.Errorf("#3 = %s by #%d, want reverted by #4", p.Outcome, p.By)
	}
	if got[2].Outcome != outcomeClean {
		t.Errorf("the revert itself is %s, want clean", got[2].Outcome)
	}
}

// The title alone is not the convention. A revert of a different pull request
// with the same title, a number that only starts the same, and the same number
// in another repository are three ways to charge the wrong pull request.
func TestARevertOfADifferentPullRequestDoesNotMatch(t *testing.T) {
	f := &fakeOutcomes{prs: []ghclient.PullRequest{
		mergedPR(1, "Add widget", "", day0),
		mergedPR(15, "Add widget", "", day0.AddDate(0, 0, 1)),
		mergedPR(16, `Revert "Add widget"`, "Reverts owner/name#15", day0.AddDate(0, 0, 2)),
		mergedPR(17, `Revert "Add widget"`, "Reverts other/repo#1", day0.AddDate(0, 0, 3)),
		// The body names #1, but this is not a revert.
		mergedPR(18, "Tidy up after #1", "Reverts #1 in spirit only", day0.AddDate(0, 0, 4)),
	}, files: reverting(map[int]int{1: 0, 15: 16})}
	got := measure(t, f)
	if p := got[1]; p.Outcome != outcomeClean {
		t.Errorf("#1 = %s by #%d, want clean", p.Outcome, p.By)
	}
	if p := got[15]; p.Outcome != outcomeReverted || p.By != 16 {
		t.Errorf("#15 = %s by #%d, want reverted by #16", p.Outcome, p.By)
	}
}

// A revert written by hand that names its target at the start of the title is
// a revert, with no body convention. A pilot run labelled one hotfixed. The
// number has to start the title: one mentioned later, a different number that
// starts the same, and another repository's number do not count.
func TestAHandWrittenRevertTitleIsRecognised(t *testing.T) {
	f := &fakeOutcomes{prs: []ghclient.PullRequest{
		mergedPR(34, "Sync: restore own namespace", "", day0),
		mergedPR(36, "Revert #34; record ADR 0007", "Workstation ids are unique.", day0.AddDate(0, 0, 1)),
		mergedPR(40, "Add gadget", "", day0.AddDate(0, 0, 2)),
		mergedPR(41, "revert: owner/name#40", "", day0.AddDate(0, 0, 3)),
		mergedPR(50, "Add widget", "", day0.AddDate(0, 0, 4)),
		mergedPR(51, "Tidy up; Revert #50 later", "", day0.AddDate(0, 0, 5)),
		mergedPR(52, "Revert #500", "", day0.AddDate(0, 0, 6)),
		mergedPR(53, "Revert other/repo#50", "", day0.AddDate(0, 0, 7)),
	}, files: reverting(map[int]int{34: 36, 40: 41, 50: 0})}
	got := measure(t, f)
	if p := got[34]; p.Outcome != outcomeReverted || p.By != 36 {
		t.Errorf("#34 = %s by #%d, want reverted by #36", p.Outcome, p.By)
	}
	if p := got[40]; p.Outcome != outcomeReverted || p.By != 41 {
		t.Errorf("#40 = %s by #%d, want reverted by #41", p.Outcome, p.By)
	}
	if p := got[50]; p.Outcome == outcomeReverted {
		t.Errorf("#50 = reverted by #%d, want not reverted", p.By)
	}
}

// A title is a hint and the content decides. A pull request titled as a revert
// that undoes nothing of its target is not counted as one, and is said; one
// that undoes part of it, and nothing else there, is.
func TestARevertIsConfirmedByContent(t *testing.T) {
	files := reverting(map[int]int{1: 0, 3: 0})
	files[2] = edit("README.md") // titled as #1's revert, changes something else
	files[3] = append(files[3], edit("src/g3.go")...)
	files[4] = undo("src/f3.go") // undoes one of #3's two files
	f := &fakeOutcomes{prs: []ghclient.PullRequest{
		mergedPR(1, "Add widget", "", day0),
		mergedPR(2, `Revert "Add widget"`, "Reverts owner/name#1", day0.AddDate(0, 0, 1)),
		mergedPR(3, "Add gadget", "", day0.AddDate(0, 0, 2)),
		mergedPR(4, "Revert #3", "", day0.AddDate(0, 0, 3)),
	}, files: files}
	got := measure(t, f)
	if p := got[1]; p.Outcome == outcomeReverted || p.RevertHint != 2 || p.RevertMatch != "unknown" {
		t.Errorf("#1 = %s, hint #%d, match %s; want not reverted, hint #2, unknown", p.Outcome, p.RevertHint, p.RevertMatch)
	}
	if p := got[3]; p.Outcome != outcomeReverted || p.By != 4 || p.RevertMatch != "partial" {
		t.Errorf("#3 = %s by #%d, match %s; want reverted by #4, partial", p.Outcome, p.By, p.RevertMatch)
	}
	out := markdown(t, f, query(t))
	for _, want := range []string{"| reverted | 1 |", "| titled as reverted, not confirmed by content | 1 |", "is not counted as reverted"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
}

// addFoo is a patch that adds lines 10 to 12 of a.go.
const addFoo = "@@ -8,4 +8,7 @@ func a() {\n" +
	" \tx := 1\n" +
	" \ty := 2\n" +
	"+\tfoo()\n" +
	"+\tbar()\n" +
	"+\tbaz()\n" +
	" \treturn\n" +
	" }"

// changeBar replaces line 11, inside a hunk whose context covers 8 to 14.
const changeBar = "@@ -8,7 +8,7 @@ func a() {\n" +
	" \tx := 1\n" +
	" \ty := 2\n" +
	" \tfoo()\n" +
	"-\tbar()\n" +
	"+\tbar(ctx)\n" +
	" \tbaz()\n" +
	" \treturn\n" +
	" }"

// changeBaz replaces line 12.
const changeBaz = "@@ -10,3 +10,3 @@ func a() {\n" +
	" \tfoo()\n" +
	" \tbar()\n" +
	"-\tbaz()\n" +
	"+\tbaz(ctx)"

// fooBlame is a.go's blame once lines 10 to 12 are the given commit's.
func fooBlame(commit string) []ghclient.BlameRange {
	return []ghclient.BlameRange{
		{StartLine: 1, EndLine: 9, Commit: "c0"},
		{StartLine: 10, EndLine: 12, Commit: commit},
		{StartLine: 13, EndLine: 40, Commit: "c0"},
	}
}

func TestALaterChangeToItsLinesIsModifiedLater(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Add feature", "Widens bar.", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", changeBar)},
		},
		blame: map[string][]ghclient.BlameRange{"base2:a.go": fooBlame("merge1")},
	}
	got := measure(t, f)
	if p := got[1]; p.Outcome != outcomeModified || p.By != 2 || p.Unchecked != "" {
		t.Errorf("#1 = %s by #%d (%q), want modified-later by #2", p.Outcome, p.By, p.Unchecked)
	}
	// A squash merge's own commit answers without asking GitHub whose it is.
	if len(f.looked) != 0 {
		t.Errorf("looked up %v; P's merge commit needs no lookup", f.looked)
	}
}

// The later pull request saying it is a fix is what turns a modification into
// a hotfix, and a fix is reported over a plain modification when both happen.
func TestAFixToItsLinesIsAHotfix(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Add feature", "", day0.AddDate(0, 0, 3)),
			mergedPR(3, "fix: baz needs a context", "", day0.AddDate(0, 0, 4)),
			// The same change, but after the window: by then it is just code.
			mergedPR(4, "Fix bar again", "", day0.AddDate(0, 0, 25)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", changeBar)},
			3: {file("a.go", "modified", changeBaz)},
			4: {file("a.go", "modified", changeBar)},
		},
		blame: map[string][]ghclient.BlameRange{
			"base2:a.go": fooBlame("merge1"),
			// #2 rewrote line 11; line 12 is still #1's.
			"base3:a.go": {
				{StartLine: 1, EndLine: 10, Commit: "merge1"},
				{StartLine: 11, EndLine: 11, Commit: "merge2"},
				{StartLine: 12, EndLine: 12, Commit: "merge1"},
				{StartLine: 13, EndLine: 40, Commit: "c0"},
			},
		},
	}
	got := measure(t, f)
	if p := got[1]; p.Outcome != outcomeHotfixed || p.By != 3 {
		t.Errorf("#1 = %s by #%d, want hotfixed by #3", p.Outcome, p.By)
	}
	// #3 changed line 12, which blame credits to #1, not to #2.
	if p := got[2]; p.Outcome != outcomeClean {
		t.Errorf("#2 = %s by #%d, want clean", p.Outcome, p.By)
	}
	blamed := map[string]int{}
	for _, key := range f.blamed {
		blamed[key]++
	}
	if blamed["base3:a.go"] != 1 {
		t.Errorf("blamed base3:a.go %d times for two pull requests, want once", blamed["base3:a.go"])
	}
	if blamed["base4:a.go"] != 0 {
		t.Error("blamed #4's base, which merged after every window had closed")
	}
}

func TestFixesReadsTitleBodyAndBranch(t *testing.T) {
	pr := func(title, body, branch string) ghclient.PullRequest {
		return ghclient.PullRequest{Title: title, Body: body, Head: ghclient.Ref{Ref: branch}}
	}
	for _, tt := range []struct {
		name string
		pr   ghclient.PullRequest
		want bool
	}{
		// The title and the branch: whole words, bounded by anything that
		// is not a letter.
		{"a conventional commit", pr("fix(model): normalize the provider name", "", ""), true},
		{"a colon", pr("fix: the build", "", ""), true},
		{"a title", pr("Fixes the build", "", ""), true},
		{"a revert", pr(`Revert "Add foo"`, "", ""), true},
		{"a regression", pr("Regression in login", "", ""), true},
		{"a hotfix branch", pr("Tidy", "", "hotfix/login"), true},
		{"a bugfix branch", pr("Tidy", "", "alice/bugfix-y"), true},
		{"a bug branch", pr("Tidy", "", "bug_123"), true},
		{"a feature", pr("Add feature", "Widens bar.", "alice/feature"), false},
		{"a prefix", pr("Add prefix support", "", ""), false},
		{"inside a branch's word", pr("Tidy", "", "alice/debugging-fixture"), false},
		{"fixing, in a title", pr("Fixing what review found", "", ""), false},
		// The body only through a phrase that links it to #12.
		{"fixes it", pr("Tidy", "Fixes #12", ""), true},
		{"resolves it in full", pr("Tidy", "This resolves owner/name#12.", ""), true},
		{"closes it", pr("Tidy", "Closed #12 by retrying.", ""), true},
		{"reverts it", pr("Tidy", "reverted #12 in part", ""), true},
		{"a regression it caused", pr("Tidy", "A regression introduced by #12.", ""), true},
		{"follows it", pr("Tidy", "This follows #12.", ""), false},
		{"mentions it", pr("Tidy", "The plan in #12.", ""), false},
		{"a fix word in the body", pr("Tidy", "This was a regression, and a fix.", ""), false},
		{"another repository's", pr("Tidy", "Fixes other/repo#12", ""), false},
		// #123 is not #12.
		{"another number", pr("Tidy", "Fixes #123.", ""), false},
	} {
		if got := fixes(tt.pr, 12, outcomesRepo); got != tt.want {
			t.Errorf("%s: fixes = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// A milestone pull request's long description, as one read from GitHub said
// it: "fixture", "fixing" and a mention of the plan's pull request are not a
// claim that the earlier pull request was wrong. Changing its lines makes it
// modified-later and no more.
func TestALongDescriptionIsNotAFix(t *testing.T) {
	later := func(number int, title, body, branch string) ghclient.PullRequest {
		pr := mergedPR(number, title, body, day0.AddDate(0, 0, 3))
		pr.Head.Ref = branch
		return pr
	}
	for _, tt := range []struct {
		name string
		l    ghclient.PullRequest
		want string
	}{
		{"a milestone", later(2, "M0: foundation, plugin protocol, and the open-source seam",
			"Implements the plan in #1.\n\nAdds a fixture repository for the analyzers, and one "+
				"commit fixing what review found.", "claude/impl-m0"), outcomeModified},
		{"a conventional fix", later(2, "fix(model): normalize the provider name", "", "alice/model"), outcomeHotfixed},
		{"a linked fix", later(2, "Tidy the parser", "Fixes #1", "alice/parser"), outcomeHotfixed},
		{"a follow-up", later(2, "Tidy the parser", "This follows #1.", "alice/parser"), outcomeModified},
		{"a hotfix branch", later(2, "Login", "", "hotfix/login"), outcomeHotfixed},
		{"a prefix", later(2, "Add prefix support", "", "alice/prefix"), outcomeModified},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeOutcomes{
				prs: []ghclient.PullRequest{mergedPR(1, "Add foo", "", day0), tt.l},
				files: map[int][]ghclient.ChangedFile{
					1: {file("a.go", "modified", addFoo)},
					2: {file("a.go", "modified", changeBar)},
				},
				blame: map[string][]ghclient.BlameRange{"base2:a.go": fooBlame("merge1")},
			}
			if p := measure(t, f)[1]; p.Outcome != tt.want || p.By != 2 {
				t.Errorf("#1 = %s by #%d, want %s by #2", p.Outcome, p.By, tt.want)
			}
		})
	}
}

// A hunk carries context, so a change to the line after someone's work has
// their lines in its range. Blame of the changed line says whose it was.
func TestAChangeToNeighbouringLinesIsNotModifiedLater(t *testing.T) {
	// Changes line 13, the line after #1's, and inserts a line after it.
	adjacent := "@@ -10,5 +10,6 @@ func a() {\n" +
		" \tfoo()\n" +
		" \tbar()\n" +
		" \tbaz()\n" +
		"-\treturn\n" +
		"+\treturn nil\n" +
		"+\t// done\n" +
		" }"
	// Inserts a line between two of #1's. It removes and changes nothing, so
	// it needs no blame at all.
	inside := "@@ -10,3 +10,4 @@ func a() {\n" +
		" \tfoo()\n" +
		"+\tcheck()\n" +
		" \tbar()\n" +
		" \tbaz()"
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Fix the return", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "Fix: check first", "", day0.AddDate(0, 0, 2)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", adjacent)},
			3: {file("a.go", "modified", inside)},
		},
		blame: map[string][]ghclient.BlameRange{"base2:a.go": fooBlame("merge1")},
	}
	if p := measure(t, f)[1]; p.Outcome != outcomeClean {
		t.Errorf("#1 = %s by #%d, want clean", p.Outcome, p.By)
	}
	for _, key := range f.blamed {
		if strings.HasPrefix(key, "base3:") {
			t.Errorf("blamed %s for a pull request that only added lines", key)
		}
	}
}

// Somebody else rewrote the lines in between, so the later change is to their
// work, not this pull request's — whatever the line numbers say.
func TestBlameCreditingAnotherCommitIsNotModifiedLater(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Fix bar", "", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", changeBar)},
		},
		blame: map[string][]ghclient.BlameRange{"base2:a.go": fooBlame("someone-else")},
	}
	if p := measure(t, f)[1]; p.Outcome != outcomeClean {
		t.Errorf("#1 = %s by #%d, want clean", p.Outcome, p.By)
	}
}

// The file as it was before the later pull request is the one to blame: a
// rename keeps the lines it carries.
func TestARenameThatChangesItsLinesIsModifiedLater(t *testing.T) {
	moved := file("b.go", "renamed", changeBar)
	moved.PreviousFilename = "a.go"
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Move a to b", "", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {moved},
		},
		blame: map[string][]ghclient.BlameRange{"base2:a.go": fooBlame("merge1")},
	}
	if p := measure(t, f)[1]; p.Outcome != outcomeModified || p.By != 2 {
		t.Errorf("#1 = %s by #%d, want modified-later by #2", p.Outcome, p.By)
	}
}

// A blame that could not be read is not a clean result. It is said, with why,
// and the rest of the run goes on.
func TestABlameErrorIsReportedAsNotChecked(t *testing.T) {
	// A diff too large to send comes with no patch, only a count.
	huge := file("a.go", "modified", "")
	huge.Deletions = 9000
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Fix bar", "", day0.AddDate(0, 0, 3)),
			mergedPR(3, "Add foo elsewhere", "", day0.AddDate(0, 0, 20)),
			mergedPR(4, "Rewrite a", "", day0.AddDate(0, 0, 21)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", changeBar)},
			3: {file("a.go", "modified", addFoo)},
			4: {huge},
		},
		blameErr: map[string]error{
			"base2:a.go": errors.New("Something went wrong while executing your query"),
		},
	}
	got := measure(t, f)
	if p := got[1]; p.Outcome != outcomeUnchecked || !strings.Contains(p.Unchecked, "blaming a.go at #2's merge base") {
		t.Errorf("#1 = %s (%q), want not-checked with the blame's error", p.Outcome, p.Unchecked)
	}
	if p := got[3]; p.Outcome != outcomeUnchecked || !strings.Contains(p.Unchecked, "no patch for a.go in #4") {
		t.Errorf("#3 = %s (%q), want not-checked for the missing patch", p.Outcome, p.Unchecked)
	}

	out := markdown(t, f, query(t))
	for _, want := range []string{
		"| not-checked | 2 |",
		"| clean | 2 |",
		"#1 (blaming a.go at #2's merge base: Something went wrong",
		"#3 (GitHub sent no patch for a.go in #4)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "incomplete") {
		t.Errorf("a blame error is not a partial read:\n%s", out)
	}
}

// In a repository that merges with merge commits, blame credits P's lines to
// the commits of its branch, never to its merge commit. GitHub's answer to
// which pull request introduced that commit is what makes them P's.
func TestALineFromAMergedBranchIsCreditedThroughItsPullRequest(t *testing.T) {
	for _, tt := range []struct {
		name  string
		pulls []int
		want  string
	}{
		{"a commit of P's branch", []int{1}, outcomeModified},
		// L was branched from P's branch, so the commit is L's as much as
		// P's, and L changing it is not somebody else changing P's work.
		{"a commit both carry", []int{1, 2}, outcomeClean},
		// Pushed straight to the branch: nobody's pull request.
		{"a commit no pull request introduced", nil, outcomeClean},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeOutcomes{
				prs: []ghclient.PullRequest{
					mergedPR(1, "Add foo", "", day0),
					mergedPR(2, "Add feature", "", day0.AddDate(0, 0, 3)),
				},
				files: map[int][]ghclient.ChangedFile{
					1: {file("a.go", "modified", addFoo)},
					2: {file("a.go", "modified", changeBar)},
				},
				blame: map[string][]ghclient.BlameRange{"base2:a.go": fooBlame("p1-branch")},
				pulls: map[string][]int{"p1-branch": tt.pulls},
			}
			p := measure(t, f)[1]
			if p.Outcome != tt.want || p.Unchecked != "" {
				t.Errorf("#1 = %s by #%d (%q), want %s", p.Outcome, p.By, p.Unchecked, tt.want)
			}
			if strings.Join(f.looked, " ") != "p1-branch" {
				t.Errorf("looked up %v, want p1-branch once", f.looked)
			}
		})
	}
}

// Each commit looked up is a request, so a run stops looking past a bound and
// says which pull requests that left unchecked, rather than calling them clean.
func TestTheLookupBoundLeavesTheRestNotChecked(t *testing.T) {
	defer func(was int) { commitLookupCap = was }(commitLookupCap)
	commitLookupCap = 1
	// Replaces lines 11 and 12.
	twoLines := "@@ -10,3 +10,3 @@ func a() {\n" +
		" \tfoo()\n" +
		"-\tbar()\n" +
		"-\tbaz()\n" +
		"+\tbar(ctx)\n" +
		"+\tbaz(ctx)"
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Add feature", "", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", twoLines)},
		},
		blame: map[string][]ghclient.BlameRange{"base2:a.go": {
			{StartLine: 1, EndLine: 11, Commit: "x1"},
			{StartLine: 12, EndLine: 40, Commit: "x2"},
		}},
	}
	p := measure(t, f)[1]
	if p.Outcome != outcomeUnchecked || !strings.Contains(p.Unchecked, "bound of 1 commit lookups") {
		t.Errorf("#1 = %s (%q), want not-checked at the lookup bound", p.Outcome, p.Unchecked)
	}
	if strings.Join(f.looked, " ") != "x1" {
		t.Errorf("looked up %v, want only x1 before the bound", f.looked)
	}
}

// L's patch is numbered against the merge base of its branch, not against its
// base commit, which is wherever the base branch stood when GitHub last
// updated L. Blame has to read the file the line numbers describe.
func TestBlameRunsAtTheMergeBase(t *testing.T) {
	both := []ghclient.ChangedFile{file("a.go", "modified", changeBar), file("b.go", "modified", changeBar)}
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Add foo to b", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "Add feature", "", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("b.go", "modified", addFoo)},
			3: both,
		},
		mergeBase: map[string]string{"base3...head3": "mb3"},
		blame: map[string][]ghclient.BlameRange{
			"mb3:a.go": fooBlame("merge1"),
			"mb3:b.go": fooBlame("merge2"),
		},
	}
	got := measure(t, f)
	for _, n := range []int{1, 2} {
		if p := got[n]; p.Outcome != outcomeModified || p.By != 3 {
			t.Errorf("#%d = %s by #%d (%q), want modified-later by #3", n, p.Outcome, p.By, p.Unchecked)
		}
	}
	if strings.Join(f.blamed, " ") != "mb3:a.go mb3:b.go" {
		t.Errorf("blamed %v, want both files at the merge base mb3", f.blamed)
	}
	// Two earlier pull requests share the later one: one merge base.
	if strings.Join(f.mergeBases, " ") != "base3...head3" {
		t.Errorf("asked for merge bases %v, want #3's once", f.mergeBases)
	}
	// Each line is a merge commit of the window's, so nothing is looked up.
	if len(f.looked) != 0 {
		t.Errorf("looked up %v; a merge commit needs no lookup", f.looked)
	}
}

func TestAMergeBaseGitHubCannotFindLeavesItNotChecked(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add foo", "", day0),
			mergedPR(2, "Add feature", "", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("a.go", "modified", addFoo)},
			2: {file("a.go", "modified", changeBar)},
		},
		mergeBaseErr: map[string]error{"base2...head2": fmt.Errorf("%w (head force-pushed)", ghclient.ErrNotFound)},
	}
	p := measure(t, f)[1]
	if p.Outcome != outcomeUnchecked || !strings.Contains(p.Unchecked, "finding #2's merge base") {
		t.Errorf("#1 = %s (%q), want not-checked for the merge base", p.Outcome, p.Unchecked)
	}
	if len(f.blamed) != 0 {
		t.Errorf("blamed %v with no merge base to blame at", f.blamed)
	}
}

func TestDocsOnly(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Docs", "", day0),
			mergedPR(2, "Docs and code", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "Remove a page", "", day0.AddDate(0, 0, 2)),
			mergedPR(4, "ADR", "", day0.AddDate(0, 0, 3)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("docs/a.md", "added", ""), file("docs/guide/b.md", "modified", "")},
			2: {file("docs/a.md", "modified", ""), file("cmd/x.go", "modified", "")},
			// Inside the allowlist, but whatever linked to it is outside the diff.
			3: {file("docs/old.md", "removed", "")},
			// The directory's own name is not inside it.
			4: {file("docs", "modified", "")},
		},
	}
	got := measure(t, f, "docs/**")
	for n, want := range map[int]bool{1: true, 2: false, 3: false, 4: false} {
		if got[n].DocsOnly != want {
			t.Errorf("#%d docs-only = %v, want %v", n, got[n].DocsOnly, want)
		}
	}
}

// Moving a workflow into docs/ deletes a workflow. Its new name is under the
// allowlist and its old one is not.
func TestARenameIntoTheAllowlistIsNotDocsOnly(t *testing.T) {
	moved := file("docs/ci.yml", "renamed", "")
	moved.PreviousFilename = ".github/workflows/ci.yml"
	within := file("docs/b.md", "renamed", "")
	within.PreviousFilename = "docs/a.md"
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Move CI", "", day0),
			mergedPR(2, "Rename a page", "", day0.AddDate(0, 0, 1)),
		},
		files: map[int][]ghclient.ChangedFile{1: {moved}, 2: {within}},
	}
	got := measure(t, f, "docs/")
	if got[1].DocsOnly {
		t.Error("a rename out of .github/ into docs/ counted as docs-only")
	}
	// A rename is never docs-only, even within the allowlist.
	if got[2].DocsOnly {
		t.Error("a rename within docs/ counted as docs-only")
	}
	// And the old name alone decides it when the status does not: a file
	// whose previous name sits outside the allowlist is not docs-only.
	if docsOnly([]ghclient.ChangedFile{{Filename: "docs/ci.yml", Status: "modified",
		PreviousFilename: ".github/workflows/ci.yml"}}, mustAllow(t, "docs")) {
		t.Error("previous_filename outside the allowlist was ignored")
	}
}

// The native count is what GitHub's own settings would let through: every path
// under the allowlist, whatever was done to it. A removal and a rename within
// it count there and not in the strict count; a rename from outside counts in
// neither, because its old path changed too.
func TestTheNativeCountIncludesRemovalsAndRenames(t *testing.T) {
	within := file("docs/b.md", "renamed", "")
	within.PreviousFilename = "docs/a.md"
	moved := file("docs/ci.yml", "renamed", "")
	moved.PreviousFilename = ".github/workflows/ci.yml"
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Docs", "", day0),
			mergedPR(2, "Remove a page", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "Rename a page", "", day0.AddDate(0, 0, 2)),
			mergedPR(4, "Move CI", "", day0.AddDate(0, 0, 3)),
			mergedPR(5, "Docs and code", "", day0.AddDate(0, 0, 4)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("docs/a.md", "added", "")},
			2: {file("docs/old.md", "removed", ""), file("docs/index.md", "modified", "")},
			3: {within},
			4: {moved},
			5: {file("docs/a.md", "modified", ""), file("cmd/x.go", "removed", "")},
		},
	}
	got := measure(t, f, "docs/")
	for n, want := range map[int][2]bool{
		1: {true, true}, 2: {false, true}, 3: {false, true}, 4: {false, false}, 5: {false, false},
	} {
		if got[n].DocsOnly != want[0] || got[n].DocsNative != want[1] {
			t.Errorf("#%d strict, native = %v, %v; want %v, %v",
				n, got[n].DocsOnly, got[n].DocsNative, want[0], want[1])
		}
	}
	out := markdown(t, f, query(t, "docs/"))
	for _, want := range []string{"| docs-only candidates, strict | 1 |", "| docs-only candidates, native | 3 |"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
}

func mustAllow(t *testing.T, entries ...string) []allowEntry {
	t.Helper()
	allow, err := parseAllowlist(entries)
	if err != nil {
		t.Fatal(err)
	}
	return allow
}

// A draft is not waiting for anybody, so the time it spent as one is not the
// reviewers'.
func TestADraftIsTimedFromReadyForReview(t *testing.T) {
	draft := mergedPR(1, "Draft", "", day0)
	plain := mergedPR(2, "Never a draft", "", day0.AddDate(0, 0, 1))
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{draft, plain},
		reviews: map[int][]ghclient.Review{
			1: {
				// A bot's approval is not a human's, and comes first.
				{ID: 10, User: ghclient.User{Login: "ci[bot]", Type: "Bot"}, State: "APPROVED",
					CommitID: "head1", SubmittedAt: draft.CreatedAt.Add(25 * time.Hour)},
				reviewBy(11, "bob", "APPROVED", "head1", draft.CreatedAt.Add(30*time.Hour)),
			},
			2: {reviewBy(21, "bob", "APPROVED", "head2", plain.CreatedAt.Add(5*time.Hour))},
		},
		timeline: map[int][]ghclient.TimelineEvent{
			1: {
				{Event: "committed"},
				{Event: "ready_for_review", CreatedAt: draft.CreatedAt.Add(24 * time.Hour)},
				// After the approval: not what the approval answered.
				{Event: "ready_for_review", CreatedAt: draft.CreatedAt.Add(40 * time.Hour)},
			},
		},
	}
	got := measure(t, f)
	if h := got[1].hoursToApproval(); h != 6 {
		t.Errorf("draft: %.1f hours to first approval, want 6 (from ready for review)", h)
	}
	if h := got[2].hoursToApproval(); h != 5 {
		t.Errorf("never a draft: %.1f hours to first approval, want 5 (from creation)", h)
	}
}

func TestChangedAfterReview(t *testing.T) {
	pr := mergedPR(1, "Feature", "", day0)
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{pr},
		reviews: map[int][]ghclient.Review{1: {
			reviewBy(11, "bob", "CHANGES_REQUESTED", "c1", day0.Add(-40*time.Hour)),
			reviewBy(12, "bob", "APPROVED", "head1", day0.Add(-2*time.Hour)),
		}},
		comments: map[int][]ghclient.ReviewComment{1: {
			{ID: 1, Path: "cmd/a.go", PullRequestReviewID: 11},
			// A later review's comment does not widen the first review's files.
			{ID: 2, Path: "cmd/b.go", PullRequestReviewID: 12},
		}},
		compare: map[string][]ghclient.ChangedFile{
			"c1...head1": {file("cmd/a.go", "modified", "@@ -1 +1 @@\n-x\n+y")},
		},
	}
	if p := measure(t, f)[1]; p.FirstReview != reviewChanged {
		t.Errorf("first review = %s, want %s", p.FirstReview, reviewChanged)
	}
}

func TestUnchangedAfterReview(t *testing.T) {
	commented := mergedPR(1, "Commits elsewhere", "", day0)
	same := mergedPR(2, "Merged as reviewed", "", day0.AddDate(0, 0, 1))
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{commented, same},
		reviews: map[int][]ghclient.Review{
			1: {
				// The author replying to a thread submits a review of their
				// own. It is not the first review.
				reviewBy(10, "alice", "COMMENTED", "c0", day0.Add(-45*time.Hour)),
				reviewBy(11, "bob", "COMMENTED", "c1", day0.Add(-40*time.Hour)),
			},
			2: {reviewBy(21, "bob", "CHANGES_REQUESTED", "head2", day0.Add(-20*time.Hour))},
		},
		comments: map[int][]ghclient.ReviewComment{1: {
			{ID: 1, Path: "cmd/a.go", PullRequestReviewID: 11},
		}},
		compare: map[string][]ghclient.ChangedFile{
			"c1...head1": {file("cmd/b.go", "modified", "@@ -1 +1 @@\n-x\n+y")},
		},
	}
	got := measure(t, f)
	if got[1].FirstReview != reviewUnchanged {
		t.Errorf("commits to other files: first review = %s, want %s", got[1].FirstReview, reviewUnchanged)
	}
	if got[2].FirstReview != reviewUnchanged {
		t.Errorf("merged head is the reviewed commit: first review = %s, want %s", got[2].FirstReview, reviewUnchanged)
	}
	for _, key := range f.compared {
		if strings.HasSuffix(key, "head2") {
			t.Errorf("compared %s; the reviewed commit is the merged head, so there is nothing to compare", key)
		}
	}
}

func TestNoReview(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{mergedPR(1, "Straight in", "", day0)},
		reviews: map[int][]ghclient.Review{1: {
			// A pending review is invisible to everyone but its author, and a
			// bot's review is not a human's.
			{ID: 1, User: ghclient.User{Login: "bob", Type: "User"}, State: "PENDING", CommitID: "head1"},
			{ID: 2, User: ghclient.User{Login: "reviewer[bot]", Type: "Bot"}, State: "COMMENTED",
				CommitID: "head1", SubmittedAt: day0.Add(-time.Hour)},
		}},
	}
	p := measure(t, f)[1]
	if p.FirstReview != reviewNone {
		t.Errorf("first review = %s, want %s", p.FirstReview, reviewNone)
	}
	if p.approved() {
		t.Error("a pull request nobody approved has a time to first approval")
	}
}

// The merges nobody reviewed are the ones a person samples by hand once
// anything merges unreviewed, so --only-unreviewed lists those and no others.
func TestOnlyUnreviewedListsMergesNoHumanReviewed(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Reviewed", "", day0),
			mergedPR(2, "Straight in", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "Only a bot looked", "", day0.AddDate(0, 0, 2)),
		},
		files: map[int][]ghclient.ChangedFile{
			2: {file("docs/a.md", "modified", "")},
			3: {file("docs/old.md", "removed", "")},
		},
		reviews: map[int][]ghclient.Review{
			1: {reviewBy(11, "bob", "APPROVED", "head1", day0.Add(-time.Hour))},
			3: {{ID: 31, User: ghclient.User{Login: "ci[bot]", Type: "Bot"}, State: "APPROVED",
				CommitID: "head3", SubmittedAt: day0.Add(47 * time.Hour)}},
		},
	}
	q := query(t, "docs/")
	q.Unreviewed = true
	out := markdown(t, f, q)
	for _, want := range []string{
		"# Merged pull requests with no human review",
		"owner/name, 2 of 3 pull requests merged since",
		"| #2 | 2026-10-02 | yes | yes | clean |",
		"| #3 | 2026-10-03 | no | yes | clean |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "| #1 |") {
		t.Errorf("listed #1, which bob approved:\n%s", out)
	}

	var stdout, stderr bytes.Buffer
	if err := reportOutcomes(context.Background(), f, outcomesRepo, q, "csv", &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&stdout).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[1][0] != "2" || rows[2][0] != "3" {
		t.Errorf("want a header and rows for #2 and #3, got %v", rows)
	}
}

func TestOnlyUnreviewedBelongsToOutcomes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	var usageErr errUsage
	for _, args := range [][]string{{"--only-unreviewed"}, {"metrics", "--only-unreviewed"}} {
		if err := run(context.Background(), args, &stdout, &stderr, noEnv); !errors.As(err, &usageErr) {
			t.Errorf("%v: want a usage error, got %v", args, err)
		}
	}
	o, err := parse([]string{"outcomes", "--only-unreviewed"}, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if !o.unreviewed {
		t.Error("--only-unreviewed was not kept")
	}
}

// G1's check: every merged pull request has a risk record, and only this tool's
// own comment is one.
func TestMergesWithoutARiskRecordAreListed(t *testing.T) {
	fork := mergedPR(4, "From a fork", "", day0.AddDate(0, 0, 3))
	fork.Head.Repo = &ghclient.RefRepo{FullName: "someone/name"}
	own := mergedPR(6, "Own branch", "", day0.AddDate(0, 0, 5))
	own.Head.Repo = &ghclient.RefRepo{FullName: "Owner/Name"}
	self := ghclient.User{Login: "reviewer-bot", Type: "Bot"}
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Recorded", "", day0),
			mergedPR(2, "Quoted", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "Nothing", "", day0.AddDate(0, 0, 2)),
			fork,
			mergedPR(5, "Labels list only", "", day0.AddDate(0, 0, 4)),
			own,
		},
		issueComments: map[int][]ghclient.IssueComment{
			1: {{Body: "<!-- rv:risk -->\nTouches auth.", User: self}},
			// Somebody quoting the record has not made one.
			2: {{Body: "> <!-- rv:risk -->\n> Touches auth.\nWhy?", User: ghclient.User{Login: "alice"}}},
			5: {{Body: "<!-- rv:risk-labels risk/auth -->", User: self}},
			6: {{Body: "<!-- rv:risk -->", User: self}},
		},
	}
	q := query(t)
	q.Self = "reviewer-bot"
	out := markdown(t, f, q)
	for _, want := range []string{
		"## Risk records",
		"3 of 6 merged pull requests read have no `<!-- rv:risk -->` comment by `reviewer-bot`: #2, #3 and #5.",
		"Not counted: #4 from a fork",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}

	// With the login unknown, any author's marker counts, as metrics does.
	if !hasRiskRecord(f.issueComments[2], "") {
		t.Error("with no login known, a comment carrying the marker was not taken for a record")
	}
	if hasRiskRecord(f.issueComments[2], "reviewer-bot") {
		t.Error("another account's comment was taken for this tool's record")
	}
}

// G6b's check: per risk/ label, how often it fired and whether the pull
// requests it fired on waited longer for an approval than the rest.
func TestThePerLabelTable(t *testing.T) {
	prs := []ghclient.PullRequest{
		mergedPR(1, "Auth", "", day0),
		mergedPR(2, "Auth and CI", "", day0.AddDate(0, 0, 1)),
		mergedPR(3, "Plain", "", day0.AddDate(0, 0, 2)),
		mergedPR(4, "CI, unapproved", "", day0.AddDate(0, 0, 3)),
		mergedPR(5, "Docs", "", day0.AddDate(0, 0, 4)),
	}
	// The labels come from the hidden list in the tool's own comment. #5's
	// label is on the pull request, where anybody can set it, and #3's list
	// is in a comment somebody else wrote: neither counts.
	record := func(login string, labels ...risk.Label) []ghclient.IssueComment {
		return []ghclient.IssueComment{{Body: reporters.RenderRisk(reporters.RiskComment{HeadSHA: "x", Owned: labels}),
			User: ghclient.User{Login: login, Type: "Bot"}}}
	}
	prs[4].Labels = []ghclient.Label{{Name: "risk/data"}}
	approvedAfter := func(pr ghclient.PullRequest, hours int) []ghclient.Review {
		return []ghclient.Review{reviewBy(int64(pr.Number), "bob", "APPROVED", pr.Head.SHA,
			pr.CreatedAt.Add(time.Duration(hours)*time.Hour))}
	}
	f := &fakeOutcomes{
		prs: prs,
		reviews: map[int][]ghclient.Review{
			1: approvedAfter(prs[0], 2),
			2: approvedAfter(prs[1], 10),
			3: approvedAfter(prs[2], 4),
			5: approvedAfter(prs[4], 6),
		},
		issueComments: map[int][]ghclient.IssueComment{
			1: record("reviewer-bot", risk.LabelAuth),
			2: record("reviewer-bot", risk.LabelAuth, risk.LabelCI),
			3: record("mallory", risk.LabelData),
			4: record("reviewer-bot", risk.LabelCI),
		},
	}
	q := query(t)
	q.Self = "reviewer-bot"
	out := markdown(t, f, q)
	for _, want := range []string{
		"## Risk labels",
		"| label | pull requests | median hours to first approval, with | without |",
		// With: 2 and 10. Without: 4 and 6. Nearest rank takes the lower.
		"| risk/auth | 2 of 5 | 2.0 | 4.0 |",
		// #4 fired the label but was never approved, so it has no time.
		"| risk/ci | 2 of 5 | 10.0 | 4.0 |",
		// What became of them, out of the pull requests carrying each.
		"| label | reverted | hotfixed | modified-later |",
		"| risk/auth | 0 of 2 | 0 of 2 | 0 of 2 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "| risk/data |") {
		t.Errorf("a label from the pull request or from somebody else's comment has a row:\n%s", out)
	}

	// Without the tool's login no list can be trusted, and that is said.
	if out := markdown(t, f, query(t)); !strings.Contains(out, "this tool's login is not known") || strings.Contains(out, "| risk/auth |") {
		t.Errorf("want no labels read without the login:\n%s", out)
	}

	f.prs = []ghclient.PullRequest{mergedPR(3, "Plain", "", day0)}
	if out := markdown(t, f, q); !strings.Contains(out, "No merged pull request read has a `risk/` label") {
		t.Errorf("want the absence of labels said:\n%s", out)
	}
}

// One pull request that could not be read is not a reason to report nothing
// about the rest, and nobody may read the result as complete.
func TestARateLimitMidwayPrintsWhatWasReadAndSaysWhatWasNot(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Add widget", "", day0),
			mergedPR(2, "Something", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, `Revert "Add widget"`, "Reverts owner/name#1", day0.AddDate(0, 0, 2)),
		},
		failFilesOf: 2,
		failErr:     errors.New("GitHub rate limit reached; reset at 1767225600"),
	}
	var stdout, stderr bytes.Buffer
	err := reportOutcomes(context.Background(), f, outcomesRepo, query(t), "", &stdout, &stderr)
	if err != nil {
		t.Fatalf("a partial measurement is not a failed command: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "This summary is incomplete") || !strings.Contains(out, "1 of 3 merged pull requests were read") {
		t.Errorf("want the gap stated in the summary:\n%s", out)
	}
	if !strings.Contains(out, "Not read: #2 and #3") || !strings.Contains(out, "rate limit") {
		t.Errorf("want what was not read, and why:\n%s", out)
	}
	// #1 was read, and the list names its revert, but the revert's files
	// were not read, so nothing confirms it: it is said, not counted.
	if !strings.Contains(out, "| reverted | 0 |") || !strings.Contains(out, "| titled as reverted, not confirmed by content | 1 |") {
		t.Errorf("want the unread revert said and not counted:\n%s", out)
	}
	if !strings.Contains(stderr.String(), "incomplete") {
		t.Errorf("want the gap on stderr too:\n%s", stderr.String())
	}
}

// A clean outcome next to a gap is a guess: the hotfix may be among what was not
// read.
func TestAGapSaysWhichOutcomesItLeavesUnchecked(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Long ago", "", day0),
			mergedPR(2, "Recent", "", day0.AddDate(0, 0, 20)),
			mergedPR(3, "Unread", "", day0.AddDate(0, 0, 21)),
		},
		failFilesOf: 3,
		failErr:     errors.New("GitHub rate limit reached"),
	}
	report := measureOutcomes(context.Background(), f, outcomesRepo, query(t))
	// #2's window reaches #3; #1's ended before it.
	if report.HotfixUnchecked != 1 {
		t.Errorf("hotfix unchecked = %d, want 1", report.HotfixUnchecked)
	}
}

func TestTheSummaryStatesItsMeasures(t *testing.T) {
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Docs", "", day0),
			mergedPR(2, "Code", "", day0.AddDate(0, 0, 1)),
		},
		files: map[int][]ghclient.ChangedFile{
			1: {file("docs/a.md", "added", "")},
			2: {file("cmd/a.go", "added", "")},
		},
		reviews: map[int][]ghclient.Review{
			1: {reviewBy(11, "bob", "APPROVED", "head1", day0.Add(-46*time.Hour))},
			2: {reviewBy(21, "bob", "APPROVED", "head2", day0.AddDate(0, 0, 1).Add(-38*time.Hour))},
		},
	}
	out := markdown(t, f, query(t, "docs/**"))
	for _, want := range []string{
		"owner/name, 2 pull requests merged since",
		"| hours to first approval, median | 2.0 |",
		"| hours to first approval, 90th percentile | 10.0 |",
		"| approved by a human | 2 of 2 |",
		"| docs-only candidates, strict | 1 |",
		"| docs-only candidates, native | 1 |",
		"| modified-later | 0 |",
		"| clean | 2 |",
		"| unchanged-after-review | 2 |",
		"| no-review | 0 |",
		"`modified-later` and `hotfixed` find a later change by blame",
		"however that pull request was merged",
		"audit it by hand",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	// Nothing went unchecked, so nothing says so.
	if strings.Contains(out, "| not-checked |") {
		t.Errorf("a not-checked row with nothing unchecked:\n%s", out)
	}
}

func TestOutcomesCSVHasOneRowPerPullRequest(t *testing.T) {
	recorded := mergedPR(1, "Add widget", "", day0)
	recorded.Labels = []ghclient.Label{{Name: "risk/auth"}, {Name: "risk/ci"}, {Name: "documentation"}}
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			recorded,
			mergedPR(2, `Revert "Add widget"`, "Reverts owner/name#1", day0.AddDate(0, 0, 1)),
		},
		reviews: map[int][]ghclient.Review{
			1: {reviewBy(11, "bob", "APPROVED", "head1", day0.Add(-47*time.Hour))},
		},
		issueComments: map[int][]ghclient.IssueComment{
			1: {{Body: "<!-- rv:risk -->", User: ghclient.User{Login: "reviewer-bot"}}},
		},
		files: reverting(map[int]int{1: 2}),
	}
	var stdout, stderr bytes.Buffer
	if err := reportOutcomes(context.Background(), f, outcomesRepo, query(t), "csv", &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&stdout).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rows[0], ","); got != "number,merged_at,ready_at,first_approval_at,hours_to_first_approval,"+
		"docs_only_strict,docs_only_native,outcome,outcome_by,not_checked,first_review,risk_record,from_fork,risk_labels,"+
		"author_type,head_sha,merge_sha,ci_at_merge,stage1,stage2,risk_labels_tool,reviewer_agent_trailers,revert_match,"+
		"risk_labels_source,risk_labels_unjudged" {
		t.Fatalf("header = %s", got)
	}
	if len(rows) != 3 {
		t.Fatalf("want a header and two rows, got %v", rows)
	}
	if got := strings.Join(rows[1], ","); got != "1,2026-10-01T09:00:00Z,2026-09-29T09:00:00Z,2026-09-29T10:00:00Z,"+
		"1.0000,false,false,reverted,2,,unchanged-after-review,true,false,risk/auth;risk/ci,"+
		"User,head1,merge1,none,no-owners-snapshot,pass,,unknown,reverted,none," {
		t.Errorf("row 1 = %s", got)
	}
	// No approval is an empty field, not a zero a spreadsheet would average in.
	if got := strings.Join(rows[2], ","); got != "2,2026-10-02T09:00:00Z,,,,false,false,clean,,,no-review,false,false,,"+
		"User,head2,merge2,none,no-owners-snapshot,not-a-plain-edit,,,,none," {
		t.Errorf("row 2 = %s", got)
	}
	// A CSV has nowhere to carry the caveat, so it goes to stderr.
	if !strings.Contains(stderr.String(), "merge base") {
		t.Errorf("want the attribution caveat on stderr:\n%s", stderr.String())
	}
}

// "*.md" also matches markdown that code reads and agent instructions; the
// design allows directories only. Refused before any network work.
func TestAnExtensionInTheAllowlistIsMisuse(t *testing.T) {
	for _, entry := range []string{"*.md", "docs/*.md", "**/*.md", "README.md", "*/docs", "**", "../docs", "/docs"} {
		var stdout, stderr bytes.Buffer
		err := run(context.Background(), []string{"outcomes", "--allowlist", entry}, &stdout, &stderr, noEnv)
		var usageErr errUsage
		if !errors.As(err, &usageErr) {
			t.Errorf("--allowlist %q: want a usage error, got %v", entry, err)
		}
	}
}

func TestAllowlistDirectories(t *testing.T) {
	allow := mustAllow(t, "docs/**", ".github/", "site/v1.2/", "packages/*/docs")
	for name, want := range map[string]bool{
		"docs/a.md":                true,
		"docs/deep/er/b.md":        true,
		".github/CODEOWNERS":       true,
		"site/v1.2/index.html":     true,
		"packages/web/docs/x.md":   true,
		"packages/web/src/x.ts":    false,
		"docsite/a.md":             false,
		"src/docs/a.md":            false,
		"packages/web/docs":        false,
		"site/v1.3/index.html":     false,
		"docs":                     false,
		"README.md":                false,
		"packages/a/b/docs/c.md":   false,
		"packages/web/docs/sub/x":  true,
		"packages/web/docsy/sub/x": false,
	} {
		if got := allowed(name, allow); got != want {
			t.Errorf("allowed(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestOutcomesFlagsBelongToOutcomes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"--allowlist", "docs"}, &stdout, &stderr, noEnv)
	var usageErr errUsage
	if !errors.As(err, &usageErr) {
		t.Errorf("--allowlist on a review: want a usage error, got %v", err)
	}
	err = run(context.Background(), []string{"metrics", "--allowlist", "docs"}, &stdout, &stderr, noEnv)
	if !errors.As(err, &usageErr) {
		t.Errorf("--allowlist on metrics: want a usage error, got %v", err)
	}
	o, err := parse([]string{"outcomes", "--since", "30d", "--format", "csv", "--repo", "a/b",
		"--allowlist", "docs", "--allowlist", "guides/"}, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(o.allowlist, " ") != "docs guides/" {
		t.Errorf("allowlist = %v, want both kept", o.allowlist)
	}
}

// Through the real client and the command line: the wiring, the default window,
// blame over GraphQL, and that nothing is written.
func TestOutcomesRunsAgainstTheAPI(t *testing.T) {
	merged := time.Now().AddDate(0, 0, -30).UTC()
	fixed := merged.AddDate(0, 0, 2)
	var writes int
	var blamed []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/graphql" {
			// A GraphQL read is a POST too; only a mutation writes.
			body, _ := io.ReadAll(r.Body)
			var request struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			_ = json.Unmarshal(body, &request)
			if strings.Contains(request.Query, "mutation") {
				writes++
			}
			blamed = append(blamed, fmt.Sprintf("%v:%v", request.Variables["oid"], request.Variables["path"]))
			// c1 is a commit of #1's branch, which a merge commit brought in.
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"repository": map[string]any{
				"object": map[string]any{"blame": map[string]any{"ranges": []map[string]any{
					{"startingLine": 1, "endingLine": 2, "commit": map[string]string{"oid": "c1"}},
				}}}}}})
			return
		}
		if r.Method != http.MethodGet {
			writes++
		}
		switch {
		case r.URL.Path == "/user":
			_ = json.NewEncoder(w).Encode(map[string]string{"login": "reviewer-bot"})
		case strings.HasSuffix(r.URL.Path, "/pulls/1/files"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"filename": "docs/a.md", "status": "added",
				"patch": "@@ -0,0 +1,2 @@\n+old\n+keep"}})
		case strings.HasSuffix(r.URL.Path, "/pulls/4/files"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"filename": "docs/a.md", "status": "modified",
				"patch": "@@ -1,2 +1,2 @@\n-old\n+new\n keep", "deletions": 1}})
		case strings.HasSuffix(r.URL.Path, "/pulls/1/reviews"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{
				"id": 1, "user": map[string]string{"login": "bob", "type": "User"}, "state": "APPROVED",
				"commit_id": "abc", "submitted_at": merged.Add(-time.Hour).Format(time.RFC3339)}})
		case strings.HasSuffix(r.URL.Path, "/pulls/4/reviews"):
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		case strings.HasSuffix(r.URL.Path, "/issues/1/timeline"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{
				"event": "ready_for_review", "created_at": merged.Add(-4 * time.Hour).Format(time.RFC3339)}})
		case strings.HasSuffix(r.URL.Path, "/issues/1/comments"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 7,
				"body": "<!-- rv:risk -->\nTouches auth.\n\n<!-- rv:risk-incomplete history -->\n<!-- rv:risk-labels risk/auth -->",
				"user": map[string]string{"login": "reviewer-bot", "type": "Bot"}}})
		case strings.HasSuffix(r.URL.Path, "/pulls/1/commits"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"sha": "abc",
				"commit": map[string]any{"message": "Add docs\n\nCo-authored-by: Claude <noreply@anthropic.com>"},
				"author": map[string]string{"login": "alice"}}})
		case strings.HasSuffix(r.URL.Path, "/pulls/4/commits"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"sha": "def", "commit": map[string]any{"message": "Fix"},
				"author": map[string]string{"login": "carol"}}})
		case strings.HasSuffix(r.URL.Path, "/commits/m1/check-runs"):
			_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1,
				"check_runs": []map[string]string{{"name": "test", "status": "completed", "conclusion": "success"}}})
		case strings.HasSuffix(r.URL.Path, "/commits/m4/check-runs"):
			_ = json.NewEncoder(w).Encode(map[string]any{"total_count": 1,
				"check_runs": []map[string]string{{"name": "test", "status": "completed", "conclusion": "failure"}}})
		case strings.HasSuffix(r.URL.Path, "/status"):
			_ = json.NewEncoder(w).Encode(map[string]any{"state": "pending", "statuses": []any{}})
		case strings.HasSuffix(r.URL.Path, "/issues/4/comments"):
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		case strings.HasSuffix(r.URL.Path, "/compare/b4...def"):
			_ = json.NewEncoder(w).Encode(map[string]any{"merge_base_commit": map[string]string{"sha": "mb4"}})
		case strings.HasSuffix(r.URL.Path, "/commits/c1/pulls"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"number": 1}})
		case strings.HasSuffix(r.URL.Path, "/pulls"):
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"number": 4, "title": "Correct the docs", "updated_at": fixed.Format(time.RFC3339),
					"merged_at": fixed.Format(time.RFC3339), "created_at": fixed.Add(-time.Hour).Format(time.RFC3339),
					"merge_commit_sha": "m4", "user": map[string]string{"login": "carol"},
					"head": map[string]string{"ref": "carol/fix-typo", "sha": "def"},
					"base": map[string]string{"sha": "b4"}},
				{"number": 1, "updated_at": merged.Format(time.RFC3339), "merged_at": merged.Format(time.RFC3339),
					"created_at": merged.AddDate(0, 0, -1).Format(time.RFC3339), "merge_commit_sha": "m1",
					"labels": []map[string]string{{"name": "risk/docs"}},
					"user":   map[string]string{"login": "alice"}, "head": map[string]string{"sha": "abc"}},
				// Closed without merging: not an outcome.
				{"number": 2, "updated_at": merged.Format(time.RFC3339), "merged_at": nil},
				// Merged before the default ninety days.
				{"number": 3, "updated_at": time.Now().AddDate(0, 0, -100).Format(time.RFC3339),
					"merged_at": time.Now().AddDate(0, 0, -120).Format(time.RFC3339)},
			})
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	root := t.TempDir()
	writeConfig(t, root, strings.Join([]string{
		"github:",
		"  apiBaseUrl: " + server.URL,
		"  repo: owner/name",
		"",
	}, "\n"))
	var stdout, stderr bytes.Buffer
	err := run(context.Background(), []string{"outcomes", "--root", root, "--allowlist", "docs/**"},
		&stdout, &stderr, func(k string) string {
			if k == "GITHUB_TOKEN" {
				return "ghp_test0123456789"
			}
			return ""
		})
	if err != nil {
		t.Fatal(err)
	}
	out := stdout.String()
	for _, want := range []string{
		"owner/name, 2 pull requests merged since",
		"| hours to first approval, median | 3.0 |",
		"| docs-only candidates, strict | 2 |",
		// #4 removed a line blame credits to a commit GitHub says #1
		// introduced, from a fix- branch.
		"| hotfixed | 1 |",
		"| clean | 1 |",
		"1 of 2 merged pull requests read have no `<!-- rv:risk -->` comment by `reviewer-bot`: #4.",
		// From the hidden list in the tool's own comment, not the
		// pull request's risk/docs label.
		"| risk/auth | 1 of 2 | 3.0 | n/a |",
		// #1 carried it, and #4 hotfixed #1.
		"| risk/auth | 0 of 1 | 1 of 1 | 0 of 1 |",
		"1 risk record read only part of the file history",
		"| CI at the merge commit: success | 1 |",
		"| CI at the merge commit: failure | 1 |",
		"## Rule stages",
		"| stage 1: no-owners-snapshot | 2 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s\nstderr:\n%s", want, out, stderr.String())
		}
	}
	if strings.Join(blamed, " ") != "mb4:docs/a.md" {
		t.Errorf("blamed %v, want docs/a.md at #4's merge base only", blamed)
	}
	if writes != 0 {
		t.Errorf("made %d writes; outcomes is read-only", writes)
	}
}

const stageSnapshot = `version: 1
made_at: 2026-11-01T00:00:00Z
made_by: alice
rules:
  - pattern: "*"
    owners: ["@alice"]
  - pattern: /src/payments/
    owners: ["@carol"]
`

const stageAgents = `version: 1
agents:
  - login: docs-bot[bot]
    accountable: alice
    tier: bot
`

func stageQuery(t *testing.T) outcomeQuery {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) string {
		path := dir + "/" + name
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	snapshot, agents, err := readStageFiles(write("s.yaml", stageSnapshot), write("a.yaml", stageAgents))
	if err != nil {
		t.Fatal(err)
	}
	q := query(t)
	q.Snapshot, q.Agents = snapshot, agents
	return q
}

func commitsBy(login string, shas ...string) []ghclient.PullCommit {
	var out []ghclient.PullCommit
	for _, sha := range shas {
		c := ghclient.PullCommit{SHA: sha, Author: &ghclient.User{Login: login}}
		c.Commit.Message = "work"
		out = append(out, c)
	}
	return out
}

// The rule stages are replayed at the revision a person first reviewed, with
// the files and commits it had then, not the merged head's.
func TestRuleStagesAreReplayedAtTheRevisionFirstReviewed(t *testing.T) {
	bot := mergedPR(4, "Docs", "", day0.AddDate(0, 0, 3))
	bot.User = ghclient.User{Login: "docs-bot[bot]", Type: "Bot"}
	stranger := mergedPR(5, "Docs", "", day0.AddDate(0, 0, 4))
	stranger.User = ghclient.User{Login: "other[bot]", Type: "Bot"}
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "Owned code, reviewed early", "", day0),
			mergedPR(2, "Payments", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, "A force-pushed revision", "", day0.AddDate(0, 0, 2)),
			bot, stranger,
			mergedPR(6, "With somebody else's commit", "", day0.AddDate(0, 0, 5)),
		},
		files: map[int][]ghclient.ChangedFile{
			// The merged head of #1 touches a workflow, but the revision
			// first reviewed did not: that revision is what is replayed.
			1: {file("src/a.go", "modified", "@@ -1 +1 @@\n-a\n+b"), file(".github/workflows/ci.yml", "modified", "@@ -1 +1 @@\n-a\n+b")},
			2: {file("src/payments/charge.go", "modified", "@@ -1 +1 @@\n-a\n+b")},
			3: {file("src/a.go", "modified", "@@ -1 +1 @@\n-a\n+b")},
			4: {file("docs/a.md", "modified", "@@ -1 +1 @@\n-a\n+b")},
			5: {file("docs/a.md", "modified", "@@ -1 +1 @@\n-a\n+b")},
			6: {file("src/a.go", "modified", "@@ -1 +1 @@\n-a\n+b")},
		},
		compare: map[string][]ghclient.ChangedFile{
			"base1...early1": {file("src/a.go", "modified", "@@ -1 +1 @@\n-a\n+b")},
		},
		reviews: map[int][]ghclient.Review{
			1: {reviewBy(1, "bob", "APPROVED", "early1", day0.Add(-24*time.Hour))},
			3: {reviewBy(3, "bob", "COMMENTED", "gone3", day0.AddDate(0, 0, 1))},
		},
		commits: map[int][]ghclient.PullCommit{
			1: commitsBy("alice", "early1", "head1"),
			2: commitsBy("alice", "head2"),
			4: commitsBy("docs-bot[bot]", "head4"),
			5: commitsBy("other[bot]", "head5"),
			6: append(commitsBy("alice", "c6"), commitsBy("mallory", "head6")...),
		},
	}
	report := measureOutcomes(context.Background(), f, outcomesRepo, stageQuery(t))
	got := map[int][2]string{}
	for _, p := range report.PRs {
		got[p.Number] = [2]string{p.Stage1, p.Stage2}
	}
	for n, want := range map[int][2]string{
		1: {"pass", "pass"},
		2: {"not-owner", "pass"},
		3: {"unknown", "unknown"},
		4: {"pass", "pass"},
		5: {"bot-not-registered", "pass"},
		6: {"commit-author-differs", "pass"},
	} {
		if got[n] != want {
			t.Errorf("#%d: stages %v, want %v", n, got[n], want)
		}
	}

	out := markdown(t, f, stageQuery(t))
	for _, want := range []string{"| both | 2 of 6 |", "| stage 1: not-owner | 1 |", "Not checked, because a replay cannot know them: write permission"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
}

func TestCIConclusion(t *testing.T) {
	run := func(status, conclusion string) ghclient.CheckRun {
		return ghclient.CheckRun{Name: "x", Status: status, Conclusion: conclusion}
	}
	statuses := func(states ...string) ghclient.CombinedStatus {
		var c ghclient.CombinedStatus
		for _, s := range states {
			c.Statuses = append(c.Statuses, struct {
				Context string `json:"context"`
				State   string `json:"state"`
			}{"ci", s})
		}
		return c
	}
	for _, tc := range []struct {
		name   string
		runs   []ghclient.CheckRun
		more   bool
		status ghclient.CombinedStatus
		want   string
	}{
		{"nothing ran", nil, false, statuses(), ciNone},
		{"all passed", []ghclient.CheckRun{run("completed", "success"), run("completed", "skipped")}, false, statuses("success"), ciSuccess},
		{"a run failed", []ghclient.CheckRun{run("completed", "success"), run("completed", "timed_out")}, false, statuses(), ciFailure},
		{"a status errored", []ghclient.CheckRun{run("completed", "success")}, false, statuses("error"), ciFailure},
		{"one still running", []ghclient.CheckRun{run("completed", "success"), run("in_progress", "")}, false, statuses(), ciNone},
		{"more than were read", []ghclient.CheckRun{run("completed", "success")}, true, statuses(), ciNone},
	} {
		if got := ciConclusion(tc.runs, tc.more, tc.status); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

// A token that cannot read checks leaves CI unknown and the run going.
func TestCIThatCannotBeReadIsUnknown(t *testing.T) {
	f := &fakeOutcomes{prs: []ghclient.PullRequest{mergedPR(1, "Add widget", "", day0)}, ciErr: errors.New("403 Resource not accessible")}
	got := measure(t, f)
	if got[1].CI != ciUnknown {
		t.Errorf("CI = %s, want unknown", got[1].CI)
	}
	if out := markdown(t, f, query(t)); !strings.Contains(out, "| CI at the merge commit: unknown | 1 |") || !strings.Contains(out, "403 Resource not accessible") {
		t.Errorf("want the unknown CI counted and why said:\n%s", out)
	}
}

// Whether the first reviewer's own pull requests carry an agent's trailer.
func TestReviewerAgentTrailers(t *testing.T) {
	byBob := mergedPR(2, "Bob's", "", day0.AddDate(0, 0, 1))
	byBob.User.Login = "bob"
	byCarol := mergedPR(3, "Carol's", "", day0.AddDate(0, 0, 2))
	byCarol.User.Login = "carol"
	trailed := commitsBy("bob", "head2")
	trailed[0].Commit.Message = "Add x\n\nCo-authored-by: Claude Opus <noreply@anthropic.com>"
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{mergedPR(1, "Alice's", "", day0), byBob, byCarol, mergedPR(4, "Alice's too", "", day0.AddDate(0, 0, 3))},
		reviews: map[int][]ghclient.Review{
			1: {reviewBy(1, "bob", "APPROVED", "head1", day0.Add(-time.Hour))},
			2: {reviewBy(2, "carol", "APPROVED", "head2", day0)},
			3: {reviewBy(3, "dave", "APPROVED", "head3", day0)},
		},
		commits: map[int][]ghclient.PullCommit{2: trailed, 3: commitsBy("carol", "head3")},
	}
	got := measure(t, f)
	for n, want := range map[int]string{1: "yes", 2: "no", 3: "unknown", 4: ""} {
		if got[n].AgentTrailers != want {
			t.Errorf("#%d: %q, want %q", n, got[n].AgentTrailers, want)
		}
	}
}

// --by-bot groups by bot account: what a bot is onboarded with.
func TestOutcomesByBot(t *testing.T) {
	botPR := func(n int, login, title, body string, at time.Time) ghclient.PullRequest {
		pr := mergedPR(n, title, body, at)
		pr.User = ghclient.User{Login: login, Type: "Bot"}
		return pr
	}
	files := reverting(map[int]int{2: 3})
	f := &fakeOutcomes{
		prs: []ghclient.PullRequest{
			mergedPR(1, "A person's", "", day0),
			botPR(2, "docs-bot[bot]", "Update docs", "", day0.AddDate(0, 0, 1)),
			mergedPR(3, `Revert "Update docs"`, "Reverts #2", day0.AddDate(0, 0, 2)),
			botPR(4, "docs-bot[bot]", "Update docs again", "", day0.AddDate(0, 0, 3)),
			botPR(5, "deps-bot[bot]", "Bump x", "", day0.AddDate(0, 0, 4)),
		},
		files:   files,
		reviews: map[int][]ghclient.Review{4: {reviewBy(4, "bob", "CHANGES_REQUESTED", "head4", day0.AddDate(0, 0, 2))}},
	}
	q := stageQuery(t)
	q.ByBot = true
	out := markdown(t, f, q)
	for _, want := range []string{
		"# Merged pull requests by bot account",
		"| deps-bot[bot] | 1 | 0 | 0 | 0 | 0 | no |",
		"| docs-bot[bot] | 2 | 1 | 0 | 0 | 1 | yes |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	var stdout, stderr bytes.Buffer
	if err := reportOutcomes(context.Background(), f, outcomesRepo, q, "csv", &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if got := stdout.String(); !strings.HasPrefix(got, "account,merged,reverted,hotfixed,modified_later,changes_requested,in_agent_register\n") ||
		!strings.Contains(got, "docs-bot[bot],2,1,0,0,1,yes\n") {
		t.Errorf("csv:\n%s", got)
	}
}

func TestOutcomesStageFlagsAreCheckedFirst(t *testing.T) {
	dir := t.TempDir()
	bad := dir + "/bad.yaml"
	if err := os.WriteFile(bad, []byte("version: 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"outcomes", "--owners-snapshot", dir + "/missing.yaml"},
		{"outcomes", "--owners-snapshot", bad},
		{"outcomes", "--agents", bad},
		{"outcomes", "--by-bot", "--only-unreviewed"},
		{"metrics", "--by-bot"},
		{"metrics", "--recompute-risk"},
		{"risk", "--pr", "1", "--agents", bad},
	} {
		var stdout, stderr bytes.Buffer
		err := run(context.Background(), args, &stdout, &stderr, noEnv)
		var usageErr errUsage
		if !errors.As(err, &usageErr) {
			t.Errorf("%v: want a usage error, got %v", args, err)
		}
	}
}

// recomputing has #1 carry a risk comment of this tool's own and #2 none, as a
// pull request merged before the risk job ran. #2 makes the changes of the
// risk command's own test with every input, and its merge base is the one the
// fake answers risk reads for.
func recomputing(t *testing.T) (*fakeOutcomes, outcomeQuery) {
	t.Helper()
	fr := happyRisk(t)
	self := ghclient.User{Login: "reviewer-bot", Type: "Bot"}
	f := &fakeOutcomes{
		fakeRisk: fr,
		prs: []ghclient.PullRequest{
			mergedPR(1, "Recorded", "", day0),
			mergedPR(2, "Older than the risk job", "", day0.AddDate(0, 0, 1)),
		},
		files: map[int][]ghclient.ChangedFile{1: edit("docs/a.md"), 2: fr.files},
		issueComments: map[int][]ghclient.IssueComment{
			1: {{Body: "<!-- rv:risk -->\n<!-- rv:risk-labels risk/data -->", User: self}},
		},
		mergeBase: map[string]string{"base2...head2": riskMergeBase},
	}
	q := query(t)
	q.Self = "reviewer-bot"
	q.RecomputeRisk = true
	return f, q
}

func measureWith(t *testing.T, f *fakeOutcomes, q outcomeQuery) map[int]prOutcome {
	t.Helper()
	report := measureOutcomes(context.Background(), f, outcomesRepo, q)
	if report.Gap != nil {
		t.Fatalf("unexpected gap: %v", report.Gap)
	}
	byNumber := map[int]prOutcome{}
	for _, p := range report.PRs {
		byNumber[p.Number] = p
	}
	return byNumber
}

// Part B of the flywheel design: a pull request older than `reviewer risk` has
// its labels recomputed at its merge base, with the inputs the job reads.
func TestRecomputeRiskLabelsAPullRequestWithNoRecord(t *testing.T) {
	f, q := recomputing(t)
	got := measureWith(t, f, q)

	p := got[2]
	want := []string{"risk/auth", "risk/ci", "risk/reach", "risk/history", "risk/review-config"}
	if p.LabelSource != labelsRecomputed || strings.Join(p.ToolLabels, ",") != strings.Join(want, ",") {
		t.Errorf("#2 labels = %v from %s, want %v recomputed", p.ToolLabels, p.LabelSource, want)
	}
	if len(p.Unjudged) > 0 || p.RiskIncomplete {
		t.Errorf("#2 could read every input, yet unjudged %v (%s), incomplete %v", p.Unjudged, p.riskErr, p.RiskIncomplete)
	}
	// A pull request with a record of its own keeps it, and costs no reads.
	if p := got[1]; p.LabelSource != labelsComment || strings.Join(p.ToolLabels, ",") != "risk/data" {
		t.Errorf("#1 labels = %v from %s, want risk/data from its comment", p.ToolLabels, p.LabelSource)
	}
	times := 0
	for _, c := range f.calls {
		if c == "CommitTime" {
			times++
		}
	}
	if times != 1 {
		t.Errorf("read the merge base's time %d times, want once, for #2 alone", times)
	}

	out := markdown(t, f, q)
	for _, want := range []string{
		"| risk/auth | 1 of 2 |",
		"| risk/data | 1 of 2 |",
		"For 1 pull request with no such comment they were recomputed at the merge base",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}

	var stdout, stderr bytes.Buffer
	if err := reportOutcomes(context.Background(), f, outcomesRepo, q, "csv", &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&stdout).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	last := len(rows[0]) - 1
	if rows[0][last-1] != "risk_labels_source" || rows[2][last-1] != labelsRecomputed || rows[1][last-1] != labelsComment ||
		rows[2][last-1-3] != strings.Join(want, ";") {
		t.Errorf("csv rows:\n%v\n%v\n%v", rows[0], rows[1], rows[2])
	}
}

// Without --recompute-risk nothing is read for it, and the report says how to
// get the labels that are missing.
func TestRecomputeRiskIsOptIn(t *testing.T) {
	f, q := recomputing(t)
	f.fakeRisk = nil // a risk read would panic
	q.RecomputeRisk = false
	got := measureWith(t, f, q)
	if p := got[2]; p.LabelSource != labelsNone || len(p.ToolLabels) > 0 {
		t.Errorf("#2 labels = %v from %s, want none", p.ToolLabels, p.LabelSource)
	}
	out := markdown(t, f, q)
	if want := "1 pull request read has no such comment, so no labels; --recompute-risk computes them"; !strings.Contains(out, want) {
		t.Errorf("want %q in:\n%s", want, out)
	}
}

// A label whose input could not be read is undecided, not absent, and the
// report says so with the reason.
func TestRecomputeRiskWithoutAMergeBase(t *testing.T) {
	f, q := recomputing(t)
	f.mergeBaseErr = map[string]error{"base2...head2": errors.New("boom")}
	p := measureWith(t, f, q)[2]
	unjudged := strings.Join(p.Unjudged, ",")
	for _, l := range []string{"risk/wide", "risk/reach", "risk/history"} {
		if !strings.Contains(unjudged, l) {
			t.Errorf("unjudged = %s, want %s among them", unjudged, l)
		}
	}
	for _, l := range p.Unjudged {
		if hasLabel(p, l) {
			t.Errorf("%s is both set and undecided", l)
		}
	}
	if !strings.Contains(p.riskErr, "could not find the merge base: boom") {
		t.Errorf("reason = %q", p.riskErr)
	}
	out := markdown(t, f, q)
	if want := "1 recomputed record could not decide every label"; !strings.Contains(out, want) || !strings.Contains(out, "boom") {
		t.Errorf("want %q and the reason in:\n%s", want, out)
	}
}

// With this tool's login unknown, no comment's list is trusted, so every pull
// request is recomputed, the one with a comment too.
func TestRecomputeRiskWithTheLoginUnknown(t *testing.T) {
	f, q := recomputing(t)
	f.mergeBase["base1...head1"] = riskMergeBase
	q.Self = ""
	got := measureWith(t, f, q)
	for _, n := range []int{1, 2} {
		if got[n].LabelSource != labelsRecomputed {
			t.Errorf("#%d labels from %s, want recomputed", n, got[n].LabelSource)
		}
	}
	out := markdown(t, f, q)
	if strings.Contains(out, "No labels were read") || !strings.Contains(out, "| risk/auth | 1 of 2 |") {
		t.Errorf("want the recomputed labels counted:\n%s", out)
	}
}
