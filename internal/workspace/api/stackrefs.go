// SPDX-License-Identifier: MIT

package api

import (
	"net/http"
	"sort"
	"strconv"

	"github.com/adamtait/reviewer/internal/workspace/api/apitypes"
	"github.com/adamtait/reviewer/internal/workspace/navigation"
	"github.com/adamtait/reviewer/internal/workspace/obs"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// stackReferences is find-references on a layer's page (docs/designs/pr-stacks.md,
// "References across the stack"): today's answer at the layer's head, and the
// uses layers above it add or change, looked up at the stack's tip by symbol
// and grouped by the layer each line comes from.
func (s *Server) stackReferences(w http.ResponseWriter, r *http.Request, g guardedRequest) {
	raw := r.URL.Query().Get("layer")
	number, err := strconv.Atoi(raw)
	if err != nil || strconv.Itoa(number) != raw {
		WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest, "name the layer: ?layer=<pull request number>")
		return
	}
	path, line, character, ok := position(w, r)
	if !ok {
		return
	}
	snap := g.snapshot
	position := map[int]int{}
	var layer *stackmap.Layer
	for i := range snap.Layers {
		position[snap.Layers[i].Number] = i
		if snap.Layers[i].Number == number {
			layer = &snap.Layers[i]
		}
	}
	if layer == nil || layer.State != "open" || !layer.Readable {
		WriteError(w, http.StatusBadRequest, apitypes.CodeBadRequest, "that is not an open, readable layer of this stack")
		return
	}
	fields := obs.From(r.Context())
	fields.SetStack(snap.Number, number)
	fields.SetSHA(layer.Head)
	ctx := r.Context()

	commit, index, ok := s.commitAndIndex(w, r, g, layer.Head)
	if !ok {
		return
	}
	found := navigation.FindReferences(index, commit, path, line, character)
	out := apitypes.StackReferences{
		AtLayer: apitypes.References{
			Label: found.Label, References: locations(found.References), Truncated: found.Truncated,
			Matches: matches(found.Matches), MatchesTruncated: found.MatchesTruncated,
		},
		Above: []apitypes.LayerGroup{},
	}
	for _, l := range snap.Layers[position[number]+1:] {
		if l.State == "open" && !l.UpToDate {
			out.OutOfDateAbove = append(out.OutOfDateAbove, l.Number)
		}
	}
	if navigation.OnlyLocalAt(index, path, line, character) {
		out.AboveFrom = apitypes.AboveLocalSymbol
		fields.SetLabel(found.Label)
		WriteJSON(w, http.StatusOK, out)
		return
	}

	tipCommit, tipIndex, ok := s.commitAndIndex(w, r, g, snap.Tip)
	if !ok {
		return
	}
	labels, err := s.Stacks.Labels(ctx, g.client, g.repo, snap)
	if err != nil {
		s.failStack(w, r, err)
		return
	}
	atTip := labels.AtTip()
	// above says which layer above this one a line at the tip comes from: its
	// number, 0 for unknown, or false for a line this layer's head has too.
	above := func(p string, line0 int) (int, *apitypes.LabelValue, bool) {
		fl, has := atTip.Files[p]
		if !has {
			return 0, nil, false // unchanged by any layer: at this layer's head too
		}
		l := fl.At(line0 + 1)
		value := labelValue(l)
		switch l.Kind {
		case stackmap.KindLayer:
			if at, known := position[l.Number]; known && at > position[number] {
				return l.Number, &value, true
			}
		case stackmap.KindUnknown:
			return 0, &value, true
		}
		return 0, nil, false
	}
	textAbove := func() {
		asked := navigation.WordAt(commit, path, line, character)
		if asked == "" {
			return
		}
		found, truncated := tipCommit.Search(source.Query{Text: asked, CaseSensitive: true, WholeWord: true})
		out.AboveTruncated = truncated
		out.AboveMatches = []apitypes.Match{}
		for _, m := range found {
			if _, _, keep := above(m.Path, m.Line); keep {
				out.AboveMatches = append(out.AboveMatches, apitypes.Match{Path: m.Path, Line: m.Line, Text: m.Text})
			}
		}
	}

	if tipIndex == nil {
		out.AboveFrom = apitypes.AboveNoIndexYet
		textAbove()
		WriteJSON(w, http.StatusOK, out)
		return
	}
	uses := navigation.UsesOf(commit, path, line, character, tipIndex, tipCommit,
		navigation.GlobalSymbolsAt(index, path, line, character))
	groups := map[int][]apitypes.Location{}
	for _, at := range uses.Locations {
		n, value, keep := above(at.Path, at.Line)
		if !keep {
			continue
		}
		groups[n] = append(groups[n], apitypes.Location{
			Path: at.Path, Line: at.Line, Character: at.Character, EndLine: at.EndLine, EndCharacter: at.EndCharacter,
			SHA: snap.Tip, Layer: value,
		})
	}
	if len(groups) == 0 {
		out.AboveFrom = apitypes.AboveTextSearch
		textAbove()
		WriteJSON(w, http.StatusOK, out)
		return
	}
	out.AboveFrom = apitypes.AboveIndex
	if uses.WithoutVersion {
		out.AboveFrom = apitypes.AboveIndexWithoutVersion
	}
	out.AboveTruncated = uses.Truncated
	numbers := make([]int, 0, len(groups))
	for n := range groups {
		numbers = append(numbers, n)
	}
	// Bottom to top, unknown last.
	sort.Slice(numbers, func(i, j int) bool {
		a, b := numbers[i], numbers[j]
		if a == 0 || b == 0 {
			return b == 0 && a != 0
		}
		return position[a] < position[b]
	})
	for _, n := range numbers {
		out.Above = append(out.Above, apitypes.LayerGroup{Number: n, References: groups[n]})
	}
	WriteJSON(w, http.StatusOK, out)
}

// commitAndIndex reads a commit's files and, if it has one, its index, as the
// user, counting both on the request line. It answers the request itself when
// the files cannot be read.
func (s *Server) commitAndIndex(w http.ResponseWriter, r *http.Request, g guardedRequest, sha string) (*source.Commit, *navigation.Index, bool) {
	commit, err := s.Source.Commit(r.Context(), g.client, g.repo.Owner, g.repo.Name, sha)
	if err != nil {
		s.fail(w, r, err)
		return nil, nil, false
	}
	fields := obs.From(r.Context())
	fields.AddLoads(1, 0)
	index, _, err := s.Navigation.Lookup(r.Context(), g.client, g.repo.Owner, g.repo.Name, sha)
	if err != nil {
		s.fail(w, r, err)
		return nil, nil, false
	}
	if index != nil {
		fields.AddLoads(0, 1)
	}
	return commit, index, true
}
