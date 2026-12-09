package toolglue

import (
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// DeclareCheckerOptions declares -checks, -evaluator, -evaluator-module
// and -env on flags, filling in checker. -env is csdfirbmc's --env: a REPL
// given it walks the environment csdfirbmc walks with it. It has no default.
func DeclareCheckerOptions(flags *flag.FlagSet, checker *bmc.Checker) {
	flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG, lifting the markers of a diagram recording LANG, and with -checks the one csdfirbmc reads the clauses through; repeatable, once for each language", func(word string) error {
		return checker.Evaluators.Give(word)
	})
	flags.StringVar(&checker.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, such as csdfbmc.python_glue")
	DeclareChecksOptions(flags, &checker.Checks, &checker.Env)
}

// DeclareChecksOptions declares -checks and -env on flags, the checks and
// the environment csdfirbmc reads besides a glue.
func DeclareChecksOptions(flags *flag.FlagSet, checks *string, env *[]bmc.Binding) {
	flags.StringVar(checks, "checks", "", "the checks csdfirbmc reads: checks data (checks.json, docs/GLUE_COMMANDS.md), told from a checks module (TYPES, GHOSTS, INVARIANTS) by its content; with a glue, the value prompt suggests the values the clauses admit")
	flags.Func("env", "with -checks, "+cliflag.EnvUsage+", as csdfirbmc --env NAME=true|false does", func(word string) error {
		b, err := parseBinding(word)
		if err != nil {
			return err
		}
		*env = append(*env, b)
		return nil
	})
}

// parseBinding reads NAME=true or NAME=false as csdfirbmc reads --env
// (cliflag.ParseBinding).
func parseBinding(word string) (bmc.Binding, error) {
	name, value, err := cliflag.ParseBinding("-env", word)
	if err != nil {
		return bmc.Binding{}, err
	}
	return bmc.Binding{Name: name, Value: value}, nil
}

// ErrChecksNeedGlue refuses checks given to a page with no glue module,
// which the checker in the browser reads every clause through.
var ErrChecksNeedGlue = errors.New("-checks needs a glue: the checker reads every clause through one; pass -evaluator-module (csdfbmc.python_glue reads Python)")

// ErrEnvNeedsChecks refuses -env given without checks, whose environment
// declares the functions it decides.
var ErrEnvNeedsChecks = errors.New("-env needs -checks, whose environment declares the functions they decide")

// ValidateCheckerOptions refuses the checker options csdfirbmc could not run
// with: a checks module needs a glue, the glue has one form, and -env
// decides the functions a checks module declares. A glue without a checks
// module lifts the markers of its language only (WithLift).
func ValidateCheckerOptions(c bmc.Checker) error {
	glue := len(c.Evaluators) > 0 || c.EvaluatorModule != ""
	switch {
	case len(c.Evaluators) > 0 && c.EvaluatorModule != "":
		return errors.New("give -evaluator or -evaluator-module, not both")
	case c.Checks != "" && !glue:
		return ErrChecksNeedGlue
	case len(c.Env) > 0 && c.Checks == "":
		return ErrEnvNeedsChecks
	}
	return nil
}

// ErrChecksNeedGlueCommand refuses checks given with the Go glue, whose
// checker needs its definitions besides (csdfirbmc go).
var ErrChecksNeedGlueCommand = errors.New("-checks with the Go glue needs its definitions (csdfirbmc go): give -evaluator or -evaluator-module, or explore with csdfreplweb -go-defs and -go-module")

// CheckerOf is the checker of a REPL taking its glue by the option set the
// composing tools share (ValidateGlueOptions): checks read, in the
// environment env, through the glue command g names. Checks need a glue
// command, which csdfirbmc next reads every clause through; env needs
// checks. A glue without checks asks nothing (bmc.Checker.Asks).
func CheckerOf(checks string, env []bmc.Binding, g gluelaunch.RenderingGlue) (bmc.Checker, error) {
	switch {
	case checks != "" && g.Go:
		return bmc.Checker{}, ErrChecksNeedGlueCommand
	case len(env) > 0 && checks == "":
		return bmc.Checker{}, ErrEnvNeedsChecks
	case checks == "":
		return bmc.Checker{}, nil
	}
	return bmc.Checker{Checks: checks, Evaluators: g.Glues.Evaluators, EvaluatorModule: g.Glues.EvaluatorModule, Python: g.Glues.Python, Env: env}, nil
}

// GlueCheckerRawOptions are the options of a REPL tool's glue and checker
// as DeclareGlueCheckerOptions declares them.
type GlueCheckerRawOptions struct {
	Glue   GlueRawOptions
	Checks string
	Env    []bmc.Binding
}

// DeclareGlueCheckerOptions declares on flags the glue options
// (DeclareGlueOptions), -checks and -env (DeclareChecksOptions), filling in
// raw.
func DeclareGlueCheckerOptions(flags *flag.FlagSet, raw *GlueCheckerRawOptions) {
	DeclareGlueOptions(flags, &raw.Glue)
	DeclareChecksOptions(flags, &raw.Checks, &raw.Env)
}

// ValidateGlueCheckerOptions is the glue raw names (ValidateGlueOptions)
// and the checker of its checks read through it (CheckerOf).
func ValidateGlueCheckerOptions(raw *GlueCheckerRawOptions) (gluelaunch.RenderingGlue, bmc.Checker, error) {
	glue, err := ValidateGlueOptions(&raw.Glue)
	if err != nil {
		return gluelaunch.RenderingGlue{}, bmc.Checker{}, err
	}
	checker, err := CheckerOf(raw.Checks, raw.Env, glue)
	if err != nil {
		return gluelaunch.RenderingGlue{}, bmc.Checker{}, err
	}
	return glue, checker, nil
}

// GoGlueChecksUsage is the help paragraph of a REPL tool taking its glue
// by ValidateGlueOptions and its checker by CheckerOf.
func GoGlueChecksUsage(tool string) string {
	return "Given -evaluator-go, " + tool + ` reads them as without it; -checks with
-evaluator-go is refused, for the Go glue's checker needs its definitions
besides (csdfirbmc go): csdfreplweb -go-defs and -go-module take them.
`
}
