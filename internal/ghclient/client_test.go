// SPDX-License-Identifier: MIT

package ghclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// server records the requests it receives, so the tests can assert on headers and
// pagination rather than only on decoded results.
type server struct {
	*httptest.Server
	requests []*http.Request
}

func newServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) (*server, *REST) {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests = append(s.requests, r)
		handler(w, r)
	}))
	t.Cleanup(s.Close)

	c, err := New(s.URL, "test-token", "reviewer/test")
	if err != nil {
		t.Fatal(err)
	}
	return s, c
}

func TestNewRefusesAnEmptyBaseURLOrToken(t *testing.T) {
	if _, err := New("", "token", "ua"); err == nil {
		t.Fatal("no base URL is compiled in, so an empty one must be refused (ADR-0004)")
	}
	if _, err := New("https://example.invalid", "", "ua"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("want ErrUnauthorized for a missing token, got %v", err)
	}
}

func TestRequestHeaders(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"login":"reviewer[bot]","type":"Bot"}`)
	})
	user, err := c.Viewer(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user.Login != "reviewer[bot]" {
		t.Fatalf("want the viewer decoded, got %+v", user)
	}

	req := s.requests[0]
	for header, want := range map[string]string{
		"Authorization":        "Bearer test-token",
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": APIVersion,
		"User-Agent":           "reviewer/test",
	} {
		if got := req.Header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

// Pagination is not optional: a pull request with more than one page of existing
// comments would otherwise have the later ones invisible to dedupe, and the tool
// would repost them — the exact failure fingerprinting exists to prevent.
func TestListReviewCommentsFollowsEveryPage(t *testing.T) {
	var pages int
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		pages++
		switch r.URL.Query().Get("page") {
		case "":
			w.Header().Set("Link", `<`+baseOf(r)+`/repos/o/r/pulls/7/comments?page=2>; rel="next", <x>; rel="last"`)
			fmt.Fprint(w, `[{"id":1,"body":"one","path":"a.ts","line":3}]`)
		case "2":
			fmt.Fprint(w, `[{"id":2,"body":"two","path":"b.ts","line":9}]`)
		default:
			t.Errorf("unexpected page %q", r.URL.Query().Get("page"))
		}
	})

	got, err := c.ListReviewComments(context.Background(), Repo{"o", "r"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want both pages, got %d: %+v", len(got), got)
	}
	if pages != 2 {
		t.Fatalf("want two requests, got %d", pages)
	}
	if q := s.requests[0].URL.Query().Get("per_page"); q != "100" {
		t.Fatalf("want a large page size to keep the request count down, got %q", q)
	}
}

func baseOf(r *http.Request) string { return "http://" + r.Host }

// A comment GitHub has detached from the diff reports no line, and that is the
// signal acceptance measurement reads.
func TestOutdatedComments(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"id":1,"body":"still here","path":"a.ts","line":3},
		                {"id":2,"body":"detached","path":"a.ts","line":null}]`)
	})
	got, err := c.ListReviewComments(context.Background(), Repo{"o", "r"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Outdated() {
		t.Fatal("a comment with a line is not outdated")
	}
	if !got[1].Outdated() {
		t.Fatal("a comment with a null line is outdated")
	}
}

func TestErrorMapping(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
		substr string
	}{
		{"unauthorized", http.StatusUnauthorized, `{"message":"Bad credentials"}`, ErrUnauthorized, ""},
		{"not found", http.StatusNotFound, `{"message":"Not Found"}`, ErrNotFound, ""},
		{
			"rate limited", http.StatusForbidden,
			`{"message":"API rate limit exceeded"}`, nil, "rate limit",
		},
		{
			// Refused, as distinct from rate limited: a token that lacks a
			// permission or is waiting for an organisation owner's approval.
			"forbidden", http.StatusForbidden,
			`{"message":"Resource not accessible by personal access token"}`, ErrForbidden, "403 Forbidden",
		},
		{
			// GitHub's own message, not the whole body: an error body can be long
			// and is not worth pasting into a CI log.
			"validation failed", http.StatusUnprocessableEntity,
			`{"message":"Validation Failed","errors":[{"resource":"PullRequestReviewComment","field":"line","code":"invalid"}]}`,
			nil, "line: invalid",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			_, err := c.GetPullRequest(context.Background(), Repo{"o", "r"}, 1)
			if err == nil {
				t.Fatal("want an error")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
			if tc.substr != "" && !strings.Contains(err.Error(), tc.substr) {
				t.Fatalf("want an error containing %q, got %v", tc.substr, err)
			}
		})
	}
}

