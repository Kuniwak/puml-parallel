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
	"github.com/Kuniwak/puml-parallel/v14/usererr"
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
	flags.StringVar(&raw.expect, "expect", "present", "what each trace is expected to be in the diagram: present|absent")
	tools.DeclareTraceListOption(flags, &raw.traceList)
	tools.DeclareCommonOptions(flags, &raw.common)
	tools.DeclareLiftOptions(flags, &raw.glue)
	tools.DeclarePythonOption(flags, &raw.glue.Python)
	return raw
}

// Parse parses args on flags, on which Declare declared raw, and validates
// the options; mode gives, once the flags are parsed, the mode of the tool
// under the expectation -expect names.
func Parse(flags *flag.FlagSet, raw *RawOptions, args []string, inout *cli.ProcInout, mode func(tracechk.Expect) (tracechk.Mode, error)) (*Options, error) {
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
	e, err := tracechk.ParseExpect(raw.expect)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}
	md, err := mode(e)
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
	return &Options{Glue: raw.glue, Common: commonOpts, Match: m, Mode: md, Diagram: diagram, Traces: traces}, nil
}

// NewMainFunc reads the diagram and the traces, refusing a trace accept
// does not take with advice appended to the reason, reports each
// (tracechk.Run), and fails the run with violation's message of the mode
// when the results go against it.
func NewMainFunc(accept tracechk.Accept, advice string) cli.MainFunc[*Options] {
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
				return fmt.Errorf("%s; %s", err.Error(), advice)
			}
			traces = append(traces, trace)
		}

		// Every trace is reported, and the exit status is the verdict on top of
		// the reports: a run that fails still has to say where each trace failed.
		violated, err := tracechk.Run(opts.Match.Rule(), opts.Mode, diagram, traces, inout.Stdout)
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

// EventsUsage is the part of the usage of a trace checking tool on how a
// trace event is looked up in the diagram and how traces are given.
const EventsUsage = `Events are free-form text and their notation is not fixed, so the way a trace
event is looked up in the diagram is one of two simple rules chosen by -match:

  exact   the event's channel, and a field of each direction in order, each
          ?x or !x with x the field's name or its value, which is not read:
          "insert?coin" and "insert?3" are the event of insert?coin (default)
  prefix  the channel and the first fields, stopping at their boundaries, so
          a trace whose fields were stripped ("insert") matches insert?coin

A value in a trace event may not hold ? or !, which mark its fields, and a
marker needs a value after it: "insert?" matches nothing.

Anything richer is best done to the trace beforehand, e.g. with sed or qhs. The
diagram may be "-" for standard input; traces must be files. Too many traces
for the command line can be listed in a TSV given by -traces, whose header is
the single column "path" and whose every other row is the path of a trace TSV
(relative to the working directory); it is read as a trace TSV is, is added to
the trace arguments, and may be "-" for standard input unless the diagram is.

`

// OptionError is err, said of the options a reader gave: its message is
// what to show, and err stays reachable by errors.Is.
func OptionError(what string, err error) error { return &optionError{what: what, err: err} }

type optionError struct {
	what string
	err  error
}

func (e *optionError) Error() string { return e.what + ": " + usererr.Message(e.err) }
func (e *optionError) Unwrap() error { return e.err }

// UserFacing marks the message as the one to show (usererr.UserFacing).
func (e *optionError) UserFacing() {}
