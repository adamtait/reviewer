// SPDX-License-Identifier: MIT

package stackmap

import "sort"

// LayerLabels are the labels at one head: a default for files with no entry,
// and each file's labels.
type LayerLabels struct {
	Default Label
	Files   map[string]FileLabels
}

// Labels are the composed labels of a snapshot: at each open layer's head, and
// at the tip.
type Labels struct {
	layers map[int]LayerLabels
	tip    LayerLabels
	size   int64
}

// NewLabels holds labels made elsewhere: each open layer's, by number, and the
// tip's. Compose is how the service makes them; this is for a caller that
// already has them, such as a test.
func NewLabels(layers map[int]LayerLabels, tip LayerLabels) *Labels {
	l := &Labels{layers: layers, tip: tip}
	l.size = sizeOf(l)
	return l
}

// ForLayer returns the labels at an open layer's head, for the files its own
// change touches. ok is false for a layer that is not open.
func (l *Labels) ForLayer(number int) (LayerLabels, bool) {
	ll, ok := l.layers[number]
	return ll, ok
}

// AtTip returns the labels at the tip, for every file any layer touched.
func (l *Labels) AtTip() LayerLabels { return l.tip }

// Size is what the labels cost in memory, roughly, for the cache.
func (l *Labels) Size() int64 { return l.size }

// Compose replays the snapshot's compares in order and labels every changed
// line. results holds the answer to each compare in s.Compares; a compare with
// no answer counts as one GitHub did not answer.
func Compose(s Snapshot, results map[Compare]CompareResult) *Labels {
	c := composer{state: map[string]FileLabels{}, def: LabelTrunk(), results: results}
	out := &Labels{layers: map[int]LayerLabels{}}

	byRole := map[Role]map[int][]Compare{}
	for _, pc := range s.Compares {
		if byRole[pc.Role] == nil {
			byRole[pc.Role] = map[int][]Compare{}
		}
		list := byRole[pc.Role][pc.Layer]
		if len(list) == 0 || list[len(list)-1] != pc.Compare {
			byRole[pc.Role][pc.Layer] = append(list, pc.Compare)
		}
	}
	first := func(role Role, layer int) (Compare, bool) {
		list := byRole[role][layer]
		if len(list) == 0 {
			return Compare{}, false
		}
		return list[0], true
	}

	for _, L := range s.Layers {
		switch {
		case L.Merged:
			continue // in the trunk, or replayed below as part of a chain
		case L.State != "open":
			if cmp, ok := first(RoleClosed, L.Number); ok {
				c.apply(cmp, LabelUnknown(ReasonClosedUnmerged, L.Number), nil)
			}
			continue
		}

		c.touched = map[string]bool{}
		switch {
		case !L.Readable:
			c.allUnknown(LabelUnknown(L.unreadable, L.unreadableAt))
		case L.probeFailed:
			c.allUnknown(LabelUnknown(ReasonUnreadable, L.Number))
		case len(byRole[RoleChain]) > 0 && L.NeedsRebase:
			c.chain(s, L)
		default:
			if own, ok := first(RoleOwn, L.Number); ok {
				c.apply(own, LabelLayer(L.Number), &L)
			}
		}
		if L.Readable && !L.UpToDate {
			lab := LabelUnknown(ReasonOutOfDate, L.Number, L.below)
			if L.movedBelowAll {
				c.allUnknown(lab)
			} else {
				// Every file that changed below since this layer was built,
				// whether or not this layer touched it: the composed state holds
				// the lower layer's newest version of it, and this head and every
				// head above hold an older one.
				for _, path := range L.MovedBelow {
					c.state[path] = FileLabels{Default: lab}
					c.touched[path] = true
				}
			}
		}
		out.layers[L.Number] = LayerLabels{Default: c.def, Files: c.snapshot(c.touched)}
	}
	out.tip = LayerLabels{Default: c.def, Files: c.snapshot(nil)}
	out.size = sizeOf(out)
	return out
}

type composer struct {
	state   map[string]FileLabels
	def     Label
	results map[Compare]CompareResult
	touched map[string]bool
}

