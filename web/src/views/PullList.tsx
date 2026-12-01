// SPDX-License-Identifier: MIT

import { useEffect, useState } from 'react';

import { ApiFailure, api } from '../api/client';
import type { Me, PullList as Pulls, PullSummary, RepositoryRef, StackRef } from '../api/types';
import { Link } from '../components/Link';
import { InlineMarkdown } from '../components/Markdown';
import { href } from '../router';

type RepoState = { phase: 'loading' } | { phase: 'ready'; list: Pulls } | { phase: 'failed'; message: string };

const day = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' });

/** A row of the list: a pull request on its own, or the listed layers of one stack. */
export type ListEntry =
  | { kind: 'pull'; pull: PullSummary }
  | { kind: 'stack'; number: number; trunk: string; size: number; pulls: (PullSummary & { stack: StackRef })[] };

/**
 * Gathers each stack's pull requests into one entry, bottom to top, where the
 * stack's most recently updated one was: the list arrives newest first, so
 * that is where its first one appears. Pull requests in no stack keep their
 * places. A list with no stacks comes back as it was.
 */
export function groupByStack(pulls: readonly PullSummary[]): ListEntry[] {
  const out: ListEntry[] = [];
  const stacks = new Map<number, Extract<ListEntry, { kind: 'stack' }>>();
  for (const pull of pulls) {
    const { stack } = pull;
    if (!stack) {
      out.push({ kind: 'pull', pull });
      continue;
    }
    let entry = stacks.get(stack.number);
    if (!entry) {
      entry = { kind: 'stack', number: stack.number, trunk: stack.trunk, size: stack.size, pulls: [] };
      stacks.set(stack.number, entry);
      out.push(entry);
    }
    entry.pulls.push({ ...pull, stack });
  }
  for (const entry of stacks.values()) entry.pulls.sort((a, b) => a.stack.position - b.stack.position);
  return out;
}

/** What a stack's heading says: how many of its layers are listed, and whether the list was cut. */
export function stackHeading(entry: Extract<ListEntry, { kind: 'stack' }>, truncated: boolean): string {
  const listed = `${String(entry.pulls.length)} listed of ${String(entry.size)} ${entry.size === 1 ? 'layer' : 'layers'}`;
  // A cut list may have left out open layers, but only if some are missing.
  const cut = truncated && entry.pulls.length < entry.size;
  return `Stack ${String(entry.number)} into ${entry.trunk}, ${listed}${cut ? '. The list is cut, so this stack may have more open layers' : ''}`;
}

function PullRow({ owner, repo, pull }: { owner: string; repo: string; pull: PullSummary }) {
  return (
    <li>
      <Link to={href({ view: 'pull', owner, repo, number: pull.number })}>
        <span className="pull-title">
          <InlineMarkdown text={pull.title} /> <span className="muted">#{pull.number}</span>
        </span>
        <span className="pull-meta muted">
          {pull.stack ? (
            <span className="badge stack-place">
              {pull.stack.position} of {pull.stack.size}
            </span>
          ) : null}
          {pull.draft ? <span className="badge">Draft</span> : null} {pull.author}, updated {day.format(new Date(pull.updatedAt))}
        </span>
      </Link>
    </li>
  );
}

function RepositoryPulls({ repository }: { repository: RepositoryRef }) {
  const [state, setState] = useState<RepoState>({ phase: 'loading' });
  const { owner, name } = repository;

  useEffect(() => {
    const controller = new AbortController();
    api
      .pulls(owner, name, controller.signal)
      .then((list) => {
        setState({ phase: 'ready', list });
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return;
        setState({ phase: 'failed', message: error instanceof ApiFailure ? error.message : 'The list could not be read.' });
      });
    return () => {
      controller.abort();
    };
  }, [owner, name]);

  return (
    <section className="repository" aria-label={`${owner}/${name}`}>
      <h2>
        {owner}/{name}
      </h2>
      {state.phase === 'loading' ? <p className="muted">Reading from GitHub…</p> : null}
      {state.phase === 'failed' ? <p className="error">{state.message}</p> : null}
      {state.phase === 'ready' && state.list.pulls.length === 0 ? <p className="muted">No open pull requests.</p> : null}
      {state.phase === 'ready' && state.list.pulls.length > 0 ? (
        <ul className="pull-list">
          {groupByStack(state.list.pulls).map((entry) =>
            entry.kind === 'pull' ? (
              <PullRow key={entry.pull.number} owner={owner} repo={name} pull={entry.pull} />
            ) : (
              <li key={`stack-${String(entry.number)}`} className="stack-group" aria-label={`Stack ${String(entry.number)}`}>
                <span className="stack-group-head">{stackHeading(entry, state.list.truncated)}</span>
                <ol>
                  {entry.pulls.map((pull) => (
                    <PullRow key={pull.number} owner={owner} repo={name} pull={pull} />
                  ))}
                </ol>
              </li>
            ),
          )}
        </ul>
      ) : null}
      {state.phase === 'ready' && state.list.truncated ? (
        <p className="muted">Only the {state.list.pulls.length} most recently updated are listed.</p>
      ) : null}
    </section>
  );
}

/** The open pull requests of every connected repository this user can read. */
export function PullList({ me }: { me: Me }) {
  return (
    <main className="pull-lists">
      <h1>Open pull requests</h1>
      {me.repositories.length === 0 ? (
        <p className="muted">Your token cannot read any repository connected to this workspace.</p>
      ) : (
        me.repositories.map((repository) => (
          <RepositoryPulls key={`${repository.owner}/${repository.name}`} repository={repository} />
        ))
      )}
    </main>
  );
}
