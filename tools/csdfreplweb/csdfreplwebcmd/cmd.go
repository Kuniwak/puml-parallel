package csdfreplwebcmd

import (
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
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageload"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageprose"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// ChooseEngine gives the Source of the engine the page of opts carries.
type ChooseEngine func(opts *Options) engineload.Source

// ChooseScripts gives the Source of the scripts the page of opts carries.
type ChooseScripts func(opts *Options) scriptload.Source

func NewMainFunc() cli.MainFunc[*Options] {
	return newMainFunc(tools.RunPlantUML, func(opts *Options) engineload.Source { return EngineOf(opts.Engine) }, func(opts *Options) scriptload.Source { return scriptload.Of(opts.TscCmd, web.ScriptSources()) })
}

// EngineOf is the Source of the engine a page carries: the file engine,
// gzipped or not, else the one the binary embeds, else the one the go
// command builds, kept under the user cache directory (csdfreplweb).
func EngineOf(engine string) engineload.Source {
	builder := engineload.Builder{Go: engineload.ExecGo{}, Module: engineload.ThisModule()}
	builder.WorkDir, _ = os.Getwd()
	if dir, err := os.UserCacheDir(); err == nil {
		builder.CacheDir = filepath.Join(dir, "csdfreplweb")
	}
	return engineload.Choose(engine, engineload.Release(builder.Source()))
}

func newMainFunc(render tools.RenderSVG, chooseEngine ChooseEngine, chooseScripts ChooseScripts) cli.MainFunc[*Options] {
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
		glue := csdfbmc.GlueCommand{Evaluator: opts.Checker.Evaluator, EvaluatorModule: opts.Checker.EvaluatorModule}
		err := tools.WithLift(glue, inout, func(lift coreio.Lift) error {
			var err error
			page, d, err = web.ReadPage(opts.File, lift)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		svg, err := render(opts.PumlExec, filepath.Dir(opts.File), page.Diagram)
		if err != nil {
			return err
		}
		page, err = page.Drawn(svg, d)
		if err != nil {
			return fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		engine, err := pageload.Engine("csdfreplweb", chooseEngine(opts))
		if err != nil {
			return err
		}
		scripts, err := pageload.Scripts(chooseScripts(opts))
		if err != nil {
			return err
		}
		var python *web.Python
		if opts.GoGlue != nil {
			if page.Go, err = GoGlueOf(*opts.GoGlue, opts.Checker, d, opts.File, inout.Env); err != nil {
				return err
			}
		} else if python, err = web.PythonOf(opts.Checker, opts.Pyodide); err != nil {
			return err
		}
		shapes, err := shapesOf(opts)
		if err != nil {
			return err
		}
		prose, err := pageprose.Of(opts.Prose, opts.ProseGlues, d, inout)
		if err != nil {
			return err
		}
		page.Python, page.Shapes, page.Prose, page.Language = python, shapes, prose, opts.Language
		return web.WriteStaticPage(inout.Stdout, page, engine, scripts)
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
