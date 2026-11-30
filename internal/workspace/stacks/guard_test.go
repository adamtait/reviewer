// SPDX-License-Identifier: MIT

package stacks

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
)

// clock is a time the test moves by hand.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func TestCheckMatchesAndUsesTheCachedSnapshot(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(50)
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	before := len(gh.Calls())
	got, err := s.Check(context.Background(), client, repo, 5, snap.Identity)
	if err != nil || got.Identity != snap.Identity {
		t.Fatalf("check: %+v, %v", got, err)
	}
	// Within 15 seconds of the load's own read: no call at all.
	if n := len(gh.Calls()) - before; n != 0 {
		t.Errorf("%d calls for a check within the copy's time: %v", n, gh.Calls()[before:])
	}
}

func TestTheStackCopyIsReusedThenReadAgainThenSwept(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(50)
	c := &clock{now: time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)}
	s.now = c.Now
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	c.Add(14 * time.Second)
	if _, err := s.Check(context.Background(), client, repo, 5, snap.Identity); err != nil {
		t.Fatal(err)
	}
	if n := count(gh, "/stacks/5"); n != 1 {
		t.Errorf("at 14s: %d stack reads, want 1", n)
	}
	c.Add(2 * time.Second)
	if _, err := s.Check(context.Background(), client, repo, 5, snap.Identity); err != nil {
		t.Fatal(err)
	}
	if n := count(gh, "/stacks/5"); n != 2 {
		t.Errorf("at 16s: %d stack reads, want 2", n)
	}
	// A copy past its time goes when another is kept.
	c.Add(20 * time.Second)
	s.remember(ghclient.Repo{Owner: "acme", Name: "other"}, 1, ghclient.StackResource{})
	s.mu.Lock()
	_, kept := s.copies[keyOf(repo, 5)]
	n := len(s.copies)
	s.mu.Unlock()
	if kept || n != 1 {
		t.Errorf("after 36s: stack 5's copy kept %v, %d copies", kept, n)
	}
}

func TestCheckReturnsTheCurrentLayersOnAMismatch(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(50)
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	// The top layer is pushed. The copy from the load is still fresh, so the
	// guard would not see it for 15 seconds; move past that.
	gh.SetStack("acme", "app", ghclient.StackResource{Number: 5, Open: true, Base: ghclient.Ref{Ref: "main"},
		PullRequests: []ghclient.StackPull{
			{Number: 1, State: "open", Head: ghclient.Ref{Ref: "l1", SHA: head1}, Base: ghclient.Ref{Ref: "main"}},
			{Number: 2, State: "open", Head: ghclient.Ref{Ref: "l2", SHA: "1300000000000000000000000000000000000000"}, Base: ghclient.Ref{Ref: "l1"}},
		}})
	s.now = func() time.Time { return time.Now().Add(time.Minute) }
	_, err = s.Check(context.Background(), client, repo, 5, snap.Identity)
	var changed *Changed
	if !errors.As(err, &changed) {
		t.Fatalf("want *Changed, got %v", err)
	}
	if changed.Number != 5 || len(changed.Layers) != 2 || changed.Layers[1].Head != "1300000000000000000000000000000000000000" {
		t.Errorf("changed = %+v", changed)
	}
}

func TestCallsHoldsAtMostEightAtOnce(t *testing.T) {
	calls := NewCalls()
	var running, most atomic.Int32
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = calls.Do(context.Background(), func() error {
				n := running.Add(1)
				for {
					m := most.Load()
					if n <= m || most.CompareAndSwap(m, n) {
						break
					}
				}
				time.Sleep(2 * time.Millisecond)
				running.Add(-1)
				return nil
			})
		}()
	}
	wg.Wait()
	if m := most.Load(); m > MaxCalls || m < 2 {
		t.Errorf("at most %d at once, want 2..%d", m, MaxCalls)
	}
}

func TestCallsGivesUpWhenTheRequestEnds(t *testing.T) {
	calls := NewCalls()
	block := make(chan struct{})
	for range MaxCalls {
		go func() { _ = calls.Do(context.Background(), func() error { <-block; return nil }) }()
	}
	time.Sleep(20 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran := false
	if err := calls.Do(ctx, func() error { ran = true; return nil }); !errors.Is(err, context.Canceled) || ran {
		t.Errorf("err %v, ran %v", err, ran)
	}
	close(block)
}
