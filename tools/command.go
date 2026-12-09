// Package tools is the frame every command of the suite runs in: the command
// and subcommand functions, the common options (-help, -version, -log-level)
// and the small flag parsers the commands share, the exit status a tool ends
// with and the messages and warnings it prints. Reading inputs is toolinput,
// the glue options toolglue, the prover options toolprover and a page tool's
// options pageopts.
package tools

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

// CommonOptionsCarrier is implemented by every tool's parsed options so generic
// command plumbing can read the common options (e.g., the log level for
// debug-gated error formatting).
type CommonOptionsCarrier interface {
	CommonOptions() *CommonOptions
}

// NewCommandFunc wraps a parser and main function into a cli.CommandFunc. It
// prints "Error: <msg>" to stderr and exits 1 when either the parser or the
// main function returns an error. The message is the deepest wrapped error by
// default and the full chain under -debug, so internal package-qualified
// context stays out of normal output. Parse-time errors (before options are
// available) are always shown unwrapped. An error carrying an ExitStatusError
// exits with that status instead, and prints only the message it carries.
func NewCommandFunc[T CommonOptionsCarrier](parseOpts cli.ParseOptionsFunc[T], mainFunc cli.MainFunc[T]) cli.CommandFunc {
	return func(args []string, inout *cli.ProcInout) int {
		opts, err := parseOpts(args, inout)
		if err != nil {
			fmt.Fprintf(inout.Stderr, "Error: %s\n", UserFacingError(err, false))
			return 1
		}

		if err := mainFunc(opts, inout); err != nil {
			var exit *ExitStatusError
			if errors.As(err, &exit) {
				if exit.Message != "" {
					fmt.Fprintf(inout.Stderr, "Error: %s\n", exit.Message)
				}
				return exit.Status
			}
			fmt.Fprintf(inout.Stderr, "Error: %s\n", UserFacingError(err, debugEnabled(opts)))
			return 1
		}

		return 0
	}
}

func debugEnabled(opts CommonOptionsCarrier) bool {
	co := opts.CommonOptions()
	return co != nil && co.Debug()
}
