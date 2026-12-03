package csdftutorcmd

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb/engineload"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return newMainFunc(csdfreplwebcmd.RunPlantUML, func(opts *Options) engineload.Source { return csdfreplwebcmd.EngineOf(opts.Engine) })
}

func newMainFunc(render csdfreplwebcmd.RenderSVG, chooseEngine func(*Options) engineload.Source) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		s, err := ReadScenario(opts.Scenario)
		if err != nil {
			return fmt.Errorf("csdftutorcmd: %w", err)
		}
		pages := map[string]replweb.Page{}
		for _, name := range slices.Sorted(maps.Keys(s.Diagrams)) {
			page, err := pageOf(s.Diagrams[name], opts, render, inout)
			if err != nil {
				return fmt.Errorf("csdftutorcmd: diagram %s: %w", name, err)
			}
			pages[name] = page
		}
		engine, err := csdfreplwebcmd.LoadEngine(chooseEngine(opts))
		if err != nil {
			return err
		}
		kit, err := replweb.KitOf(engine)
		if err != nil {
			return fmt.Errorf("csdftutorcmd: %w", err)
		}
		return WriteTutorial(inout.Stdout, s, opts.Language, pages, kit)
	}
}

// tutorialGlue lifts the markers of a diagram of the tutorial recording
// Python: the glue its checks are read by.
var tutorialGlue = csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue"}

// pageOf is the page of the animator of the diagram of files: its formal
// file explored, drawn by render, of its prose when it is a twin, whose
// source and clauses, in the language of the tutorial, it shows too, its
// prose lifted through the glue of its language, started by inout.
func pageOf(files DiagramFiles, opts *Options, render csdfreplwebcmd.RenderSVG, inout *cli.ProcInout) (replweb.Page, error) {
	var page replweb.Page
	var d *core.Diagram
	err := tools.WithLift(tutorialGlue, inout, func(lift coreio.Lift) error {
		var err error
		page, d, err = replweb.ReadPage(files.Formal, lift)
		return err
	})
	if err != nil {
		return replweb.Page{}, err
	}
	drawn, source := files.Formal, page.Diagram
	if files.Prose != "" {
		prose, err := csdfreplwebcmd.ProseOf(map[string]string{opts.Language: files.Prose}, d, inout)
		if err != nil {
			return replweb.Page{}, err
		}
		page.Prose = prose
		raw, err := os.ReadFile(files.Prose)
		if err != nil {
			return replweb.Page{}, err
		}
		// The prose is the formal file line for line: its source shows
		// where the formal diagram is as the formal source does.
		if page.Source, err = replweb.SourceOf(filepath.Base(files.Prose), string(raw), page.Includes, d); err != nil {
			return replweb.Page{}, err
		}
		drawn, source = files.Prose, raw
	}
	if files.Checks != "" {
		checker := bmc.Checker{Checks: files.Checks, EvaluatorModule: "csdfbmc.python_glue " + strconv.Quote(files.Checks)}
		if page.Python, err = csdfreplwebcmd.PythonOf(checker, opts.Pyodide); err != nil {
			return replweb.Page{}, err
		}
	}
	svg, err := csdfreplwebcmd.Choose(opts.Renderer, render)(opts.PumlExec, filepath.Dir(drawn), source)
	if err != nil {
		return replweb.Page{}, err
	}
	return page.Drawn(svg, d)
}
