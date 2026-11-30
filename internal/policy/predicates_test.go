// SPDX-License-Identifier: MIT

package policy

import (
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func snapshot(t *testing.T, age time.Duration) *Snapshot {
	t.Helper()
	s, err := DecodeSnapshot([]byte(`version: 1
made_at: ` + now.Add(-age).Format(time.RFC3339) + `
made_by: alice
rules:
  - pattern: "*"
    owners: ["@alice", "@bob"]
  - pattern: /docs/
    owners: []
  - pattern: /src/payments/
    owners: ["@carol"]
`))
	if err != nil {
		t.Fatal(err)
	}
	return &s
}

func agents(t *testing.T) *Agents {
	t.Helper()
	a, err := DecodeAgents([]byte(`version: 1
agents:
  - login: docs-bot[bot]
    accountable: bob
    tier: bot
`))
	if err != nil {
		t.Fatal(err)
	}
	return &a
}

func yes() *bool { v := true; return &v }
func no() *bool  { v := false; return &v }

// base passes both stages: a person editing code they own, with every fact
// the gate reads live given.
func base(t *testing.T) Input {
	return Input{
		At: now, Author: "alice",
		CommitAuthors: []string{"alice", "Alice"}, CommitsKnown: true,
		Agents: agents(t), Snapshot: snapshot(t, 24*time.Hour),
		WriteAccess:   map[string]bool{"alice": true, "bob": true, "docs-bot[bot]": true},
		Files:         []File{{Path: "src/a.go", Status: "modified", Changes: 4}, {Path: "docs/new.md", Status: "added", Changes: 10}},
		FilesComplete: true,
		KillSwitchOn:  yes(), OpenIncident: no(), Paused: no(), CapReached: no(),
		MaxFiles: 10, MaxLines: 100,
	}
}

func TestStage1(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Input)
		want   Reason
	}{
		{"a person who owns what they changed", func(*Input) {}, ""},
		{"a registered bot, standing for its person", func(in *Input) {
			in.Author, in.AuthorIsBot, in.CommitAuthors = "docs-bot[bot]", true, []string{"docs-bot[bot]"}
		}, ""},
		{"an unowned path needs no owner", func(in *Input) {
			in.Author, in.CommitAuthors = "dave", []string{"dave"}
			in.WriteAccess["dave"] = true
			in.Files = []File{{Path: "docs/x.md", Status: "modified"}}
		}, ""},
		{"a fork", func(in *Input) { in.Fork = true }, ReasonFork},
		{"a draft", func(in *Input) { in.Draft = true }, ReasonDraft},
		{"a bot not in the register", func(in *Input) {
			in.Author, in.AuthorIsBot, in.CommitAuthors = "other[bot]", true, []string{"other[bot]"}
		}, ReasonBotNotRegistered},
		{"a bot with no register at all", func(in *Input) {
			in.Author, in.AuthorIsBot, in.Agents = "docs-bot[bot]", true, nil
		}, ReasonBotNotRegistered},
		{"somebody else's commit", func(in *Input) { in.CommitAuthors = []string{"alice", "mallory"} }, ReasonCommitAuthor},
		{"a commit tied to no account", func(in *Input) { in.CommitAuthors = []string{""} }, ReasonCommitAuthor},
		{"an author without write permission", func(in *Input) { in.WriteAccess["alice"] = false }, ReasonNoWrite},
		{"a bot whose person lost write permission", func(in *Input) {
			in.Author, in.AuthorIsBot, in.CommitAuthors = "docs-bot[bot]", true, []string{"docs-bot[bot]"}
			in.WriteAccess["bob"] = false
		}, ReasonNoWrite},
		{"no snapshot", func(in *Input) { in.Snapshot = nil }, ReasonNoSnapshot},
		{"a stale snapshot", func(in *Input) { in.Snapshot = snapshot(t, 31*24*time.Hour) }, ReasonSnapshotStale},
		{"a path somebody else owns", func(in *Input) {
			in.Files = append(in.Files, File{Path: "src/payments/charge.go", Status: "modified"})
		}, ReasonNotOwner},
		{"a rename out of a path somebody else owns", func(in *Input) {
			in.Files = []File{{Path: "src/charge.go", PreviousPath: "src/payments/charge.go", Status: "renamed"}}
		}, ReasonNotOwner},
	} {
		in := base(t)
		tc.change(&in)
		ok, why := Stage1(in)
		if ok != (tc.want == "") || why != tc.want {
			t.Errorf("%s: Stage1 = %v, %q; want %q", tc.name, ok, why, tc.want)
		}
	}
}

