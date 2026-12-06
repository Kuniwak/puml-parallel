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
		results := tracechk.CheckAll(opts.Match.Rule(), opts.Mode, diagram, traces)
		for _, result := range results {
			if err := tracechk.WriteMarkdown(inout.Stdout, diagram, result, opts.Mode); err != nil {
				return fmt.Errorf("csdftracechkcmd.NewMainFunc: %w", err)
			}
		}
		violated, err := opts.Mode.Violated(diagram, results)
		if err != nil {
			return fmt.Errorf("csdftracechkcmd.NewMainFunc: %w", err)
		}
		if violated {
			return errors.New(violation(opts.Mode.Expect()))
		}
		return nil
	}
}

// violation is the message of a run whose results go against expect.
func violation(expect tracechk.Expect) string {
	switch expect {
	case tracechk.ExpectPresent:
		return "csdftracechkcmd.NewMainFunc: some trace is not a trace of the diagram even with every guard true, or states a refusal the diagram cannot make whatever its guards"
	case tracechk.ExpectAbsent:
		return "csdftracechkcmd.NewMainFunc: some trace, with its refusals, is present in the diagram whatever its clauses"
	default:
		panic(fmt.Sprintf("csdftracechkcmd: unknown expectation %d", expect))
	}
}
