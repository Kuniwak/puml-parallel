package csdfreplwebcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb/engineload"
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

func NewMainFunc() cli.MainFunc[*Options] {
	return newMainFunc(RunPlantUML, func(opts *Options) engineload.Source { return EngineOf(opts.Engine) })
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
	return engineload.Choose(engine, engineload.Embedded(), builder.Source())
}

// LoadEngine is the engine source answers, saying what to do when it
// cannot be built for want of Go.
func LoadEngine(source engineload.Source) (replweb.Engine, error) {
	engine, err := source()
	if errors.Is(err, engineload.ErrNoGo) {
		return replweb.Engine{}, noGoError{err}
	}
	return engine, err
}

// noGoError says what to do when the engine cannot be built for want of Go.
type noGoError struct{ err error }

func (e noGoError) Error() string {
	return "the engine of the page is built with the go command, and there is none on the PATH: " +
		"install Go, use a release binary of csdfreplweb, which embeds the engine, " +
		"or give -engine path/to/engine.wasm.gz (attached to every release)"
}
func (e noGoError) Unwrap() error { return e.err }
func (noGoError) UserFacing()     {}

func newMainFunc(render RenderSVG, chooseEngine ChooseEngine) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		var page replweb.Page
		var d *core.Diagram
		glue := csdfbmc.GlueCommand{Evaluator: opts.Checker.Evaluator, EvaluatorModule: opts.Checker.EvaluatorModule}
		err := tools.WithLift(glue, inout, func(lift coreio.Lift) error {
			var err error
			page, d, err = replweb.ReadPage(opts.File, lift)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		svg, err := Choose(opts.Renderer, render)(opts.PumlExec, filepath.Dir(opts.File), page.Diagram)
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
		var python *replweb.Python
		if opts.GoGlue != nil {
			if page.Go, err = GoGlueOf(*opts.GoGlue, opts.Checker, d, opts.File, inout.Env); err != nil {
				return err
			}
		} else if python, err = PythonOf(opts.Checker, opts.Pyodide); err != nil {
			return err
		}
		shapes, err := shapesOf(opts)
		if err != nil {
			return err
		}
		prose, err := ProseOf(opts.Prose, d, inout)
		if err != nil {
			return err
		}
		page.Python, page.Shapes, page.Prose, page.Language = python, shapes, prose, opts.Language
		return replweb.WriteStaticPage(inout.Stdout, page, engine)
	}
}

// ProseOf is the clauses of the files prose names, other versions of d,
// by the language each is written in, as -prose gives them; nil when none
// is.
//
// A prose version recording a natural-language glue's language is lifted
// through that glue, csdfbmc.nl_glue LANG, run by python3.
func ProseOf(prose map[string]string, d *core.Diagram, inout *cli.ProcInout) (map[string]*replweb.Prose, error) {
	if len(prose) == 0 {
		return nil, nil
	}
	out := map[string]*replweb.Prose{}
	for _, lang := range slices.Sorted(maps.Keys(prose)) {
		file := prose[lang]
		var prose *core.Diagram
		err := tools.WithLift(csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.nl_glue " + lang}, inout, func(lift coreio.Lift) error {
			var err error
			_, _, prose, err = replweb.ReadDiagramLifted(file, lift)
			return err
		})
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		phrases, ok := animation.PhrasesOf(lang)
		if !ok {
			return nil, proseError{file: file, err: fmt.Errorf("no phrases of the language %q (want %s)", lang, strings.Join(animation.Languages(), " or "))}
		}
		clauses, err := replweb.ProseOf(d, prose, phrases)
		if err != nil {
			return nil, proseError{file: file, err: err}
		}
		out[lang] = clauses
	}
	return out, nil
}

// proseError says which file -prose names is not the same diagram.
type proseError struct {
	file string
	err  error
}

func (e proseError) Error() string { return fmt.Sprintf("-prose %s: %v", e.file, e.err) }
func (e proseError) Unwrap() error { return e.err }
func (proseError) UserFacing()     {}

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
		return nil, fmt.Errorf("csdfreplwebcmd: %q is not JSON; give what csdfbmc shapes prints", opts.Shapes)
	}
	return bs, nil
}

// PythonOf is what the page's Python, Pyodide from pyodide, reads to
// suggest values with checker, or nil when checker asks nothing: the
// checks module, and every word after the module of -evaluator-module that
// names a file, such as the definitions csdfbmc.python_glue reads.
func PythonOf(checker bmc.Checker, pyodide string) (*replweb.Python, error) {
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
	return &replweb.Python{URL: pyodide, Checker: checker, Files: files}, nil
}
