// SPDX-License-Identifier: MIT

package ghclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// IncidentWriter opens and closes incident issues: the one record merge-gate's
// stage 2 and the trip job read for an incident (docs/designs/data-flywheel.md,
// Part C). It is apart from Writer, which can close nothing, so that a review or
// a risk record cannot reach it, and so the token it needs is Issues write and
// nothing else.
type IncidentWriter interface {
	CreateIssue(ctx context.Context, repo Repo, title, body string, labels []string) (Issue, error)
	CloseIssue(ctx context.Context, repo Repo, number int) error
}

// Issue is one issue, as incidents read it.
type Issue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	State     string    `json:"state"`
	HTMLURL   string    `json:"html_url"`
	User      User      `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	// PullRequest is set when the "issue" is a pull request, which the
	// issues API lists too.
	PullRequest *struct{} `json:"pull_request"`
}

// ListOpenIssues returns the open issues carrying a label, pull requests left
// out.
func (c *REST) ListOpenIssues(ctx context.Context, repo Repo, label string) ([]Issue, error) {
	all, err := paginate[Issue](ctx, c, fmt.Sprintf("/repos/%s/issues?state=open&labels=%s", repo, url.QueryEscape(label)))
	if err != nil {
		return nil, err
	}
	var out []Issue
	for _, i := range all {
		if i.PullRequest == nil {
			out = append(out, i)
		}
	}
	return out, nil
}

// GetIssue reads one issue. Unlike the lists, which lag a change by seconds,
// it answers with the issue as it is now.
func (c *REST) GetIssue(ctx context.Context, repo Repo, number int) (Issue, error) {
	var out Issue
	err := c.get(ctx, fmt.Sprintf("/repos/%s/issues/%d", repo, number), &out)
	return out, err
}

// CreateIssue opens an issue with labels.
func (c *REST) CreateIssue(ctx context.Context, repo Repo, title, body string, labels []string) (Issue, error) {
	var out Issue
	_, err := c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/issues", repo),
		map[string]any{"title": title, "body": body, "labels": labels}, &out)
	return out, err
}

// CloseIssue closes an issue as completed.
func (c *REST) CloseIssue(ctx context.Context, repo Repo, number int) error {
	_, err := c.do(ctx, http.MethodPatch, fmt.Sprintf("/repos/%s/issues/%d", repo, number),
		map[string]string{"state": "closed", "state_reason": "completed"}, nil)
	return err
}
