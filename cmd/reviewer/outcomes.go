// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adamtait/reviewer/internal/config"
	"github.com/adamtait/reviewer/internal/diff"
	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/policy"
	"github.com/adamtait/reviewer/internal/reporters"
	"github.com/adamtait/reviewer/internal/revert"
	"github.com/adamtait/reviewer/internal/risk"
)

// outcomes measures what happened to the pull requests that merged in a window:
// how long they waited for a first approval, which of them touched nothing but
// an allowlist, which were reverted, changed or hotfixed afterwards, whether the
// first human review changed anything, and whether each carried a risk record.
//
// It is the measurement the risk-gated merge design rests on
// (docs/designs/risk-gated-merge.md, Part 3). Before any class of pull request
// merges without a human, there has to be a record of how often that class went
// wrong when a human did look — and a pull request a reviewer sent back counts as
// one that would have been wrong unreviewed. Every heuristic here is checked
// against a hand-audited sample before anyone relies on it.
//
// It writes nothing to GitHub. It is a measurement, not a review or a check, so
// it exits 0 on success and returns ordinary errors otherwise.
func outcomes(ctx context.Context, o options, stdout, stderr io.Writer, getenv func(string) string) error {
	window := o.since
	if window == "" {
		// Ninety days rather than metrics' seven: reverts and hotfixes are rare,
		// and a week of them is not a rate.
		window = "90d"
	}
	since, err := parseSince(window)
	if err != nil {
		return errUsage{err}
	}

	// Validated before any network work, as metrics does.
	switch o.format {
	case "", "markdown", "csv":
	default:
		return errUsage{fmt.Errorf("--format is markdown or csv, not %q", o.format)}
	}
	allow, err := parseAllowlist(o.allowlist)
	if err != nil {
		return errUsage{err}
	}
	snapshot, agents, err := readStageFiles(o.snapshot, o.agents)
	if err != nil {
		return errUsage{err}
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
	q := outcomeQuery{
		Since: since, Now: time.Now(), Allow: allow,
		Self:       identify(ctx, client, cfg),
		Unreviewed: o.unreviewed,
		ByBot:      o.byBot,
		Snapshot:   snapshot, Agents: agents,
		RecomputeRisk: o.recompute,
	}
	return reportOutcomes(ctx, client, repo, q, o.format, stdout, stderr)
}

// readStageFiles reads the ownership snapshot and the agent register rule stage
// 1 is replayed with, when they are given. Either may be absent; a file given
// and not readable is a usage error, found before any call to GitHub.
func readStageFiles(snapshotPath, agentsPath string) (*policy.Snapshot, *policy.Agents, error) {
	var snapshot *policy.Snapshot
	var agents *policy.Agents
	if snapshotPath != "" {
		raw, err := os.ReadFile(snapshotPath)
		if err != nil {
			return nil, nil, fmt.Errorf("--owners-snapshot: %w", err)
		}
		s, err := policy.DecodeSnapshot(raw)
		if err != nil {
			return nil, nil, fmt.Errorf("--owners-snapshot %s: %w", snapshotPath, err)
		}
		snapshot = &s
	}
	if agentsPath != "" {
		raw, err := os.ReadFile(agentsPath)
		if err != nil {
			return nil, nil, fmt.Errorf("--agents: %w", err)
		}
		a, err := policy.DecodeAgents(raw)
		if err != nil {
			return nil, nil, fmt.Errorf("--agents %s: %w", agentsPath, err)
		}
		agents = &a
	}
	return snapshot, agents, nil
}

// outcomeQuery is what one run measures, and how it reports it.
type outcomeQuery struct {
	Since time.Time
	Now   time.Time
	Allow []allowEntry
	// Self is the login this tool posts as, so that somebody else's comment
	// quoting the risk marker is not taken for a record. Empty when it cannot be
	// worked out, and then any author's marker counts, as metrics does.
	Self string
	// Unreviewed narrows the output to the merges no human reviewed. It
	// changes what is printed, not what is read: a later pull request still
	// has to be read to label an earlier one.
	Unreviewed bool
	// ByBot prints one row per bot account instead of the summary.
	ByBot bool
	// Snapshot and Agents are what rule stage 1 is replayed with. Nil when
	// not given.
	Snapshot *policy.Snapshot
	Agents   *policy.Agents
	// RecomputeRisk computes the risk labels at the merge base for each pull
	// request with no risk comment of this tool's own, as `reviewer risk`
	// would have: one merged before the job ran, from a fork, or whose job
	// failed. It costs what the job reads: up to about 30 calls a pull
	// request (the risk map, three CODEOWNERS places, the merge base's time,
	// 20 file histories, the index's run and artifact), and a download of the
	// merge base's index where one is still kept.
	RecomputeRisk bool
}

// outcomeReader is the part of the GitHub API outcomes reads. Narrower than
// *ghclient.REST so the tests can stand in for it, and wider than ghclient.Client
// because the timeline, comparisons, blame and a commit's pull requests are
// reads only this command needs.
type outcomeReader interface {
	riskReader
	ListPullRequestsUpdatedSince(ctx context.Context, repo ghclient.Repo, since time.Time) ([]ghclient.PullRequest, error)
	ListFiles(ctx context.Context, repo ghclient.Repo, number int) ([]ghclient.ChangedFile, error)
	ListReviews(ctx context.Context, repo ghclient.Repo, number int) ([]ghclient.Review, error)
	ListReviewComments(ctx context.Context, repo ghclient.Repo, number int) ([]ghclient.ReviewComment, error)
	ListIssueComments(ctx context.Context, repo ghclient.Repo, number int) ([]ghclient.IssueComment, error)
	ListTimelineEvents(ctx context.Context, repo ghclient.Repo, number int) ([]ghclient.TimelineEvent, error)
	CompareFiles(ctx context.Context, repo ghclient.Repo, base, head string, maxBytes int64) (ghclient.CompareResult, error)
	Compare(ctx context.Context, repo ghclient.Repo, base, head string) (string, error)
	Blame(ctx context.Context, repo ghclient.Repo, sha, path string) ([]ghclient.BlameRange, error)
	PullRequestsForCommit(ctx context.Context, repo ghclient.Repo, sha string) ([]int, error)
	ListPullRequestCommits(ctx context.Context, repo ghclient.Repo, number int) ([]ghclient.PullCommit, bool, error)
	ListCheckRuns(ctx context.Context, repo ghclient.Repo, sha string) ([]ghclient.CheckRun, bool, error)
	GetCombinedStatus(ctx context.Context, repo ghclient.Repo, sha string) (ghclient.CombinedStatus, error)
}

// compareBytes bounds one comparison's response. A comparison larger than this
// is too big to say which files a review's comments were followed by, so the
// first-review label is unknown rather than the command failing.
const compareBytes = 32 << 20

// The labels, as they appear in the output.
const (
	outcomeReverted = "reverted"
	outcomeHotfixed = "hotfixed"
	outcomeModified = "modified-later"
	// outcomeUnchecked is a pull request a later one may have changed, where
	// the blame that would say so could not be read. Clean would be a guess.
	outcomeUnchecked = "not-checked"
	outcomeClean     = "clean"

	reviewChanged   = "changed-after-review"
	reviewUnchanged = "unchanged-after-review"
	reviewNone      = "no-review"
	// reviewUnknown is a first review whose commit GitHub can no longer
	// compare, usually because a force-push left it unreachable, or whose
	// comparison was too large to list in full. Neither label would be true.
	reviewUnknown = "unknown"

	// CI at the merge commit.
	ciSuccess = "success"
	ciFailure = "failure"
	ciNone    = "none"
	// ciUnknown is CI that could not be read, usually because the token
	// has no checks or statuses permission.
	ciUnknown = "unknown"

	// stagePass is a rule stage passed; any other stage value is a reason
	// code from internal/policy, or stageUnknown.
	stagePass = "pass"
	// stageUnknown is a stage whose revision's files could not be read.
	stageUnknown = "unknown"

	// Where a pull request's risk labels came from: the hidden list in this
	// tool's own risk comment, a recomputation at its merge base, or nowhere.
	labelsComment    = "comment"
	labelsRecomputed = "recomputed"
	labelsNone       = "none"
)

// laterWindow is how long after a merge a change to its lines counts against
// it. Later than this, the lines are just code that somebody changed.
const laterWindow = 14 * 24 * time.Hour

// maxListedFiles is the most files GitHub lists for one pull request. A pull
// request with this many may have more, and one of the unlisted ones could be
// anything, so it is never docs-only.
const maxListedFiles = 3000

// riskMarker is the hidden line `reviewer risk` puts in its one comment on a
// pull request (Part 1 of the design). Its labels-list sibling,
// "<!-- rv:risk-labels ... -->", does not contain it.
const riskMarker = "<!-- rv:risk -->"

// riskLabelPrefix starts the name of every GitHub label `reviewer risk` sets.
const riskLabelPrefix = "risk/"

// prOutcome is one merged pull request's record.
type prOutcome struct {
	Number   int
	MergedAt time.Time
	// ReadyAt and ApprovedAt are zero when no human approved it.
	ReadyAt    time.Time
	ApprovedAt time.Time
	// DocsOnly is the strict count: every file added or modified under the
	// allowlist. DocsNative is the native one: every changed path under it,
	// whatever happened to it.
	DocsOnly   bool
	DocsNative bool
	Outcome    string
	// By is the pull request that reverted, hotfixed or modified this one.
	By int
	// Unchecked says why a later change could not be ruled out, when blame
	// could not be read for one. It is set beside modified-later too: a
	// hotfix may be hidden behind what could not be read.
	Unchecked   string
	FirstReview string
	// RiskRecord is whether the pull request carries this tool's risk
	// comment. Fork is whether it came from a fork, whose token cannot post
	// one, so its absence is expected.
	RiskRecord bool
	Fork       bool
	// RiskLabels are its labels under risk/, as GitHub shows them: anybody
	// can set one.
	RiskLabels []string

	// Author and AuthorType are the account that opened it: "User" or "Bot".
	Author, AuthorType string
	HeadSHA, MergeSHA  string
	// CI is the conclusion at the merge commit: success, failure, none or
	// unknown. ciErr says why it is unknown.
	CI    string
	ciErr string
	// Stage1 and Stage2 are the rule stages replayed at the revision first
	// reviewed, or the merged head when nobody reviewed it: pass, a reason
	// code, or unknown.
	Stage1, Stage2 string
	// ToolLabels are the labels in the hidden list of this tool's own risk
	// comment, or, with --recompute-risk, the ones computed at the merge base
	// for a pull request without one; LabelSource says which. Empty when
	// this tool's login is not known and nothing was recomputed, because then
	// no comment's list can be trusted. RiskIncomplete says the record read
	// the file history in part.
	ToolLabels     []string
	LabelSource    string
	RiskIncomplete bool
	// Unjudged are the labels a recomputation could not decide, because an
	// input that would set them could not be read: they may be missing from
	// ToolLabels. riskErr is the first reason.
	Unjudged []string
	riskErr  string
	// FirstReviewer is the first human reviewer. AgentTrailers says whether
	// that account's own merged pull requests in the window carry an agent's
	// Co-authored-by trailer: yes, no, unknown when it merged none, or empty
	// when nobody reviewed.
	FirstReviewer string
	AgentTrailers string
	// ChangesRequested is whether a human requested changes at any point.
	ChangesRequested bool
	// RevertHint is the later pull request whose title or body says it
	// reverted this one, and RevertMatch what their content says: reverted,
	// partial or unknown. Only reverted and partial make the outcome reverted.
	RevertHint  int
	RevertMatch string
	// agentTrailer is whether this pull request's own commits carry one.
	agentTrailer bool
}

// approved reports whether a human approved it, and so whether it has a time
// to first approval at all.
func (p prOutcome) approved() bool { return !p.ApprovedAt.IsZero() }

func (p prOutcome) hoursToApproval() float64 { return p.ApprovedAt.Sub(p.ReadyAt).Hours() }

// outcomeReport is everything one run measured, and what it could not.
type outcomeReport struct {
	// PRs are the pull requests read in full, in the order they merged.
	PRs []prOutcome
	// Merged is how many pull requests merged in the window, read or not.
	Merged int
	// Unread are the merged pull requests not read, because Gap stopped the run.
	Unread []int
	Gap    error
	// HotfixUnchecked counts read pull requests whose window reaches into the
	// unread ones, so a hotfix of theirs may be among what was missed.
	HotfixUnchecked int
	// WindowOpen counts pull requests merged less than laterWindow ago: a
	// change to their lines may not have happened yet.
	WindowOpen int
}

// reportOutcomes measures and prints. A partial measurement is printed, not
// discarded, with the gap stated, for the reason metrics gives: one pull request
// that could not be read is not a reason to report nothing about the rest.
func reportOutcomes(ctx context.Context, client outcomeReader, repo ghclient.Repo, q outcomeQuery,
	format string, stdout, stderr io.Writer) error {

	report := measureOutcomes(ctx, client, repo, q)
	if report.Gap != nil {
		fmt.Fprintf(stderr, "reviewer: the summary below is incomplete: %v\n", report.Gap)
	}
	if report.Merged == 0 && report.Gap == nil {
		fmt.Fprintf(stderr, "reviewer: no pull requests merged since %s\n", q.Since.Format(time.DateOnly))
	}
	if format == "csv" {
		// A CSV has nowhere to say it, and the caveat must reach whoever
		// reads the numbers.
		fmt.Fprintf(stderr, "reviewer: %s and %s %s. %s %s.\n",
			outcomeModified, outcomeHotfixed, attributionCaveat, outcomeHotfixed, intentCaveat)
		fmt.Fprintf(stderr, "reviewer: stage1 and stage2 replay the rule stages without checking %s.\n",
			strings.Join(replayNotChecked, ", "))
		if q.ByBot {
			return writeByBotCSV(stdout, report, q)
		}
		return writeOutcomesCSV(stdout, report, q)
	}
	if q.ByBot {
		return writeByBotMarkdown(stdout, report, repo, q)
	}
	if q.Unreviewed {
		return writeUnreviewedMarkdown(stdout, report, repo, q)
	}
	return writeOutcomesMarkdown(stdout, report, repo, q)
}

// measureOutcomes reads every pull request merged since the cutoff, oldest
// merge first, and labels each one.
func measureOutcomes(ctx context.Context, client outcomeReader, repo ghclient.Repo, q outcomeQuery) outcomeReport {
	var report outcomeReport
	listed, err := client.ListPullRequestsUpdatedSince(ctx, repo, q.Since)
	if err != nil {
		report.Gap = fmt.Errorf("listing pull requests: %w", err)
		return report
	}

	// A pull request merged in the window was updated in it too, so the
	// update-ordered list contains every one of them.
	var merged []ghclient.PullRequest
	for _, pr := range listed {
		if !pr.MergedAt.IsZero() && !pr.MergedAt.Before(q.Since) {
			merged = append(merged, pr)
		}
	}
	sort.SliceStable(merged, func(i, j int) bool {
		if !merged[i].MergedAt.Equal(merged[j].MergedAt) {
			return merged[i].MergedAt.Before(merged[j].MergedAt)
		}
		return merged[i].Number < merged[j].Number
	})
	report.Merged = len(merged)

	// Reverts come from the list alone — title, body, merge time — so they are
	// found even for pull requests whose details were never read.
	reverts := findReverts(merged, repo)

	files := map[int][]ghclient.ChangedFile{}
	for i, pr := range merged {
		record, prFiles, err := readOutcome(ctx, client, repo, pr, q)
		if err != nil {
			report.Gap = err
			for _, rest := range merged[i:] {
				report.Unread = append(report.Unread, rest.Number)
			}
			break
		}
		files[pr.Number] = prFiles
		report.PRs = append(report.PRs, record)
	}

	att := newAttribution(client, repo, merged)
	if q.RecomputeRisk {
		reads := riskReads{gh: client, repo: repo, indexBytes: defaultIndexBytes}
		for i := range report.PRs {
			p := &report.PRs[i]
			if p.LabelSource != labelsNone {
				continue
			}
			// The merge base attribution numbers this pull request's patch
			// against, which is the one `reviewer risk` reads at.
			mergeBase, err := att.mergeBase(ctx, merged[i])
			p.ToolLabels, p.Unjudged, p.RiskIncomplete, p.riskErr = recomputeRisk(ctx, reads, mergeBase, err, files[p.Number])
			p.LabelSource = labelsRecomputed
		}
	}
	for i := range report.PRs {
		p := &report.PRs[i]
		if by := reverts[p.Number]; by != 0 {
			// The title is a hint; the content decides. A revert that was not
			// read, or whose patches cannot be compared, is not counted.
			p.RevertHint, p.RevertMatch = by, revert.Unknown.String()
			if later, read := files[by]; read {
				p.RevertMatch = revert.Match(files[p.Number], later).String()
			}
		}
		if p.RevertMatch == revert.Reverted.String() || p.RevertMatch == revert.Partial.String() {
			// A revert removed its lines, so blame has nothing more to say.
			p.Outcome, p.By = outcomeReverted, p.RevertHint
		} else {
			// report.PRs[i] is merged[i]: both are in merge order, and the
			// read stops at the first failure.
			later := merged[i+1 : len(report.PRs)]
			p.Outcome, p.By, p.Unchecked = att.laterOutcome(ctx, merged[i], later, files)
		}
		if q.Now.Sub(p.MergedAt) < laterWindow {
			report.WindowOpen++
		}
		if len(report.Unread) > 0 && p.Outcome != outcomeReverted && p.Outcome != outcomeHotfixed {
			firstUnread := merged[len(report.PRs)].MergedAt
			if !firstUnread.After(p.MergedAt.Add(laterWindow)) {
				report.HotfixUnchecked++
			}
		}
	}
	agentTrailers(report.PRs)
	return report
}

// agentTrailers fills in, for each pull request a person reviewed, whether
// that reviewer's own merged pull requests in the window carry an agent's
// Co-authored-by trailer: a reviewer who works with an agent may review an
// agent's work differently.
func agentTrailers(prs []prOutcome) {
	authored, trailer := map[string]bool{}, map[string]bool{}
	for _, p := range prs {
		login := strings.ToLower(p.Author)
		authored[login] = true
		trailer[login] = trailer[login] || p.agentTrailer
	}
	for i := range prs {
		reviewer := strings.ToLower(prs[i].FirstReviewer)
		switch {
		case reviewer == "":
		case !authored[reviewer]:
			prs[i].AgentTrailers = "unknown"
		default:
			prs[i].AgentTrailers = yesNo(trailer[reviewer])
		}
	}
}

// agentTrailer finds a Co-authored-by trailer naming a coding agent. The
// names are the ones agents write themselves; an agent that writes none, or
// a person who deletes the line, is not seen.
var agentTrailer = regexp.MustCompile(`(?im)^co-authored-by:.*\b(claude|anthropic|copilot|codex|openai|cursor|devin|aider|gemini|jules)\b`)

// readOutcome reads one pull request's files, reviews and comments and works
// out every label that does not depend on later pull requests.
func readOutcome(ctx context.Context, client outcomeReader, repo ghclient.Repo, pr ghclient.PullRequest,
	q outcomeQuery) (prOutcome, []ghclient.ChangedFile, error) {

	record := prOutcome{
		Number: pr.Number, MergedAt: pr.MergedAt,
		Author: pr.User.Login, AuthorType: pr.User.Type, HeadSHA: pr.Head.SHA, MergeSHA: pr.MergeCommitSHA,
	}
	// A deleted fork's head repository reads as null, so its pull request
	// counts as the repository's own and its missing record is reported:
	// listing one too many is the safer error for a check that every pull
	// request has one.
	record.Fork = pr.Head.Repo != nil && !strings.EqualFold(pr.Head.Repo.FullName, repo.String())
	for _, l := range pr.Labels {
		if strings.HasPrefix(l.Name, riskLabelPrefix) {
			record.RiskLabels = append(record.RiskLabels, l.Name)
		}
	}

	files, err := client.ListFiles(ctx, repo, pr.Number)
	if err != nil {
		return record, nil, fmt.Errorf("reading the files of #%d: %w", pr.Number, err)
	}
	record.DocsOnly = docsOnly(files, q.Allow)
	record.DocsNative = docsOnlyNative(files, q.Allow)

	reviews, err := client.ListReviews(ctx, repo, pr.Number)
	if err != nil {
		return record, nil, fmt.Errorf("reading the reviews of #%d: %w", pr.Number, err)
	}
	human := humanReviews(reviews, pr.User.Login)
	for _, r := range human {
		record.ChangesRequested = record.ChangesRequested || r.State == "CHANGES_REQUESTED"
	}
	if len(human) > 0 {
		record.FirstReviewer = human[0].User.Login
	}

	commits, commitsMore, err := client.ListPullRequestCommits(ctx, repo, pr.Number)
	if err != nil {
		return record, nil, fmt.Errorf("reading the commits of #%d: %w", pr.Number, err)
	}
	for _, c := range commits {
		record.agentTrailer = record.agentTrailer || agentTrailer.MatchString(c.Commit.Message)
	}
	record.Stage1, record.Stage2 = ruleStages(ctx, client, repo, pr, files, human, commits, commitsMore, q, record.Fork)
	record.CI, record.ciErr = ciAt(ctx, client, repo, pr.MergeCommitSHA)

	for _, r := range human {
		if r.State != "APPROVED" {
			continue
		}
		record.ApprovedAt = r.SubmittedAt
		// The timeline is read only when there is an approval to time: it
		// is one more request per pull request, and without an approval
		// there is nothing to measure from it.
		events, err := client.ListTimelineEvents(ctx, repo, pr.Number)
		if err != nil {
			return record, nil, fmt.Errorf("reading the timeline of #%d: %w", pr.Number, err)
		}
		record.ReadyAt = readyAt(pr.CreatedAt, events, r.SubmittedAt)
		break
	}

	if len(human) == 0 {
		record.FirstReview = reviewNone
	} else {
		record.FirstReview, err = firstReviewLabel(ctx, client, repo, pr, human[0])
		if err != nil {
			return record, nil, err
		}
	}

	comments, err := client.ListIssueComments(ctx, repo, pr.Number)
	if err != nil {
		return record, nil, fmt.Errorf("reading the comments of #%d: %w", pr.Number, err)
	}
	record.RiskRecord = hasRiskRecord(comments, q.Self)
	record.LabelSource = labelsNone
	if own, labels := findRiskComment(comments, q.Self); own != nil && q.Self != "" {
		record.LabelSource = labelsComment
		for _, l := range labels {
			record.ToolLabels = append(record.ToolLabels, string(l))
		}
		record.RiskIncomplete = len(reporters.ParseRiskIncomplete(own.Body)) > 0
	}
	return record, files, nil
}

// recomputeRisk works out the labels `reviewer risk` would have set on a pull
// request at its merge base, from the same inputs and with the same rules, for
// one that has no record of its own. It writes nothing.
//
// unjudged are the labels it could not decide, because an input that would
// set them could not be read, and why says the first reason. The job keeps
// such a label if it set it before; here there is no before, so the label is
// reported as undecided rather than as absent.
func recomputeRisk(ctx context.Context, reads riskReads, mergeBase string, mergeBaseErr error,
	files []ghclient.ChangedFile) (labels, unjudged []string, incomplete bool, why string) {

	held := map[risk.Label]bool{}
	var in risk.Input
	for _, f := range files {
		in.Files = append(in.Files, risk.File{Path: f.Filename, PreviousPath: f.PreviousFilename})
	}
	mapProblems := reads.atMergeBase(ctx, mergeBase, mergeBaseErr, files, &in, held)
	rec := risk.Compute(in)

	// Why each label could not be decided, from the input that would set it.
	reason := func(l risk.Label) string {
		switch {
		case len(files) >= maxListedFiles:
			// What GitHub did not list could hold any label.
			return fmt.Sprintf("GitHub listed only the first %d changed files", len(files))
		case mergeBaseErr != nil:
			return fmt.Sprintf("could not find the merge base: %v", mergeBaseErr)
		case l == risk.LabelWide:
			return in.OwnersUnavailable
		case l == risk.LabelHistory && in.HistoryUnavailable != "":
			return in.HistoryUnavailable
		case l == risk.LabelHistory:
			return in.HistoryIncomplete
		case l == risk.LabelReach:
			return in.ReachUnavailable
		case len(mapProblems) > 0:
			return mapProblems[0]
		}
		return ""
	}
	if len(files) >= maxListedFiles {
		for _, l := range risk.All {
			held[l] = true
		}
	}
	for _, l := range risk.All {
		switch {
		case rec.Has(l):
			labels = append(labels, string(l))
		case held[l]:
			unjudged = append(unjudged, string(l))
			if why == "" {
				why = reason(l)
			}
		}
	}
	return labels, unjudged, len(rec.Incomplete) > 0, why
}

// ruleStages replays rule stages 1 and 2 as they would have decided at the
// revision a person first reviewed, which is the head a gate would have been
// asked about: before that review, nothing a person did had excluded it. With
// no human review, the revision is the merged head.
//
// What a replay cannot know is left out and said: write permission now says
// nothing about a pull request merged months ago, and the kill switch,
// pauses, incidents, caps and size limits are what the gate reads live.
// Whether the revision was a draft is not known either.
func ruleStages(ctx context.Context, client outcomeReader, repo ghclient.Repo, pr ghclient.PullRequest,
	files []ghclient.ChangedFile, human []ghclient.Review, commits []ghclient.PullCommit, commitsMore bool,
	q outcomeQuery, fork bool) (string, string) {

	revision, at := pr.Head.SHA, pr.MergedAt
	if len(human) > 0 {
		revision, at = human[0].CommitID, human[0].SubmittedAt
	}
	stageFiles, complete := files, len(files) < maxListedFiles
	if revision != pr.Head.SHA {
		compared, err := client.CompareFiles(ctx, repo, pr.Base.SHA, revision, compareBytes)
		if err != nil {
			// Usually a revision a force-push left unreachable.
			return stageUnknown, stageUnknown
		}
		stageFiles, complete = compared.Files, !compared.Truncated
	}

	in := policy.Input{
		At: at, Author: pr.User.Login, AuthorIsBot: pr.User.Type == "Bot", Fork: fork,
		Agents: q.Agents, Snapshot: q.Snapshot, FilesComplete: complete,
	}
	if !commitsMore {
		// The commits up to the revision, oldest first. A revision not
		// among them was force-pushed away, and its commits are not known.
		for _, c := range commits {
			login := ""
			if c.Author != nil {
				login = c.Author.Login
			}
			in.CommitAuthors = append(in.CommitAuthors, login)
			if c.SHA == revision {
				in.CommitsKnown = true
				break
			}
		}
		if !in.CommitsKnown {
			in.CommitAuthors = nil
		}
	}
	for _, f := range stageFiles {
		in.Files = append(in.Files, policy.File{
			Path: f.Filename, PreviousPath: f.PreviousFilename, Status: f.Status,
			PatchMissing: f.Patch == "", Changes: f.Changes,
		})
	}
	return stageResult(policy.Stage1(in)), stageResult(policy.Stage2(in))
}

func stageResult(passed bool, why policy.Reason) string {
	if passed {
		return stagePass
	}
	return string(why)
}

// replayNotChecked is what every replayed stage leaves out, said wherever the
// stages are counted.
var replayNotChecked = append(policy.NotChecked(policy.Input{CommitsKnown: true}), "drafts")

// ciAt is the CI conclusion at a commit: failure if any check run or status
// failed, success if every one succeeded, and otherwise none. Neutral and
// skipped check runs count as succeeded, as GitHub's required checks treat
// them. A read that fails gives unknown, with why, and does not stop the run:
// a token without checks permission would otherwise stop every one.
func ciAt(ctx context.Context, client outcomeReader, repo ghclient.Repo, sha string) (string, string) {
	if sha == "" {
		return ciNone, ""
	}
	runs, more, err := client.ListCheckRuns(ctx, repo, sha)
	if err != nil {
		return ciUnknown, fmt.Sprintf("reading the check runs of %s: %v", shortSHA(sha), err)
	}
	status, err := client.GetCombinedStatus(ctx, repo, sha)
	if err != nil {
		return ciUnknown, fmt.Sprintf("reading the statuses of %s: %v", shortSHA(sha), err)
	}
	return ciConclusion(runs, more, status), ""
}

func ciConclusion(runs []ghclient.CheckRun, more bool, status ghclient.CombinedStatus) string {
	total, ok := 0, 0
	for _, r := range runs {
		total++
		if r.Status != "completed" {
			continue
		}
		switch r.Conclusion {
		case "failure", "timed_out", "cancelled", "action_required", "startup_failure":
			return ciFailure
		case "success", "neutral", "skipped":
			ok++
		}
	}
	for _, st := range status.Statuses {
		total++
		switch st.State {
		case "failure", "error":
			return ciFailure
		case "success":
			ok++
		}
	}
	if total > 0 && ok == total && !more {
		return ciSuccess
	}
	return ciNone
}

// hasRiskRecord reports whether one of the comments is this tool's risk record.
//
// Authorship, not just the marker, for the reason metrics gives: a human who
// quotes the record in a comment of their own has not made one.
func hasRiskRecord(comments []ghclient.IssueComment, self string) bool {
	for _, c := range comments {
		if self != "" && c.User.Login != self {
			continue
		}
		if strings.Contains(c.Body, riskMarker) {
			return true
		}
	}
	return false
}

// humanReviews are the submitted reviews by somebody other than the author and
// other than a bot, earliest first.
//
// The author is left out because replying to a review thread submits a review
// of its own, which is not anybody reviewing. Bots are left out because the
// question is what a human caught — this tool's own comments arrive as reviews
// too.
func humanReviews(reviews []ghclient.Review, author string) []ghclient.Review {
	var out []ghclient.Review
	for _, r := range reviews {
		if r.SubmittedAt.IsZero() || r.State == "PENDING" {
			continue
		}
		if r.User.Type == "Bot" || (author != "" && r.User.Login == author) {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].SubmittedAt.Before(out[j].SubmittedAt) })
	return out
}

