// SPDX-License-Identifier: MIT

import { useState } from 'react';

import type { Definition, Label, LabelValue, LookupKind, Match, References, StackReferences } from '../api/types';
import { type Arrival, type Context, type Origin, goTo, labelText, sendReport, targetHref } from '../nav/navigation';
import { isPlainClick } from '../router';

export type LookupResult =
  | { kind: 'definition'; result: Definition }
  | { kind: 'references'; result: References }
  /** Find-references on an open layer of a stack: `layer` is its number, `tip` the stack's tip. */
  | { kind: 'references'; stack: true; result: StackReferences; layer: number; tip: string };

/** What the second group's source is called, by where it came from. */
const aboveNote: Record<StackReferences['aboveFrom'], string> = {
  local_symbol: 'This name is local to its file, so uses above this layer are not looked up.',
  no_index_yet: 'The stack’s tip has no index yet. These lines, changed above this layer, contain the word.',
  index: 'From the CI-built index at the stack’s tip.',
  index_without_version:
    'From the CI-built index at the stack’s tip, matched without the package version, because a layer above changed it.',
  text_search:
    'The tip’s index found nothing for this name above this layer, which does not mean it is unused there. These lines, changed above it, contain the word; they are not known to use it.',
};

const layerName = (n: number) => (n === 0 ? 'A layer not known' : `#${String(n)}`);

export interface LookupResultsProps {
  context: Context;
  origin: Origin;
  lookup: LookupResult;
  onClose: () => void;
}

/**
 * What a lookup found, when it is not followed straight away: several
 * definitions, a list of references, text matches, a package outside the
 * repository, or nothing.
 *
 * Each list is headed by where it came from. A list from text search is lines
 * that contain the word, and is never presented as definitions or as the
 * complete set of uses.
 */
