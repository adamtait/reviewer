// SPDX-License-Identifier: MIT

// Package testgithub is a small stand-in for GitHub's API, for the workspace's
// tests.
//
// It answers as GitHub does where the workspace's safety depends on it: an
// unknown token is 401, and a private repository a user cannot read is 404,
// exactly as if it did not exist. It is used only from tests.
package testgithub

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
)

// Repo is one repository the stand-in knows.
type Repo struct {
	Private bool
	// Readers are the logins that can read it. A public repository is readable
	// by every valid token, whatever this says.
	Readers []string
}

// Pull is one pull request the stand-in knows.
type Pull struct {
	Number  int
	Title   string
	Body    string
	Author  string
	Closed  bool
	Draft   bool
	HeadSHA string
	HeadRef string
	// BaseSHA is the tip of the base branch, which is not where the diff is
	// measured from. MergeBase is.
	BaseSHA   string
	BaseRef   string
	MergeBase string
	Updated   time.Time
	Files     []File
	// ChangedFiles is the count GitHub reports. Zero means len(Files); set it
	// higher to stand for a pull request whose file list GitHub cut short.
	ChangedFiles int
	// Stack is the pull request's place in a stack, sent as "stack" when set.
	Stack *ghclient.Stack
	// Merged marks a closed pull request as merged.
	Merged bool
}

// Run is one run of a workflow, with what it saved.
type Run struct {
	ID      int64
	HeadSHA string
	// Event is what started it. Empty means "push".
	Event string
	// Workflow is the workflow's file name, under .github/workflows/.
	Workflow string
	// Status is "completed", "in_progress" or "queued". Empty means "completed".
	Status string
	// Conclusion is "success", "failure" and so on, for a completed run.
	Conclusion string
	Created    time.Time
	Artifacts  []Artifact
}

// Artifact is a file a run saved.
type Artifact struct {
	ID      int64
	Name    string
	Expired bool
	// Zip is the artifact's content, as GitHub serves it: a zip archive.
	Zip []byte
}

// File is one file a pull request changes, in GitHub's words.
type File struct {
	Filename string `json:"filename"`
	// Status is one of GitHub's: added, removed, modified, renamed, copied,
	// changed, unchanged.
	Status           string `json:"status"`
	PreviousFilename string `json:"previous_filename,omitempty"`
	// Patch is the file's unified diff, as GitHub sends it; empty for none.
	Patch string `json:"patch,omitempty"`
}

// Compare is GitHub's answer to a compare of two commits.
type Compare struct {
	Status            string
	AheadBy, BehindBy int
	MergeBase         string
	Files             []File
	// FailTimes makes the compare answer 502 this many times before it
	// answers.
	FailTimes int
}

// Server is the stand-in.
type Server struct {
	*httptest.Server
	// downloads is a second host, the one archive requests are redirected to,
	// as GitHub redirects them to a host that is not its API.
	downloads *httptest.Server

	mu       sync.Mutex
	tokens   map[string]string        // token -> login
	repos    map[string]Repo          // "owner/name", lower-cased
	pulls    map[string]map[int]Pull  // by repository
	archives map[string][]byte        // "owner/name@sha" -> gzip tar
	runs     map[string][]Run         // by repository
	failing  map[string]int           // path prefix -> status
	slow     map[string]chan struct{} // path prefix -> closed to let it answer
	calls    []string
	leaked   int

	stacks    map[string]map[int]ghclient.StackResource // by repository
	tips      map[string]map[string]string              // by repository: branch -> commit
	compares  map[string]map[string]*Compare            // by repository: "base...head" -> answer
	rateLimit time.Duration                             // when set, every call is a 429
	limited   bool
}

// New starts a stand-in that is closed when the test ends.
func New(t *testing.T) *Server {
	t.Helper()
	s := &Server{
		tokens: map[string]string{}, repos: map[string]Repo{},
		pulls: map[string]map[int]Pull{}, archives: map[string][]byte{}, runs: map[string][]Run{},
		failing: map[string]int{}, slow: map[string]chan struct{}{},
		stacks: map[string]map[int]ghclient.StackResource{}, tips: map[string]map[string]string{},
		compares: map[string]map[string]*Compare{},
	}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	s.downloads = httptest.NewServer(http.HandlerFunc(s.serveDownload))
	t.Cleanup(s.Close)
	t.Cleanup(s.downloads.Close)
	return s
}

