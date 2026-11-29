// SPDX-License-Identifier: MIT

package api

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/api/apitypes"
	"github.com/adamtait/reviewer/internal/workspace/obs"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/stacks"
)

// HeaderStack carries a reader's snapshot on the guarded stack routes:
// "<stack number>:<identity>".
const HeaderStack = "X-Workspace-Stack"

// stackNumber reads the {n} in a stack route's path, answering 400 itself when
// it is not a number.
func stackNumber(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.PathValue("n")
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 || strconv.Itoa(n) != raw {
		WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest, "a stack is named by its number")
		return 0, false
	}
	return n, true
}

// viewStack builds a current snapshot of a stack. It is not guarded: it is how
// a reader gets one.
func (s *Server) viewStack(w http.ResponseWriter, r *http.Request) {
	if s.Stacks == nil {
		notFound(w, r)
		return
	}
	n, ok := stackNumber(w, r)
	if !ok {
		return
	}
	repo, client, ok := s.asUser(w, r)
	if !ok {
		return
	}
	obs.From(r.Context()).SetStack(n, 0)
	snap, err := s.Stacks.Load(r.Context(), client, repo, n)
	if err != nil {
		s.failStack(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, stackView(snap))
}

// checkStack answers whether the reader's snapshot is still GitHub's stack.
// The guard does the work; reaching here means it is.
func (s *Server) checkStack(w http.ResponseWriter, _ *http.Request, _ guardedRequest) {
	WriteJSON(w, http.StatusOK, apitypes.StackCheck{Current: true})
}

// stackLabels returns the labels of one open layer of the reader's snapshot.
func (s *Server) stackLabels(w http.ResponseWriter, r *http.Request, g guardedRequest) {
	raw := r.URL.Query().Get("layer")
	layer, err := strconv.Atoi(raw)
	if err != nil || strconv.Itoa(layer) != raw {
		WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest, "name the layer: ?layer=<pull request number>")
		return
	}
	obs.From(r.Context()).SetStack(g.snapshot.Number, layer)
	labels, err := s.Stacks.Labels(r.Context(), g.client, g.repo, g.snapshot)
	if err != nil {
		s.failStack(w, r, err)
		return
	}
	ll, ok := labels.ForLayer(layer)
	if !ok {
		WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest, "that is not an open layer of this stack")
		return
	}
	WriteJSON(w, http.StatusOK, layerLabels(ll))
}

// layerLabels is a layer's labels as the API sends them: lines from 0, the
// end excluded, files in path order.
func layerLabels(ll stackmap.LayerLabels) apitypes.LayerLabels {
	out := apitypes.LayerLabels{Default: labelValue(ll.Default), Files: make([]apitypes.FileLabels, 0, len(ll.Files))}
	for _, path := range ll.Paths() {
		fl := ll.Files[path]
		f := apitypes.FileLabels{Path: path, Default: labelValue(fl.Default), Runs: make([]apitypes.LabelRun, 0, len(fl.Runs))}
		for _, run := range fl.Runs {
			f.Runs = append(f.Runs, apitypes.LabelRun{StartLine: run.Start - 1, EndLine: run.End, Label: labelValue(run.Label)})
		}
		out.Files = append(out.Files, f)
	}
	return out
}

func labelValue(l stackmap.Label) apitypes.LabelValue {
	return apitypes.LabelValue{Kind: stacks.KindName(l.Kind), Number: l.Number, Reason: string(l.Reason), Layers: l.Layers}
}

// guardedRequest is what a guarded handler is given: the repository, a client
// acting as the user, and the reader's snapshot, checked against GitHub.
type guardedRequest struct {
	repo     ghclient.Repo
	client   *ghclient.REST
	snapshot stackmap.Snapshot
}

