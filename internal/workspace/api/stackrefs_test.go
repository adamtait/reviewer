// SPDX-License-Identifier: MIT

package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/api/apitypes"
	"github.com/adamtait/reviewer/internal/workspace/testgithub"
)

// A small SCIP encoder, enough for the occurrences these tests need, in the
// field numbers navigation/scip decodes.
func pbVarint(v uint64) []byte {
	var out []byte
	for v >= 0x80 {
		out = append(out, byte(v)|0x80)
		v >>= 7
	}
	return append(out, byte(v))
}

func pbBytes(field int, data []byte) []byte {
	out := pbVarint(uint64(field)<<3 | 2)
	out = append(out, pbVarint(uint64(len(data)))...)
	return append(out, data...)
}

func pbInt(field int, v uint64) []byte { return append(pbVarint(uint64(field)<<3), pbVarint(v)...) }

type scipOcc struct {
	line, start, end int
	symbol           string
	def              bool
}

func scipIndex(docs map[string][]scipOcc) []byte {
	tool := append(pbBytes(1, []byte("scip-typescript")), pbBytes(2, []byte("0.6.2"))...)
	out := pbBytes(1, append(pbBytes(2, tool), pbBytes(3, []byte("file:///tmp/review-workspace-fixture/stack"))...))
	for path, occs := range docs {
		doc := pbBytes(1, []byte(path))
		for _, o := range occs {
			var rng []byte
			for _, v := range []int{o.line, o.start, o.end} {
				rng = append(rng, pbVarint(uint64(v))...)
			}
			occ := append(pbBytes(1, rng), pbBytes(2, []byte(o.symbol))...)
			if o.def {
				occ = append(occ, pbInt(3, 1)...)
			}
			doc = append(doc, pbBytes(2, occ)...)
		}
		doc = append(doc, pbInt(6, 2)...)
		out = append(out, pbBytes(2, doc)...)
	}
	return out
}

// The reference stack, 6 on example/alpha: #31 defines makeOrder, #32 uses it.
const (
	rsTrunk = "b000000000000000000000000000000000000000"
	rsHead1 = "b100000000000000000000000000000000000000"
	rsHead2 = "b200000000000000000000000000000000000000"
	orderTS = "export function makeOrder(id: string) {\n  const made = { id };\n  return made;\n}\n"
	pricing = "import { makeOrder } from \"./order\";\n\nexport const order = makeOrder(\"a\");\n"
)

func makeOrderSymbol(version string) string {
	return "scip-typescript npm alpha " + version + " src/`order.ts`/makeOrder()."
}

// withReferenceStack sets up stack 6. tipVersion is the package version the
// tip's index writes; tipIndexed says whether the tip has an index at all.
func (w *world) withReferenceStack(tipVersion string, tipIndexed bool) {
	gh := w.gh
	gh.SetStack("example", "alpha", ghclient.StackResource{Number: 6, Open: true, Base: ghclient.Ref{Ref: "main"},
		PullRequests: []ghclient.StackPull{
			{Number: 31, Title: "Make orders", State: "open", Head: ghclient.Ref{Ref: "make", SHA: rsHead1}, Base: ghclient.Ref{Ref: "main"}},
			{Number: 32, Title: "Price orders", State: "open", Head: ghclient.Ref{Ref: "price", SHA: rsHead2}, Base: ghclient.Ref{Ref: "make"}},
		}})
	gh.SetBranchTip("example", "alpha", "main", rsTrunk)
	gh.SetCompare("example", "alpha", rsTrunk, rsHead1, testgithub.Compare{Status: "ahead", AheadBy: 1, MergeBase: rsTrunk,
		Files: []testgithub.File{{Filename: "src/order.ts", Status: "added", Patch: "@@ -0,0 +1,4 @@\n+export function makeOrder(id: string) {\n+  const made = { id };\n+  return made;\n+}"}}})
	gh.SetCompare("example", "alpha", rsHead1, rsHead2, testgithub.Compare{Status: "ahead", AheadBy: 1, MergeBase: rsHead1,
		Files: []testgithub.File{{Filename: "src/pricing.ts", Status: "added", Patch: "@@ -0,0 +1,3 @@\n+import { makeOrder } from \"./order\";\n+\n+export const order = makeOrder(\"a\");"}}})
	pkg := `{"name": "alpha", "version": "1.0.0"}`
	gh.SetArchive("example", "alpha", rsHead1, testgithub.Archive(w.t, map[string]string{"package.json": pkg, "src/order.ts": orderTS}))
	gh.SetArchive("example", "alpha", rsHead2, testgithub.Archive(w.t, map[string]string{
		"package.json": `{"name": "alpha", "version": "` + tipVersion + `"}`, "src/order.ts": orderTS, "src/pricing.ts": pricing}))
	orderOccs := func(version string) []scipOcc {
		return []scipOcc{
			{0, 16, 25, makeOrderSymbol(version), true},
			{1, 8, 12, "local 1", true},
			{2, 9, 13, "local 1", false},
		}
	}
	run := func(id int64, sha string, index []byte) {
		gh.AddRun("example", "alpha", testgithub.Run{
			ID: id, HeadSHA: sha, Workflow: "review-index.yml", Conclusion: "success",
			Created:   time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC),
			Artifacts: []testgithub.Artifact{{ID: id + 1000, Name: "review-index", Zip: testgithub.Zip(w.t, map[string][]byte{"index.scip": index})}},
		})
	}
	run(8101, rsHead1, scipIndex(map[string][]scipOcc{"src/order.ts": orderOccs("1.0.0")}))
	if tipIndexed {
		run(8102, rsHead2, scipIndex(map[string][]scipOcc{
			"src/order.ts": orderOccs(tipVersion),
			"src/pricing.ts": {
				{0, 9, 18, makeOrderSymbol(tipVersion), false},
				{2, 21, 30, makeOrderSymbol(tipVersion), false},
			},
		}))
	}
}