// AddPull adds or replaces a pull request.
func (s *Server) AddPull(owner, name string, p Pull) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(owner + "/" + name)
	if s.pulls[key] == nil {
		s.pulls[key] = map[int]Pull{}
	}
	s.pulls[key][p.Number] = p
}

// AddRun adds a workflow run, or replaces the one with the same identifier.
func (s *Server) AddRun(owner, name string, run Run) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(owner + "/" + name)
	for i, have := range s.runs[key] {
		if have.ID == run.ID {
			s.runs[key][i] = run
			return
		}
	}
	s.runs[key] = append(s.runs[key], run)
}

// SetArchive sets what the archive call returns for a commit.
func (s *Server) SetArchive(owner, name, sha string, gzipTar []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.archives[strings.ToLower(owner+"/"+name)+"@"+sha] = gzipTar
}

// SetStack adds or replaces a stack, served at /repos/{o}/{r}/stacks/{n}. Call
// it again to change the stack between two requests.
func (s *Server) SetStack(owner, name string, stack ghclient.StackResource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(owner + "/" + name)
	if s.stacks[key] == nil {
		s.stacks[key] = map[int]ghclient.StackResource{}
	}
	s.stacks[key][stack.Number] = stack
}

// SetBranchTip sets the commit a branch points at, for /git/ref/heads/{branch}
// and for compares asked by branch name.
func (s *Server) SetBranchTip(owner, name, branch, sha string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(owner + "/" + name)
	if s.tips[key] == nil {
		s.tips[key] = map[string]string{}
	}
	s.tips[key][branch] = sha
}

// SetCompare sets the answer to a compare of base and head. It wins over the
// compare a pull request's commits imply. A compare asked by branch name is
// answered by resolving the names through SetBranchTip first; one set here
// under a branch name is found by that name too.
func (s *Server) SetCompare(owner, name, base, head string, c Compare) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(owner + "/" + name)
	if s.compares[key] == nil {
		s.compares[key] = map[string]*Compare{}
	}
	s.compares[key][base+"..."+head] = &c
}

// SetRateLimited makes every later request answer 429 with a Retry-After of
// retryAfter, as GitHub does when a token's limit is spent. Zero lifts it.
func (s *Server) SetRateLimited(retryAfter time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rateLimit, s.limited = retryAfter, retryAfter > 0
}

