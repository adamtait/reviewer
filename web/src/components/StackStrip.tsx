// SPDX-License-Identifier: MIT

import type { StackLayer } from '../api/types';
import { type StackNotice, type StackState, noticeText } from '../nav/stack';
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
 * page"). It scrolls sideways within itself, so a long stack never makes a
 * narrow page scroll.
 */
export function StackStrip({ owner, repo, current, state, webUrl, onReload }: StackStripProps) {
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
  return (
    <>
      {notice ? <Notice notice={notice} order={order} onReload={onReload} /> : null}
      <nav className="stack-strip" aria-label={`Stack ${String(snapshot.number)}, into ${snapshot.trunk}`}>
        <ol>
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
    </>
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
