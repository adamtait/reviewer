// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
)

// fakeIncidents is a repository's issues, as far as incidents touch them.
type fakeIncidents struct {
	issues   []ghclient.Issue
	comments map[int][]string
	created  int
	failOn   string
	// lag is how many listings a new issue stays out of, as GitHub's lists
	// lag a new issue; visibleAt records the listing it shows up in.
	lag   int
	lists int
	// staleClosed lists closed issues as open, as the list does for a few
	// seconds after a close.
	staleClosed bool
	visibleAt   map[int]int
}

func (f *fakeIncidents) ListOpenIssues(_ context.Context, _ ghclient.Repo, label string) ([]ghclient.Issue, error) {
	if f.failOn == "list" {
		return nil, errors.New("403 Resource not accessible")
	}
	f.lists++
	var out []ghclient.Issue
	for _, i := range f.issues {
		if f.visibleAt[i.Number] > f.lists {
			continue
		}
		if (i.State == "open" || f.staleClosed) && label == incidentLabel {
			out = append(out, i)
		}
	}
	return out, nil
}
func (f *fakeIncidents) GetIssue(_ context.Context, _ ghclient.Repo, n int) (ghclient.Issue, error) {
	for _, i := range f.issues {
		if i.Number == n {
			return i, nil
		}
	}
	return ghclient.Issue{}, ghclient.ErrNotFound
}
func (f *fakeIncidents) CreateIssue(_ context.Context, _ ghclient.Repo, title, body string, labels []string) (ghclient.Issue, error) {
	if f.failOn == "create" {
		return ghclient.Issue{}, errors.New("403 Resource not accessible")
	}
	f.created++
	if f.visibleAt == nil {
		f.visibleAt = map[int]int{}
	}
	f.visibleAt[100+len(f.issues)] = f.lists + 1 + f.lag
	i := ghclient.Issue{Number: 100 + len(f.issues), Title: title, Body: body, State: "open", HTMLURL: "https://github.example/i"}
	f.issues = append(f.issues, i)
	return i, nil
}
func (f *fakeIncidents) CloseIssue(_ context.Context, _ ghclient.Repo, n int) error {
	for i := range f.issues {
		if f.issues[i].Number == n {
			f.issues[i].State = "closed"
		}
	}
	return nil
}
func (f *fakeIncidents) CreateIssueComment(_ context.Context, _ ghclient.Repo, n int, body string) (ghclient.IssueComment, error) {
	if f.comments == nil {
		f.comments = map[int][]string{}
	}
	f.comments[n] = append(f.comments[n], body)
	return ghclient.IssueComment{}, nil
}

func init() { incidentSettle = []time.Duration{0, 0, 0} }

// GitHub's lists lag a new issue. Two opens inside the lag both create one;
// once the lists catch up, the newer is closed as the older's duplicate.
func TestIncidentOpenConvergesAcrossTheLag(t *testing.T) {
	f := &fakeIncidents{lag: 2}
	var first, second bytes.Buffer
	if err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &first); err != nil {
		t.Fatal(err)
	}
	f.lag = 0
	// #100 is still hidden from the first listing of this open.
	f.visibleAt[100] = f.lists + 2
	if err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &second); err != nil {
		t.Fatal(err)
	}
	if f.created != 2 || f.issues[0].State != "open" || f.issues[1].State != "closed" {
		t.Fatalf("created %d, states %s %s: want the newer closed", f.created, f.issues[0].State, f.issues[1].State)
	}
	if !strings.Contains(second.String(), "already open: #100") || !strings.Contains(f.comments[101][0], "Duplicate of #100") {
		t.Errorf("second open said %q, comments %v", second.String(), f.comments)
	}
}

// The list still shows an issue closed seconds ago as open; a second resolve
// reads it again and leaves it alone.
func TestIncidentSecondResolveSeesTheClose(t *testing.T) {
	f := &fakeIncidents{}
	var out bytes.Buffer
	if err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	if err := resolveIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	f.staleClosed = true
	out.Reset()
	if err := resolveIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	if len(f.comments[100]) != 1 || !strings.Contains(out.String(), "nothing to resolve") {
		t.Errorf("comments %v, output %q", f.comments[100], out.String())
	}
}

// A resolve seconds after the open still finds the issue.
func TestIncidentResolveWaitsForTheLag(t *testing.T) {
	f := &fakeIncidents{lag: 2}
	var out bytes.Buffer
	if err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	f.visibleAt[100] = f.lists + 2
	if err := resolveIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	if f.issues[0].State != "closed" {
		t.Errorf("the lagging incident was left open:\n%s", out.String())
	}
}

func pagerIncident() incidentInput {
	return incidentInput{Source: "pager", ID: "Q1W2E3", Environment: "production",
		Started: time.Date(2026, 11, 30, 14, 5, 0, 0, time.UTC), Shipped: "v1.4.0", Title: "Checkout errors",
		Note: "5xx on /checkout", Now: time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC)}
}

