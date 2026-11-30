// SPDX-License-Identifier: MIT

package ghclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestIncidentIssues(t *testing.T) {
	var created, patched map[string]any
	s, c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/o/r/issues":
			fmt.Fprint(w, `[{"number":1,"title":"Incident: a","state":"open"},{"number":2,"title":"a pull request","pull_request":{}}]`)
		case r.Method == http.MethodPost && r.URL.Path == "/repos/o/r/issues":
			_ = json.Unmarshal(body, &created)
			fmt.Fprint(w, `{"number":3,"html_url":"https://github.example/o/r/issues/3"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/repos/o/r/issues/3":
			fmt.Fprint(w, `{"number":3,"state":"closed"}`)
		case r.Method == http.MethodPatch && r.URL.Path == "/repos/o/r/issues/3":
			_ = json.Unmarshal(body, &patched)
			fmt.Fprint(w, `{"number":3}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	})
	open, err := c.ListOpenIssues(context.Background(), Repo{"o", "r"}, "incident")
	if err != nil || len(open) != 1 || open[0].Number != 1 {
		t.Fatalf("ListOpenIssues = %+v, %v (a pull request must be left out)", open, err)
	}
	if q := s.requests[0].URL.Query(); q.Get("state") != "open" || q.Get("labels") != "incident" {
		t.Errorf("asked %s", s.requests[0].URL.RawQuery)
	}
	issue, err := c.CreateIssue(context.Background(), Repo{"o", "r"}, "Incident: b", "body", []string{"incident"})
	if err != nil || issue.Number != 3 || created["title"] != "Incident: b" || fmt.Sprint(created["labels"]) != "[incident]" {
		t.Errorf("CreateIssue = %+v, %v, sent %v", issue, err, created)
	}
	if got, err := c.GetIssue(context.Background(), Repo{"o", "r"}, 3); err != nil || got.State != "closed" {
		t.Errorf("GetIssue = %+v, %v", got, err)
	}
	if err := c.CloseIssue(context.Background(), Repo{"o", "r"}, 3); err != nil || patched["state"] != "closed" {
		t.Errorf("CloseIssue: %v, sent %v", err, patched)
	}
}
