// SPDX-License-Identifier: MIT

// Layer labels: which layer of the stack each line on a layer's page came
// from (docs/designs/pr-stacks.md, "Layer labels"). The service composes them;
// this file turns them into what the gutter shows.

import type { FileLabels, LabelValue, LayerLabels } from '../api/types';

/** What the gutter shows for one line. */
export interface GutterLabel {
  text: string;
  /** current: this layer; other: another open layer; muted: trunk or merged; unknown. */
  tone: 'current' | 'other' | 'muted' | 'unknown';
  /** A sentence for hover and focus, where the text alone does not say enough. */
  title?: string;
}

/** Where a gutter gets its labels: one per line of the head, counted from 0. */
export type GutterSource = (line: number) => GutterLabel;

/** The gutter before labels arrive. */
export const loadingGutter: GutterSource = () => ({ text: 'labels loading', tone: 'muted' });

const layers = (numbers: readonly number[] | undefined) => (numbers ?? []).map((n) => `#${String(n)}`);

/** Why a line's layer is not known, as a sentence. */
export function reasonSentence(value: LabelValue): string {
  const [first, second] = layers(value.layers);
  const which = first ?? 'a layer';
  switch (value.reason) {
    case 'out_of_date':
      return `${which} is out of date with ${second ?? 'the layer below'}, which changed this file since.`;
    case 'no_patch':
      return `GitHub sent no patch for this file in ${which}.`;
    case 'too_many_files':
      return `${which} changes more files than GitHub's compare lists.`;
    case 'too_large':
      return `${which}'s change is too large for GitHub's compare.`;
    case 'malformed_patch':
      return `GitHub's patch for this file in ${which} could not be read.`;
    case 'unreadable':
      return `GitHub did not answer for ${which}.`;
    case 'closed_unmerged':
      return `${which} was closed without merging.`;
    case 'broken_chain':
      return `The history of ${which} could not be followed from the trunk.`;
    default:
      return 'Which layer this line came from is not known.';
  }
}

/** A label as the gutter shows it, on the page of layer `current`. */
export function gutterLabel(value: LabelValue, current: number): GutterLabel {
  switch (value.kind) {
    case 'layer':
      return value.number === current
        ? { text: `#${String(value.number)}`, tone: 'current', title: 'Changed in this pull request' }
        : { text: `#${String(value.number)}`, tone: 'other', title: `Changed in #${String(value.number)}, another layer of this stack` };
    case 'already_merged':
      return {
        text: `already merged #${String(value.number)}`,
        tone: 'muted',
        title: `Changed in #${String(value.number)}, which is merged; this layer still carries it until it is rebased`,
      };
    case 'trunk':
      return { text: 'trunk', tone: 'muted', title: 'Unchanged since the trunk' };
    default:
      return { text: '?', tone: 'unknown', title: reasonSentence(value) };
  }
}

/** A line's label: its run's, else its file's default, else the layer's. `line` counts from 0. */
export function labelAt(labels: LayerLabels, file: FileLabels | undefined, line: number): LabelValue {
  if (!file) return labels.default;
  for (const run of file.runs) {
    if (line < run.startLine) break;
    if (line < run.endLine) return run.label;
  }
  return file.default;
}

/** The gutter for one file of a layer's page. */
export function gutterFor(labels: LayerLabels, path: string, current: number): GutterSource {
  const file = labels.files.find((f) => f.path === path);
  return (line) => gutterLabel(labelAt(labels, file, line), current);
}

/**
 * The layers a file's lines all come from when every one is already merged,
 * or null. Such a file is in this layer only because the layer still needs a
 * rebase, and is folded under that notice.
 */
export function allAlreadyMerged(labels: LayerLabels, path: string): number[] | null {
  const file = labels.files.find((f) => f.path === path);
  if (!file) return null;
  const values = [file.default, ...file.runs.map((r) => r.label)];
  if (!values.every((v) => v.kind === 'already_merged')) return null;
  return [...new Set(values.map((v) => v.number ?? 0))].sort((a, b) => a - b);
}
