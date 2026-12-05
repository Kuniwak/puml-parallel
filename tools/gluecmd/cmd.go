// Package gluecmd is the command of a bundled glue written in Python
// (csdfbmc.BundledGlue): csdfglue-python, csdfglue-ja and csdfglue-en.
package gluecmd

import (
	"errors"
	"flag"
	"fmt"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// DEFS are the paths given.
	DEFS []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseOptionsFunc parses the options of the command of g.
func NewParseOptionsFunc(g csdfbmc.BundledGlue) cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(g.Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %[1]s [options] [DEFS...]

Runs the glue of the language %[2]s, speaking the evaluator protocol
(docs/GLUE_CAPABILITIES.md): one JSON request per line on standard input, one
JSON answer per line on standard output. A tool starts it as the command
line of its -evaluator.

%[3]s

The glue is Python (standard library only, 3.11 or later); this binary
carries its sources and runs them with $CSDF_PYTHON, a path or a name on the
PATH, else python3. The sources are unpacked once per content under
$CSDF_CACHE/csdfbmc, else under the user cache directory, shared by every
bundled glue written in Python.

Options:
`, g.Name, g.Language, g.Definitions)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfhide -evaluator '%s' -channels 'sync' a.puml
`, g.Name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("gluecmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("gluecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		return &Options{Common: common, DEFS: flags.Args()}, nil
	}
}

// NewMainFunc runs the glue g, its exit status the glue's; a glue that
// cannot be started exits 2, as one failing before hello does.
func NewMainFunc(g csdfbmc.BundledGlue) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		python, err := csdfbmc.Command(csdfbmc.Choice{Variable: "CSDF_PYTHON", Default: "python3"}, inout.Env)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		root, err := csdfbmc.CacheRoot(inout.Env, "CSDF_CACHE")
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		cmd, err := g.Command(python, root, opts.DEFS)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		cmd.Stdin = inout.Stdin
		cmd.Stdout = inout.Stdout
		cmd.Stderr = inout.Stderr
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				// The glue has said what went wrong.
				return &tools.ExitStatusError{Status: exit.ExitCode()}
			}
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("cannot run %s: %v", python, err)}
		}
		return nil
	}
}
