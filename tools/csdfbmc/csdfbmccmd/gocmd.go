package csdfbmccmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	pumlparallel "github.com/Kuniwak/puml-parallel/v10"
	"github.com/Kuniwak/puml-parallel/v10/cli"
	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v10/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v10/tools"
)

const goUsage = `Usage: csdfbmc go [-go CMD] [-cache DIR] [-source FILE] <diagram.json> <defs-dir> <module-dir> [checker options]

Experimental. Compiles the atoms of the diagram, written in Go
(docs/GO_GLUE.md), the definitions (package defs) and the checks module
(package module) with the walk into one executable, or finds it already
built, and runs it on the diagram with the checker options it takes:
--max-states N, --env NAME=true|false, --all, --json, --cone and --por.

  -go CMD       the go command that builds it (default: $CSDFBMC_GO, else
                go on the PATH)
  -cache DIR    where the executables are kept (default: csdfbmc-go under
                $CSDFBMC_CACHE, else the user cache directory)
  -source FILE  where the diagram is written, which a compile error of an
                atom names (default: the diagram)
`

// goOptions are the arguments of csdfbmc go.
type goOptions struct {
	goCmd, cache, source  string
	diagram, defs, module string
	rest                  []string
}

func parseGo(args []string, env func(string) string, stderr io.Writer) (*goOptions, error) {
	o := &goOptions{}
	fs := flag.NewFlagSet("csdfbmc go", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.goCmd, "go", "", "")
	fs.StringVar(&o.cache, "cache", filepath.Join(csdfbmc.CacheRoot(env), "csdfbmc-go"), "")
	fs.StringVar(&o.source, "source", "", "")
	if err := fs.Parse(args); err != nil {
		fmt.Fprint(stderr, goUsage)
		return nil, err
	}
	if fs.NArg() < 3 {
		fmt.Fprint(stderr, goUsage)
		return nil, fmt.Errorf("csdfbmc go needs <diagram.json> <defs-dir> <module-dir>")
	}
	o.diagram, o.defs, o.module, o.rest = fs.Arg(0), fs.Arg(1), fs.Arg(2), fs.Args()[3:]
	if o.source == "" {
		o.source = o.diagram
	}
	return o, nil
}

// runGo is csdfbmc go on args: it builds the executable and runs it with
// the diagram and the checker options, its exit status passed through.
func runGo(args []string, inout *cli.ProcInout) error {
	o, err := parseGo(args, inout.Env, inout.Stderr)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	goCmd, err := csdfbmc.GoCommand(o.goCmd, inout.Env)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	data, err := os.ReadFile(o.diagram)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	b := compile.Builder{Go: goCmd, Cache: o.cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ()}
	exe, err := b.Build(compile.Inputs{Diagram: data, File: o.source, Defs: o.defs, Module: o.module})
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	cmd := exec.Command(exe, append([]string{o.diagram}, o.rest...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = inout.Stdin, inout.Stdout, inout.Stderr
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	if err := runRelaying(cmd, signals); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return &tools.ExitStatusError{Status: exit.ExitCode()}
		}
		return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("cannot run %s: %v", exe, err)}
	}
	return nil
}
