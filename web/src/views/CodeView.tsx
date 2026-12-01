// SPDX-License-Identifier: MIT

import { useCallback, useEffect, useRef, useState } from 'react';

import { ApiFailure, api, isNotFound } from '../api/client';
import type { File, LookupKind, PullView } from '../api/types';
import { ActionSheet, type SheetAction } from '../components/ActionSheet';
import { AssistantPanel } from '../components/AssistantPanel';
import { CodePane, type LineRef, type PaneHandle, type SelectedLines } from '../components/CodePane';
import { IndexStatus } from '../components/IndexStatus';
import { Link } from '../components/Link';
import { type LookupResult, LookupResults, ReportWrong } from '../components/References';
import { SearchPanel } from '../components/SearchPanel';
import { StackStrip, Notice as StackNotice } from '../components/StackStrip';
import { ShortcutHelp } from '../components/ShortcutHelp';
import { blobUrl, openOnGitHub } from '../github/links';
import type { Action } from '../keys/keymap';
import { useHotkeys } from '../keys/useHotkeys';
import { type Quoted, type StackOptions, useConversation } from '../nav/conversation';
import { gutterLabel } from '../nav/labels';
import { neighbours, useStack } from '../nav/stack';
import {
  type Context,
  type Origin,
  arrival,
  definitionOutcome,
  findDefinition,
  findReferences,
  goTo,
  labelText,
} from '../nav/navigation';
import { href, navigate } from '../router';
import { useNarrow } from '../useNarrow';
import { NotFound } from './NotFound';

type State = { phase: 'loading' } | { phase: 'ready'; file: File } | { phase: 'notfound' } | { phase: 'failed'; message: string };

export interface CodeViewProps {
  owner: string;
  repo: string;
  sha: string;
  path: string;
  /** A line to mark, counted from 1, as in the address. */
  line?: number | undefined;
  /** The pull request this file was opened from, if any. */
  pull?: number | undefined;
  /** Whether this repository has an assistant configured. */
  assistant?: boolean;
}

const always: readonly Action[] = ['definition', 'references', 'search', 'switchPull', 'back', 'help'];

const whyNoText: Record<Exclude<File['kind'], 'text'>, string> = {
  binary: 'This file is not text, so it is not shown.',
  too_large: 'This file is larger than the workspace is set to read.',
  other: 'This entry is a link or a submodule, not a file.',
};

