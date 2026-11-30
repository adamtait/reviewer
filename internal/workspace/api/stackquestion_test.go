// SPDX-License-Identifier: MIT

package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/model"
	"github.com/adamtait/reviewer/internal/workspace/api/apitypes"
	"github.com/adamtait/reviewer/internal/workspace/gateway"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

// stackQuestions is the reference stack (stackrefs_test.go) with its two pull
// requests, so a question can read the layer's description.
func stackQuestions(t *testing.T) (*world, *http.Cookie, string) {
	t.Helper()
	w, alice, identity := referenceStack(t, "1.0.0", true)
	for _, p := range []struct {
		number    int
		head, ref string
	}{{31, rsHead1, "main"}, {32, rsHead2, "make"}} {
		w.gh.AddPull("example", "alpha", testgithub.Pull{Number: p.number, Title: "layer", Body: "Why this layer.", Author: "alice",
			HeadSHA: p.head, BaseSHA: rsTrunk, BaseRef: p.ref, MergeBase: rsTrunk,
			Stack: &ghclient.Stack{Number: 6, Position: p.number - 30, Size: 2, Base: ghclient.Ref{Ref: "main"}}})
	}
	return w, alice, identity
}

func stackAsk(identity string, pull int) apitypes.Ask {
	return apitypes.Ask{Text: "Where is makeOrder used above this layer?", PullNumber: pull,
		Stack: &apitypes.AskStack{Number: 6, Identity: identity}}
}

// turnText is the text the model is sent in a request's turns.
func turnText(req model.ConvRequest) string {
	var all []string
	for _, turn := range req.Turns {
		for _, part := range turn.Parts {
			if text, ok := part.(model.Text); ok {
				all = append(all, text.Text)
			}
		}
	}
	return strings.Join(all, "\n")
}

func toolNames(req model.ConvRequest) string {
	var out []string
	for _, tl := range req.Tools {
		out = append(out, tl.Name)
	}
	return strings.Join(out, " ")
}

func TestAStackQuestionIsOfferedTheStackAndReadsTheTip(t *testing.T) {
	w, alice, identity := stackQuestions(t)
	scripted := w.script(
		gateway.Asks(500, model.ToolCall{ID: "c1", Name: "read_file", ArgumentsJSON: `{"path":"src/pricing.ts","layer":"tip"}`}),
		gateway.Says("It is used in src/pricing.ts, which #32 adds.", 600),
	)
	w.log.Reset()
	rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(identity, 31), alice, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	evs := events(t, rec)
	if !strings.HasSuffix(names(evs), "done") {
		t.Fatalf("events: %s", names(evs))
	}
	var excerpt map[string]any
	for _, ev := range evs {
		if ev.name == apitypes.EventExcerpt {
			excerpt = ev.data
		}
	}
	if excerpt == nil || excerpt["sha"] != rsHead2 || excerpt["path"] != "src/pricing.ts" {
		t.Errorf("the excerpt from the tip: %v", excerpt)
	}
	first := scripted.Requests()[0]
	if got := toolNames(first); !strings.Contains(got, "stack_outline") || !strings.Contains(got, "layer_of") {
		t.Errorf("tools offered: %s", got)
	}
	if text := turnText(first); !strings.Contains(text, "layer 1 of 2 of a stack of pull requests (stack 6)") {
		t.Errorf("the model is not told where in the stack the reader is:\n%s", text)
	}
	var line map[string]any
	for _, l := range logLines(t, w.log) {
		if l["route"] == "question" {
			line = l
		}
	}
	if line["stack"] != float64(6) || line["layer"] != float64(31) || line["archives"] != float64(2) {
		t.Errorf("request line = %v", line)
	}
}

func TestAStackQuestionsRefusals(t *testing.T) {
	t.Run("the stack changed: 409 before any stream", func(t *testing.T) {
		w, alice, identity := stackQuestions(t)
		w.gh.SetStack("example", "alpha", ghclient.StackResource{Number: 6, Open: true, Base: ghclient.Ref{Ref: "main"},
			PullRequests: []ghclient.StackPull{
				{Number: 31, State: "open", Head: ghclient.Ref{Ref: "make", SHA: rsHead1}, Base: ghclient.Ref{Ref: "main"}},
				{Number: 32, State: "open", Head: ghclient.Ref{Ref: "price", SHA: "b300000000000000000000000000000000000000"}, Base: ghclient.Ref{Ref: "make"}},
			}})
		w.expireStackCopies()
		rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(identity, 31), alice, false)
		if rec.Code != http.StatusConflict || errorCode(t, rec) != apitypes.CodeStackChanged {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("the layer's head moved on GitHub since the snapshot: 409", func(t *testing.T) {
		w, alice, identity := stackQuestions(t)
		w.gh.AddPull("example", "alpha", testgithub.Pull{Number: 31, Title: "layer", Author: "alice",
			HeadSHA: "b1f0000000000000000000000000000000000000", BaseSHA: rsTrunk, BaseRef: "main", MergeBase: rsTrunk})
		rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(identity, 31), alice, false)
		if rec.Code != http.StatusConflict {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("a commit that is not the layer's head: 400", func(t *testing.T) {
		w, alice, identity := stackQuestions(t)
		rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(identity, 32), alice, false)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("GitHub's rate limit: 503", func(t *testing.T) {
		w, alice, identity := stackQuestions(t)
		w.expireStackCopies()
		w.gh.SetRateLimited(45 * time.Second)
		rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(identity, 31), alice, false)
		if rec.Code != http.StatusServiceUnavailable || errorCode(t, rec) != apitypes.CodeGitHubRateLimited {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("stack support off: not found", func(t *testing.T) {
		w, alice, identity := stackQuestions(t)
		w.server.Stacks = nil
		w.http = nil
		rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(identity, 31), alice, false)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%d %s", rec.Code, rec.Body.String())
		}
	})
}

// A closed layer's question is today's question: no stack tools.
func TestAClosedLayersQuestionIsTodays(t *testing.T) {
	w, alice, _ := stackQuestions(t)
	w.gh.SetStack("example", "alpha", ghclient.StackResource{Number: 6, Open: true, Base: ghclient.Ref{Ref: "main"},
		PullRequests: []ghclient.StackPull{
			{Number: 31, State: "closed", Head: ghclient.Ref{Ref: "make", SHA: rsHead1}, Base: ghclient.Ref{Ref: "main"}},
			{Number: 32, State: "open", Head: ghclient.Ref{Ref: "price", SHA: rsHead2}, Base: ghclient.Ref{Ref: "make"}},
		}})
	w.expireStackCopies()
	view := decodeBody[apitypes.StackView](t, w.get("/api/v1/repos/example/alpha/stacks/6", alice, nil))
	scripted := w.script(gateway.Says("ok", 100))
	rec := w.do(http.MethodPost, questions(rsHead1), stackAsk(view.Identity, 31), alice, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if got := toolNames(scripted.Requests()[0]); strings.Contains(got, "stack_outline") {
		t.Errorf("a closed layer's question was offered the stack tools: %s", got)
	}
}
