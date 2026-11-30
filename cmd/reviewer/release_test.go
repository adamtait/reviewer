// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/reporters"
	"github.com/adamtait/reviewer/internal/risk"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden files")

// fakeRelease is fakeOutcomes with the reads release adds.
type fakeRelease struct {
	*fakeOutcomes
	// ranges is keyed "base...head".
	ranges      map[string]ghclient.CommitRange
	deployments []ghclient.Deployment
	statuses    map[int64][]ghclient.DeploymentStatus
	// open are pull requests GitHub associates with a commit that never merged.
	open map[int]ghclient.PullRequest
}

func (f *fakeRelease) GetPullRequest(_ context.Context, _ ghclient.Repo, n int) (ghclient.PullRequest, error) {
	for _, pr := range f.prs {
		if pr.Number == n {
			return pr, nil
		}
	}
	if pr, ok := f.open[n]; ok {
		return pr, nil
	}
	return ghclient.PullRequest{}, fmt.Errorf("%w: #%d", ghclient.ErrNotFound, n)
}
func (f *fakeRelease) ListCommitsBetween(_ context.Context, _ ghclient.Repo, base, head string) (ghclient.CommitRange, error) {
	r, ok := f.ranges[base+"..."+head]
	if !ok {
		return r, fmt.Errorf("%w: compare %s...%s", ghclient.ErrNotFound, base, head)
	}
	return r, nil
}
func (f *fakeRelease) GetDeployment(_ context.Context, _ ghclient.Repo, id int64) (ghclient.Deployment, error) {
	for _, d := range f.deployments {
		if d.ID == id {
			return d, nil
		}
	}
	return ghclient.Deployment{}, ghclient.ErrNotFound
}
func (f *fakeRelease) ListDeployments(_ context.Context, _ ghclient.Repo, env string) ([]ghclient.Deployment, error) {
	var out []ghclient.Deployment
	for _, d := range f.deployments {
		if d.Environment == env {
			out = append(out, d)
		}
	}
	return out, nil
}
func (f *fakeRelease) ListDeploymentStatuses(_ context.Context, _ ghclient.Repo, id int64) ([]ghclient.DeploymentStatus, error) {
	return f.statuses[id], nil
}

func commitAt(sha, subject string) ghclient.Commit {
	var c ghclient.Commit
	c.SHA = sha
	c.Commit.Message = subject + "\n\nbody"
	return c
}

// shipped is a release of v1.0.0...v1.1.0: #1 squashed, reviewed, carrying
// risk/auth in the tool's own comment; #2 merged with a merge commit, two
// commits, unreviewed; a commit pushed with no pull request; and #3, open,
// whose branch also holds #1's commit.
func shipped(t *testing.T) *fakeRelease {
	t.Helper()
	one := mergedPR(1, "Check the session | carefully", "", day0)
	two := mergedPR(2, "Bump the docs", "", day0.AddDate(0, 0, 1))
	record := reporters.RenderRisk(reporters.RiskComment{HeadSHA: "x", Owned: []risk.Label{risk.LabelAuth}})
	f := &fakeRelease{
		fakeOutcomes: &fakeOutcomes{
			prs: []ghclient.PullRequest{one, two},
			reviews: map[int][]ghclient.Review{
				1: {reviewBy(1, "bob", "APPROVED", "head1", day0.Add(-time.Hour))},
			},
			issueComments: map[int][]ghclient.IssueComment{
				1: {{Body: record, User: ghclient.User{Login: "reviewer-bot", Type: "Bot"}}},
			},
			pulls: map[string][]int{"s1": {1, 3}, "c2a": {2}, "c2b": {2}},
		},
		ranges: map[string]ghclient.CommitRange{
			"v1.0.0...v1.1.0": {Status: "ahead", TotalCommits: 4, Commits: []ghclient.Commit{
				commitAt("s1", "Check the session (#1)"), commitAt("c2a", "docs"), commitAt("c2b", "more docs"),
				commitAt("0123456789abcdef0123456789abcdef01234567", "Hot edit on main"),
			}},
			"v1.1.0...v1.0.0": {Status: "behind", TotalCommits: 0},
		},
		open: map[int]ghclient.PullRequest{3: {Number: 3, Title: "Still open"}},
	}
	return f
}

func releaseQ(from, to string) releaseQuery {
	return releaseQuery{From: from, To: to, Self: "reviewer-bot", Now: day0.AddDate(0, 0, 5)}
}

