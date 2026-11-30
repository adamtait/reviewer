// SPDX-License-Identifier: MIT

// Package policy decides the rule stages of a merge class: stage 1, author and
// source, and stage 2, hard exclusions (docs/designs/data-flywheel.md, "Stage
// ownership" and Part F).
//
// One implementation, so that `reviewer outcomes` replaying history, the scan
// job choosing candidates and `merge-gate` deciding a merge cannot disagree
// about what the rules are. It does no I/O: callers read GitHub and the policy
// files and hand the facts in. A fact a caller cannot read is left unset, and
// NotChecked names it, so a replay of history never reports a check it could
// not make as passed.
package policy

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/adamtait/reviewer/internal/codeowners"
	"github.com/adamtait/reviewer/internal/glob"
)

// NeverQualify is the compiled-in never-qualify list: files a coding agent
// reads as instructions, and the directories that decide how the repository
// is built, reviewed and merged (docs/merge-classes.md). A path here is never
// merged without a person, whatever a policy file says, and must stay owned in
// CODEOWNERS. Configuration can only add to it.
//
// `**/SKILL.md` also matches a SKILL.md at the root, so the root one needs no
// entry of its own. AGENTS.md, CLAUDE.md and GEMINI.md are the root files only,
// as the risk map has them.
var NeverQualify = []string{
	"AGENTS.md", "CLAUDE.md", "GEMINI.md", "**/SKILL.md", ".cursorrules",
	".claude/", ".github/", ".review/", "docs/adr/",
}

var neverPatterns = func() []glob.Pattern {
	out := make([]glob.Pattern, 0, len(NeverQualify))
	for _, p := range NeverQualify {
		out = append(out, glob.MustCompile(p))
	}
	return out
}()

// NeverQualifies reports whether a path is on the compiled-in list.
func NeverQualifies(path string) bool { return glob.MatchList(neverPatterns, path) }

// Reason is why a pull request did not pass a stage. The list is closed: a
// caller can count them, and a new one is a change to this file.
type Reason string

const (
	// Stage 1: author and source.
	ReasonFork             Reason = "fork"
	ReasonDraft            Reason = "draft"
	ReasonBotNotRegistered Reason = "bot-not-registered"
	ReasonCommitAuthor     Reason = "commit-author-differs"
	ReasonNoWrite          Reason = "no-write-permission"
	ReasonNoSnapshot       Reason = "no-owners-snapshot"
	ReasonSnapshotStale    Reason = "owners-snapshot-stale"
	ReasonNotOwner         Reason = "not-owner"

	// Stage 2: hard exclusions.
	ReasonHumanReview   Reason = "human-review"
	ReasonKillSwitch    Reason = "kill-switch-off"
	ReasonIncident      Reason = "open-incident"
	ReasonPaused        Reason = "paused"
	ReasonFilesUnknown  Reason = "file-list-incomplete"
	ReasonNeverQualify  Reason = "never-qualify-path"
	ReasonNotAPlainEdit Reason = "not-a-plain-edit"
	ReasonTooLarge      Reason = "too-large"
	ReasonCapReached    Reason = "cap-reached"
)

// Reasons are every reason, stage 1's then stage 2's, in the order each stage
// checks them.
var Reasons = []Reason{
	ReasonFork, ReasonDraft, ReasonBotNotRegistered, ReasonCommitAuthor, ReasonNoWrite,
	ReasonNoSnapshot, ReasonSnapshotStale, ReasonNotOwner,
	ReasonHumanReview, ReasonKillSwitch, ReasonIncident, ReasonPaused, ReasonFilesUnknown,
	ReasonNeverQualify, ReasonNotAPlainEdit, ReasonTooLarge, ReasonCapReached,
}

// MaxSnapshotAge is how old the ownership snapshot may be. An older one fails
// stage 1: membership changes, and a snapshot is a grant nobody re-reviewed.
const MaxSnapshotAge = 30 * 24 * time.Hour

// File is one changed file, from the comparison of the merge base with the
// head being evaluated.
type File struct {
	Path string
	// PreviousPath is where a renamed or copied file was.
	PreviousPath string
	// Status is GitHub's: added, removed, modified, renamed, copied, changed
	// (a mode change) or unchanged.
	Status string
	// PatchMissing means GitHub changed lines here and sent no patch for them.
	PatchMissing bool
	// Changes is how many lines were added and removed.
	Changes int
}

