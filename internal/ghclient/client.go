// SPDX-License-Identifier: MIT

// Package ghclient is the GitHub API surface this tool needs, and nothing else.
//
// It is hand-rolled over net/http rather than built on a client library. The
// surface is six calls, the responses are small, and a narrow hand-written client
// makes the token scopes this tool requires readable in one file — which matters
// when the thing being asked for is write access to pull requests. It also keeps
// the dependency inventory at two modules, which is a property worth protecting
// (ADR-0028).
package ghclient

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// APIVersion pins the REST API's dated contract, so a server-side change cannot
// alter response shapes under us.
const APIVersion = "2022-11-28"

// Repo identifies a repository.
type Repo struct {
	Owner string
	Name  string
}

func (r Repo) String() string { return r.Owner + "/" + r.Name }

// PullRequest is the subset of a pull request this tool reads.
type PullRequest struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Draft  bool   `json:"draft"`
	Head   Ref    `json:"head"`
	Base   Ref    `json:"base"`
	// UpdatedAt drives the poller's watermark.
	UpdatedAt time.Time `json:"updated_at"`
	// Body, User, CreatedAt and HTMLURL are what the review workspace shows at
	// the top of a pull request: its description, who opened it and when, and
	// where it lives on GitHub.
	Body      string    `json:"body"`
	User      User      `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	HTMLURL   string    `json:"html_url"`
	// ChangedFiles is GitHub's count of the files the pull request changes. It
	// is present when one pull request is read and absent from a list. The
	// files call stops at 3,000, so this is how a caller knows it was cut short.
	ChangedFiles int `json:"changed_files"`
	// MergedAt is zero for a pull request that was closed without merging, or
	// is still open. Outcome measurement orders merged pull requests by it.
	MergedAt time.Time `json:"merged_at"`
	// MergeCommitSHA is the commit a merge put on the base branch: the squash
	// commit, the last rebased commit, or the merge commit. Outcome
	// measurement looks for it in a later blame.
	MergeCommitSHA string `json:"merge_commit_sha"`
	// Labels are the pull request's GitHub labels.
	Labels []Label `json:"labels"`
	// Stack is where the pull request sits in a GitHub stack of pull requests,
	// and nil when it is in none. Within a stack, Base is the branch of the pull
	// request below, while Stack.Base is the trunk the bottom one targets.
	Stack *Stack `json:"stack"`
}

// Stack is a pull request's place in a stack: the stack's number, how many pull
// requests it holds, this one's position counted from 1 at the bottom, and the
// trunk the stack merges into.
type Stack struct {
	Number   int `json:"number"`
	Position int `json:"position"`
	Size     int `json:"size"`
	Base     Ref `json:"base"`
}

// StackResource is a stack as GET /repos/{o}/{r}/stacks/{n} returns it: every
// pull request in it, bottom to top, merged ones included.
type StackResource struct {
	Number int  `json:"number"`
	Open   bool `json:"open"`
	// Base is the trunk. GitHub sends only its name here.
	Base         Ref         `json:"base"`
	PullRequests []StackPull `json:"pull_requests"`
}

// StackPull is one pull request in a stack. Base names the branch below it, or
// the trunk for the bottom one; it is how the layer below is found, rather than
// assuming the order says so.
type StackPull struct {
	Number   int        `json:"number"`
	Title    string     `json:"title"`
	State    string     `json:"state"`
	Draft    bool       `json:"draft"`
	MergedAt *time.Time `json:"merged_at"`
	Head     Ref        `json:"head"`
	Base     Ref        `json:"base"`
}

// Label is a GitHub label, by name.
type Label struct {
	Name string `json:"name"`
}

// RepoInfo is what must be known about a repository before anything of it is
// shown: that this token can see it at all, and that it is not public.
type RepoInfo struct {
	FullName string `json:"full_name"`
	// Private is false for a public repository, which every GitHub token can
	// read. The workspace refuses to serve one for that reason.
	Private    bool   `json:"private"`
	Visibility string `json:"visibility"`
}

// Ref is one end of a pull request.
type Ref struct {
	Ref string `json:"ref"`
	SHA string `json:"sha"`
	// Repo is the repository this end lives in, which for the head of a pull
	// request from a fork is the fork. GitHub sends null once a fork is
	// deleted.
	Repo *RefRepo `json:"repo"`
}

// RefRepo is the repository one end of a pull request lives in.
type RefRepo struct {
	FullName string `json:"full_name"`
}

// ReviewComment is an existing inline comment. Only the fields dedupe and
// acceptance measurement need.
type ReviewComment struct {
	ID   int64  `json:"id"`
	Body string `json:"body"`
	Path string `json:"path"`
	// Line is nil when GitHub has marked the comment outdated, which is itself
	// the signal acceptance measurement uses (ADR-0024).
	Line     *int      `json:"line"`
	User     User      `json:"user"`
	NodeID   string    `json:"node_id"`
	CreateAt time.Time `json:"created_at"`
	// PullRequestReviewID is the review the comment was submitted with, which
	// is how outcome measurement finds what one review commented on.
	PullRequestReviewID int64 `json:"pull_request_review_id"`
}

// Outdated reports whether GitHub has detached this comment from the diff, which
// happens when the code it pointed at changed.
func (c ReviewComment) Outdated() bool { return c.Line == nil }

// IssueComment is a comment on the pull request conversation rather than on a line.
type IssueComment struct {
	ID     int64  `json:"id"`
	Body   string `json:"body"`
	User   User   `json:"user"`
	NodeID string `json:"node_id"`
}

// Review is one review of a pull request.
type Review struct {
	ID   int64 `json:"id"`
	User User  `json:"user"`
	// State is APPROVED, CHANGES_REQUESTED, COMMENTED, DISMISSED or PENDING. A
	// dismissed approval reads DISMISSED, not APPROVED.
	State string `json:"state"`
	// CommitID is the head the reviewer was looking at when they submitted,
	// which is not necessarily the head that merged.
	CommitID string `json:"commit_id"`
	// SubmittedAt is zero for a PENDING review, which nobody else can see yet.
	SubmittedAt time.Time `json:"submitted_at"`
}

// User is a comment's author. Login is what distinguishes this tool's own
// comments from a human's when the token's identity is known.
type User struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

// ChangedFile is a file in a pull request, used when reviewing by number rather
// than from a local checkout.
type ChangedFile struct {
	Filename string `json:"filename"`
	Status   string `json:"status"`
	Patch    string `json:"patch"`
	// PreviousFilename is set for a renamed file: where its old version is to
	// be read from.
	PreviousFilename string `json:"previous_filename"`
	// Deletions is how many lines the change removed. GitHub sends it when it
	// leaves Patch out of a diff too large to include, so it is how a caller
	// tells a removal it cannot see from no removal at all.
	Deletions int `json:"deletions"`
	// Changes is how many lines the change added and removed together. The
	// risk record reads the history of the most-changed files first.
	Changes int `json:"changes"`
}

// Client is the read surface. Writes are added in PR-18 as a separate interface,
// so that a reader of this file can see that reviewing a pull request needs no
// write access at all.
type Client interface {
	// Viewer is the identity the token authenticates as.
	Viewer(ctx context.Context) (User, error)
	GetPullRequest(ctx context.Context, repo Repo, number int) (PullRequest, error)
	ListPullRequests(ctx context.Context, repo Repo, state string) ([]PullRequest, error)
	ListFiles(ctx context.Context, repo Repo, number int) ([]ChangedFile, error)
	ListReviewComments(ctx context.Context, repo Repo, number int) ([]ReviewComment, error)
	ListIssueComments(ctx context.Context, repo Repo, number int) ([]IssueComment, error)
	ListReviews(ctx context.Context, repo Repo, number int) ([]Review, error)
}

// ErrNotFound distinguishes "this pull request does not exist" from "the token
// cannot see it" — which GitHub does not, returning 404 for both.
var ErrNotFound = errors.New("not found, or not visible to this token")

// ErrUnauthorized means the token is missing or rejected.
var ErrUnauthorized = errors.New("the GitHub token was rejected")

// ErrForbidden means GitHub understood the token and refused the request: the
// token lacks a permission, is still waiting for an organisation owner's
// approval, or is blocked by the organisation's policy. A rate limit is not
// this; it is reported in its own words.
var ErrForbidden = errors.New("GitHub refused the request")

// statusError reports a failed request in the same words as before ErrForbidden
// existed, while letting a caller ask errors.Is which kind it was.
type statusError struct {
	message string
	kind    error
}

func (e *statusError) Error() string        { return e.message }
func (e *statusError) Is(target error) bool { return target == e.kind }

// REST is the HTTP implementation.
type REST struct {
	// BaseURL is the API root. Supplied by the caller rather than compiled in, so
	// that no host appears in this repository (ADR-0004) and GitHub Enterprise
	// works without a code change.
	BaseURL string
	Token   string
	HTTP    *http.Client
	// UserAgent identifies this tool in GitHub's logs, which is a courtesy that
	// costs nothing and helps when debugging rate limits.
	UserAgent string
	// GraphQLURL is where the GraphQL endpoint lives. It is not derivable from
	// BaseURL: github.com serves REST at api.github.com and GraphQL at
	// api.github.com/graphql, while GitHub Enterprise serves them at
	// <host>/api/v3 and <host>/api/graphql — sibling paths, not nested ones.
	GraphQLURL string
}

// New returns a client. baseURL must be supplied; there is no default.
func New(baseURL, token, userAgent string) (*REST, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("no GitHub API base URL configured")
	}
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("%w: no token supplied", ErrUnauthorized)
	}
	base := strings.TrimRight(baseURL, "/")
	return &REST{
		BaseURL:    base,
		GraphQLURL: defaultGraphQLURL(base),
		Token:      token,
		HTTP:       &http.Client{Timeout: 30 * time.Second},
		UserAgent:  userAgent,
	}, nil
}

// defaultGraphQLURL guesses the GraphQL endpoint from the REST one. It is only a
// guess: a deployment that does not match either shape sets github.graphqlUrl.
func defaultGraphQLURL(base string) string {
	// GitHub Enterprise: .../api/v3 for REST, .../api/graphql for GraphQL.
	if strings.HasSuffix(base, "/api/v3") {
		return strings.TrimSuffix(base, "/v3") + "/graphql"
	}
	return base + "/graphql"
}

func (c *REST) Viewer(ctx context.Context) (User, error) {
	var u User
	err := c.get(ctx, "/user", &u)
	return u, err
}

// GetRepo reads one repository as this token sees it. It is a method on REST and
// not part of Client: reviewing a pull request never needs it, and only the
// review workspace asks.
func (c *REST) GetRepo(ctx context.Context, repo Repo) (RepoInfo, error) {
	var info RepoInfo
	err := c.get(ctx, "/repos/"+repo.String(), &info)
	return info, err
}

// GetStack reads one stack. It is not on the Client interface: only the review
// workspace reads stacks.
func (c *REST) GetStack(ctx context.Context, repo Repo, number int) (StackResource, error) {
	var stack StackResource
	err := c.get(ctx, fmt.Sprintf("/repos/%s/stacks/%d", repo, number), &stack)
	return stack, err
}

// GetBranchTip returns the commit a branch points at. A "/" in the branch name
// stays a path separator; every other character is escaped.
func (c *REST) GetBranchTip(ctx context.Context, repo Repo, branch string) (string, error) {
	parts := strings.Split(branch, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	path := fmt.Sprintf("/repos/%s/git/ref/heads/%s", repo, strings.Join(parts, "/"))
	if err := c.get(ctx, path, &ref); err != nil {
		return "", err
	}
	if ref.Object.SHA == "" {
		return "", fmt.Errorf("GET %s: no commit in the response", redact(c.BaseURL+path))
	}
	return ref.Object.SHA, nil
}

func (c *REST) GetPullRequest(ctx context.Context, repo Repo, number int) (PullRequest, error) {
	var pr PullRequest
	err := c.get(ctx, fmt.Sprintf("/repos/%s/pulls/%d", repo, number), &pr)
	return pr, err
}

func (c *REST) ListPullRequests(ctx context.Context, repo Repo, state string) ([]PullRequest, error) {
	if state == "" {
		state = "open"
	}
	return paginate[PullRequest](ctx, c, fmt.Sprintf("/repos/%s/pulls?state=%s&sort=updated&direction=desc",
		repo, url.QueryEscape(state)))
}

// ListOpenPullRequests returns up to max open pull requests, most recently
// updated first, and whether there were more.
//
// It is bounded where ListPullRequests is not because it is called while a
// person waits: a repository with thousands of open pull requests would
// otherwise cost one round trip per hundred before anything was shown.
func (c *REST) ListOpenPullRequests(ctx context.Context, repo Repo, max int) (pulls []PullRequest, more bool, err error) {
	pulls, err = paginateUntil[PullRequest](ctx, c,
		fmt.Sprintf("/repos/%s/pulls?state=open&sort=updated&direction=desc", repo),
		func(PullRequest) bool {
			if max <= 0 {
				more = true
				return true
			}
			max--
			return false
		})
	if err != nil {
		return nil, false, err
	}
	return pulls, more, nil
}

// ListPullRequestsUpdatedSince returns the pull requests touched in a window,
// stopping as soon as the pages run past it.
//
// The list is sorted by update time descending, so the first pull request older
// than the cutoff means every one after it is too. Without the early stop the cost
// of a measurement scales with the size of the repository rather than with the
// size of the window — fifty round trips on a five-thousand-pull-request
// repository to look at seven, which is the wrong axis and makes a secondary rate
// limit far more likely.
func (c *REST) ListPullRequestsUpdatedSince(ctx context.Context, repo Repo, since time.Time) ([]PullRequest, error) {
	return paginateUntil[PullRequest](ctx, c,
		fmt.Sprintf("/repos/%s/pulls?state=all&sort=updated&direction=desc", repo),
		func(pr PullRequest) bool { return pr.UpdatedAt.Before(since) })
}

func (c *REST) ListFiles(ctx context.Context, repo Repo, number int) ([]ChangedFile, error) {
	return paginate[ChangedFile](ctx, c, fmt.Sprintf("/repos/%s/pulls/%d/files", repo, number))
}

func (c *REST) ListReviewComments(ctx context.Context, repo Repo, number int) ([]ReviewComment, error) {
	return paginate[ReviewComment](ctx, c, fmt.Sprintf("/repos/%s/pulls/%d/comments", repo, number))
}

func (c *REST) ListIssueComments(ctx context.Context, repo Repo, number int) ([]IssueComment, error) {
	return paginate[IssueComment](ctx, c, fmt.Sprintf("/repos/%s/issues/%d/comments", repo, number))
}

func (c *REST) ListReviews(ctx context.Context, repo Repo, number int) ([]Review, error) {
	return paginate[Review](ctx, c, fmt.Sprintf("/repos/%s/pulls/%d/reviews", repo, number))
}

// TimelineEvent is one entry of a pull request's timeline, reduced to what it
// was and when.
type TimelineEvent struct {
	// Event is GitHub's name for the entry: "ready_for_review",
	// "convert_to_draft", "committed", and so on.
	Event string `json:"event"`
	// CreatedAt is zero for the kinds of entry that carry their time under
	// another name, such as a commit's.
	CreatedAt time.Time `json:"created_at"`
}

// ListTimelineEvents reads a pull request's timeline. It is a method on REST and
// not part of Client: only outcome measurement asks, for the moment a draft was
// marked ready for review, which the pull request itself does not record.
func (c *REST) ListTimelineEvents(ctx context.Context, repo Repo, number int) ([]TimelineEvent, error) {
	return paginate[TimelineEvent](ctx, c, fmt.Sprintf("/repos/%s/issues/%d/timeline", repo, number))
}

// PullRequestsForCommit returns the numbers of the pull requests GitHub
// associates with a commit: for a commit on the default branch, the merged pull
// request that introduced it, whether as a squash, a rebased commit or a commit
// of a merged branch. It is a method on REST and not part of Client: only
// outcome measurement asks, to learn whose a line blame credits to a commit is.
//
// The response is decoded in the shape GitHub documents, a list of pull
// requests, and has not been checked against a live response.
func (c *REST) PullRequestsForCommit(ctx context.Context, repo Repo, sha string) ([]int, error) {
	pulls, err := paginate[PullRequest](ctx, c, fmt.Sprintf("/repos/%s/commits/%s/pulls", repo, url.PathEscape(sha)))
	if err != nil {
		return nil, err
	}
	numbers := make([]int, 0, len(pulls))
	for _, pr := range pulls {
		numbers = append(numbers, pr.Number)
	}
	return numbers, nil
}

// GetContentsAt reads one file as it is at a commit. The bool is false, with no
// error, when the file is not there: GitHub answers 404 for that, and also for
// a repository this token cannot see, which a caller has usually ruled out by
// then. It is a method on REST and not part of Client: only the risk record
// reads files, and only at the merge base, so that a pull request cannot change
// the configuration its own record is computed from.
//
// sha should be a full commit hash, for the reason Archive gives.
func (c *REST) GetContentsAt(ctx context.Context, repo Repo, path, sha string) ([]byte, bool, error) {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	target := fmt.Sprintf("/repos/%s/contents/%s?ref=%s", repo, strings.Join(segments, "/"), url.QueryEscape(sha))

	var raw json.RawMessage
	_, err := c.do(ctx, http.MethodGet, target, nil, &raw)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil, false, nil
	case err != nil:
		return nil, false, err
	}
	// A directory answers with a list of its entries, not an object.
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '[' {
		return nil, false, fmt.Errorf("GET %s: %s is a directory, not a file", redact(c.BaseURL+target), path)
	}
	var file struct {
		Type     string `json:"type"`
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, false, fmt.Errorf("decoding %s response: %w", redact(c.BaseURL+target), err)
	}
	switch {
	case file.Type != "" && file.Type != "file":
		return nil, false, fmt.Errorf("GET %s: %s is a %s, not a file", redact(c.BaseURL+target), path, file.Type)
	case file.Encoding != "base64":
		// GitHub leaves the content out, with encoding "none", for a file over
		// one megabyte. Nothing this tool reads that way should be that large.
		return nil, false, fmt.Errorf("GET %s: %s is too large to read through the contents API", redact(c.BaseURL+target), path)
	}
	// The content is wrapped at 60 characters, which StdEncoding refuses.
	content, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(file.Content, "\n", ""))
	if err != nil {
		return nil, false, fmt.Errorf("decoding %s content: %w", redact(c.BaseURL+target), err)
	}
	return content, true, nil
}

// Commit is one commit, as far as the risk record reads it.
type Commit struct {
	SHA    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
	} `json:"commit"`
}

// Subject is the first line of the commit message.
func (c Commit) Subject() string {
	subject, _, _ := strings.Cut(c.Commit.Message, "\n")
	return subject
}

// ListCommits returns the commits reachable from ref that touch path and were
// made after since, newest first. It is a method on REST and not part of
// Client: only the risk record asks, for recent reverts of a changed file.
//
// ref is named explicitly rather than left to GitHub's default, which is the
// repository's default branch: a pull request may target another branch, and
// its history is the one that matters.
func (c *REST) ListCommits(ctx context.Context, repo Repo, ref, path string, since time.Time) ([]Commit, error) {
	return paginate[Commit](ctx, c, fmt.Sprintf("/repos/%s/commits?sha=%s&path=%s&since=%s",
		repo, url.QueryEscape(ref), url.QueryEscape(path), url.QueryEscape(since.UTC().Format(time.RFC3339))))
}

// CommitTime is when a commit was made, by its committer's clock: the time
// the risk record's history window is measured back from, so that a record
// computed long after a pull request merged reads the history it had then.
// It reads the git data endpoint, which carries the commit alone and not its
// files.
func (c *REST) CommitTime(ctx context.Context, repo Repo, sha string) (time.Time, error) {
	var commit struct {
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	}
	path := fmt.Sprintf("/repos/%s/git/commits/%s", repo, url.PathEscape(sha))
	if err := c.get(ctx, path, &commit); err != nil {
		return time.Time{}, err
	}
	if commit.Committer.Date.IsZero() {
		return time.Time{}, fmt.Errorf("GET %s: no committer date", redact(c.BaseURL+path))
	}
	return commit.Committer.Date, nil
}

// PullCommit is one commit of a pull request, as outcome measurement reads it.
type PullCommit struct {
	SHA    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"commit"`
	// Author is the GitHub account the commit's author email belongs to, and
	// nil when GitHub knows of none.
	Author *User `json:"author"`
}