// LoadFixture loads a stack recorded by tools/recordstack: its stack, the
// trunk's tip, every compare and each open pull request with its files, as
// GitHub sent them (trimmed by the recorder). The repository must already be set with SetRepo.
func (s *Server) LoadFixture(owner, name, dir string) error {
	read := func(rel string, into any) error {
		raw, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, into)
	}
	var stack ghclient.StackResource
	if err := read("stack.json", &stack); err != nil {
		return err
	}
	s.SetStack(owner, name, stack)
	var trunk struct {
		Ref    string `json:"ref"`
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := read("trunk.json", &trunk); err != nil {
		return err
	}
	s.SetBranchTip(owner, name, strings.TrimPrefix(trunk.Ref, "refs/heads/"), trunk.Object.SHA)
	for _, sub := range []string{"compare", "github-diff"} {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		for _, e := range entries {
			base, head, ok := strings.Cut(strings.TrimSuffix(e.Name(), ".json"), "...")
			if !ok {
				continue
			}
			base, _ = url.PathUnescape(base)
			var raw struct {
				Status    string `json:"status"`
				AheadBy   int    `json:"ahead_by"`
				BehindBy  int    `json:"behind_by"`
				MergeBase struct {
					SHA string `json:"sha"`
				} `json:"merge_base_commit"`
				Files []File `json:"files"`
			}
			if err := read(filepath.Join(sub, e.Name()), &raw); err != nil {
				return err
			}
			s.SetCompare(owner, name, base, head, Compare{Status: raw.Status, AheadBy: raw.AheadBy,
				BehindBy: raw.BehindBy, MergeBase: raw.MergeBase.SHA, Files: raw.Files})
		}
	}
	for _, sp := range stack.PullRequests {
		var raw struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			State  string `json:"state"`
			Draft  bool   `json:"draft"`
			Merged bool   `json:"merged"`
			Head   struct {
				Ref string `json:"ref"`
				SHA string `json:"sha"`
			} `json:"head"`
			Base struct {
				Ref string `json:"ref"`
				SHA string `json:"sha"`
			} `json:"base"`
			Stack *ghclient.Stack `json:"stack"`
		}
		err := read(filepath.Join("pulls", strconv.Itoa(sp.Number)+".json"), &raw)
		if os.IsNotExist(err) && sp.State != "open" {
			// Only open pull requests are recorded in full; a closed one is
			// served from what the stack says about it, with no files.
			s.AddPull(owner, name, Pull{Number: sp.Number, Title: sp.Title, Closed: true,
				Merged: sp.MergedAt != nil, HeadSHA: sp.Head.SHA, HeadRef: sp.Head.Ref, BaseRef: sp.Base.Ref})
			continue
		}
		if err != nil {
			return err
		}
		var files []File
		if err := read(filepath.Join("pulls", strconv.Itoa(sp.Number)+"-files.json"), &files); err != nil {
			return err
		}
		s.AddPull(owner, name, Pull{Number: raw.Number, Title: raw.Title, Closed: raw.State != "open",
			Draft: raw.Draft, Merged: raw.Merged, HeadSHA: raw.Head.SHA, HeadRef: raw.Head.Ref,
			BaseSHA: raw.Base.SHA, BaseRef: raw.Base.Ref, Files: files, Stack: raw.Stack})
	}
	return nil
}

// Fail makes every request whose path begins with prefix answer with status,
// whoever asks. A status of 0 removes the rule.
func (s *Server) Fail(prefix string, status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if status == 0 {
		delete(s.failing, prefix)
		return
	}
	s.failing[prefix] = status
}

// Hold makes every request whose path begins with prefix wait until the
// returned function is called.
func (s *Server) Hold(prefix string) (release func()) {
	gate := make(chan struct{})
	s.mu.Lock()
	s.slow[prefix] = gate
	s.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { close(gate) }) }
}

// TokenLeaks is how many requests to the download host carried an
// Authorization header. It must stay zero: the address a download is
// redirected to is on another host, and the user's token must not follow.
func (s *Server) TokenLeaks() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.leaked
}

// CallsTo counts the requests served whose path begins with prefix.
func (s *Server) CallsTo(prefix string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, call := range s.calls {
		if _, path, _ := strings.Cut(call, " "); strings.HasPrefix(path, prefix) {
			n++
		}
	}
	return n
}

// Token returns a credential in the shape of a fine-grained token for a made-up
// user. Built here rather than written out in a test, so no test file holds a
// string that looks like a credential.
func Token(name string) string { return "github" + "_pat_" + name }

// AddUser registers a login and returns the token that acts as them.
func (s *Server) AddUser(login string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	token := Token(login)
	s.tokens[token] = login
	return token
}

// RevokeUser makes a user's token stop working.
func (s *Server) RevokeUser(login string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, Token(login))
}

// SetRepo adds or replaces a repository.
func (s *Server) SetRepo(owner, name string, repo Repo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repos[strings.ToLower(owner+"/"+name)] = repo
}

// Calls returns every request path served so far.
func (s *Server) Calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