export function LookupResults({ context, origin, lookup, onClose }: LookupResultsProps) {
  const how = (label: Label, layer?: LabelValue): Arrival => ({
    label,
    kind: lookup.kind,
    origin: { sha: context.sha, path: origin.path, line: origin.line, character: origin.character },
    ...(layer ? { layer } : {}),
  });

  const places = (
    label: Label,
    list: readonly { path: string; line: number; text?: string; sha?: string | undefined; layer?: LabelValue | undefined }[],
  ) => (
    <ol className="lookup-list">
      {list.map((at) => (
        <li key={`${at.sha ?? ''}:${at.path}:${at.line}:${at.text ?? ''}`}>
          <a
            href={targetHref(context, at)}
            onClick={(event) => {
              if (!isPlainClick(event)) return;
              event.preventDefault();
              goTo(context, at, how(label, at.layer));
            }}
          >
            <span className="match-place">
              {at.path}:{at.line + 1}
            </span>
            {at.text !== undefined ? <code className="match-text">{at.text}</code> : null}
          </a>
        </li>
      ))}
    </ol>
  );

  const textMatches = (matches: Match[], truncated: boolean, note: string) => (
    <section aria-label={labelText.text_search}>
      <h3 className="label label-text_search">{labelText.text_search}</h3>
      <p className="muted">{note}</p>
      {matches.length === 0 ? <p className="muted">No line contains the word.</p> : places('text_search', matches)}
      {truncated ? <p className="muted">The search stopped at its limit; there are more.</p> : null}
    </section>
  );

  return (
    <section className="lookup-results" aria-label={lookup.kind === 'definition' ? 'Definition' : 'References'}>
      <header className="row">
        <h2>{lookup.kind === 'definition' ? 'Definition' : 'References'}</h2>
        <button type="button" onClick={onClose}>
          Close
        </button>
      </header>
      <p className="muted">
        For {origin.path}:{origin.line + 1}
        {origin.side === 'old' ? ', before the change' : ''}.
      </p>
      {lookup.kind === 'definition'
        ? definition(lookup.result)
        : 'stack' in lookup
          ? stackReferences(lookup.result, lookup.layer, lookup.tip)
          : references(lookup.result)}
      <ReportWrong context={context} how={how('stack' in lookup ? lookup.result.atLayer.label : lookup.result.label)} />
    </section>
  );

  function definition(result: Definition) {
    switch (result.label) {
      case 'index':
        return (
          <section aria-label={labelText.index}>
            <h3 className="label label-index">{labelText.index}</h3>
            <p className="muted">The index gives {result.targets.length} places.</p>
            {places('index', result.targets)}
          </section>
        );
      case 'text_search':
        return textMatches(
          result.matches,
          result.truncated,
          'The index has no definition for this. These lines contain the word; they are not known to define it.',
        );
      case 'external':
        return (
          <section aria-label={labelText.external}>
            <h3 className="label label-external">{labelText.external}</h3>
            <p>
              The index places this in the package <code>{result.package}</code>
              {result.version ? (
                <>
                  , version <code>{result.version}</code>
                </>
              ) : null}
              . That code is not part of the repository, so there is nothing to open.
            </p>
          </section>
        );
      case 'none':
        return (
          <section aria-label={labelText.none}>
            <h3 className="label label-none">{labelText.none}</h3>
            <p>Nothing was found for this, in the index or by searching the code.</p>
          </section>
        );
    }
  }

  function references(result: References) {
    return (
      <div className="lookup-columns">
        <section aria-label={labelText.index}>
          <h3 className="label label-index">{labelText.index}</h3>
          {result.references.length === 0 ? (
            <p className="muted">
              The index lists none here. An index can cover only part of a repository, so this does not mean there are
              none.
            </p>
          ) : (
            <>
              <p className="muted">
                {result.references.length} {result.references.length === 1 ? 'place' : 'places'}.
                {result.truncated ? ' The list stopped at its limit; there are more.' : ''}
              </p>
              {places('index', result.references)}
            </>
          )}
        </section>
        {textMatches(result.matches, result.matchesTruncated, 'Lines that contain the word, whatever the index says.')}
      </div>
    );
  }

  function stackReferences(result: StackReferences, layer: number, tip: string) {
    const count = result.above.reduce((n, g) => n + g.references.length, 0);
    return (
      <>
        <section className="lookup-group" aria-label={`At #${String(layer)}`}>
          <h3>At #{layer}, this layer</h3>
          {references(result.atLayer)}
        </section>
        <section className="lookup-group" aria-label="Above this layer">
          <h3>Added or changed above #{layer}, at the stack’s tip</h3>
          <p className="muted">{aboveNote[result.aboveFrom]}</p>
          {result.outOfDateAbove && result.outOfDateAbove.length > 0 ? (
            <p className="muted out-of-date-note">
              {result.outOfDateAbove.map((n) => `#${String(n)}`).join(', ')}{' '}
              {result.outOfDateAbove.length === 1 ? 'is' : 'are'} out of date with the layer below, so the tip may lack
              their newest version of this code.
            </p>
          ) : null}
          {result.above.length > 0 ? (
            <>
              <p className="muted">
                {count} {count === 1 ? 'place' : 'places'} in {result.above.length}{' '}
                {result.above.length === 1 ? 'layer' : 'layers'}.
                {result.aboveTruncated ? ' The list stopped at its limit; there are more.' : ''}
              </p>
              {result.above.map((group) => (
                <section key={group.number} aria-label={layerName(group.number)}>
                  <h4>
                    {layerName(group.number)}{' '}
                    <span className="muted">({group.references.length})</span>
                  </h4>
                  {places('index', group.references)}
                </section>
              ))}
            </>
          ) : null}
          {result.aboveMatches ? (
            result.aboveMatches.length === 0 ? (
              <p className="muted">No line changed above this layer contains the word.</p>
            ) : (
              places(
                'text_search',
                result.aboveMatches.map((m) => ({ ...m, sha: tip })),
              )
            )
          ) : null}
        </section>
      </>
    );
  }
}

/** The "this was wrong" report: one press, sent as a count for whoever runs the workspace. */
export function ReportWrong({ context, how }: { context: Pick<Context, 'owner' | 'repo'>; how: Arrival }) {
  const [state, setState] = useState<'idle' | 'sending' | 'sent' | 'failed'>('idle');
  if (state === 'sent') {
    return <p className="muted report">Reported. It names this lookup and nothing else.</p>;
  }
  return (
    <p className="report">
      <button
        type="button"
        disabled={state === 'sending'}
        onClick={() => {
          setState('sending');
          sendReport(context, how)
            .then(() => {
              setState('sent');
            })
            .catch(() => {
              setState('failed');
            });
        }}
      >
        This was wrong
      </button>
      {state === 'failed' ? <span className="error"> The report could not be sent.</span> : null}
    </p>
  );
}

export type { LookupKind };