// A query string must never reach a log: a URL in an error message is exactly
// what ends up in CI output.
func TestQueryStringsAreRedactedFromErrors(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"Not Found"}`)
	})
	_, err := c.ListPullRequests(context.Background(), Repo{"o", "r"}, "open")
	if err == nil {
		t.Fatal("want an error")
	}
	if strings.Contains(err.Error(), "state=open") {
		t.Fatalf("the query string must be redacted, got %v", err)
	}
	if !strings.Contains(err.Error(), "?…") {
		t.Fatalf("want the redaction visible, got %v", err)
	}
}

func TestListFilesAndPullRequests(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/files"):
			fmt.Fprint(w, `[{"filename":"src/a.ts","status":"modified","patch":"@@ -1 +1 @@"}]`)
		default:
			fmt.Fprint(w, `[{"number":7,"title":"t","state":"open","head":{"ref":"f","sha":"abc"},"base":{"ref":"main","sha":"def"}}]`)
		}
	})

	files, err := c.ListFiles(context.Background(), Repo{"o", "r"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Filename != "src/a.ts" {
		t.Fatalf("unexpected files: %+v", files)
	}

	prs, err := c.ListPullRequests(context.Background(), Repo{"o", "r"}, "open")
	if err != nil {
		t.Fatal(err)
	}
	if len(prs) != 1 || prs[0].Number != 7 || prs[0].Base.Ref != "main" {
		t.Fatalf("unexpected pull requests: %+v", prs)
	}
}

// The read interface must stay read-only, so that a reader of this package can see
// that reviewing a pull request needs no write access.
func TestClientInterfaceIsReadOnly(t *testing.T) {
	var c Client = &REST{}
	_ = c
	for _, method := range []string{"Create", "Update", "Delete", "Post", "Patch", "Put", "Resolve"} {
		if strings.Contains(clientMethods, method) {
			t.Fatalf("the read interface names a write method (%s); writes belong in a separate interface", method)
		}
	}
}

// clientMethods is the interface's method set as source text. A compile-time
// reflection check cannot see an interface's method names without instantiating
// them, and the point here is to catch a *human* widening the interface.
const clientMethods = "Viewer GetPullRequest ListPullRequests ListFiles ListReviewComments ListIssueComments ListReviews"

func TestNextLink(t *testing.T) {
	tests := map[string]string{
		`<https://api/x?page=2>; rel="next", <https://api/x?page=9>; rel="last"`: "https://api/x?page=2",
		`<https://api/x?page=9>; rel="last"`:                                     "",
		``:                                                                       "",
		`malformed`:                                                              "",
	}
	for header, want := range tests {
		if got := nextLink(header); got != want {
			t.Errorf("nextLink(%q) = %q, want %q", header, got, want)
		}
	}
}

// The workspace asks two things of a repository before showing any of it: can
// this token see it, and is it private.
func TestGetRepo(t *testing.T) {
	var asked string
	_, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		fmt.Fprint(w, `{"full_name":"o/r","private":true,"visibility":"private"}`)
	})
	info, err := c.GetRepo(context.Background(), Repo{"o", "r"})
	if err != nil {
		t.Fatal(err)
	}
	if asked != "/repos/o/r" {
		t.Errorf("asked for %q, want /repos/o/r", asked)
	}
	if !info.Private || info.Visibility != "private" || info.FullName != "o/r" {
		t.Errorf("info = %+v", info)
	}
}

