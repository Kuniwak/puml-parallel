package tools

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
)

// DeclareCheckerOptions declares -checks, -evaluator, -evaluator-module
// and -env on flags, filling in checker. -env is csdfirbmc's --env: a REPL
// given it walks the environment csdfirbmc walks with it. It has no default.
func DeclareCheckerOptions(flags *flag.FlagSet, checker *bmc.Checker) {
	flags.StringVar(&checker.Checks, "checks", "", "the checks csdfirbmc reads: checks data (checks.json, docs/GLUE_COMMANDS.md), told from a checks module (TYPES, GHOSTS, INVARIANTS) by its content; with a glue, the value prompt suggests the values the clauses admit")
	flags.StringVar(&checker.Evaluator, "evaluator", "", "the command line of the glue lifting the markers of a diagram recording its language, and with -checks the one csdfirbmc reads the clauses through")
	flags.StringVar(&checker.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, such as csdfbmc.python_glue")
	flags.Func("env", "with -checks, give the function of the environment NAME the value true or false, as csdfirbmc --env NAME=true|false does (repeatable)", func(word string) error {
		b, err := parseBinding(word)
		if err != nil {
			return err
		}
		checker.Env = append(checker.Env, b)
		return nil
	})
}

// parseBinding reads NAME=true or NAME=false as csdfirbmc reads --env: the
// name is everything before the last "=", and must not be empty.
func parseBinding(word string) (bmc.Binding, error) {
	i := strings.LastIndex(word, "=")
	if i <= 0 || (word[i+1:] != "true" && word[i+1:] != "false") {
		return bmc.Binding{}, fmt.Errorf("-env expects NAME=true or NAME=false, not %q", word)
	}
	return bmc.Binding{Name: word[:i], Value: word[i+1:] == "true"}, nil
}

// ValidateCheckerOptions refuses the checker options csdfirbmc could not run
// with: a checks module needs a glue, the glue has one form, and -env
// decides the functions a checks module declares. A glue without a checks
// module lifts the markers of its language only (WithLift).
func ValidateCheckerOptions(c bmc.Checker) error {
	glue := c.Evaluator != "" || c.EvaluatorModule != ""
	switch {
	case c.Evaluator != "" && c.EvaluatorModule != "":
		return errors.New("give -evaluator or -evaluator-module, not both")
	case c.Checks != "" && !glue:
		return errors.New("-checks needs a glue: csdfirbmc reads every clause through one; pass -evaluator or -evaluator-module (csdfbmc.python_glue reads Python)")
	case len(c.Env) > 0 && c.Checks == "":
		return errors.New("-env needs -checks, whose environment declares the functions they decide")
	}
	return nil
}