// readyAt is when the pull request started waiting for the review that
// approved it: the last time it was marked ready for review before that
// approval, or its creation if it was never a draft.
//
// The last rather than the first: a pull request sent back to draft was not
// waiting for anybody, and counting that time charges reviewers for it.
func readyAt(created time.Time, events []ghclient.TimelineEvent, approved time.Time) time.Time {
	ready := created
	for _, e := range events {
		if e.Event != "ready_for_review" || e.CreatedAt.IsZero() || e.CreatedAt.After(approved) {
			continue
		}
		if e.CreatedAt.After(ready) {
			ready = e.CreatedAt
		}
	}
	return ready
}

// firstReviewLabel says whether the first human review changed the pull request.
//
// The question is about the revision a human first looked at, not the one that
// merged: a problem the reviewer caught and the author fixed is the evidence
// that matters when a merge class is tested against history.
func firstReviewLabel(ctx context.Context, client outcomeReader, repo ghclient.Repo, pr ghclient.PullRequest,
	first ghclient.Review) (string, error) {

	if first.CommitID == pr.Head.SHA {
		return reviewUnchanged, nil
	}

	comments, err := client.ListReviewComments(ctx, repo, pr.Number)
	if err != nil {
		return "", fmt.Errorf("reading the review comments of #%d: %w", pr.Number, err)
	}
	commented := map[string]bool{}
	for _, c := range comments {
		if c.PullRequestReviewID == first.ID && c.Path != "" {
			commented[c.Path] = true
		}
	}
	// A review that approved or commented without pointing at any line asked
	// for nothing, so nothing that followed was a response to it.
	if first.State != "CHANGES_REQUESTED" && len(commented) == 0 {
		return reviewUnchanged, nil
	}

	compared, err := client.CompareFiles(ctx, repo, first.CommitID, pr.Head.SHA, compareBytes)
	if errors.Is(err, ghclient.ErrNotFound) || errors.Is(err, ghclient.ErrCompareTooLarge) {
		return reviewUnknown, nil
	}
	if err != nil {
		return "", fmt.Errorf("comparing #%d's first-reviewed commit with its merged head: %w", pr.Number, err)
	}
	for _, f := range compared.Files {
		// Changes requested with no line comments named no file, so any
		// later change answers it.
		if len(commented) == 0 || commented[f.Filename] || (f.PreviousFilename != "" && commented[f.PreviousFilename]) {
			return reviewChanged, nil
		}
	}
	if compared.Truncated {
		return reviewUnknown, nil
	}
	return reviewUnchanged, nil
}

