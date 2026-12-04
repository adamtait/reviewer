// SPDX-License-Identifier: MIT

import { useEffect, useRef } from 'react';

import type { StackLayer } from '../api/types';
import { type StackNotice, type StackState, neighbours, noticeText } from '../nav/stack';
import { href } from '../router';
import { Link } from './Link';

export interface StackStripProps {
  owner: string;
  repo: string;
  /** The pull request this page is about. */
  current: number;
  state: StackState;
  /** The current pull request on GitHub, from which the other layers' addresses are built. */
  webUrl: string;
  /** Takes a new snapshot without leaving the page. */
  onReload: () => void;
  /**
   * How far definitions, references and questions reach from here, for the
   * line under the strip. Only a layer's own page gives it: the code view's
   * definitions and references stay at the commit it shows, so the line
   * would say too much there.
   */
  reach?: string | undefined;
}

/** A pull request's address on GitHub, beside the current one's. */
function siblingUrl(webUrl: string, number: number): string {
  return webUrl.replace(/\/pull\/\d+$/, `/pull/${String(number)}`);
}

/** What a layer's entry says about it, beside its number. */
function states(layer: StackLayer): string[] {
  const out: string[] = [];
  if (layer.draft) out.push('Draft');
  if (layer.merged) out.push('Already merged');
  else if (layer.state !== 'open') out.push('Closed without merging');
  else if (!layer.readable) out.push('Not read from GitHub');
  else if (!layer.upToDate) out.push('Out of date');
  return out;
}

/**
 * The stack a layer's page is in: every layer bottom to top, the current one
 * marked, each a link to its own page (docs/designs/pr-stacks.md, "A layer's
 * page"). Arrows either side of "2 of 7" step to the layers below and above,
 * as { and } do. The list of layers scrolls sideways within itself, so a long
 * stack never makes a narrow page scroll, and the arrows stay put.
 */
export function StackStrip({ owner, repo, current, state, webUrl, onReload, reach }: StackStripProps) {
  const list = useRef<HTMLOListElement>(null);
  const identity = state.phase === 'ready' ? state.snapshot.identity : undefined;

  // Bring the current layer into the strip's view in a long stack, by
  // scrolling the strip alone: the page may have scrolled to a file from the
  // address, and must stay there. Only for a new layer or a new snapshot, not
  // every time the page draws.
  useEffect(() => {
    const ol = list.current;
    const item = ol?.querySelector<HTMLElement>('li.current');
    if (!ol || !item) return;
    const left = item.offsetLeft;
    const right = left + item.offsetWidth;
    if (left < ol.scrollLeft || right > ol.scrollLeft + ol.clientWidth) {
      ol.scrollLeft = Math.max(0, left - (ol.clientWidth - item.offsetWidth) / 2);
    }
  }, [current, identity]);

  if (state.phase === 'none') return null;
  if (state.phase === 'unavailable') {
    return (
      <p className="stack-unavailable muted" data-testid="stack-unavailable">
        No stack view: {state.reason}
      </p>
    );
  }
  if (state.phase === 'loading') {
    return (
      <nav className="stack-strip" aria-label="Stack" aria-busy="true">
        <span className="muted">Loading the stack…</span>
      </nav>
    );
  }
  const { snapshot, notice } = state;
  const order = snapshot.layers.map((l) => l.number);
  const near = neighbours(snapshot, current);
  return (
    <>
      {notice ? <Notice notice={notice} order={order} onReload={onReload} /> : null}
      <nav className="stack-strip" aria-label={`Stack ${String(snapshot.number)}, into ${snapshot.trunk}`}>
        {near ? (
          <div className="stack-move">
            <Step owner={owner} repo={repo} layer={near.prev} direction="Previous" />
            <span className="stack-position">
              {near.position} of {near.size}
            </span>
            <Step owner={owner} repo={repo} layer={near.next} direction="Next" />
          </div>
        ) : null}
        <ol ref={list}>
          {snapshot.layers.map((layer) => {
            const here = layer.number === current;
            const label = (
              <>
                <span className="stack-number">#{layer.number}</span> <span className="stack-title">{layer.title}</span>
              </>
            );
            return (
              <li key={layer.number} className={`stack-layer${here ? ' current' : ''}${layer.merged ? ' merged' : ''}`}>
                {here ? (
                  <span aria-current="page">{label}</span>
                ) : (
                  <Link to={href({ view: 'pull', owner, repo, number: layer.number })}>{label}</Link>
                )}
                {states(layer).map((s) => (
                  <span key={s} className="badge">
                    {s}
                  </span>
                ))}
                {layer.needsRebase ? (
                  <a className="badge needs-rebase" href={siblingUrl(webUrl, layer.number)} target="_blank" rel="noopener noreferrer">
                    Needs a rebase
                  </a>
                ) : null}
              </li>
            );
          })}
        </ol>
      </nav>
      {reach ? (
        <p className="stack-reach muted" data-testid="stack-reach">
          {reach}
        </p>
      ) : null}
    </>
  );
}

/** One arrow: a link to the layer below or above, or a dimmed mark at either end. */
function Step({ owner, repo, layer, direction }: { owner: string; repo: string; layer: StackLayer | undefined; direction: 'Previous' | 'Next' }) {
  const arrow = direction === 'Previous' ? '‹' : '›';
  if (!layer) {
    return (
      <span className="stack-arrow" aria-disabled="true" title={direction === 'Previous' ? 'The bottom layer' : 'The top layer'}>
        {arrow}
      </span>
    );
  }
  const name = `${direction} layer, #${String(layer.number)} (${direction === 'Previous' ? '{' : '}'})`;
  return (
    <Link to={href({ view: 'pull', owner, repo, number: layer.number })} className="stack-arrow" label={name}>
      {arrow}
    </Link>
  );
}

/** The stack notice alone, for pages that show no strip. */
export function Notice({ notice, order, onReload }: { notice: StackNotice; order: number[]; onReload: () => void }) {
  return (
    <div className="notice stack-notice" role="status">
      {noticeText(notice, order)}{' '}
      {notice.kind === 'changed' && notice.reloadPage ? (
        <button
          type="button"
          onClick={() => {
            window.location.reload();
          }}
        >
          Reload page
        </button>
      ) : notice.kind !== 'rateLimited' ? (
        <button type="button" onClick={onReload}>
          Reload stack
        </button>
      ) : null}
    </div>
  );
}
