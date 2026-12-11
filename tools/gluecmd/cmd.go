// Package gluecmd is the command of a bundled glue written in Python
// (gluelaunch.BundledGlue): csdfglue-python.
package gluecmd

import (
	"flag"
	"fmt"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Options are the command's: the common options, DEFS, the paths given,
// and Command, the interpreter the glue runs by (PythonOption).
type Options = tools.DefsOptions

// PythonOption is --python, the interpreter a glue written in Python runs by.
var PythonOption = tools.CommandOption{Name: "python", Default: "python3", Usage: "the interpreter the glue runs by, a path or a name on the PATH"}

// NewCommandFunc composes the bundled glue g's command function,
// for its main package, csdfhelp's registry and the tests.
func NewCommandFunc(g gluelaunch.BundledGlue) cli.CommandFunc {
	return tools.NewCommandFunc(NewParseOptionsFunc(g), NewMainFunc(g))
}

// NewParseOptionsFunc parses the options of the command of g.
func NewParseOptionsFunc(g gluelaunch.BundledGlue) cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(g.Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %[1]s [options] [DEFS...]

Runs the glue of the language %[2]s, speaking the evaluator protocol
(docs/GLUE_CAPABILITIES.md): one JSON request per line on standard input, one
JSON answer per line on standard output. A tool starts it as the command
line of its %[4]s.

%[3]s

The glue is Python (standard library only, 3.11 or later); this binary
carries its sources and runs them with the interpreter --python names, a
path or a name on the PATH, python3 unless told otherwise. The sources are unpacked once per content under
$CSDF_CACHE/csdfbmc, else under the user cache directory, shared by every
bundled glue written in Python.

Options:
`, g.Name, g.Language, g.Definitions, g.Option)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ %s
`, g.Example)
		}
		opts, err := tools.ParseDefsCommandOptions(flags, args, PythonOption)
		if err != nil {
			return nil, fmt.Errorf("gluecmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// NewMainFunc runs the glue g, its exit status the glue's; a glue that
// cannot be started exits 2, as one failing before hello does.
func NewMainFunc(g gluelaunch.BundledGlue) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if tools.Convention(g.Convention).Print(opts.Convention, inout.Stdout) {
			return nil
		}
		python, err := gluelaunch.LookPath(opts.Command, "--"+PythonOption.Name)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		root, err := gluelaunch.CacheRoot(inout.Env, "CSDF_CACHE")
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		cmd, err := g.Command(python, root, opts.DEFS)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return tools.RunPassthrough(cmd, inout, (*exec.Cmd).Run, fmt.Sprintf("cannot run %s", python))
	}
}