// maxPullCommits is the most commits GitHub lists for one pull request. A pull
// request with this many may have more.
const maxPullCommits = 250

// ListPullRequestCommits returns a pull request's commits, oldest first. The
// bool says the list may be cut short: GitHub lists at most 250.
func (c *REST) ListPullRequestCommits(ctx context.Context, repo Repo, number int) ([]PullCommit, bool, error) {
	commits, err := paginate[PullCommit](ctx, c, fmt.Sprintf("/repos/%s/pulls/%d/commits", repo, number))
	return commits, len(commits) >= maxPullCommits, err
}

// paginate follows GitHub's Link headers to the end.
//
// Not optional: a pull request with more than thirty existing comments would
// otherwise have its later ones invisible to dedupe, and the tool would repost
// them — the exact failure fingerprinting exists to prevent.
func paginate[T any](ctx context.Context, c *REST, path string) ([]T, error) {
	const perPage = 100
	next := addQuery(path, "per_page", strconv.Itoa(perPage))

	var all []T
	for next != "" {
		var page []T
		link, err := c.do(ctx, http.MethodGet, next, nil, &page)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		next = nextLink(link)
	}
	return all, nil
}

// paginateUntil is paginate with a stopping condition, for an endpoint whose order
// makes the rest of the pages irrelevant.
func paginateUntil[T any](ctx context.Context, c *REST, path string, stop func(T) bool) ([]T, error) {
	const perPage = 100
	next := addQuery(path, "per_page", strconv.Itoa(perPage))

	var all []T
	for next != "" {
		var page []T
		link, err := c.do(ctx, http.MethodGet, next, nil, &page)
		if err != nil {
			return all, err
		}
		for _, item := range page {
			if stop(item) {
				return all, nil
			}
			all = append(all, item)
		}
		next = nextLink(link)
	}
	return all, nil
}

