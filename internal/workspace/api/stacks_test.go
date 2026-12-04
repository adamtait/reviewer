// SPDX-License-Identifier: MIT

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/api/apitypes"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/stacks"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

// stacksOn turns stack support on, as serve.go does when the configuration
// has a stacks block.
func (w *world) stacksOn(maxLayers int) {
	w.server.Stacks = stacks.NewService(w.cache, stacks.NewCalls(), maxLayers, 8<<20, w.server.log)
	w.http = nil
}

// get sends a GET with extra headers.
func (w *world) get(path string, cookie *http.Cookie, header map[string]string) *httptest.ResponseRecorder {
	w.t.Helper()
	if w.http == nil {
		w.http = w.server.Handler()
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	w.http.ServeHTTP(rec, req)
	return rec
}

// The commits of stack 5 on example/alpha: #21 on main, #22 on #21's branch.
const (
	stTrunk = "a000000000000000000000000000000000000000"
	stHead1 = "a100000000000000000000000000000000000000"
	stHead2 = "a200000000000000000000000000000000000000"
	stOld   = "a0f0000000000000000000000000000000000000"
)

func stackPulls(head2 string) []ghclient.StackPull {
	return []ghclient.StackPull{
		{Number: 21, Title: "Add the order type", State: "open", Head: ghclient.Ref{Ref: "orders", SHA: stHead1}, Base: ghclient.Ref{Ref: "main"}},
		{Number: 22, Title: "Price an order", State: "open", Head: ghclient.Ref{Ref: "pricing", SHA: head2}, Base: ghclient.Ref{Ref: "orders"}},
	}
}

// withStack puts stack 5 on example/alpha, with pull requests 21 and 22.
func (w *world) withStack() {
	gh := w.gh
	gh.SetStack("example", "alpha", ghclient.StackResource{Number: 5, Open: true, Base: ghclient.Ref{Ref: "main"}, PullRequests: stackPulls(stHead2)})
	gh.SetBranchTip("example", "alpha", "main", stTrunk)
	gh.SetBranchTip("example", "alpha", "orders", stHead1)
	gh.SetCompare("example", "alpha", stTrunk, stHead1, testgithub.Compare{Status: "ahead", AheadBy: 1, MergeBase: stTrunk,
		Files: []testgithub.File{{Filename: "src/order.ts", Status: "added", Patch: "@@ -0,0 +1 @@\n+export type Order = {};"}}})
	gh.SetCompare("example", "alpha", stHead1, stHead2, testgithub.Compare{Status: "ahead", AheadBy: 1, MergeBase: stHead1,
		Files: []testgithub.File{{Filename: "src/pricing.ts", Status: "added", Patch: "@@ -0,0 +1 @@\n+export const tax = 0.2;"}}})
	for i, p := range stackPulls(stHead2) {
		gh.AddPull("example", "alpha", testgithub.Pull{
			Number: p.Number, Title: p.Title, Author: "alice", HeadSHA: p.Head.SHA, HeadRef: p.Head.Ref,
			BaseSHA: stOld, BaseRef: p.Base.Ref, MergeBase: stOld,
			// The higher layer was updated last, so the list's order is fixed.
			Updated: time.Date(2026, 11, 20, 9, i, 0, 0, time.UTC),
			Stack:   &ghclient.Stack{Number: 5, Position: i + 1, Size: 2, Base: ghclient.Ref{Ref: "main"}},
			Files:   []testgithub.File{{Filename: "src/" + []string{"order", "pricing"}[i] + ".ts", Status: "added"}},
		})
	}
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("%v: %s", err, rec.Body.String())
	}
	return v
}

// viewStack loads stack 5 as alice and returns its snapshot and her cookie.
func (w *world) viewStack() (apitypes.StackView, *http.Cookie) {
	w.t.Helper()
	alice := w.signIn("alice")
	rec := w.get("/api/v1/repos/example/alpha/stacks/5", alice, nil)
	if rec.Code != http.StatusOK {
		w.t.Fatalf("stack_view: %d: %s", rec.Code, rec.Body.String())
	}
	return decodeBody[apitypes.StackView](w.t, rec), alice
}

