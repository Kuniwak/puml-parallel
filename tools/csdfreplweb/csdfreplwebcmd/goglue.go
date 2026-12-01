package csdfreplwebcmd

import (
	"fmt"
	"os"

	pumlparallel "github.com/Kuniwak/puml-parallel/v11"
	"github.com/Kuniwak/puml-parallel/v11/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v11/tools/replweb"
)

// GoGlueOf is the Go glue o gives for the diagram d of the file file,
// which a compile error of an atom names, built by replweb.GoGlueOf with
// checker; env reads the environment.
func GoGlueOf(o GoGlueOptions, checker bmc.Checker, d *core.Diagram, file string, env func(string) string) (*replweb.GoGlue, error) {
	goCmd, err := csdfbmc.GoCommand(o.Go, env)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	diagram, err := core.MarshalDiagram(d)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	b := compile.Builder{Go: goCmd, Cache: csdfbmc.GoCache(env), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
		Environ: os.Environ(), Target: compile.WebAssembly}
	glue, err := replweb.GoGlueOf(b, compile.Inputs{Diagram: diagram, File: file, Defs: o.Defs, Module: o.Module}, checker)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	return glue, nil
}