// apply replays one compare's patches with label. layer is set when the compare
// is a layer's own change, so its truncation can be handled.
func (c *composer) apply(cmp Compare, label Label, layer *Layer) {
	r, ok := c.results[cmp]
	if !ok || !r.usable() {
		reason := ReasonUnreadable
		if ok && r.TooLarge {
			reason = ReasonTooLarge
		}
		c.allUnknown(LabelUnknown(reason, label.Number))
		return
	}
	listed := map[string]bool{}
	for _, f := range r.Files {
		listed[f.Path] = true
		if f.PreviousPath != "" {
			listed[f.PreviousPath] = true
		}
		c.applyFile(f, label)
	}
	if r.Truncated && layer != nil {
		// GitHub cut the list: any file not on it may have changed too.
		lab := LabelUnknown(ReasonTooManyFiles, layer.Number)
		for path := range c.state {
			if !listed[path] {
				c.state[path] = FileLabels{Default: lab}
				c.touched[path] = true
			}
		}
		c.def = lab
	}
}

func (c *composer) applyFile(f FilePatch, label Label) {
	if c.touched != nil {
		c.touched[f.Path] = true
	}
	switch f.Status {
	case "removed":
		delete(c.state, f.Path)
		return
	case "renamed":
		if fl, ok := c.state[f.PreviousPath]; ok {
			delete(c.state, f.PreviousPath)
			c.state[f.Path] = fl
		} else {
			c.state[f.Path] = FileLabels{Default: c.def}
		}
		if f.Patch == "" {
			return // a pure rename: its labels move with it
		}
	case "added", "copied":
		c.state[f.Path] = FileLabels{Default: c.def}
	default:
		if _, ok := c.state[f.Path]; !ok {
			c.state[f.Path] = FileLabels{Default: c.def}
		}
	}
	if f.Patch == "" {
		// GitHub sends no patch for a binary or very large file, and sets its
		// change count to 0 when it drops patches, so the count is not trusted.
		c.state[f.Path] = FileLabels{Default: LabelUnknown(ReasonNoPatch, label.Number)}
		return
	}
	next, err := applyPatch(c.state[f.Path], f.Patch, label)
	if err != nil {
		c.state[f.Path] = FileLabels{Default: LabelUnknown(ReasonMalformedPatch, label.Number)}
		return
	}
	c.state[f.Path] = next
}

// chain replays the bottom open layer through the merged layers it still
// carries: each link labelled with the merged layer it ends at, the last with
// the open layer. A link that does not start where the previous one ended
// leaves its files unknown.
func (c *composer) chain(s Snapshot, open Layer) {
	var links []PlannedCompare
	for _, pc := range s.Compares {
		if pc.Role == RoleChain {
			links = append(links, pc)
		}
	}
	for _, link := range links {
		label := LabelAlreadyMerged(link.Layer)
		if link.Layer == open.Number {
			label = LabelLayer(open.Number)
		}
		r, ok := c.results[link.Compare]
		if !ok || !r.usable() {
			c.allUnknown(LabelUnknown(ReasonUnreadable, link.Layer))
			return
		}
		if r.MergeBase != link.Base {
			for _, f := range r.Files {
				c.state[f.Path] = FileLabels{Default: LabelUnknown(ReasonBrokenChain, link.Layer)}
				c.touched[f.Path] = true
			}
			continue
		}
		c.apply(link.Compare, label, nil)
	}
}

// allUnknown makes every file, and the default, unknown.
func (c *composer) allUnknown(lab Label) {
	for path := range c.state {
		c.state[path] = FileLabels{Default: lab}
		if c.touched != nil {
			c.touched[path] = true
		}
	}
	c.def = lab
}

// snapshot copies the labels of the given paths, or of every path when only is
// nil. FileLabels are never changed in place, so the runs can be shared.
func (c *composer) snapshot(only map[string]bool) map[string]FileLabels {
	out := map[string]FileLabels{}
	for path, fl := range c.state {
		if only == nil || only[path] {
			out[path] = fl
		}
	}
	return out
}

func sizeOf(l *Labels) int64 {
	var n int64
	add := func(ll LayerLabels) {
		for path, fl := range ll.Files {
			n += int64(len(path)) + 64 + int64(len(fl.Runs))*48
		}
	}
	for _, ll := range l.layers {
		add(ll)
	}
	add(l.tip)
	return n
}

// Paths returns a LayerLabels' paths in order, for output that must not change
// from one call to the next.
func (ll LayerLabels) Paths() []string {
	paths := make([]string, 0, len(ll.Files))
	for path := range ll.Files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}
