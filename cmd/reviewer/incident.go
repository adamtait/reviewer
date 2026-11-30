// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/adamtait/reviewer/internal/config"
	"github.com/adamtait/reviewer/internal/ghclient"
)

// incidentLabel is the label merge-gate's stage 2 and the trip job count, and
// the one examples/incident.yml sets.
const incidentLabel = "incident"

// incidentKey is what a source and an ID may hold: they go into a hidden
// marker, so nothing in them may close it or start another.
var incidentKey = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)

// incidentGitHub is what `reviewer incident` reads and writes: the open
// incident issues, a comment, and opening and closing one. Narrow so the tests
// can stand in for it, and so the token it needs is Issues write alone.
type incidentGitHub interface {
	ghclient.IncidentWriter
	ListOpenIssues(ctx context.Context, repo ghclient.Repo, label string) ([]ghclient.Issue, error)
	GetIssue(ctx context.Context, repo ghclient.Repo, number int) (ghclient.Issue, error)
	CreateIssueComment(ctx context.Context, repo ghclient.Repo, number int, body string) (ghclient.IssueComment, error)
}

// incident opens or resolves an incident issue on behalf of another tool: an
// incident tool's automation, a deploy pipeline, or a person. The issue is the
// one record of an incident the rest of this tool reads, so another tool
// connects by writing it here rather than by being read itself
// (docs/designs/data-flywheel.md, Part C; AF-25).
//
// Both verbs are idempotent, keyed by the source tool's own ID, so a webhook
// delivered twice opens one issue and a resolve with nothing open does
// nothing. Unlike a review, a failure exits 1: the caller is automation that
// must know the record was not written.
func incident(ctx context.Context, o options, stdout io.Writer, getenv func(string) string) error {
	verb := strings.TrimPrefix(o.subcommand, "incident ")
	switch {
	case !incidentKey.MatchString(o.source) || !incidentKey.MatchString(o.incidentID):
		return errUsage{errors.New("incident needs --source and --id: letters, digits, '.', '_' or '-', up to 100 each")}
	case verb == "open" && o.environment == "":
		return errUsage{errors.New("incident open needs --environment, where it is happening")}
	}
	var started time.Time
	if verb == "open" {
		var err error
		if started, err = parseStarted(o.started); err != nil {
			return errUsage{err}
		}
	}
	cfg, secrets, err := config.Resolve(o.root, o.config, getenv)
	if err != nil {
		return errUsage{err}
	}
	if o.repo != "" {
		cfg.GitHub.Repo = o.repo
	}
	client, repo, err := githubClient(cfg, secrets)
	if err != nil {
		return err
	}
	in := incidentInput{Source: o.source, ID: o.incidentID, Environment: o.environment, Started: started,
		Shipped: o.shipped, Title: o.title, Note: o.note, DryRun: o.dryRun, Now: time.Now()}
	if verb == "open" {
		return openIncident(ctx, client, repo, in, stdout)
	}
	return resolveIncident(ctx, client, repo, in, stdout)
}

type incidentInput struct {
	Source, ID, Environment string
	Started                 time.Time
	Shipped, Title, Note    string
	DryRun                  bool
	Now                     time.Time
}

