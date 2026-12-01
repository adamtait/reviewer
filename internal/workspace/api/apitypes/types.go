// SPDX-License-Identifier: MIT

// Package apitypes defines every body the workspace's HTTP API sends or
// accepts.
//
// The web application's types in web/src/api/types.ts mirror these by hand, the
// way the TypeScript plugin mirrors the plugin protocol. What keeps the two
// honest is the set of example responses under ../testdata/examples: the handler
// tests must produce them, and the web application's tests are served them.
package apitypes

// Error is the body of every response that is not a success.
type Error struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody says what went wrong, for a program (Code) and for a person
// (Message).
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error codes. A client switches on these, never on Message.
const (
	CodeBadRequest    = "bad_request"
	CodeSignedOut     = "signed_out"
	CodeNotFound      = "not_found"
	CodeTooLarge      = "too_large"
	CodeGitHubFailed  = "github_failed"
	CodeGitHubTimeout = "github_timeout"
	CodeInternal      = "internal"

	// The ways a sign-in is refused. Each has a different fix, so each
	// has its own code and the sign-in page explains each in its own words.
	CodeNotFineGrained = "not_fine_grained"
	CodeRejected       = "rejected"
	CodeNoRepository   = "no_repository"
	// CodeNotListed: the workspace admits listed accounts only.
	CodeNotListed = "not_listed"

	// The stack routes' own refusals (docs/designs/pr-stacks.md, S2).
	// CodeStackChanged comes with a StackChangedError body, and
	// CodeGitHubRateLimited with a RateLimitedError body.
	CodeStackChanged      = "stack_changed"
	CodeStackTooLong      = "stack_too_long"
	CodeGitHubRateLimited = "github_rate_limited"
)

// TokenRequest is the body of a sign-in.
type TokenRequest struct {
	Token string `json:"token"`
}

// RepositoryRef names a repository, and says whether questions can be asked
// about it: whether it has a model provider configured.
type RepositoryRef struct {
	Owner     string `json:"owner"`
	Name      string `json:"name"`
	Assistant bool   `json:"assistant"`
}

// Me is the signed-in user and the connected repositories they can read. A
// repository the user cannot read is absent, not marked: the list must not
// reveal what is connected.
type Me struct {
	Login        string          `json:"login"`
	Repositories []RepositoryRef `json:"repositories"`
}

// Health is the body of the health address.
type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// PullSummary is one row of the list of open pull requests.
type PullSummary struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Draft  bool   `json:"draft"`
	// HeadSHA is the full hash of the commit the pull request proposes.
	HeadSHA string `json:"headSha"`
	// UpdatedAt is RFC 3339, in UTC.
	UpdatedAt string `json:"updatedAt"`
	// Stack is the pull request's place in a GitHub stack, when it is in one
	// and that stack's pages show it, so the list can group a stack's layers.
	Stack *StackRef `json:"stack,omitempty"`
}

// PullList is the open pull requests of one repository, most recently updated
// first. Truncated says the repository has more than were listed.
type PullList struct {
	Pulls     []PullSummary `json:"pulls"`
	Truncated bool          `json:"truncated"`
}

// The ways a pull request changes a file.
const (
	StatusAdded    = "added"
	StatusModified = "modified"
	StatusDeleted  = "deleted"
	StatusRenamed  = "renamed"
)

// ChangedFile is one file a pull request changes.
type ChangedFile struct {
	Path string `json:"path"`
	// PreviousPath is set for a renamed file: where its old version is read
	// from, at the merge base. Empty otherwise.
	PreviousPath string `json:"previousPath"`
	Status       string `json:"status"`
}

// PullView is what the top of a pull request shows, and what the diff is drawn
// between: the file texts at MergeBaseSHA and at HeadSHA.
type PullView struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	// Body is the description as its author wrote it. The page draws it as
	// GitHub-flavoured Markdown, through an allowlist; it is never put into the
	// page as HTML.
	Body   string `json:"body"`
	Author string `json:"author"`
	// State is "open" or "closed". A merged pull request is closed.
	State        string        `json:"state"`
	Draft        bool          `json:"draft"`
	HeadSHA      string        `json:"headSha"`
	BaseRef      string        `json:"baseRef"`
	MergeBaseSHA string        `json:"mergeBaseSha"`
	Files        []ChangedFile `json:"files"`
	// FilesTruncated says the pull request changes more files than are listed.
	FilesTruncated bool `json:"filesTruncated"`
	// WebURL is the pull request on GitHub.
	WebURL string `json:"webUrl"`
	// Stack is the pull request's place in a GitHub stack, when it is in one
	// and stack support is on.
	Stack *StackRef `json:"stack,omitempty"`
	// StackUnavailable says why a pull request in a stack gets no stack view,
	// when that is something the reader should see.
	StackUnavailable *StackUnavailable `json:"stackUnavailable,omitempty"`
}

