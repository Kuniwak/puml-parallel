package csdftutorcmd

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageload"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageopts"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageprose"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		engineOf := func(opts *Options) engineload.Source {
			return pageload.Engine("csdftutor", opts.Engine, inout.Environ())
		}
		return newMainFunc(pageopts.RunPlantUML, engineOf, func(opts *Options) scriptload.Source {
			return pageload.Scripts("csdftutor", opts.TscCmd, pageload.TutorialSources())
		})(opts, inout)
	}
}

func newMainFunc(render pageopts.RenderSVG, chooseEngine func(*Options) engineload.Source, chooseScripts func(*Options) scriptload.Source) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		s, err := tutorial.ReadScenario(opts.Scenario)
		if err != nil {
			return fmt.Errorf("csdftutorcmd: %w", err)
		}
		pages := map[string]web.Page{}
		for _, name := range slices.Sorted(maps.Keys(s.Diagrams)) {
			page, err := pageOf(s.Diagrams[name], opts, render, inout)
			if err != nil {
				return fmt.Errorf("csdftutorcmd: diagram %s: %w", name, err)
			}
			pages[name] = page
		}
		engine, err := pageload.LoadEngine("csdftutor", chooseEngine(opts))
		if err != nil {
			return err
		}
		scripts, err := pageload.LoadScripts(chooseScripts(opts))
		if err != nil {
			return err
		}
		return tutorial.WriteTutorial(inout.Stdout, s, opts.Language, pages, "csdftutor "+version.Version, engine, scripts)
	}
}

// pageOf is the page of the animator of the diagram of files: its formal
// file explored, drawn by render, of its prose when it is a twin, whose
// source and clauses, in the language of the tutorial, it shows too, its
// diagrams lifted through the glues opts names, started by inout.
func pageOf(files tutorial.DiagramFiles, opts *Options, render pageopts.RenderSVG, inout *cli.ProcInout) (web.Page, error) {
	var page web.Page
	var d *core.Diagram
	err := toolglue.WithSpelling(opts.Glue, inout, func(lift coreio.Lift, spell core.Spell) error {
		var err error
		page, d, err = web.ReadPage(files.Formal, lift, spell)
		return err
	})
	if err != nil {
		return web.Page{}, err
	}
	drawn, source := files.Formal, page.Diagram
	if files.Prose != "" {
		prose, err := pageprose.Of(map[string]string{opts.Language: files.Prose}, func(string) gluelaunch.GivenGlues { return opts.Glue }, d, inout)
		if err != nil {
			return web.Page{}, err
		}
		page.Prose = prose
		raw, err := os.ReadFile(files.Prose)
		if err != nil {
			return web.Page{}, err
		}
		// The prose is the formal file line for line: its source shows
		// where the formal diagram is as the formal source does.
		if page.Source, err = web.SourceOf(filepath.Base(files.Prose), bytes.NewReader(raw), page.Includes, d); err != nil {
			return web.Page{}, err
		}
		drawn, source = files.Prose, raw
	}
	if files.Checks != "" {
		// The checker reads the diagram through the Python glue, in the
		// page as csdfirbmc does: a diagram it cannot read is refused here
		// rather than when the reader enters a value.
		if _, err := core.ResolveLanguage(d.Language, "python"); err != nil {
			return web.Page{}, checksError{file: files.Checks, err: err}
		}
		checker := bmc.Checker{Checks: files.Checks, EvaluatorModule: "csdfbmc.python_glue " + strconv.Quote(files.Checks)}
		if page.Python, err = web.PythonOf(checker, opts.Pyodide); err != nil {
			return web.Page{}, err
		}
	}
	svg, err := render(opts.PumlExec, filepath.Dir(drawn), bytes.NewReader(source))
	if err != nil {
		return web.Page{}, err
	}
	return page.Drawn(bytes.NewReader(svg), d)
}

// checksError says which checks module cannot check its diagram.
type checksError struct {
	file string
	err  error
}

func (e checksError) Error() string { return fmt.Sprintf("the checks %s: %v", e.file, e.err) }
func (e checksError) Unwrap() error { return e.err }
func (checksError) UserFacing()     {}