// Client returns a GitHub client that talks to the stand-in with a token.
func (s *Server) Client(token string) (*ghclient.REST, error) {
	return ghclient.New(s.URL, token, "workspace-test")
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.calls = append(s.calls, r.Method+" "+r.URL.Path)
	login, known := s.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
	s.mu.Unlock()

	if !known {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Bad credentials"})
		return
	}
	s.mu.Lock()
	limited, wait := s.limited, s.rateLimit
	s.mu.Unlock()
	if limited {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())))
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"message": "API rate limit exceeded"})
		return
	}
	if gate, status := s.rules(r.URL.Path); gate != nil || status != 0 {
		if gate != nil {
			select {
			case <-gate:
			case <-r.Context().Done():
				return
			}
		}
		if status != 0 {
			writeJSON(w, status, map[string]string{"message": http.StatusText(status)})
			return
		}
	}

	notFound := func() {
		// GitHub does not say which: a repository you cannot see and one that
		// does not exist are the same answer. So is anything inside either.
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	}
	// Split the escaped path, so an escaped "/" inside a branch name stays in
	// its segment, then unescape each segment.
	parts := strings.Split(strings.Trim(r.URL.EscapedPath(), "/"), "/")
	for i, part := range parts {
		if unescaped, err := url.PathUnescape(part); err == nil {
			parts[i] = unescaped
		}
	}
	if r.URL.Path == "/user" {
		writeJSON(w, http.StatusOK, map[string]string{"login": login, "type": "User"})
		return
	}
	if len(parts) < 3 || parts[0] != "repos" {
		notFound()
		return
	}
	key := strings.ToLower(parts[1] + "/" + parts[2])
	s.mu.Lock()
	repo, exists := s.repos[key]
	s.mu.Unlock()
	if !exists || (repo.Private && !contains(repo.Readers, login)) {
		notFound()
		return
	}

	rest := parts[3:]
	switch {
	case len(rest) == 0:
		visibility := "public"
		if repo.Private {
			visibility = "private"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"full_name": parts[1] + "/" + parts[2], "private": repo.Private, "visibility": visibility,
		})

	case len(rest) == 1 && rest[0] == "pulls":
		writeJSON(w, http.StatusOK, s.listPulls(key))

	case len(rest) >= 2 && rest[0] == "pulls":
		number, _ := strconv.Atoi(rest[1])
		s.mu.Lock()
		pull, found := s.pulls[key][number]
		s.mu.Unlock()
		switch {
		case !found:
			notFound()
		case len(rest) == 2:
			writeJSON(w, http.StatusOK, pullJSON(pull, true))
		case len(rest) == 3 && rest[2] == "files":
			files := pull.Files
			if files == nil {
				files = []File{}
			}
			writeJSON(w, http.StatusOK, files)
		default:
			notFound()
		}

	case len(rest) == 2 && rest[0] == "stacks":
		number, _ := strconv.Atoi(rest[1])
		s.mu.Lock()
		stack, found := s.stacks[key][number]
		s.mu.Unlock()
		if !found {
			notFound()
			return
		}
		writeJSON(w, http.StatusOK, stack)

	case len(rest) >= 4 && rest[0] == "git" && rest[1] == "ref" && rest[2] == "heads":
		branch := strings.Join(rest[3:], "/")
		s.mu.Lock()
		sha, found := s.tips[key][branch]
		s.mu.Unlock()
		if !found {
			notFound()
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ref": "refs/heads/" + branch,
			"object": map[string]string{"sha": sha, "type": "commit"}})

	case len(rest) >= 2 && rest[0] == "compare":
		// A branch name with an unescaped "/" spans segments.
		base, head, ok := strings.Cut(strings.Join(rest[1:], "/"), "...")
		if !ok {
			notFound()
			return
		}
		if c, answer := s.setCompare(key, base, head); answer {
			if c == nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"message": "Bad Gateway"})
				return
			}
			files := c.Files
			if files == nil {
				files = []File{}
			}
			writeJSON(w, http.StatusOK, map[string]any{"status": c.Status, "ahead_by": c.AheadBy,
				"behind_by": c.BehindBy, "merge_base_commit": map[string]string{"sha": c.MergeBase}, "files": files})
			return
		}
		s.mu.Lock()
		mergeBase := ""
		for _, pull := range s.pulls[key] {
			if pull.BaseSHA == base && pull.HeadSHA == head {
				mergeBase = pull.MergeBase
			}
		}
		s.mu.Unlock()
		if mergeBase == "" {
			notFound()
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"merge_base_commit": map[string]string{"sha": mergeBase}})

	case len(rest) == 4 && rest[0] == "actions" && rest[1] == "workflows" && rest[3] == "runs":
		query := r.URL.Query()
		s.mu.Lock()
		runs := []map[string]any{}
		for _, run := range s.runs[key] {
			event := run.Event
			if event == "" {
				event = "push"
			}
			if run.Workflow != rest[2] || run.HeadSHA != query.Get("head_sha") || event != query.Get("event") {
				continue
			}
			status := run.Status
			if status == "" {
				status = "completed"
			}
			var conclusion any
			if status == "completed" {
				conclusion = run.Conclusion
			}
			runs = append(runs, map[string]any{
				"id": run.ID, "head_sha": run.HeadSHA, "event": event, "path": ".github/workflows/" + run.Workflow,
				"status": status, "conclusion": conclusion, "created_at": run.Created.UTC().Format(time.RFC3339),
				"html_url": NotTheLink,
			})
		}
		s.mu.Unlock()
		// A list wrapped in an object, as GitHub's Actions lists are.
		writeJSON(w, http.StatusOK, map[string]any{"total_count": len(runs), "workflow_runs": runs})

	case len(rest) == 4 && rest[0] == "actions" && rest[1] == "runs" && rest[3] == "artifacts":
		id, _ := strconv.ParseInt(rest[2], 10, 64)
		s.mu.Lock()
		artifacts := []map[string]any{}
		for _, run := range s.runs[key] {
			if run.ID != id {
				continue
			}
			for _, artifact := range run.Artifacts {
				if name := r.URL.Query().Get("name"); name != "" && artifact.Name != name {
					continue
				}
				artifacts = append(artifacts, map[string]any{
					"id": artifact.ID, "name": artifact.Name, "size_in_bytes": len(artifact.Zip), "expired": artifact.Expired,
				})
			}
		}
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"total_count": len(artifacts), "artifacts": artifacts})

	case len(rest) == 4 && rest[0] == "actions" && rest[1] == "artifacts" && rest[3] == "zip":
		id, _ := strconv.ParseInt(rest[2], 10, 64)
		if _, found := s.artifact(key, id); !found {
			notFound()
			return
		}
		w.Header().Set("Location", fmt.Sprintf("%s/signed/artifact/%s/%d?signature=do-not-print-this", s.downloads.URL, key, id))
		w.WriteHeader(http.StatusFound)

	case len(rest) == 2 && rest[0] == "tarball":
		s.mu.Lock()
		_, found := s.archives[key+"@"+rest[1]]
		s.mu.Unlock()
		if !found {
			notFound()
			return
		}
		// As GitHub does: a redirect to another host, to an address that is
		// its own credential.
		w.Header().Set("Location", fmt.Sprintf("%s/signed/%s@%s?signature=do-not-print-this", s.downloads.URL, key, rest[1]))
		w.WriteHeader(http.StatusFound)

	default:
		notFound()
	}
}

