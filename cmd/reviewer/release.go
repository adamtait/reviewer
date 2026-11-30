// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adamtait/reviewer/internal/config"
	"github.com/adamtait/reviewer/internal/ghclient"
)

// release lists what a deploy shipped: the merged pull requests between two
// refs, or in one deployment, each with its risk labels, whether a person
// reviewed it, and what has happened to it since
// (docs/designs/data-flywheel.md, Part C). Unreviewed pull requests come
// first, because they are the ones to look at when a release goes wrong.
//
// It writes nothing to GitHub. Like the other read-only commands it exits 0
// with a warning when it could read only part of the range.
func release(ctx context.Context, o options, stdout, stderr io.Writer, getenv func(string) string) error {
	switch {
	case o.deployment != 0 && (o.from != "" || o.to != ""):
		return errUsage{errors.New("release takes --deployment ID, or --from REF and --to REF, not both")}
	case o.deployment == 0 && (o.from == "" || o.to == ""):
		return errUsage{errors.New("release needs --from REF and --to REF, or --deployment ID")}
	case o.deployment < 0:
		return errUsage{errors.New("--deployment must be a positive deployment ID")}
	}
	switch o.format {
	case "", "markdown", "csv":
	default:
		return errUsage{fmt.Errorf("--format is markdown or csv, not %q", o.format)}
	}
	cfg, secrets, err := config.Resolve(o.root, o.config, getenv)
	if err != nil {
		return err
	}
	if o.repo != "" {
		cfg.GitHub.Repo = o.repo
	}
	client, repo, err := githubClient(cfg, secrets)
	if err != nil {
		return err
	}
	q := releaseQuery{From: o.from, To: o.to, Deployment: o.deployment, Self: identify(ctx, client, cfg), Now: time.Now()}
	return reportRelease(ctx, client, repo, q, o.format, stdout, stderr)
}

// releaseReader is what release reads: everything outcomes reads, and the
// pull request, the commit range and the deployment records.
type releaseReader interface {
	outcomeReader
	GetPullRequest(ctx context.Context, repo ghclient.Repo, number int) (ghclient.PullRequest, error)
	ListCommitsBetween(ctx context.Context, repo ghclient.Repo, base, head string) (ghclient.CommitRange, error)
	GetDeployment(ctx context.Context, repo ghclient.Repo, id int64) (ghclient.Deployment, error)
	ListDeployments(ctx context.Context, repo ghclient.Repo, environment string) ([]ghclient.Deployment, error)
	ListDeploymentStatuses(ctx context.Context, repo ghclient.Repo, id int64) ([]ghclient.DeploymentStatus, error)
}

type releaseQuery struct {
	From, To   string
	Deployment int64
	// Self is this tool's login, whose risk comment the labels are read from.
	Self string
	Now  time.Time
}

// releaseLookupCap bounds how many commits one run asks GitHub to name the
// pull requests of: one request each.
var releaseLookupCap = 1000

// releaseEntry is one merged pull request in the range.
type releaseEntry struct {
	Number   int
	Title    string
	MergedAt time.Time
	// Outcome is the pull request's record from the outcome measurement, and
	// nil when that could not be read.
	Outcome *prOutcome
}

func (e releaseEntry) reviewed() string {
	switch {
	case e.Outcome == nil:
		return "unknown"
	case e.Outcome.FirstReview == reviewNone:
		return "no"
	}
	return "yes"
}

type releaseReport struct {
	From, To string
	// Rollback is a range whose second ref is behind its first: what the
	// deploy took out, listed newest first.
	Rollback bool
	Diverged bool
	// Deployment and Previous are set for --deployment.
	Deployment, Previous *ghclient.Deployment
	Entries              []releaseEntry
	// Orphans are commits in the range that no pull request introduced.
	Orphans []ghclient.Commit
	// Commits is how many commits the range has; Read how many were looked up.
	Commits, Read int
	// Gap stopped the listing; Notes are what it could not say in full.
	Gap   error
	Notes []string
	// Now is when the listing was made, for the outcome windows.
	Now time.Time
}

func reportRelease(ctx context.Context, client releaseReader, repo ghclient.Repo, q releaseQuery,
	format string, stdout, stderr io.Writer) error {

	r := measureRelease(ctx, client, repo, q)
	if r.Gap != nil {
		fmt.Fprintf(stderr, "reviewer: the listing below is incomplete: %v\n", r.Gap)
	}
	if format == "csv" {
		for _, n := range r.Notes {
			fmt.Fprintf(stderr, "reviewer: %s\n", n)
		}
		return writeReleaseCSV(stdout, r)
	}
	return writeReleaseMarkdown(stdout, r, repo)
}

