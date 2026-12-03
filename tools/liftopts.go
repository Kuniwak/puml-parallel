package tools

import (
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// LiftUsage says how a tool reading constructs reads markers, for its
// usage.
const LiftUsage = `The markers of a diagram are read as the constructs they spell
(docs/NO_BUILTIN_SYNTAX.md): those of a diagram recording the language go by
the Go glue's table, in-process; those of another language by the glue
-evaluator or -evaluator-module names, without which such a diagram is
refused with exit 2.
`

// DeclareLiftOptions declares -evaluator, -evaluator-module and -python on
// flags, naming the glue a tool reading constructs lifts the markers of a
// diagram recording a language other than go through. A tool declaring
// -python already, for its proof glue, declares it once: the tool gives
// that interpreter to g itself.
func DeclareLiftOptions(flags *flag.FlagSet, g *csdfbmc.GlueCommand) {
	flags.StringVar(&g.Evaluator, "evaluator", "", "the command line of a glue of the evaluator protocol providing rendering, which lifts the markers of a diagram recording its language")
	flags.StringVar(&g.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, as csdfbmc --evaluator-module names it, such as \"csdfbmc.python_glue\"")
	if flags.Lookup("python") != nil {
		return
	}
	flags.StringVar(&g.Python, "python", "", "with -evaluator-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")
}

// WithLift runs f with the lift a tool reading constructs reads markers by
// (LiftUsage), and ends the glue g names after it. A glue that does not
// start, and a marker no glue lifts, end the tool with exit 2.
func WithLift(g csdfbmc.GlueCommand, inout *cli.ProcInout, f func(coreio.Lift) error) error {
	other := func(_ clause.And, _ core.Role, l *core.Language) (clause.And, error) {
		return clause.And{}, &rendering.Error{Err: fmt.Errorf("the diagram records the language %s %s, whose markers only its glue reads: give -evaluator or -evaluator-module", l.Name, l.Version)}
	}
	if g.Given() {
		client, err := csdfbmc.StartGlue(g, inout.Env, inout.Stderr)
		if err != nil {
			return &ExitStatusError{Status: 2, Message: UserFacingError(err, false)}
		}
		defer client.Close()
		r, err := client.Rendering()
		if err != nil {
			return &ExitStatusError{Status: 2, Message: UserFacingError(err, false)}
		}
		other = rendering.LiftWith(r)
	}
	goLift := rendering.LiftWith(gomarkers.Glue{})
	lift := func(c clause.And, role core.Role, l *core.Language) (clause.And, error) {
		switch {
		case l == nil:
			return c, nil
		case l.Name == gomarkers.Glue{}.Language().Name:
			return goLift(c, role, l)
		}
		return other(c, role, l)
	}
	return renderingExit(f(lift))
}

// ReadBytesLifted is the diagram in raw as coreio.ReadBytes reads it, its
// markers lifted as WithLift lifts them through the glue g names.
func ReadBytesLifted(g csdfbmc.GlueCommand, inout *cli.ProcInout, raw []byte) (*core.Diagram, error) {
	var d *core.Diagram
	err := WithLift(g, inout, func(lift coreio.Lift) error {
		var err error
		d, err = coreio.ReadBytes(raw, lift)
		return err
	})
	return d, err
}