// setCompare finds a compare set with SetCompare, by the names asked or by the
// commits they resolve to. answer is false when none was set; a nil compare
// with answer true is a failure still owed (FailTimes).
func (s *Server) setCompare(key, base, head string) (c *Compare, answer bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.compares[key][base+"..."+head]
	if !ok {
		resolve := func(ref string) string {
			if sha, ok := s.tips[key][ref]; ok {
				return sha
			}
			return ref
		}
		found, ok = s.compares[key][resolve(base)+"..."+resolve(head)]
	}
	if !ok {
		return nil, false
	}
	if found.FailTimes > 0 {
		found.FailTimes--
		return nil, true
	}
	return found, true
}

// artifact finds a live artifact of a repository by its identifier.
func (s *Server) artifact(key string, id int64) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, run := range s.runs[key] {
		for _, artifact := range run.Artifacts {
			if artifact.ID == id && !artifact.Expired {
				return artifact.Zip, true
			}
		}
	}
	return nil, false
}

// rules returns the gate and the forced status for a path, if any.
func (s *Server) rules(path string) (gate chan struct{}, status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for prefix, g := range s.slow {
		if strings.HasPrefix(path, prefix) {
			gate = g
		}
	}
	for prefix, code := range s.failing {
		if strings.HasPrefix(path, prefix) {
			status = code
		}
	}
	return gate, status
}

