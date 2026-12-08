// Package isabellegluecmd is the command csdfglue-isabelle, which runs the
// Isabelle glue (csdf/bmc/isabelleglue, docs/GLUE_COMMANDS.md, Proof
// definitions).
package isabellegluecmd

import (
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfglue-isabelle"

// Summary is the line csdfhelp says the command in.
const Summary = "Runs the proof glue of Isabelle, answering defs with its DEFS and define with the atoms' texts and the functions' calls, and rendering and lifting markers with Isabelle's own inner syntax (Isabelle/ML, carried by the binary, run by isabelle)."

// Options are the command's: the common options and DEFS, the paths
// given.
type Options = tools.DefsOptions

// NewCommandFunc composes csdfglue-isabelle's command function,
// for its main package, csdfhelp's registry and the tests.
func NewCommandFunc() cli.CommandFunc {
	return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
}

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %s [options] [DEFS]

Runs the proof glue of the language isabelle, speaking the evaluator
protocol (docs/GLUE_CAPABILITIES.md): one JSON request per line on standard
input, one JSON answer per line on standard output. A tool starts it as the
command line of its -prover, or of its -evaluator for rendering.

DEFS is at most one file, an Isabelle theory, header included, importing
the base theory Csdf_Value when it uses the value type or the builtins, such
as CsdfDefs.thy, written by the user. The glue answers defs with it verbatim
under its base name, no file without it, which the tool writes beside the
skeleton's base theory and obligation, the obligation importing it; it does
not parse it, the prover does. A name of the skeleton begins csdf_, and val,
Val and the other names of the value type and the builtins are reserved:
DEFS defines none of them. define answers an atom by its text and a
function by its call, the function of DEFS of that name applied to the
parameters; a type stays declared. lift reads an atom with Isabelle's inner
syntax under Main. DEFS whose base name is not the name of a theory, or is
the base theory's, or that cannot be read, is refused with exit 2 before
hello is answered.

The glue is written in Isabelle/ML and carried by this binary; it runs on
the heap of HOL an installation of Isabelle carries, by $%s, a path or a
name on the PATH, else isabelle on the PATH. The releases of Isabelle it
supports are %s; another is refused with exit 2 before hello is answered,
naming its release.

Options:
`, Name, isabelleglue.Isabelle.Variable, isabelleglue.Supported())
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target isabelle -prover 'isabelle=%s CsdfDefs.thy' -o obligation a.puml
`, Name)
		}
		opts, err := tools.ParseDefsOptions(flags, args)
		if err != nil {
			return nil, fmt.Errorf("isabellegluecmd.NewParseOptionsFunc: %w", err)
		}
		if err := isabelleglue.CheckDEFS(opts.DEFS); err != nil {
			return nil, fmt.Errorf("isabellegluecmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// NewMainFunc runs the Isabelle glue on the standard streams, its exit
// status the glue's; an isabelle that cannot be found, or a glue that
// cannot be started, exits 2, as one failing before hello does.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if tools.Convention(isabelleglue.Convention).Print(opts.Convention, inout.Stdout) {
			return nil
		}
		isabelle, err := gluelaunch.Command(isabelleglue.Isabelle, inout.Env)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v (%s -h)", Name, err, Name)}
		}
		status, err := isabelleglue.Run(isabelle, inout.Environ(), opts.DEFS, inout.Stdin, inout.Stdout, inout.Stderr)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: cannot run the glue by %s: %v", Name, isabelle, err)}
		}
		if status != 0 {
			return &tools.ExitStatusError{Status: status}
		}
		return nil
	}
}