// revertBody matches GitHub's revert body, "Reverts owner/repo#123", and the
// short form a person writes by hand, "Reverts #123".
var revertBody = regexp.MustCompile(`\bReverts (?:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+))?#(\d+)\b`)

// revertTitle matches a revert written by hand that names its target at the
// start of the title: "Revert #34; record ADR 0007", "Revert owner/repo#34".
var revertTitle = regexp.MustCompile(`(?i)^revert(?:s|ed)?:?\s+(?:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+))?#(\d+)\b`)

// findReverts maps each reverted pull request to the earliest later one that
// reverted it.
//
// Two forms count. GitHub's own needs both halves of its convention: the title
// alone matches a revert of a different pull request with the same title, and
// the body alone matches a description that merely mentions one. A title that
// starts "Revert #N" names its target outright and counts by itself; a pilot
// run found a hand-written revert in that form labelled hotfixed instead.
func findReverts(merged []ghclient.PullRequest, repo ghclient.Repo) map[int]int {
	mergedAt := map[int]time.Time{}
	for _, pr := range merged {
		mergedAt[pr.Number] = pr.MergedAt
	}
	reverts := map[int]int{}
	for _, pr := range merged {
		var found [][]string
		switch {
		case strings.HasPrefix(pr.Title, `Revert "`):
			found = revertBody.FindAllStringSubmatch(pr.Body, -1)
		case revertTitle.MatchString(pr.Title):
			found = revertTitle.FindAllStringSubmatch(pr.Title, 1)
		default:
			continue
		}
		for _, m := range found {
			if m[1] != "" && !strings.EqualFold(m[1], repo.String()) {
				continue
			}
			target, err := strconv.Atoi(m[2])
			if err != nil || target == pr.Number {
				continue
			}
			at, ok := mergedAt[target]
			if !ok || !pr.MergedAt.After(at) {
				continue
			}
			// merged is in merge order, so the first revert seen is the
			// earliest.
			if reverts[target] == 0 {
				reverts[target] = pr.Number
			}
		}
	}
	return reverts
}

