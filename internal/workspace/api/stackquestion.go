// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"net/http"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/api/apitypes"
	"github.com/adamtait/reviewer/internal/workspace/assistant"
	"github.com/adamtait/reviewer/internal/workspace/navigation"
	"github.com/adamtait/reviewer/internal/workspace/obs"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/stacks"
)

// stackQuestion is a question's stack, checked against GitHub.
type stackQuestion struct {
	snapshot stackmap.Snapshot
	layer    stackmap.Layer
}

// stackQuestion checks a question that names a stack (docs/designs/pr-stacks.md,
// "The assistant"): the snapshot through the guard, and the question's commit
// against its layer's head in it. A merged or closed layer's question is
// today's question, without the stack tools: nil and ok.
func (s *Server) stackQuestion(w http.ResponseWriter, r *http.Request, body apitypes.Ask) (*stackQuestion, bool) {
	if s.Stacks == nil {
		notFound(w, r)
		return nil, false
	}
	if body.Stack.Number <= 0 || !isIdentity(body.Stack.Identity) || body.PullNumber <= 0 {
		WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest,
			"a question about a stack names the stack's number and snapshot identity, and its pull request")
		return nil, false
	}
	repo, client, ok := s.asUser(w, r)
	if !ok {
		return nil, false
	}
	obs.From(r.Context()).SetStack(body.Stack.Number, body.PullNumber)
	snap, err := s.Stacks.Check(r.Context(), client, repo, body.Stack.Number, body.Stack.Identity)
	if err != nil {
		s.failStack(w, r, err)
		return nil, false
	}
	for _, l := range snap.Layers {
		if l.Number != body.PullNumber {
			continue
		}
		if l.State != "open" || !l.Readable {
			return nil, true
		}
		if r.PathValue("sha") != l.Head {
			WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest,
				"the question's commit is not the head of its layer in this stack's snapshot")
			return nil, false
		}
		return &stackQuestion{snapshot: snap, layer: l}, true
	}
	WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest, "the pull request is not a layer of this stack")
	return nil, false
}

// stackSubject builds what the assistant knows of the layer and its stack: the
// layer's title and files from the snapshot, its description from GitHub only
// if GitHub's head is still the snapshot's, the labels, and the tip, read on
// the first tool that asks for it.
func (s *Server) stackSubject(w http.ResponseWriter, r *http.Request, q *stackQuestion, repo ghclient.Repo,
	client *ghclient.REST) (*assistant.Pull, *assistant.StackSubject, bool) {
	ctx := r.Context()
	snap, layer := q.snapshot, q.layer
	pr, err := client.GetPullRequest(ctx, repo, layer.Number)
	if err != nil {
		s.failStack(w, r, err)
		return nil, nil, false
	}
	if pr.Head.SHA != layer.Head {
		changed := &stacks.Changed{Number: snap.Number}
		for _, l := range snap.Layers {
			sl := stackmap.StackLayer{Number: l.Number, Title: l.Title, State: l.State, Head: l.Head}
			if l.Number == layer.Number {
				sl.Head = pr.Head.SHA
			}
			changed.Layers = append(changed.Layers, sl)
		}
		s.failStack(w, r, changed)
		return nil, nil, false
	}
	files, err := s.Stacks.LayerFiles(ctx, client, repo, snap, layer.Number)
	if err != nil {
		s.failStack(w, r, err)
		return nil, nil, false
	}
	pull := &assistant.Pull{Number: layer.Number, Title: layer.Title, Description: pr.Body, Files: changedFiles(files)}

	labels, err := s.Stacks.Labels(ctx, client, repo, snap)
	if err != nil {
		s.failStack(w, r, err)
		return nil, nil, false
	}
	var tipFiles []assistant.ChangedFile
	for i := len(snap.Layers) - 1; i >= 0; i-- {
		if top := snap.Layers[i]; top.Head == snap.Tip {
			if patches, err := s.Stacks.LayerFiles(ctx, client, repo, snap, top.Number); err == nil {
				tipFiles = changedFiles(patches)
			}
			break
		}
	}
	fields := obs.From(ctx)
	stack := assistant.NewStackSubject(snap, labels, tipFiles, func(ctx context.Context) (*source.Commit, *navigation.Index, error) {
		commit, err := s.Source.Commit(ctx, client, repo.Owner, repo.Name, snap.Tip)
		if err != nil {
			return nil, nil, err
		}
		fields.AddLoads(1, 0)
		index, _, err := s.Navigation.Lookup(ctx, client, repo.Owner, repo.Name, snap.Tip)
		if err == nil && index != nil {
			fields.AddLoads(0, 1)
		}
		return commit, index, nil
	})
	return pull, stack, true
}

func changedFiles(patches []stackmap.FilePatch) []assistant.ChangedFile {
	out := make([]assistant.ChangedFile, 0, len(patches))
	for _, f := range patches {
		out = append(out, assistant.ChangedFile{Path: f.Path, PreviousPath: f.PreviousPath, Status: f.Status})
	}
	return out
}
