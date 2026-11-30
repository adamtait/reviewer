// SPDX-License-Identifier: MIT

package stacks

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

const cacheBytes = 64 << 20

var repo = ghclient.Repo{Owner: "acme", Name: "app"}

// Commits of the two-layer stack most tests use: the trunk's tip, and each
// layer's head.
const (
	trunkTip = "1000000000000000000000000000000000000000"
	head1    = "1100000000000000000000000000000000000000"
	head2    = "1200000000000000000000000000000000000000"
)

// twoLayers serves stack 5: #1 on main, #2 on #1's branch, both up to date.
func twoLayers(t *testing.T) (*testgithub.Server, *ghclient.REST) {
	t.Helper()
	gh := testgithub.New(t)
	gh.SetRepo("acme", "app", testgithub.Repo{Private: true, Readers: []string{"ana"}})
	gh.SetStack("acme", "app", ghclient.StackResource{Number: 5, Open: true, Base: ghclient.Ref{Ref: "main"},
		PullRequests: []ghclient.StackPull{
			{Number: 1, Title: "one", State: "open", Head: ghclient.Ref{Ref: "l1", SHA: head1}, Base: ghclient.Ref{Ref: "main"}},
			{Number: 2, Title: "two", State: "open", Head: ghclient.Ref{Ref: "l2", SHA: head2}, Base: ghclient.Ref{Ref: "l1"}},
		}})
	gh.SetBranchTip("acme", "app", "main", trunkTip)
	gh.SetCompare("acme", "app", trunkTip, head1, testgithub.Compare{Status: "ahead", AheadBy: 1, MergeBase: trunkTip,
		Files: []testgithub.File{{Filename: "a.ts", Status: "added", Patch: "@@ -0,0 +1 @@\n+a"}}})
	gh.SetCompare("acme", "app", head1, head2, testgithub.Compare{Status: "ahead", AheadBy: 1, MergeBase: head1,
		Files: []testgithub.File{{Filename: "b.ts", Status: "added", Patch: "@@ -0,0 +1 @@\n+b"}}})
	client, err := gh.Client(gh.AddUser("ana"))
	if err != nil {
		t.Fatal(err)
	}
	return gh, client
}

func newService(maxLayers int) *Service {
	return NewService(source.NewCache(cacheBytes, 10*time.Second), NewCalls(), maxLayers, 1<<20, nil)
}

// count is how many of the stand-in's calls contain each of the substrings.
func count(gh *testgithub.Server, substr string) int {
	n := 0
	for _, c := range gh.Calls() {
		if strings.Contains(c, substr) {
			n++
		}
	}
	return n
}

func TestLoadBuildsTheSnapshot(t *testing.T) {
	gh, client := twoLayers(t)
	snap, err := newService(50).Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Layers) != 2 || !snap.Layers[0].UpToDate || !snap.Layers[1].UpToDate ||
		snap.Layers[1].LayerBase != head1 || snap.Tip != head2 || snap.TrunkMergeBase != trunkTip {
		t.Errorf("snapshot = %+v", snap)
	}
	// The formula: the stack, the trunk, one compare per open layer.
	if n := len(gh.Calls()); n != 4 {
		t.Errorf("%d calls, want 2 + 2: %v", n, gh.Calls())
	}
}

// Every recorded stack, served by the stand-in, loads to the snapshot the
// fixture test plans from the same responses.
func TestLoadEveryRecordedStack(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join("testdata", "*"))
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := ReadFixture(dir)
			if err != nil {
				t.Fatal(err)
			}
			want, _, err := f.Plan()
			if err != nil {
				t.Fatal(err)
			}
			// The directory is <owner>-<repo>-<stack>; the owner has no dash.
			owner, rest, _ := strings.Cut(filepath.Base(dir), "-")
			name := rest[:strings.LastIndex(rest, "-")]
			gh := testgithub.New(t)
			gh.SetRepo(owner, name, testgithub.Repo{Private: true, Readers: []string{"ana"}})
			if err := gh.LoadFixture(owner, name, dir); err != nil {
				t.Fatal(err)
			}
			client, _ := gh.Client(gh.AddUser("ana"))
			got, err := newService(50).Load(context.Background(), client, ghclient.Repo{Owner: owner, Name: name}, f.Stack.Number)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("snapshot differs from the fixture's plan\n got  %+v\n want %+v", got.Layers, want.Layers)
			}
		})
	}
}

func TestATooLongStackIsRefused(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(1)
	if _, err := s.Load(context.Background(), client, repo, 5); !errors.Is(err, ErrTooLong) {
		t.Errorf("Load: want ErrTooLong, got %v", err)
	}
	if n := count(gh, "/compare/"); n != 0 {
		t.Errorf("%d compares for a stack refused", n)
	}
	if _, err := s.Check(context.Background(), client, repo, 5, "any"); !errors.Is(err, ErrTooLong) {
		t.Errorf("Check: want ErrTooLong, got %v", err)
	}
}