func (w *world) stackRefs(alice *http.Cookie, identity string, layer int, path string, line, character int) *httptest.ResponseRecorder {
	w.t.Helper()
	q := url.Values{"layer": {itoa(layer)}, "path": {path}, "line": {itoa(line)}, "character": {itoa(character)}}
	return w.get("/api/v1/repos/example/alpha/stacks/6/references?"+q.Encode(), alice, stackHeader(6, identity))
}

func referenceStack(t *testing.T, tipVersion string, tipIndexed bool) (*world, *http.Cookie, string) {
	w := newWorld(t)
	w.stacksOn(50)
	w.withReferenceStack(tipVersion, tipIndexed)
	alice := w.signIn("alice")
	view := decodeBody[apitypes.StackView](t, w.get("/api/v1/repos/example/alpha/stacks/6", alice, nil))
	return w, alice, view.Identity
}

func refs(t *testing.T, rec *httptest.ResponseRecorder) apitypes.StackReferences {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	return decodeBody[apitypes.StackReferences](t, rec)
}

func TestStackReferencesFindUsesAboveTheLayer(t *testing.T) {
	w, alice, identity := referenceStack(t, "1.0.0", true)
	rec := w.stackRefs(alice, identity, 31, "src/order.ts", 0, 18)
	got := refs(t, rec)
	example(t, "stack_references", rec)
	if got.AtLayer.Label != apitypes.LabelIndex || len(got.AtLayer.References) != 1 {
		t.Errorf("at the layer: %+v", got.AtLayer)
	}
	if got.AboveFrom != apitypes.AboveIndex || len(got.Above) != 1 || got.Above[0].Number != 32 || len(got.Above[0].References) != 2 {
		t.Fatalf("above: %+v", got)
	}
	for _, at := range got.Above[0].References {
		if at.Path != "src/pricing.ts" || at.SHA != rsHead2 || at.Layer == nil || at.Layer.Number != 32 {
			t.Errorf("a use above: %+v", at)
		}
	}
	// The layer's archive and index, and the tip's.
	lines := logLines(t, w.log)
	last := lines[len(lines)-1]
	if last["route"] != "stack_references" || last["archives"] != float64(2) || last["indexes"] != float64(2) || last["layer"] != float64(31) {
		t.Errorf("log line = %v", last)
	}
}

// E5: the layer above changed the package's version, so every symbol changed.
func TestStackReferencesThroughAVersionChange(t *testing.T) {
	w, alice, identity := referenceStack(t, "1.1.0", true)
	got := refs(t, w.stackRefs(alice, identity, 31, "src/order.ts", 0, 18))
	if got.AboveFrom != apitypes.AboveIndexWithoutVersion || len(got.Above) != 1 || len(got.Above[0].References) != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestStackReferencesOfALocalSymbolStayAtTheLayer(t *testing.T) {
	w, alice, identity := referenceStack(t, "1.0.0", true)
	before := len(w.gh.Calls())
	got := refs(t, w.stackRefs(alice, identity, 31, "src/order.ts", 1, 9))
	if got.AboveFrom != apitypes.AboveLocalSymbol || len(got.Above) != 0 || len(got.AtLayer.References) != 2 {
		t.Errorf("got %+v", got)
	}
	for _, c := range w.gh.Calls()[before:] {
		if strings.Contains(c, rsHead2) {
			t.Errorf("the tip was read for a local symbol: %s", c)
		}
	}
}

func TestStackReferencesWhileTheTipHasNoIndex(t *testing.T) {
	w, alice, identity := referenceStack(t, "1.0.0", false)
	got := refs(t, w.stackRefs(alice, identity, 31, "src/order.ts", 0, 18))
	if got.AboveFrom != apitypes.AboveNoIndexYet || len(got.Above) != 0 {
		t.Fatalf("got %+v", got)
	}
	// The text matches on lines #32 added, not #31's own definition.
	if len(got.AboveMatches) != 2 {
		t.Errorf("matches = %+v", got.AboveMatches)
	}
	for _, m := range got.AboveMatches {
		if m.Path != "src/pricing.ts" {
			t.Errorf("a match on a line this layer has: %+v", m)
		}
	}
}

// From the top layer there is nothing above: the answer says text search
// found nothing, never "no uses".
func TestStackReferencesFromTheTopLayer(t *testing.T) {
	w, alice, identity := referenceStack(t, "1.0.0", true)
	got := refs(t, w.stackRefs(alice, identity, 32, "src/pricing.ts", 2, 25))
	if got.AboveFrom != apitypes.AboveTextSearch || len(got.Above) != 0 || len(got.AboveMatches) != 0 {
		t.Errorf("got %+v", got)
	}
	if len(got.AtLayer.References) != 3 {
		t.Errorf("at the layer: %+v", got.AtLayer)
	}
}

func TestStackReferencesRefuse(t *testing.T) {
	w, alice, identity := referenceStack(t, "1.0.0", true)
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"a layer not in the stack": w.stackRefs(alice, identity, 99, "src/order.ts", 0, 18),
		"no position":              w.get("/api/v1/repos/example/alpha/stacks/6/references?layer=31", alice, stackHeader(6, identity)),
	} {
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}
