// Package leangluecmd is the command csdfglue-lean, which runs the Lean
// glue (csdf/bmc/leanglue, docs/GLUE_COMMANDS.md, Proof definitions).
package leangluecmd

import (
	"flag"
	"fmt"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfglue-lean"

// Summary is the line csdfhelp says the command in.
const Summary = "Runs the proof glue of Lean, answering defs and define with its DEFS, rendering and lifting markers, and linting an atom's syntax (Lean, built by lake build)."

// Options are the command's: the common options and DEFS, the paths
// given.
type Options = tools.DefsOptions

// NewCommandFunc composes csdfglue-lean's command function, for its main
// package and csdfhelp's registry: the Lean glue is the leanglue on the
// PATH.
func NewCommandFunc() cli.CommandFunc {
	return newCommandFunc(func() (string, error) { return gluelaunch.LookPath(leanglue.Command) })
}

// newCommandFunc is the command function finding the Lean glue by find.
func newCommandFunc(find func() (string, error)) cli.CommandFunc {
	return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc(find))
}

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

DEFS is at most one file, a Lean module, imports included, importing the
base module CsdfValue when it uses the value type or the builtins, such as
CsdfDefs.lean, written by the user. The glue answers defs with it verbatim
under its base name, no file without it, which the tool writes beside the
skeleton's base module and obligation, the obligation importing it. A
name of the skeleton begins csdf_, and val, Val and the other names of the
value type and the builtins are reserved: DEFS defines none of them.
define answers an atom by its text and a function by its call, the
function of DEFS of that name applied to the parameters; a type stays
declared. lint parses an atom as a term of Lean under the syntax DEFS
declares, not reading the modules it imports, without elaborating it; it
runs none of the code of DEFS, elaborating only its commands declaring
syntax (docs/GLUE_CAPABILITIES.md), so an atom using syntax built from
another command, such as a parser defined by def, does not parse. DEFS
whose base name is not the name of a module, or is the base module's, or
that cannot be read, is refused with exit 2 before hello is answered.

The glue is a program of Lean 4, not of this binary: build it with
`+"`lake build`"+` in csdf/bmc/leanglue of a checkout of this repository, which
writes .lake/build/bin/leanglue, and put it on the PATH as %s. It parses atoms under the Init
of the toolchain it was built with, or of $LEAN_SYSROOT.

Options:
`, Name, leanglue.Command)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target lean -prover 'lean=%s CsdfDefs.lean' -o obligation a.puml
`, Name)
		}
		opts, err := tools.ParseDefsOptions(flags, args)
		if err != nil {
			return nil, fmt.Errorf("leangluecmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// NewMainFunc runs the Lean glue find finds on the standard streams, its
// exit status the glue's; a glue that cannot be found or started exits 2,
// as one failing before hello does.
func NewMainFunc(find func() (string, error)) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if tools.Convention(leanglue.Convention).Print(opts.Convention, inout.Stdout) {
			return nil
		}
		glue, err := find()
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v; build the Lean glue with lake build in csdf/bmc/leanglue (%s -h)", Name, err, Name)}
		}
		cmd := exec.Command(glue, opts.DEFS...)
		return tools.RunPassthrough(cmd, inout, (*exec.Cmd).Run, fmt.Sprintf("%s: cannot run %s", Name, glue))
	}
}