// laterOutcome labels a pull request P by what the pull requests merged in the
// fourteen days after it did to its lines: hotfixed, modified-later,
// not-checked or clean, with the later pull request that decided it and, when
// some blame could not be read, why.
//
// A later pull request L counts against P when a line L removed or changed was
// last written by a commit of P's. Blame, run at the merge base L's patch is
// numbered against, names the commit that last wrote each removed line, and
// GitHub names the pull request that introduced that commit: P's squash
// commit, one of its rebased commits, or a commit of the branch a merge commit
// brought in. That replaces comparing the line numbers each patch reports,
// which a pull request merged in between could shift; blame follows the lines
// to where they are when L starts from them.
//
// What it cannot see, it does not claim. A line of P's that somebody changed
// again before L is credited to that change, not to P. A later pull request
// whose merge base predates P's merge never saw P's lines, so changed none of
// them, and is not counted. A merge base GitHub cannot work out, a file blame
// cannot read there, and a commit past the lookup bound leave P not-checked
// rather than clean.
//
// A hotfix is preferred to a modification wherever both occur, because a fix
// is the stronger claim about P.
func (a *attribution) laterOutcome(ctx context.Context, p ghclient.PullRequest, later []ghclient.PullRequest,
	files map[int][]ghclient.ChangedFile) (string, int, string) {

	// Only files P left behind have lines of P's in them.
	touched := map[string]bool{}
	for _, f := range files[p.Number] {
		if f.Status != "removed" {
			touched[f.Filename] = true
		}
	}

	modifiedBy, unchecked := 0, ""
	for _, l := range later {
		if !l.MergedAt.After(p.MergedAt) {
			continue
		}
		if l.MergedAt.Sub(p.MergedAt) > laterWindow {
			// later is in merge order, so every one after this is later too.
			break
		}
		changed, why := a.changesLinesOf(ctx, p, l, files[l.Number], touched)
		if why != "" && unchecked == "" {
			unchecked = why
		}
		if !changed {
			continue
		}
		if fixes(l, p.Number, a.repo) {
			return outcomeHotfixed, l.Number, ""
		}
		if modifiedBy == 0 {
			modifiedBy = l.Number
		}
	}
	switch {
	case modifiedBy != 0:
		return outcomeModified, modifiedBy, unchecked
	case unchecked != "":
		return outcomeUnchecked, 0, unchecked
	}
	return outcomeClean, 0, ""
}

