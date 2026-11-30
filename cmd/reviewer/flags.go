// SPDX-License-Identifier: MIT

package main

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
)

// defaultBase is what --base means when nobody said. For a pull request review it
// is replaced by the pull request's own base, so the default only matters for a
// local run.
const defaultBase = "main"

// options is the parsed command line.
type options struct {
	subcommand   string
	statePath    string
	root         string
	base         string
	staged       bool
	pr           int
	config       string
	reporter     string
	only         []string
	skip         []string
	dryRun       bool
	force        bool
	provider     string
	rulesDir     string
	write        bool
	noInvalidate bool
	since        string
	repo         string
	format       string
	allowlist    []string
	unreviewed   bool
	byBot        bool
	snapshot     string
	agents       string
	from         string
	to           string
	deployment   int64
	source       string
	incidentID   string
	environment  string
	started      string
	shipped      string
	title        string
	note         string
	yes          bool
	version      bool
}

const usage = `reviewer — advisory code review over a pull request or a local diff

usage:
  reviewer [flags]

flags:
  --root DIR        repository to review (default: the working directory)
  --base REF        review the diff against this ref's merge base (default: main)
  --staged          review the staged changes instead of a branch diff
  --pr N            review pull request N
  --config PATH     configuration file (default: .review/config.yaml under --root)
  --reporter NAME   text, rdjson or github (default: text)
  --dry-run         with --reporter github or risk, print what would be posted and
                    post nothing; with init, print the plan and write nothing
  --force           with init, replace files that already exist
  --rules DIR       with rules test, the rule directory (default: .review/rules)
  --write           with baseline, record the measurement
  --since WINDOW    with metrics or outcomes, how far back to look: 7d, 2w, 36h
                    (default: 7d for metrics, 90d for outcomes)
  --repo OWNER/NAME with metrics, outcomes, release or incident, the repository, overriding config
  --format NAME     with metrics, outcomes or release, markdown or csv (default: markdown)
  --allowlist DIR   with outcomes, a directory whose files count as docs-only,
                    such as docs/. Repeatable. A directory, never a file
                    extension
  --only-unreviewed with outcomes, list only the merged pull requests no
                    human reviewed: the ones to sample by hand
  --by-bot          with outcomes, one row per bot account: what merged, what
                    was reverted or hotfixed, what a person sent back. The
                    record a bot is onboarded to the agent register with
  --owners-snapshot FILE
                    with outcomes, the ownership snapshot rule stage 1 reads
                    (.review/owners-snapshot.yaml); without it, stage 1 fails
                    every pull request with no-owners-snapshot
  --agents FILE     with outcomes, the agent register rule stage 1 reads
                    (.review/agents.yaml); without it, no bot passes stage 1
  --from REF, --to REF
                    with release, the range to list: two tags, two commits
  --deployment ID   with release, list what a GitHub deployment shipped: the
                    range since the last successful deployment to the same
                    environment
  --source NAME, --id ID
                    with incident, the tool the incident comes from and its own
                    ID for it, which keys the issue: opening twice opens one
  --environment ENV, --started TIME, --shipped TEXT, --title TEXT, --note TEXT
                    with incident open, where it is happening, when it began
                    (RFC 3339, or a UTC date and time; default now), the
                    suspected deployment, release or commit, a title and a
                    description. --note with incident resolve is added to the
                    closing comment
  --no-invalidate   skip the model lane's second, disproving pass. For debugging
                    what the first pass produces; the run says its findings are
                    unchecked
  --provider NAME   with init, configure this model access path. One of
                    openai-compatible, openai, gemini, anthropic, claude-code, codex
  --yes             with init, do not prompt; leave the model lane unconfigured
                    unless --provider says otherwise
  --only IDs        run only these analyzers, comma-separated
  --skip IDs        run everything except these analyzers, comma-separated
  --version         print the version and exit

subcommands:
  metrics           acceptance by rule: how many of this tool's findings anybody
                    acted on, so a rule nobody wants can be deleted on evidence

  outcomes          what happened to merged pull requests: time to first
                    approval, docs-only candidates, reverts, later changes to
                    their lines and hotfixes, whether the first review changed
                    anything, risk records and risk/ labels. Read-only

  incident open, incident resolve
                    open or close an incident issue for another tool: an
                    incident tool's automation, a deploy pipeline or a person.
                    Needs a token with Issues write. Exits 1 if it could not

  release           what a deploy shipped: the merged pull requests between two
                    refs or in one deployment, unreviewed first, with their risk
                    labels and outcomes so far. Read-only

  baseline --write  record the type-coverage ratchet's mark, which future runs
                    compare against

  rules test        check this repository's rule pack: that it loads, that no two
                    rules share an id, that every rule has a matching and a
                    non-matching case, and that the patterns agree with them

  risk --pr N       attach the advisory risk record to pull request N: one
                    comment and risk/ labels saying where to look first. Its
                    inputs are read at the merge base, so the pull request
                    cannot change its own record. Decides nothing; exits 0

  owners check      check CODEOWNERS for the docs-only merge class: that the
                    first rule owns *, the file owns itself, every rule with no
                    owner is a directory, and nothing a model, an agent or the
                    build reads is left unowned. See docs/merge-classes.md

  init             inspect this repository and print what installing the
                    reviewer into it would change

  watch             review every open pull request that changed since the last
                    poll, then exit. Run it from launchd, systemd or cron —
                    scheduling is not this tool's job.

reviewer is advisory and never fails a build: it exits 0 whatever it finds.
A usage error exits 2. rules test and owners check are checks, not reviews:
they exit 1 when what they check fails.
`