// StackRef is a pull request's place in a stack: the stack's number, this pull
// request's position counted from 1 at the bottom, how many it holds, and the
// trunk the stack merges into.
type StackRef struct {
	Number   int    `json:"number"`
	Position int    `json:"position"`
	Size     int    `json:"size"`
	Trunk    string `json:"trunk"`
}

// StackUnavailable is why there is no stack view, in words for the reader.
type StackUnavailable struct {
	Reason string `json:"reason"`
}

// StackView is a stack's snapshot: every layer bottom to top, and the
// identity the stack-wide routes are asked with. The trunk's tip is not in
// it: it can move without the identity changing.
type StackView struct {
	Number int    `json:"number"`
	Trunk  string `json:"trunk"`
	// TrunkMergeBase is the bottom open layer's base commit, and Tip the top
	// open layer's head. Both are absent when no layer is open.
	TrunkMergeBase string       `json:"trunkMergeBase,omitempty"`
	Tip            string       `json:"tip,omitempty"`
	Identity       string       `json:"identity"`
	Layers         []StackLayer `json:"layers"`
}

// StackLayer is one layer of a snapshot.
type StackLayer struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Draft  bool   `json:"draft"`
	Merged bool   `json:"merged"`
	// LeftBehind marks a merged layer whose changes did not reach the trunk;
	// the open layer above it has NeedsRebase.
	LeftBehind  bool `json:"leftBehind"`
	NeedsRebase bool `json:"needsRebase"`
	// UpToDate: the layer contains the head of the layer below, or the trunk.
	UpToDate bool `json:"upToDate"`
	// Readable: GitHub answered for this layer and every layer below it.
	Readable bool   `json:"readable"`
	HeadSHA  string `json:"headSha"`
	// LayerBaseSHA is where the layer's own diff starts; absent for a merged,
	// closed or unreadable layer.
	LayerBaseSHA string `json:"layerBaseSha,omitempty"`
	ChangedFiles int    `json:"changedFiles"`
}

// StackLayerState is a layer as GitHub has it now, in a StackChanged.
type StackLayerState struct {
	Number  int    `json:"number"`
	State   string `json:"state"`
	BaseRef string `json:"baseRef"`
	HeadSHA string `json:"headSha"`
}

// StackChanged is GitHub's current stack, for the browser to compare with its
// snapshot and name the layers that moved.
type StackChanged struct {
	Number int               `json:"number"`
	Layers []StackLayerState `json:"layers"`
}

// StackChangedError is the body of a 409 stack_changed.
type StackChangedError struct {
	Error ErrorBody    `json:"error"`
	Stack StackChanged `json:"stack"`
}

// RateLimitedError is the body of a 503 github_rate_limited.
type RateLimitedError struct {
	Error             ErrorBody `json:"error"`
	RetryAfterSeconds int       `json:"retryAfterSeconds"`
}

// LayerLabels is, for one open layer's head, which layer each changed line
// came from. A line takes its run's label, else its file's default, else the
// layer's default.
type LayerLabels struct {
	Default LabelValue   `json:"default"`
	Files   []FileLabels `json:"files"`
}

// FileLabels is one file's labels: a default and runs, in order.
type FileLabels struct {
	Path    string     `json:"path"`
	Default LabelValue `json:"default"`
	Runs    []LabelRun `json:"runs"`
}

// LabelRun is lines StartLine to EndLine, counted from 0, EndLine excluded.
type LabelRun struct {
	StartLine int        `json:"startLine"`
	EndLine   int        `json:"endLine"`
	Label     LabelValue `json:"label"`
}

// LabelValue is one label: "layer" or "already_merged" with the layer's
// Number, "trunk", or "unknown" with a Reason (a stackmap.Reason) and the
// Layers it concerns.
type LabelValue struct {
	Kind   string `json:"kind"`
	Number int    `json:"number,omitempty"`
	Reason string `json:"reason,omitempty"`
	Layers []int  `json:"layers,omitempty"`
}

