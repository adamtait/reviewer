// SPDX-License-Identifier: MIT

package stacks

import (
	"context"
	"log/slog"
	"sync"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// labelsFlight is one composition other readers of the same snapshot wait on.
type labelsFlight struct {
	done   chan struct{}
	labels *stackmap.Labels
	err    error
}

// labelsFlights is the compositions in flight, by snapshot.
type labelsFlights struct {
	mu      sync.Mutex
	running map[source.Key]*labelsFlight
}

// Labels returns the layer labels of a snapshot (docs/designs/pr-stacks.md,
// "Layer labels"): from the cache, from a composition already running for the
// same snapshot, or composed now. Composing gathers the snapshot's compares,
// fetching any the cache has dropped, and runs stackmap.Compose. It holds none
// of the cache's archive load slots: those are for archives, and a
// composition waiting on GitHub must not hold one up.
func (s *Service) Labels(ctx context.Context, gh GitHub, repo ghclient.Repo, snap stackmap.Snapshot) (*stackmap.Labels, error) {
	key := source.NewKey(repo.Owner, repo.Name, snap.Identity, "labels")
	if v, ok := s.cache.Peek(key); ok {
		return v.(labelsEntry).labels, nil
	}
	s.labels.mu.Lock()
	if s.labels.running == nil {
		s.labels.running = map[source.Key]*labelsFlight{}
	}
	if f, running := s.labels.running[key]; running {
		s.labels.mu.Unlock()
		select {
		case <-f.done:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		if f.err == nil {
			return f.labels, nil
		}
		// The other reader's composition failed, perhaps for its token alone.
		return s.compose(ctx, gh, repo, snap, key)
	}
	f := &labelsFlight{done: make(chan struct{})}
	s.labels.running[key] = f
	s.labels.mu.Unlock()

	f.labels, f.err = s.compose(ctx, gh, repo, snap, key)
	s.labels.mu.Lock()
	delete(s.labels.running, key)
	s.labels.mu.Unlock()
	close(f.done)
	return f.labels, f.err
}

func (s *Service) compose(ctx context.Context, gh GitHub, repo ghclient.Repo, snap stackmap.Snapshot, key source.Key) (*stackmap.Labels, error) {
	start := s.now()
	results := make(map[stackmap.Compare]stackmap.CompareResult, len(snap.Compares))
	fetched := 0
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		firstErr error
	)
	seen := map[stackmap.Compare]bool{}
	var unique []stackmap.Compare
	for _, pc := range snap.Compares {
		if !seen[pc.Compare] {
			seen[pc.Compare] = true
			unique = append(unique, pc.Compare)
		}
	}
	for _, c := range unique {
		wg.Add(1)
		go func(c stackmap.Compare) {
			defer wg.Done()
			r, fresh, err := s.compare(ctx, gh, repo, c)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			results[c] = r
			if fresh {
				fetched++
			}
		}(c)
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}

	labels := stackmap.Compose(snap, results)
	s.cache.Add(key, labelsEntry{labels})
	if s.log != nil {
		s.log.Event(ctx, slog.LevelInfo, "labels_composed",
			slog.String("owner", repo.Owner), slog.String("repo", repo.Name), slog.Int("stack", snap.Number),
			slog.Int("layers", len(snap.Layers)), slog.Int("fetched", fetched), slog.Int64("bytes", labels.Size()),
			slog.Int64("took_ms", s.now().Sub(start).Milliseconds()))
	}
	return labels, nil
}

// labelsEntry is a snapshot's labels in the cache.
type labelsEntry struct{ labels *stackmap.Labels }

func (e labelsEntry) Size() int64 { return 256 + e.labels.Size() }

// LayerFiles returns an open layer's own change, from the snapshot's compare
// for it: from the cache, or fetched again if the cache dropped it. A layer
// whose compare GitHub did not answer has none.
func (s *Service) LayerFiles(ctx context.Context, gh GitHub, repo ghclient.Repo, snap stackmap.Snapshot, number int) ([]stackmap.FilePatch, error) {
	for _, pc := range snap.Compares {
		if pc.Role != stackmap.RoleOwn || pc.Layer != number {
			continue
		}
		r, _, err := s.compare(ctx, gh, repo, pc.Compare)
		if err != nil {
			return nil, err
		}
		return r.Files, nil
	}
	return nil, nil
}
