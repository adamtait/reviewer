// SPDX-License-Identifier: MIT

import { describe, expect, it } from 'vitest';

import pullListStacked from '../../../internal/workspace/api/testdata/examples/pull_list_stacked.json';
import type { PullList, PullSummary } from '../api/types';
import { type ListEntry, groupByStack, stackHeading } from './PullList';

function pull(number: number, stack?: { number: number; position: number; size: number }): PullSummary {
  const row: PullSummary = {
    number,
    title: `Pull ${String(number)}`,
    author: 'alice',
    draft: false,
    headSha: String(number).repeat(40).slice(0, 40),
    updatedAt: '2026-11-30T00:00:00Z',
  };
  if (stack) row.stack = { ...stack, trunk: 'main' };
  return row;
}

/** An entry in words: "#12", or "stack 5: #21 #22". */
function shape(entries: ListEntry[]): string[] {
  return entries.map((e) =>
    e.kind === 'pull' ? `#${String(e.pull.number)}` : `stack ${String(e.number)}: ${e.pulls.map((p) => `#${String(p.number)}`).join(' ')}`,
  );
}

function onlyStack(entries: ListEntry[]) {
  const [entry] = entries;
  if (entry?.kind !== 'stack') throw new Error('want one stack entry');
  return entry;
}

describe('grouping the list by stack', () => {
  it('leaves a list with no stacks exactly as it was', () => {
    const pulls = [pull(9), pull(4), pull(7)];
    expect(groupByStack(pulls)).toEqual(pulls.map((p) => ({ kind: 'pull', pull: p })));
  });

  it('puts a stack’s pull requests together, bottom to top', () => {
    // Newest first, as the service sends it: the top layer was updated last.
    const pulls = [pull(23, { number: 5, position: 3, size: 3 }), pull(21, { number: 5, position: 1, size: 3 }), pull(22, { number: 5, position: 2, size: 3 })];
    expect(shape(groupByStack(pulls))).toEqual(['stack 5: #21 #22 #23']);
  });

  it('puts the stack where its most recently updated pull request was, among the others', () => {
    const pulls = [
      pull(40),
      pull(22, { number: 5, position: 2, size: 2 }),
      pull(30),
      pull(61, { number: 8, position: 1, size: 2 }),
      pull(21, { number: 5, position: 1, size: 2 }),
      pull(62, { number: 8, position: 2, size: 2 }),
      pull(10),
    ];
    expect(shape(groupByStack(pulls))).toEqual(['#40', 'stack 5: #21 #22', '#30', 'stack 8: #61 #62', '#10']);
  });

  it('keeps a stack that is only partly listed, and says how much is listed', () => {
    // #21 is merged and #23 is not listed: two of four layers are here.
    const entry = onlyStack(groupByStack([pull(24, { number: 5, position: 4, size: 4 }), pull(22, { number: 5, position: 2, size: 4 })]));
    expect(entry.pulls.map((p) => p.stack.position)).toEqual([2, 4]);
    expect(stackHeading(entry, false)).toBe('Stack 5 into main, 2 listed of 4 layers');
  });

  it('says when the list was cut, since a missing layer may then be open', () => {
    const entry = onlyStack(groupByStack([pull(22, { number: 5, position: 2, size: 4 })]));
    expect(stackHeading(entry, true)).toBe('Stack 5 into main, 1 listed of 4 layers. The list is cut, so this stack may have more open layers');
  });

  it('does not say a fully listed stack may have more, even on a cut list', () => {
    const entry = onlyStack(groupByStack([pull(22, { number: 5, position: 2, size: 2 }), pull(21, { number: 5, position: 1, size: 2 })]));
    expect(stackHeading(entry, true)).toBe('Stack 5 into main, 2 listed of 2 layers');
  });

  it('groups the recorded list from the service', () => {
    const list: PullList = pullListStacked;
    const entry = onlyStack(groupByStack(list.pulls));
    expect(entry.pulls.map((p) => p.number)).toEqual([21, 22]);
    expect(stackHeading(entry, list.truncated)).toBe('Stack 5 into main, 2 listed of 2 layers');
  });
});
