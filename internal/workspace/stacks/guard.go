// SPDX-License-Identifier: MIT

package stacks

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// copyFor is how long a stack read from GitHub answers the guard for. Every
// reader of a stack checks it every minute, and each stack-wide request checks
// it too; one read per 15 seconds per stack serves them all.
const copyFor = 15 * time.Second

// Changed is the guard's answer when GitHub's stack no longer matches the
// reader's snapshot: the layers as GitHub has them now.
type Changed struct {
	Number int
	Layers []stackmap.StackLayer
}

func (c *Changed) Error() string { return fmt.Sprintf("stack %d changed on GitHub", c.Number) }

type copyKey struct {
	owner, repo string
	number      int
}

type stackCopy struct {
	stack ghclient.StackResource
	at    time.Time
}

// Check is the stack guard. It compares identity, the reader's snapshot's,
// with GitHub's current stack, read at most once per 15 seconds per stack, and
// returns the snapshot when they match: from the cache, or rebuilt from the
// compares already held. A mismatch is a *Changed; a stack that has grown past
// maxLayers is ErrTooLong.
//
// The copy is per repository and is only reached by requests that passed that
// repository's access check, so it is never served to someone GitHub would not
// show the stack to.
func (s *Service) Check(ctx context.Context, gh GitHub, repo ghclient.Repo, number int, identity string) (stackmap.Snapshot, error) {
	stack, ok := s.recent(repo, number)
	if !ok {
		var err error
		if stack, err = s.getStack(ctx, gh, repo, number); err != nil {
			return stackmap.Snapshot{}, err
		}
		s.remember(repo, number, stack)
	}
	if len(stack.PullRequests) > s.maxLayers {
		return stackmap.Snapshot{}, ErrTooLong
	}
	input := StackInput(stack, "")
	if stackmap.Identity(input) != identity {
		changed := &Changed{Number: number, Layers: input.Layers}
		if s.log != nil {
			s.log.Event(ctx, slog.LevelInfo, "stack_changed",
				slog.String("owner", repo.Owner), slog.String("repo", repo.Name), slog.Int("stack", number),
				slog.Int("layers", len(input.Layers)))
		}
		return stackmap.Snapshot{}, changed
	}
	if v, ok := s.cache.Peek(snapshotKey(repo, identity)); ok {
		return v.(snapshotEntry).snap, nil
	}
	return s.load(ctx, gh, repo, stack)
}

func keyOf(repo ghclient.Repo, number int) copyKey {
	return copyKey{strings.ToLower(repo.Owner), strings.ToLower(repo.Name), number}
}

func (s *Service) recent(repo ghclient.Repo, number int) (ghclient.StackResource, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.copies[keyOf(repo, number)]
	if !ok || s.now().Sub(c.at) >= copyFor {
		return ghclient.StackResource{}, false
	}
	return c.stack, true
}

// remember keeps a stack just read, and sweeps out copies past their time.
func (s *Service) remember(repo ghclient.Repo, number int, stack ghclient.StackResource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for k, c := range s.copies {
		if now.Sub(c.at) >= copyFor {
			delete(s.copies, k)
		}
	}
	s.copies[keyOf(repo, number)] = stackCopy{stack: stack, at: now}
}
