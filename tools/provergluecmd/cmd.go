// Package provergluecmd is the commands csdfglue-isabelle-noprover and
// csdfglue-lean-noprover, which run the proof glue of their prover that
// needs no prover (csdf/bmc/proverglue, docs/GLUE_COMMANDS.md, Proof
// definitions).
package provergluecmd

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/proverglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the name of the command of the proof glue of prover that needs
// no prover.
func Name(prover target.Name) string { return "csdfglue-" + string(prover) + "-noprover" }

// Summary is the line csdfhelp says the command of prover in.
func Summary(prover target.Name) string {
	title, err := target.Title(prover)
	if err != nil {
		panic(fmt.Sprintf("provergluecmd.Summary: %v", err))
	}
	return "Runs the proof glue of " + title + " that needs no prover, answering defs with its DEFS and define with the atoms' texts and the functions' calls, and rendering and lifting markers, reading nothing in the prover's language."
}

// Options are the command's: the common options and DEFS, the path
// given, if any.
type Options = tools.DefsOptions

// NewCommandFunc composes the command function of the proof glue of prover
// that needs no prover, for its main package, csdfhelp's registry and the
// tests.
func NewCommandFunc(prover target.Name) cli.CommandFunc {
	return tools.NewCommandFunc(NewParseOptionsFunc(prover), NewMainFunc(prover))
}

// NewParseOptionsFunc parses the options of the command of prover: the
// DEFS, which proverglue.Open checks.
func NewParseOptionsFunc(prover target.Name) cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name(prover), flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		convention, err := proverglue.Convention(prover)
		if err != nil {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: %w", err)
		}
		title, err := target.Title(prover)
		if err != nil {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: %w", err)
		}
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %[1]s [options] [DEFS]

Runs the proof glue of %[2]s that needs no prover, speaking the evaluator
protocol (docs/GLUE_CAPABILITIES.md): one JSON request per line on standard
input, one JSON answer per line on standard output. A tool starts it as the
command line of its -prover, or of its -evaluator for rendering.

It needs no prover, and reads nothing in the prover's language: define
answers an atom by its text and a function by its call, the function of
DEFS of that name applied to the parameters, and a type stays declared;
render and lift spell each construct as an application of the skeleton's
csdf_* constant (docs/NO_BUILTIN_SYNTAX.md, Proof glues). csdfglue-%[3]s
answers alike but lifts and checks with the prover itself.

DEFS is at most one file, a theory of the prover written by the user,
header included, such as CsdfDefs.thy or CsdfDefs.lean, importing the base
theory (Csdf_Value, CsdfValue) when it uses the value type or the builtins.
The glue answers defs with it verbatim under its base name, no file without
it; it does not parse it, the prover does. DEFS whose base name is not the
name of a theory, or is the base theory's, or that cannot be read, is
refused with exit 2 before hello is answered.

Options:
`, Name(prover), title, prover)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target %[2]s -prover '%[2]s=%[1]s %[3]s' -o obligation a.puml
`, Name(prover), prover, convention)
		}
		opts, err := tools.ParseDefsOptions(flags, args)
		if err != nil {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// NewMainFunc runs the glue of prover on the standard streams; DEFS it
// cannot start with is exit 2 before hello is answered.
func NewMainFunc(prover target.Name) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		convention, err := proverglue.Convention(prover)
		if err != nil {
			return fmt.Errorf("provergluecmd.NewMainFunc: %w", err)
		}
		if tools.Convention(convention).Print(opts.Convention, inout.Stdout) {
			return nil
		}
		g, err := proverglue.Open(prover, opts.DEFS...)
		var pe *fs.PathError
		if errors.As(err, &pe) {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: cannot read the DEFS %s: %v", Name(prover), opts.DEFS[0], pe.Err)}
		}
		var de *proverglue.DefsError
		if errors.As(err, &de) {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", Name(prover), err)}
		}
		if err != nil {
			return fmt.Errorf("provergluecmd.NewMainFunc: %w", err)
		}
		if err := g.Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}
