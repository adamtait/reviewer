// SPDX-License-Identifier: MIT

package stacks

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/obs"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// GitHub is the calls the stack service makes, as the signed-in user.
type GitHub interface {
	GetStack(ctx context.Context, repo ghclient.Repo, number int) (ghclient.StackResource, error)
	GetBranchTip(ctx context.Context, repo ghclient.Repo, branch string) (string, error)
	CompareFiles(ctx context.Context, repo ghclient.Repo, base, head string, maxBytes int64) (ghclient.CompareResult, error)
}

// ErrTooLong is a stack with more layers than the configuration's maxLayers.
var ErrTooLong = errors.New("stack has more layers than maxLayers")

// Service builds stack snapshots and checks them against GitHub
// (docs/designs/pr-stacks.md, "The snapshot" and "The stack guard"). What it
// keeps is in the shared cache, under keys that name the repository, so an
// entry is only found by a request that passed that repository's access check.
type Service struct {
	cache        *source.Cache
	calls        *Calls
	maxLayers    int
	compareBytes int64
	log          *obs.Logger
	now          func() time.Time

	mu      sync.Mutex
	flights map[source.Key]*compareFlight
	copies  map[copyKey]stackCopy
	labels  labelsFlights
}

// NewService returns a Service. compareBytes bounds one compare's response;
// the design sets it at an eighth of limits.archiveBytes. log may be nil.
func NewService(cache *source.Cache, calls *Calls, maxLayers int, compareBytes int64, log *obs.Logger) *Service {
	return &Service{
		cache: cache, calls: calls, maxLayers: maxLayers, compareBytes: compareBytes, log: log, now: time.Now,
		flights: map[source.Key]*compareFlight{}, copies: map[copyKey]stackCopy{},
	}
}

// MaxLayers is the longest stack the service shows.
func (s *Service) MaxLayers() int { return s.maxLayers }

// Load reads a stack from GitHub and builds its snapshot.
func (s *Service) Load(ctx context.Context, gh GitHub, repo ghclient.Repo, number int) (stackmap.Snapshot, error) {
	stack, err := s.getStack(ctx, gh, repo, number)
	if err != nil {
		return stackmap.Snapshot{}, err
	}
	s.remember(repo, number, stack)
	return s.load(ctx, gh, repo, stack)
}

// load builds the snapshot of a stack already read: the trunk's tip, then the
// compares the planner asks for, each from the cache or fetched once.
func (s *Service) load(ctx context.Context, gh GitHub, repo ghclient.Repo, stack ghclient.StackResource) (stackmap.Snapshot, error) {
	if len(stack.PullRequests) > s.maxLayers {
		return stackmap.Snapshot{}, ErrTooLong
	}
	start := s.now()
	var tip string
	err := s.calls.Do(ctx, func() (err error) {
		tip, err = gh.GetBranchTip(ctx, repo, stack.Base.Ref)
		return err
	})
	if err != nil {
		return stackmap.Snapshot{}, err
	}

	p := stackmap.NewPlanner(StackInput(stack, tip))
	fetched := 0
	for need := p.Next(); len(need) > 0; need = p.Next() {
		results := make([]stackmap.CompareResult, len(need))
		errs := make([]error, len(need))
		gotFresh := make([]bool, len(need))
		var wg sync.WaitGroup
		for i, c := range need {
			wg.Add(1)
			go func() {
				defer wg.Done()
				results[i], gotFresh[i], errs[i] = s.compare(ctx, gh, repo, c)
			}()
		}
		wg.Wait()
		for i, c := range need {
			if errs[i] != nil {
				return stackmap.Snapshot{}, errs[i]
			}
			if gotFresh[i] {
				fetched++
			}
			p.Give(c, results[i])
		}
	}
	snap, err := p.Snapshot()
	if err != nil {
		return stackmap.Snapshot{}, err
	}

	cached := readable(snap)
	if cached {
		s.cache.Add(snapshotKey(repo, snap.Identity), snapshotEntry{snap})
	}
	if s.log != nil {
		s.log.Event(ctx, slog.LevelInfo, "stack_loaded",
			slog.String("owner", repo.Owner), slog.String("repo", repo.Name), slog.Int("stack", snap.Number),
			slog.Int("layers", len(snap.Layers)), slog.Int("compares", len(snap.Compares)),
			slog.Int("fetched", fetched), slog.Bool("cached", cached),
			slog.Int64("took_ms", s.now().Sub(start).Milliseconds()))
	}
	return snap, nil
}

