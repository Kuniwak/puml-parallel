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
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Options are the parsed options of a trace checking tool.
type Options struct {
	Common *tools.CommonOptions
	// Glue names the glues lifting the markers of a diagram's language.
	Glue    gluelaunch.GivenGlues
	Mode    tracechk.Mode
	Diagram toolinput.FileInput
	// Traces are the trace JSONs as read; they are parsed by the main function.
	Traces []toolinput.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// RawOptions are the options as declared, before they are validated.
type RawOptions struct {
	expect    string
	traceList string
	common    tools.CommonRawOptions
	glue      gluelaunch.GivenGlues
}

// Declare declares on flags the options the tools share: -expect, -traces,
// the common options and those of the lift.
func Declare(flags *flag.FlagSet) *RawOptions {
	raw := &RawOptions{}
	flags.StringVar(&raw.expect, "expect", "present", "what each trace is expected to be in the diagram: present|absent")
	toolinput.DeclareTraceListOption(flags, &raw.traceList)
	tools.DeclareCommonOptions(flags, &raw.common)
	toolglue.DeclareLiftOptions(flags, &raw.glue)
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
	diagram, err := toolinput.ValidateArgsAsInput(rest[:1], inout)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: validate arguments failed: %w", err)
	}
	traces, err := toolinput.ReadTraceInputs(rest[0], rest[1:], raw.traceList, inout)
	if err != nil {
		return nil, fmt.Errorf("tracechkcli.Parse: %w", err)
	}
	return &Options{Glue: raw.glue, Common: commonOpts, Mode: md, Diagram: diagram, Traces: traces}, nil
}

// NewMainFunc reads the diagram and the traces, refusing a trace accept
// does not take with advice appended to the reason, reports each
// (tracechk.Run), and fails the run with violation's message of the mode
// when the results go against it.
func NewMainFunc(accept tracechk.Accept, advice string, violation func(tracechk.Mode) string) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		// Every trace is reported, and the exit status is the verdict on top of
		// the reports: a run that fails still has to say where each trace failed.
		var violated bool
		err := toolglue.WithSpelling(opts.Glue, inout, func(lift coreio.Lift, spell core.Spell) error {
			diagram, err := coreio.ReadBytes(opts.Diagram.Name, bytes.NewReader(opts.Diagram.Bytes), lift)
			if err != nil {
				return err
			}
			traces := make([]tracechk.Trace, 0, len(opts.Traces))
			for _, input := range opts.Traces {
				trace, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
				if err != nil {
					return err
				}
				if err := accept(trace); err != nil {
					return fmt.Errorf("%s; %s", err.Error(), advice)
				}
				traces = append(traces, trace)
			}

			violated, err = tracechk.Run(opts.Mode, diagram, traces, inout.Stdout, spell)
			return err
		})
		if err != nil {
			return fmt.Errorf("tracechkcli.NewMainFunc: %w", err)
		}
		if violated {
			return errors.New("tracechkcli.NewMainFunc: " + violation(opts.Mode))
		}
		return nil
	}
}

// EventsUsage is the part of the usage of a trace checking tool on how a
// trace event is looked up in the diagram and how traces are given.
const EventsUsage = `Events are free-form text and their notation is not fixed, so a trace event is
looked up in the diagram by one simple rule: the event's channel, and a field
of each direction in order, each ?x or !x with x the field's name or its
value, which is not read: "insert?coin" and "insert?3" are the event of
insert?coin, and "insert" is the event of a channel insert with no field.

A value in a trace event may not hold ? or !, which mark its fields, and a
marker needs a value after it: "insert?" matches nothing.

Anything richer is best done to the trace beforehand, e.g. with sed or qhs. The
diagram may be "-" for standard input; traces must be files. Too many traces
for the command line can be listed in a TSV given by -traces, whose header is
the single column "path" and whose every other row is the path of a trace JSON
(relative to the working directory); it is read as CSV with a tab delimiter, is added to
the trace arguments, and may be "-" for standard input unless the diagram is.
A list of no path, with no trace argument, checks nothing and exits 0.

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
