package csdflintcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common *tools.CommonOptions
	// ListRules asks for the catalog of rules instead of a run of them.
	ListRules bool
	// Rewrite asks for the one input rewritten through the glue, its @
	// constructs spelled as the glue's markers (rendering.Rewrite), instead
	// of a run of the rules.
	Rewrite bool
	// Glue are the glues named: the one -rewrite spells markers through,
	// and those every atom is asked about (rule atom-not-in-language),
	// each file's language not named taking its default glue.
	Glue gluelaunch.GivenGlues
	// PostMode is the post mode -post-mode gives every representation of
	// every input, nil for none: a diagram recording none is read in it, and
	// one recording another is refused (core.ResolvePostMode).
	PostMode *core.PostMode
	// Checks is the path of the checks data -checks gives, whose
	// declaration of SYMMETRIC the rules of SYMMETRIC judge; "" for none,
	// and those rules do not run.
	Checks string
	Inputs []toolinput.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdflint", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)

		var listRules bool
		flags.BoolVar(&listRules, "list-rules", false, "list the rules and exit")
		var rewrite bool
		flags.BoolVar(&rewrite, "rewrite", false, "print the one input with its constructs of the tools' own @ syntax and \\@ escapes, its ∧ and an any_value of each variable a post leaves free spelled through the glue -evaluator names, recording its language, and a marker version the glue still reads raised to the one it renders; run no rule")
		var postMode tools.PostModeFlag
		flags.Var(&postMode, "post-mode", "read every representation of each input in this post mode, predicate or next-state-func, where it records none; one recording another is refused (docs/DIRECTIVES.md)")
		var checksPath string
		flags.StringVar(&checksPath, "checks", "", "CHECKS: judge the declaration of SYMMETRIC of the checks data CHECKS over each diagram, asking its glue (rules symmetric-tells-ids-apart and symmetric-unjudged); --symmetry is sound only of a declaration these find nothing of")
		var glueRaw toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRaw)

		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdflint [options] [file.puml|file.png ...]

Checks Composable State Diagrams and writes what it finds as a TSV table with
the columns file, start_line, end_line, rule, severity and message.
No file argument, and a "-" argument, both mean standard input. No rule
evaluates an atom: a rule concludes only what the constructs and the shape
of a clause decide (docs/NO_BUILTIN_SYNTAX.md). csdflint also asks the glue
of the language each file records, the one -evaluator gives for it, else
csdfglue-LANG on the PATH, without values, whether it reads each atom, as
csdfirbmc would read it, and walks no state: lint of a
guard and of a post read as a predicate, lint_function of a next-state
function, which function-language-unchecked says is not checked of a glue
answering lint alone; of a glue that does not answer lint, such as a prover glue, csdflint still lifts the
markers and runs the other rules, and atom-language-unchecked says the atoms
are not checked; so it does of a language whose glue is not found. A file
holding a guard or a post but recording no language is refused with exit 2,
saying to record it by csdflint -rewrite -evaluator LANG=CMD; a file of
events alone records none and gives a glue nothing to read.
Given -checks CHECKS, csdflint also judges the declaration of SYMMETRIC of
the checks data CHECKS over each diagram, which csdfirbmcshrink -symmetry annotates as the
user's assertion without judging it: a literal naming an ID, an atom
telling IDs apart (asked of the glue by symmetric), a function of the
environment, tried of every value of its arguments, and the checks code
(module_symmetric). A wrong declaration makes --symmetry unsound, so lint
with -checks before relying on --symmetry. What tells IDs apart is an
ERROR (symmetric-tells-ids-apart); what cannot be judged, such as a
function of the environment of an argument of no type, a glue not
answering symmetric, or a glue not giving the values of the types by
checks (the whole declaration), is a WARN (symmetric-unjudged). Of a promotion, lint
what csdfpromote prints.
A file declaring representations (docs/REPRESENTATIONS.md) is checked in
each, as csdfswitch -representation NAME prints it, through the glue of the
language that representation records, its findings naming the file
FILE#NAME; a CSDF-LINT-DISABLE line is unused only when its rule reports
nothing on its edge in every representation.

A message is written to be read by a person and by an AI reviewing a diagram it
wrote itself, so it says what would settle the question, not only what looks
wrong. The severities are:

  ERROR          definitely wrong.
  WARN           probably not what the author meant.
  HINT           suspicious, but may well be intended.
  STYLE_PROBLEM  about how the source is written, not about what it means.

Given -rewrite, csdflint instead prints its one input with every construct
of the tools' own @ syntax and every \@ escape spelled through the glue
-evaluator names: the constructs as the
glue's markers, every
\@ escape as @, every conjunction written with ∧ as the glue's and, and
every post conjoined with an any_value of each variable of its edge's
target it does not name after the step, with the line ' CSDF-LANGUAGE of the
glue added after @startuml when the diagram holds a guard or a post, a
marker written or not. A diagram recording a marker version the glue
still reads has its markers written in the version the glue renders. The
rest of the file is printed as written, so a rewrite of a rewrite is itself.
It exits 2 when the glue does not provide rendering, the diagram records
another language or a version the glue no longer reads, or a post leaves
free a variable declared with no type
(docs/NO_BUILTIN_SYNTAX.md, Migration and versioning). A diagram declaring
representations has each rewritten so, as csdfswitch -representation NAME
prints it, through the glue of the language that representation records,
and written back into the file, its other lines as written; a
representation recording no language exits 2.

Exits 1 when anything is an ERROR, and 0 otherwise, so a WARN or a HINT never
fails a build. The rules (also printed by csdflint -list-rules):

`)
			_ = lint.WriteCatalog(w, "  ") // the usage has nowhere to report a failed write
			fmt.Fprintf(w, `
`+toolglue.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflint path/to/file.puml
  $ csdflint path/to/*.puml
  $ csdflint < path/to/file.puml
  $ csdflint -evaluator 'python=csdfglue-python defs.py' path/to/file.puml
  $ csdflint -evaluator 'go=csdfglue-go defs.go' -checks checks.json path/to/file.puml
  $ csdflint -list-rules
  $ csdflint -rewrite -evaluator python=csdfglue-python path/to/file.puml
  $ csdflint -rewrite path/to/file.puml
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdflintcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdflintcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		// The catalog is about the tool and not about any input, so it does not
		// wait on standard input.
		if listRules {
			return &Options{Common: commonOpts, ListRules: true}, nil
		}

		glue := glueRaw.Glues

		inputs, err := toolinput.ValidateArgsAsFileInputs(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdflintcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		if rewrite && len(inputs) != 1 {
			return nil, errors.New("csdflintcmd.NewParseOptionsFunc: -rewrite takes one input")
		}
		if rewrite && checksPath != "" {
			return nil, errors.New("csdflintcmd.NewParseOptionsFunc: -rewrite runs no rule, so it takes no -checks")
		}
		return &Options{Common: commonOpts, Rewrite: rewrite, Glue: glue, PostMode: postMode.Mode, Checks: checksPath, Inputs: inputs}, nil
	}
}