// guarded puts a stack route behind the stack guard (docs/designs/pr-stacks.md,
// "The stack guard"): the request names its snapshot in HeaderStack, and the
// handler runs only if that is still GitHub's stack.
func (s *Server) guarded(h func(http.ResponseWriter, *http.Request, guardedRequest)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.Stacks == nil {
			notFound(w, r)
			return
		}
		n, ok := stackNumber(w, r)
		if !ok {
			return
		}
		number, identity, found := strings.Cut(r.Header.Get(HeaderStack), ":")
		if !found || number != strconv.Itoa(n) || !isIdentity(identity) {
			WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest,
				"this request must carry the header "+HeaderStack+": <stack number>:<identity>, for this stack")
			return
		}
		repo, client, ok := s.asUser(w, r)
		if !ok {
			return
		}
		obs.From(r.Context()).SetStack(n, 0)
		snap, err := s.Stacks.Check(r.Context(), client, repo, n, identity)
		if err != nil {
			s.failStack(w, r, err)
			return
		}
		h(w, r, guardedRequest{repo: repo, client: client, snapshot: snap})
	}
}

// isIdentity reports whether s is a snapshot identity: a hex SHA-256.
func isIdentity(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// failStack answers a stack route's failure: the three refusals of its own,
// and everything else as fail does.
func (s *Server) failStack(w http.ResponseWriter, r *http.Request, err error) {
	fields := obs.From(r.Context())
	var changed *stacks.Changed
	var limited *ghclient.RateLimitError
	switch {
	case errors.As(err, &changed):
		fields.SetOutcome(apitypes.CodeStackChanged)
		body := apitypes.StackChangedError{
			Error: apitypes.ErrorBody{Code: apitypes.CodeStackChanged, Message: "This stack changed on GitHub."},
			Stack: apitypes.StackChanged{Number: changed.Number, Layers: make([]apitypes.StackLayerState, 0, len(changed.Layers))},
		}
		for _, l := range changed.Layers {
			body.Stack.Layers = append(body.Stack.Layers, apitypes.StackLayerState{
				Number: l.Number, State: l.State, BaseRef: l.BaseRef, HeadSHA: l.Head})
		}
		WriteJSON(w, http.StatusConflict, body)
	case errors.Is(err, stacks.ErrTooLong):
		fields.SetOutcome(apitypes.CodeStackTooLong)
		WriteError(w, http.StatusUnprocessableEntity, apitypes.CodeStackTooLong,
			"This stack has more layers than the workspace shows.")
	case errors.As(err, &limited):
		fields.SetOutcome(apitypes.CodeGitHubRateLimited)
		WriteJSON(w, http.StatusServiceUnavailable, apitypes.RateLimitedError{
			Error: apitypes.ErrorBody{Code: apitypes.CodeGitHubRateLimited,
				Message: "GitHub's rate limit for your token is reached; try again later."},
			RetryAfterSeconds: int(math.Ceil(limited.RetryAfter.Seconds())),
		})
	default:
		s.fail(w, r, err)
	}
}

// stackView is a snapshot as the API sends it.
func stackView(snap stackmap.Snapshot) apitypes.StackView {
	out := apitypes.StackView{Number: snap.Number, Trunk: snap.Trunk, TrunkMergeBase: snap.TrunkMergeBase,
		Tip: snap.Tip, Identity: snap.Identity, Layers: make([]apitypes.StackLayer, 0, len(snap.Layers))}
	for _, l := range snap.Layers {
		layer := apitypes.StackLayer{Number: l.Number, Title: l.Title, State: l.State, Draft: l.Draft,
			Merged: l.Merged, LeftBehind: l.LeftBehind, NeedsRebase: l.NeedsRebase, UpToDate: l.UpToDate,
			Readable: l.Readable, HeadSHA: l.Head, ChangedFiles: l.ChangedFiles}
		if l.State == "open" && l.Readable {
			layer.LayerBaseSHA = l.LayerBase
		}
		out.Layers = append(out.Layers, layer)
	}
	return out
}

// stackRef says where a pull request sits in its stack, or why it gets no
// stack view, for pull_view.
func (s *Server) stackRef(stack *ghclient.Stack) (*apitypes.StackRef, *apitypes.StackUnavailable) {
	switch {
	case stack == nil:
		return nil, nil
	case s.Stacks == nil && s.StacksOff != "":
		return nil, &apitypes.StackUnavailable{Reason: s.StacksOff}
	case s.Stacks == nil:
		return nil, nil
	case stack.Size > s.Stacks.MaxLayers():
		return nil, &apitypes.StackUnavailable{Reason: "This stack has more layers than the workspace shows."}
	}
	return &apitypes.StackRef{Number: stack.Number, Position: stack.Position, Size: stack.Size, Trunk: stack.Base.Ref}, nil
}