// readable reports whether GitHub answered for every open layer. A snapshot
// with an unreadable layer is not kept, so the next request tries again.
func readable(snap stackmap.Snapshot) bool {
	for _, l := range snap.Layers {
		if l.State == "open" && !l.Readable {
			return false
		}
	}
	return true
}

func (s *Service) getStack(ctx context.Context, gh GitHub, repo ghclient.Repo, number int) (stack ghclient.StackResource, err error) {
	err = s.calls.Do(ctx, func() (err error) {
		stack, err = gh.GetStack(ctx, repo, number)
		return err
	})
	return stack, err
}

// compareFlight is one fetch of a compare that other loads may wait on.
type compareFlight struct {
	done   chan struct{}
	result stackmap.CompareResult
	ok     bool // result is worth sharing: an answer, or too large
}

// compare returns a compare's result: from the cache, from a fetch already
// running, or fetched now. fresh says this call fetched it from GitHub. The
// error is only for what should end the whole request: a rate limit, a token
// GitHub stopped accepting, or the request itself ending. Any other failure is
// a result with Failed set, after one retry, and is not kept.
func (s *Service) compare(ctx context.Context, gh GitHub, repo ghclient.Repo, c stackmap.Compare) (stackmap.CompareResult, bool, error) {
	key := compareKey(repo, c)
	if v, ok := s.cache.Peek(key); ok {
		return v.(compareEntry).result, false, nil
	}
	s.mu.Lock()
	if f, running := s.flights[key]; running {
		s.mu.Unlock()
		select {
		case <-f.done:
		case <-ctx.Done():
			return stackmap.CompareResult{}, false, ctx.Err()
		}
		if f.ok {
			return f.result, false, nil
		}
		// The other fetch failed, perhaps for its user alone: try with ours.
		r, err := s.fetch(ctx, gh, repo, c, key)
		return r, err == nil, err
	}
	f := &compareFlight{done: make(chan struct{})}
	s.flights[key] = f
	s.mu.Unlock()

	r, err := s.fetch(ctx, gh, repo, c, key)
	f.result, f.ok = r, err == nil && !r.Failed
	s.mu.Lock()
	delete(s.flights, key)
	s.mu.Unlock()
	close(f.done)
	return r, err == nil, err
}

// fetch asks GitHub for a compare, once more if the first try fails, and keeps
// an answer or a "too large" in the cache. Too large is not retried: the same
// response would be too large again.
func (s *Service) fetch(ctx context.Context, gh GitHub, repo ghclient.Repo, c stackmap.Compare, key source.Key) (stackmap.CompareResult, error) {
	for attempt := 0; attempt < 2; attempt++ {
		var r ghclient.CompareResult
		err := s.calls.Do(ctx, func() (err error) {
			r, err = gh.CompareFiles(ctx, repo, c.Base, c.Head, s.compareBytes)
			return err
		})
		if fatal(ctx, err) {
			return stackmap.CompareResult{}, err
		}
		in := CompareInput(r, err)
		if !in.Failed {
			s.cache.Add(key, compareEntry{in})
			return in, nil
		}
	}
	return stackmap.CompareResult{Failed: true}, nil
}

// fatal is an error that ends the request rather than one layer.
func fatal(ctx context.Context, err error) bool {
	return err != nil && (ctx.Err() != nil || errors.Is(err, ghclient.ErrRateLimited) || errors.Is(err, ghclient.ErrUnauthorized))
}

func compareKey(repo ghclient.Repo, c stackmap.Compare) source.Key {
	return source.NewKey(repo.Owner, repo.Name, c.Base+"..."+c.Head, "compare")
}

func snapshotKey(repo ghclient.Repo, identity string) source.Key {
	return source.NewKey(repo.Owner, repo.Name, identity, "snapshot")
}

// compareEntry is a compare's result in the cache, charged at its patches plus
// a little per file.
type compareEntry struct{ result stackmap.CompareResult }

func (e compareEntry) Size() int64 {
	n := int64(256)
	for _, f := range e.result.Files {
		n += 256 + int64(len(f.Patch))
	}
	return n
}

// snapshotEntry is a snapshot in the cache.
type snapshotEntry struct{ snap stackmap.Snapshot }

func (e snapshotEntry) Size() int64 {
	n := int64(256 + 128*len(e.snap.Compares))
	for _, l := range e.snap.Layers {
		n += 256 + int64(len(l.Title))
		for _, p := range l.MovedBelow {
			n += int64(len(p))
		}
	}
	return n
}
