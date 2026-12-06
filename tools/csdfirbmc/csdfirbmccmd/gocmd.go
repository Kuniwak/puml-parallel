package csdfirbmccmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"syscall"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

const goUsage = `Usage: csdfirbmc go [-go CMD] [-cache DIR] [-source FILE] <diagram.json> <defs-dir> (<checks.json> | <module-dir>) [checker options]
       csdfirbmc go [-go CMD] [-cache DIR] [-source FILE] next <diagram.json> <defs-dir> (<checks.json> | <module-dir>) (--initial | --state JSON --edge N) [--env NAME=true|false]...

Experimental. Compiles the atoms of the diagram, written in Go
(docs/GO_GLUE.md), the definitions (package defs) and the checks data, a
file (docs/GLUE_COMMANDS.md, Checks data and checks code), each function it
names an exported function of the definitions reading the names of its
parameters, or the checks module, a directory (package module), with the
walk into one executable, or finds it already
built, and runs it on the diagram with the checker options it takes:
--max-states N, --env NAME=true|false, --all, --json, --cone, --por,
--symmetry and --stats.
With next, it answers what csdfirbmc next answers, taking
(--initial | --state JSON --edge N) and --env NAME=true|false.

  -go CMD       the go command that builds it (default: $CSDFBMC_GO, else
                go on the PATH)
  -cache DIR    where the executables are kept (default: csdfirbmc-go under
                $CSDFBMC_CACHE, else the user cache directory)
  -source FILE  where the diagram is written, which a compile error of an
                atom names (default: the diagram)
`

// goOptions are the arguments of csdfirbmc go.
type goOptions struct {
	goCmd, cache, source  string
	sub                   []string // ["next"] for csdfirbmc go next, else empty
	diagram, defs, module string
	rest                  []string
}

func parseGo(args []string, env func(string) string, stderr io.Writer) (*goOptions, error) {
	o := &goOptions{}
	fs := flag.NewFlagSet("csdfirbmc go", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.goCmd, "go", "", "")
	fs.StringVar(&o.cache, "cache", "", "")
	fs.StringVar(&o.source, "source", "", "")
	if err := fs.Parse(args); err != nil {
		fmt.Fprint(stderr, goUsage)
		return nil, err
	}
	if o.cache == "" {
		cache, err := csdfbmc.GoCache(env)
		if err != nil {
			return nil, err
		}
		o.cache = cache
	}
	args = fs.Args()
	if len(args) > 0 && args[0] == "next" {
		o.sub, args = args[:1], args[1:]
	}
	if len(args) < 3 {
		fmt.Fprint(stderr, goUsage)
		return nil, fmt.Errorf("csdfirbmc go needs <diagram.json> <defs-dir> (<checks.json> | <module-dir>)")
	}
	o.diagram, o.defs, o.module, o.rest = args[0], args[1], args[2], args[3:]
	if o.source == "" {
		o.source = o.diagram
	}
	return o, nil
}

// runGo is csdfirbmc go on args: it builds the executable and runs it with
// next when given, the diagram and the checker options, its exit status
// passed through.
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
	// What the walk refuses is said before the build, which takes long.
	if err := compile.Check(data, o.source); err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	b := compile.Builder{Go: goCmd, Cache: o.cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Target: compile.Native}
	exe, err := b.Build(compile.Inputs{Diagram: data, File: o.source, Defs: o.defs, Module: o.module})
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	cmd := exec.Command(exe, slices.Concat(o.sub, []string{o.diagram}, o.rest)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = inout.Stdin, inout.Stdout, inout.Stderr
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	if err := csdfbmc.RunRelayingSignals(cmd, signals); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return &tools.ExitStatusError{Status: exit.ExitCode()}
		}
		return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("cannot run %s: %v", exe, err)}
	}
	return nil
}
