// SPDX-License-Identifier: MIT

import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';

import { ApiFailure, RateLimited, type StackHandle, StackChanged } from '../api/client';
import { StreamCut, ask } from '../api/stream';
import type { AskMessage, AskSelection, Done, Excerpt, Stopped, Waiting, Withheld } from '../api/types';

// The conversation with the assistant.
//
// It lives in the page and nowhere else. The service keeps nothing between
// questions, so each question carries the earlier questions and answers with
// it, as plain text. A reload loses the conversation, and a dropped connection
// loses the answer in progress.
//
// In a stack, the page keeps one conversation for the stack, in a store the
// application holds (ConversationStore), so moving between its layers, or
// reloading its snapshot, keeps the conversation. Outside a stack each view
// has its own, as it always has.

/** The code a question is about, with its text for showing above the question. */
export interface Quoted extends AskSelection {
  text: string;
}

/** One question and what came back. */
export interface Exchange {
  id: number;
  sha: string;
  question: string;
  selection: Quoted | null;
  answer: string;
  /** Every run of lines the model was given, in the order it was given them. */
  excerpts: Excerpt[];
  withheld: Withheld[];
  /** The waits the assistant sat out, each as the provider named it. */
  waits: Waiting[];
  state: 'asking' | 'done' | 'stopped' | 'failed';
  done?: Done;
  stopped?: Stopped;
  /** Why the question failed, when it failed outside the answer's own stream. */
  failure?: string;
}

/**
 * What is sent with the next question: the questions that were answered, each
 * with its answer. A question that was stopped or failed is left out, having
 * no answer to carry.
 */
export function history(exchanges: readonly Exchange[]): AskMessage[] {
  return exchanges
    .filter((exchange) => exchange.state === 'done' && exchange.answer.trim() !== '')
    .flatMap((exchange): AskMessage[] => [
      { role: 'user', text: exchange.question },
      { role: 'assistant', text: exchange.answer },
    ]);
}

export interface Conversation {
  exchanges: Exchange[];
  /** Whether an answer is arriving. */
  busy: boolean;
  /** Asks about a commit. `path` is the file the reader has open, or ''. */
  ask: (sha: string, question: string, selection: Quoted | null, path: string) => void;
  /** Stops the answer that is arriving. The service stops with it. */
  stop: () => void;
}

/** The page's conversations, by key. App provides one for the tab. */
export const ConversationStore = createContext<Map<string, Exchange[]>>(new Map());

/** The conversation a view in a stack shares with the stack's other layers; null outside a stack. */
export function conversationKey(owner: string, repo: string, stack: number | undefined): string | null {
  return stack === undefined ? null : `stack:${owner}/${repo}#${String(stack)}`;
}

let views = 0;

/** What a view in a stack gives its conversation. */
export interface StackOptions {
  /** The stack's number, which keys the conversation, when the pull request is in one. */
  number?: number | undefined;
  /** The snapshot to ask against, on an open layer whose head is the question's commit; null otherwise. */
  handle: StackHandle | null;
  /** A question refused because the stack changed, or for GitHub's rate limit: shown as the stack notice. */
  onStackError: (error: unknown) => void;
}

/** Holds the conversation for one view, and asks. */
export function useConversation(owner: string, repo: string, pull: number | undefined, stack?: StackOptions): Conversation {
  const store = useContext(ConversationStore);
  // Outside a stack, a key of this view's own, so it starts empty as before.
  const own = useRef<string | null>(null);
  own.current ??= `view:${String(++views)}`;
  const key = conversationKey(owner, repo, stack?.number) ?? own.current;
  const [held, setHeld] = useState<{ key: string; exchanges: Exchange[] }>(() => ({ key, exchanges: store.get(key) ?? [] }));
  // Moving to another conversation (a stack loaded, another pull request)
  // takes up that one where it was left.
  const exchanges = held.key === key ? held.exchanges : (store.get(key) ?? []);
  const setExchanges = useCallback(
    (update: (all: Exchange[]) => Exchange[]) => {
      setHeld((now) => {
        const current = now.key === key ? now.exchanges : (store.get(key) ?? []);
        const next = update(current);
        store.set(key, next);
        return { key, exchanges: next };
      });
    },
    [key, store],
  );
  const stackRef = useRef(stack);
  useEffect(() => {
    stackRef.current = stack;
  });
  const [busy, setBusy] = useState(false);
  const running = useRef<AbortController | null>(null);
  const next = useRef(1);
  const latest = useRef<Exchange[]>([]);
  latest.current = exchanges;

  const stop = useCallback(() => {
    running.current?.abort();
  }, []);

  const start = useCallback(
    (sha: string, question: string, selection: Quoted | null, path: string) => {
      if (running.current) return;
      const id = next.current++;
      const earlier = history(latest.current);
      const controller = new AbortController();
      running.current = controller;
      setBusy(true);
      setExchanges((all) => [
        ...all,
        { id, sha, question, selection, answer: '', excerpts: [], withheld: [], waits: [], state: 'asking' },
      ]);
      const change = (update: (exchange: Exchange) => Exchange) => {
        setExchanges((all) => all.map((exchange) => (exchange.id === id ? update(exchange) : exchange)));
      };

      ask(
        owner,
        repo,
        sha,
        {
          text: question,
          pullNumber: pull ?? 0,
          history: earlier,
          selection: selection ? { sha: selection.sha, path: selection.path, startLine: selection.startLine, endLine: selection.endLine } : null,
          path,
          ...(stackRef.current?.handle ? { stack: stackRef.current.handle } : {}),
        },
        (event) => {
          switch (event.event) {
            case 'delta':
              change((e) => ({ ...e, answer: e.answer + event.data.text }));
              break;
            case 'excerpt':
              change((e) => ({ ...e, excerpts: [...e.excerpts, event.data] }));
              break;
            case 'withheld':
              change((e) => ({ ...e, withheld: [...e.withheld, event.data] }));
              break;
            case 'waiting':
              change((e) => ({ ...e, waits: [...e.waits, event.data] }));
              break;
            case 'done':
              change((e) => ({ ...e, state: 'done', done: event.data }));
              break;
            case 'stopped':
              change((e) => ({ ...e, state: 'stopped', stopped: event.data }));
              break;
          }
        },
        controller.signal,
      )
        .catch((error: unknown) => {
          let failure = 'The question could not be asked.';
          if (controller.signal.aborted) failure = 'Stopped.';
          else if (error instanceof StackChanged) {
            failure = 'This stack changed on GitHub. Questions are paused until you reload the stack.';
            stackRef.current?.onStackError(error);
          } else if (error instanceof RateLimited) {
            failure = `GitHub's rate limit for your token is reached. Ask again in ${String(error.retryAfterSeconds)} seconds.`;
            stackRef.current?.onStackError(error);
          } else if (error instanceof ApiFailure) failure = error.message;
          else if (error instanceof StreamCut) failure = 'The connection dropped before the answer was complete.';
          change((e) => (e.state === 'asking' ? { ...e, state: 'failed', failure } : e));
        })
        .finally(() => {
          running.current = null;
          setBusy(false);
        });
    },
    [owner, repo, pull, setExchanges],
  );

  return { exchanges, busy, ask: start, stop };
}
