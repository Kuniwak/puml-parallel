package csdfreplwebcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
		engineOf := func(opts *Options) engineload.Source { return EngineOf(opts.Engine, inout.Environ()) }
		return newMainFunc(RunPlantUML, engineOf, func(opts *Options) scriptload.Source { return scriptload.Of(opts.TscCmd, web.ScriptSources()) })(opts, inout)
	}
}

// EngineOf is the Source of the engine a page carries: the file engine,
// gzipped or not, else the one the binary embeds, else the one the go
// command builds in environ, kept under the user cache directory
// (csdfreplweb).
func EngineOf(engine string, environ []string) engineload.Source {
	builder := engineload.Builder{Go: engineload.ExecGo{Environ: environ}, Module: engineload.ThisModule()}
	builder.WorkDir, _ = os.Getwd()
	if dir, err := os.UserCacheDir(); err == nil {
		builder.CacheDir = filepath.Join(dir, "csdfreplweb")
	}
	return engineload.Choose(engine, engineload.Release(builder.Source()))
}

// LoadEngine is the engine source answers, saying what to do when it
// cannot be built for want of Go.
func LoadEngine(source engineload.Source) (web.Engine, error) {
	engine, err := source()
	if errors.Is(err, engineload.ErrNoGo) {
		return web.Engine{}, noGoError{err}
	}
	return engine, err
}

// LoadScripts is the scripts source answers, saying what to do when they
// cannot be compiled for want of tsc, and naming the tsc -tsc-cmd names
// when it fails.
func LoadScripts(source scriptload.Source) (fs.FS, error) {
	scripts, err := source()
	if errors.Is(err, scriptload.ErrNoTsc) {
		return nil, noTscError{err}
	}
	if err != nil {
		return nil, fmt.Errorf("the tsc -tsc-cmd names: %w", err)
	}
	return scripts, nil
}

// noTscError says what to do when the scripts cannot be compiled for want
// of tsc.
type noTscError struct{ err error }

func (e noTscError) Error() string {
	return "the scripts of the page are compiled by tsc, and there is none to run: " +
		"install TypeScript (npm install -g typescript), name its tsc with -tsc-cmd, " +
		"or use a release binary, which embeds the scripts"
}
func (e noTscError) Unwrap() error { return e.err }
func (noTscError) UserFacing()     {}

// noGoError says what to do when the engine cannot be built for want of Go.
type noGoError struct{ err error }

func (e noGoError) Error() string {
	return "the engine of the page is built with the go command, and there is none on the PATH: " +
		"install Go, use a release binary of csdfreplweb, which embeds the engine, " +
		"or give -engine path/to/engine.wasm.gz (attached to every release)"
}
func (e noGoError) Unwrap() error { return e.err }
func (noGoError) UserFacing()     {}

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
		engine, err := LoadEngine(chooseEngine(opts))
		if err != nil {
			return err
		}
		scripts, err := LoadScripts(chooseScripts(opts))
		if err != nil {
			return err
		}
		var python *web.Python
		if opts.GoGlue != nil {
			if page.Go, err = GoGlueOf(*opts.GoGlue, opts.Checker, d, opts.File, inout); err != nil {
				return err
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
		return web.WriteStaticPage(inout.Stdout, page, engine, scripts)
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
