// SPDX-License-Identifier: MIT

package navigation

import (
	"testing"

	"github.com/adamtait/reviewer/internal/workspace/navigation/scip"
)

// Two commits of one stack: a layer that defines e5helper, and the tip, where
// another layer uses it and the package's version has changed. The symbols
// are as scip-typescript wrote them for sandbox stack 95 (experiment E5).
const (
	libTS = "export function e5helper(x: number): number {\n  return x * 2;\n}\n"
	useTS = "import { e5helper } from \"./lib\";\n\nexport const doubled = e5helper(21);\nexport const other = e5helper;\n"
)

func helper(version string) string {
	return "scip-typescript npm reviewer-sandbox " + version + " src/e5/`lib.ts`/e5helper()."
}

func occ(line, start, end int32, symbol string, def bool) scip.Occurrence {
	return scip.Occurrence{Range: scip.Range{StartLine: line, StartChar: start, EndLine: line, EndChar: end}, Symbol: symbol, Definition: def}
}

func acrossIndexes(t *testing.T, tipVersion string) (layer, tip *Index, layerFiles, tipFiles map[string]string) {
	t.Helper()
	layerFiles = map[string]string{"package.json": `{"name": "reviewer-sandbox", "version": "0.0.0"}`, "src/e5/lib.ts": libTS}
	tipFiles = map[string]string{"package.json": `{"name": "reviewer-sandbox", "version": "` + tipVersion + `"}`,
		"src/e5/lib.ts": libTS, "src/e5/use.ts": useTS}
	layer = Build(&scip.Index{ToolName: "scip-typescript", Documents: []scip.Document{
		{Path: "src/e5/lib.ts", UTF16: true, Occurrences: []scip.Occurrence{
			occ(0, 16, 24, helper("0.0.0"), true),
			occ(0, 25, 26, "local 1", true),
			occ(1, 9, 10, "local 1", false),
		}},
	}}, commitOf(t, layerFiles))
	tip = Build(&scip.Index{ToolName: "scip-typescript", Documents: []scip.Document{
		{Path: "src/e5/lib.ts", UTF16: true, Occurrences: []scip.Occurrence{
			occ(0, 16, 24, helper(tipVersion), true),
			occ(0, 25, 26, "local 1", true),
			occ(1, 9, 10, "local 1", false),
		}},
		{Path: "src/e5/use.ts", UTF16: true, Occurrences: []scip.Occurrence{
			occ(0, 9, 17, helper(tipVersion), false),
			occ(2, 23, 31, helper(tipVersion), false),
			// An index that is wrong about a use: the text here is "other".
			occ(3, 13, 18, helper(tipVersion), false),
			occ(3, 21, 29, helper(tipVersion), false),
		}},
	}}, commitOf(t, tipFiles))
	return layer, tip, layerFiles, tipFiles
}

func TestUsesAreFoundInAnotherCommitsIndex(t *testing.T) {
	layer, tip, layerFiles, tipFiles := acrossIndexes(t, "0.0.0")
	symbols := GlobalSymbolsAt(layer, "src/e5/lib.ts", 0, 18)
	if len(symbols) != 1 || symbols[0] != helper("0.0.0") {
		t.Fatalf("symbols = %v", symbols)
	}
	got := UsesOf(commitOf(t, layerFiles), "src/e5/lib.ts", 0, 18, tip, commitOf(t, tipFiles), symbols)
	// The definition, the import, two calls; not the line where the index says
	// "other" is e5helper.
	if len(got.Locations) != 4 || got.WithoutVersion || got.Truncated {
		t.Errorf("uses = %+v", got)
	}
	for _, at := range got.Locations {
		if at.Path == "src/e5/use.ts" && at.Line == 3 && at.Character == 13 {
			t.Errorf("a use whose text is not the word was kept: %+v", at)
		}
	}
}

// E5: a layer that changes package.json's version changes every symbol of the
// package; the lookup then finds them without the version, and says so.
func TestAVersionChangeIsLookedUpWithoutTheVersion(t *testing.T) {
	layer, tip, layerFiles, tipFiles := acrossIndexes(t, "0.1.0")
	symbols := GlobalSymbolsAt(layer, "src/e5/lib.ts", 0, 18)
	got := UsesOf(commitOf(t, layerFiles), "src/e5/lib.ts", 0, 18, tip, commitOf(t, tipFiles), symbols)
	if len(got.Locations) != 4 || !got.WithoutVersion {
		t.Errorf("uses = %+v", got)
	}
}

func TestALocalSymbolIsNeverJoinedAcrossIndexes(t *testing.T) {
	layer, _, _, _ := acrossIndexes(t, "0.0.0")
	if symbols := GlobalSymbolsAt(layer, "src/e5/lib.ts", 1, 9); len(symbols) != 0 {
		t.Errorf("a local symbol was offered: %v", symbols)
	}
}

func TestUsesOfStopsAtTheLimit(t *testing.T) {
	var occurrences []scip.Occurrence
	text := ""
	for i := 0; i < MaxReferences+5; i++ {
		text += "e5helper\n"
		occurrences = append(occurrences, occ(int32(i), 0, 8, helper("0.0.0"), i == 0))
	}
	files := map[string]string{"a.ts": text}
	commit := commitOf(t, files)
	ix := Build(&scip.Index{Documents: []scip.Document{{Path: "a.ts", UTF16: true, Occurrences: occurrences}}}, commit)
	got := UsesOf(commit, "a.ts", 0, 2, ix, commit, []string{helper("0.0.0")})
	if len(got.Locations) != MaxReferences || !got.Truncated {
		t.Errorf("%d uses, truncated %v", len(got.Locations), got.Truncated)
	}
}

func TestWithoutVersion(t *testing.T) {
	for in, want := range map[string]string{
		helper("0.1.0"): "scip-typescript npm reviewer-sandbox . src/e5/`lib.ts`/e5helper().",
		"scip-typescript npm @types/node 22.1.0 `fs.d.ts`/readFile().": "scip-typescript npm @types/node . `fs.d.ts`/readFile().",
		"scip-typescript npm my  pkg 1.0.0 a/b.":                       "scip-typescript npm my  pkg . a/b.",
	} {
		if got, ok := scip.WithoutVersion(in); !ok || got != want {
			t.Errorf("%q: %q, %v", in, got, ok)
		}
	}
	for _, bad := range []string{"local 3", "too short"} {
		if _, ok := scip.WithoutVersion(bad); ok {
			t.Errorf("%q: want false", bad)
		}
	}
}
