// SPDX-License-Identifier: MIT

// The bodies of the workspace's HTTP API.
//
// Written by hand to mirror internal/workspace/api/apitypes/types.go. What
// keeps the two the same is the set of recorded responses under
// internal/workspace/api/testdata/examples: the Go handler tests must produce
// them, examples.test.ts checks them against these types, and the journeys in
// e2e/ are served them.
//
// In every body: `line` counts from 0.

export interface ApiError {
  error: { code: ErrorCode | (string & {}); message: string };
}

export type ErrorCode =
  | 'bad_request'
  | 'signed_out'
  | 'not_found'
  | 'too_large'
  | 'github_failed'
  | 'github_timeout'
  | 'internal'
  | 'not_fine_grained'
  | 'rejected'
  | 'no_repository'
  | 'not_listed'
  | 'no_assistant'
  | 'stack_changed'
  | 'stack_too_long'
  | 'github_rate_limited';

export interface RepositoryRef {
  owner: string;
  name: string;
  /** Whether questions can be asked about this repository: whether it has a model provider configured. */
  assistant: boolean;
}

export interface Me {
  login: string;
  repositories: RepositoryRef[];
}

export interface Health {
  status: string;
  version: string;
}

export interface PullSummary {
  number: number;
  title: string;
  author: string;
  draft: boolean;
  headSha: string;
  /** RFC 3339, in UTC. */
  updatedAt: string;
  /** Where it sits in a GitHub stack, when it is in one and that stack's pages show it. */
  stack?: StackRef;
}

export interface PullList {
  pulls: PullSummary[];
  truncated: boolean;
}

export type ChangeStatus = 'added' | 'modified' | 'deleted' | 'renamed';

export interface ChangedFile {
  path: string;
  /** Set for a renamed file: where its old version is read from, at the merge base. */
  previousPath: string;
  status: ChangeStatus;
}

export interface PullView {
  number: number;
  title: string;
  /** As its author wrote it. Untrusted text: drawn as GitHub-flavoured Markdown through an allowlist, never put into the page as HTML. */
  body: string;
  author: string;
  state: string;
  draft: boolean;
  headSha: string;
  baseRef: string;
  mergeBaseSha: string;
  files: ChangedFile[];
  filesTruncated: boolean;
  webUrl: string;
  /** Where the pull request sits in a GitHub stack, when it is in one and stack support is on. */
  stack?: StackRef;
  /** Why a pull request in a stack gets no stack view, when the reader should be told. */
  stackUnavailable?: StackUnavailable;
}

export interface StackRef {
  number: number;
  /** Counted from 1 at the bottom. */
  position: number;
  size: number;
  trunk: string;
}

export interface StackUnavailable {
  reason: string;
}

/** A stack's snapshot. Every stack-wide request names it by `identity`. */
export interface StackView {
  number: number;
  trunk: string;
  /** Absent when no layer is open. */
  trunkMergeBase?: string;
  /** The top open layer's head. Absent when no layer is open. */
  tip?: string;
  identity: string;
  layers: StackLayer[];
}

export interface StackLayer {
  number: number;
  title: string;
  state: string;
  draft: boolean;
  merged: boolean;
  /** A merged layer whose changes did not reach the trunk; the open layer above it needs a rebase. */
  leftBehind: boolean;
  needsRebase: boolean;
  upToDate: boolean;
  /** GitHub answered for this layer and every layer below it. */
  readable: boolean;
  headSha: string;
  /** Where the layer's own diff starts. Absent for a merged, closed or unreadable layer. */
  layerBaseSha?: string;
  changedFiles: number;
}

/** A layer as GitHub has it now, in a stack_changed answer. */
export interface StackLayerState {
  number: number;
  state: string;
  baseRef: string;
  headSha: string;
}

export interface StackChangedError extends ApiError {
  stack: { number: number; layers: StackLayerState[] };
}

export interface RateLimitedError extends ApiError {
  retryAfterSeconds: number;
}

export interface StackCheck {
  current: boolean;
}

/** One label: a layer, a merged layer, the trunk, or unknown with a reason and the layers it concerns. */
export interface LabelValue {
  kind: 'layer' | 'already_merged' | 'trunk' | 'unknown' | (string & {});
  number?: number;
  reason?: string;
  layers?: number[];
}

/** Lines startLine to endLine, counted from 0, the end excluded. */
export interface LabelRun {
  startLine: number;
  endLine: number;
  label: LabelValue;
}

export interface FileLabels {
  path: string;
  default: LabelValue;
  runs: LabelRun[];
}

/** For one open layer's head: a line takes its run's label, else its file's default, else the layer's. */
export interface LayerLabels {
  default: LabelValue;
  files: FileLabels[];
}

export type EntryKind = 'text' | 'binary' | 'too_large' | 'other';

export interface TreeEntry {
  path: string;
  kind: EntryKind;
}

export interface Tree {
  entries: TreeEntry[];
}

