// SPDX-License-Identifier: MIT

import type {
  ApiError,
  LayerLabels,
  Definition,
  File,
  IndexState,
  Me,
  PullList,
  PullView,
  RateLimitedError,
  References,
  Report,
  Search,
  SearchResult,
  StackChangedError,
  StackCheck,
  StackLayerState,
  StackReferences,
  StackView,
  Tree,
} from './types';

/** A response that was not a success. */
export class ApiFailure extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = 'ApiFailure';
    this.status = status;
    this.code = code;
  }
}

/** The stack changed on GitHub since the reader's snapshot: GitHub's layers now. */
export class StackChanged extends ApiFailure {
  /** The stack's number. (Not `stack`: every Error has one, its trace.) */
  readonly stackNumber: number;
  readonly layers: StackLayerState[];

  constructor(status: number, message: string, stackNumber: number, layers: StackLayerState[]) {
    super(status, 'stack_changed', message);
    this.name = 'StackChanged';
    this.stackNumber = stackNumber;
    this.layers = layers;
  }
}

/** GitHub's rate limit for the reader's token is reached. */
export class RateLimited extends ApiFailure {
  readonly retryAfterSeconds: number;

  constructor(status: number, message: string, retryAfterSeconds: number) {
    super(status, 'github_rate_limited', message);
    this.name = 'RateLimited';
    this.retryAfterSeconds = retryAfterSeconds;
  }
}

/** A snapshot a guarded request is made against. */
export interface StackHandle {
  number: number;
  identity: string;
}

/** Whether a failure means the user has no session. */
export function isSignedOut(e: unknown): boolean {
  return e instanceof ApiFailure && e.code === 'signed_out';
}

/** Whether a failure means "not there, or not yours to see". The two are never told apart. */
export function isNotFound(e: unknown): boolean {
  return e instanceof ApiFailure && e.code === 'not_found';
}

type SignedOutListener = () => void;
let onSignedOut: SignedOutListener = () => undefined;

/** Registers the one place that reacts to a lost session, whichever call found it. */
export function setSignedOutListener(listener: SignedOutListener): void {
  onSignedOut = listener;
}

async function call<T>(
  method: 'GET' | 'POST',
  path: string,
  body?: unknown,
  signal?: AbortSignal,
  stack?: StackHandle,
): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  if (stack) {
    // The guard checks this snapshot against GitHub's stack before answering.
    headers['X-Workspace-Stack'] = `${String(stack.number)}:${stack.identity}`;
  }
  if (method !== 'GET') {
    // The service refuses a non-GET without this header. Another site's page
    // cannot add it, which is the point.
    headers['X-Workspace-Request'] = '1';
  }
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
  }
  const init: RequestInit = { method, headers, credentials: 'same-origin' };
  if (body !== undefined) init.body = JSON.stringify(body);
  if (signal) init.signal = signal;

  const response = await fetch(path, init);
  if (response.status === 204) {
    return undefined as T;
  }
  let parsed: unknown;
  try {
    parsed = await response.json();
  } catch {
    throw new ApiFailure(response.status, 'internal', 'The workspace sent a response that could not be read.');
  }
  if (!response.ok) {
    const failure = parsed as Partial<ApiError>;
    const message = failure.error?.message ?? 'The request failed.';
    if (failure.error?.code === 'stack_changed') {
      const changed = parsed as Partial<StackChangedError>;
      throw new StackChanged(response.status, message, changed.stack?.number ?? 0, changed.stack?.layers ?? []);
    }
    if (failure.error?.code === 'github_rate_limited') {
      throw new RateLimited(response.status, message, (parsed as Partial<RateLimitedError>).retryAfterSeconds ?? 60);
    }
    const error = new ApiFailure(
      response.status,
      failure.error?.code ?? 'internal',
      failure.error?.message ?? 'The request failed.',
    );
    if (error.code === 'signed_out') onSignedOut();
    throw error;
  }
  return parsed as T;
}