// parseStarted reads --started: RFC 3339, or a date and time in UTC. Empty
// means now.
func parseStarted(s string) (time.Time, error) {
	if s == "" {
		return time.Now().UTC(), nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("--started %q: give RFC 3339 (2026-11-30T14:05:00Z) or a UTC date and time (2026-11-30 14:05)", s)
}

func incidentMarker(source, id string) string {
	return fmt.Sprintf("<!-- rv:incident source=%s id=%s -->", source, id)
}

// incidentSettle is how long to wait, in turn, for GitHub's issue lists to
// show a change. They lag a new issue by a few seconds (seen on 2026-11-30:
// absent at once, present after five), so one listing cannot say an incident
// is not open. A variable so the tests need not wait.
var incidentSettle = []time.Duration{3 * time.Second, 5 * time.Second, 10 * time.Second}

// findIncidents are the open incident issues this source and ID opened, oldest
// first. Normally one; more only if two opens raced inside the lag.
func findIncidents(ctx context.Context, client incidentGitHub, repo ghclient.Repo, in incidentInput) ([]ghclient.Issue, error) {
	open, err := client.ListOpenIssues(ctx, repo, incidentLabel)
	if err != nil {
		return nil, err
	}
	var listed []ghclient.Issue
	// The marker counts only as the body's first line, where this command
	// writes it: a note quoting another incident's marker further down must
	// not make this issue that incident's.
	marker := incidentMarker(in.Source, in.ID)
	for i := range open {
		first, _, _ := strings.Cut(open[i].Body, "\n")
		if strings.TrimSpace(first) == marker {
			listed = append(listed, open[i])
		}
	}
	// The list lags a close as it lags an open, so each match is read again:
	// one closed seconds ago is not open.
	var out []ghclient.Issue
	for _, issue := range listed {
		now, err := client.GetIssue(ctx, repo, issue.Number)
		if err != nil {
			return nil, err
		}
		if now.State == "open" {
			out = append(out, now)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Number < out[b].Number })
	return out, nil
}

// settle lists again after each wait in incidentSettle until done says the
// listing shows what it waits for, and returns the last listing.
func settle(ctx context.Context, client incidentGitHub, repo ghclient.Repo, in incidentInput,
	done func([]ghclient.Issue) bool) ([]ghclient.Issue, error) {

	var found []ghclient.Issue
	for _, wait := range incidentSettle {
		select {
		case <-ctx.Done():
			return found, ctx.Err()
		case <-time.After(wait):
		}
		var err error
		if found, err = findIncidents(ctx, client, repo, in); err != nil {
			return found, err
		}
		if done(found) {
			break
		}
	}
	return found, nil
}

func openIncident(ctx context.Context, client incidentGitHub, repo ghclient.Repo, in incidentInput, stdout io.Writer) error {
	existing, err := findIncidents(ctx, client, repo, in)
	if err != nil {
		return errCheckFailed{fmt.Errorf("reading the open incident issues: %w", err)}
	}
	if len(existing) > 0 {
		fmt.Fprintf(stdout, "already open: #%d %s\n", existing[0].Number, existing[0].HTMLURL)
		return nil
	}
	title := in.Title
	if title == "" {
		title = fmt.Sprintf("%s incident %s", in.Source, in.ID)
	}
	title = "Incident: " + strings.Join(strings.Fields(title), " ")
	body := renderIncident(in)
	if in.DryRun {
		fmt.Fprintf(stdout, "would open, labelled %s:\n%s\n\n%s", incidentLabel, title, body)
		return nil
	}
	issue, err := client.CreateIssue(ctx, repo, title, body, []string{incidentLabel})
	if err != nil {
		return errCheckFailed{fmt.Errorf("opening the incident issue: %w", err)}
	}

	// Another open for the same incident may have raced this one inside the
	// lag. Once the list shows this issue, the oldest one with the marker is
	// the incident, and a newer one is closed as its duplicate.
	found, err := settle(ctx, client, repo, in, func(f []ghclient.Issue) bool { return containsIssue(f, issue.Number) })
	if err == nil && len(found) > 0 && found[0].Number != issue.Number && containsIssue(found, issue.Number) {
		original := found[0]
		if _, err := client.CreateIssueComment(ctx, repo, issue.Number, fmt.Sprintf("Duplicate of #%d.", original.Number)); err == nil {
			if err := client.CloseIssue(ctx, repo, issue.Number); err == nil {
				fmt.Fprintf(stdout, "already open: #%d %s (closed #%d, opened at the same time)\n", original.Number, original.HTMLURL, issue.Number)
				return nil
			}
		}
	}
	fmt.Fprintf(stdout, "opened: #%d %s\n", issue.Number, issue.HTMLURL)
	return nil
}

func containsIssue(issues []ghclient.Issue, number int) bool {
	for _, i := range issues {
		if i.Number == number {
			return true
		}
	}
	return false
}

// renderIncident is the issue body, in the same sections as the issue form, so
// a person and a tool file the same record.
func renderIncident(in incidentInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", incidentMarker(in.Source, in.ID))
	fmt.Fprintf(&b, "### Environment\n\n%s\n\n", oneLine(in.Environment))
	shipped := oneLine(in.Shipped)
	if shipped == "" {
		shipped = "_No response_"
	}
	fmt.Fprintf(&b, "### Deployment, release or commit\n\n%s\n\n", shipped)
	fmt.Fprintf(&b, "### Started at\n\n%s\n\n", in.Started.UTC().Format("2006-01-02 15:04 UTC"))
	what := strings.TrimSpace(in.Note)
	if what == "" {
		what = "_No response_"
	}
	fmt.Fprintf(&b, "### What is happening\n\n%s\n\n", what)
	fmt.Fprintf(&b, "Opened by `reviewer incident open` for %s incident `%s`. `reviewer incident resolve --source %s --id %s` closes it.\n",
		in.Source, in.ID, in.Source, in.ID)
	return b.String()
}

func resolveIncident(ctx context.Context, client incidentGitHub, repo ghclient.Repo, in incidentInput, stdout io.Writer) error {
	existing, err := findIncidents(ctx, client, repo, in)
	if err == nil && len(existing) == 0 {
		// An issue opened seconds ago may not be listed yet; an incident
		// left open would hold every merge class shut.
		existing, err = settle(ctx, client, repo, in, func(f []ghclient.Issue) bool { return len(f) > 0 })
	}
	if err != nil {
		return errCheckFailed{fmt.Errorf("reading the open incident issues: %w", err)}
	}
	if len(existing) == 0 {
		fmt.Fprintf(stdout, "no open incident issue for %s %s; nothing to resolve\n", in.Source, in.ID)
		return nil
	}
	comment := fmt.Sprintf("Resolved in %s at %s.", in.Source, in.Now.UTC().Format("2006-01-02 15:04 UTC"))
	if note := strings.TrimSpace(in.Note); note != "" {
		comment += "\n\n" + note
	}
	for _, issue := range existing {
		if in.DryRun {
			fmt.Fprintf(stdout, "would close #%d %s\n", issue.Number, issue.HTMLURL)
			continue
		}
		if _, err := client.CreateIssueComment(ctx, repo, issue.Number, comment); err != nil {
			return errCheckFailed{fmt.Errorf("commenting on #%d: %w", issue.Number, err)}
		}
		if err := client.CloseIssue(ctx, repo, issue.Number); err != nil {
			return errCheckFailed{fmt.Errorf("closing #%d: %w", issue.Number, err)}
		}
		fmt.Fprintf(stdout, "closed: #%d %s\n", issue.Number, issue.HTMLURL)
	}
	return nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