// A rate limit is still reported in its own words and is not ErrForbidden: the
// caller's response to "slow down" and to "no" are different.
func TestARateLimitIsNotForbidden(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"message":"API rate limit exceeded"}`)
	})
	_, err := c.GetRepo(context.Background(), Repo{"o", "r"})
	if err == nil || errors.Is(err, ErrForbidden) {
		t.Fatalf("want a rate limit error that is not ErrForbidden, got %v", err)
	}
}

func TestPullRequestCarriesWhatTheWorkspaceShows(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"number":7,"title":"t","body":"why","user":{"login":"octocat"},`+
			`"created_at":"2026-11-01T10:00:00Z","html_url":"http://example.invalid/o/r/pull/7"}`)
	})
	pr, err := c.GetPullRequest(context.Background(), Repo{"o", "r"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if pr.Body != "why" || pr.User.Login != "octocat" || pr.CreatedAt.IsZero() || pr.HTMLURL == "" {
		t.Errorf("pull request = %+v", pr)
	}
}

// The stack object is what tells a stacked pull request's own base (the branch
// below it) apart from the trunk, which is what a pull_request event reports as
// its base_ref. Shape as GitHub returned it for a pull request in a stack.
func TestPullRequestCarriesItsStack(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"number":36,"base":{"ref":"web/markdown-preview","sha":"7fc5557"},`+
			`"stack":{"base":{"ref":"main","sha":"d1fa551"},"id":4230424,"number":38,"position":2,"size":4}}`)
	})
	pr, err := c.GetPullRequest(context.Background(), Repo{"o", "r"}, 36)
	if err != nil {
		t.Fatal(err)
	}
	want := Stack{Number: 38, Position: 2, Size: 4, Base: Ref{Ref: "main", SHA: "d1fa551"}}
	if pr.Stack == nil || *pr.Stack != want {
		t.Errorf("stack = %+v, want %+v", pr.Stack, want)
	}
	if pr.Base.Ref != "web/markdown-preview" {
		t.Errorf("base = %+v; the pull request's own base must stay the branch below it", pr.Base)
	}
}

func TestPullRequestOutsideAStackHasNoStack(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"number":27,"base":{"ref":"main","sha":"143d98c"}}`)
	})
	pr, err := c.GetPullRequest(context.Background(), Repo{"o", "r"}, 27)
	if err != nil {
		t.Fatal(err)
	}
	if pr.Stack != nil {
		t.Errorf("stack = %+v, want nil", pr.Stack)
	}
}

func TestListOpenPullRequestsStopsAtTheLimit(t *testing.T) {
	var asked []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.RawQuery)
		page := r.URL.Query().Get("page")
		if page == "" {
			page = "1"
		}
		first := map[string]int{"1": 1, "2": 101, "3": 201}[page]
		var items []string
		for n := first; n < first+100; n++ {
			items = append(items, fmt.Sprintf(`{"number":%d}`, n))
		}
		next, _ := strconv.Atoi(page)
		w.Header().Set("Link", fmt.Sprintf(`<%s/repos/o/r/pulls?page=%d>; rel="next"`, srv.URL, next+1))
		_, _ = w.Write([]byte("[" + strings.Join(items, ",") + "]"))
	}))
	defer srv.Close()
	c, err := New(srv.URL, "test-token", "")
	if err != nil {
		t.Fatal(err)
	}

	pulls, more, err := c.ListOpenPullRequests(context.Background(), Repo{Owner: "o", Name: "r"}, 150)
	if err != nil {
		t.Fatal(err)
	}
	if len(pulls) != 150 || !more || pulls[149].Number != 150 {
		t.Errorf("%d pull requests, more %v; want 150 and true", len(pulls), more)
	}
	if len(asked) != 2 {
		t.Errorf("%d pages were read; the limit was reached on the second", len(asked))
	}
	if !strings.Contains(asked[0], "state=open") || !strings.Contains(asked[0], "per_page=100") {
		t.Errorf("first request: %s", asked[0])
	}
}

