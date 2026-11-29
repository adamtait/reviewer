// SPDX-License-Identifier: MIT

package testgithub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
)

// The stack routes answer through the real client, as the workspace will call
// them.
func TestTheStandInServesStacks(t *testing.T) {
	gh := New(t)
	gh.SetRepo("acme", "app", Repo{Private: true, Readers: []string{"ana"}})
	client, err := gh.Client(gh.AddUser("ana"))
	if err != nil {
		t.Fatal(err)
	}
	repo := ghclient.Repo{Owner: "acme", Name: "app"}
	ctx := context.Background()

	gh.SetStack("acme", "app", ghclient.StackResource{Number: 13, Open: true, Base: ghclient.Ref{Ref: "stacks/trunk"},
		PullRequests: []ghclient.StackPull{{Number: 11, State: "open", Head: ghclient.Ref{Ref: "a2", SHA: "h11"}, Base: ghclient.Ref{Ref: "stacks/trunk"}}}})
	stack, err := client.GetStack(ctx, repo, 13)
	if err != nil || len(stack.PullRequests) != 1 || stack.PullRequests[0].Head.SHA != "h11" {
		t.Fatalf("stack = %+v, %v", stack, err)
	}
	if _, err := client.GetStack(ctx, repo, 99); !errors.Is(err, ghclient.ErrNotFound) {
		t.Errorf("an unknown stack: want not found, got %v", err)
	}

	gh.SetBranchTip("acme", "app", "stacks/trunk", "T")
	if tip, err := client.GetBranchTip(ctx, repo, "stacks/trunk"); err != nil || tip != "T" {
		t.Fatalf("tip = %q, %v", tip, err)
	}

	gh.SetCompare("acme", "app", "T", "h11", Compare{Status: "ahead", AheadBy: 1, MergeBase: "T",
		Files: []File{{Filename: "a.ts", Status: "added", Patch: "@@ -0,0 +1 @@\n+a"}}})
	got, err := client.CompareFiles(ctx, repo, "T", "h11", 1<<20)
	if err != nil || got.Status != "ahead" || len(got.Files) != 1 || got.Files[0].Patch == "" {
		t.Fatalf("compare = %+v, %v", got, err)
	}
	// By branch name, which the client escapes: resolved through the tip.
	if mb, err := client.Compare(ctx, repo, "stacks/trunk", "h11"); err != nil || mb != "T" {
		t.Errorf("compare by branch name = %q, %v", mb, err)
	}
}

func TestACompareCanFailFirst(t *testing.T) {
	gh := New(t)
	gh.SetRepo("acme", "app", Repo{})
	client, _ := gh.Client(gh.AddUser("ana"))
	repo := ghclient.Repo{Owner: "acme", Name: "app"}
	gh.SetCompare("acme", "app", "a", "b", Compare{Status: "ahead", MergeBase: "a", FailTimes: 1})
	if _, err := client.CompareFiles(context.Background(), repo, "a", "b", 1<<20); err == nil {
		t.Fatal("want the first call to fail")
	}
	if _, err := client.CompareFiles(context.Background(), repo, "a", "b", 1<<20); err != nil {
		t.Fatalf("want the second to answer, got %v", err)
	}
}

func TestTheStandInCanBeRateLimited(t *testing.T) {
	gh := New(t)
	gh.SetRepo("acme", "app", Repo{})
	client, _ := gh.Client(gh.AddUser("ana"))
	gh.SetRateLimited(30 * time.Second)
	_, err := client.GetRepo(context.Background(), ghclient.Repo{Owner: "acme", Name: "app"})
	var rl *ghclient.RateLimitError
	if !errors.As(err, &rl) || rl.RetryAfter != 30*time.Second {
		t.Fatalf("want a rate limit with a 30s wait, got %v", err)
	}
}

// A recorded stack loads and answers as GitHub did, closed layers included.
func TestARecordedStackLoads(t *testing.T) {
	gh := New(t)
	gh.SetRepo("adamtait", "reviewer-sandbox", Repo{})
	if err := gh.LoadFixture("adamtait", "reviewer-sandbox", "../stacks/testdata/adamtait-reviewer-sandbox-16"); err != nil {
		t.Fatal(err)
	}
	client, _ := gh.Client(gh.AddUser("ana"))
	repo := ghclient.Repo{Owner: "adamtait", Name: "reviewer-sandbox"}
	ctx := context.Background()
	stack, err := client.GetStack(ctx, repo, 16)
	if err != nil || len(stack.PullRequests) != 2 {
		t.Fatalf("stack = %+v, %v", stack, err)
	}
	top := stack.PullRequests[1]
	pr, err := client.GetPullRequest(ctx, repo, top.Number)
	if err != nil || pr.Stack == nil || pr.Stack.Number != 16 || pr.Head.SHA != top.Head.SHA {
		t.Fatalf("pull = %+v, %v", pr, err)
	}
	if _, err := client.GetPullRequest(ctx, repo, stack.PullRequests[0].Number); err != nil {
		t.Errorf("the closed layer: %v", err)
	}
	// GitHub's own diff, by branch name.
	if mb, err := client.Compare(ctx, repo, top.Base.Ref, top.Head.SHA); err != nil || mb == "" {
		t.Errorf("compare by branch = %q, %v", mb, err)
	}
}
