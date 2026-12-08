// Package provergluecmd is the command csdfglue-prover, which runs the
// proof glue that needs no prover (csdf/bmc/proverglue,
// docs/GLUE_COMMANDS.md, Proof definitions).
package provergluecmd

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/proverglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfglue-prover"

// Summary is the line csdfhelp says the command in.
const Summary = "Runs the proof glue of Isabelle or Lean that needs no prover, answering defs with its DEFS and define with the atoms' texts and the functions' calls, and rendering and lifting markers, reading nothing in the prover's language."

// Options are the command's: the common options, the prover and DEFS,
// the path given, if any.
type Options struct {
	*tools.DefsOptions
	Prover target.Name
}

// NewCommandFunc composes csdfglue-prover's command function, for its main
// package, csdfhelp's registry and the tests.
func NewCommandFunc() cli.CommandFunc {
	return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
}

// NewParseOptionsFunc parses the command's options: PROVER, one of
// provermarkers.Provers, then at most one DEFS.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		provers := provermarkers.ProverList()
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %[1]s [options] PROVER [DEFS]

Runs the proof glue of PROVER, one of %[2]s, speaking the evaluator
protocol (docs/GLUE_CAPABILITIES.md): one JSON request per line on standard
input, one JSON answer per line on standard output. A tool starts it as the
command line of its -prover, or of its -evaluator for rendering.

It needs no prover, and reads nothing in the prover's language: define
answers an atom by its text and a function by its call, the function of
DEFS of that name applied to the parameters, and a type stays declared;
render and lift spell each construct as an application of the skeleton's
csdf_* constant (docs/NO_BUILTIN_SYNTAX.md, Proof glues). csdfglue-isabelle
and csdfglue-lean answer alike but lift and check with the prover itself.

DEFS is at most one file, a theory of the prover written by the user,
header included, such as CsdfDefs.thy or CsdfDefs.lean, importing the base
theory (Csdf_Value, CsdfValue) when it uses the value type or the builtins.
The glue answers defs with it verbatim under its base name, no file without
it; it does not parse it, the prover does. DEFS whose base name is not the
name of a theory, or is the base theory's, or that cannot be read, is
refused with exit 2 before hello is answered.

Options:
`, Name, provers)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target lean -prover 'lean=%s lean CsdfDefs.lean' -o obligation a.puml
`, Name)
		}
		opts, err := tools.ParseDefsOptions(flags, args)
		if err != nil {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: %w", err)
		}
		if opts.Common.Help || opts.Common.Version {
			return &Options{DefsOptions: opts}, nil
		}
		if len(opts.DEFS) == 0 {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: no PROVER: give one of %s", provers)
		}
		prover, defs := target.Name(opts.DEFS[0]), opts.DEFS[1:]
		if !slices.Contains(provermarkers.Provers, prover) {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: no proof glue of %q: the provers are %s", prover, provers)
		}
		if len(defs) > 1 {
			return nil, fmt.Errorf("provergluecmd.NewParseOptionsFunc: the proof glue takes at most one DEFS, not %d", len(defs))
		}
		opts.DEFS = defs
		return &Options{DefsOptions: opts, Prover: prover}, nil
	}
}

// NewMainFunc runs the glue on the standard streams; DEFS it cannot start
// with is exit 2 before hello is answered.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if tools.Convention(proverglue.Convention(opts.Prover)).Print(opts.Convention, inout.Stdout) {
			return nil
		}
		files := map[string]string{}
		if len(opts.DEFS) == 1 {
			var err error
			files, err = proverglue.Files(opts.Prover, opts.DEFS[0])
			var pe *fs.PathError
			if errors.As(err, &pe) {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: cannot read the DEFS %s: %v", Name, opts.DEFS[0], pe.Err)}
			}
			if err != nil {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", Name, err)}
			}
		}
		g, err := proverglue.New(opts.Prover, files)
		if err != nil {
			return fmt.Errorf("provergluecmd.NewMainFunc: %w", err)
		}
		if err := g.Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}