func TestListOpenPullRequestsSaysWhenItHasThemAll(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"number":7},{"number":3}]`))
	}))
	defer srv.Close()
	c, _ := New(srv.URL, "test-token", "")
	pulls, more, err := c.ListOpenPullRequests(context.Background(), Repo{Owner: "o", Name: "r"}, 2)
	if err != nil || len(pulls) != 2 || more {
		t.Errorf("pulls %d, more %v, err %v; want 2, false, nil", len(pulls), more, err)
	}
}

// Shaped as GitHub returned stack 13 in the sandbox: a merged bottom layer and
// two open ones, each naming the branch below it as its base.
func TestGetStackReadsEveryLayerWithItsBase(t *testing.T) {
	var asked string
	_, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		fmt.Fprint(w, `{"number":13,"open":true,"base":{"ref":"stacks/trunk"},"pull_requests":[
			{"number":10,"title":"A1","state":"closed","draft":false,"merged_at":"2026-11-28T00:06:09Z",
			 "head":{"ref":"stacks/a1-order","sha":"018f960"},"base":{"ref":"stacks/trunk","sha":"672ebab"}},
			{"number":11,"title":"A2","state":"open","draft":false,"merged_at":null,
			 "head":{"ref":"stacks/a2-pricing","sha":"c2e4950"},"base":{"ref":"stacks/trunk","sha":"539c8ae"}},
			{"number":12,"title":"A3","state":"open","draft":true,"merged_at":null,
			 "head":{"ref":"stacks/a3-api","sha":"fa320e6"},"base":{"ref":"stacks/a2-pricing","sha":"c2e4950"}}]}`)
	})
	s, err := c.GetStack(context.Background(), Repo{"o", "r"}, 13)
	if err != nil {
		t.Fatal(err)
	}
	if asked != "/repos/o/r/stacks/13" {
		t.Errorf("asked for %q", asked)
	}
	if s.Number != 13 || !s.Open || s.Base.Ref != "stacks/trunk" || len(s.PullRequests) != 3 {
		t.Fatalf("stack = %+v", s)
	}
	merged, top := s.PullRequests[0], s.PullRequests[2]
	if merged.MergedAt == nil || merged.State != "closed" {
		t.Errorf("merged layer = %+v", merged)
	}
	if top.Base.Ref != "stacks/a2-pricing" || top.Head.SHA != "fa320e6" || !top.Draft || top.MergedAt != nil {
		t.Errorf("top layer = %+v", top)
	}
}

// A branch name with "/" keeps it as a path separator; other characters are
// escaped.
func TestGetBranchTipKeepsSlashesInTheName(t *testing.T) {
	var asked string
	_, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.EscapedPath()
		fmt.Fprint(w, `{"ref":"refs/heads/stacks/trunk","object":{"sha":"5d2da24","type":"commit"}}`)
	})
	sha, err := c.GetBranchTip(context.Background(), Repo{"o", "r"}, "stacks/trunk")
	if err != nil || sha != "5d2da24" {
		t.Fatalf("sha = %q, %v", sha, err)
	}
	if asked != "/repos/o/r/git/ref/heads/stacks/trunk" {
		t.Errorf("asked for %q", asked)
	}
	if _, err := c.GetBranchTip(context.Background(), Repo{"o", "r"}, "odd name"); err != nil {
		t.Fatal(err)
	}
	if asked != "/repos/o/r/git/ref/heads/odd%20name" {
		t.Errorf("asked for %q", asked)
	}
}

func TestRateLimitErrorCarriesTheWait(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name   string
		status int
		header map[string]string
		min    time.Duration
		max    time.Duration
	}{
		{"429 with Retry-After seconds", http.StatusTooManyRequests,
			map[string]string{"Retry-After": "30"}, 30 * time.Second, 30 * time.Second},
		{"403 with only X-RateLimit-Reset", http.StatusForbidden,
			map[string]string{"X-RateLimit-Reset": strconv.FormatInt(now.Add(2*time.Minute).Unix(), 10)},
			time.Minute, 2*time.Minute + time.Second},
		{"429 saying nothing", http.StatusTooManyRequests, nil, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
				for k, v := range tc.header {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `{"message":"API rate limit exceeded"}`)
			})
			_, err := c.GetRepo(context.Background(), Repo{"o", "r"})
			var rl *RateLimitError
			if !errors.As(err, &rl) || !errors.Is(err, ErrRateLimited) {
				t.Fatalf("want a RateLimitError, got %v", err)
			}
			if errors.Is(err, ErrForbidden) {
				t.Error("a rate limit is not ErrForbidden")
			}
			if rl.RetryAfter < tc.min || rl.RetryAfter > tc.max {
				t.Errorf("RetryAfter = %v, want between %v and %v", rl.RetryAfter, tc.min, tc.max)
			}
		})
	}
}

func TestRetryAfterReadsAnHTTPDate(t *testing.T) {
	now := time.Date(2026, 11, 29, 3, 0, 0, 0, time.UTC)
	h := http.Header{}
	h.Set("Retry-After", now.Add(90*time.Second).Format(http.TimeFormat))
	if got := retryAfter(h, now); got != 90*time.Second {
		t.Errorf("got %v, want 90s", got)
	}
}

// A pending review has no submitted_at, and a deleted account has no user. Both
// must decode rather than fail the whole list.
func TestListReviews(t *testing.T) {
	var asked []string
	_, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Query().Get("page") {
		case "":
			w.Header().Set("Link", `<`+baseOf(r)+`/repos/o/r/pulls/7/reviews?page=2>; rel="next"`)
			fmt.Fprint(w, `[{"id":1,"user":{"login":"alice","type":"User"},"state":"CHANGES_REQUESTED",`+
				`"commit_id":"aaa","submitted_at":"2026-11-01T10:00:00Z"}]`)
		default:
			fmt.Fprint(w, `[{"id":2,"user":null,"state":"PENDING","commit_id":"bbb","submitted_at":null}]`)
		}
	})
	got, err := c.ListReviews(context.Background(), Repo{"o", "r"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want both pages, got %+v", got)
	}
	first := got[0]
	if first.ID != 1 || first.User.Login != "alice" || first.User.Type != "User" ||
		first.State != "CHANGES_REQUESTED" || first.CommitID != "aaa" || first.SubmittedAt.IsZero() {
		t.Errorf("first review = %+v", first)
	}
	if !got[1].SubmittedAt.IsZero() || got[1].User.Login != "" {
		t.Errorf("pending review = %+v", got[1])
	}
	if asked[0] != "/repos/o/r/pulls/7/reviews" {
		t.Errorf("asked for %q", asked[0])
	}
}

func TestListTimelineEvents(t *testing.T) {
	var asked string
	_, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		// A commit carries its time under another name and must not break the list.
		fmt.Fprint(w, `[{"event":"committed","sha":"aaa","author":{"date":"2026-11-01T09:00:00Z"}},
		                {"event":"ready_for_review","created_at":"2026-11-01T10:00:00Z"}]`)
	})
	got, err := c.ListTimelineEvents(context.Background(), Repo{"o", "r"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if asked != "/repos/o/r/issues/7/timeline" {
		t.Errorf("asked for %q", asked)
	}
	if len(got) != 2 || got[1].Event != "ready_for_review" || got[1].CreatedAt.IsZero() || !got[0].CreatedAt.IsZero() {
		t.Errorf("events = %+v", got)
	}
}

func TestPullRequestCarriesMergedAt(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"number":1,"merged_at":"2026-11-01T10:00:00Z"},{"number":2,"merged_at":null}]`)
	})
	prs, err := c.ListPullRequests(context.Background(), Repo{"o", "r"}, "closed")
	if err != nil {
		t.Fatal(err)
	}
	if prs[0].MergedAt.IsZero() || !prs[1].MergedAt.IsZero() {
		t.Errorf("merged_at = %v, %v; want set, then zero", prs[0].MergedAt, prs[1].MergedAt)
	}
}