func addQuery(path, key, value string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + key + "=" + value
}

// nextLink reads the rel="next" URL out of a Link header.
func nextLink(header string) string {
	for _, part := range strings.Split(header, ",") {
		segments := strings.Split(strings.TrimSpace(part), ";")
		if len(segments) < 2 {
			continue
		}
		target := strings.Trim(strings.TrimSpace(segments[0]), "<>")
		for _, attr := range segments[1:] {
			if strings.TrimSpace(attr) == `rel="next"` {
				return target
			}
		}
	}
	return ""
}

func (c *REST) get(ctx context.Context, path string, into any) error {
	_, err := c.do(ctx, http.MethodGet, path, nil, into)
	return err
}

// defaultBodyLimit is how much of a response every call reads.
const defaultBodyLimit = 32 << 20

// do performs one request and returns its Link header.
func (c *REST) do(ctx context.Context, method, pathOrURL string, body any, into any) (string, error) {
	return c.doBounded(ctx, method, pathOrURL, body, into, defaultBodyLimit, nil)
}

// doBounded is do with a limit on the response body. When tooLarge is nil, a
// longer body is cut at the limit, as do has always done; otherwise the call
// fails with tooLarge, so the caller can tell "too large" from "broken".
func (c *REST) doBounded(ctx context.Context, method, pathOrURL string, body any, into any, limit int64, tooLarge error) (string, error) {
	target := pathOrURL
	if strings.HasPrefix(target, "/") {
		target = c.BaseURL + target
	}

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return "", fmt.Errorf("encoding request: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", APIVersion)
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", method, redact(target), err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}
	if err := statusErr(method, target, resp, raw); err != nil {
		return "", err
	}
	if int64(len(raw)) > limit {
		if tooLarge != nil {
			return "", fmt.Errorf("%w (%s %s, over %d bytes)", tooLarge, method, redact(target), limit)
		}
		// The bound every other call has always had: what is read stops there,
		// and decoding what was read reports it.
		raw = raw[:limit]
	}

	if into != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, into); err != nil {
			return "", fmt.Errorf("decoding %s response: %w", redact(target), err)
		}
	}
	return resp.Header.Get("Link"), nil
}

