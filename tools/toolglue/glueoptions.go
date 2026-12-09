package toolglue

import (
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// GlueRawOptions are the glue options as the flags hold them.
type GlueRawOptions struct {
	Go    bool
	Glues gluelaunch.GivenGlues
}

// DeclareGlueOptions declares the glue options of a composing tool on
// flags, those naming a glue of the protocol as csdflint declares them.
func DeclareGlueOptions(flags *flag.FlagSet, raw *GlueRawOptions) {
	flags.BoolVar(&raw.Go, "evaluator-go", false, "read and write the constructs as markers of the Go glue (docs/GO_GLUE.md), its table in-process, recording its language")
	flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG, of the evaluator protocol providing rendering, which reads and writes the constructs of a diagram recording LANG as its markers; repeatable, once for each language (default: csdfglue-LANG on the PATH)", func(word string) error {
		return raw.Glues.Evaluators.Give(word)
	})
	flags.StringVar(&raw.Glues.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, as csdfirbmc --evaluator-module names it, such as \"csdfbmc.python_glue defs.py\"")
	flags.StringVar(&raw.Glues.Python, "python", "", "with -evaluator-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")
}

// ValidateGlueOptions are the glue raw names: -evaluator-go alone, and an
// interpreter only for a module.
func ValidateGlueOptions(raw *GlueRawOptions) (gluelaunch.RenderingGlue, error) {
	switch {
	case raw.Go && (len(raw.Glues.Evaluators) > 0 || raw.Glues.EvaluatorModule != ""):
		return gluelaunch.RenderingGlue{}, errors.New("give -evaluator-go, or -evaluator and -evaluator-module, not both")
	case raw.Glues.Python != "" && raw.Glues.EvaluatorModule == "":
		return gluelaunch.RenderingGlue{}, errors.New("-python names the interpreter of -evaluator-module, which is not given")
	}
	return gluelaunch.RenderingGlue{Go: raw.Go, Glues: raw.Glues}, nil
}

// WithComposing runs compose with how a tool composes through the glue g
// names (gluelaunch.Composing), and ends the glue after it; a glue that does
// not start, and a *rendering.Error, end the tool with exit 2.
func WithComposing(g gluelaunch.RenderingGlue, inout *cli.ProcInout, compose func(rendering.Composing) error) error {
	composing, closeGlue, err := gluelaunch.Composing(g, inout.Env, inout.Stderr)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: tools.UserFacingError(err, false)}
	}
	defer closeGlue()
	return RenderingExit(compose(composing))
}

// RenderingExit is err as a tool reading or writing through a glue ends on
// it: a *rendering.Error, a diagram the tool cannot read or write through
// the glue, with exit 2. A tool ending the glue of Spelling itself ends on
// its error as RenderingExit gives it, as WithSpelling does.
func RenderingExit(err error) error {
	var r *rendering.Error
	if errors.As(err, &r) {
		return &tools.ExitStatusError{Status: 2, Message: tools.UserFacingError(err, false)}
	}
	return err
}
