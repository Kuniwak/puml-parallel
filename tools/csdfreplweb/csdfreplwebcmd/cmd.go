package csdfreplwebcmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageload"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// RenderSVG runs argv in dir with source on its standard input and returns
// the SVG it writes.
type RenderSVG func(argv []string, dir string, source []byte) ([]byte, error)

// RunPlantUML is the RenderSVG that runs the command, with no shell.
func RunPlantUML(argv []string, dir string, source []byte) ([]byte, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(source)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd.RunPlantUML: %s failed: %w: %s", strings.Join(argv, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// ChooseEngine gives the Source of the engine the page of opts carries.
type ChooseEngine func(opts *Options) engineload.Source

// ChooseScripts gives the Source of the scripts the page of opts carries.
type ChooseScripts func(opts *Options) scriptload.Source

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		engineOf := func(opts *Options) engineload.Source { return pageload.Engine(opts.Engine, inout.Environ()) }
		return newMainFunc(RunPlantUML, engineOf, func(opts *Options) scriptload.Source {
			return pageload.Scripts(opts.TscCmd, pageload.PageSources())
		})(opts, inout)
	}
}

func newMainFunc(render RenderSVG, chooseEngine ChooseEngine, chooseScripts ChooseScripts) cli.MainFunc[*Options] {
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
			if page.Go, err = web.BuildGoGlue(*opts.GoGlue, opts.Checker, d, opts.File, inout.Env, inout.Environ()); err != nil {
				return fmt.Errorf("csdfreplwebcmd: %w", err)
			}
		} else if python, err = PythonOf(opts.Checker, opts.Pyodide); err != nil {
			return err
		}
		shapes, err := shapesOf(opts)
		if err != nil {
			return err
		}
		prose, err := ProseOf(opts.Prose, opts.ProseGlues, d, inout)
		if err != nil {
			return err
		}
		page.Python, page.Shapes, page.Prose, page.Language = python, shapes, prose, opts.Language
		return web.WriteStaticPage(inout.Stdout, page, "csdfreplweb "+version.Version, engine, scripts)
	}
}

// ProseOf is web.ProseOfFiles of the files prose names, each lifted
// through the glue glues names for its language, started by inout.
func ProseOf(prose map[string]string, glues tools.ProseGlues, d *core.Diagram, inout *cli.ProcInout) (map[string]*web.Prose, error) {
	return web.ProseOfFiles(prose, d, func(lang string, read func(core.Lift) error) error {
		return tools.WithLift(glues[lang], inout, read)
	})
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

// PythonOf is what the page's Python, Pyodide from pyodide, reads to
// suggest values with checker, or nil when checker asks nothing: the
// checks module, and every word after the module of -evaluator-module that
// names a file, such as the definitions csdfbmc.python_glue reads.
func PythonOf(checker bmc.Checker, pyodide string) (*web.Python, error) {
	if !checker.Asks() {
		return nil, nil
	}
	checks, err := os.ReadFile(checker.Checks)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: cannot read the checks module: %w", err)
	}
	files := map[string][]byte{checker.Checks: checks}
	words, err := SplitCommandLine(checker.EvaluatorModule)
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd: -evaluator-module: %w", err)
	}
	for _, word := range words[min(1, len(words)):] {
		if info, err := os.Stat(word); err != nil || !info.Mode().IsRegular() {
			continue
		}
		bs, err := os.ReadFile(word)
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd: cannot read %q of -evaluator-module: %w", word, err)
		}
		files[word] = bs
	}
	return &web.Python{URL: pyodide, Checker: checker, Files: files}, nil
}
