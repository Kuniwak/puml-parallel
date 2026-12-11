// Package checkspass is a pass over CSDF-IR guided by checks data, as a
// command: it reads a diagram's JSON on its standard input, CHECKS as its
// argument, and writes what its pass makes of them, asking the glue of the
// diagram's language, started at the first question (gluelaunch.Lazy):
// what the updates of the ghosts and the invariants of CHECKS read
// (csdfircone, csdfirpor); a pass asking none (csdfirsym) takes no
// -evaluator and builds no glue (NewGluelessMainFunc).
package checkspass

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Options are a pass command's.
type Options struct {
	Common *tools.CommonOptions
	// Glues are the glues given by -evaluator LANG=CMD, telling what the
	// functions the checks data names read.
	Glues gluelaunch.GivenGlues
	// Checks is the path of the checks data.
	Checks string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// Input is what a pass reads: the diagram's JSON Raw, read once, and the
// Diagram it is, read leniently; and the checks Data, read of ChecksRaw.
type Input struct {
	Raw       []byte
	Diagram   *core.Diagram
	Data      *checks.Data
	ChecksRaw []byte
}

// Pass is what a command makes of its Input, asking g, the glue of the
// diagram's language, started when the pass first asks it.
type Pass func(in Input, g *gluelaunch.Lazy) ([]byte, error)

// GluelessPass is what a command asking no glue makes of its Input.
type GluelessPass func(in Input) ([]byte, error)

// OfReads is the Pass of pass, a function of the diagram's JSON and of
// what the checks data's properties read (gluelaunch.Lazy.Reads).
func OfReads(pass func(raw io.Reader, reads glue.Checks) ([]byte, error)) Pass {
	return func(in Input, g *gluelaunch.Lazy) ([]byte, error) {
		reads, err := g.Reads()
		if err != nil {
			return nil, err
		}
		return pass(bytes.NewReader(in.Raw), reads)
	}
}

// Usage is a pass command's usage: Head before its options and Examples
// after them, each a format of the command's name (%[1]s).
type Usage struct {
	Head, Examples string
}

// NewParseOptionsFunc parses the options of the command name, whose usage
// is usage, -evaluator among them.
func NewParseOptionsFunc(name string, usage Usage) cli.ParseOptionsFunc[*Options] {
	return newParseOptionsFunc(name, usage, true)
}

// NewGluelessParseOptionsFunc parses the options of the command name,
// whose usage is usage, of a pass asking no glue: no -evaluator.
func NewGluelessParseOptionsFunc(name string, usage Usage) cli.ParseOptionsFunc[*Options] {
	return newParseOptionsFunc(name, usage, false)
}

func newParseOptionsFunc(name string, usage Usage, evaluator bool) cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		o := &Options{}
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, usage.Head, name)
			flags.PrintDefaults()
			fmt.Fprintf(w, "\n"+usage.Examples, name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		if evaluator {
			flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG the diagram records, telling what the functions the checks data names read (default: csdfglue-LANG on the PATH)", func(word string) error {
				return o.Glues.Evaluators.Give(word)
			})
		}
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("checkspass.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("checkspass.NewParseOptionsFunc: validate common options failed: %w", err)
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

// NewMainFunc writes what pass makes of the diagram.
func NewMainFunc(pass Pass) cli.MainFunc[*Options] {
	return newMainFunc(func(opts *Options, in Input, inout *cli.ProcInout) (out []byte, err error) {
		g := gluelaunch.NewLazy(opts.Glues, in.Diagram.Language, in.ChecksRaw, in.Data.NamesProperties(), inout.Env, inout.Stderr)
		defer func() { err = errors.Join(err, g.Close()) }()
		return pass(in, g)
	})
}

// NewGluelessMainFunc writes what pass makes of the diagram, starting no
// glue.
func NewGluelessMainFunc(pass GluelessPass) cli.MainFunc[*Options] {
	return newMainFunc(func(_ *Options, in Input, _ *cli.ProcInout) ([]byte, error) { return pass(in) })
}

// runOf is a command's run of its Input.
type runOf func(opts *Options, in Input, inout *cli.ProcInout) ([]byte, error)

func newMainFunc(pass runOf) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if err := run(pass, opts, inout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}

func run(pass runOf, opts *Options, inout *cli.ProcInout) error {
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
	parsed, err := toolinput.ReadChecksData(opts.Checks)
	if err != nil {
		return err
	}
	out, err := pass(opts, Input{Raw: raw, Diagram: d, Data: parsed, ChecksRaw: data}, inout)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(inout.Stdout, "%s\n", out)
	return err
}