// changesLinesOf reports whether a later pull request L removed or changed a
// line a commit of P's last wrote, and, when it could not tell for some file,
// why.
//
// One blame per file both touched, and only for a file L removed lines from: a
// pure addition changes nobody's lines.
func (a *attribution) changesLinesOf(ctx context.Context, p, l ghclient.PullRequest,
	lFiles []ghclient.ChangedFile, touched map[string]bool) (bool, string) {

	why := ""
	note := func(reason string) {
		if why == "" {
			why = reason
		}
	}
	for _, f := range lFiles {
		// The file as it was before L, which is where P's lines were:
		// renamed or not.
		name := f.Filename
		if f.PreviousFilename != "" {
			name = f.PreviousFilename
		}
		if !touched[name] || f.Status == "added" {
			continue
		}
		removed := diff.BaseLines(f.Patch)
		if len(removed) == 0 {
			// GitHub leaves the patch out of a diff too large to send, and
			// then only the count says lines went.
			if f.Patch == "" && f.Deletions > 0 {
				note(fmt.Sprintf("GitHub sent no patch for %s in #%d", name, l.Number))
			}
			continue
		}
		base, err := a.mergeBase(ctx, l)
		if err != nil {
			note(fmt.Sprintf("finding #%d's merge base: %v", l.Number, err))
			continue
		}
		ranges, err := a.blame(ctx, base, name)
		if err != nil {
			note(fmt.Sprintf("blaming %s at #%d's merge base: %v", name, l.Number, err))
			continue
		}
		credited, err := a.credits(ctx, removed, ranges, p, l)
		if credited {
			return true, ""
		}
		if err != nil {
			note(err.Error())
		}
	}
	return false, why
}

// commitLookupCap bounds how many commits one run asks GitHub to name the pull
// requests of. Each is a request, and a later pull request that rewrites old
// code can name dozens of commits nobody in the window wrote, so without a
// bound one large cleanup could spend the rate limit. A variable so the tests
// can lower it.
var commitLookupCap = 200

// attribution works out whose lines a later pull request removed, and keeps
// what it asked GitHub so that nothing is asked twice: several earlier pull
// requests can share a later one, its merge base, a file, and the commits
// blame names in it.
type attribution struct {
	client outcomeReader
	repo   ghclient.Repo
	// mergeCommits maps the merge commit of every pull request merged in the
	// window, lower-cased, to its number. A blamed commit found here needs no
	// lookup: a merge's own commit belongs to the pull request it merged.
	mergeCommits map[string]int
	mergeBases   map[int]shaResult
	blames       map[string]blameResult
	commitPulls  map[string]pullsResult
	lookups      int
}

type shaResult struct {
	sha string
	err error
}

type blameResult struct {
	ranges []ghclient.BlameRange
	err    error
}

type pullsResult struct {
	numbers []int
	err     error
}

func newAttribution(client outcomeReader, repo ghclient.Repo, merged []ghclient.PullRequest) *attribution {
	a := &attribution{
		client: client, repo: repo,
		mergeCommits: map[string]int{},
		mergeBases:   map[int]shaResult{},
		blames:       map[string]blameResult{},
		commitPulls:  map[string]pullsResult{},
	}
	for _, pr := range merged {
		if pr.MergeCommitSHA != "" {
			a.mergeCommits[strings.ToLower(pr.MergeCommitSHA)] = pr.Number
		}
	}
	return a
}

// mergeBase is the commit L's patch is numbered against: the merge base of
// its base and head, not its base, which is where the base branch stood when
// GitHub last updated L and may hold lines L's patch never saw.
func (a *attribution) mergeBase(ctx context.Context, l ghclient.PullRequest) (string, error) {
	if r, ok := a.mergeBases[l.Number]; ok {
		return r.sha, r.err
	}
	var r shaResult
	if l.Base.SHA == "" || l.Head.SHA == "" {
		r.err = errors.New("GitHub gave no base or head commit")
	} else {
		r.sha, r.err = a.client.Compare(ctx, a.repo, l.Base.SHA, l.Head.SHA)
	}
	a.mergeBases[l.Number] = r
	return r.sha, r.err
}

func (a *attribution) blame(ctx context.Context, sha, path string) ([]ghclient.BlameRange, error) {
	key := sha + "\x00" + path
	if r, ok := a.blames[key]; ok {
		return r.ranges, r.err
	}
	ranges, err := a.client.Blame(ctx, a.repo, sha, path)
	a.blames[key] = blameResult{ranges: ranges, err: err}
	return ranges, err
}

// credits reports whether blame credits any of the removed lines to a commit
// of P's that is not also L's, and, when a commit could not be looked up, why.
//
// A commit both pull requests carry, as when L was branched from P's branch,
// is not P's line being changed by somebody else, so it does not count.
func (a *attribution) credits(ctx context.Context, lines []int, ranges []ghclient.BlameRange,
	p, l ghclient.PullRequest) (bool, error) {

	var commits []string
	seen := map[string]bool{}
	for _, line := range lines {
		commit := strings.ToLower(blamedAt(ranges, line))
		if commit == "" || seen[commit] {
			continue
		}
		seen[commit] = true
		// P's own merge commit answers without a lookup, so it is looked
		// for before anything spends one.
		if strings.EqualFold(commit, p.MergeCommitSHA) {
			return true, nil
		}
		commits = append(commits, commit)
	}

	var failed error
	for _, commit := range commits {
		if _, ok := a.mergeCommits[commit]; ok {
			// Another pull request's merge, and not P's: that was checked.
			continue
		}
		pulls, err := a.pullsOf(ctx, commit)
		if err != nil {
			if failed == nil {
				failed = err
			}
			continue
		}
		if slices.Contains(pulls, p.Number) && !slices.Contains(pulls, l.Number) {
			return true, nil
		}
	}
	return false, failed
}

// pullsOf names the pull requests GitHub associates with a commit, within the
// run's lookup bound.
func (a *attribution) pullsOf(ctx context.Context, commit string) ([]int, error) {
	if r, ok := a.commitPulls[commit]; ok {
		return r.numbers, r.err
	}
	if a.lookups >= commitLookupCap {
		return nil, fmt.Errorf("reached the bound of %d commit lookups in one run before commit %s",
			commitLookupCap, shortSHA(commit))
	}
	a.lookups++
	numbers, err := a.client.PullRequestsForCommit(ctx, a.repo, commit)
	if err != nil {
		err = fmt.Errorf("finding the pull requests of commit %s: %w", shortSHA(commit), err)
	}
	a.commitPulls[commit] = pullsResult{numbers: numbers, err: err}
	return numbers, err
}

// blamedAt is the commit blame credits a line to, or "" when no range holds it.
func blamedAt(ranges []ghclient.BlameRange, line int) string {
	for _, r := range ranges {
		if line >= r.StartLine && line <= r.EndLine {
			return r.Commit
		}
	}
	return ""
}

func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// fixWord is a word in a later pull request's title or branch that says it
// fixes something. Whole words only, bounded by anything that is not a letter,
// so "fix(model):", "fix:", "hotfix/login" and "bugfix-y" count, with a
// branch's "/", "-" and "_" as separators, and "fixture", "prefix" and
// "debugging" do not.
var fixWord = regexp.MustCompile(
	`(?i)(^|[^a-z])(fix|fixes|fixed|hotfix|bugfix|bug|regression|regress|revert|reverts)([^a-z]|$)`)

// fixes reports whether a later pull request says it is a fix: in its title or
// branch, or in its body by a phrase that links it to the pull request whose
// lines it changed. A judgement about intent from a few words, which is why
// the hotfixed label is audited by hand.
//
// The body is held to the linking phrase because a description is long. Run
// over one, a loose word match found "fixture" and "fixing what review found"
// in nearly every milestone's description and called it a fix of the one
// before, and a bare "#12" there is more often "the plan in #12" than a claim
// that #12 was wrong.
func fixes(l ghclient.PullRequest, target int, repo ghclient.Repo) bool {
	if fixWord.MatchString(l.Title) || fixWord.MatchString(l.Head.Ref) {
		return true
	}
	// \b after the number: "#12" names twelve, and "#123" does not.
	linked := regexp.MustCompile(`(?i)\b(fix(es|ed)?|resolve[sd]?|close[sd]?|revert(s|ed)?|` +
		`regression (from|in|introduced (by|in)))\s+(` + regexp.QuoteMeta(repo.String()) + `)?#` +
		strconv.Itoa(target) + `\b`)
	return linked.MatchString(l.Body)
}

// allowEntry is one --allowlist directory, as the path segments it must start
// with. Each segment may be a path.Match pattern.
type allowEntry struct {
	raw      string
	segments []string
}

