// Package csdfirbmcshrinkcmd is the command csdfirbmcshrink: it reads a
// diagram's JSON on its standard input and writes it shrunk for bounded
// model checking by the reductions its flags choose (shrink.Shrink), each
// decided by what the checks data reads, as the glue of the diagram's
// language tells it.
package csdfirbmcshrinkcmd

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/shrink"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfirbmcshrink"

// Summary is the line csdfhelp says the command in.
const Summary = "Shrinks a diagram's JSON for bounded model checking by the cone of influence, partial-order reduction and symmetry of the checks data."

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// Glues are the glues given by -evaluator LANG=CMD, telling what the
	// functions the checks data names read and the values of its types.
	Glues gluelaunch.GivenGlues
	// Checks is the path of the checks data.
	Checks string
	// Reductions are the reductions chosen.
	Reductions shrink.Reductions
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

const usageHead = `Usage: %[1]s [options] CHECKS < DIAGRAM.json > SHRUNK.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, and writes it to the standard output shrunk for bounded model
checking by the reductions given, in this order, each decided by what the
checks data CHECKS reads:

-cone       removes the state variables outside the cone of influence:
            those whose values decide, along no path, whether a step can
            be taken, what it leads to in the others, or what an
            invariant or a ghost update reads. Each is removed from the
            states holding it, with the conjuncts of the posts giving it
            one value (an equality to a term, a frame, an update), and
            the diagram is annotated with them ("annotations":
            {"csdfirbmcshrink": {"removed": [...]}}), which a driver's report
            names, so that its reader tells a variable not in the model
            from one absent. The states and the traces a walk finds are
            those of csdfirbmc --cone.
-por        annotates, for a driver's --por, the maps whose instances
            move independently in each control state ("annotations":
            {"csdfirbmcshrink": {"independent": {STATE: {MAP: {EDGE:
            FIELD}}}}}). A map is independent in a control state when
            every edge out of it is a self-loop and none is tau, every
            edge writing the map moves the instance at its received field
            alone and updates no ghost, and no other edge, no invariant
            and no ghost update reads the map.
-symmetry   annotates, for a driver's --symmetry, what it renames a state
            by, as CHECKS declares SYMMETRIC ("annotations": {"csdfirbmcshrink":
            {"symmetry": {"groups": [[ID, ...], ...], "names": [...],
            "fields": [...], "maps": [...]}}}). The declaration is the
            user's assertion, which is not judged here: run csdflint
            -checks CHECKS on the diagram before relying on --symmetry. A
            declaration that says no groups is refused.

What a function the checks data names reads, and the values of its types,
are told by the glue of the language the diagram records: the one
-evaluator gives for it, else csdfglue-LANG on the PATH; a diagram
recording no language takes the one glue given. Refused, with exit 2 and
why: no reduction given, checks data naming an update of a ghost or an
invariant with no such glue, a glue given of another language only, a
property reading any name, and a post giving a removed variable otherwise
than by one value.

Options:
`

const usageExamples = `Examples:
  $ %[1]s -cone -por -evaluator 'go=csdfglue-go defs.go' checks.json < printer.json > shrunk.json
  $ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model shrunk.json checks.json
`

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		o := &Options{}
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, usageHead, Name)
			flags.PrintDefaults()
			fmt.Fprintf(w, "\n"+usageExamples, Name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG the diagram records, telling what the functions the checks data names read (default: csdfglue-LANG on the PATH)", func(word string) error {
			return o.Glues.Evaluators.Give(word)
		})
		flags.BoolVar(&o.Reductions.Cone, "cone", false, "remove the state variables outside the cone of influence of CHECKS")
		flags.BoolVar(&o.Reductions.POR, "por", false, "annotate the maps whose instances move independently, for --por")
		flags.BoolVar(&o.Reductions.Symmetry, "symmetry", false, "annotate what --symmetry renames, as CHECKS declares SYMMETRIC")
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfirbmcshrinkcmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("csdfirbmcshrinkcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		o.Common = common
		if common.Help || common.Version {
			return o, nil
		}
		if flags.NArg() != 1 {
			return nil, fmt.Errorf("give CHECKS, the diagram on the standard input, not %d argument(s)", flags.NArg())
		}
		o.Checks = flags.Arg(0)
		return o, nil
	}
}

// NewMainFunc writes the shrunk diagram.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if err := run(opts, inout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}

// errNoReduction is the refusal of a command line giving no reduction.
var errNoReduction = errors.New("give -cone, -por or -symmetry: the reductions to shrink the diagram by")

func run(opts *Options, inout *cli.ProcInout) (err error) {
	raw, err := io.ReadAll(inout.Stdin)
	if err != nil {
		return err
	}
	d, err := core.ReadDiagramLenient(raw)
	if err != nil {
		return fmt.Errorf("the standard input: %w", err)
	}
	if err := d.RequireLanguage(); err != nil {
		return fmt.Errorf("the standard input: %w", err)
	}
	data, dataRaw, err := toolinput.ReadChecksDataRaw(opts.Checks)
	if err != nil {
		return err
	}
	g := gluelaunch.NewLazy(opts.Glues, d.Language, dataRaw, data.NamesProperties(), inout.Env, inout.Stderr)
	defer func() { err = errors.Join(err, g.Close()) }()
	out, err := shrink.Shrink(raw, opts.Reductions, shrink.PropertiesOf(data, g))
	if errors.Is(err, shrink.ErrNoReduction) {
		return errNoReduction
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(inout.Stdout, "%s\n", out)
	return err
}
