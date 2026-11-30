// SPDX-License-Identifier: MIT

import { afterEach, describe, expect, it, vi } from 'vitest';

import stackView from '../../../internal/workspace/api/testdata/examples/stack_view.json';
import pullViewStacked from '../../../internal/workspace/api/testdata/examples/pull_view_stacked.json';
import type { PullView, StackView } from '../api/types';
import {
  describeLayers,
  movedLayers,
  noticeText,
  pageCheck,
  readSnapshot,
  settleSnapshot,
  snapshotForPull,
  whileVisible,
  writeSnapshot,
} from './stack';

const snapshot = stackView as StackView;
const pull = pullViewStacked as PullView;

afterEach(() => {
  sessionStorage.clear();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('the tab’s snapshot', () => {
  it('is kept per stack, and found by a layer’s number', () => {
    writeSnapshot('example', 'alpha', snapshot);
    expect(readSnapshot('example', 'alpha', 5)).toEqual(snapshot);
    expect(readSnapshot('example', 'alpha', 6)).toBeNull();
    expect(readSnapshot('example', 'beta', 5)).toBeNull();
    expect(snapshotForPull('example', 'alpha', 22)?.identity).toBe(snapshot.identity);
    expect(snapshotForPull('example', 'alpha', 99)).toBeNull();
  });

  it('is replaced by a newer one of the same stack', () => {
    writeSnapshot('example', 'alpha', snapshot);
    writeSnapshot('example', 'alpha', { ...snapshot, identity: 'b'.repeat(64) });
    expect(readSnapshot('example', 'alpha', 5)?.identity).toBe('b'.repeat(64));
  });

  it('is ignored when it is not one', () => {
    sessionStorage.setItem('review-workspace:stack:example/alpha#5', '{"layers": 3}');
    expect(readSnapshot('example', 'alpha', 5)).toBeNull();
  });
});

describe('the page check', () => {
  it('matches the pull request view it was recorded with', () => {
    expect(pageCheck(snapshot, pull)).toBe('match');
  });

  it('does not match when GitHub moved between the two reads', () => {
    expect(pageCheck(snapshot, { ...pull, headSha: 'f'.repeat(40) })).toBe('mismatch');
    expect(pageCheck(snapshot, { ...pull, mergeBaseSha: 'f'.repeat(40) })).toBe('mismatch');
  });

  it('leaves a merged layer unchecked', () => {
    const merged = { ...snapshot, layers: snapshot.layers.map((l) => (l.number === 22 ? { ...l, state: 'closed', merged: true } : l)) };
    expect(pageCheck(merged, { ...pull, headSha: 'f'.repeat(40) })).toBe('unchecked');
  });
});

describe('settling the snapshot for a page', () => {
  const stale = { ...snapshot, layers: snapshot.layers.map((l) => ({ ...l, headSha: 'f'.repeat(40) })) };

  it('reuses the tab’s snapshot when it matches', async () => {
    const load = vi.fn(() => Promise.resolve(snapshot));
    expect(await settleSnapshot(pull, snapshot, load)).toEqual({ snapshot, stale: false });
    expect(load).not.toHaveBeenCalled();
  });

  it('takes a new one once on a mismatch, and is content if that matches', async () => {
    const load = vi.fn(() => Promise.resolve(snapshot));
    expect(await settleSnapshot(pull, stale, load)).toEqual({ snapshot, stale: false });
    expect(load).toHaveBeenCalledTimes(1);
  });

  it('says the page is stale after two mismatches, and does not try a third time', async () => {
    const load = vi.fn(() => Promise.resolve(stale));
    expect((await settleSnapshot(pull, null, load)).stale).toBe(true);
    expect(load).toHaveBeenCalledTimes(2);
  });

  it('does not check a merged layer', async () => {
    const merged: StackView = {
      ...stale,
      layers: stale.layers.map((l) => {
        const closed = { ...l, state: 'closed', merged: true };
        delete closed.layerBaseSha;
        return closed;
      }),
    };
    const load = vi.fn(() => Promise.resolve(merged));
    expect((await settleSnapshot(pull, merged, load)).stale).toBe(false);
    expect(load).not.toHaveBeenCalled();
  });
});

describe('the layers that moved', () => {
  it('are those whose head or state changed, added or gone', () => {
    const now = [
      { number: 21, state: 'open', baseRef: 'main', headSha: snapshot.layers[0]?.headSha ?? '' },
      { number: 22, state: 'open', baseRef: 'orders', headSha: 'f'.repeat(40) },
      { number: 23, state: 'open', baseRef: 'pricing', headSha: 'e'.repeat(40) },
    ];
    expect(movedLayers(snapshot, now)).toEqual([22, 23]);
    expect(movedLayers(snapshot, now.slice(0, 1))).toEqual([22]);
  });

  it('are named in a sentence, neighbours as ranges', () => {
    const order = [101, 102, 103, 104, 105, 106, 107];
    expect(describeLayers([102, 104, 105, 106, 107], order)).toBe('#102 and #104 to #107');
    expect(describeLayers([107, 101, 103], order)).toBe('#101, #103 and #107');
    expect(describeLayers([103], order)).toBe('#103');
    expect(noticeText({ kind: 'changed', moved: [102, 104, 105, 106, 107], reloadPage: false }, order)).toBe(
      'This stack changed on GitHub: #102 and #104 to #107 moved. Labels, references across the stack and questions are paused until you reload the stack.',
    );
  });
});

describe('the minute check', () => {
  it('runs while the page is visible and stops while it is hidden', () => {
    vi.useFakeTimers();
    let visibility: DocumentVisibilityState = 'visible';
    vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => visibility);
    const check = vi.fn();
    const stop = whileVisible(check, 60_000);
    vi.advanceTimersByTime(120_000);
    expect(check).toHaveBeenCalledTimes(2);

    visibility = 'hidden';
    document.dispatchEvent(new Event('visibilitychange'));
    vi.advanceTimersByTime(300_000);
    expect(check).toHaveBeenCalledTimes(2);

    visibility = 'visible';
    document.dispatchEvent(new Event('visibilitychange'));
    vi.advanceTimersByTime(60_000);
    expect(check).toHaveBeenCalledTimes(3);

    stop();
    vi.advanceTimersByTime(300_000);
    expect(check).toHaveBeenCalledTimes(3);
  });
});
