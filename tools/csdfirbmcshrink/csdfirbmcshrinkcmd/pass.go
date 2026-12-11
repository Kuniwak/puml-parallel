package csdfirbmcshrinkcmd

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

// passOptions are a pass command's.
type passOptions struct {
	Common *tools.CommonOptions
	// Glues are the glues given by -evaluator LANG=CMD, telling what the
	// functions the checks data names read.
	Glues gluelaunch.GivenGlues
	// Checks is the path of the checks data.
	Checks string
}

// CommonOptions returns the parsed common options.
func (o *passOptions) CommonOptions() *tools.CommonOptions { return o.Common }

// passInput is what a pass reads: the diagram's JSON Raw, read once, and the
// Diagram it is, read leniently; and the checks Data, read of ChecksRaw.
type passInput struct {
	Raw       []byte
	Diagram   *core.Diagram
	Data      *checks.Data
	ChecksRaw []byte
}

// passFunc is what a command makes of its passInput, asking g, the glue of the
// diagram's language, started when the pass first asks it.
type passFunc func(in passInput, g *gluelaunch.Lazy) ([]byte, error)

// ofReads is the passFunc of pass, a function of the diagram's JSON and of
// what the checks data's properties read (gluelaunch.Lazy.Reads).
func ofReads(pass func(raw io.Reader, reads glue.Checks) ([]byte, error)) passFunc {
	return func(in passInput, g *gluelaunch.Lazy) ([]byte, error) {
		reads, err := g.Reads()
		if err != nil {
			return nil, err
		}
		return pass(bytes.NewReader(in.Raw), reads)
	}
}

// passUsage is a pass command's usage: Head before its options and Examples
// after them, each a format of the command's name (%[1]s).
type passUsage struct {
	Head, Examples string
}

// parsePassOptions parses args as the options of the command name, whose
// usage is usage, -evaluator among them and the flags declare declares
// on the command's flag set besides.
func parsePassOptions(name string, usage passUsage, args []string, inout *cli.ProcInout, declare func(*flag.FlagSet)) (*passOptions, error) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(inout.Stderr)
	o := &passOptions{}
	flags.Usage = func() {
		w := flags.Output()
		fmt.Fprintf(w, usage.Head, name)
		flags.PrintDefaults()
		fmt.Fprintf(w, "\n"+usage.Examples, name)
	}
	var raw tools.CommonRawOptions
	tools.DeclareCommonOptions(flags, &raw)
	flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG the diagram records, telling what the functions the checks data names read (default: csdfglue-LANG on the PATH)", func(word string) error {
		return o.Glues.Evaluators.Give(word)
	})
	declare(flags)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return &passOptions{Common: tools.CommonOptionsHelp}, nil
		}
		return nil, fmt.Errorf("csdfirbmcshrinkcmd.parsePassOptions: parse failed: %w", err)
	}
	common, err := tools.ValidateCommonOptions(&raw)
	if err != nil {
		return nil, fmt.Errorf("csdfirbmcshrinkcmd.parsePassOptions: validate common options failed: %w", err)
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

// newPassMainFunc writes what pass makes of the diagram.
func newPassMainFunc(pass passFunc) cli.MainFunc[*passOptions] {
	return func(opts *passOptions, inout *cli.ProcInout) error {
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

func run(pass passFunc, opts *passOptions, inout *cli.ProcInout) (err error) {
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
	g := gluelaunch.NewLazy(opts.Glues, d.Language, data, parsed.NamesProperties(), inout.Env, inout.Stderr)
	defer func() { err = errors.Join(err, g.Close()) }()
	out, err := pass(passInput{Raw: raw, Diagram: d, Data: parsed, ChecksRaw: data}, g)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(inout.Stdout, "%s\n", out)
	return err
}