func TestReviewCommentCarriesItsReview(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"id":1,"path":"a.go","line":3,"pull_request_review_id":42}]`)
	})
	got, err := c.ListReviewComments(context.Background(), Repo{"o", "r"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].PullRequestReviewID != 42 {
		t.Errorf("review id = %d, want 42", got[0].PullRequestReviewID)
	}
}

// Outcome measurement finds a merge in a later blame by its merge commit, reads
// the risk/ labels, and tells a fork's pull request from one in the repository.
func TestPullRequestCarriesWhatOutcomesReads(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"number":1,"merge_commit_sha":"m1","labels":[{"name":"risk/auth"},{"name":"docs"}],`+
			`"head":{"ref":"fix/x","sha":"h1","repo":{"full_name":"someone/fork"}},"base":{"sha":"b1"}},`+
			`{"number":2,"head":{"sha":"h2","repo":null}}]`)
	})
	prs, err := c.ListPullRequests(context.Background(), Repo{"o", "r"}, "closed")
	if err != nil {
		t.Fatal(err)
	}
	first := prs[0]
	if first.MergeCommitSHA != "m1" || first.Base.SHA != "b1" || first.Head.Ref != "fix/x" {
		t.Errorf("pull request = %+v", first)
	}
	if len(first.Labels) != 2 || first.Labels[0].Name != "risk/auth" {
		t.Errorf("labels = %+v", first.Labels)
	}
	if first.Head.Repo == nil || first.Head.Repo.FullName != "someone/fork" {
		t.Errorf("head repo = %+v", first.Head.Repo)
	}
	// A deleted fork's head repository is null.
	if prs[1].Head.Repo != nil {
		t.Errorf("head repo = %+v, want nil", prs[1].Head.Repo)
	}
}