// A snapshot dropped from the cache is rebuilt from the compares still held,
// with no compare asked for again.
func TestAnEvictedSnapshotIsRebuiltFromHeldCompares(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(50)
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	// Touch the compares so the snapshot is the oldest entry, then add just
	// enough to push it, and only it, out.
	for _, pc := range snap.Compares {
		if _, ok := s.cache.Peek(compareKey(repo, pc.Compare)); !ok {
			t.Fatalf("compare %v not held", pc.Compare)
		}
	}
	s.cache.Add(source.NewKey("acme", "app", "filler", "test"), filler(cacheBytes-s.cache.Stats().Bytes+1))
	if _, ok := s.cache.Peek(snapshotKey(repo, snap.Identity)); ok {
		t.Fatal("the snapshot is still held")
	}
	before := count(gh, "/compare/")
	got, err := s.Check(context.Background(), client, repo, 5, snap.Identity)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, snap) {
		t.Errorf("rebuilt %+v, want %+v", got, snap)
	}
	if n := count(gh, "/compare/") - before; n != 0 {
		t.Errorf("%d compares asked for again", n)
	}
}

type filler int64

func (f filler) Size() int64 { return int64(f) }

func TestTwoConcurrentLoadsFetchACompareOnce(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(50)
	release := gh.Hold("/repos/acme/app/compare/")
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.Load(context.Background(), client, repo, 5)
		}()
	}
	// Let both loads reach the held compare before it answers.
	deadline := time.Now().Add(5 * time.Second)
	for count(gh, "/stacks/5") < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	release()
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if n := count(gh, "/compare/"+trunkTip); n != 1 {
		t.Errorf("the bottom layer's compare was fetched %d times, want once", n)
	}
}

func TestACompareThatFailsOnceIsAskedAgain(t *testing.T) {
	gh, client := twoLayers(t)
	gh.SetCompare("acme", "app", head1, head2, testgithub.Compare{Status: "ahead", MergeBase: head1, FailTimes: 1})
	snap, err := newService(50).Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !snap.Layers[1].Readable {
		t.Error("the layer is unreadable after one failure")
	}
	if n := count(gh, "/compare/"+head1); n != 2 {
		t.Errorf("%d tries, want 2", n)
	}
}

func TestACompareThatFailsTwiceMakesTheLayerUnreadableAndIsNotKept(t *testing.T) {
	gh, client := twoLayers(t)
	gh.SetCompare("acme", "app", head1, head2, testgithub.Compare{Status: "ahead", MergeBase: head1, FailTimes: 2})
	s := newService(50)
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !snap.Layers[0].Readable || snap.Layers[1].Readable {
		t.Errorf("readable: %v, %v; want true, false", snap.Layers[0].Readable, snap.Layers[1].Readable)
	}
	if _, ok := s.cache.Peek(snapshotKey(repo, snap.Identity)); ok {
		t.Error("a snapshot with an unreadable layer was kept")
	}
	if _, ok := s.cache.Peek(compareKey(repo, stackmap.Compare{Base: head1, Head: head2})); ok {
		t.Error("a failed compare was kept")
	}
	// The next load asks again, and now GitHub answers.
	snap, err = s.Load(context.Background(), client, repo, 5)
	if err != nil || !snap.Layers[1].Readable {
		t.Errorf("second load: readable %v, %v", snap.Layers[1].Readable, err)
	}
}

func TestATooLargeCompareIsNotAskedAgain(t *testing.T) {
	gh, client := twoLayers(t)
	s := NewService(source.NewCache(cacheBytes, 10*time.Second), NewCalls(), 50, 10, nil)
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Layers[0].Readable {
		t.Error("a layer whose compare was too large reads as readable")
	}
	if n := count(gh, "/compare/"+trunkTip); n != 1 {
		t.Errorf("%d tries of a too-large compare, want 1", n)
	}
	if _, err := s.Load(context.Background(), client, repo, 5); err != nil {
		t.Fatal(err)
	}
	if n := count(gh, "/compare/"+trunkTip); n != 1 {
		t.Errorf("asked again on the next load: %d tries", n)
	}
}

func TestARateLimitEndsTheLoad(t *testing.T) {
	gh, client := twoLayers(t)
	gh.SetRateLimited(42 * time.Second)
	_, err := newService(50).Load(context.Background(), client, repo, 5)
	var rl *ghclient.RateLimitError
	if !errors.As(err, &rl) || rl.RetryAfter != 42*time.Second {
		t.Errorf("want a rate limit of 42s, got %v", err)
	}
}

// Compares are kept by repository: another repository with the same commits
// does not find them.
func TestComparesAreKeptPerRepository(t *testing.T) {
	gh, client := twoLayers(t)
	s := newService(50)
	if _, err := s.Load(context.Background(), client, repo, 5); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.cache.Peek(compareKey(ghclient.Repo{Owner: "acme", Name: "other"}, stackmap.Compare{Base: trunkTip, Head: head1})); ok {
		t.Error("a compare was found under another repository")
	}
	_ = gh
}
