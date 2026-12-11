package toolglue

import (
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// DeclareCheckerOptions declares -checks, -evaluator and -evaluator-module
// on flags, filling in checker.
func DeclareCheckerOptions(flags *flag.FlagSet, checker *bmc.Checker) {
	flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG, lifting the markers of a diagram recording LANG, and with -checks the one csdfirbmc reads the clauses through; repeatable, once for each language", func(word string) error {
		return checker.Evaluators.Give(word)
	})
	flags.StringVar(&checker.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, such as csdfbmc.python_glue")
	DeclareChecksOptions(flags, &checker.Checks)
}

// DeclareChecksOptions declares -checks on flags, the checks csdfirbmc
// reads besides a glue.
func DeclareChecksOptions(flags *flag.FlagSet, checks *string) {
	flags.StringVar(checks, "checks", "", "the checks csdfirbmc reads: checks data (checks.json, docs/GLUE_COMMANDS.md), told from a checks module (TYPES, GHOSTS, INVARIANTS) by its content; with a glue, the value prompt suggests the values the clauses admit")
}

// ErrChecksNeedGlue refuses checks given to a page with no glue module,
// which the checker in the browser reads every clause through.
var ErrChecksNeedGlue = errors.New("-checks needs a glue: the checker reads every clause through one; pass -evaluator-module (csdfbmc.python_glue reads Python)")

// ValidateCheckerOptions refuses the checker options csdfirbmc could not run
// with: a checks module needs a glue, and the glue has one form. A glue without a checks
// module lifts the markers of its language only (WithLift).
func ValidateCheckerOptions(c bmc.Checker) error {
	glue := len(c.Evaluators) > 0 || c.EvaluatorModule != ""
	switch {
	case len(c.Evaluators) > 0 && c.EvaluatorModule != "":
		return errors.New("give -evaluator or -evaluator-module, not both")
	case c.Checks != "" && !glue:
		return ErrChecksNeedGlue
	}
	return nil
}

// CheckerOf is the checker of a REPL taking its glue by the option set the
// composing tools share (ValidateGlueOptions): checks read through the
// glue command g names, which csdfirbmc next reads every clause through.
// A glue without checks asks nothing (bmc.Checker.Asks).
func CheckerOf(checks string, g gluelaunch.GivenGlues) bmc.Checker {
	if checks == "" {
		return bmc.Checker{}
	}
	return bmc.Checker{Checks: checks, Evaluators: g.Evaluators, EvaluatorModule: g.EvaluatorModule, Python: g.Python}
}

// GlueCheckerRawOptions are the options of a REPL tool's glue and checker
// as DeclareGlueCheckerOptions declares them.
type GlueCheckerRawOptions struct {
	Glue   GlueRawOptions
	Checks string
}

// DeclareGlueCheckerOptions declares on flags the glue options
// (DeclareGlueOptions) and -checks (DeclareChecksOptions), filling in
// raw.
func DeclareGlueCheckerOptions(flags *flag.FlagSet, raw *GlueCheckerRawOptions) {
	DeclareGlueOptions(flags, &raw.Glue)
	DeclareChecksOptions(flags, &raw.Checks)
}

// ValidateGlueCheckerOptions is the glue raw names (ValidateGlueOptions)
// and the checker of its checks read through it (CheckerOf).
func ValidateGlueCheckerOptions(raw *GlueCheckerRawOptions) (gluelaunch.GivenGlues, bmc.Checker, error) {
	glue, err := ValidateGlueOptions(&raw.Glue)
	if err != nil {
		return gluelaunch.GivenGlues{}, bmc.Checker{}, err
	}
	return glue, CheckerOf(raw.Checks, glue), nil
}
