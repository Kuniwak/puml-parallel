package toolglue

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// LiftUsage says how a tool reading constructs reads markers, for its
// usage.
const LiftUsage = `The markers of a diagram are read as the constructs they spell
(docs/NO_BUILTIN_SYNTAX.md): those of a diagram recording the language go by
the Go glue's table, in-process; those of another language by the glue
-evaluator or -evaluator-module names whose hello reports it, -evaluator
given once for each glue, else by csdfglue-LANG on the PATH, without which
such a diagram is refused with exit 2.
`

// DeclareLiftOptions declares -evaluator, repeatable, and
// -evaluator-module on flags, naming the glues a tool reading constructs
// lifts the markers of a diagram recording a language other than go
// through, each by the language its hello reports; DeclarePythonOption declares
// the interpreter of -evaluator-module.
func DeclareLiftOptions(flags *flag.FlagSet, g *gluelaunch.GivenGlues) {
	flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG, of the evaluator protocol providing rendering, which lifts the markers of a diagram recording LANG; repeatable, once for each language (default: csdfglue-LANG on the PATH)", func(word string) error {
		return g.Evaluators.Give(word)
	})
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
func WithLift(g gluelaunch.GivenGlues, inout *cli.ProcInout, f func(coreio.Lift) error) error {
	return WithSpelling(g, inout, func(lift coreio.Lift, _ core.Spell) error { return f(lift) })
}

// WithSpelling runs f as WithLift does, with the spell that writes a
// clause lifted so back as its diagram spells it, through the same glue
// (Spelling); a *rendering.Error ends the tool with exit 2 (RenderingExit).
func WithSpelling(g gluelaunch.GivenGlues, inout *cli.ProcInout, f func(coreio.Lift, core.Spell) error) error {
	lift, spell, end := Spelling(g, inout)
	err := f(lift, spell)
	return RenderingExit(errors.Join(err, end()))
}

// Spelling is the lift and the spell WithSpelling runs its function with,
// and end, which ends the glue g names if they started it
// (gluelaunch.Spelling); the glue is started, and asked for rendering, only
// when a diagram recording a language other than go is met. A caller calls
// end once it is done with both, and ends on what it and end fail with as
// RenderingExit gives it, as WithSpelling does, a glue that fails ending it
// with exit 2.
func Spelling(g gluelaunch.GivenGlues, inout *cli.ProcInout) (lift coreio.Lift, spell core.Spell, end func() error) {
	return gluelaunch.Spelling(g, inout.Env, inout.Stderr)
}

// ReadBytesLifted is the diagram in, its bytes read from the file it names,
// as coreio.ReadBytes reads it, its markers lifted as WithLift lifts them
// through the glue g names.
func ReadBytesLifted(g gluelaunch.GivenGlues, inout *cli.ProcInout, in toolinput.FileInput) (*core.Diagram, error) {
	var d *core.Diagram
	err := WithLift(g, inout, func(lift coreio.Lift) error {
		var err error
		d, err = coreio.ReadBytes(in.Name, bytes.NewReader(in.Bytes), lift)
		return err
	})
	return d, err
}

// ProseGlues are the glues lifting the markers of the prose versions of a
// diagram, by the language of each.
type ProseGlues map[string]gluelaunch.GlueCommand

// DeclareProseGlueOptions declares -prose-evaluator and
// -prose-evaluator-module on flags, each LANG=GLUE and repeatable, naming
// in g the glue the prose version in LANG is lifted through.
func DeclareProseGlueOptions(flags *flag.FlagSet, g ProseGlues) {
	set := func(word string, put func(*gluelaunch.GlueCommand, string)) error {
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
		return set(w, func(c *gluelaunch.GlueCommand, v string) { c.Evaluator = v })
	})
	flags.Func("prose-evaluator-module", "LANG=MODULE: the Python module (and its arguments) of the glue the prose version in LANG is lifted through, such as \"en=csdfbmc.nl_glue en\" (repeatable)", func(w string) error {
		return set(w, func(c *gluelaunch.GlueCommand, v string) { c.EvaluatorModule = v })
	})
}