// statusErr maps a failed response to the error a caller can ask about. Nil
// for a success.
func statusErr(method, target string, resp *http.Response, raw []byte) error {
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return fmt.Errorf("%w (%s %s)", ErrUnauthorized, method, redact(target))
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w (%s %s)", ErrNotFound, method, redact(target))
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusForbidden && strings.Contains(string(raw), "rate limit"):
		return &RateLimitError{
			RetryAfter: retryAfter(resp.Header, time.Now()),
			reset:      resp.Header.Get("X-RateLimit-Reset"),
		}
	case resp.StatusCode == http.StatusForbidden:
		return &statusError{
			message: fmt.Sprintf("%s %s: %s: %s", method, redact(target), resp.Status, apiMessage(raw)),
			kind:    ErrForbidden,
		}
	case resp.StatusCode >= 300:
		// The message, not the whole body: a GitHub error body can be long and is
		// not worth pasting into a run log.
		return fmt.Errorf("%s %s: %s: %s", method, redact(target), resp.Status, apiMessage(raw))
	}
	return nil
}

// ErrRateLimited is what a RateLimitError matches with errors.Is.
var ErrRateLimited = errors.New("GitHub rate limit reached")

// RateLimitError is a 429, or a 403 that GitHub sent because of its rate limit.
// It is not ErrForbidden: the token is fine, and trying again later works.
type RateLimitError struct {
	// RetryAfter is how long GitHub asked to wait, or zero when it did not say.
	RetryAfter time.Duration
	reset      string
}

