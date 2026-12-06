// Package tracechkcli is the command line csdftracechk and csdffailurechk
// share: their options, the reading of the traces, the reports and the exit
// status. Each tool states its usage, its reading and which traces it takes.
package tracechkcli

import (
	"bytes"
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Options are the parsed options of a trace checking tool.
type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue lifting the markers of a language other than go.
	Glue    csdfbmc.GlueCommand
	Match   tracechk.MatchName
	Mode    tracechk.Mode
	Diagram []byte
	// Traces are the trace TSVs as read; they are parsed by the main function.
	Traces []tools.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// RawOptions are the options as declared, before they are validated.
type RawOptions struct {
	match     string
	expect    string
	traceList string
	common    tools.CommonRawOptions
	glue      csdfbmc.GlueCommand
}

// Declare declares on flags the options the tools share: -match, -expect,
// -traces, the common options and those of the lift.
func Declare(flags *flag.FlagSet) *RawOptions {
	raw := &RawOptions{}
	flags.StringVar(&raw.match, "match", string(tracechk.MatchNameExact), "how a trace event is looked up in the diagram: exact|prefix")
	flags.StringVar(&raw.expect, "expect", "present", "what each trace with its refusals is expected to be: present|absent (absent needs -reading may)")
	tools.DeclareTraceListOption(flags, &raw.traceList)
	tools.DeclareCommonOptions(flags, &raw.common)
	tools.DeclareLiftOptions(flags, &raw.glue)
	tools.DeclarePythonOption(flags, &raw.glue.Python)
	return raw
}

// Parse parses args on flags, on which Declare declared raw, and validates
// the options under the reading the tool takes, which reading gives once the
// flags are parsed.
func Parse(flags *flag.FlagSet, raw *RawOptions, args []string, inout *cli.ProcInout, reading func() (tracechk.Reading, error)) (*Options, error) {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return &Options{Common: tools.CommonOptionsHelp}, nil
		}
		return nil, fmt.Errorf("tracechkcli.Parse: parse failed: %w", err)
	}

	commonOpts, err := tools.ValidateCommonOptions(&raw.common)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: validate common options failed: %w", err)
	}
	if commonOpts.Version {
		return &Options{Common: tools.CommonOptionsVersion}, nil
	}

	m, err := tracechk.ParseMatchName(raw.match)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}
	r, err := reading()
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}
	e, err := tracechk.ParseExpect(raw.expect)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}
	mode, err := tracechk.NewMode(r, e)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}

	rest := flags.Args()
	if len(rest) < 1 {
		return nil, errors.New("tracechkcli.Parse: want a diagram")
	}
	diagram, err := tools.ValidateArgsAsFilePath(rest[:1], inout)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: validate arguments failed: %w", err)
	}
	traces, err := tools.ReadTraceInputs(rest[0], rest[1:], raw.traceList, inout)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}
	return &Options{Glue: raw.glue, Common: commonOpts, Match: m, Mode: mode, Diagram: diagram, Traces: traces}, nil
}

// NewMainFunc reads the diagram and the traces, refusing a trace accept
// does not take, reports each, and fails the run when the results go
// against the mode (tracechk.Mode.Violated).
func NewMainFunc(accept func(tracechk.Trace) error) cli.MainFunc[*Options] {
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
			return fmt.Errorf("tracechkcli.NewMainFunc: %w", err)
		}

		traces := make([]tracechk.Trace, 0, len(opts.Traces))
		for _, input := range opts.Traces {
			trace, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
			if err != nil {
				return fmt.Errorf("tracechkcli.NewMainFunc: %w", err)
			}
			if err := accept(trace); err != nil {
				return fmt.Errorf("tracechkcli.NewMainFunc: %s: %w", input.Name, err)
			}
			traces = append(traces, trace)
		}

		// Every trace is reported, and the exit status is the verdict on top of
		// the reports: a run that fails still has to say where each trace failed.
		results := tracechk.CheckAll(opts.Match.Rule(), opts.Mode, diagram, traces)
		for _, result := range results {
			if err := tracechk.WriteMarkdown(inout.Stdout, diagram, result, opts.Mode); err != nil {
				return fmt.Errorf("tracechkcli.NewMainFunc: %w", err)
			}
		}
		violated, err := opts.Mode.Violated(diagram, results)
		if err != nil {
			return fmt.Errorf("tracechkcli.NewMainFunc: %w", err)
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
		return "tracechkcli.NewMainFunc: some trace is not a trace of the diagram even with every guard true, or states a refusal the diagram cannot make whatever its guards"
	case tracechk.ExpectAbsent:
		return "tracechkcli.NewMainFunc: some trace, with its refusals, is present in the diagram whatever its clauses"
	default:
		panic(fmt.Sprintf("tracechkcli: unknown expectation %d", expect))
	}
}