func TestStage2(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Input)
		want   Reason
	}{
		{"nothing excludes it", func(*Input) {}, ""},
		{"facts the caller could not read do not exclude it", func(in *Input) {
			in.KillSwitchOn, in.OpenIncident, in.Paused, in.CapReached, in.MaxFiles, in.MaxLines = nil, nil, nil, nil, 0, 0
		}, ""},
		{"a human review", func(in *Input) { in.HumanReviews = 1 }, ReasonHumanReview},
		{"the kill switch off", func(in *Input) { in.KillSwitchOn = no() }, ReasonKillSwitch},
		{"an open incident", func(in *Input) { in.OpenIncident = yes() }, ReasonIncident},
		{"a pause", func(in *Input) { in.Paused = yes() }, ReasonPaused},
		{"a file list cut short", func(in *Input) { in.FilesComplete = false }, ReasonFilesUnknown},
		{"no files", func(in *Input) { in.Files = nil }, ReasonFilesUnknown},
		{"a workflow", func(in *Input) { in.Files[0].Path = ".github/workflows/ci.yml" }, ReasonNeverQualify},
		{"an agent instruction file", func(in *Input) { in.Files[0].Path = "tools/x/SKILL.md" }, ReasonNeverQualify},
		{"the policy file", func(in *Input) { in.Files[0].Path = ".review/merge-policy.yaml" }, ReasonNeverQualify},
		{"a rename out of an ADR", func(in *Input) {
			in.Files[0] = File{Path: "docs/old.md", PreviousPath: "docs/adr/0001.md", Status: "renamed"}
		}, ReasonNeverQualify},
		{"a removal", func(in *Input) { in.Files[0].Status = "removed" }, ReasonNotAPlainEdit},
		{"a rename", func(in *Input) { in.Files[0].Status, in.Files[0].PreviousPath = "renamed", "src/b.go" }, ReasonNotAPlainEdit},
		{"a mode change", func(in *Input) { in.Files[0].Status = "changed" }, ReasonNotAPlainEdit},
		{"a missing patch", func(in *Input) { in.Files[0].PatchMissing = true }, ReasonNotAPlainEdit},
		{"too many files", func(in *Input) { in.MaxFiles = 1 }, ReasonTooLarge},
		{"too many lines", func(in *Input) { in.MaxLines = 13 }, ReasonTooLarge},
		{"the daily cap reached", func(in *Input) { in.CapReached = yes() }, ReasonCapReached},
	} {
		in := base(t)
		tc.change(&in)
		ok, why := Stage2(in)
		if ok != (tc.want == "") || why != tc.want {
			t.Errorf("%s: Stage2 = %v, %q; want %q", tc.name, ok, why, tc.want)
		}
	}
}

// Every reason a stage can give is in the closed list, and every one in the
// list is given by some case above.
func TestReasonsAreClosed(t *testing.T) {
	if len(Reasons) != 17 {
		t.Errorf("%d reasons; a new one must be added to Reasons and tested", len(Reasons))
	}
	seen := map[Reason]bool{}
	for _, r := range Reasons {
		if seen[r] || r == "" || strings.ContainsAny(string(r), " ,;") {
			t.Errorf("reason %q is empty, repeated, or would not survive a CSV field", r)
		}
		seen[r] = true
	}
}

func TestNotChecked(t *testing.T) {
	if got := NotChecked(base(t)); len(got) != 0 {
		t.Errorf("everything was given, but %v is reported unchecked", got)
	}
	got := strings.Join(NotChecked(Input{}), ", ")
	if got != "commit authors, write permission, kill switch, open incidents, pauses, size limits, daily caps" {
		t.Errorf("NotChecked(empty) = %s", got)
	}
}

func TestNeverQualifies(t *testing.T) {
	for path, want := range map[string]bool{
		"AGENTS.md": true, "SKILL.md": true, "a/b/SKILL.md": true, ".github/x": true, "docs/adr/1.md": true,
		"docs/AGENTS.md": false, "docs/x.md": false, "src/github/x": false,
	} {
		if NeverQualifies(path) != want {
			t.Errorf("NeverQualifies(%s) != %v", path, want)
		}
	}
}

func TestDecodeRefusesWhatItCannotUse(t *testing.T) {
	for name, raw := range map[string]string{
		"an unknown key":       "version: 1\nagents: []\nextra: 1\n",
		"another version":      "version: 2\nagents: []\n",
		"no accountable":       "version: 1\nagents:\n  - login: x[bot]\n    tier: bot\n",
		"an unknown tier":      "version: 1\nagents:\n  - login: x[bot]\n    accountable: a\n    tier: admin\n",
		"a login listed twice": "version: 1\nagents:\n  - {login: x, accountable: a, tier: bot}\n  - {login: X, accountable: b, tier: bot}\n",
	} {
		if _, err := DecodeAgents([]byte(raw)); err == nil {
			t.Errorf("agents, %s: want an error", name)
		}
	}
	for name, raw := range map[string]string{
		"an unknown key":         "version: 1\nmade_at: 2026-01-01T00:00:00Z\nmade_by: a\nrules: []\nteams: []\n",
		"no made_at":             "version: 1\nmade_by: a\nrules: []\n",
		"a negated pattern":      "version: 1\nmade_at: 2026-01-01T00:00:00Z\nmade_by: a\nrules:\n  - {pattern: '!x', owners: [a]}\n",
		"a space in an owner":    "version: 1\nmade_at: 2026-01-01T00:00:00Z\nmade_by: a\nrules:\n  - {pattern: x, owners: ['a b']}\n",
		"a comment in a pattern": "version: 1\nmade_at: 2026-01-01T00:00:00Z\nmade_by: a\nrules:\n  - {pattern: 'x#y', owners: [a]}\n",
	} {
		if _, err := DecodeSnapshot([]byte(raw)); err == nil {
			t.Errorf("snapshot, %s: want an error", name)
		}
	}
}

// The last matching rule decides, as in CODEOWNERS.
func TestSnapshotOwners(t *testing.T) {
	s := snapshot(t, 0)
	for path, want := range map[string]string{
		"src/a.go": "@alice @bob", "src/payments/x.go": "@carol", "docs/a.md": "",
	} {
		if got := strings.Join(s.Owners(path), " "); got != want {
			t.Errorf("Owners(%s) = %q, want %q", path, got, want)
		}
	}
}