// Where the uses above a layer came from (StackReferences.AboveFrom).
const (
	// AboveLocalSymbol: the symbol is local to its file; no lookup above.
	AboveLocalSymbol = "local_symbol"
	// AboveNoIndexYet: the tip has no index yet; text matches at the tip.
	AboveNoIndexYet = "no_index_yet"
	// AboveIndex: the tip's index, by symbol.
	AboveIndex = "index"
	// AboveIndexWithoutVersion: the tip's index, by symbol with its
	// package version left out, because a layer changed the version.
	AboveIndexWithoutVersion = "index_without_version"
	// AboveTextSearch: the tip's index found none; text matches at the tip.
	AboveTextSearch = "text_search"
)

// StackReferences is find-references on a layer's page: the uses at the
// layer's head, and the uses that layers above it add or change, found at the
// stack's tip and grouped by layer.
type StackReferences struct {
	AtLayer References   `json:"atLayer"`
	Above   []LayerGroup `json:"above"`
	// AboveMatches are text matches at the tip on lines layers above changed,
	// given when AboveFrom is "no_index_yet" or "text_search".
	AboveMatches   []Match `json:"aboveMatches,omitempty"`
	AboveFrom      string  `json:"aboveFrom"`
	AboveTruncated bool    `json:"aboveTruncated,omitempty"`
	// OutOfDateAbove lists layers above that are out of date with the layer
	// below them: the tip may lack their newest version of the code.
	OutOfDateAbove []int `json:"outOfDateAbove,omitempty"`
}

// LayerGroup is the uses one layer above added or changed. Number 0 groups
// uses on lines whose layer is unknown.
type LayerGroup struct {
	Number     int        `json:"number"`
	References []Location `json:"references"`
}

// StackCheck is the guard's answer when the reader's snapshot is current.
type StackCheck struct {
	Current bool `json:"current"`
}

// The kinds of entry in a commit.
const (
	KindText     = "text"
	KindBinary   = "binary"
	KindTooLarge = "too_large"
	KindOther    = "other"
)

// TreeEntry is one path in a commit.
type TreeEntry struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// Tree is every path in a commit, sorted.
type Tree struct {
	Entries []TreeEntry `json:"entries"`
}

// File is one file at a commit. Text is empty unless Kind is "text".
type File struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Match is one line that contains a search's text. Line counts from 0.
type Match struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Search is the body of a search request. It travels in the body and not the
// address so that what a user searched for is not in the platform's request log.
type Search struct {
	// Query is matched literally. At least 2 characters.
	Query         string `json:"query"`
	PathPrefix    string `json:"pathPrefix"`
	CaseSensitive bool   `json:"caseSensitive"`
}

// SearchResult is the matching lines, in path order. Truncated says the search
// stopped at its limit with more to find.
type SearchResult struct {
	Matches   []Match `json:"matches"`
	Truncated bool    `json:"truncated"`
}

// The states of a commit's navigation index.
const (
	IndexNone    = "none"
	IndexRunning = "running"
	IndexFailed  = "failed"
	IndexReady   = "ready"
)

// IndexState says whether a commit has a navigation index.
type IndexState struct {
	State string `json:"state"`
	// Reason says why there is no index although the index job succeeded.
	Reason string `json:"reason"`
	// RunURL is the workflow run on GitHub that the state rests on: the one
	// that built the index, is building it, or failed. Empty when there is none.
	RunURL string `json:"runUrl"`
	// ToolVersion and Documents describe a loaded index.
	ToolVersion string `json:"toolVersion"`
	Documents   int    `json:"documents"`
}

// Location is a span in a file at the commit asked about. Lines count from 0,
// the end is exclusive, and characters are UTF-16 code units.
type Location struct {
	Path         string `json:"path"`
	Line         int    `json:"line"`
	Character    int    `json:"character"`
	EndLine      int    `json:"endLine"`
	EndCharacter int    `json:"endCharacter"`
	// SHA is the commit the location is in, when it is not the one asked
	// about: a use found at a stack's tip. The page opens it there.
	SHA string `json:"sha,omitempty"`
	// Layer is the layer label of the location's line, for a use found at a
	// stack's tip.
	Layer *LabelValue `json:"layer,omitempty"`
}

// Where a navigation result came from. A label names the source. It does not
// say the result is correct: the index cannot be verified.
const (
	LabelIndex      = "index"
	LabelTextSearch = "text_search"
	LabelExternal   = "external"
	LabelNone       = "none"
)

