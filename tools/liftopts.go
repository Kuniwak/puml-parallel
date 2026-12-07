package tools

import (
	"errors"
	"flag"
	"fmt"
	"strings"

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
	flags.StringVar(&g.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, as csdfirbmc --evaluator-module names it, such as \"csdfbmc.python_glue\"")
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
	return WithSpelling(g, inout, func(lift coreio.Lift, _ core.Spell) error { return f(lift) })
}

// WithSpelling runs f as WithLift does, with the spell that writes a
// clause lifted so back as its diagram spells it (gomarkers.SpellRecorded),
// through the same glue (docs/NO_BUILTIN_SYNTAX.md, Display).
func WithSpelling(g csdfbmc.GlueCommand, inout *cli.ProcInout, f func(coreio.Lift, core.Spell) error) error {
	lift, spell, end := Spelling(g, inout)
	err := f(lift, spell)
	return RenderingExit(errors.Join(err, end()))
}

// Spelling is the lift and the spell WithSpelling runs its function with,
// and end, which ends the glue g names if they started it; the glue is
// started, and asked for rendering, only when a diagram recording a
// language other than go is met. A caller calls end once it is done with
// both, and ends on what it and end fail with as RenderingExit gives it, as
// WithSpelling does, a glue that fails ending it with exit 2.
func Spelling(g csdfbmc.GlueCommand, inout *cli.ProcInout) (lift coreio.Lift, spell core.Spell, end func() error) {
	recorded := &recordedGlue{command: g, inout: inout}
	lifted := func(c clause.And, role core.Role, l *core.Language) (clause.And, error) {
		r, err := recorded.rendering(l)
		if err != nil {
			return clause.And{}, err
		}
		return rendering.LiftWith(r)(c, role, l)
	}
	spelled := func(c clause.And, role core.Role, l *core.Language) (clause.And, error) {
		r, err := recorded.rendering(l)
		if err != nil {
			return clause.And{}, err
		}
		return rendering.SpellWith(r)(c, role, l)
	}
	return gomarkers.LiftRecorded(lifted), gomarkers.SpellRecorded(spelled), recorded.close
}

// recordedGlue is the glue a tool reading constructs reads the markers of
// a language other than go by: the glue command names, started, and asked
// for rendering, when first needed.
type recordedGlue struct {
	command  csdfbmc.GlueCommand
	inout    *cli.ProcInout
	started  *glue.Client
	rendered rendering.Glue
	// failed is why the glue gives no rendering, once it was asked.
	failed error
}

// rendering is the glue of the language l, other than go, which a
// diagram records; a glue not given, one that does not start and one
// providing no rendering are a *rendering.Error, the same on every call.
func (r *recordedGlue) rendering(l *core.Language) (rendering.Glue, error) {
	if r.rendered == nil && r.failed == nil {
		r.rendered, r.failed = r.start(l)
	}
	return r.rendered, r.failed
}

// start starts the glue command names and asks it for rendering, ending a
// glue that provides none.
func (r *recordedGlue) start(l *core.Language) (rendering.Glue, error) {
	if !r.command.Given() {
		return nil, &rendering.Error{Err: fmt.Errorf("the diagram records the language %s %s, whose markers only its glue reads: give -evaluator or -evaluator-module", l.Name, l.Version)}
	}
	client, err := csdfbmc.StartGlue(r.command, r.inout.Env, r.inout.Stderr)
	if err != nil {
		return nil, &rendering.Error{Err: err}
	}
	rendered, err := client.Rendering()
	if err != nil {
		return nil, &rendering.Error{Err: errors.Join(err, client.Close())}
	}
	r.started = client
	return rendered, nil
}

// close ends the glue rendering started, if any.
func (r *recordedGlue) close() error {
	if r.started == nil {
		return nil
	}
	return r.started.Close()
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

// ProseGlues are the glues lifting the markers of the prose versions of a
// diagram, by the language of each.
type ProseGlues map[string]csdfbmc.GlueCommand

// DeclareProseGlueOptions declares -prose-evaluator and
// -prose-evaluator-module on flags, each LANG=GLUE and repeatable, naming
// in g the glue the prose version in LANG is lifted through.
func DeclareProseGlueOptions(flags *flag.FlagSet, g ProseGlues) {
	set := func(word string, put func(*csdfbmc.GlueCommand, string)) error {
		lang, glue, ok := strings.Cut(word, "=")
		if !ok || lang == "" || glue == "" {
			return fmt.Errorf("want LANG=GLUE, got %q", word)
		}
		c := g[lang]
		put(&c, glue)
		g[lang] = c
		return nil
	}
	flags.Func("prose-evaluator", "LANG=CMD: the command line of the glue the prose version in LANG is lifted through (repeatable)", func(w string) error {
		return set(w, func(c *csdfbmc.GlueCommand, v string) { c.Evaluator = v })
	})
	flags.Func("prose-evaluator-module", "LANG=MODULE: the Python module (and its arguments) of the glue the prose version in LANG is lifted through, such as \"en=csdfbmc.nl_glue en\" (repeatable)", func(w string) error {
		return set(w, func(c *csdfbmc.GlueCommand, v string) { c.EvaluatorModule = v })
	})
}