// Input is the facts about one head. Pointer and nil fields are facts the
// caller could not read; NotChecked names them.
type Input struct {
	// At is when the stage is evaluated: now for the gate, the time of the
	// revision first reviewed for a replay.
	At time.Time

	Author      string
	AuthorIsBot bool
	Fork, Draft bool

	// CommitAuthors are the GitHub accounts of the head's commits, "" for a
	// commit GitHub ties to no account. Ignored unless CommitsKnown.
	CommitAuthors []string
	CommitsKnown  bool

	// Agents is the agent register at the base commit, and Snapshot the
	// ownership snapshot there. Nil when there is none.
	Agents   *Agents
	Snapshot *Snapshot

	// WriteAccess says whether each account holds write permission now. Nil
	// when it was not asked, as in a replay: permission now says nothing about
	// a pull request merged months ago.
	WriteAccess map[string]bool

	Files []File
	// FilesComplete is false when GitHub's list of the changed files was cut
	// short.
	FilesComplete bool
	// HumanReviews counts reviews by people, approvals and requests for
	// changes included, before the evaluation.
	HumanReviews int

	// What the gate reads live and a replay of history cannot.
	KillSwitchOn *bool
	OpenIncident *bool
	Paused       *bool
	CapReached   *bool

	// MaxFiles and MaxLines are the class's size limits; zero is none.
	MaxFiles, MaxLines int
}

// Agent is one bot account in the agent register.
type Agent struct {
	Login string `yaml:"login"`
	// Accountable is the person who answers for the bot's changes, and whose
	// ownership and permission stage 1 checks.
	Accountable string `yaml:"accountable"`
	// Tier is "bot" or "person": the tiers a class admits.
	Tier string `yaml:"tier"`
}

// Agents is `.review/agents.yaml`.
type Agents struct {
	Version int     `yaml:"version"`
	Agents  []Agent `yaml:"agents"`
}

// Find returns a bot's entry. A nil register has none.
func (a *Agents) Find(login string) (Agent, bool) {
	if a == nil {
		return Agent{}, false
	}
	for _, e := range a.Agents {
		if sameLogin(e.Login, login) {
			return e, true
		}
	}
	return Agent{}, false
}

// DecodeAgents reads an agent register. Unknown keys are refused, so a typo is
// not silently a missing field.
func DecodeAgents(raw []byte) (Agents, error) {
	var a Agents
	if err := strict(raw, &a); err != nil {
		return Agents{}, fmt.Errorf("agent register: %w", err)
	}
	if a.Version != 1 {
		return Agents{}, fmt.Errorf("agent register: version must be 1, not %d", a.Version)
	}
	seen := map[string]bool{}
	for i, e := range a.Agents {
		switch {
		case e.Login == "" || e.Accountable == "":
			return Agents{}, fmt.Errorf("agent register: entry %d needs a login and an accountable person", i+1)
		case e.Tier != "bot" && e.Tier != "person":
			return Agents{}, fmt.Errorf("agent register: %s: tier must be bot or person, not %q", e.Login, e.Tier)
		case seen[strings.ToLower(e.Login)]:
			return Agents{}, fmt.Errorf("agent register: %s is listed twice", e.Login)
		}
		seen[strings.ToLower(e.Login)] = true
	}
	return a, nil
}

// SnapshotRule is one CODEOWNERS rule with its teams expanded to logins.
type SnapshotRule struct {
	Pattern string   `yaml:"pattern"`
	Owners  []string `yaml:"owners"`
}

// Snapshot is `.review/owners-snapshot.yaml`: CODEOWNERS as one person saw it,
// with every team expanded, reviewed like any other change.
type Snapshot struct {
	Version int            `yaml:"version"`
	MadeAt  time.Time      `yaml:"made_at"`
	MadeBy  string         `yaml:"made_by"`
	Rules   []SnapshotRule `yaml:"rules"`

	file codeowners.File
}

// Owners returns the logins that own a path: the owners of the last rule that
// matches it, as GitHub reads CODEOWNERS. None when no rule does, or the rule
// leaves it unowned.
func (s *Snapshot) Owners(path string) []string {
	owners, _ := s.file.Owners(path)
	return owners
}

// DecodeSnapshot reads an ownership snapshot. Its patterns are read by the
// same parser as CODEOWNERS, so a pattern that file could not hold is refused
// here too.
func DecodeSnapshot(raw []byte) (Snapshot, error) {
	var s Snapshot
	if err := strict(raw, &s); err != nil {
		return Snapshot{}, fmt.Errorf("owners snapshot: %w", err)
	}
	switch {
	case s.Version != 1:
		return Snapshot{}, fmt.Errorf("owners snapshot: version must be 1, not %d", s.Version)
	case s.MadeAt.IsZero() || s.MadeBy == "":
		return Snapshot{}, errors.New("owners snapshot: made_at and made_by are required")
	}
	var lines strings.Builder
	for i, r := range s.Rules {
		if r.Pattern == "" || strings.ContainsAny(r.Pattern+strings.Join(r.Owners, ""), " \t\n#") {
			return Snapshot{}, fmt.Errorf("owners snapshot: rule %d: a pattern is required, and neither it nor an owner may hold a space or #", i+1)
		}
		lines.WriteString(r.Pattern)
		for _, o := range r.Owners {
			lines.WriteString(" " + o)
		}
		lines.WriteString("\n")
	}
	file, err := codeowners.Parse(strings.NewReader(lines.String()))
	if err != nil {
		return Snapshot{}, fmt.Errorf("owners snapshot: %w", err)
	}
	s.file = file
	return s, nil
}

func strict(raw []byte, into any) error {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	return dec.Decode(into)
}
