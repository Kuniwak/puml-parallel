package toolobligation

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// ObligationOptions are the options of a tool of one obligation over the
// proof model (docs/PROOF_MODEL.md, Tools): the proof glue, the checks
// data, the directory written under, and the diagram.
type ObligationOptions struct {
	Common *tools.CommonOptions
	Prover toolprover.ProverOptions
	Input  toolinput.FileInput
}

// CommonOptions returns the parsed common options.
func (o *ObligationOptions) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseObligationOptionsFunc parses the options of the tool name, whose
// usage, after its first line, is usage.
func NewParseObligationOptionsFunc(name, usage string) cli.ParseOptionsFunc[*ObligationOptions] {
	return func(args []string, inout *cli.ProcInout) (*ObligationOptions, error) {
		flags := flag.NewFlagSet(name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		o := &ObligationOptions{}
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, "Usage: %s -prover LANG=CMD -checks FILE -o DIR [file.puml|file.png]\n\n%s\nOptions:\n", name, usage)
			flags.PrintDefaults()
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		flags.Func("prover", "LANG=CMD: the command line of the proof glue of the diagram's language LANG (required)", func(word string) error {
			return o.Prover.Provers.Give(word)
		})
		flags.StringVar(&o.Prover.Out, "o", "", "the directory, new or empty, the obligation is written under (required)")
		flags.StringVar(&o.Prover.Checks, "checks", "", "the checks data, csdf-checks 2 (required)")
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &ObligationOptions{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("%s: parse failed: %w", name, err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("%s: validate common options failed: %w", name, err)
		}
		if common.Version {
			return &ObligationOptions{Common: tools.CommonOptionsVersion}, nil
		}
		o.Common = common
		if err := ValidateObligationOptions(o.Prover); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if o.Input, err = toolinput.ValidateArgsAsInput(flags.Args(), inout); err != nil {
			return nil, fmt.Errorf("%s: validate arguments failed: %w", name, err)
		}
		return o, nil
	}
}

// NewObligationMainFunc writes the obligation of kind (Obligation).
func NewObligationMainFunc(kind proofmodel.Kind) cli.MainFunc[*ObligationOptions] {
	return func(opts *ObligationOptions, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		return Obligation(opts.Prover, kind, "", []toolinput.FileInput{opts.Input}, inout)
	}
}
