// SPDX-License-Identifier: MIT

// Command reviewer runs an advisory code review over a pull request or a local
// diff.
//
// It never blocks a build: whatever it finds, and whatever fails while it looks,
// it exits 0 (ADR-0009). The single exception is a usage error, which exits 2 —
// a mistyped flag should not be silently treated as a clean review.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/adamtait/reviewer/pkg/plugin"
)

// protocolVersion is reported by --version: the compatibility question a plugin
// author asks is which protocol, not which release (ADR-0026).
const protocolVersion = plugin.Protocol

// version is overwritten at release time by the linker.
var version = "dev"

// The two non-zero statuses this program may return. A review is neither: it exits
// 0 whatever it finds (ADR-0009).
const (
	// exitUsage is a mistyped command line.
	exitUsage = 2
	// exitCheckFailed is a check command whose subject failed.
	exitCheckFailed = 1
)

// stdin is what `init` reads a provider choice from. A package variable rather
// than a parameter threaded through run: only one subcommand asks anything, and
// widening run's signature for it would touch every call site that does not.
var stdin io.Reader = os.Stdin

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, os.Getenv); err != nil {
		fmt.Fprintf(os.Stderr, "reviewer: %v\n", err)
		os.Exit(exitCode(err))
	}
}

// exitCode is the status run's error exits with. Separate from main so that a
// test can check the status a check command's failure becomes, not only the
// error it returns.
func exitCode(err error) int {
	var usageErr errUsage
	if errors.As(err, &usageErr) {
		return exitUsage
	}
	var checkErr errCheckFailed
	if errors.As(err, &checkErr) {
		return exitCheckFailed
	}
	// Everything else is a failure to review, not a review that failed.
	return 0
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, getenv func(string) string) error {
	o, err := parse(args, stderr)
	if err != nil {
		return err
	}
	if o.version {
		_, err := fmt.Fprintf(stdout, "reviewer %s (plugin protocol %d)\n", version, protocolVersion)
		return err
	}
	if o.subcommand == "metrics" {
		return metrics(ctx, o, stdout, stderr, getenv)
	}
	if o.subcommand == "outcomes" {
		return outcomes(ctx, o, stdout, stderr, getenv)
	}
	if strings.HasPrefix(o.subcommand, "incident ") {
		return incident(ctx, o, stdout, getenv)
	}
	if o.subcommand == "release" {
		return release(ctx, o, stdout, stderr, getenv)
	}
	if o.subcommand == "baseline" {
		return baseline(ctx, o, stdout, stderr, getenv)
	}
	if o.subcommand == "rules test" {
		return rulesTest(ctx, o, stdout, stderr, getenv)
	}
	if o.subcommand == "risk" {
		return runRisk(ctx, o, stdout, stderr, getenv)
	}
	if o.subcommand == "owners check" {
		return ownersCheck(o, stdout, getenv)
	}
	if o.subcommand == "init" {
		return initialize(o, stdin, stdout, stderr)
	}
	if o.subcommand == "watch" {
		return watch(ctx, o, stdout, stderr, getenv)
	}
	return review(ctx, o, stdout, stderr, getenv)
}
