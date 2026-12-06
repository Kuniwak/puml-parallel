package csdftracechkcmd

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/tools"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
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

		diagram, err := tools.ReadBytesLifted(opts.Glue, inout, opts.Diagram)
		if err != nil {
			return fmt.Errorf("csdftracechkcmd.NewMainFunc: %w", err)
		}

		traces := make([]tracechk.Trace, 0, len(opts.Traces))
		for _, input := range opts.Traces {
			trace, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
			if err != nil {
				return fmt.Errorf("csdftracechkcmd.NewMainFunc: %w", err)
			}
			traces = append(traces, trace)
		}

		// Every trace is reported, and the exit status is the verdict on top of
		// the reports: a run that fails still has to say where each trace failed.
		results := tracechk.CheckAll(opts.Match.Rule(), opts.Reading, diagram, traces)
		for _, result := range results {
			if err := tracechk.WriteMarkdown(inout.Stdout, diagram, result, opts.Expect); err != nil {
				return fmt.Errorf("csdftracechkcmd.NewMainFunc: %w", err)
			}
		}
		if opts.Expect == tracechk.ExpectAbsent {
			if tracechk.AnyPresent(results) {
				return errors.New("csdftracechkcmd.NewMainFunc: some trace, with its refusals, is present in the diagram with every guard true")
			}
			return nil
		}
		if tracechk.AnyRejected(results) {
			return errors.New("csdftracechkcmd.NewMainFunc: some trace is not a trace of the diagram even with every guard true, or states a refusal the diagram cannot make whatever its guards")
		}
		return nil
	}
}
