// SPDX-License-Identifier: MIT

import { afterEach, describe, expect, it, vi } from 'vitest';

import stackView from '../../../internal/workspace/api/testdata/examples/stack_view.json';
import pullViewStacked from '../../../internal/workspace/api/testdata/examples/pull_view_stacked.json';
import type { PullView, StackView } from '../api/types';
import {
  describeLayers,
  movedLayers,
  neighbours,
  noticeText,
  pageCheck,
  reachText,
  readSnapshot,
  settleSnapshot,
  snapshotForPull,
  type StackNotice,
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

/** A stack of open layers #21 to #2N, built from the recorded one, each up to date. */
function stackOf(numbers: number[]): StackView {
  const [first] = snapshot.layers;
  if (!first) throw new Error('the recorded stack has no layers');
  const layers = numbers.map((number, i) => ({
    ...first,
    number,
    title: `Layer ${String(number)}`,
    headSha: String(number).repeat(20).slice(0, 40),
    layerBaseSha: i === 0 ? (snapshot.trunkMergeBase ?? 'a'.repeat(40)) : String(numbers[i - 1]).repeat(20).slice(0, 40),
  }));
  return { ...snapshot, layers, tip: layers.at(-1)?.headSha ?? '' };
}

describe('a layer’s neighbours', () => {
  const view = stackOf([21, 22, 23]);

  it('are the layers either side, with the position counted from 1 at the bottom', () => {
    const middle = neighbours(view, 22);
    expect(middle?.prev?.number).toBe(21);
    expect(middle?.next?.number).toBe(23);
    expect([middle?.position, middle?.size]).toEqual([2, 3]);
  });

  it('stop at either end', () => {
    expect(neighbours(view, 21)?.prev).toBeUndefined();
    expect(neighbours(view, 23)?.next).toBeUndefined();
  });

  it('include merged layers, whose pages exist', () => {
    const layers = view.layers.map((l) => (l.number === 21 ? { ...l, state: 'closed', merged: true } : l));
    expect(neighbours({ ...view, layers }, 22)?.prev?.number).toBe(21);
  });

  it('are null for a layer the snapshot does not hold', () => {
    expect(neighbours(view, 99)).toBeNull();
  });
});

describe('how far a layer’s page reaches', () => {
  const view = stackOf([21, 22, 23, 24]);
  const stale = (numbers: number[]) => ({
    ...view,
    layers: view.layers.map((l) => (numbers.includes(l.number) ? { ...l, upToDate: false } : l)),
  });

  it('below the tip: definitions down, references and questions up through the tip', () => {
    const text = reachText(view, 22, null, true);
    expect(text).toContain('Definitions reach this layer and the layers below it.');
    expect(text).toContain('References and questions also reach the layers above, #23 to #24, through the stack tip');
    expect(text).toContain('References from removed lines, or to a name local to one file, do not look above this layer.');
    expect(text).toContain('Your conversation follows you between the layers of this stack.');
  });

  it('never names questions without an assistant', () => {
    const notices: (StackNotice | null)[] = [null, { kind: 'changed', moved: [], reloadPage: false }, { kind: 'rateLimited', seconds: 5 }];
    for (const notice of notices) {
      for (const at of [22, 24]) expect(reachText(view, at, notice, false)).not.toMatch(/question|conversation/i);
    }
    expect(reachText(view, 22, null, false)).toContain('References also reach the layers above');
  });

  it('on the tip: every open layer', () => {
    expect(reachText(view, 24, null, true)).toBe(
      'This layer is the stack tip: definitions, references and questions see every open layer. ' +
        'Your conversation follows you between the layers of this stack.',
    );
    expect(reachText(view, 24, null, false)).toBe('This layer is the stack tip: definitions and references see every open layer.');
  });

  it('counts only open layers above as reached', () => {
    const layers = view.layers.map((l) => (l.number === 24 ? { ...l, state: 'closed' } : l));
    const closedTop = { ...view, layers, tip: view.layers[2]?.headSha ?? '' };
    expect(reachText(closedTop, 23, null, false)).toContain('This layer is the stack tip');
  });

  it('warns when a layer above is out of date with the one below it', () => {
    expect(reachText(stale([24]), 22, null, true)).toContain("#24 is out of date with #23 below it, so the tip may lack #23's newest code.");
  });

  it('warns on the tip too, when the tip or a layer below it is out of date', () => {
    expect(reachText(stale([24]), 24, null, true)).toContain("#24 is out of date with #23 below it, so the tip may lack #23's newest code.");
    expect(reachText(stale([22]), 24, null, true)).toContain("#22 is out of date with #21 below it, so the tip may lack #21's newest code.");
    expect(reachText(stale([22]), 23, null, true)).toContain('#22 is out of date with #21');
  });

  it('names several out-of-date layers together', () => {
    expect(reachText(stale([22, 24]), 21, null, true)).toContain(
      "#22 and #24 are out of date with the layers below them, so the tip may lack #21 and #23's newest code.",
    );
  });

  it('pauses once the stack changed, saying what to reload', () => {
    expect(reachText(view, 22, { kind: 'changed', moved: [23], reloadPage: false }, true)).toBe(
      'References across the stack and questions are paused until you reload the stack.',
    );
    expect(reachText(view, 22, { kind: 'changed', moved: [22], reloadPage: true }, true)).toBe(
      'References across the stack and questions are paused until you reload the page.',
    );
  });

  it('may fail while GitHub cannot be read', () => {
    const want = 'References across the stack and questions may fail until GitHub can be read again.';
    expect(reachText(view, 22, { kind: 'rateLimited', seconds: 30 }, true)).toBe(want);
    expect(reachText(view, 22, { kind: 'failed', message: 'GitHub could not be asked' }, true)).toBe(want);
  });

  it('a merged, closed or unreadable layer: its own commits, never the tip', () => {
    const at21 = (change: Partial<StackView['layers'][number]>) => ({
      ...view,
      layers: view.layers.map((l) => (l.number === 21 ? { ...l, ...change } : l)),
    });
    for (const change of [{ state: 'closed', merged: true }, { state: 'closed' }, { readable: false }]) {
      const text = reachText(at21(change), 21, null, true);
      expect(text).toBe("Definitions, references and questions here stay at this layer's own commits, not the stack tip.");
    }
    expect(reachText(at21({ state: 'closed', merged: true }), 21, null, false)).toBe(
      "Definitions and references here stay at this layer's own commits, not the stack tip.",
    );
  });

  it('a merged layer after the stack changed: questions pause with the rest of the page', () => {
    const layers = view.layers.map((l) => (l.number === 21 ? { ...l, state: 'closed', merged: true } : l));
    const merged = { ...view, layers };
    expect(reachText(merged, 21, { kind: 'changed', moved: [23], reloadPage: false }, true)).toBe(
      "Definitions and references here stay at this layer's own commits, not the stack tip; questions are paused until you reload the stack.",
    );
    expect(reachText(merged, 21, { kind: 'changed', moved: [21], reloadPage: true }, true)).toBe(
      "Definitions and references here stay at this layer's own commits, not the stack tip; questions are paused until you reload the page.",
    );
    expect(reachText(merged, 21, { kind: 'changed', moved: [23], reloadPage: false }, false)).toBe(
      "Definitions and references here stay at this layer's own commits, not the stack tip.",
    );
  });

  it('says nothing for a layer the snapshot does not hold', () => {
    expect(reachText(view, 99, null, true)).toBe('');
  });
});
