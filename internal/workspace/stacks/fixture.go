// SPDX-License-Identifier: MIT

package stacks

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/adamtait/reviewer/internal/ghclient"
	"github.com/adamtait/reviewer/internal/workspace/stackmap"
)

// A recorded fixture is a directory of GitHub's own responses, written by
// tools/recordstack and read by the tests and tools/stacklabelcheck. Every
// reader goes through these names, so they cannot drift apart.
const (
	FixtureStack  = "stack.json"  // GET /repos/{o}/{r}/stacks/{n}
	FixtureTrunk  = "trunk.json"  // GET /repos/{o}/{r}/git/ref/heads/{trunk}
	FixtureLabels = "labels.json" // the expected labels, checked by hand once
)

// FixtureCompare is where a compare of two commits is recorded.
func FixtureCompare(c stackmap.Compare) string {
	return filepath.Join("compare", c.Base+"..."+c.Head+".json")
}

// FixturePull and FixturePullFiles are where GitHub's own GET /pulls/N and GET
// /pulls/N/files are recorded.
func FixturePull(number int) string { return filepath.Join("pulls", strconv.Itoa(number)+".json") }

// FixturePullFiles is where a pull request's GitHub file list is recorded.
func FixturePullFiles(number int) string {
	return filepath.Join("pulls", strconv.Itoa(number)+"-files.json")
}

// FixtureGitHubDiff is where the compare GitHub's own pull request diff uses
// is recorded: the base branch, by name, against the head (sandbox §8). It is
// named by the pair, like a compare, so the stand-in GitHub can serve it.
func FixtureGitHubDiff(baseRef, head string) string {
	return filepath.Join("github-diff", url.PathEscape(baseRef)+"..."+head+".json")
}

// Fixture is a recorded stack, read back.
type Fixture struct {
	Dir      string
	Stack    ghclient.StackResource
	TrunkTip string
}

// ReadFixture reads a recorded stack's stack and trunk.
func ReadFixture(dir string) (Fixture, error) {
	f := Fixture{Dir: dir}
	if err := readJSON(filepath.Join(dir, FixtureStack), &f.Stack); err != nil {
		return Fixture{}, err
	}
	var trunk struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := readJSON(filepath.Join(dir, FixtureTrunk), &trunk); err != nil {
		return Fixture{}, err
	}
	f.TrunkTip = trunk.Object.SHA
	return f, nil
}

// errNotRecorded is a compare the planner asked for that the fixture lacks.
var errNotRecorded = errors.New("compare not recorded in the fixture")

// Compare reads a recorded compare, in the shape GitHub sent it.
func (f Fixture) Compare(c stackmap.Compare) (ghclient.CompareResult, error) {
	raw, err := os.ReadFile(filepath.Join(f.Dir, FixtureCompare(c)))
	if os.IsNotExist(err) {
		return ghclient.CompareResult{}, fmt.Errorf("%w: %s...%s", errNotRecorded, c.Base, c.Head)
	}
	if err != nil {
		return ghclient.CompareResult{}, err
	}
	return DecodeCompare(raw)
}

// Plan runs the planner against the fixture's recorded compares and returns
// the snapshot and the answers it was given.
func (f Fixture) Plan() (stackmap.Snapshot, map[stackmap.Compare]stackmap.CompareResult, error) {
	p := stackmap.NewPlanner(StackInput(f.Stack, f.TrunkTip))
	for need := p.Next(); len(need) > 0; need = p.Next() {
		for _, c := range need {
			// A compare the recorder could not get was not written, and
			// reads back as one GitHub did not answer, as it was.
			r, err := f.Compare(c)
			p.Give(c, CompareInput(r, err))
		}
	}
	snap, err := p.Snapshot()
	return snap, p.Results(), err
}

