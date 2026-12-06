// Package csdfgluegocmd is the command csdfglue-go, the glue of atoms
// written in Go (csdf/bmc/goglue, docs/GLUE_COMMANDS.md).
package csdfgluegocmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/goglue"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name, the directory of its cache under
// $CSDF_CACHE.
const Name = "csdfglue-go"

// Summary is the line csdfhelp says the command in.
const Summary = "Runs the glue of atoms written in Go, compiled with its DEFS, speaking the evaluator protocol."

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// DEFS are the paths of the Go files given.
	DEFS []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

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

It builds with $CSDF_GO, a path or a name on the PATH, else the go on the
PATH, and keeps what it builds under $CSDF_CACHE/%[1]s, else under the
user cache directory.

Options:
`, Name)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfhide -evaluator 'csdfglue-go defs.go' -channels 'sync' a.puml
`)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfgluegocmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("csdfgluegocmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		return &Options{Common: common, DEFS: flags.Args()}, nil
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
		for _, p := range opts.DEFS {
			if info, err := os.Stat(p); err != nil {
				return &tools.ExitStatusError{Status: 2, Message: err.Error()}
			} else if info.IsDir() {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s is a directory; DEFS are Go files of the package defs", p)}
			}
		}
		goCmd, err := csdfbmc.Command(csdfbmc.Choice{Variable: "CSDF_GO", Default: "go"}, inout.Env)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		root, err := csdfbmc.CacheRoot(inout.Env, "CSDF_CACHE")
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		b := compile.Builder{Go: goCmd, Cache: filepath.Join(root, Name), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
			Environ: os.Environ(), Target: compile.Evaluator}
		// DEFS are compiled before hello, of no atom, so that an error in
		// them is said first.
		if _, err := b.BuildEvaluator(compile.EvaluatorInputs{Defs: opts.DEFS, Checks: compile.NoChecks}); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		if err := goglue.NewEmitting(opts.DEFS, goglue.Process(b, inout.Stderr), b.Emit).Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}