func measureRelease(ctx context.Context, client releaseReader, repo ghclient.Repo, q releaseQuery) releaseReport {
	r := releaseReport{From: q.From, To: q.To, Now: q.Now}
	if q.Deployment != 0 {
		if err := r.resolveDeployment(ctx, client, repo, q.Deployment); err != nil {
			r.Gap = err
			return r
		}
	}

	rng, err := client.ListCommitsBetween(ctx, repo, r.From, r.To)
	if err != nil {
		r.Gap = fmt.Errorf("comparing %s with %s: %w", r.From, r.To, err)
		return r
	}
	switch rng.Status {
	case "behind":
		// A redeploy of an older ref: what it takes out is what the newer
		// ref had and the older one does not.
		r.Rollback = true
		if rng, err = client.ListCommitsBetween(ctx, repo, r.To, r.From); err != nil {
			r.Gap = fmt.Errorf("comparing %s with %s: %w", r.To, r.From, err)
			return r
		}
	case "diverged":
		r.Diverged = true
	}
	if rng.Truncated {
		r.Notes = append(r.Notes, fmt.Sprintf("the range has %d commits and only %d were read", rng.TotalCommits, len(rng.Commits)))
	}
	r.Commits = rng.TotalCommits

	// Each commit's pull requests, in the order their first commit appears.
	var numbers []int
	seen := map[int]bool{}
	for i, c := range rng.Commits {
		if i == releaseLookupCap {
			r.Notes = append(r.Notes, fmt.Sprintf("only the first %d commits were looked up, the bound for one run", releaseLookupCap))
			break
		}
		prs, err := client.PullRequestsForCommit(ctx, repo, c.SHA)
		if err != nil {
			r.Gap = fmt.Errorf("finding the pull requests of commit %s: %w", shortSHA(c.SHA), err)
			break
		}
		r.Read++
		if len(prs) == 0 {
			r.Orphans = append(r.Orphans, c)
		}
		for _, n := range prs {
			if !seen[n] {
				seen[n] = true
				numbers = append(numbers, n)
			}
		}
	}

	var earliest time.Time
	for _, n := range numbers {
		pr, err := client.GetPullRequest(ctx, repo, n)
		if err != nil {
			r.Gap = fmt.Errorf("reading #%d: %w", n, err)
			break
		}
		// GitHub also names an open pull request whose branch holds the
		// commit; only a merged one shipped it.
		if pr.MergedAt.IsZero() {
			continue
		}
		r.Entries = append(r.Entries, releaseEntry{Number: n, Title: pr.Title, MergedAt: pr.MergedAt})
		if earliest.IsZero() || pr.MergedAt.Before(earliest) {
			earliest = pr.MergedAt
		}
	}

	if len(r.Entries) > 0 {
		// The same measurement `reviewer outcomes` makes, from the earliest
		// merge here to now, so a label here means what it means there.
		outcome := measureOutcomes(ctx, client, repo, outcomeQuery{Since: earliest, Now: q.Now, Self: q.Self})
		if outcome.Gap != nil {
			r.Notes = append(r.Notes, fmt.Sprintf("outcomes could not be read for every pull request: %v", outcome.Gap))
		}
		byNumber := map[int]*prOutcome{}
		for i := range outcome.PRs {
			byNumber[outcome.PRs[i].Number] = &outcome.PRs[i]
		}
		for i := range r.Entries {
			r.Entries[i].Outcome = byNumber[r.Entries[i].Number]
		}
	}

	sort.SliceStable(r.Entries, func(i, j int) bool {
		a, b := r.Entries[i], r.Entries[j]
		if (a.reviewed() == "no") != (b.reviewed() == "no") {
			return a.reviewed() == "no"
		}
		if r.Rollback {
			return a.MergedAt.After(b.MergedAt)
		}
		return a.MergedAt.Before(b.MergedAt)
	})
	return r
}

