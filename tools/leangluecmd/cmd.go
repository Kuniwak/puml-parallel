// Package leangluecmd is the command csdfglue-lean, which runs the Lean
// glue (csdf/bmc/leanglue, docs/GLUE_COMMANDS.md, Proof definitions).
package leangluecmd

import (
	"errors"
	"flag"
	"fmt"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfglue-lean"

// Summary is the line csdfhelp says the command in.
const Summary = "Runs the proof glue of Lean, answering prelude and define with its DEFS, rendering and lifting markers, and linting an atom's syntax (Lean, built by lake build)."

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// DEFS are the paths given.
	DEFS []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %s [options] [DEFS]

Runs the proof glue of the language lean, speaking the evaluator protocol
(docs/GLUE_CAPABILITIES.md): one JSON request per line on standard input, one
JSON answer per line on standard output. A tool starts it as the command
line of its -prover, or of its -evaluator for rendering and lint.

DEFS is at most one file, Lean text with no import, such as defs.lean,
written by the user. The glue answers prelude with it verbatim, the empty
text without it, which the tool puts after the skeleton's value type and
builtins. A name of the skeleton begins csdf_, and val, Val and the other
names of the value type and the builtins are reserved: DEFS defines none of
them. define answers an atom by its text and a function by its call, the
function of DEFS of that name applied to the parameters; a type stays
declared. lint parses an atom as a term of Lean under the notation DEFS
declares, without elaborating it. DEFS that cannot be read is refused with
exit 2 before hello is answered.

The glue is a program of Lean 4, not of this binary: build it with
`+"`lake build`"+` in csdf/bmc/leanglue of a checkout of this repository, which
writes .lake/build/bin/leanglue, and name it with $%s, a path or a
name on the PATH, else leanglue on the PATH. It parses atoms under the Init
of the toolchain it was built with, or of $LEAN_SYSROOT.

Options:
`, Name, leanglue.Choice.Variable)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target lean -prover '%s defs.lean' a.puml
`, Name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("leangluecmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("leangluecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		return &Options{Common: common, DEFS: flags.Args()}, nil
	}
}

// NewMainFunc runs the Lean glue on the standard streams, its exit status
// the glue's; a glue that cannot be found or started exits 2, as one
// failing before hello does.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		glue, err := csdfbmc.Command(leanglue.Choice, inout.Env)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v; build the Lean glue with lake build in csdf/bmc/leanglue (%s -h)", Name, err, Name)}
		}
		cmd := exec.Command(glue, opts.DEFS...)
		cmd.Stdin = inout.Stdin
		cmd.Stdout = inout.Stdout
		cmd.Stderr = inout.Stderr
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				// The glue has said what went wrong.
				return &tools.ExitStatusError{Status: exit.ExitCode()}
			}
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: cannot run %s: %v", Name, glue, err)}
		}
		return nil
	}
}