// Error keeps the words this package has always used for a rate limit.
func (e *RateLimitError) Error() string {
	return fmt.Sprintf("GitHub rate limit reached; reset at %s", e.reset)
}

// Is reports whether target is ErrRateLimited.
func (e *RateLimitError) Is(target error) bool { return target == ErrRateLimited }

// retryAfter reads how long GitHub asked to wait: Retry-After in seconds or as
// an HTTP date, and otherwise the X-RateLimit-Reset time. It follows the
// provider client's parsing (internal/model/interactions.go), copied because
// this package must not depend on that one.
func retryAfter(header http.Header, now time.Time) time.Duration {
	if value := strings.TrimSpace(header.Get("Retry-After")); value != "" {
		if seconds, err := strconv.ParseFloat(value, 64); err == nil && seconds >= 0 {
			return time.Duration(seconds * float64(time.Second))
		}
		if at, err := http.ParseTime(value); err == nil {
			if wait := at.Sub(now); wait > 0 {
				return wait
			}
			return 0
		}
	}
	if value := strings.TrimSpace(header.Get("X-RateLimit-Reset")); value != "" {
		if unix, err := strconv.ParseInt(value, 10, 64); err == nil {
			if wait := time.Unix(unix, 0).Sub(now); wait > 0 {
				return wait
			}
		}
	}
	return 0
}

// apiMessage pulls GitHub's own error message out of a response body.
func apiMessage(raw []byte) string {
	var e struct {
		Message string `json:"message"`
		Errors  []struct {
			Resource string `json:"resource"`
			Field    string `json:"field"`
			Code     string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(raw, &e); err != nil || e.Message == "" {
		return strings.TrimSpace(truncate(string(raw), 200))
	}
	if len(e.Errors) > 0 {
		first := e.Errors[0]
		return fmt.Sprintf("%s (%s.%s: %s)", e.Message, first.Resource, first.Field, first.Code)
	}
	return e.Message
}

// redact removes any query string before a URL reaches a log. GitHub does not
// accept tokens in the query, but a future caller might add one, and a URL in an
// error message is exactly the thing that ends up in a CI log.
func redact(target string) string {
	if i := strings.IndexByte(target, '?'); i >= 0 {
		return target[:i] + "?…"
	}
	return target
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
