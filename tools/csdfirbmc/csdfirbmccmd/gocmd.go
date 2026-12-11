package csdfirbmccmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

const goUsage = `Usage: csdfirbmc go [-go CMD] [-cache DIR] next <diagram.json> <defs-dir> (<checks.json> | <module-dir>) (--initial | --state JSON --edge N)

Experimental. Compiles the atoms of the diagram, written in Go
(docs/GO_GLUE.md), the definitions (package defs) and the checks data, a
file (docs/GLUE_COMMANDS.md, Checks data and checks code), each function it
names an exported function of the definitions reading the names of its
parameters, or the checks module, a directory (package module), into one
executable, or finds it already built, and answers with it what
csdfirbmc next answers, taking (--initial | --state JSON --edge N).

The walk of a diagram is removed: walk the model csdfiremit emits,
csdfiremit -evaluator 'go=csdfglue-go DEFS-DIR/*.go' -o DIR DIAGRAM checks.json,
then go build in DIR (docs/GLUE_COMMANDS.md, Migration).

  -go CMD       the go command that builds it (default: $CSDFBMC_GO, else
                go on the PATH)
  -cache DIR    where the executables are kept (default: csdfirbmc-go under
                $CSDFBMC_CACHE, else the user cache directory)
`

// goOptions are the arguments of csdfirbmc go.
type goOptions struct {
	goCmd, cache          string
	diagram, defs, module string
	rest                  []string
}

func parseGo(args []string, env func(string) string, stderr io.Writer) (*goOptions, error) {
	o := &goOptions{}
	fs := flag.NewFlagSet("csdfirbmc go", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.goCmd, "go", "", "")
	fs.StringVar(&o.cache, "cache", "", "")
	if err := fs.Parse(args); err != nil {
		fmt.Fprint(stderr, goUsage)
		return nil, err
	}
	if o.cache == "" {
		cache, err := gluelaunch.GoCache(env)
		if err != nil {
			return nil, err
		}
		o.cache = cache
	}
	args = fs.Args()
	if len(args) == 0 || args[0] != "next" {
		fmt.Fprint(stderr, goUsage)
		return nil, errWalkRemoved
	}
	args = args[1:]
	if len(args) < 3 {
		fmt.Fprint(stderr, goUsage)
		return nil, fmt.Errorf("csdfirbmc go next needs <diagram.json> <defs-dir> (<checks.json> | <module-dir>)")
	}
	o.diagram, o.defs, o.module, o.rest = args[0], args[1], args[2], args[3:]
	return o, nil
}

// errWalkRemoved is csdfirbmc go given other than next: its walk is
// removed (#515, step 1.8).
var errWalkRemoved = errors.New("csdfirbmc go walks no diagram any more; it answers next only. Walk the model csdfiremit emits: csdfiremit -evaluator 'go=csdfglue-go DEFS-DIR/*.go' -o DIR DIAGRAM checks.json, then go build in DIR")

// runGo is csdfirbmc go next on args: it builds the executable and runs it
// with next, the diagram and the rest, its exit status passed through.
func runGo(args []string, inout *cli.ProcInout) error {
	o, err := parseGo(args, inout.Env, inout.Stderr)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	goCmd, err := gluelaunch.GoCommand(o.goCmd, inout.Env)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	data, err := os.ReadFile(o.diagram)
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	// What the build refuses is said before it, which takes long.
	if err := compile.Check(bytes.NewReader(data)); err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	b := compile.Builder{Go: goCmd, Cache: o.cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: inout.Environ(), Target: compile.Native}
	// A signal stops the build, which says so; after it the default ends
	// the walk.
	ctx, stop := cli.Interruptible(inout.Context)
	exe, err := b.Build(ctx, compile.Inputs{Diagram: data, Defs: o.defs, Module: o.module})
	stop()
	if err != nil {
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	cmd := exec.Command(exe, slices.Concat([]string{"next", o.diagram}, o.rest)...)
	return tools.RunPassthrough(cmd, inout, gluelaunch.RunRelayingInterrupts, fmt.Sprintf("cannot run %s", exe))
}
