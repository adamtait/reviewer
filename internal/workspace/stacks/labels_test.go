// SPDX-License-Identifier: MIT

package stacks

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/obs"
	"github.com/adamtait/reviewer/internal/workspace/source"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

// Every recorded stack's labels, composed by the service from what the stand-in
// GitHub serves, are its labels.json.
func TestLabelsOfEveryRecordedStack(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join("testdata", "*"))
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := ReadFixture(dir)
			if err != nil {
				t.Fatal(err)
			}
			owner, rest, _ := strings.Cut(filepath.Base(dir), "-")
			name := rest[:strings.LastIndex(rest, "-")]
			gh := testgithub.New(t)
			gh.SetRepo(owner, name, testgithub.Repo{Private: true, Readers: []string{"ana"}})
			if err := gh.LoadFixture(owner, name, dir); err != nil {
				t.Fatal(err)
			}
			client, _ := gh.Client(gh.AddUser("ana"))
			repo := ghclient.Repo{Owner: owner, Name: name}
			s := newService(60)
			snap, err := s.Load(context.Background(), client, repo, f.Stack.Number)
			if err != nil {
				t.Fatal(err)
			}
			labels, err := s.Labels(context.Background(), client, repo, snap)
			if err != nil {
				t.Fatal(err)
			}
			got, err := EncodeLabels(snap, labels)
			if err != nil {
				t.Fatal(err)
			}
			want, _ := os.ReadFile(filepath.Join(dir, FixtureLabels))
			if !bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(want)) {
				t.Errorf("labels differ from labels.json:\n%s", firstDifference(got, want))
			}
		})
	}
}

func TestTwoReadersComposeOnce(t *testing.T) {
	gh, client := twoLayers(t)
	var log bytes.Buffer
	s := NewService(source.NewCache(cacheBytes, 10*time.Second), NewCalls(), 50, 1<<20, obs.New(&log, nil))
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	// Drop the compares, so composing has to wait on GitHub and the second
	// reader arrives while the first is composing.
	s.cache = source.NewCache(cacheBytes, 10*time.Second)
	release := gh.Hold("/repos/acme/app/compare/")
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Labels(context.Background(), client, repo, snap); err != nil {
				t.Error(err)
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	release()
	wg.Wait()
	if n := strings.Count(log.String(), `"msg":"labels_composed"`); n != 1 {
		t.Errorf("composed %d times, want once", n)
	}
	// And kept: a third reader composes nothing.
	if _, err := s.Labels(context.Background(), client, repo, snap); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(log.String(), `"msg":"labels_composed"`); n != 1 {
		t.Errorf("composed %d times after a third reader, want once", n)
	}
	if !strings.Contains(log.String(), `"fetched":2`) {
		t.Errorf("the dropped compares were not fetched again: %s", log.String())
	}
}

func TestLabelsLabelEachLayersLines(t *testing.T) {
	_, client := twoLayers(t)
	s := newService(50)
	snap, err := s.Load(context.Background(), client, repo, 5)
	if err != nil {
		t.Fatal(err)
	}
	labels, err := s.Labels(context.Background(), client, repo, snap)
	if err != nil {
		t.Fatal(err)
	}
	two, ok := labels.ForLayer(2)
	if !ok || two.Files["b.ts"].At(1).Number != 2 {
		t.Errorf("layer 2's b.ts: %+v", two.Files["b.ts"])
	}
	if tip := labels.AtTip(); tip.Files["a.ts"].At(1).Number != 1 || tip.Files["b.ts"].At(1).Number != 2 {
		t.Errorf("tip: %+v", tip.Files)
	}
}
