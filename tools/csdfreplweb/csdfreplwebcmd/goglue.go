package csdfreplwebcmd

import (
	"fmt"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// GoGlueOf is the Go glue o gives for the diagram d of the file file,
// which a compile error of an atom names, built by web.GoGlueOf with
// checker, in the environment of inout.
func GoGlueOf(o GoGlueOptions, checker bmc.Checker, d *core.Diagram, file string, inout *cli.ProcInout) (*web.GoGlue, error) {
	goCmd, err := csdfbmc.GoCommand(o.Go, inout.Env)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	diagram, err := core.MarshalDiagram(d)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	b := compile.Builder{Go: goCmd, Cache: o.Cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
		Environ: inout.Environ(), Target: compile.WebAssembly}
	glue, err := web.GoGlueOf(b, compile.Inputs{Diagram: diagram, File: file, Defs: o.Defs, Module: o.Module}, checker)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
	}
	return glue, nil
}
