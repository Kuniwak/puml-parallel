package csdfcoverselectcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		for _, c := range cover.UnusedCriteria(opts.Weights, opts.Rows) {
			fmt.Fprintf(inout.Stderr, "warning: -weights names %q, which no row has\n", c)
		}
		chosen, err := cover.Select(opts.Rows, opts.Weights, opts.Budget)
		if err != nil {
			return fmt.Errorf("csdfcoverselectcmd.NewMainFunc: %w", err)
		}
		if err := printChoices(inout, chosen, opts.JSON); err != nil {
			return fmt.Errorf("csdfcoverselectcmd.NewMainFunc: %w", err)
		}
		for _, r := range cover.Coverage(opts.Universe, opts.Rows, chosen) {
			fmt.Fprintf(inout.Stderr, "%s: %d/%d\n", r.Criterion, r.Covered, r.Total)
		}
		return nil
	}
}

func printChoices(inout *cli.ProcInout, chosen []cover.Choice, asJSON bool) error {
	if asJSON {
		return cover.WriteJSONL(inout.Stdout, chosen)
	}
	fmt.Fprintln(inout.Stdout, "rank\tcandidate\tgain")
	for i, c := range chosen {
		fmt.Fprintf(inout.Stdout, "%d\t%s\t%g\n", i+1, c.Candidate, c.Gain)
	}
	return nil
}