func TestReleaseListsWhatTheRangeShipped(t *testing.T) {
	f := shipped(t)
	var out, errOut bytes.Buffer
	if err := reportRelease(context.Background(), f, outcomesRepo, releaseQ("v1.0.0", "v1.1.0"), "markdown", &out, &errOut); err != nil {
		t.Fatal(err)
	}
	goldenFile(t, "release.md", out.String())

	r := measureRelease(context.Background(), f, outcomesRepo, releaseQ("v1.0.0", "v1.1.0"))
	if len(r.Entries) != 2 || r.Entries[0].Number != 2 || r.Entries[1].Number != 1 {
		t.Fatalf("want #2 (unreviewed) before #1, and #3 (open) left out: %+v", r.Entries)
	}
	if len(r.Orphans) != 1 || r.Orphans[0].Subject() != "Hot edit on main" {
		t.Errorf("orphans %+v", r.Orphans)
	}
	if got := r.Entries[1].labels(); len(got) != 1 || got[0] != "risk/auth" {
		t.Errorf("#1's labels %v, want those of the tool's own comment", got)
	}
}

// A redeploy of an older ref lists what it takes out, and says so.
func TestReleaseMarksARollback(t *testing.T) {
	f := shipped(t)
	r := measureRelease(context.Background(), f, outcomesRepo, releaseQ("v1.1.0", "v1.0.0"))
	if !r.Rollback || len(r.Entries) != 2 {
		t.Fatalf("rollback %v, entries %+v, gap %v", r.Rollback, r.Entries, r.Gap)
	}
	var out bytes.Buffer
	if err := writeReleaseMarkdown(&out, r, outcomesRepo); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "**A rollback.** `v1.0.0` is behind `v1.1.0`") {
		t.Errorf("want the rollback said:\n%s", out.String())
	}
}

// A deployment's range starts at the last successful deployment to the same
// environment before it: a failed one, and one to another environment, are
// skipped.
func TestReleaseResolvesADeployment(t *testing.T) {
	f := shipped(t)
	at := func(days int) time.Time { return day0.AddDate(0, 0, days) }
	f.deployments = []ghclient.Deployment{
		{ID: 9, SHA: "v1.1.0", Environment: "production", CreatedAt: at(3)},
		{ID: 8, SHA: "broken", Environment: "production", CreatedAt: at(2)},
		{ID: 7, SHA: "staging-only", Environment: "staging", CreatedAt: at(2)},
		{ID: 6, SHA: "v1.0.0", Environment: "production", CreatedAt: at(-1)},
	}
	f.statuses = map[int64][]ghclient.DeploymentStatus{
		8: {{State: "failure", CreatedAt: at(2)}, {State: "in_progress", CreatedAt: at(2).Add(-time.Minute)}},
		6: {{State: "success", CreatedAt: at(-1)}},
	}
	q := releaseQ("", "")
	q.Deployment = 9
	r := measureRelease(context.Background(), f, outcomesRepo, q)
	if r.Gap != nil || r.Previous == nil || r.Previous.ID != 6 || r.From != "v1.0.0" || r.To != "v1.1.0" || len(r.Entries) != 2 {
		t.Fatalf("previous %+v, range %s...%s, gap %v", r.Previous, r.From, r.To, r.Gap)
	}

	q.Deployment = 6
	r = measureRelease(context.Background(), f, outcomesRepo, q)
	if r.Gap == nil || !strings.Contains(r.Gap.Error(), "no successful deployment to production before deployment 6") {
		t.Errorf("the first deployment has no range: gap %v", r.Gap)
	}
}

func TestReleaseCSV(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := reportRelease(context.Background(), shipped(t), outcomesRepo, releaseQ("v1.0.0", "v1.1.0"), "csv", &out, &errOut); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []string{
		"kind,number,commit,title,merged_at,reviewed,risk_labels_tool,outcome,outcome_by,rollback",
		"pull_request,2,,Bump the docs,2026-10-02T09:00:00Z,no,,clean,,false",
		"pull_request,1,,Check the session | carefully,2026-10-01T09:00:00Z,yes,risk/auth,clean,,false",
		"commit,,0123456789abcdef0123456789abcdef01234567,Hot edit on main,,,,,,false",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("csv:\n%s", out.String())
	}
}

func TestReleaseFlagsAreCheckedFirst(t *testing.T) {
	for _, args := range [][]string{
		{"release"},
		{"release", "--from", "v1"},
		{"release", "--from", "v1", "--to", "v2", "--deployment", "9"},
		{"release", "--deployment", "-1"},
		{"release", "--from", "v1", "--to", "v2", "--since", "7d"},
		{"release", "--from", "v1", "--to", "v2", "--format", "html"},
		{"outcomes", "--from", "v1"},
	} {
		var stdout, stderr bytes.Buffer
		err := run(context.Background(), args, &stdout, &stderr, noEnv)
		var usageErr errUsage
		if !errors.As(err, &usageErr) {
			t.Errorf("%v: want a usage error, got %v", args, err)
		}
	}
}

func goldenFile(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "golden", name)
	if *updateGolden {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Skip("golden file updated")
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (rerun with -update to create it)", err)
	}
	if got != string(want) {
		t.Fatalf("output differs from %s; rerun with -update if intended\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
	}
}