// Definition answers "where is this defined".
type Definition struct {
	Label string `json:"label"`
	// Targets is filled when Label is "index".
	Targets []Location `json:"targets"`
	// Package and Version are filled when Label is "external".
	Package string `json:"package"`
	Version string `json:"version"`
	// Matches is filled when Label is "text_search".
	Matches []Match `json:"matches"`
	// Truncated says the text search stopped at its limit.
	Truncated bool `json:"truncated"`
}

// References answers "where is this used". The text matches are always given
// beside the index's list, because an index can cover part of a repository.
type References struct {
	Label      string     `json:"label"`
	References []Location `json:"references"`
	// Truncated says the index held more references than are listed.
	Truncated bool    `json:"truncated"`
	Matches   []Match `json:"matches"`
	// MatchesTruncated says the text search stopped at its limit.
	MatchesTruncated bool `json:"matchesTruncated"`
}

// The kinds of lookup a report can be about.
const (
	KindDefinition = "definition"
	KindReferences = "references"
)

// Report is a user saying a navigation result was wrong. It names the lookup
// and carries no text: it is written to the log, and the log holds nothing a
// user typed.
type Report struct {
	SHA       string `json:"sha"`
	Path      string `json:"path"`
	Line      int    `json:"line"`
	Character int    `json:"character"`
	// Kind is "definition" or "references".
	Kind string `json:"kind"`
	// Label is the label the wrong result carried.
	Label string `json:"label"`
}

// CodeNoAssistant: the repository has no model provider configured.
const CodeNoAssistant = "no_assistant"

// AskMessage is an earlier question or answer. The browser holds the
// conversation and sends it with each question; the service keeps none of it.
type AskMessage struct {
	// Role is "user" or "assistant".
	Role string `json:"role"`
	Text string `json:"text"`
}

// AskSelection is the code the reader selected. StartLine counts from 0 and
// EndLine is exclusive.
type AskSelection struct {
	SHA       string `json:"sha"`
	Path      string `json:"path"`
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
}

// Ask is one question.
type Ask struct {
	Text string `json:"text"`
	// PullNumber is the pull request the reader has open, or 0.
	PullNumber int           `json:"pullNumber"`
	History    []AskMessage  `json:"history"`
	Selection  *AskSelection `json:"selection"`
	// Path is the file the reader has open, or empty. The model is told its
	// name, so that "this file" in a question means something.
	Path string `json:"path"`
	// Stack is the reader's stack snapshot, on a question asked from an open
	// layer of a stack. Such a question passes the stack guard and is offered
	// the stack tools.
	Stack *AskStack `json:"stack,omitempty"`
}

// AskStack names a question's stack snapshot.
type AskStack struct {
	Number   int    `json:"number"`
	Identity string `json:"identity"`
}

// The events of an answer's stream. Each is sent as one server-sent event
// whose name is the constant and whose data is the type beside it. Exactly one
// of "done" and "stopped" ends every stream.
const (
	EventDelta    = "delta"
	EventExcerpt  = "excerpt"
	EventWithheld = "withheld"
	EventWaiting  = "waiting"
	EventDone     = "done"
	EventStopped  = "stopped"
)

// Delta is more of the answer.
type Delta struct {
	Text string `json:"text"`
}

// Excerpt is a run of lines the model was given. StartLine counts from 0 and
// EndLine is exclusive.
type Excerpt struct {
	SHA       string `json:"sha"`
	Path      string `json:"path"`
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
}

// Withheld is content the secrets scan held back from the model.
type Withheld struct {
	What   string `json:"what"`
	Reason string `json:"reason"`
}

// Waiting says the assistant is sitting out a wait the provider named.
type Waiting struct {
	Seconds int    `json:"seconds"`
	Reason  string `json:"reason"`
}

// Done ends an answer that was completed.
type Done struct {
	Model           string `json:"model"`
	InputTokens     int    `json:"inputTokens"`
	OutputTokens    int    `json:"outputTokens"`
	ReasoningTokens int    `json:"reasoningTokens"`
	ModelCalls      int    `json:"modelCalls"`
}

// Stopped ends an answer that was not completed. Outcome is one of
// rate_limited, quota_exhausted, limit_reached, secret_blocked, scan_failed,
// refused and provider_error.
type Stopped struct {
	Outcome string `json:"outcome"`
	Message string `json:"message"`
	// RetryAfterSeconds and ResetAt are set when the provider named a wait.
	RetryAfterSeconds int    `json:"retryAfterSeconds"`
	ResetAt           string `json:"resetAt"`
}