func stackHeader(number int, identity string) map[string]string {
	return map[string]string{HeaderStack: itoa(number) + ":" + identity}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestTheStackView(t *testing.T) {
	w := newWorld(t)
	w.stacksOn(50)
	w.withStack()
	alice := w.signIn("alice")
	rec := w.get("/api/v1/repos/example/alpha/stacks/5", alice, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d: %s", rec.Code, rec.Body.String())
	}
	example(t, "stack_view", rec)
	view := decodeBody[apitypes.StackView](t, rec)
	if len(view.Layers) != 2 || view.Layers[1].LayerBaseSHA != stHead1 || !view.Layers[1].UpToDate || view.Tip != stHead2 {
		t.Errorf("view = %+v", view)
	}
	// The request line names the stack.
	line := logLines(t, w.log)
	last := line[len(line)-1]
	if last["route"] != "stack_view" || last["stack"] != float64(5) {
		t.Errorf("log line = %v", last)
	}
}

// Every recorded stack, served by the stand-in, comes back as the snapshot its
// fixture plans.
func TestTheStackViewOfEveryRecordedStack(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join("..", "stacks", "testdata", "*"))
	if len(dirs) == 0 {
		t.Fatal("no recorded stacks")
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := stacks.ReadFixture(dir)
			if err != nil {
				t.Fatal(err)
			}
			snap, _, err := f.Plan()
			if err != nil {
				t.Fatal(err)
			}
			w := newWorld(t)
			w.stacksOn(50)
			if err := w.gh.LoadFixture("example", "alpha", dir); err != nil {
				t.Fatal(err)
			}
			alice := w.signIn("alice")
			rec := w.get("/api/v1/repos/example/alpha/stacks/"+itoa(f.Stack.Number), alice, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("%d: %s", rec.Code, rec.Body.String())
			}
			want, _ := json.Marshal(stackView(snap))
			if got := strings.TrimSpace(rec.Body.String()); got != string(want) {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestTheStackCheck(t *testing.T) {
	w := newWorld(t)
	w.stacksOn(50)
	w.withStack()
	view, alice := w.viewStack()
	rec := w.get("/api/v1/repos/example/alpha/stacks/5/check", alice, stackHeader(5, view.Identity))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d: %s", rec.Code, rec.Body.String())
	}
	example(t, "stack_check", rec)
}

// Each row of the HTTP contract (docs/designs/pr-stacks.md, S2 item 4).
func TestTheStackRoutesContract(t *testing.T) {
	t.Run("stack support off: not found", func(t *testing.T) {
		w := newWorld(t)
		w.withStack()
		alice := w.signIn("alice")
		for _, path := range []string{"/stacks/5", "/stacks/5/check"} {
			rec := w.get("/api/v1/repos/example/alpha"+path, alice, stackHeader(5, strings.Repeat("a", 64)))
			if rec.Code != http.StatusNotFound || errorCode(t, rec) != apitypes.CodeNotFound {
				t.Errorf("%s: %d %s", path, rec.Code, rec.Body.String())
			}
		}
	})
	t.Run("no such stack: not found", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		alice := w.signIn("alice")
		rec := w.get("/api/v1/repos/example/alpha/stacks/77", alice, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("the header missing, malformed, or for another stack: bad request", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		w.withStack()
		view, alice := w.viewStack()
		for name, header := range map[string]map[string]string{
			"missing":       nil,
			"no identity":   {HeaderStack: "5"},
			"not hex":       {HeaderStack: "5:" + strings.Repeat("z", 64)},
			"short":         {HeaderStack: "5:abc"},
			"another stack": stackHeader(6, view.Identity),
		} {
			rec := w.get("/api/v1/repos/example/alpha/stacks/5/check", alice, header)
			if rec.Code != http.StatusBadRequest || errorCode(t, rec) != apitypes.CodeBadRequest {
				t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
			}
		}
		if rec := w.get("/api/v1/repos/example/alpha/stacks/x5", alice, nil); rec.Code != http.StatusBadRequest {
			t.Errorf("a stack number that is not one: %d", rec.Code)
		}
	})
	t.Run("too many layers: 422", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(1)
		w.withStack()
		alice := w.signIn("alice")
		rec := w.get("/api/v1/repos/example/alpha/stacks/5", alice, nil)
		if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != apitypes.CodeStackTooLong {
			t.Errorf("view: %d %s", rec.Code, rec.Body.String())
		}
		rec = w.get("/api/v1/repos/example/alpha/stacks/5/check", alice, stackHeader(5, strings.Repeat("a", 64)))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("check: %d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("the stack changed: 409 with the current layers", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		w.withStack()
		view, alice := w.viewStack()
		// #22 is pushed. The guard holds a 15-second copy, so wait past it.
		w.gh.SetStack("example", "alpha", ghclient.StackResource{Number: 5, Open: true, Base: ghclient.Ref{Ref: "main"},
			PullRequests: stackPulls("a300000000000000000000000000000000000000")})
		w.expireStackCopies()
		rec := w.get("/api/v1/repos/example/alpha/stacks/5/check", alice, stackHeader(5, view.Identity))
		if rec.Code != http.StatusConflict {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		example(t, "error_stack_changed", rec)
		body := decodeBody[apitypes.StackChangedError](t, rec)
		if body.Error.Code != apitypes.CodeStackChanged || len(body.Stack.Layers) != 2 ||
			body.Stack.Layers[1].HeadSHA != "a300000000000000000000000000000000000000" {
			t.Errorf("body = %+v", body)
		}
	})
	t.Run("GitHub's rate limit: 503 with the wait", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		w.withStack()
		alice := w.signIn("alice")
		w.gh.SetRateLimited(90 * time.Second)
		rec := w.get("/api/v1/repos/example/alpha/stacks/5", alice, nil)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		example(t, "error_rate_limited", rec)
		if body := decodeBody[apitypes.RateLimitedError](t, rec); body.RetryAfterSeconds != 90 {
			t.Errorf("body = %+v", body)
		}
	})
	t.Run("GitHub failed: today's 502", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		w.withStack()
		alice := w.signIn("alice")
		w.gh.Fail("/repos/example/alpha/stacks/", http.StatusInternalServerError)
		rec := w.get("/api/v1/repos/example/alpha/stacks/5", alice, nil)
		if rec.Code != http.StatusBadGateway || errorCode(t, rec) != apitypes.CodeGitHubFailed {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
}

// expireStackCopies makes the guard read GitHub again, as if 15 seconds had
// passed.
func (w *world) expireStackCopies() {
	stacks.ExpireCopiesForTest(w.server.Stacks)
}

// A stack copy remembered for one user is not served to another before the
// access check: carol cannot read example/alpha, and gets "not found" even
// with alice's valid snapshot in hand.
func TestARememberedStackIsNotServedBeforeTheAccessCheck(t *testing.T) {
	w := newWorld(t)
	w.stacksOn(50)
	w.withStack()
	view, _ := w.viewStack()
	carol := w.signIn("carol")
	before := len(w.gh.Calls())
	rec := w.get("/api/v1/repos/example/alpha/stacks/5/check", carol, stackHeader(5, view.Identity))
	if rec.Code != http.StatusNotFound {
		t.Errorf("carol: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range w.gh.Calls()[before:] {
		if strings.Contains(c, "/stacks/") {
			t.Errorf("carol's refused request reached the stack: %s", c)
		}
	}
}

func TestPullViewSaysWhereAPullRequestSitsInItsStack(t *testing.T) {
	pull := "/api/v1/repos/example/alpha/pulls/22"
	t.Run("on", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		w.withStack()
		alice := w.signIn("alice")
		rec := w.get(pull, alice, nil)
		example(t, "pull_view_stacked", rec)
		view := decodeBody[apitypes.PullView](t, rec)
		if view.Stack == nil || *view.Stack != (apitypes.StackRef{Number: 5, Position: 2, Size: 2, Trunk: "main"}) || view.StackUnavailable != nil {
			t.Errorf("stack %+v, unavailable %+v", view.Stack, view.StackUnavailable)
		}
		// Measured from the base branch's tip (#21's head), not base.sha.
		if view.MergeBaseSHA != stHead1 {
			t.Errorf("merge base %s, want %s", view.MergeBaseSHA, stHead1)
		}
	})
	t.Run("too long", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(1)
		w.withStack()
		view := decodeBody[apitypes.PullView](t, w.get(pull, w.signIn("alice"), nil))
		if view.Stack != nil || view.StackUnavailable == nil || !strings.Contains(view.StackUnavailable.Reason, "more layers") {
			t.Errorf("stack %+v, unavailable %+v", view.Stack, view.StackUnavailable)
		}
	})
	t.Run("off with a reason", func(t *testing.T) {
		w := newWorld(t)
		w.server.StacksOff = "stack support is off: the cache is too small"
		w.withStack()
		view := decodeBody[apitypes.PullView](t, w.get(pull, w.signIn("alice"), nil))
		if view.Stack != nil || view.StackUnavailable == nil || view.StackUnavailable.Reason != w.server.StacksOff {
			t.Errorf("stack %+v, unavailable %+v", view.Stack, view.StackUnavailable)
		}
		if view.MergeBaseSHA != stOld {
			t.Errorf("off: merge base %s, want today's %s", view.MergeBaseSHA, stOld)
		}
	})
	t.Run("block absent: neither", func(t *testing.T) {
		w := newWorld(t)
		w.withStack()
		rec := w.get(pull, w.signIn("alice"), nil)
		if strings.Contains(rec.Body.String(), `"stack`) {
			t.Errorf("a stack field with the block absent: %s", rec.Body.String())
		}
	})
}

// The list names each row's stack only when that stack's pages would show it,
// so the browser can group a stack's layers.
func TestPullListSaysWhichStackEachPullRequestIsIn(t *testing.T) {
	list := "/api/v1/repos/example/alpha/pulls"
	stacksOf := func(rec *httptest.ResponseRecorder) map[int]*apitypes.StackRef {
		out := map[int]*apitypes.StackRef{}
		for _, p := range decodeBody[apitypes.PullList](t, rec).Pulls {
			out[p.Number] = p.Stack
		}
		return out
	}
	t.Run("on", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(50)
		w.withStack()
		before := len(w.gh.Calls())
		rec := w.get(list, w.signIn("alice"), nil)
		example(t, "pull_list_stacked", rec)
		got := stacksOf(rec)
		for number, position := range map[int]int{21: 1, 22: 2} {
			want := apitypes.StackRef{Number: 5, Position: position, Size: 2, Trunk: "main"}
			if got[number] == nil || *got[number] != want {
				t.Errorf("#%d: stack %+v, want %+v", number, got[number], want)
			}
		}
		// GitHub's list already carries the stack: no stack read for a list.
		for _, c := range w.gh.Calls()[before:] {
			if strings.Contains(c, "/stacks/") || strings.Contains(c, "/compare/") {
				t.Errorf("the list asked GitHub for more than the list: %s", c)
			}
		}
	})
	t.Run("too long: not grouped", func(t *testing.T) {
		w := newWorld(t)
		w.stacksOn(1)
		w.withStack()
		for number, stack := range stacksOf(w.get(list, w.signIn("alice"), nil)) {
			if stack != nil {
				t.Errorf("#%d: stack %+v for a stack longer than maxLayers", number, stack)
			}
		}
	})
	t.Run("block absent: none", func(t *testing.T) {
		w := newWorld(t)
		w.withStack()
		rec := w.get(list, w.signIn("alice"), nil)
		if strings.Contains(rec.Body.String(), `"stack`) {
			t.Errorf("a stack field with the block absent: %s", rec.Body.String())
		}
	})
}

// Goal 9: the request line names the stack and the layer, with stack support
// on or off.
func TestPullViewLogsTheStackOnOrOff(t *testing.T) {
	for _, on := range []bool{true, false} {
		w := newWorld(t)
		if on {
			w.stacksOn(50)
		}
		w.withStack()
		alice := w.signIn("alice")
		w.log.Reset()
		w.get("/api/v1/repos/example/alpha/pulls/22", alice, nil)
		lines := logLines(t, w.log)
		last := lines[len(lines)-1]
		if last["stack"] != float64(5) || last["layer"] != float64(22) {
			t.Errorf("stacks on %v: log line = %v", on, last)
		}
	}
}

// A merged layer's page still says it is in the stack.
func TestAMergedLayersPullViewCarriesTheStack(t *testing.T) {
	w := newWorld(t)
	w.stacksOn(50)
	w.gh.AddPull("example", "alpha", testgithub.Pull{
		Number: 30, Title: "Merged layer", Author: "alice", Closed: true, Merged: true,
		HeadSHA: stHead1, HeadRef: "gone", BaseSHA: stOld, BaseRef: "also-gone", MergeBase: stOld,
		Stack: &ghclient.Stack{Number: 8, Position: 1, Size: 3, Base: ghclient.Ref{Ref: "main"}},
	})
	rec := w.get("/api/v1/repos/example/alpha/pulls/30", w.signIn("alice"), nil)
	view := decodeBody[apitypes.PullView](t, rec)
	if rec.Code != http.StatusOK || view.Stack == nil || view.Stack.Number != 8 || view.MergeBaseSHA != stOld {
		t.Errorf("%d: %+v", rec.Code, view)
	}
}

// With stack support on, every route is called and GitHub is only ever read.
func TestEveryRouteIsReadOnly(t *testing.T) {
	w := newWorld(t)
	w.stacksOn(50)
	w.withStack()
	view, alice := w.viewStack()
	for _, route := range w.server.Routes() {
		if !route.Repo {
			continue
		}
		path := fill(route.Pattern, "example", "alpha")
		path = strings.Replace(path, "/stacks/1", "/stacks/5", 1)
		if route.Method == http.MethodGet {
			w.get(path, alice, stackHeader(5, view.Identity))
		} else {
			w.do(route.Method, path, map[string]string{}, alice, false)
		}
	}
	for _, c := range w.gh.Calls() {
		method, _, _ := strings.Cut(c, " ")
		if method != http.MethodGet && method != "DOWNLOAD" {
			t.Errorf("a call that is not a read: %s", c)
		}
	}
}

func TestStackLabels(t *testing.T) {
	w := newWorld(t)
	w.stacksOn(50)
	w.withStack()
	view, alice := w.viewStack()
	rec := w.get("/api/v1/repos/example/alpha/stacks/5/labels?layer=22", alice, stackHeader(5, view.Identity))
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	example(t, "stack_labels", rec)
	labels := decodeBody[apitypes.LayerLabels](t, rec)
	if len(labels.Files) != 1 || labels.Files[0].Path != "src/pricing.ts" ||
		len(labels.Files[0].Runs) != 1 || !reflect.DeepEqual(labels.Files[0].Runs[0], apitypes.LabelRun{StartLine: 0, EndLine: 1, Label: apitypes.LabelValue{Kind: "layer", Number: 22}}) {
		t.Errorf("labels = %+v", labels)
	}
	lines := logLines(t, w.log)
	if last := lines[len(lines)-1]; last["route"] != "stack_labels" || last["stack"] != float64(5) || last["layer"] != float64(22) {
		t.Errorf("log line = %v", last)
	}

	// A layer that is not an open layer of the stack, or none named.
	for _, q := range []string{"?layer=99", "?layer=x", ""} {
		rec := w.get("/api/v1/repos/example/alpha/stacks/5/labels"+q, alice, stackHeader(5, view.Identity))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: %d %s", q, rec.Code, rec.Body.String())
		}
	}
	// Guarded: an old snapshot gets 409.
	w.gh.SetStack("example", "alpha", ghclient.StackResource{Number: 5, Open: true, Base: ghclient.Ref{Ref: "main"},
		PullRequests: stackPulls("a300000000000000000000000000000000000000")})
	w.expireStackCopies()
	if rec := w.get("/api/v1/repos/example/alpha/stacks/5/labels?layer=22", alice, stackHeader(5, view.Identity)); rec.Code != http.StatusConflict {
		t.Errorf("an old snapshot: %d", rec.Code)
	}
}

// The labels of every recorded stack's layers come back as the composer
// makes them, lines counted from 0.
func TestStackLabelsOfEveryRecordedStack(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join("..", "stacks", "testdata", "*"))
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := stacks.ReadFixture(dir)
			if err != nil {
				t.Fatal(err)
			}
			snap, results, err := f.Plan()
			if err != nil {
				t.Fatal(err)
			}
			want := stackmap.Compose(snap, results)
			w := newWorld(t)
			w.stacksOn(60)
			if err := w.gh.LoadFixture("example", "alpha", dir); err != nil {
				t.Fatal(err)
			}
			alice := w.signIn("alice")
			path := "/api/v1/repos/example/alpha/stacks/" + itoa(f.Stack.Number)
			view := decodeBody[apitypes.StackView](t, w.get(path, alice, nil))
			for _, l := range snap.Layers {
				ll, open := want.ForLayer(l.Number)
				if !open {
					continue
				}
				rec := w.get(path+"/labels?layer="+itoa(l.Number), alice, stackHeader(f.Stack.Number, view.Identity))
				if rec.Code != http.StatusOK {
					t.Fatalf("#%d: %d %s", l.Number, rec.Code, rec.Body.String())
				}
				wantJSON, _ := json.Marshal(layerLabels(ll))
				if got := strings.TrimSpace(rec.Body.String()); got != string(wantJSON) {
					t.Errorf("#%d differs", l.Number)
				}
			}
		})
	}
}
