package tools

import (
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
)

// GlueOptions name the glue a composing tool reads and spells constructs
// through (docs/NO_BUILTIN_SYNTAX.md): Go the Go glue, whose markers are a
// static table read in-process, or Command a glue of the evaluator
// protocol providing rendering. With none, the tool composes without a
// glue (rendering.ComposingWithoutGlue).
type GlueOptions struct {
	Go      bool
	Command GlueCommand
}

// GlueRawOptions are the glue options as the flags hold them.
type GlueRawOptions struct {
	Go                                 bool
	Evaluator, EvaluatorModule, Python string
}

// DeclareGlueOptions declares the glue options of a composing tool on
// flags, those naming a glue of the protocol as csdflint declares them.
func DeclareGlueOptions(flags *flag.FlagSet, raw *GlueRawOptions) {
	flags.BoolVar(&raw.Go, "evaluator-go", false, "read and write the constructs as markers of the Go glue (docs/GO_GLUE.md), its table in-process, recording its language")
	flags.StringVar(&raw.Evaluator, "evaluator", "", "the command line of a glue of the evaluator protocol providing rendering, which reads and writes the constructs as its markers, recording its language")
	flags.StringVar(&raw.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, as csdfbmc --evaluator-module names it, such as \"csdfbmc.python_glue defs.py\"")
	flags.StringVar(&raw.Python, "python", "", "with -evaluator-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")
}

// ValidateGlueOptions are the glue options raw gives: one glue at most, and
// an interpreter only for a module.
func ValidateGlueOptions(raw *GlueRawOptions) (GlueOptions, error) {
	given := 0
	for _, g := range []bool{raw.Go, raw.Evaluator != "", raw.EvaluatorModule != ""} {
		if g {
			given++
		}
	}
	switch {
	case given > 1:
		return GlueOptions{}, errors.New("give one of -evaluator-go, -evaluator and -evaluator-module")
	case raw.Python != "" && raw.EvaluatorModule == "":
		return GlueOptions{}, errors.New("-python names the interpreter of -evaluator-module, which is not given")
	}
	return GlueOptions{Go: raw.Go, Command: GlueCommand{Evaluator: raw.Evaluator, EvaluatorModule: raw.EvaluatorModule, Python: raw.Python}}, nil
}

// WithComposing runs compose with how a tool composes given the glue
// options o (Composing), and ends the glue after it; a glue that does not
// start, and a *rendering.Error, end the tool with exit 2 (RenderingExit).
func WithComposing(o GlueOptions, inout *cli.ProcInout, compose func(rendering.Composing) error) error {
	composing, closeGlue, err := Composing(o, inout)
	if err != nil {
		return &ExitStatusError{Status: 2, Message: UserFacingError(err, false)}
	}
	defer closeGlue()
	return RenderingExit(compose(composing))
}

// Composing is how a tool composes given the glue options o: through the
// glue they name, started on inout, or without a glue when they name none;
// close ends the glue.
func Composing(o GlueOptions, inout *cli.ProcInout) (c rendering.Composing, close func() error, err error) {
	if o.Go {
		return rendering.ComposingWith(gomarkers.Glue{}), func() error { return nil }, nil
	}
	if o.Command.Evaluator != "" || o.Command.EvaluatorModule != "" {
		c, err := StartGlueCommand(o.Command, inout)
		if err != nil {
			return rendering.Composing{}, nil, err
		}
		r, err := c.Rendering()
		if err != nil {
			c.Close()
			return rendering.Composing{}, nil, err
		}
		return rendering.ComposingWith(r), c.Close, nil
	}
	return rendering.ComposingWithoutGlue, func() error { return nil }, nil
}

// RenderingExit is err as a composing tool ends on it: a *rendering.Error,
// a diagram the tool cannot read or write through the glue, with exit 2.
func RenderingExit(err error) error {
	var r *rendering.Error
	if errors.As(err, &r) {
		return &ExitStatusError{Status: 2, Message: UserFacingError(err, false)}
	}
	return err
}