export interface File {
  path: string;
  kind: EntryKind;
  /** Empty unless kind is "text". */
  text: string;
}

export interface Match {
  path: string;
  line: number;
  text: string;
}

export interface Search {
  query: string;
  pathPrefix: string;
  caseSensitive: boolean;
}

export interface SearchResult {
  matches: Match[];
  truncated: boolean;
}

export type IndexStateName = 'none' | 'running' | 'failed' | 'ready';

export interface IndexState {
  state: IndexStateName;
  /** Why there is no index although the index job succeeded. Empty otherwise. */
  reason: string;
  /** The workflow run on GitHub the state rests on. Empty when there is none. */
  runUrl: string;
  toolVersion: string;
  documents: number;
}

/** A span in a file. Lines count from 0, the end is exclusive, characters are UTF-16 code units. */
export interface Location {
  path: string;
  line: number;
  character: number;
  endLine: number;
  endCharacter: number;
  /** The commit the location is in, when it is not the one asked about: a use found at a stack's tip. */
  sha?: string;
  /** The layer label of the location's line, for a use found at a stack's tip. */
  layer?: LabelValue;
}

/**
 * Where a navigation result came from. A label names the source. It does not
 * say the result is correct: the index is built by CI and cannot be verified.
 */
export type Label = 'index' | 'text_search' | 'external' | 'none';

export interface Definition {
  label: Label;
  /** Filled when the label is "index". */
  targets: Location[];
  /** Filled when the label is "external". */
  package: string;
  version: string;
  /** Filled when the label is "text_search". */
  matches: Match[];
  truncated: boolean;
}

export interface References {
  label: Label;
  references: Location[];
  truncated: boolean;
  /** Always given beside the index's list: an index can cover part of a repository. */
  matches: Match[];
  matchesTruncated: boolean;
}

export type LookupKind = 'definition' | 'references';

/** A user saying a navigation result was wrong. It names the lookup and carries no text. */
export interface Report {
  sha: string;
  path: string;
  line: number;
  character: number;
  kind: LookupKind;
  label: Label;
}

/** An earlier question or answer. The page holds the conversation; the service keeps none of it. */
export interface AskMessage {
  role: 'user' | 'assistant';
  text: string;
}

/** The code the reader selected. `startLine` counts from 0 and `endLine` is exclusive. */
export interface AskSelection {
  sha: string;
  path: string;
  startLine: number;
  endLine: number;
}

export interface Ask {
  text: string;
  /** The pull request the reader has open, or 0. */
  pullNumber: number;
  history: AskMessage[];
  selection: AskSelection | null;
  /** The file the reader has open, or ''. The model is told its name. */
  path: string;
  /** The tab's stack snapshot, on a question asked from an open layer of a stack. */
  stack?: { number: number; identity: string };
}

/** A run of lines the model was given. `startLine` counts from 0 and `endLine` is exclusive. */
export interface Excerpt {
  sha: string;
  path: string;
  startLine: number;
  endLine: number;
}

/** Content the secrets scan held back from the model. */
export interface Withheld {
  what: string;
  reason: string;
}

export interface Waiting {
  seconds: number;
  reason: string;
}

/** Ends an answer that was completed. */
export interface Done {
  model: string;
  inputTokens: number;
  outputTokens: number;
  reasoningTokens: number;
  modelCalls: number;
}

/** Why an answer ended without being completed. */
export type StopOutcome =
  | 'rate_limited'
  | 'quota_exhausted'
  | 'limit_reached'
  | 'secret_blocked'
  | 'scan_failed'
  | 'refused'
  | 'provider_error';

/** Ends an answer that was not completed. */
export interface Stopped {
  outcome: StopOutcome | (string & {});
  message: string;
  retryAfterSeconds: number;
  resetAt: string;
}

/** The events of an answer's stream. Exactly one of `done` and `stopped` ends every stream. */
export type AnswerEvent =
  | { event: 'delta'; data: { text: string } }
  | { event: 'excerpt'; data: Excerpt }
  | { event: 'withheld'; data: Withheld }
  | { event: 'waiting'; data: Waiting }
  | { event: 'done'; data: Done }
  | { event: 'stopped'; data: Stopped };

/** Where the uses above a layer came from. */
export type AboveFrom = 'local_symbol' | 'no_index_yet' | 'index' | 'index_without_version' | 'text_search';

/** The uses one layer above added or changed. Number 0 groups lines whose layer is unknown. */
export interface LayerGroup {
  number: number;
  references: Location[];
}

/** Find-references on a layer's page: at the layer's head, and above it, at the stack's tip. */
export interface StackReferences {
  atLayer: References;
  above: LayerGroup[];
  /** Text matches at the tip on lines layers above changed, when aboveFrom is no_index_yet or text_search. */
  aboveMatches?: Match[];
  aboveFrom: AboveFrom;
  aboveTruncated?: boolean;
  /** Layers above that are out of date with the layer below them. */
  outOfDateAbove?: number[];
}