// DecodeCompare reads GitHub's compare response, as ghclient.CompareFiles
// does.
func DecodeCompare(raw []byte) (ghclient.CompareResult, error) {
	var out struct {
		Status    string `json:"status"`
		AheadBy   int    `json:"ahead_by"`
		BehindBy  int    `json:"behind_by"`
		MergeBase struct {
			SHA string `json:"sha"`
		} `json:"merge_base_commit"`
		Files []ghclient.ChangedFile `json:"files"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return ghclient.CompareResult{}, err
	}
	if out.MergeBase.SHA == "" {
		return ghclient.CompareResult{}, errors.New("no merge base in the recorded compare")
	}
	return ghclient.CompareResult{Status: out.Status, AheadBy: out.AheadBy, BehindBy: out.BehindBy,
		MergeBase: out.MergeBase.SHA, Files: out.Files, Truncated: len(out.Files) >= ghclient.CompareFileLimit}, nil
}

func readJSON(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

// The labels file: every layer's state, every open layer's labels and the
// tip's, in a form a person can read and check.

type stateJSON struct {
	State        string   `json:"state"`
	Merged       bool     `json:"merged,omitempty"`
	LeftBehind   bool     `json:"left_behind,omitempty"`
	NeedsRebase  bool     `json:"needs_rebase,omitempty"`
	UpToDate     bool     `json:"up_to_date"`
	Readable     bool     `json:"readable"`
	LayerBase    string   `json:"layer_base,omitempty"`
	ChangedFiles int      `json:"changed_files"`
	MovedBelow   []string `json:"moved_below,omitempty"`
}

// A file's labels: its default, and each run as "start-end label".
type fileJSON struct {
	Default string   `json:"default"`
	Runs    []string `json:"runs,omitempty"`
}

type layerLabelsJSON struct {
	Default string              `json:"default"`
	Files   map[string]fileJSON `json:"files"`
}

type labelsJSON struct {
	States map[string]stateJSON       `json:"states"`
	Layers map[string]layerLabelsJSON `json:"layers"`
	Tip    layerLabelsJSON            `json:"tip"`
}

// EncodeLabels writes every layer's state and the labels of every open layer
// and of the tip, indented and in a fixed order, for a fixture's labels.json.
func EncodeLabels(snap stackmap.Snapshot, labels *stackmap.Labels) ([]byte, error) {
	out := labelsJSON{States: map[string]stateJSON{}, Layers: map[string]layerLabelsJSON{}, Tip: encodeLayer(labels.AtTip())}
	for _, l := range snap.Layers {
		out.States[strconv.Itoa(l.Number)] = stateJSON{State: l.State, Merged: l.Merged,
			LeftBehind: l.LeftBehind, NeedsRebase: l.NeedsRebase, UpToDate: l.UpToDate,
			Readable: l.Readable, LayerBase: l.LayerBase, ChangedFiles: l.ChangedFiles,
			MovedBelow: l.MovedBelow}
	}
	for _, l := range snap.Layers {
		if ll, ok := labels.ForLayer(l.Number); ok {
			out.Layers[strconv.Itoa(l.Number)] = encodeLayer(ll)
		}
	}
	return json.MarshalIndent(out, "", "  ")
}

func encodeLayer(ll stackmap.LayerLabels) layerLabelsJSON {
	out := layerLabelsJSON{Default: LabelString(ll.Default), Files: map[string]fileJSON{}}
	paths := ll.Paths()
	sort.Strings(paths)
	for _, path := range paths {
		fl := ll.Files[path]
		f := fileJSON{Default: LabelString(fl.Default)}
		for _, r := range fl.Runs {
			f.Runs = append(f.Runs, fmt.Sprintf("%d-%d %s", r.Start, r.End, LabelString(r.Label)))
		}
		out.Files[path] = f
	}
	return out
}

// KindName is a label kind's name on the wire and in fixtures.
func KindName(k stackmap.Kind) string {
	switch k {
	case stackmap.KindLayer:
		return "layer"
	case stackmap.KindAlreadyMerged:
		return "already_merged"
	case stackmap.KindUnknown:
		return "unknown"
	default:
		return "trunk"
	}
}

// LabelString writes a label in one short line: "trunk", "layer 12",
// "already_merged 10", or "unknown out_of_date 11 12".
func LabelString(l stackmap.Label) string {
	parts := []string{KindName(l.Kind)}
	switch l.Kind {
	case stackmap.KindLayer, stackmap.KindAlreadyMerged:
		parts = append(parts, strconv.Itoa(l.Number))
	case stackmap.KindUnknown:
		parts = append(parts, string(l.Reason))
		for _, n := range l.Layers {
			parts = append(parts, strconv.Itoa(n))
		}
	}
	return strings.Join(parts, " ")
}
