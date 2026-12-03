package tools

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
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

// DeclareLiftOptions declares -evaluator and -evaluator-module on flags,
// naming the glue a tool reading constructs lifts the markers of a diagram
// recording a language other than go through; DeclarePythonOption declares
// the interpreter of -evaluator-module.
func DeclareLiftOptions(flags *flag.FlagSet, g *csdfbmc.GlueCommand) {
	flags.StringVar(&g.Evaluator, "evaluator", "", "the command line of a glue of the evaluator protocol providing rendering, which lifts the markers of a diagram recording its language")
	flags.StringVar(&g.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, as csdfbmc --evaluator-module names it, such as \"csdfbmc.python_glue\"")
}

// DeclarePythonOption declares -python on flags, the interpreter a glue
// named by a Python module runs by.
func DeclarePythonOption(flags *flag.FlagSet, python *string) {
	flags.StringVar(python, "python", "", "with -evaluator-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")
}

// WithLift runs f with the lift a tool reading constructs reads markers by
// (LiftUsage). The glue g names is started, and asked for rendering, only
// when a diagram recording a language other than go is met, and ended
// after f. A glue that does not start or provides no rendering, and a
// marker no glue lifts, end the tool with exit 2.
func WithLift(g csdfbmc.GlueCommand, inout *cli.ProcInout, f func(coreio.Lift) error) error {
	var started *glue.Client
	var foreign coreio.Lift
	other := func(c clause.And, role core.Role, l *core.Language) (clause.And, error) {
		if !g.Given() {
			return clause.And{}, &rendering.Error{Err: fmt.Errorf("the diagram records the language %s %s, whose markers only its glue reads: give -evaluator or -evaluator-module", l.Name, l.Version)}
		}
		if foreign == nil {
			client, err := csdfbmc.StartGlue(g, inout.Env, inout.Stderr)
			if err != nil {
				return clause.And{}, &rendering.Error{Err: err}
			}
			started = client
			r, err := client.Rendering()
			if err != nil {
				return clause.And{}, &rendering.Error{Err: err}
			}
			foreign = rendering.LiftWith(r)
		}
		return foreign(c, role, l)
	}
	err := f(gomarkers.LiftRecorded(other))
	if started != nil {
		err = errors.Join(err, started.Close())
	}
	return renderingExit(err)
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
