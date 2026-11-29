// SPDX-License-Identifier: MIT

import { describe, expect, it } from 'vitest';

import stackLabels from '../../../internal/workspace/api/testdata/examples/stack_labels.json';
import type { LayerLabels } from '../api/types';
import { allAlreadyMerged, gutterFor, gutterLabel, labelAt, reasonSentence } from './labels';

const recorded = stackLabels as LayerLabels;

describe('the gutter', () => {
  it('shows this layer plainly and another layer highlighted', () => {
    expect(gutterLabel({ kind: 'layer', number: 22 }, 22)).toMatchObject({ text: '#22', tone: 'current' });
    expect(gutterLabel({ kind: 'layer', number: 21 }, 22)).toMatchObject({ text: '#21', tone: 'other' });
  });

  it('mutes the trunk and merged layers', () => {
    expect(gutterLabel({ kind: 'trunk' }, 22)).toMatchObject({ text: 'trunk', tone: 'muted' });
    expect(gutterLabel({ kind: 'already_merged', number: 14 }, 22)).toMatchObject({ text: 'already merged #14', tone: 'muted' });
  });

  it('shows an unknown line as "?" with the reason as a sentence', () => {
    const label = gutterLabel({ kind: 'unknown', reason: 'out_of_date', layers: [26, 25] }, 26);
    expect(label).toMatchObject({ text: '?', tone: 'unknown' });
    expect(label.title).toBe('#26 is out of date with #25, which changed this file since.');
  });

  it('has a sentence for every reason the service sends', () => {
    for (const reason of ['out_of_date', 'no_patch', 'too_many_files', 'too_large', 'malformed_patch', 'unreadable', 'closed_unmerged', 'broken_chain']) {
      const sentence = reasonSentence({ kind: 'unknown', reason, layers: [7] });
      expect(sentence, reason).toContain('#7');
      expect(sentence).not.toContain('not known');
    }
  });
});

describe('a line’s label', () => {
  const labels: LayerLabels = {
    default: { kind: 'trunk' },
    files: [
      {
        path: 'a.ts',
        default: { kind: 'trunk' },
        runs: [
          { startLine: 2, endLine: 4, label: { kind: 'layer', number: 21 } },
          { startLine: 6, endLine: 7, label: { kind: 'layer', number: 22 } },
        ],
      },
      { path: 'b.ts', default: { kind: 'unknown', reason: 'no_patch', layers: [21] }, runs: [] },
    ],
  };

  it('is its run’s, else its file’s default, else the layer’s', () => {
    expect([0, 1, 2, 3, 4, 5, 6, 7].map((n) => labelAt(labels, labels.files[0], n).number ?? 0)).toEqual([0, 0, 21, 21, 0, 0, 22, 0]);
    expect(labelAt(labels, labels.files[1], 3).kind).toBe('unknown');
    expect(labelAt(labels, undefined, 3).kind).toBe('trunk');
  });

  it('is never empty once labels arrive', () => {
    const gutter = gutterFor(recorded, 'src/pricing.ts', 22);
    for (let n = 0; n < 50; n++) expect(gutter(n).text).not.toBe('');
    expect(gutter(0)).toMatchObject({ text: '#22', tone: 'current' });
    expect(gutter(1)).toMatchObject({ text: 'trunk' });
  });
});

describe('a file whose lines are all already merged', () => {
  it('is found, with the layers it came from', () => {
    const labels: LayerLabels = {
      default: { kind: 'trunk' },
      files: [
        { path: 'config.ts', default: { kind: 'already_merged', number: 14 }, runs: [{ startLine: 0, endLine: 1, label: { kind: 'already_merged', number: 13 } }] },
        { path: 'feature.ts', default: { kind: 'trunk' }, runs: [{ startLine: 0, endLine: 9, label: { kind: 'layer', number: 15 } }] },
      ],
    };
    expect(allAlreadyMerged(labels, 'config.ts')).toEqual([13, 14]);
    expect(allAlreadyMerged(labels, 'feature.ts')).toBeNull();
    expect(allAlreadyMerged(labels, 'missing.ts')).toBeNull();
  });
});