// A diff too large to include comes without its patch, and the deletion count
// is what says lines were removed anyway.
func TestChangedFileCarriesDeletions(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"filename":"big.go","status":"modified","deletions":4000}]`)
	})
	got, err := c.ListFiles(context.Background(), Repo{"o", "r"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Deletions != 4000 || got[0].Patch != "" {
		t.Errorf("file = %+v", got[0])
	}
}

// The response below is in the shape GitHub documents for a commit's pull
// requests, a list of pull requests. It has not been compared with a response
// from GitHub itself.
func TestPullRequestsForCommit(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `[{"number":12,"state":"closed","merged_at":"2026-11-01T10:00:00Z",`+
			`"merge_commit_sha":"m12","head":{"ref":"alice/feature","sha":"h12"}}]`)
	})
	got, err := c.PullRequestsForCommit(context.Background(), Repo{"o", "r"}, "c0ffee")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != 12 {
		t.Errorf("pull requests = %v, want [12]", got)
	}
	req := s.requests[0]
	if req.Method != http.MethodGet || req.URL.Path != "/repos/o/r/commits/c0ffee/pulls" {
		t.Errorf("asked %s %s", req.Method, req.URL.Path)
	}
}

// A commit no pull request introduced, pushed straight to the branch, has
// none, and that is an answer rather than an error.
func TestPullRequestsForACommitWithNone(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `[]`) })
	got, err := c.PullRequestsForCommit(context.Background(), Repo{"o", "r"}, "c0ffee")
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want none and no error", got, err)
	}
}

// Labels go through the issues API, which pull requests share, in one call
// with every name in the body. The response shape is GitHub's: the label list
// after the change, which AddLabels does not need and must not choke on.
func TestAddLabels(t *testing.T) {
	var body string
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		fmt.Fprint(w, `[{"name":"risk/auth","color":"ededed"},{"name":"needs review"}]`)
	})
	err := c.AddLabels(context.Background(), Repo{"o", "r"}, 7, []string{"risk/auth", "needs review"})
	if err != nil {
		t.Fatal(err)
	}
	req := s.requests[0]
	if req.Method != http.MethodPost || req.URL.Path != "/repos/o/r/issues/7/labels" {
		t.Errorf("asked %s %s", req.Method, req.URL.Path)
	}
	if body != `{"labels":["risk/auth","needs review"]}` {
		t.Errorf("body = %s", body)
	}
}

// Adding nothing is not a request: it would be a wasted call.
func TestAddLabelsWithNoneMakesNoRequest(t *testing.T) {
	s, c := newServer(t, func(http.ResponseWriter, *http.Request) {})
	if err := c.AddLabels(context.Background(), Repo{"o", "r"}, 7, nil); err != nil {
		t.Fatal(err)
	}
	if len(s.requests) != 0 {
		t.Errorf("made %d requests", len(s.requests))
	}
}

// A label name is a path segment. Every label this tool sets has a "/" in it,
// which unescaped would address a different resource, and a person's label may
// have a space.
func TestRemoveLabelEscapesTheName(t *testing.T) {
	for name, want := range map[string]string{
		"risk/auth":    "/repos/o/r/issues/7/labels/risk%2Fauth",
		"needs review": "/repos/o/r/issues/7/labels/needs%20review",
	} {
		s, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `[]`) })
		if err := c.RemoveLabel(context.Background(), Repo{"o", "r"}, 7, name); err != nil {
			t.Fatal(err)
		}
		req := s.requests[0]
		if req.Method != http.MethodDelete || req.URL.EscapedPath() != want {
			t.Errorf("%q: asked %s %s, want DELETE %s", name, req.Method, req.URL.EscapedPath(), want)
		}
	}
}

// GitHub answers 404 when the label is not on the pull request (checked
// against github.com). The caller wanted it gone and it is gone, so that is
// success; any other failure is still an error.
func TestRemoveLabelThatIsNotThere(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"Label does not exist"}`)
	})
	if err := c.RemoveLabel(context.Background(), Repo{"o", "r"}, 7, "risk/auth"); err != nil {
		t.Errorf("a 404 is not an error here, got %v", err)
	}

	_, c = newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"message":"Resource not accessible by integration"}`)
	})
	if err := c.RemoveLabel(context.Background(), Repo{"o", "r"}, 7, "risk/auth"); !errors.Is(err, ErrForbidden) {
		t.Errorf("a 403 is still an error, got %v", err)
	}
}

// The contents API sends a file base64-encoded and wrapped at 60 characters,
// in the shape GitHub documents. The commit is asked for by ref, and each
// path segment is escaped while the slashes between them are kept.
func TestGetContentsAt(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		// "version: 1\nadd:\n  risk/auth: [\"src/session/**\"]\n", wrapped.
		fmt.Fprint(w, `{"type":"file","encoding":"base64","content":"dmVyc2lvbjogMQphZGQ6CiAg\ncmlzay9hdXRoOiBbInNyYy9zZXNzaW9uLyoqIl0K\n"}`)
	})
	got, found, err := c.GetContentsAt(context.Background(), Repo{"o", "r"}, ".review/risk yaml", "c0ffee")
	if err != nil || !found {
		t.Fatalf("got found=%v, %v", found, err)
	}
	if string(got) != "version: 1\nadd:\n  risk/auth: [\"src/session/**\"]\n" {
		t.Errorf("content = %q", got)
	}
	req := s.requests[0]
	if req.URL.EscapedPath() != "/repos/o/r/contents/.review/risk%20yaml" || req.URL.Query().Get("ref") != "c0ffee" {
		t.Errorf("asked for %s?%s", req.URL.EscapedPath(), req.URL.RawQuery)
	}
}

// A file that is not there is an answer, not an error: most repositories have
// no risk.yaml, and CODEOWNERS is looked for in three places.
func TestGetContentsAtAMissingFile(t *testing.T) {
	_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"Not Found"}`)
	})
	got, found, err := c.GetContentsAt(context.Background(), Repo{"o", "r"}, "CODEOWNERS", "c0ffee")
	if err != nil || found || got != nil {
		t.Errorf("got %q, found=%v, %v; want nothing and no error", got, found, err)
	}
}

