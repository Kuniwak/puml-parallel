package csdfreplwebcmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageload"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageopts"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageprose"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// ChooseEngine gives the Source of the engine the page of opts carries.
type ChooseEngine func(opts *Options) engineload.Source

// ChooseScripts gives the Source of the scripts the page of opts carries.
type ChooseScripts func(opts *Options) scriptload.Source

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		engineOf := func(opts *Options) engineload.Source {
			return pageload.Engine("csdfreplweb", opts.Engine, inout.Environ())
		}
		return newMainFunc(pageopts.RunPlantUML, engineOf, func(opts *Options) scriptload.Source {
			return pageload.Scripts("csdfreplweb", opts.TscCmd, pageload.PageSources())
		})(opts, inout)
	}
}

func newMainFunc(render pageopts.RenderSVG, chooseEngine ChooseEngine, chooseScripts ChooseScripts) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		var page web.Page
		var d *core.Diagram
		// -evaluator is refused here: a browser starts no command.
		glue := gluelaunch.GivenGlues{EvaluatorModule: opts.Checker.EvaluatorModule}
		err := toolglue.WithSpelling(glue, inout, func(lift coreio.Lift, spell core.Spell) error {
			var err error
			page, d, err = web.ReadPage(opts.File, lift, spell)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		svg, err := render(opts.PumlExec, filepath.Dir(opts.File), bytes.NewReader(page.Diagram))
		if err != nil {
			return err
		}
		page, err = page.Drawn(bytes.NewReader(svg), d)
		if err != nil {
			return fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		engine, err := pageload.LoadEngine("csdfreplweb", chooseEngine(opts))
		if err != nil {
			return err
		}
		scripts, err := pageload.LoadScripts(chooseScripts(opts))
		if err != nil {
			return err
		}
		var python *web.Python
		if opts.GoGlue != nil {
			// A signal stops the build, which says so; after it the
			// default ends the tool.
			ctx, stop := cli.Interruptible(inout.Context)
			page.Go, err = web.BuildGoGlue(ctx, *opts.GoGlue, opts.Checker, d, inout.Env, inout.Environ())
			stop()
			if err != nil {
				return fmt.Errorf("csdfreplwebcmd: %w", err)
			}
		} else if python, err = web.PythonOf(opts.Checker, opts.Pyodide); err != nil {
			return err
		}
		shapes, err := shapesOf(opts)
		if err != nil {
			return err
		}
		prose, err := pageprose.Of(opts.Prose, opts.ProseGlues.Given, d, inout)
		if err != nil {
			return err
		}
		page.Python, page.Shapes, page.Prose, page.Language = python, shapes, prose, opts.Language
		return web.WriteStaticPage(inout.Stdout, page, "csdfreplweb "+version.Version, engine, scripts)
	}
}

// shapesOf is the JSON of the file -shapes names, or nil when none is.
func shapesOf(opts *Options) (json.RawMessage, error) {
	if opts.Shapes == "" {
		return nil, nil
	}
	bs, err := os.ReadFile(opts.Shapes)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: cannot read the shapes: %w", err)
	}
	if !json.Valid(bs) {
		return nil, fmt.Errorf("csdfreplwebcmd: %q is not JSON; give what csdfirbmc shapes prints", opts.Shapes)
	}
	return bs, nil
}