// resolveDeployment turns a deployment into a range: from the commit of the
// last successful deployment to the same environment before it, to its own.
func (r *releaseReport) resolveDeployment(ctx context.Context, client releaseReader, repo ghclient.Repo, id int64) error {
	d, err := client.GetDeployment(ctx, repo, id)
	if err != nil {
		return fmt.Errorf("reading deployment %d: %w", id, err)
	}
	r.Deployment = &d
	all, err := client.ListDeployments(ctx, repo, d.Environment)
	if err != nil {
		return fmt.Errorf("listing the deployments to %s: %w", d.Environment, err)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	for i := range all {
		prev := all[i]
		if prev.ID == d.ID || !prev.CreatedAt.Before(d.CreatedAt) {
			continue
		}
		statuses, err := client.ListDeploymentStatuses(ctx, repo, prev.ID)
		if err != nil {
			return fmt.Errorf("reading the statuses of deployment %d: %w", prev.ID, err)
		}
		if latestState(statuses) == "success" {
			r.Previous = &prev
			r.From, r.To = prev.SHA, d.SHA
			return nil
		}
	}
	return fmt.Errorf("no successful deployment to %s before deployment %d, so there is no range to list; "+
		"use --from and --to", d.Environment, id)
}

// latestState is a deployment's newest status. GitHub lists them newest
// first, but the order is not relied on.
func latestState(statuses []ghclient.DeploymentStatus) string {
	state, at := "", time.Time{}
	for i, s := range statuses {
		if i == 0 || s.CreatedAt.After(at) {
			state, at = s.State, s.CreatedAt
		}
	}
	return state
}

func (e releaseEntry) outcomeText(now time.Time) string {
	if e.Outcome == nil {
		return "unknown"
	}
	text := e.Outcome.Outcome
	if e.Outcome.By != 0 {
		text += fmt.Sprintf(" by #%d", e.Outcome.By)
	}
	if now.Sub(e.MergedAt) < laterWindow && e.Outcome.Outcome != outcomeReverted && e.Outcome.Outcome != outcomeHotfixed {
		text += ", window open"
	}
	return text
}

func (e releaseEntry) labels() []string {
	if e.Outcome == nil {
		return nil
	}
	return e.Outcome.ToolLabels
}

// cell keeps text a pull request controls to one table cell.
func cell(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.NewReplacer("|", `\|`, "<", "&lt;", ">", "&gt;").Replace(s)
}

func writeReleaseMarkdown(w io.Writer, r releaseReport, repo ghclient.Repo) error {
	b := &strings.Builder{}
	fmt.Fprintf(b, "# Release `%s`...`%s`\n\n", cell(shortRef(r.From)), cell(shortRef(r.To)))
	if d := r.Deployment; d != nil {
		fmt.Fprintf(b, "Deployment %d to %s, of `%s`", d.ID, cell(d.Environment), shortSHA(d.SHA))
		if p := r.Previous; p != nil {
			fmt.Fprintf(b, ", since deployment %d of `%s`, the last successful one to %s before it", p.ID, shortSHA(p.SHA), cell(p.Environment))
		}
		fmt.Fprintf(b, ".\n\n")
	}
	if r.Gap != nil {
		fmt.Fprintf(b, "**This listing is incomplete**: %v\n\n", r.Gap)
	}
	if r.Rollback {
		fmt.Fprintf(b, "**A rollback.** `%s` is behind `%s`, so these are what it takes out, newest first.\n\n",
			cell(shortRef(r.To)), cell(shortRef(r.From)))
	}
	if r.Diverged {
		fmt.Fprintf(b, "`%s` and `%s` have diverged: listed is what `%s` has and `%s` does not.\n\n",
			cell(shortRef(r.From)), cell(shortRef(r.To)), cell(shortRef(r.To)), cell(shortRef(r.From)))
	}
	unreviewed := 0
	for _, e := range r.Entries {
		if e.reviewed() == "no" {
			unreviewed++
		}
	}
	fmt.Fprintf(b, "%s, %d commits: %s, %d with no human review; %s with no pull request.\n\n", repo.String(), r.Commits,
		plural(len(r.Entries), "merged pull request", "merged pull requests"), unreviewed,
		plural(len(r.Orphans), "commit", "commits"))
	for _, n := range r.Notes {
		fmt.Fprintf(b, "Not complete: %s.\n\n", n)
	}

	if len(r.Entries) > 0 {
		fmt.Fprintf(b, "| pull request | merged | reviewed by a person | risk labels | outcome so far |\n")
		fmt.Fprintf(b, "|---|---|---|---|---|\n")
		for _, e := range r.Entries {
			labels := strings.Join(e.labels(), ", ")
			if labels == "" {
				labels = "none"
			}
			fmt.Fprintf(b, "| #%d %s | %s | %s | %s | %s |\n", e.Number, cell(e.Title), e.MergedAt.UTC().Format(time.DateOnly),
				e.reviewed(), labels, e.outcomeText(r.Now))
		}
		fmt.Fprintf(b, "\nRisk labels are the ones in the hidden list of this tool's own risk comment. Outcomes are "+
			"`reviewer outcomes`' labels; a window open means the pull request merged less than 14 days ago, so a "+
			"later change may still come.\n")
	}
	if len(r.Orphans) > 0 {
		fmt.Fprintf(b, "\nCommits no pull request introduced:\n\n")
		for _, c := range r.Orphans {
			fmt.Fprintf(b, "- `%s` %s\n", shortSHA(c.SHA), cell(c.Subject()))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func writeReleaseCSV(w io.Writer, r releaseReport) error {
	out := csv.NewWriter(w)
	if err := out.Write([]string{"kind", "number", "commit", "title", "merged_at", "reviewed",
		"risk_labels_tool", "outcome", "outcome_by", "rollback"}); err != nil {
		return err
	}
	for _, e := range r.Entries {
		outcome, by := "unknown", ""
		if e.Outcome != nil {
			outcome = e.Outcome.Outcome
			if e.Outcome.By != 0 {
				by = strconv.Itoa(e.Outcome.By)
			}
		}
		if err := out.Write([]string{"pull_request", strconv.Itoa(e.Number), "", e.Title,
			e.MergedAt.UTC().Format(time.RFC3339), e.reviewed(), strings.Join(e.labels(), ";"), outcome, by,
			strconv.FormatBool(r.Rollback)}); err != nil {
			return err
		}
	}
	for _, c := range r.Orphans {
		if err := out.Write([]string{"commit", "", c.SHA, c.Subject(), "", "", "", "", "", strconv.FormatBool(r.Rollback)}); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

// shortRef shortens a full commit hash and leaves a tag or branch name alone.
func shortRef(ref string) string {
	if len(ref) == 40 && strings.Trim(ref, "0123456789abcdef") == "" {
		return ref[:7]
	}
	return ref
}
