// SPDX-License-Identifier: MIT

package policy

import "strings"

// Stage1 decides author and source. A bot must be in the agent register, and
// its accountable person stands for it. Every commit's author must be the pull
// request's author. The author, the bot's person and every commit author must
// hold write permission now. The snapshot must exist and be at most
// MaxSnapshotAge old, and the person must own every changed path it gives an
// owner; a path it leaves unowned has nothing to check, and stage 2's lists
// keep the paths that must be owned out.
func Stage1(in Input) (bool, Reason) {
	switch {
	case in.Fork:
		return false, ReasonFork
	case in.Draft:
		return false, ReasonDraft
	}
	person := in.Author
	if in.AuthorIsBot {
		agent, ok := in.Agents.Find(in.Author)
		if !ok {
			return false, ReasonBotNotRegistered
		}
		person = agent.Accountable
	}
	if in.CommitsKnown {
		for _, a := range in.CommitAuthors {
			if !sameLogin(a, in.Author) {
				return false, ReasonCommitAuthor
			}
		}
	}
	if in.WriteAccess != nil {
		for _, a := range append([]string{in.Author, person}, in.CommitAuthors...) {
			if a != "" && !in.WriteAccess[strings.ToLower(a)] {
				return false, ReasonNoWrite
			}
		}
	}
	switch {
	case in.Snapshot == nil:
		return false, ReasonNoSnapshot
	case in.At.Sub(in.Snapshot.MadeAt) > MaxSnapshotAge:
		return false, ReasonSnapshotStale
	}
	for _, f := range in.Files {
		for _, p := range ends(f) {
			owners := in.Snapshot.Owners(p)
			if len(owners) == 0 {
				continue
			}
			if !containsLogin(owners, person) {
				return false, ReasonNotOwner
			}
		}
	}
	return true, ""
}

// Stage2 decides the hard exclusions. People come first: any human review
// sends the pull request to the human path. Then the kill switch, an open
// incident and a pause; a file list GitHub cut short; a path on the
// never-qualify list; anything but adding or editing a file with its patch
// (a removal, rename, copy, mode change or missing patch is not eligible); the
// class's size limits; and its daily cap.
func Stage2(in Input) (bool, Reason) {
	switch {
	case in.HumanReviews > 0:
		return false, ReasonHumanReview
	case in.KillSwitchOn != nil && !*in.KillSwitchOn:
		return false, ReasonKillSwitch
	case in.OpenIncident != nil && *in.OpenIncident:
		return false, ReasonIncident
	case in.Paused != nil && *in.Paused:
		return false, ReasonPaused
	case !in.FilesComplete || len(in.Files) == 0:
		return false, ReasonFilesUnknown
	}
	for _, f := range in.Files {
		for _, p := range ends(f) {
			if NeverQualifies(p) {
				return false, ReasonNeverQualify
			}
		}
	}
	lines := 0
	for _, f := range in.Files {
		if (f.Status != "added" && f.Status != "modified") || f.PatchMissing {
			return false, ReasonNotAPlainEdit
		}
		lines += f.Changes
	}
	if (in.MaxFiles > 0 && len(in.Files) > in.MaxFiles) || (in.MaxLines > 0 && lines > in.MaxLines) {
		return false, ReasonTooLarge
	}
	if in.CapReached != nil && *in.CapReached {
		return false, ReasonCapReached
	}
	return true, ""
}

// NotChecked names the checks the input left out, so a pass is read as a pass
// of what was checked.
func NotChecked(in Input) []string {
	var out []string
	if !in.CommitsKnown {
		out = append(out, "commit authors")
	}
	if in.WriteAccess == nil {
		out = append(out, "write permission")
	}
	if in.KillSwitchOn == nil {
		out = append(out, "kill switch")
	}
	if in.OpenIncident == nil {
		out = append(out, "open incidents")
	}
	if in.Paused == nil {
		out = append(out, "pauses")
	}
	if in.MaxFiles == 0 && in.MaxLines == 0 {
		out = append(out, "size limits")
	}
	if in.CapReached == nil {
		out = append(out, "daily caps")
	}
	return out
}

func ends(f File) []string {
	if f.PreviousPath != "" && f.PreviousPath != f.Path {
		return []string{f.Path, f.PreviousPath}
	}
	return []string{f.Path}
}

// sameLogin compares logins as GitHub does, without regard to case.
func sameLogin(a, b string) bool {
	return a != "" && strings.EqualFold(strings.TrimPrefix(a, "@"), strings.TrimPrefix(b, "@"))
}

func containsLogin(owners []string, login string) bool {
	for _, o := range owners {
		if sameLogin(o, login) {
			return true
		}
	}
	return false
}
