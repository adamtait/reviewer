// SPDX-License-Identifier: MIT

// The stack a pull request is in, as the reader's tab holds it.
//
// The tab keeps one snapshot per stack in session storage, so moving between
// layers reuses it and a new tab takes a new one (docs/designs/pr-stacks.md,
// "What the browser keeps"). Every stack-wide request names the snapshot by its
// identity, and the service answers "stack changed" once GitHub's stack is no
// longer it. While the tab is visible the page asks every minute, so a reader
// who is only reading learns of a change too.

import { useCallback, useEffect, useRef, useState } from 'react';

import { ApiFailure, RateLimited, StackChanged, api } from '../api/client';
import type { LayerLabels, PullView, StackLayerState, StackView } from '../api/types';

const prefix = 'review-workspace:stack:';

function key(owner: string, repo: string, number: number): string {
  return `${prefix}${owner}/${repo}#${String(number)}`;
}

function isSnapshot(value: unknown): value is StackView {
  if (value === null || typeof value !== 'object') return false;
  const v = value as Partial<StackView>;
  return typeof v.number === 'number' && typeof v.identity === 'string' && Array.isArray(v.layers);
}

/** The tab's snapshot of a stack, or null. */
export function readSnapshot(owner: string, repo: string, number: number): StackView | null {
  try {
    const kept = sessionStorage.getItem(key(owner, repo, number));
    if (kept === null) return null;
    const parsed: unknown = JSON.parse(kept);
    return isSnapshot(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

/** Keeps a snapshot for the tab, replacing any earlier one of the same stack. */
export function writeSnapshot(owner: string, repo: string, snapshot: StackView): void {
  try {
    sessionStorage.setItem(key(owner, repo, snapshot.number), JSON.stringify(snapshot));
  } catch {
    // Storage full or off: the page still has it while it is open.
  }
}

/** The tab's snapshot of the stack a pull request is a layer of, found by the pull request's number. */
export function snapshotForPull(owner: string, repo: string, pull: number): StackView | null {
  try {
    const start = `${prefix}${owner}/${repo}#`;
    for (let i = 0; i < sessionStorage.length; i++) {
      const name = sessionStorage.key(i);
      if (!name?.startsWith(start)) continue;
      const snapshot = readSnapshot(owner, repo, Number(name.slice(start.length)));
      if (snapshot?.layers.some((l) => l.number === pull)) return snapshot;
    }
  } catch {
    // Storage off.
  }
  return null;
}

/**
 * The page check: whether the snapshot measures this layer from where the
 * pull request view does. Both read the base branch's current tip, so they
 * agree unless GitHub moved between the two reads. Merged, closed and
 * unreadable layers have no layer base commit and are not checked.
 */
export function pageCheck(snapshot: StackView, pull: PullView): 'match' | 'mismatch' | 'unchecked' {
  const layer = snapshot.layers.find((l) => l.number === pull.number);
  if (!layer) return 'mismatch';
  if (layer.state !== 'open' || !layer.readable || !layer.layerBaseSha) return 'unchecked';
  return layer.headSha === pull.headSha && layer.layerBaseSha === pull.mergeBaseSha ? 'match' : 'mismatch';
}

/**
 * Takes the snapshot for a layer's page: the tab's, or a new one. On a
 * mismatch with the pull request view it takes a new one once; if they still
 * differ, the pull request view is the older read, and the page must say the
 * stack changed and offer to reload the page.
 */
export async function settleSnapshot(
  pull: PullView,
  kept: StackView | null,
  load: () => Promise<StackView>,
): Promise<{ snapshot: StackView; stale: boolean }> {
  let snapshot = kept ?? (await load());
  if (pageCheck(snapshot, pull) !== 'mismatch') return { snapshot, stale: false };
  snapshot = await load();
  return { snapshot, stale: pageCheck(snapshot, pull) === 'mismatch' };
}

/** The layers that moved: GitHub's now against the snapshot's, in GitHub's order, with any added or removed. */
export function movedLayers(snapshot: StackView, now: readonly StackLayerState[]): number[] {
  const before = new Map(snapshot.layers.map((l) => [l.number, l]));
  const moved: number[] = [];
  for (const layer of now) {
    const was = before.get(layer.number);
    if (!was || was.headSha !== layer.headSha || was.state !== layer.state) moved.push(layer.number);
    before.delete(layer.number);
  }
  moved.push(...before.keys());
  return moved;
}

/**
 * Names layers in a sentence, runs of neighbours as ranges: "#102 and #104
 * to #107". order is the stack's layers bottom to top.
 */
export function describeLayers(moved: readonly number[], order: readonly number[]): string {
  const position = new Map(order.map((n, i) => [n, i]));
  const sorted = [...moved].sort((a, b) => (position.get(a) ?? Infinity) - (position.get(b) ?? Infinity));
  const runs: number[][] = [];
  for (const n of sorted) {
    const last = runs.at(-1);
    const p = position.get(n);
    const prev = last?.at(-1);
    if (last && p !== undefined && prev !== undefined && position.get(prev) === p - 1) last.push(n);
    else runs.push([n]);
  }
  const parts = runs.map((run) => (run.length === 1 ? `#${String(run[0])}` : `#${String(run[0])} to #${String(run.at(-1))}`));
  if (parts.length <= 1) return parts.join('');
  return `${parts.slice(0, -1).join(', ')} and ${String(parts.at(-1))}`;
}

/** How often a visible page asks whether its snapshot is current. */
export const checkEvery = 60_000;

/**
 * Calls check every period while the page is visible, and not while it is
 * hidden. Returns the function that stops it.
 */
export function whileVisible(check: () => void, every = checkEvery): () => void {
  let timer: ReturnType<typeof setInterval> | undefined;
  const start = () => {
    if (timer === undefined) timer = setInterval(check, every);
  };
  const stop = () => {
    if (timer !== undefined) clearInterval(timer);
    timer = undefined;
  };
  const onChange = () => {
    if (document.visibilityState === 'visible') start();
    else stop();
  };
  onChange();
  document.addEventListener('visibilitychange', onChange);
  return () => {
    stop();
    document.removeEventListener('visibilitychange', onChange);
  };
}

/** What the page tells the reader about the stack, above the strip. */
export type StackNotice =
  | { kind: 'changed'; moved: number[]; reloadPage: boolean }
  | { kind: 'rateLimited'; seconds: number }
  | { kind: 'failed'; message: string };

export type StackState =
  | { phase: 'none' }
  | { phase: 'unavailable'; reason: string }
  | { phase: 'loading' }
  | { phase: 'ready'; snapshot: StackView; notice: StackNotice | null };

function noticeFor(error: unknown, snapshot: StackView | null): StackNotice {
  if (error instanceof StackChanged) {
    return { kind: 'changed', moved: snapshot ? movedLayers(snapshot, error.layers) : [], reloadPage: false };
  }
  if (error instanceof RateLimited) return { kind: 'rateLimited', seconds: error.retryAfterSeconds };
  return { kind: 'failed', message: error instanceof ApiFailure ? error.message : 'The stack could not be read.' };
}

/**
 * The stack for a layer's page or a file opened from one. pull is the pull
 * request view, or null while it loads. reload takes a new snapshot without
 * leaving the page; markChanged is for a commit of the snapshot that GitHub no
 * longer serves, which means the stack changed.
 */
export function useStack(owner: string, repo: string, pull: PullView | null) {
  const [state, setState] = useState<StackState>({ phase: 'none' });
  const snapshotRef = useRef<StackView | null>(null);
  const number = pull?.stack?.number;

  const take = useCallback(
    (snapshot: StackView, notice: StackNotice | null) => {
      snapshotRef.current = snapshot;
      writeSnapshot(owner, repo, snapshot);
      setState({ phase: 'ready', snapshot, notice });
    },
    [owner, repo],
  );

  useEffect(() => {
    if (!pull) return;
    if (pull.stackUnavailable) {
      setState({ phase: 'unavailable', reason: pull.stackUnavailable.reason });
      return;
    }
    if (!pull.stack) {
      setState({ phase: 'none' });
      return;
    }
    const stackNumber = pull.stack.number;
    const controller = new AbortController();
    setState({ phase: 'loading' });
    settleSnapshot(pull, readSnapshot(owner, repo, stackNumber), () => api.stack(owner, repo, stackNumber, controller.signal))
      .then(({ snapshot, stale }) => {
        if (controller.signal.aborted) return;
        take(snapshot, stale ? { kind: 'changed', moved: [pull.number], reloadPage: true } : null);
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return;
        const kept = readSnapshot(owner, repo, stackNumber);
        if (kept) setState({ phase: 'ready', snapshot: kept, notice: noticeFor(error, kept) });
        else setState({ phase: 'unavailable', reason: noticeText(noticeFor(error, null), []) });
      });
    return () => {
      controller.abort();
    };
  }, [owner, repo, pull, take]);

  // Ask every minute while visible, until the page has said the stack changed.
  const paused = state.phase === 'ready' && state.notice?.kind === 'changed';
  const identity = state.phase === 'ready' ? state.snapshot.identity : undefined;
  useEffect(() => {
    if (number === undefined || identity === undefined || paused) return;
    const controller = new AbortController();
    const stop = whileVisible(() => {
      api.stackCheck(owner, repo, { number, identity }, controller.signal).then(
        () => {
          setState((s) => (s.phase === 'ready' && s.notice?.kind === 'rateLimited' ? { ...s, notice: null } : s));
        },
        (error: unknown) => {
          if (controller.signal.aborted) return;
          setState((s) => (s.phase === 'ready' ? { ...s, notice: noticeFor(error, s.snapshot) } : s));
        },
      );
    });
    return () => {
      stop();
      controller.abort();
    };
  }, [owner, repo, number, identity, paused]);

  const reload = useCallback(() => {
    if (number === undefined) return;
    api.stack(owner, repo, number).then(
      (snapshot) => {
        take(snapshot, null);
      },
      (error: unknown) => {
        setState((s) => (s.phase === 'ready' ? { ...s, notice: noticeFor(error, s.snapshot) } : s));
      },
    );
  }, [owner, repo, number, take]);

  const markChanged = useCallback(() => {
    setState((s) => (s.phase === 'ready' ? { ...s, notice: { kind: 'changed', moved: [], reloadPage: false } } : s));
  }, []);

  /** A stack-wide request's failure, shown as the stack notice. */
  const report = useCallback((error: unknown) => {
    setState((s) => (s.phase === 'ready' ? { ...s, notice: noticeFor(error, s.snapshot) } : s));
  }, []);

  return { state, reload, markChanged, report };
}

export type LabelsState = { phase: 'none' } | { phase: 'loading' } | { phase: 'ready'; labels: LayerLabels };

/**
 * The labels of one layer of the tab's snapshot, for that layer's page. A
 * merged or closed layer has none. Asked again for each new snapshot; a
 * failure goes to the stack notice through report.
 */
export function useLayerLabels(owner: string, repo: string, stack: StackState, layer: number, report: (error: unknown) => void): LabelsState {
  const [state, setState] = useState<LabelsState>({ phase: 'none' });
  const snapshot = stack.phase === 'ready' ? stack.snapshot : null;
  const open = snapshot?.layers.find((l) => l.number === layer)?.state === 'open';
  const number = snapshot?.number;
  const identity = snapshot?.identity;
  useEffect(() => {
    if (number === undefined || identity === undefined || !open) {
      setState({ phase: stack.phase === 'loading' ? 'loading' : 'none' });
      return;
    }
    const controller = new AbortController();
    setState({ phase: 'loading' });
    api.stackLabels(owner, repo, { number, identity }, layer, controller.signal).then(
      (labels) => {
        setState({ phase: 'ready', labels });
      },
      (error: unknown) => {
        if (controller.signal.aborted) return;
        setState({ phase: 'none' });
        report(error);
      },
    );
    return () => {
      controller.abort();
    };
  }, [owner, repo, number, identity, open, layer, report, stack.phase]);
  return state;
}

/** The notice in words. order is the stack's layers bottom to top. */
export function noticeText(notice: StackNotice, order: readonly number[]): string {
  switch (notice.kind) {
    case 'changed': {
      const which = notice.moved.length > 0 ? ` ${describeLayers(notice.moved, order)} moved.` : '';
      return notice.reloadPage
        ? `This stack changed on GitHub while the page was loading.${which} Reload the page to see it as it is now.`
        : `This stack changed on GitHub:${which} Labels, references across the stack and questions are paused until you reload the stack.`;
    }
    case 'rateLimited':
      return `GitHub's rate limit for your token is reached. The stack can be read again in ${String(notice.seconds)} seconds.`;
    case 'failed':
      return notice.message;
  }
}
