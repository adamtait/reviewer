// SPDX-License-Identifier: MIT

import { act, renderHook, waitFor } from '@testing-library/react';
import { createElement, type ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { StackChanged } from '../api/client';
import { ConversationStore, type Exchange, conversationKey, useConversation } from './conversation';

afterEach(() => {
  vi.unstubAllGlobals();
});

const answered = 'event: delta\ndata: {"text":"It adds."}\n\nevent: done\ndata: {"model":"m","inputTokens":1,"outputTokens":1,"reasoningTokens":0,"modelCalls":1}\n\n';

function answering() {
  const fetched = vi.fn<typeof fetch>(() => Promise.resolve(new Response(answered, { status: 200 })));
  vi.stubGlobal('fetch', fetched);
  return fetched;
}

function withStore(store: Map<string, Exchange[]>) {
  return ({ children }: { children: ReactNode }) => createElement(ConversationStore.Provider, { value: store }, children);
}

describe('the conversation', () => {
  it('is shared by a stack’s layers, and each view’s own outside a stack', () => {
    expect(conversationKey('example', 'alpha', 5)).toBe('stack:example/alpha#5');
    expect(conversationKey('example', 'alpha', undefined)).toBeNull();
  });

  it('is kept across moves between the layers of a stack, and sends the stack', async () => {
    const fetched = answering();
    const store = new Map<string, Exchange[]>();
    const stack = { number: 5, handle: { number: 5, identity: 'b'.repeat(64) }, onStackError: vi.fn() };
    const first = renderHook(() => useConversation('example', 'alpha', 22, stack), { wrapper: withStore(store) });
    act(() => {
      first.result.current.ask('2'.repeat(40), 'What does it add?', null, '');
    });
    await waitFor(() => {
      expect(first.result.current.exchanges[0]?.state).toBe('done');
    });
    const sent = JSON.parse(fetched.mock.calls[0]?.[1]?.body as string) as { stack?: unknown; pullNumber: number };
    expect(sent.stack).toEqual({ number: 5, identity: 'b'.repeat(64) });
    first.unmount();

    // The page of the layer below: the same stack, the same conversation.
    const second = renderHook(() => useConversation('example', 'alpha', 21, { ...stack, handle: null }), { wrapper: withStore(store) });
    expect(second.result.current.exchanges).toHaveLength(1);
    expect(second.result.current.exchanges[0]?.answer).toBe('It adds.');
    // A pull request outside a stack starts its own, as before.
    const other = renderHook(() => useConversation('example', 'alpha', 12), { wrapper: withStore(store) });
    expect(other.result.current.exchanges).toHaveLength(0);
    const again = renderHook(() => useConversation('example', 'alpha', 12), { wrapper: withStore(store) });
    expect(again.result.current.exchanges).toHaveLength(0);
  });

  it('says questions are paused, and shows the stack notice, when the stack changed', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>(() =>
        Promise.resolve(new Response(JSON.stringify({ error: { code: 'stack_changed', message: 'changed' }, stack: { number: 5, layers: [] } }), { status: 409 })),
      ),
    );
    const onStackError = vi.fn();
    const { result } = renderHook(
      () => useConversation('example', 'alpha', 22, { number: 5, handle: { number: 5, identity: 'b'.repeat(64) }, onStackError }),
      { wrapper: withStore(new Map()) },
    );
    act(() => {
      result.current.ask('2'.repeat(40), 'q', null, '');
    });
    await waitFor(() => {
      expect(result.current.exchanges[0]?.state).toBe('failed');
    });
    expect(result.current.exchanges[0]?.failure).toContain('Questions are paused until you reload the stack');
    expect(onStackError).toHaveBeenCalledWith(expect.any(StackChanged));
  });
});