const repo = (owner: string, name: string) =>
  `/api/v1/repos/${encodeURIComponent(owner)}/${encodeURIComponent(name)}`;

export const api = {
  me: (signal?: AbortSignal) => call<Me>('GET', '/api/v1/me', undefined, signal),

  signIn: (token: string) => call<undefined>('POST', '/auth/token', { token }),

  signOut: () => call<undefined>('POST', '/auth/signout'),

  pulls: (owner: string, name: string, signal?: AbortSignal) =>
    call<PullList>('GET', `${repo(owner, name)}/pulls`, undefined, signal),

  pull: (owner: string, name: string, number: number, signal?: AbortSignal) =>
    call<PullView>('GET', `${repo(owner, name)}/pulls/${number}`, undefined, signal),

  tree: (owner: string, name: string, sha: string, signal?: AbortSignal) =>
    call<Tree>('GET', `${repo(owner, name)}/commits/${sha}/tree`, undefined, signal),

  file: (owner: string, name: string, sha: string, path: string, signal?: AbortSignal) =>
    call<File>('GET', `${repo(owner, name)}/commits/${sha}/file?path=${encodeURIComponent(path)}`, undefined, signal),

  // The query travels in the body, so what was searched for is not in an address.
  search: (owner: string, name: string, sha: string, query: Search, signal?: AbortSignal) =>
    call<SearchResult>('POST', `${repo(owner, name)}/commits/${sha}/search`, query, signal),

  indexState: (owner: string, name: string, sha: string, signal?: AbortSignal) =>
    call<IndexState>('GET', `${repo(owner, name)}/commits/${sha}/index`, undefined, signal),

  definition: (owner: string, name: string, sha: string, path: string, line: number, character: number, signal?: AbortSignal) =>
    call<Definition>('GET', `${repo(owner, name)}/commits/${sha}/definition?${position(path, line, character)}`, undefined, signal),

  references: (owner: string, name: string, sha: string, path: string, line: number, character: number, signal?: AbortSignal) =>
    call<References>('GET', `${repo(owner, name)}/commits/${sha}/references?${position(path, line, character)}`, undefined, signal),

  report: (owner: string, name: string, report: Report) =>
    call<undefined>('POST', `${repo(owner, name)}/navigation/reports`, report),

  stack: (owner: string, name: string, number: number, signal?: AbortSignal) =>
    call<StackView>('GET', `${repo(owner, name)}/stacks/${String(number)}`, undefined, signal),

  /** One open layer's labels in the snapshot. Throws StackChanged when the snapshot is no longer GitHub's stack. */
  stackLabels: (owner: string, name: string, stack: StackHandle, layer: number, signal?: AbortSignal) =>
    call<LayerLabels>('GET', `${repo(owner, name)}/stacks/${String(stack.number)}/labels?layer=${String(layer)}`, undefined, signal, stack),

  /** Find-references on an open layer: at its head, and above it at the stack's tip. Guarded. */
  stackReferences: (
    owner: string,
    name: string,
    stack: StackHandle,
    layer: number,
    path: string,
    line: number,
    character: number,
    signal?: AbortSignal,
  ) =>
    call<StackReferences>(
      'GET',
      `${repo(owner, name)}/stacks/${String(stack.number)}/references?layer=${String(layer)}&${position(path, line, character)}`,
      undefined,
      signal,
      stack,
    ),

  /** Whether the snapshot is still GitHub's stack. Throws StackChanged when it is not. */
  stackCheck: (owner: string, name: string, stack: StackHandle, signal?: AbortSignal) =>
    call<StackCheck>('GET', `${repo(owner, name)}/stacks/${String(stack.number)}/check`, undefined, signal, stack),
};

function position(path: string, line: number, character: number): string {
  return new URLSearchParams({ path, line: String(line), character: String(character) }).toString();
}

export type Api = typeof api;
