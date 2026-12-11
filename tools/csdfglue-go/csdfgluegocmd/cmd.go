// Package csdfgluegocmd is the command csdfglue-go, the glue of atoms
// written in Go (csdf/goglue, docs/GLUE_COMMANDS.md).
package csdfgluegocmd

import (
	"flag"
	"fmt"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/goglue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name, the directory of its cache under
// $CSDF_CACHE.
const Name = "csdfglue-go"

// Summary is the line csdfhelp says the command in.
const Summary = "Runs the glue of atoms written in Go, compiled with its DEFS, speaking the evaluator protocol."

// Options are the command's: the common options, DEFS, the paths given,
// and Command, the go command the glue builds with (GoOption).
type Options = tools.DefsOptions

// GoOption is --go, the go command the glue builds with.
var GoOption = tools.CommandOption{Name: "go", Default: "go", Usage: "the go command the glue builds with, a path or a name on the PATH"}

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %s [options] [DEFS.go...]

Runs the glue of the language go, speaking the evaluator protocol
(docs/GLUE_CAPABILITIES.md): one JSON request per line on standard input, one
JSON answer per line on standard output. A tool starts it as the command
line of its -evaluator.

DEFS are Go files of the package defs (files, not a directory), which may
import the standard library, csdf/bmc/spec and csdf/bmc/value
(docs/GO_GLUE.md, Definitions). The glue renders and lifts the constructs
as its markers itself; it compiles the atoms and the input functions it is
asked of with DEFS and the checks data the checks request carries, and
answers their evaluation by the program built, built again of every atom
asked before when it is asked of a new one. DEFS that do not compile are
refused with exit 2 before hello is answered.

It answers emit (docs/GLUE_COMMANDS.md, Emitted models) by the files of a
Go module: the diagram's model, compiled of its atoms, DEFS and the checks
data, explored by the Go driver, which takes csdfirbmc's --max-states and
--jobs and prints csdfirbmc's JSON report, and refuses with exit 2 every
other option of csdfirbmc. The module carries the checker's sources and
builds with go build in its directory, with nothing else.

It builds with the go command --go names, a path or a name on the PATH,
go unless told otherwise, and keeps what it builds under $CSDF_CACHE/%[1]s, else under the
user cache directory.

Options:
`, Name)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfhide -evaluator 'csdfglue-go defs.go' -channels 'sync' a.puml
`)
		}
		opts, err := tools.ParseDefsCommandOptions(flags, args, GoOption)
		if err != nil {
			return nil, fmt.Errorf("csdfgluegocmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// NewMainFunc runs the glue on the standard streams; DEFS that cannot be
// read or compiled, and a go command or a cache that cannot be had, are
// exit 2 before hello is answered.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if tools.Convention(goglue.Convention).Print(opts.Convention, inout.Stdout) {
			return nil
		}
		if err := goglue.CheckDEFS(opts.DEFS); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		goCmd, err := gluelaunch.LookPath(opts.Command, "--"+GoOption.Name)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		root, err := gluelaunch.CacheRoot(inout.Env, "CSDF_CACHE")
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		// The glue serves its standard input until it ends: a signal ends it
		// as Go's default does, its evaluators with it.
		ctx := inout.Context
		b, err := goglue.NewBuilder(ctx, opts.DEFS, goCmd, filepath.Join(root, Name), inout.Environ())
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		b.Glue = Name + " " + version.Version
		if err := goglue.NewEmitting(opts.DEFS, goglue.Process(ctx, b, inout.Stderr), func(in compile.EmitInputs) (map[string][]byte, error) { return b.Emit(ctx, in) }).Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}