// A webhook delivered twice opens one issue, in the issue form's sections, with
// the fixed label's record keyed by the source's own ID.
func TestIncidentOpenIsIdempotent(t *testing.T) {
	f := &fakeIncidents{}
	var out bytes.Buffer
	for i := 0; i < 2; i++ {
		if err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
			t.Fatal(err)
		}
	}
	if f.created != 1 {
		t.Fatalf("opened %d issues, want 1", f.created)
	}
	if !strings.Contains(out.String(), "opened: #100") || !strings.Contains(out.String(), "already open: #100") {
		t.Errorf("output:\n%s", out.String())
	}
	got := f.issues[0]
	if got.Title != "Incident: Checkout errors" {
		t.Errorf("title %q", got.Title)
	}
	for _, want := range []string{
		"<!-- rv:incident source=pager id=Q1W2E3 -->\n",
		"### Environment\n\nproduction", "### Deployment, release or commit\n\nv1.4.0",
		"### Started at\n\n2026-11-30 14:05 UTC", "### What is happening\n\n5xx on /checkout",
	} {
		if !strings.Contains(got.Body, want) {
			t.Errorf("want %q in:\n%s", want, got.Body)
		}
	}
	if !strings.HasPrefix(got.Body, incidentMarker("pager", "Q1W2E3")) {
		t.Error("the marker must be the first line")
	}
}

// Resolving closes the issue that source and ID opened, with a comment; a
// resolve with nothing open does nothing.
func TestIncidentResolve(t *testing.T) {
	f := &fakeIncidents{}
	var out bytes.Buffer
	if err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	other := pagerIncident()
	other.ID = "OTHER"
	if err := openIncident(context.Background(), f, outcomesRepo, other, &out); err != nil {
		t.Fatal(err)
	}
	if err := resolveIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil {
		t.Fatal(err)
	}
	if f.issues[0].State != "closed" || f.issues[1].State != "open" {
		t.Errorf("states %s, %s: want only the matching incident closed", f.issues[0].State, f.issues[1].State)
	}
	if c := f.comments[100]; len(c) != 1 || !strings.Contains(c[0], "Resolved in pager at 2026-11-30 15:00 UTC.") {
		t.Errorf("comment %v", c)
	}
	out.Reset()
	if err := resolveIncident(context.Background(), f, outcomesRepo, pagerIncident(), &out); err != nil || !strings.Contains(out.String(), "nothing to resolve") {
		t.Errorf("a second resolve: %v, %q", err, out.String())
	}
}

// A note is the other tool's text. Quoting another incident's marker in it
// must not make this issue that incident's.
func TestIncidentMarkerCountsOnlyOnTheFirstLine(t *testing.T) {
	f := &fakeIncidents{}
	in := pagerIncident()
	in.Note = "see also\n" + incidentMarker("pager", "VICTIM")
	var out bytes.Buffer
	if err := openIncident(context.Background(), f, outcomesRepo, in, &out); err != nil {
		t.Fatal(err)
	}
	victim := pagerIncident()
	victim.ID = "VICTIM"
	if err := resolveIncident(context.Background(), f, outcomesRepo, victim, &out); err != nil {
		t.Fatal(err)
	}
	if f.issues[0].State != "open" {
		t.Error("a marker quoted in the note closed somebody else's incident")
	}
}

// The caller is automation: a record not written must be a non-zero exit.
func TestIncidentFailureExitsOne(t *testing.T) {
	for _, step := range []string{"list", "create"} {
		f := &fakeIncidents{failOn: step}
		err := openIncident(context.Background(), f, outcomesRepo, pagerIncident(), &bytes.Buffer{})
		if err == nil || exitCode(err) != exitCheckFailed {
			t.Errorf("%s failing: err %v, exit %d", step, err, exitCode(err))
		}
	}
}

func TestIncidentDryRunWritesNothing(t *testing.T) {
	f := &fakeIncidents{}
	in := pagerIncident()
	in.DryRun = true
	var out bytes.Buffer
	if err := openIncident(context.Background(), f, outcomesRepo, in, &out); err != nil || f.created != 0 || !strings.Contains(out.String(), "would open") {
		t.Errorf("dry run: %v, created %d, %q", err, f.created, out.String())
	}
}

func TestIncidentFlagsAreCheckedFirst(t *testing.T) {
	for _, args := range [][]string{
		{"incident"},
		{"incident", "page"},
		{"incident", "open", "--source", "pager"},
		{"incident", "open", "--source", "pager", "--id", "a b"},
		{"incident", "open", "--source", "pager", "--id", "x-->", "--environment", "production"},
		{"incident", "open", "--source", "pager", "--id", "Q1"},
		{"incident", "open", "--source", "pager", "--id", "Q1", "--environment", "production", "--started", "yesterday"},
		{"outcomes", "--source", "pager"},
	} {
		var stdout, stderr bytes.Buffer
		err := run(context.Background(), args, &stdout, &stderr, noEnv)
		var usageErr errUsage
		if !errors.As(err, &usageErr) {
			t.Errorf("%v: want a usage error, got %v", args, err)
		}
	}
}

func TestParseStarted(t *testing.T) {
	for in, want := range map[string]string{
		"2026-11-30T14:05:00Z":      "2026-11-30T14:05:00Z",
		"2026-11-30T15:05:00+01:00": "2026-11-30T14:05:00Z",
		"2026-11-30 14:05":          "2026-11-30T14:05:00Z",
	} {
		got, err := parseStarted(in)
		if err != nil || got.Format(time.RFC3339) != want {
			t.Errorf("parseStarted(%q) = %v, %v", in, got, err)
		}
	}
}