// parse reads the command line. It returns an error only for genuine misuse,
// which is the sole path to a non-zero exit (ADR-0009).
// subcommands are recognised before flag parsing, because Go's flag package stops
// at the first positional argument — so `reviewer watch --dry-run` would leave
// --dry-run unparsed and report it as a stray argument.
var subcommands = map[string]bool{
	"init": true, "watch": true, "version": true, "rules": true, "baseline": true,
	"metrics": true, "outcomes": true, "release": true, "incident": true, "owners": true, "risk": true,
}

// twoWordSubcommands take a second bare word. Recognised before flag parsing for
// the same reason as the first: Go's flag package stops at the first positional
// argument, so `reviewer rules test --rules x` would otherwise leave both the word
// and the flag unparsed.
var twoWordSubcommands = map[string]map[string]bool{
	"rules":    {"test": true},
	"owners":   {"check": true},
	"incident": {"open": true, "resolve": true},
}

func parse(args []string, stderr io.Writer) (options, error) {
	var o options
	var only, skip string

	if len(args) > 0 && subcommands[args[0]] {
		o.subcommand = args[0]
		args = args[1:]
		if verbs, ok := twoWordSubcommands[o.subcommand]; ok {
			if len(args) == 0 {
				fmt.Fprint(stderr, usage)
				return options{}, errUsage{fmt.Errorf("%s needs a verb: %s", o.subcommand, verbList(verbs))}
			}
			if !verbs[args[0]] {
				fmt.Fprint(stderr, usage)
				return options{}, errUsage{fmt.Errorf("%s %q is not a thing; try %s", o.subcommand, args[0], verbList(verbs))}
			}
			o.subcommand += " " + args[0]
			args = args[1:]
		}
	}

	fs := flag.NewFlagSet("reviewer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }

	fs.StringVar(&o.root, "root", ".", "")
	fs.StringVar(&o.base, "base", defaultBase, "")
	fs.BoolVar(&o.staged, "staged", false, "")
	fs.IntVar(&o.pr, "pr", 0, "")
	fs.StringVar(&o.config, "config", "", "")
	fs.StringVar(&o.reporter, "reporter", "text", "")
	fs.StringVar(&only, "only", "", "")
	fs.StringVar(&skip, "skip", "", "")
	fs.StringVar(&o.statePath, "state", ".review/watch-state.json", "")
	fs.BoolVar(&o.dryRun, "dry-run", false, "")
	fs.BoolVar(&o.force, "force", false, "")
	fs.StringVar(&o.provider, "provider", "", "")
	fs.StringVar(&o.rulesDir, "rules", "", "")
	fs.BoolVar(&o.write, "write", false, "")
	fs.BoolVar(&o.noInvalidate, "no-invalidate", false, "")
	fs.StringVar(&o.since, "since", "", "")
	fs.StringVar(&o.repo, "repo", "", "")
	fs.StringVar(&o.format, "format", "", "")
	fs.Var((*repeated)(&o.allowlist), "allowlist", "")
	fs.BoolVar(&o.unreviewed, "only-unreviewed", false, "")
	fs.BoolVar(&o.byBot, "by-bot", false, "")
	fs.StringVar(&o.snapshot, "owners-snapshot", "", "")
	fs.StringVar(&o.agents, "agents", "", "")
	fs.StringVar(&o.from, "from", "", "")
	fs.StringVar(&o.to, "to", "", "")
	fs.Int64Var(&o.deployment, "deployment", 0, "")
	fs.StringVar(&o.source, "source", "", "")
	fs.StringVar(&o.incidentID, "id", "", "")
	fs.StringVar(&o.environment, "environment", "", "")
	fs.StringVar(&o.started, "started", "", "")
	fs.StringVar(&o.shipped, "shipped", "", "")
	fs.StringVar(&o.title, "title", "", "")
	fs.StringVar(&o.note, "note", "", "")
	fs.BoolVar(&o.yes, "yes", false, "")
	fs.BoolVar(&o.version, "version", false, "")

	if err := fs.Parse(args); err != nil {
		return options{}, errUsage{err}
	}
	if rest := fs.Args(); len(rest) > 0 {
		fmt.Fprint(stderr, usage)
		return options{}, errUsage{fmt.Errorf("unexpected argument %q", rest[0])}
	}
	// `reviewer version` and `--version` are both common; accept either.
	if o.subcommand == "version" {
		o.version = true
	}

	o.only = splitList(only)
	o.skip = splitList(skip)

	switch {
	case o.staged && o.pr != 0:
		return options{}, errUsage{fmt.Errorf("--staged and --pr describe different things to review")}
	case o.staged && o.subcommand == "watch":
		// watch sets --pr per pull request. With --staged also set, the staged
		// diff's findings would be posted onto every open pull request.
		return options{}, errUsage{fmt.Errorf("watch reviews pull requests; --staged reviews your index")}
	case len(o.only) > 0 && len(o.skip) > 0:
		return options{}, errUsage{fmt.Errorf("pass --only or --skip, not both")}
	case o.pr < 0:
		return options{}, errUsage{fmt.Errorf("--pr must be a positive pull request number")}
	case o.force && o.subcommand != "init":
		return options{}, errUsage{fmt.Errorf("--force applies to init, which decides what to overwrite")}
	case o.provider != "" && o.subcommand != "init":
		return options{}, errUsage{fmt.Errorf("--provider applies to init; a review reads the provider from config")}
	case o.rulesDir != "" && o.subcommand != "rules test":
		return options{}, errUsage{fmt.Errorf("--rules applies to `rules test`; a review reads the rule directory from config")}
	case o.write && o.subcommand != "baseline":
		return options{}, errUsage{fmt.Errorf("--write applies to baseline; a review never writes to the repository")}
	case o.since != "" && o.subcommand == "release":
		return options{}, errUsage{fmt.Errorf("release lists a range of refs or a deployment; --since applies to metrics and outcomes")}
	case (o.since != "" || o.format != "") && !measures(o.subcommand):
		return options{}, errUsage{fmt.Errorf("--since and --format apply to metrics, outcomes and release")}
	case (o.source != "" || o.incidentID != "" || o.environment != "" || o.started != "" || o.shipped != "" ||
		o.title != "" || o.note != "") && !strings.HasPrefix(o.subcommand, "incident "):
		return options{}, errUsage{fmt.Errorf("--source, --id, --environment, --started, --shipped, --title and --note apply to incident")}
	case (o.from != "" || o.to != "" || o.deployment != 0) && o.subcommand != "release":
		return options{}, errUsage{fmt.Errorf("--from, --to and --deployment apply to release")}
	case o.repo != "" && !measures(o.subcommand) && !strings.HasPrefix(o.subcommand, "incident "):
		return options{}, errUsage{fmt.Errorf("--repo applies to metrics, outcomes, release and incident; a review reads the repository from config")}
	case len(o.allowlist) > 0 && o.subcommand != "outcomes":
		return options{}, errUsage{fmt.Errorf("--allowlist applies to outcomes")}
	case o.unreviewed && o.subcommand != "outcomes":
		return options{}, errUsage{fmt.Errorf("--only-unreviewed applies to outcomes")}
	case (o.byBot || o.snapshot != "" || o.agents != "") && o.subcommand != "outcomes":
		return options{}, errUsage{fmt.Errorf("--by-bot, --owners-snapshot and --agents apply to outcomes")}
	case o.byBot && o.unreviewed:
		return options{}, errUsage{fmt.Errorf("--by-bot and --only-unreviewed are different reports; pass one")}
	case o.yes && o.subcommand != "init":
		return options{}, errUsage{fmt.Errorf("--yes applies to init, which is the only subcommand that asks anything")}
	}
	return o, nil
}

// measures reports whether a subcommand is one of the read-only measurements,
// which share --since, --format and --repo.
func measures(subcommand string) bool {
	return subcommand == "metrics" || subcommand == "outcomes" || subcommand == "release"
}

// repeated is a flag that may be given more than once, each value kept.
// Repeated rather than comma-separated like --only, because a comma is a legal
// character in a directory name and an analyzer id never contains one.
type repeated []string

func (r *repeated) String() string { return strings.Join(*r, ",") }

func (r *repeated) Set(v string) error {
	*r = append(*r, v)
	return nil
}

func splitList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func verbList(verbs map[string]bool) string {
	var names []string
	for verb := range verbs {
		names = append(names, verb)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// errUsage marks misuse of the command line. Exits 2.
type errUsage struct{ error }

func (e errUsage) Unwrap() error { return e.error }

// errCheckFailed marks a check command whose subject failed the check — a rule pack
// that is not ready, not a tool that is broken.
//
// A review exits 0 whatever it finds (ADR-0009), and that is about not blocking a
// pull request on an opinion. `rules test` is not a review: it is a check with a
// right answer, run by someone who wants to know, and it has to be usable in a
// script. So it exits 1, which is neither of the other two things.
type errCheckFailed struct{ error }

func (e errCheckFailed) Unwrap() error { return e.error }
