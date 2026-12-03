package tools

import (
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v13/cli"
	"github.com/Kuniwak/puml-parallel/v13/csdf"
	"github.com/Kuniwak/puml-parallel/v13/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v13/csdf/core"
	"github.com/Kuniwak/puml-parallel/v13/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v13/csdfbmc"
)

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

// ValidateGlueOptions are the glue raw names: one glue at most, and an
// interpreter only for a module.
func ValidateGlueOptions(raw *GlueRawOptions) (csdfbmc.RenderingGlue, error) {
	given := 0
	for _, g := range []bool{raw.Go, raw.Evaluator != "", raw.EvaluatorModule != ""} {
		if g {
			given++
		}
	}
	switch {
	case given > 1:
		return csdfbmc.RenderingGlue{}, errors.New("give one of -evaluator-go, -evaluator and -evaluator-module")
	case raw.Python != "" && raw.EvaluatorModule == "":
		return csdfbmc.RenderingGlue{}, errors.New("-python names the interpreter of -evaluator-module, which is not given")
	}
	return csdfbmc.RenderingGlue{Go: raw.Go, Command: csdfbmc.GlueCommand{Evaluator: raw.Evaluator, EvaluatorModule: raw.EvaluatorModule, Python: raw.Python}}, nil
}

// WithComposing runs compose with how a tool composes through the glue g
// names (csdfbmc.Composing), and ends the glue after it; a glue that does
// not start, and a *rendering.Error, end the tool with exit 2.
func WithComposing(g csdfbmc.RenderingGlue, inout *cli.ProcInout, compose func(rendering.Composing) error) error {
	if !g.Given() {
		inout.Warnings.Warn("composing without a glue", csdf.Deprecation{What: "composing without a glue", Later: "refuses it", Do: giveAGlue}.String())
	}
	composing, closeGlue, err := csdfbmc.Composing(g, inout.Env, inout.Stderr)
	if err != nil {
		return &ExitStatusError{Status: 2, Message: UserFacingError(err, false)}
	}
	defer closeGlue()
	err = compose(composing)
	var expand *composition.ExpandError
	if !g.Given() && errors.As(err, &expand) {
		return &GlueAdviceError{Language: expand.Recorded, Err: err}
	}
	return renderingExit(err)
}

// renderingExit is err as a composing tool ends on it: a *rendering.Error,
// a diagram the tool cannot read or write through the glue, with exit 2.
func renderingExit(err error) error {
	var r *rendering.Error
	if errors.As(err, &r) {
		return &ExitStatusError{Status: 2, Message: UserFacingError(err, false)}
	}
	return err
}

// giveAGlue says how to give a composing tool a glue.
const giveAGlue = "give -evaluator-go, -evaluator or -evaluator-module"

// GlueAdviceError is a failure Err of a tool composing without a glue a
// diagram recording Language, whose markers only that glue reads.
type GlueAdviceError struct {
	Language core.Language
	Err      error
}

func (e *GlueAdviceError) Error() string { return e.Err.Error() }
func (e *GlueAdviceError) Unwrap() error { return e.Err }