// listPulls returns the open pull requests, most recently updated first.
func (s *Server) listPulls(key string) []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	var open []Pull
	for _, pull := range s.pulls[key] {
		if !pull.Closed {
			open = append(open, pull)
		}
	}
	sort.Slice(open, func(i, j int) bool { return open[i].Updated.After(open[j].Updated) })
	out := make([]map[string]any, 0, len(open))
	for _, pull := range open {
		out = append(out, pullJSON(pull, false))
	}
	return out
}

// NotTheLink is what the stand-in sends as a pull request's web address. A
// response from the workspace that contains it has passed on an address that
// arrived as data.
const NotTheLink = "//elsewhere.invalid/not-the-link-to-show"

// pullJSON is a pull request as GitHub writes one. The count of changed files
// is present only when one pull request is read, as on GitHub.
func pullJSON(p Pull, single bool) map[string]any {
	state := "open"
	if p.Closed {
		state = "closed"
	}
	out := map[string]any{
		"number": p.Number, "title": p.Title, "body": p.Body, "state": state, "draft": p.Draft, "merged": p.Merged,
		"user":       map[string]string{"login": p.Author, "type": "User"},
		"head":       map[string]string{"sha": p.HeadSHA, "ref": p.HeadRef},
		"base":       map[string]string{"sha": p.BaseSHA, "ref": p.BaseRef},
		"updated_at": p.Updated.UTC().Format(time.RFC3339),
		"created_at": p.Updated.UTC().Format(time.RFC3339),
		// Deliberately not an address on GitHub. The workspace builds its own
		// link and must not pass this one on.
		"html_url": NotTheLink,
	}
	if p.Stack != nil {
		out["stack"] = p.Stack
	}
	if single {
		count := p.ChangedFiles
		if count == 0 {
			count = len(p.Files)
		}
		out["changed_files"] = count
	}
	return out
}

// serveDownload is the second host. It knows nothing of tokens: the address is
// the credential.
func (s *Server) serveDownload(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.calls = append(s.calls, "DOWNLOAD "+r.URL.Path)
	if r.Header.Get("Authorization") != "" {
		s.leaked++
	}
	body, found := s.archives[strings.TrimPrefix(r.URL.Path, "/signed/")]
	s.mu.Unlock()
	if rest, isArtifact := strings.CutPrefix(r.URL.Path, "/signed/artifact/"); isArtifact {
		// "owner/name/id"
		if at := strings.LastIndexByte(rest, '/'); at > 0 {
			id, _ := strconv.ParseInt(rest[at+1:], 10, 64)
			body, found = s.artifact(rest[:at], id)
		}
	}

	if gate, _ := s.rules(r.URL.Path); gate != nil {
		select {
		case <-gate:
		case <-r.Context().Done():
			return
		}
	}
	if !found || r.URL.Query().Get("signature") == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(body)
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Archive builds a commit's archive the way GitHub lays one out: gzip over tar,
// a global header first, and every file under one top-level folder. Files are
// written in path order, so the same files always give the same bytes.
func Archive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const top = "example-repository-0123abc/"
	check(tw.WriteHeader(&tar.Header{
		Typeflag: tar.TypeXGlobalHeader, Name: "pax_global_header",
		PAXRecords: map[string]string{"comment": strings.Repeat("0", 40)},
	}))
	check(tw.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: top, Mode: 0o755}))
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		body := files[path]
		check(tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: top + path, Size: int64(len(body)), Mode: 0o644}))
		_, err := tw.Write([]byte(body))
		check(err)
	}
	check(tw.Close())
	check(zw.Close())
	return buf.Bytes()
}

// Zip builds a zip archive of files, as an artifact's content is.
func Zip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(files[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
