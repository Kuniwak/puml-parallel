package csdflintcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

type Options struct {
	Common *tools.CommonOptions
	// ListRules asks for the catalog of rules instead of a run of them.
	ListRules bool
	// Rewrite asks for the one input rewritten through the glue, its @
	// constructs spelled as the glue's markers (rendering.Rewrite), instead
	// of a run of the rules.
	Rewrite bool
	// Evaluators are the command lines of the glues every atom is asked
	// about (rule atom-not-in-language), and EvaluatorModule a Python module
	// of a glue and its arguments, run from the embedded sources as
	// csdfirbmc runs them, with Python as its interpreter when named; with
	// none, nothing is asked of the atoms. A diagram of one representation
	// is read through one of them at most; one declaring representations
	// through each, by the language each reads.
	Evaluators      []string
	EvaluatorModule string
	// Go is whether -rewrite spells the Go glue's markers, its table
	// in-process.
	Go     bool
	Python string
	Inputs []tools.FileInput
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
		flags.BoolVar(&rewrite, "rewrite", false, "print the one input with its @ builtins, @exists and \\@ escapes, its ∧ and an any_value of each variable a post leaves free spelled through the glue -evaluator-go, -evaluator or -evaluator-module names, recording its language, and a marker version the glue still reads raised to the one it renders; run no rule")
		var evaluatorGo bool
		flags.BoolVar(&evaluatorGo, "evaluator-go", false, "with -rewrite, spell the Go glue's markers (docs/GO_GLUE.md), its table in-process")
		var evaluatorModule, python string
		var evaluators []string
		flags.Func("evaluator", "the command line of a glue of the evaluator protocol, asked whether it reads each atom (rule atom-not-in-language); repeatable, a diagram declaring representations reading each representation through the glue of its language", func(line string) error {
			evaluators = append(evaluators, line)
			return nil
		})
		flags.StringVar(&evaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of a glue asked whether it reads each atom, as csdfirbmc --evaluator-module names it, such as \"csdfbmc.python_glue defs.py\"")
		flags.StringVar(&python, "python", "", "with -evaluator-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")

		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdflint [options] [file.puml|file.png ...]

Checks Composable State Diagrams and writes what it finds as a TSV table with
the columns file, start_line, end_line, rule, severity and message.
No file argument, and a "-" argument, both mean standard input. Clauses are
read as formulas (docs/CLAUSE_DESIGN.md), so the old @opaque and
@[from := to] are syntax errors. No rule evaluates an atom: a rule concludes
only what the builtins and the shape of a formula decide. Given -evaluator or
-evaluator-module, csdflint also asks that glue, without values, whether it
reads each atom, as csdfirbmc would read it, and walks no state; of a glue
that does not answer lint, such as a prover glue, csdflint still lifts the
markers and runs the other rules, and atom-language-unchecked says the atoms
are not checked.

A diagram declaring representations (' CSDF-REPRESENTATIONS;
docs/REPRESENTATIONS.md) is linted in each, as csdfswitch prints it, read
through the glue of the language it records: the Go glue's table,
in-process, or the -evaluator or -evaluator-module whose hello names it.
-evaluator may be repeated for it; a diagram of one representation is read
through one glue at most. A finding names the file as FILE#REPRESENTATION;
a CSDF-LINT-DISABLE is unused only when its rule reports nothing on its
edge in every representation it runs in.

A message is written to be read by a person and by an AI reviewing a diagram it
wrote itself, so it says what would settle the question, not only what looks
wrong. The severities are:

  ERROR          definitely wrong.
  WARN           probably not what the author meant.
  HINT           suspicious, but may well be intended.
  STYLE_PROBLEM  about how the source is written, not about what it means.

Given -rewrite, csdflint instead prints its one input with every @ builtin,
@exists and \@ escape spelled through the glue -evaluator-go, -evaluator or
-evaluator-module names: the builtins and ∃ as the glue's markers, every
\@ escape as @, every conjunction written with ∧ as the glue's and, and
every post conjoined with an any_value of each variable of its edge's
target it does not name after the step, with the line ' CSDF-LANGUAGE of the
glue added after @startuml. A diagram recording a marker version the glue
still reads has its markers written in the version the glue renders. The
rest of the file is printed as written, so a rewrite of a rewrite is itself.
A diagram declaring representations has each representation recording a
language rewritten so, through the glue of that language, the Go glue's
table in-process or the -evaluator or -evaluator-module whose hello names
it; a representation recording none is left as written, and refused when it
holds an @ builtin, @exists or \@ escape.
It exits 2 when the glue does not provide rendering, the diagram records
another language or a version the glue no longer reads, or a post leaves
free a variable declared with no type
(docs/NO_BUILTIN_SYNTAX.md, Migration and versioning).

Exits 1 when anything is an ERROR, and 0 otherwise, so a WARN or a HINT never
fails a build. The rules (also printed by csdflint -list-rules):

`)
			_ = lint.WriteCatalog(w, "  ") // the usage has nowhere to report a failed write
			fmt.Fprintf(w, `
`+tools.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflint path/to/file.puml
  $ csdflint path/to/*.puml
  $ csdflint < path/to/file.puml
  $ csdflint -evaluator-module "csdfbmc.python_glue defs.py" path/to/file.puml
  $ csdflint -evaluator csdfglue-ja -evaluator csdfglue-python examples/csdfswitch/counter.puml
  $ csdflint -list-rules
  $ csdflint -rewrite -evaluator-module csdfbmc.python_glue path/to/file.puml
  $ csdflint -rewrite -evaluator-go path/to/file.puml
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

		switch {
		case evaluatorGo && (len(evaluators) > 0 || evaluatorModule != ""):
			return nil, errors.New("csdflintcmd.NewParseOptionsFunc: give one of -evaluator-go, -evaluator and -evaluator-module")
		case evaluatorGo && !rewrite:
			return nil, errors.New("csdflintcmd.NewParseOptionsFunc: -evaluator-go spells markers for -rewrite only")
		case python != "" && evaluatorModule == "":
			return nil, errors.New("csdflintcmd.NewParseOptionsFunc: -python names the interpreter of -evaluator-module, which is not given")
		}

		inputs, err := tools.ValidateArgsAsFileInputs(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdflintcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		if rewrite && len(inputs) != 1 {
			return nil, errors.New("csdflintcmd.NewParseOptionsFunc: -rewrite takes one input")
		}
		return &Options{Common: commonOpts, Rewrite: rewrite, Go: evaluatorGo, Evaluators: evaluators, EvaluatorModule: evaluatorModule, Python: python, Inputs: inputs}, nil
	}
}