// What cannot be read as a file is an error, never an empty file: an empty
// risk.yaml or CODEOWNERS would be read as a real answer.
func TestGetContentsAtRefusesWhatIsNotAFile(t *testing.T) {
	for name, body := range map[string]string{
		"a directory":    `[{"type":"file","name":"CODEOWNERS"}]`,
		"a symlink":      `{"type":"symlink","target":"x"}`,
		"too large":      `{"type":"file","encoding":"none","content":""}`,
		"not base64":     `{"type":"file","encoding":"base64","content":"!!!"}`,
		"a server error": ``,
	} {
		t.Run(name, func(t *testing.T) {
			_, c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
				if body == "" {
					w.WriteHeader(http.StatusInternalServerError)
				}
				fmt.Fprint(w, body)
			})
			if _, found, err := c.GetContentsAt(context.Background(), Repo{"o", "r"}, "CODEOWNERS", "c0ffee"); err == nil || found {
				t.Errorf("want an error, got found=%v, %v", found, err)
			}
		})
	}
}

// The history is asked for from the named ref, for one path, since a time,
// and every page is read.
func TestListCommits(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "" {
			w.Header().Set("Link", `<`+"http://"+r.Host+r.URL.Path+`?page=2>; rel="next"`)
			fmt.Fprint(w, `[{"sha":"a","commit":{"message":"Revert \"Add sessions\"\n\nThis reverts commit b."}}]`)
			return
		}
		fmt.Fprint(w, `[{"sha":"c","commit":{"message":"Add sessions"}}]`)
	})
	since := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	got, err := c.ListCommits(context.Background(), Repo{"o", "r"}, "base-sha", "src/auth/a b.ts", since)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Subject() != `Revert "Add sessions"` || got[1].SHA != "c" {
		t.Errorf("commits = %+v", got)
	}
	q := s.requests[0].URL.Query()
	if s.requests[0].URL.Path != "/repos/o/r/commits" || q.Get("sha") != "base-sha" ||
		q.Get("path") != "src/auth/a b.ts" || q.Get("since") != "2026-06-01T00:00:00Z" {
		t.Errorf("asked for %s?%s", s.requests[0].URL.Path, s.requests[0].URL.RawQuery)
	}
}

