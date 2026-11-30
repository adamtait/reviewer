// SPDX-License-Identifier: MIT

package revert

import (
	"testing"

	"github.com/adamtait/reviewer/internal/ghclient"
)

func file(name, status, patch string) ghclient.ChangedFile {
	return ghclient.ChangedFile{Filename: name, Status: status, Patch: patch, Changes: 1}
}

// The earlier change: one file edited, one added.
var change = []ghclient.ChangedFile{
	file("src/total.ts", "modified", "@@ -1,3 +1,3 @@\n export function total(items) {\n-  return sum(items);\n+  return sum(items) * TAX;\n }"),
	file("src/tax.ts", "added", "@@ -0,0 +1,2 @@\n+export const TAX = 1.2;\n+export const NAME = 'vat';"),
}

func TestMatch(t *testing.T) {
	exact := []ghclient.ChangedFile{
		// Numbered against a base where other lines moved: content, not
		// position, is compared.
		file("src/total.ts", "modified", "@@ -40,3 +40,3 @@\n export function total(items) {\n-  return sum(items) * TAX;\n+  return sum(items);\n }"),
		file("src/tax.ts", "removed", "@@ -1,2 +0,0 @@\n-export const TAX = 1.2;\n-export const NAME = 'vat';"),
	}
	half := []ghclient.ChangedFile{exact[0]}
	unrelated := []ghclient.ChangedFile{
		file("src/total.ts", "modified", "@@ -1,3 +1,3 @@\n export function total(items) {\n-  return sum(items) * TAX;\n+  return sum(items) * TAX + SHIPPING;\n }"),
	}

	for _, tc := range []struct {
		name           string
		earlier, later []ghclient.ChangedFile
		want           Result
	}{
		{"an exact revert", change, exact, Reverted},
		{"a half revert", change, half, Partial},
		// A title says "Revert #N", but the content changes something else.
		{"a title with no matching content", change, []ghclient.ChangedFile{file("README.md", "modified", "@@ -1 +1 @@\n-old\n+new")}, Unknown},
		// Undoing the revert puts the change back: the revert is reverted.
		{"a revert of a revert", exact, change, Reverted},
		{"a missing patch", change, []ghclient.ChangedFile{
			exact[0], {Filename: "src/tax.ts", Status: "removed", Deletions: 2, Changes: 2},
		}, Unknown},
		{"a missing patch in the earlier change", []ghclient.ChangedFile{{Filename: "big.json", Status: "modified", Changes: 9000}}, exact, Unknown},
		// A revert that also fixes something elsewhere still reverts.
		{"extra files in the later change", change, append(append([]ghclient.ChangedFile{}, exact...),
			file("src/other.ts", "modified", "@@ -1 +1 @@\n-a\n+b")), Reverted},
		// Rewriting a line the earlier change added is a modification.
		{"a later edit of the same line", change, unrelated, Unknown},
		// Undoing a line and writing a new one in the same file is too.
		{"a file undone and changed further", change[:1], []ghclient.ChangedFile{
			file("src/total.ts", "modified", "@@ -1,3 +1,4 @@\n export function total(items) {\n-  return sum(items) * TAX;\n+  return sum(items);\n+  // no tax\n }"),
		}, Unknown},
		// Removing one of two added lines, and nothing else, undoes part of it.
		{"part of one file undone", change[1:], []ghclient.ChangedFile{
			file("src/tax.ts", "modified", "@@ -1,2 +1,1 @@\n export const TAX = 1.2;\n-export const NAME = 'vat';"),
		}, Partial},
		{"no earlier change", nil, exact, Unknown},
	} {
		if got := Match(tc.earlier, tc.later); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Blank and whitespace-only lines are ignored, so a formatter touching them
// does not hide a revert.
func TestMatchIgnoresWhitespaceOnlyLines(t *testing.T) {
	earlier := []ghclient.ChangedFile{file("a.go", "modified", "@@ -1,2 +1,4 @@\n x := 1\n+\n+y := 2\n+   ")}
	later := []ghclient.ChangedFile{file("a.go", "modified", "@@ -1,3 +1,1 @@\n x := 1\n-y := 2\n-")}
	if got := Match(earlier, later); got != Reverted {
		t.Errorf("got %v, want reverted", got)
	}
}

// A rename is undone by renaming back, at both ends.
func TestMatchFollowsRenames(t *testing.T) {
	moved := ghclient.ChangedFile{Filename: "new/a.go", PreviousFilename: "old/a.go", Status: "renamed",
		Patch: "@@ -1 +1 @@\n-package old\n+package new", Changes: 2}
	back := ghclient.ChangedFile{Filename: "old/a.go", PreviousFilename: "new/a.go", Status: "renamed",
		Patch: "@@ -1 +1 @@\n-package new\n+package old", Changes: 2}
	if got := Match([]ghclient.ChangedFile{moved}, []ghclient.ChangedFile{back}); got != Reverted {
		t.Errorf("rename back: got %v, want reverted", got)
	}

	// Editing the file at its new name without moving it back is not undoing
	// the move.
	edited := ghclient.ChangedFile{Filename: "new/a.go", Status: "modified", Patch: "@@ -1 +1 @@\n-package new\n+package old", Changes: 2}
	if got := Match([]ghclient.ChangedFile{moved}, []ghclient.ChangedFile{edited}); got != Unknown {
		t.Errorf("edit in place: got %v, want unknown", got)
	}

	// A pure rename has no patch at all, and renaming it back undoes it.
	pure := ghclient.ChangedFile{Filename: "new/b.go", PreviousFilename: "old/b.go", Status: "renamed"}
	pureBack := ghclient.ChangedFile{Filename: "old/b.go", PreviousFilename: "new/b.go", Status: "renamed"}
	if got := Match([]ghclient.ChangedFile{pure}, []ghclient.ChangedFile{pureBack}); got != Reverted {
		t.Errorf("pure rename back: got %v, want reverted", got)
	}
}

// A line whose content starts with dashes is a changed line, not a header:
// GitHub's per-file patch has none.
func TestLinesReadsDashedContent(t *testing.T) {
	added, removed := lines("@@ -1 +1 @@\n---- a heading rule\n++++ plus signs\n context")
	if removed["--- a heading rule"] != 1 || added["+++ plus signs"] != 1 || len(added)+len(removed) != 2 {
		t.Errorf("added %v, removed %v", added, removed)
	}
}

func TestResultString(t *testing.T) {
	if Reverted.String() != "reverted" || Partial.String() != "partial" || Unknown.String() != "unknown" {
		t.Error("the names are what the report prints")
	}
}