// parseAllowlist reads the --allowlist directories.
//
// Directories only, never a file extension: the design's allowlist rule is that
// "*.md" also matches markdown that code reads, agent instruction files and
// workflow documentation, and a directory is something a person chose to put
// prose in. The first segment must be a literal name for the same reason — a
// leading wildcard is an extension rule by another route.
func parseAllowlist(entries []string) ([]allowEntry, error) {
	var out []allowEntry
	for _, raw := range entries {
		entry := strings.TrimSpace(raw)
		if strings.Contains(entry, "*.") {
			return nil, fmt.Errorf("--allowlist takes directories, not file extensions: %q", raw)
		}
		dir := strings.TrimSuffix(entry, "/**")
		markedDir := dir != entry || strings.HasSuffix(dir, "/")
		dir = strings.TrimSuffix(dir, "/")
		if dir == "" || strings.HasPrefix(dir, "/") {
			return nil, fmt.Errorf("--allowlist takes a directory relative to the repository root, not %q", raw)
		}
		segments := strings.Split(dir, "/")
		last := segments[len(segments)-1]
		if !markedDir && strings.LastIndex(last, ".") > 0 {
			// "README.md" names a file. A directory with a dot in its name
			// is written with a trailing slash, which says which was meant.
			return nil, fmt.Errorf("--allowlist takes directories, not files: %q (write a directory with a dot in its name as %q)", raw, dir+"/")
		}
		for i, seg := range segments {
			if seg == "" || seg == "." || seg == ".." || strings.Contains(seg, "**") {
				return nil, fmt.Errorf("--allowlist %q: only a trailing /** is supported, and no empty, . or .. segments", raw)
			}
			if _, err := path.Match(seg, ""); err != nil {
				return nil, fmt.Errorf("--allowlist %q: %v", raw, err)
			}
			if i == 0 && strings.ContainsAny(seg, `*?[\`) {
				return nil, fmt.Errorf("--allowlist %q: the first directory must be named, not a pattern", raw)
			}
		}
		out = append(out, allowEntry{raw: entry, segments: segments})
	}
	return out, nil
}

// contains reports whether a file sits somewhere under the directory.
func (a allowEntry) contains(file string) bool {
	parts := strings.Split(file, "/")
	// Strictly under: the directory's own name as a file is not inside it.
	if len(parts) <= len(a.segments) {
		return false
	}
	for i, seg := range a.segments {
		if ok, _ := path.Match(seg, parts[i]); !ok {
			return false
		}
	}
	return true
}

func allowed(file string, allow []allowEntry) bool {
	for _, a := range allow {
		if a.contains(file) {
			return true
		}
	}
	return false
}

// docsOnly reports whether every file was added or modified under the allowlist.
//
// Deny by default. A removal is not docs-only even inside the allowlist: what
// referred to the file is outside the diff. A rename is not either, and its old
// name is checked as well as its new one, because moving a workflow into docs/
// deletes a workflow.
func docsOnly(files []ghclient.ChangedFile, allow []allowEntry) bool {
	if len(allow) == 0 || len(files) == 0 || len(files) >= maxListedFiles {
		return false
	}
	for _, f := range files {
		if f.Status != "added" && f.Status != "modified" {
			return false
		}
		if !allowed(f.Filename, allow) {
			return false
		}
		if f.PreviousFilename != "" && !allowed(f.PreviousFilename, allow) {
			return false
		}
	}
	return true
}

// docsOnlyNative reports whether every changed path was under the allowlist,
// whatever happened to it: what GitHub's own settings can see, which is a path
// and not what was done to it (Part 2 of the design). A removal and a rename
// within the allowlist count; a rename out of anywhere else still does not,
// because its old path is a changed path too.
func docsOnlyNative(files []ghclient.ChangedFile, allow []allowEntry) bool {
	if len(allow) == 0 || len(files) == 0 || len(files) >= maxListedFiles {
		return false
	}
	for _, f := range files {
		if !allowed(f.Filename, allow) {
			return false
		}
		if f.PreviousFilename != "" && !allowed(f.PreviousFilename, allow) {
			return false
		}
	}
	return true
}

// attributionCaveat is said of modified-later and hotfixed wherever they are
// counted, and intentCaveat of hotfixed alone.
const (
	attributionCaveat = "find a later change by blame at the later pull request's merge base, crediting " +
		"each line it removed to the pull request GitHub says introduced the commit that last wrote it, " +
		"however that pull request was merged. A line changed again in between is credited to the change " +
		"in between; a later pull request that branched before this one merged never saw its lines and is " +
		"not counted; and a file blame cannot read at the merge base leaves the pull request not-checked"
	intentCaveat = "also judges intent from the later pull request's title, body and branch, so audit it " +
		"by hand before relying on it"
)

// writeGap says what a partial read left out, when it did.
func writeGap(b *strings.Builder, r outcomeReport) {
	if r.Gap == nil {
		return
	}
	fmt.Fprintf(b, "**This summary is incomplete**: %d of %d merged pull requests were read (%v).",
		len(r.PRs), r.Merged, r.Gap)
	if len(r.Unread) > 0 {
		fmt.Fprintf(b, " Not read: %s.", numberList(r.Unread))
	}
	if r.HotfixUnchecked > 0 {
		fmt.Fprintf(b, " %s could not be checked for a hotfix among them.",
			plural(r.HotfixUnchecked, "read pull request", "read pull requests"))
	}
	fmt.Fprintf(b, "\n\n")
}

func writeOutcomesMarkdown(w io.Writer, r outcomeReport, repo ghclient.Repo, q outcomeQuery) error {
	b := &strings.Builder{}
	fmt.Fprintf(b, "# Outcomes of merged pull requests\n\n")
	fmt.Fprintf(b, "%s, %s merged since %s.\n\n",
		repo.String(), plural(r.Merged, "pull request", "pull requests"), q.Since.Format(time.DateOnly))
	writeGap(b, r)

	if len(r.PRs) == 0 {
		if r.Gap == nil {
			fmt.Fprintf(b, "No pull requests merged in the window.\n")
		}
		_, err := io.WriteString(w, b.String())
		return err
	}

	var hours []float64
	counts := map[string]int{}
	strict, native := 0, 0
	for _, p := range r.PRs {
		if p.approved() {
			hours = append(hours, p.hoursToApproval())
		}
		if p.DocsOnly {
			strict++
		}
		if p.DocsNative {
			native++
		}
		counts[p.Outcome]++
		counts[p.FirstReview]++
	}

	fmt.Fprintf(b, "| measure | value |\n")
	fmt.Fprintf(b, "|---|--:|\n")
	fmt.Fprintf(b, "| hours to first approval, median | %s |\n", hoursOf(percentile(hours, 0.5)))
	fmt.Fprintf(b, "| hours to first approval, 90th percentile | %s |\n", hoursOf(percentile(hours, 0.9)))
	fmt.Fprintf(b, "| approved by a human | %d of %d |\n", len(hours), len(r.PRs))
	if len(q.Allow) == 0 {
		fmt.Fprintf(b, "| docs-only candidates, strict | n/a: no --allowlist |\n")
		fmt.Fprintf(b, "| docs-only candidates, native | n/a: no --allowlist |\n")
	} else {
		fmt.Fprintf(b, "| docs-only candidates, strict | %d |\n", strict)
		fmt.Fprintf(b, "| docs-only candidates, native | %d |\n", native)
	}
	unconfirmed := 0
	for _, p := range r.PRs {
		if p.RevertHint != 0 && p.Outcome != outcomeReverted {
			unconfirmed++
		}
		counts["ci "+p.CI]++
	}
	for _, label := range []string{outcomeReverted, outcomeHotfixed, outcomeModified} {
		fmt.Fprintf(b, "| %s | %d |\n", label, counts[label])
	}
	if unconfirmed > 0 {
		fmt.Fprintf(b, "| titled as reverted, not confirmed by content | %d |\n", unconfirmed)
	}
	if counts[outcomeUnchecked] > 0 {
		fmt.Fprintf(b, "| %s | %d |\n", outcomeUnchecked, counts[outcomeUnchecked])
	}
	for _, label := range []string{outcomeClean, reviewChanged, reviewUnchanged, reviewNone} {
		fmt.Fprintf(b, "| %s | %d |\n", label, counts[label])
	}
	if counts[reviewUnknown] > 0 {
		fmt.Fprintf(b, "| first review %s | %d |\n", reviewUnknown, counts[reviewUnknown])
	}
	for _, c := range []string{ciSuccess, ciFailure, ciNone} {
		fmt.Fprintf(b, "| CI at the merge commit: %s | %d |\n", c, counts["ci "+c])
	}
	if counts["ci "+ciUnknown] > 0 {
		fmt.Fprintf(b, "| CI at the merge commit: %s | %d |\n", ciUnknown, counts["ci "+ciUnknown])
	}

	fmt.Fprintf(b, "\nHours to first approval run from the last time a pull request was marked ready "+
		"for review, or from its creation if it was never a draft, to the first approval by a human "+
		"other than its author.")
	if len(q.Allow) > 0 {
		names := make([]string, 0, len(q.Allow))
		for _, a := range q.Allow {
			names = append(names, "`"+a.raw+"`")
		}
		fmt.Fprintf(b, " Docs-only strict means every file was added or modified under %s, and a "+
			"removal or a rename never counts; native means every changed path was under it, removals "+
			"and renames included, which is all GitHub's own settings can tell.", strings.Join(names, ", "))
	}
	fmt.Fprintf(b, " The first-review labels describe the first human review, and whether later "+
		"commits changed the files it commented on.")
	if counts[reviewUnknown] > 0 {
		fmt.Fprintf(b, " A first review is unknown when GitHub could no longer compare its commit "+
			"with the merged head, or the comparison was too large to list.")
	}

	fmt.Fprintf(b, "\n\n`%s` means a later pull request whose title or description says it reverted this one "+
		"undid it in content: every file, or part of one and nothing else there.", outcomeReverted)
	if unconfirmed > 0 {
		fmt.Fprintf(b, " A pull request titled as reverted whose content does not show it, or whose revert "+
			"was not read or had a patch GitHub left out, is not counted as reverted; the later change is "+
			"judged as any other.")
	}
	if ciErr := firstCIError(r.PRs); ciErr != "" {
		fmt.Fprintf(b, " CI is unknown where it could not be read, for example %s.", ciErr)
	}
	fmt.Fprintf(b, "\n\n`%s` means a pull request merged within 14 days removed or changed a line of "+
		"this one; `%s` means that pull request also says it is a fix, with a word such as fix, bug or revert "+
		"in its title or branch, or a phrase such as \"fixes #N\" naming this one in its description. "+
		"`%s` and `%s` %s. "+
		"`%s` %s.", outcomeModified, outcomeHotfixed, outcomeModified, outcomeHotfixed, attributionCaveat,
		outcomeHotfixed, intentCaveat)
	if r.WindowOpen > 0 {
		fmt.Fprintf(b, " %s merged less than 14 days ago, so a later change may still come.",
			plural(r.WindowOpen, "pull request", "pull requests"))
	}
	fmt.Fprintf(b, "\n")
	writeUnchecked(b, r)
	writeStages(b, r, q)
	writeRiskRecords(b, r, q)
	writeRiskLabels(b, r, q)
	_, err := io.WriteString(w, b.String())
	return err
}

func firstCIError(prs []prOutcome) string {
	for _, p := range prs {
		if p.ciErr != "" {
			return p.ciErr
		}
	}
	return ""
}

// writeStages counts the pull requests rule stages 1 and 2 would have admitted
// at the revision first reviewed: the share of the team's history a rule class
// could take, before anybody asks how often it would have been wrong.
func writeStages(b *strings.Builder, r outcomeReport, q outcomeQuery) {
	fmt.Fprintf(b, "\n## Rule stages\n\n")
	stage1, stage2, both := 0, 0, 0
	reasons := map[string]int{}
	for _, p := range r.PRs {
		if p.Stage1 == stagePass {
			stage1++
		} else {
			reasons["stage 1: "+p.Stage1]++
		}
		if p.Stage2 == stagePass {
			stage2++
		} else {
			reasons["stage 2: "+p.Stage2]++
		}
		if p.Stage1 == stagePass && p.Stage2 == stagePass {
			both++
		}
	}
	fmt.Fprintf(b, "| stage | passed |\n|---|--:|\n")
	fmt.Fprintf(b, "| 1, author and source | %d of %d |\n", stage1, len(r.PRs))
	fmt.Fprintf(b, "| 2, hard exclusions | %d of %d |\n", stage2, len(r.PRs))
	fmt.Fprintf(b, "| both | %d of %d |\n", both, len(r.PRs))
	if len(reasons) > 0 {
		keys := make([]string, 0, len(reasons))
		for k := range reasons {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(b, "\n| not passed because | pull requests |\n|---|--:|\n")
		for _, k := range keys {
			fmt.Fprintf(b, "| %s | %d |\n", k, reasons[k])
		}
	}
	fmt.Fprintf(b, "\nEach stage is replayed at the revision a person first reviewed, or the merged head when "+
		"nobody did, with the rules in internal/policy. Not checked, because a replay cannot know them: %s.",
		strings.Join(replayNotChecked, ", "))
	if q.Snapshot == nil {
		fmt.Fprintf(b, " No --owners-snapshot was given, so stage 1 has no ownership to check and passes nothing.")
	}
	if q.Agents == nil {
		fmt.Fprintf(b, " No --agents was given, so no bot is registered.")
	}
	fmt.Fprintf(b, " Unknown means the revision's files could not be read, usually after a force-push.\n")
}

// writeUnchecked names the pull requests whose blame could not all be read, and
// why, so a clean count is not read as a checked one.
func writeUnchecked(b *strings.Builder, r outcomeReport) {
	var listed []string
	n := 0
	for _, p := range r.PRs {
		if p.Unchecked == "" {
			continue
		}
		n++
		if len(listed) < 5 {
			listed = append(listed, fmt.Sprintf("#%d (%s)", p.Number, p.Unchecked))
		}
	}
	if n == 0 {
		return
	}
	fmt.Fprintf(b, "\nBlame could not be read for every later change to %s, so a modification or "+
		"hotfix may be missing: %s", plural(n, "pull request", "pull requests"), strings.Join(listed, "; "))
	if n > len(listed) {
		fmt.Fprintf(b, "; and %d more", n-len(listed))
	}
	fmt.Fprintf(b, ".\n")
}

// writeRiskRecords lists the merged pull requests with no risk record: the
// check on G1, that every pull request gets one.
func writeRiskRecords(b *strings.Builder, r outcomeReport, q outcomeQuery) {
	var missing, forks []int
	for _, p := range r.PRs {
		switch {
		case p.RiskRecord:
		case p.Fork:
			forks = append(forks, p.Number)
		default:
			missing = append(missing, p.Number)
		}
	}
	author := "by any account, because this tool's login is not known (set `github.selfLogin`)"
	if q.Self != "" {
		author = "by `" + q.Self + "`"
	}
	fmt.Fprintf(b, "\n## Risk records\n\n")
	if len(missing) == 0 {
		fmt.Fprintf(b, "Every merged pull request read has a `%s` comment %s.", riskMarker, author)
	} else {
		fmt.Fprintf(b, "%d of %d merged pull requests read have no `%s` comment %s: %s.",
			len(missing), len(r.PRs), riskMarker, author, numberList(missing))
	}
	if len(forks) > 0 {
		fmt.Fprintf(b, " Not counted: %s from a fork, whose token cannot post one.", numberList(forks))
	}
	fmt.Fprintf(b, "\n")
}

// riskLabelRow is one risk/ label's line in the per-label table.
type riskLabelRow struct {
	Label string
	Count int
	// With and Without are the median hours to first approval of the approved
	// pull requests that carried the label, and of those that did not.
	With    float64
	Without float64
}

// riskLabelRows tallies each risk/ label on the merged pull requests read: how
// often it fired, and whether the pull requests it fired on waited longer for
// an approval than the rest (G6b).
func riskLabelRows(prs []prOutcome) []riskLabelRow {
	fired := map[string]int{}
	for _, p := range prs {
		for _, l := range p.ToolLabels {
			fired[l]++
		}
	}
	labels := make([]string, 0, len(fired))
	for l := range fired {
		labels = append(labels, l)
	}
	sort.Strings(labels)

	var rows []riskLabelRow
	for _, label := range labels {
		var with, without []float64
		for _, p := range prs {
			if !p.approved() {
				continue
			}
			if hasLabel(p, label) {
				with = append(with, p.hoursToApproval())
			} else {
				without = append(without, p.hoursToApproval())
			}
		}
		rows = append(rows, riskLabelRow{Label: label, Count: fired[label],
			With: percentile(with, 0.5), Without: percentile(without, 0.5)})
	}
	return rows
}

func hasLabel(p prOutcome, label string) bool {
	for _, l := range p.ToolLabels {
		if l == label {
			return true
		}
	}
	return false
}

func writeRiskLabels(b *strings.Builder, r outcomeReport, q outcomeQuery) {
	fmt.Fprintf(b, "\n## Risk labels\n\n")
	source := map[string]int{}
	for _, p := range r.PRs {
		source[p.LabelSource]++
	}
	if q.Self == "" && source[labelsRecomputed] == 0 {
		fmt.Fprintf(b, "No labels were read: they come from the hidden list in this tool's own risk comment, "+
			"and this tool's login is not known, so no comment's list can be trusted (set `github.selfLogin`, "+
			"or pass --recompute-risk to compute them at each merge base).\n")
		return
	}
	rows := riskLabelRows(r.PRs)
	if len(rows) == 0 {
		fmt.Fprintf(b, "No merged pull request read has a `%s` label. %s\n", riskLabelPrefix, labelSources(source, q))
		writeUnjudged(b, r)
		return
	}
	fmt.Fprintf(b, "| label | pull requests | median hours to first approval, with | without |\n")
	fmt.Fprintf(b, "|---|--:|--:|--:|\n")
	for _, row := range rows {
		fmt.Fprintf(b, "| %s | %d of %d | %s | %s |\n", row.Label, row.Count, len(r.PRs),
			hoursOf(row.With), hoursOf(row.Without))
	}
	fmt.Fprintf(b, "\n%s With and without compare the approved pull requests that carried the label with the "+
		"approved ones that did not.\n", labelSources(source, q))

	// What happened to the pull requests each label fired on: whether the
	// labels point at the changes that later went wrong.
	fmt.Fprintf(b, "\n| label | %s | %s | %s |\n|---|--:|--:|--:|\n", outcomeReverted, outcomeHotfixed, outcomeModified)
	for _, row := range rows {
		n := map[string]int{}
		for _, p := range r.PRs {
			if hasLabel(p, row.Label) {
				n[p.Outcome]++
			}
		}
		fmt.Fprintf(b, "| %s | %d of %d | %d of %d | %d of %d |\n", row.Label,
			n[outcomeReverted], row.Count, n[outcomeHotfixed], row.Count, n[outcomeModified], row.Count)
	}
	incomplete := 0
	for _, p := range r.PRs {
		if p.RiskIncomplete {
			incomplete++
		}
	}
	fmt.Fprintf(b, "\nEach count is out of the merged pull requests read that carried the label.")
	if incomplete > 0 {
		fmt.Fprintf(b, " %s read only part of the file history, so `risk/history` may be missing there.",
			plural(incomplete, "risk record", "risk records"))
	}
	fmt.Fprintf(b, "\n")
	writeUnjudged(b, r)
}

// labelSources says where the labels came from: this tool's own comments, a
// recomputation, or, for the pull requests with neither, nowhere.
func labelSources(source map[string]int, q outcomeQuery) string {
	var out []string
	if q.Self != "" {
		out = append(out, fmt.Sprintf("The labels are the ones in the hidden list of the risk comment by `%s`, not "+
			"the pull request's labels, which anybody can set.", q.Self))
	}
	if n := source[labelsRecomputed]; n > 0 {
		out = append(out, fmt.Sprintf("For %s with no such comment they were recomputed at the merge base, as "+
			"`reviewer risk` would have computed them: with that commit's risk map, CODEOWNERS, file history and "+
			"index, and this version's rules.", plural(n, "pull request", "pull requests")))
	}
	if n := source[labelsNone]; n > 0 {
		out = append(out, fmt.Sprintf("%s no such comment, so no labels; --recompute-risk computes them at each "+
			"merge base.", plural(n, "pull request read has", "pull requests read have")))
	}
	return strings.Join(out, " ")
}

// writeUnjudged names the recomputed records that could not decide every
// label, so a label's count is not read as complete.
func writeUnjudged(b *strings.Builder, r outcomeReport) {
	n, example := 0, ""
	for _, p := range r.PRs {
		if len(p.Unjudged) == 0 {
			continue
		}
		n++
		if example == "" {
			example = fmt.Sprintf("#%d (%s: %s)", p.Number, strings.Join(p.Unjudged, ", "), p.riskErr)
		}
	}
	if n == 0 {
		return
	}
	fmt.Fprintf(b, "\n%s could not decide every label, because an input that would set it could not be "+
		"read, so those labels may be missing there: for example %s.\n",
		plural(n, "recomputed record", "recomputed records"), example)
}

// writeUnreviewedMarkdown lists the merges no human reviewed, which are the
// ones a person samples by hand once anything merges without review (G5b).
func writeUnreviewedMarkdown(w io.Writer, r outcomeReport, repo ghclient.Repo, q outcomeQuery) error {
	var unreviewed []prOutcome
	for _, p := range r.PRs {
		if p.FirstReview == reviewNone {
			unreviewed = append(unreviewed, p)
		}
	}
	b := &strings.Builder{}
	fmt.Fprintf(b, "# Merged pull requests with no human review\n\n")
	fmt.Fprintf(b, "%s, %d of %s merged since %s had no human review.\n\n", repo.String(),
		len(unreviewed), plural(r.Merged, "pull request", "pull requests"), q.Since.Format(time.DateOnly))
	writeGap(b, r)

	if len(unreviewed) > 0 {
		fmt.Fprintf(b, "| pull request | merged | docs-only, strict | docs-only, native | outcome |\n")
		fmt.Fprintf(b, "|---|---|---|---|---|\n")
		for _, p := range unreviewed {
			strict, native := yesNo(p.DocsOnly), yesNo(p.DocsNative)
			if len(q.Allow) == 0 {
				strict, native = "n/a", "n/a"
			}
			outcome := p.Outcome
			if p.By != 0 {
				outcome += fmt.Sprintf(" by #%d", p.By)
			}
			fmt.Fprintf(b, "| #%d | %s | %s | %s | %s |\n", p.Number, p.MergedAt.UTC().Format(time.DateOnly),
				strict, native, outcome)
		}
		fmt.Fprintf(b, "\nNo human other than the author approved, requested changes on or commented on "+
			"these; reviews by bots do not count.\n")
	}
	writeUnchecked(b, outcomeReport{PRs: unreviewed})
	_, err := io.WriteString(w, b.String())
	return err
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func writeOutcomesCSV(w io.Writer, r outcomeReport, q outcomeQuery) error {
	out := csv.NewWriter(w)
	if err := out.Write([]string{"number", "merged_at", "ready_at", "first_approval_at",
		"hours_to_first_approval", "docs_only_strict", "docs_only_native", "outcome", "outcome_by",
		"not_checked", "first_review", "risk_record", "from_fork", "risk_labels",
		"author_type", "head_sha", "merge_sha", "ci_at_merge", "stage1", "stage2", "risk_labels_tool",
		"reviewer_agent_trailers", "revert_match", "risk_labels_source", "risk_labels_unjudged"}); err != nil {
		return err
	}
	for _, p := range r.PRs {
		if q.Unreviewed && p.FirstReview != reviewNone {
			continue
		}
		ready, approvedAt, hours := "", "", ""
		if p.approved() {
			ready = p.ReadyAt.UTC().Format(time.RFC3339)
			approvedAt = p.ApprovedAt.UTC().Format(time.RFC3339)
			// Four places where the summary shows one, for the reason
			// metrics gives: a spreadsheet re-aggregates, and a rounded
			// number cannot be.
			hours = strconv.FormatFloat(p.hoursToApproval(), 'f', 4, 64)
		}
		by := ""
		if p.By != 0 {
			by = strconv.Itoa(p.By)
		}
		if err := out.Write([]string{
			strconv.Itoa(p.Number), p.MergedAt.UTC().Format(time.RFC3339), ready, approvedAt, hours,
			strconv.FormatBool(p.DocsOnly), strconv.FormatBool(p.DocsNative), p.Outcome, by,
			p.Unchecked, p.FirstReview, strconv.FormatBool(p.RiskRecord), strconv.FormatBool(p.Fork),
			// One field, so a row stays one pull request. A semicolon
			// rather than a comma, so splitting the field is not confused
			// with splitting the row.
			strings.Join(p.RiskLabels, ";"),
			p.AuthorType, p.HeadSHA, p.MergeSHA, p.CI, p.Stage1, p.Stage2,
			strings.Join(p.ToolLabels, ";"), p.AgentTrailers, p.RevertMatch,
			p.LabelSource, strings.Join(p.Unjudged, ";"),
		}); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

// botRow is one bot account's record over the window: what the agent register
// is reviewed with when the bot is onboarded.
type botRow struct {
	Login                                      string
	Merged, Reverted, Hotfixed, Modified, Sent int
	Registered                                 string
}

func botRows(r outcomeReport, q outcomeQuery) []botRow {
	rows := map[string]*botRow{}
	var order []string
	for _, p := range r.PRs {
		if p.AuthorType != "Bot" {
			continue
		}
		key := strings.ToLower(p.Author)
		row, ok := rows[key]
		if !ok {
			row = &botRow{Login: p.Author, Registered: "n/a"}
			if q.Agents != nil {
				_, found := q.Agents.Find(p.Author)
				row.Registered = yesNo(found)
			}
			rows[key] = row
			order = append(order, key)
		}
		row.Merged++
		switch p.Outcome {
		case outcomeReverted:
			row.Reverted++
		case outcomeHotfixed:
			row.Hotfixed++
		case outcomeModified:
			row.Modified++
		}
		if p.ChangesRequested {
			row.Sent++
		}
	}
	sort.Strings(order)
	out := make([]botRow, 0, len(order))
	for _, k := range order {
		out = append(out, *rows[k])
	}
	return out
}

// writeByBotMarkdown prints one row per bot account.
func writeByBotMarkdown(w io.Writer, r outcomeReport, repo ghclient.Repo, q outcomeQuery) error {
	b := &strings.Builder{}
	fmt.Fprintf(b, "# Merged pull requests by bot account\n\n")
	fmt.Fprintf(b, "%s, %s merged since %s.\n\n",
		repo.String(), plural(r.Merged, "pull request", "pull requests"), q.Since.Format(time.DateOnly))
	writeGap(b, r)
	rows := botRows(r, q)
	if len(rows) == 0 {
		fmt.Fprintf(b, "No pull request read was opened by a bot account.\n")
		_, err := io.WriteString(w, b.String())
		return err
	}
	fmt.Fprintf(b, "| account | merged | %s | %s | %s | changes requested | in the agent register |\n",
		outcomeReverted, outcomeHotfixed, outcomeModified)
	fmt.Fprintf(b, "|---|--:|--:|--:|--:|--:|---|\n")
	for _, row := range rows {
		fmt.Fprintf(b, "| %s | %d | %d | %d | %d | %d | %s |\n", row.Login, row.Merged, row.Reverted,
			row.Hotfixed, row.Modified, row.Sent, row.Registered)
	}
	fmt.Fprintf(b, "\nA bot account is one GitHub reports as a bot. Changes requested counts the pull requests a "+
		"person requested changes on at any point. `%s` and `%s` %s. `%s` %s.\n",
		outcomeModified, outcomeHotfixed, attributionCaveat, outcomeHotfixed, intentCaveat)
	_, err := io.WriteString(w, b.String())
	return err
}

func writeByBotCSV(w io.Writer, r outcomeReport, q outcomeQuery) error {
	out := csv.NewWriter(w)
	if err := out.Write([]string{"account", "merged", "reverted", "hotfixed", "modified_later",
		"changes_requested", "in_agent_register"}); err != nil {
		return err
	}
	for _, row := range botRows(r, q) {
		if err := out.Write([]string{row.Login, strconv.Itoa(row.Merged), strconv.Itoa(row.Reverted),
			strconv.Itoa(row.Hotfixed), strconv.Itoa(row.Modified), strconv.Itoa(row.Sent), row.Registered}); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

// percentile is the nearest-rank percentile, or NaN for no values.
//
// Nearest rank rather than interpolated: with a few dozen pull requests the
// answer should be a time some pull request actually waited.
func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	rank := int(math.Ceil(p*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	return sorted[rank]
}

func hoursOf(h float64) string {
	if math.IsNaN(h) {
		return "n/a"
	}
	return strconv.FormatFloat(h, 'f', 1, 64)
}

// numberList writes pull request numbers as "#4, #5 and #9", shortened past a
// handful so a long gap does not bury the table.
func numberList(numbers []int) string {
	const shown = 5
	var parts []string
	for i, n := range numbers {
		if i == shown {
			parts = append(parts, fmt.Sprintf("%d more", len(numbers)-shown))
			break
		}
		parts = append(parts, "#"+strconv.Itoa(n))
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}