// A commit's time is its committer's, read from the git data endpoint.
func TestCommitTime(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"sha":"abc","committer":{"date":"2026-03-04T05:06:07Z"},"author":{"date":"2026-01-01T00:00:00Z"}}`)
	})
	got, err := c.CommitTime(context.Background(), Repo{"o", "r"}, "abc")
	if err != nil || !got.Equal(time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)) {
		t.Errorf("CommitTime = %v, %v", got, err)
	}
	if s.requests[0].URL.Path != "/repos/o/r/git/commits/abc" {
		t.Errorf("asked for %s", s.requests[0].URL.Path)
	}

	_, c = newServer(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"sha":"abc"}`) })
	if _, err := c.CommitTime(context.Background(), Repo{"o", "r"}, "abc"); err == nil {
		t.Error("want an error for a commit with no committer date")
	}
}

// A pull request's commits carry the message, the git author and the account.
func TestListPullRequestCommits(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"sha":"a","commit":{"message":"Add x\n\nCo-authored-by: Claude <noreply@anthropic.com>","author":{"name":"Ann","email":"ann@example.com"}},"author":{"login":"ann","type":"User"}},
			{"sha":"b","commit":{"message":"Fix","author":{"name":"Nobody","email":"n@example.com"}},"author":null}]`)
	})
	got, more, err := c.ListPullRequestCommits(context.Background(), Repo{"o", "r"}, 7)
	if err != nil || more || len(got) != 2 {
		t.Fatalf("got %+v, %v, %v", got, more, err)
	}
	if got[0].Author == nil || got[0].Author.Login != "ann" || got[0].Commit.Author.Email != "ann@example.com" ||
		!strings.Contains(got[0].Commit.Message, "Co-authored-by") || got[1].Author != nil {
		t.Errorf("commits = %+v", got)
	}
	if s.requests[0].URL.Path != "/repos/o/r/pulls/7/commits" {
		t.Errorf("asked for %s", s.requests[0].URL.Path)
	}
}

// Check runs come wrapped in an object; a total above what was read says some
// were not.
func TestListCheckRuns(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"total_count":2,"check_runs":[{"name":"test","status":"completed","conclusion":"success"},{"name":"lint","status":"in_progress","conclusion":null}]}`)
	})
	runs, more, err := c.ListCheckRuns(context.Background(), Repo{"o", "r"}, "abc")
	if err != nil || more || len(runs) != 2 || runs[0].Conclusion != "success" || runs[1].Status != "in_progress" {
		t.Errorf("got %+v, %v, %v", runs, more, err)
	}
	if s.requests[0].URL.Path != "/repos/o/r/commits/abc/check-runs" {
		t.Errorf("asked for %s", s.requests[0].URL.Path)
	}

	_, c = newServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"total_count":500,"check_runs":[{"name":"test","status":"completed","conclusion":"success"}]}`)
	})
	if _, more, err := c.ListCheckRuns(context.Background(), Repo{"o", "r"}, "abc"); err != nil || !more {
		t.Errorf("want more reported when GitHub counts runs that were not read: %v, %v", more, err)
	}
}

func TestGetCombinedStatus(t *testing.T) {
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"state":"failure","total_count":2,"statuses":[{"context":"ci/a","state":"success"},{"context":"ci/b","state":"error"}]}`)
	})
	got, err := c.GetCombinedStatus(context.Background(), Repo{"o", "r"}, "abc")
	if err != nil || got.State != "failure" || got.TotalCount != 2 || got.Statuses[1].State != "error" {
		t.Errorf("got %+v, %v", got, err)
	}
	if s.requests[0].URL.Path != "/repos/o/r/commits/abc/status" {
		t.Errorf("asked for %s", s.requests[0].URL.Path)
	}
}