/** One file at one commit: where a search result or a "go to" lands, often outside the pull request's changes. */
export function CodeView({ owner, repo, sha, path, line, pull, assistant = false }: CodeViewProps) {
  const [stackOptions, setStackOptions] = useState<StackOptions | undefined>(undefined);
  const conversation = useConversation(owner, repo, pull, stackOptions);
  const [quoted, setQuoted] = useState<Quoted | null>(null);
  const [state, setState] = useState<State>({ phase: 'loading' });
  const [from, setFrom] = useState<PullView | null>(null);
  const [panel, setPanel] = useState<'none' | 'search' | 'help' | 'lookup' | 'assistant'>('none');
  const [sheet, setSheet] = useState<LineRef | null>(null);
  const [shown, setShown] = useState<{ origin: Origin; lookup: LookupResult } | null>(null);
  const [notice, setNotice] = useState('');
  const narrow = useNarrow();
  const pane = useRef<PaneHandle>(null);
  // How this page was reached, if a lookup led here. It is in the history
  // entry, so it is still known after going forward again or reloading.
  const how = arrival(window.history.state);
  const context: Context = { owner, repo, sha, pull };

  useEffect(() => {
    const controller = new AbortController();
    setState({ phase: 'loading' });
    api
      .file(owner, repo, sha, path, controller.signal)
      .then((file) => {
        setState({ phase: 'ready', file });
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return;
        if (isNotFound(error)) setState({ phase: 'notfound' });
        else setState({ phase: 'failed', message: error instanceof ApiFailure ? error.message : 'The file could not be read.' });
      });
    return () => {
      controller.abort();
    };
  }, [owner, repo, sha, path]);

  // The pull request the reader came from says whether this file is part of
  // the change, and where GitHub is.
  useEffect(() => {
    if (!pull) return;
    const controller = new AbortController();
    api
      .pull(owner, repo, pull, controller.signal)
      .then(setFrom)
      .catch(() => {
        // The file is still worth showing without its pull request.
      });
    return () => {
      controller.abort();
    };
  }, [owner, repo, pull]);

  // A file opened from a layer's page makes the same check against the stack
  // as the page did, through the pull request it came from.
  const stack = useStack(owner, repo, from);
  const snapshot = stack.state.phase === 'ready' ? stack.state.snapshot : null;
  const { markChanged } = stack;
  // The layers either side of the one this file was opened from, for { and }.
  const near = snapshot && pull !== undefined ? neighbours(snapshot, pull) : null;
  const available: ReadonlySet<Action> = new Set<Action>([
    ...always,
    ...(assistant ? (['ask'] as const) : []),
    ...(near ? (['nextLayer', 'prevLayer'] as const) : []),
  ]);
  // A commit of the snapshot that GitHub no longer serves means the stack
  // moved on: say so rather than only "not found".
  useEffect(() => {
    if (state.phase === 'notfound' && snapshot?.layers.some((l) => l.headSha === sha || l.layerBaseSha === sha)) markChanged();
  }, [state.phase, snapshot, sha, markChanged]);

  // The commit this page shows, named by its place in the stack when it is a
  // layer's head: "stack tip, head of #107", not only a hash.
  const shownLayer = snapshot?.layers.find((l) => l.headSha === sha);
  const commitName = shownLayer
    ? `${sha === snapshot?.tip ? 'the stack tip, ' : ''}the head of #${String(shownLayer.number)}`
    : null;

  // A question from this page names the stack only when the page shows the
  // layer's own head; at any other commit it is today's question.
  useEffect(() => {
    const here = snapshot?.layers.find((l) => l.number === pull);
    const current = stack.state.phase === 'ready' && stack.state.notice?.kind !== 'changed';
    setStackOptions(
      from?.stack && snapshot
        ? {
            number: from.stack.number,
            handle:
              current && here?.state === 'open' && here.readable && here.headSha === sha
                ? { number: snapshot.number, identity: snapshot.identity }
                : null,
            onStackError: stack.report,
          }
        : undefined,
    );
  }, [snapshot, stack.state, stack.report, from, pull, sha]);

  const back = pull ? href({ view: 'pull', owner, repo, number: pull }) : null;

  const look = useCallback(
    (kind: LookupKind, at: LineRef) => {
      if (at.character === undefined) return;
      const here: Context = { owner, repo, sha, pull };
      const origin: Origin = { side: 'new', path, line: at.line, character: at.character };
      setNotice(kind === 'definition' ? 'Looking for the definition…' : 'Looking for references…');
      const found =
        kind === 'definition'
          ? findDefinition(here, origin).then((result): LookupResult => ({ kind, result }))
          : findReferences(here, origin).then((result): LookupResult => ({ kind, result }));
      found
        .then((lookup) => {
          setNotice('');
          if (lookup.kind === 'definition') {
            const outcome = definitionOutcome(lookup.result);
            if (outcome.action === 'jump') {
              goTo(here, outcome.target, {
                label: lookup.result.label,
                kind,
                origin: { sha, path, line: origin.line, character: origin.character },
              });
              return;
            }
          }
          setShown({ origin, lookup });
          setPanel('lookup');
        })
        .catch((error: unknown) => {
          setNotice(error instanceof ApiFailure ? error.message : 'The lookup failed.');
        });
    },
    [owner, repo, sha, pull, path],
  );

  const askAbout = (chosen: SelectedLines | null) => {
    if (chosen) setQuoted({ sha, path, startLine: chosen.startLine, endLine: chosen.endLine, text: chosen.text });
    setPanel('assistant');
  };

  useHotkeys({
    ...(assistant
      ? {
          ask: () => {
            askAbout(pane.current?.selection() ?? null);
          },
        }
      : {}),
    definition: () => {
      const at = pane.current?.cursor();
      if (at) look('definition', at);
    },
    references: () => {
      const at = pane.current?.cursor();
      if (at) look('references', at);
    },
    search: () => {
      setPanel('search');
    },
    ...(near
      ? {
          // To the neighbouring layer's page, in the app, so the stack's
          // conversation comes along.
          nextLayer: () => {
            if (near.next) navigate(href({ view: 'pull', owner, repo, number: near.next.number }));
          },
          prevLayer: () => {
            if (near.prev) navigate(href({ view: 'pull', owner, repo, number: near.prev.number }));
          },
        }
      : {}),
    switchPull: () => {
      navigate('/');
    },
    back: () => {
      if (panel !== 'none' || sheet) {
        setPanel('none');
        setSheet(null);
      } else if (how) {
        // Reached by a lookup: go back to exactly where it was made.
        window.history.back();
      } else if (back) {
        navigate(back);
      }
    },
    help: () => {
      setPanel('help');
    },
  });

  const stackNotice =
    stack.state.phase === 'ready' && stack.state.notice ? (
      <StackNotice notice={stack.state.notice} order={stack.state.snapshot.layers.map((l) => l.number)} onReload={stack.reload} />
    ) : null;

  if (state.phase === 'notfound') {
    return (
      <>
        {stackNotice}
        <NotFound />
      </>
    );
  }

  const inChange = from?.files.some((f) => (sha === from.headSha ? f.path === path : (f.previousPath || f.path) === path)) ?? null;

  const actions = (at: LineRef): SheetAction[] => {
    const list: SheetAction[] = [];
    if (at.character !== undefined) {
      list.push(
        {
          label: 'Definition',
          hint: 'g d',
          run: () => {
            look('definition', at);
          },
        },
        {
          label: 'References',
          hint: 'g r',
          run: () => {
            look('references', at);
          },
        },
      );
    }
    if (assistant) {
      const text = pane.current?.lines('new', at.line, at.line + 1);
      if (text !== null && text !== undefined) {
        list.push({
          label: 'Ask',
          hint: 'a',
          run: () => {
            askAbout({ side: 'new', startLine: at.line, endLine: at.line + 1, text });
          },
        });
      }
    }
    if (from) {
      list.push({
        label: 'Open on GitHub',
        run: () => {
          openOnGitHub(blobUrl(from.webUrl, sha, path, at.line));
        },
      });
    }
    return list;
  };

  return (
    <div className={`code-view${panel === 'search' || panel === 'lookup' || panel === 'assistant' ? ' with-panel' : ''}`}>
      <main>
        <header className="code-header">
          {from && pull !== undefined ? (
            // The strip without the reach line: this page's definitions and
            // references stay at the commit it shows. (A question asked at a
            // layer's head still reaches the tip; see the stack options above.)
            <StackStrip owner={owner} repo={repo} current={pull} state={stack.state} webUrl={from.webUrl} onReload={stack.reload} />
          ) : (
            stackNotice
          )}
          {how ? (
            // One action back to the same place: the history entry the lookup left.
            <a
              href={back ?? '/'}
              className="back"
              onClick={(event) => {
                event.preventDefault();
                window.history.back();
              }}
            >
              ← Back to where you were
            </a>
          ) : back ? (
            <Link to={back} className="back">
              ← Back to diff
            </Link>
          ) : null}
          <h1 className="file-path">{path}</h1>
          <p className="muted">
            At {commitName ? <>{commitName}, </> : null}commit <code>{sha.slice(0, 7)}</code>.
            {inChange === false ? <span className="badge outside"> Outside this pull request’s changes</span> : null}
            {from && sha === from.mergeBaseSha ? <span className="badge"> Before the change</span> : null}
          </p>
          {how ? (
            <div className="arrival" data-testid="arrival">
              <span className={`label label-${how.label}`}>{labelText[how.label]}</span>
              <span className="muted">
                {' '}
                The index says this is the {how.kind === 'definition' ? 'definition' : 'use'} you asked about. It is not
                checked.
              </span>
              <ReportWrong context={context} how={how} />
              {how.layer ? (
                <p className="muted" data-testid="arrival-layer">
                  This line: {gutterLabel(how.layer, from?.number ?? 0).text}
                  {how.layer.kind === 'unknown' ? ` (${gutterLabel(how.layer, 0).title ?? ''})` : ''}.
                </p>
              ) : null}
            </div>
          ) : null}
          <IndexStatus owner={owner} repo={repo} sha={sha} />
          {notice ? (
            <p className="notice" role="status">
              {notice}
            </p>
          ) : null}
          <div className="toolbar">
            <button
              type="button"
              onClick={() => {
                setPanel('search');
              }}
            >
              Search code
            </button>
            {assistant ? (
              <button
                type="button"
                onClick={() => {
                  setPanel('assistant');
                }}
              >
                Ask
              </button>
            ) : null}
            <button
              type="button"
              onClick={() => {
                setPanel('help');
              }}
            >
              Shortcuts
            </button>
          </div>
        </header>

        {state.phase === 'loading' ? <p className="muted pad">Reading from GitHub…</p> : null}
        {state.phase === 'failed' ? <p className="error pad">{state.message}</p> : null}
        {state.phase === 'ready' && state.file.kind !== 'text' ? <p className="muted pad">{whyNoText[state.file.kind]}</p> : null}
        {state.phase === 'ready' && state.file.kind === 'text' ? (
          <CodePane
            ref={pane}
            path={path}
            text={state.file.text}
            line={line === undefined ? undefined : line - 1}
            onLineAction={(at) => {
              if (from || assistant) setSheet(at);
            }}
            tapMenu={narrow}
            onSymbolAction={(at, intent) => {
              if (intent === 'definition') look('definition', at);
              else setSheet(at);
            }}
          />
        ) : null}
      </main>

      {panel === 'search' ? (
        <aside className="side-panel">
          <SearchPanel
            owner={owner}
            repo={repo}
            sha={sha}
            pull={pull}
            onClose={() => {
              setPanel('none');
            }}
          />
        </aside>
      ) : null}
      {panel === 'assistant' ? (
        <aside className="side-panel side-panel-assistant">
          <AssistantPanel
            owner={owner}
            repo={repo}
            sha={sha}
            pull={pull}
            path={path}
            github={from?.webUrl}
            conversation={conversation}
            paused={
              stack.state.phase === 'ready' && stack.state.notice?.kind === 'changed'
                ? 'This stack changed on GitHub. Questions are paused until you reload the stack.'
                : undefined
            }
            commitName={
              snapshot
                ? (at) => {
                    const layer = snapshot.layers.find((l) => l.headSha === at);
                    return layer ? `${at === snapshot.tip ? 'the stack tip, ' : ''}#${String(layer.number)}` : null;
                  }
                : undefined
            }
            selection={quoted}
            onClearSelection={() => {
              setQuoted(null);
            }}
            onClose={() => {
              setPanel('none');
            }}
          />
        </aside>
      ) : null}
      {panel === 'lookup' && shown ? (
        <aside className="side-panel">
          <LookupResults
            context={context}
            origin={shown.origin}
            lookup={shown.lookup}
            onClose={() => {
              setPanel('none');
            }}
          />
        </aside>
      ) : null}
      {panel === 'help' ? (
        <ShortcutHelp
          available={available}
          onClose={() => {
            setPanel('none');
          }}
        />
      ) : null}
      {sheet ? (
        <ActionSheet
          title={`${path}, line ${sheet.line + 1}`}
          actions={actions(sheet)}
          onClose={() => {
            setSheet(null);
          }}
        />
      ) : null}
    </div>
  );
}
