// Package csdfirconecmd is the command csdfircone, a pass over CSDF-IR: it
// reads a diagram's JSON on its standard input and writes it without the
// state variables outside the cone of influence of the checks data
// (explore.Coned), annotated with them.
package csdfirconecmd

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfircone"

// Summary is the line csdfhelp says the command in.
const Summary = "Removes from a diagram's JSON the state variables outside the cone of influence of the checks data, annotating it with them."

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// Evaluator is the command line of the glue telling what the functions
	// the checks data names read; empty for none.
	Evaluator string
	// Checks is the path of the checks data.
	Checks string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		o := &Options{}
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %s [options] CHECKS < DIAGRAM.json > CONED.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, and writes it to the standard output without the state variables
outside the cone of influence of the checks data CHECKS: those whose
values decide, along no path, whether a step can be taken, what it leads
to in the others, or what an invariant or a ghost update reads. Each is
removed from the states holding it, with the conjuncts of the posts
giving it one value (an equality to a term, a frame, an update), and the
diagram is annotated with them ("annotations": {"csdfircone": {"removed":
[...]}}), which csdfirbmc and the drivers of emitted models report, so a
reader tells a variable not in the model from one absent. The states and
the traces a walk finds are those of csdfirbmc --cone.

What a function the checks data names reads is told by its glue, given
by -evaluator; checks data naming an update of a ghost or an invariant
without it is refused with exit 2, and so are a property reading any
name, and a post giving a removed variable otherwise than by one value.

Options:
`, Name)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ %[1]s -evaluator 'csdfglue-go defs.go' checks.json < printer.json > coned.json
  $ csdfiremit -evaluator 'csdfglue-go defs.go' -o model coned.json checks.json
`, Name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		flags.StringVar(&o.Evaluator, "evaluator", "", "the command line of the glue of the diagram's language, telling what the functions the checks data names read")
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfirconecmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("csdfirconecmd.NewParseOptionsFunc: validate common options failed: %w", err)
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

// NewMainFunc writes the coned diagram.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if err := cone(opts, inout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}

func cone(opts *Options, inout *cli.ProcInout) error {
	raw, err := io.ReadAll(inout.Stdin)
	if err != nil {
		return err
	}
	// Read leniently: a key this release does not read passes through.
	var doc core.DiagramDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("the standard input: %w", err)
	}
	d, err := doc.Diagram()
	if err != nil {
		return fmt.Errorf("the standard input: %w", err)
	}
	data, err := os.ReadFile(opts.Checks)
	if err != nil {
		return err
	}
	parsed, err := tools.ReadChecksData(opts.Checks)
	if err != nil {
		return err
	}
	reads, err := propertyReads(opts.Evaluator, d, parsed, data, inout.Stderr)
	if err != nil {
		return err
	}
	out, err := explore.Coned(raw, reads)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(inout.Stdout, "%s\n", out)
	return err
}

// propertyReads are what the updates of the ghosts and the invariants of
// the checks data data, parsed, read, as the glue of the command line
// evaluator, of d's language, says; with none, data naming any is
// refused.
func propertyReads(evaluator string, d *core.Diagram, parsed *checks.Data, data []byte, stderr io.Writer) (glue.Checks, error) {
	if len(parsed.Ghosts) == 0 && len(parsed.Invariants) == 0 {
		return glue.Checks{}, nil
	}
	if evaluator == "" {
		return glue.Checks{}, errors.New("the checks data names updates of ghosts or invariants, whose reads only their glue tells: give it by -evaluator CMD")
	}
	if d.Language == nil {
		return glue.Checks{}, errors.New("the diagram records no language, so no glue tells what the functions of the checks data read")
	}
	c, err := glue.StartCommandLine(evaluator, stderr)
	if err != nil {
		return glue.Checks{}, fmt.Errorf("-evaluator: %w", err)
	}
	if err := c.RequireLanguage(d.Language.Name); err != nil {
		return glue.Checks{}, errors.Join(fmt.Errorf("-evaluator: %w, the diagram's language", err), c.Close())
	}
	code, err := c.ChecksCode(data)
	if err != nil {
		return glue.Checks{}, errors.Join(fmt.Errorf("-evaluator: %w", err), c.Close())
	}
	out := glue.Checks{Invariants: code.Invariants}
	for _, g := range code.Ghosts {
		out.Ghosts = append(out.Ghosts, glue.Ghost{Name: g.Name, Updates: g.Updates})
	}
	return out, c.Close()
}
