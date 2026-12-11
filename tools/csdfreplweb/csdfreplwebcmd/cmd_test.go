package csdfreplwebcmd

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload/enginetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload/scripttest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageopts"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
	"github.com/google/go-cmp/cmp"
)

const vendingMachine = "../../../examples/csdfparallel/vending_machine.puml"

// fakeSVG is a drawing whose start edge is the one vending_machine.puml
// reads on its 15th line.
const fakeSVG = `<svg xmlns="http://www.w3.org/2000/svg"><g class="link" data-entity-1="ent0009" data-entity-2="ent0001" data-source-line="15" id="lnk10"><path/></g></svg>`

// fakeEngine gives an engine without building one (enginetest.Engine).
func fakeEngine(*Options) engineload.Source { return enginetest.Engine() }

func TestMainWritesThePageOfTheDiagram(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	var gotArgv []string
	var gotDir, gotSource string
	render := func(argv []string, dir string, source io.Reader) ([]byte, error) {
		raw, err := io.ReadAll(source)
		if err != nil {
			t.Fatal(err)
		}
		gotArgv, gotDir, gotSource = argv, dir, string(raw)
		return []byte(fakeSVG), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"plantuml", "-pipe", "-tsvg"}}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"plantuml", "-pipe", "-tsvg"}, gotArgv); diff != "" {
		t.Errorf("argv mismatch (-want +got):\n%s", diff)
	}
	if gotDir != filepath.Dir(vendingMachine) || !strings.HasPrefix(gotSource, "@startuml") {
		t.Errorf("render ran in %q on %q", gotDir, gotSource)
	}
	out := spy.Stdout.String()
	if !strings.Contains(out, fakeSVG) || !strings.Contains(out, `"start":"lnk10"`) || !strings.Contains(out, `"vmIdle":"ent0001"`) {
		t.Error("the page does not hold the drawing and its highlights")
	}
}

// fakePromotionSVG is a drawing of MEMBERS.puml whose block draws the local
// state memActive.
const fakePromotionSVG = `<svg xmlns="http://www.w3.org/2000/svg"><g class="entity" data-qualified-name="running.runningMembers.memActive" id="ent0004"><rect/></g></svg>`

func TestMainHighlightsTheLocalDiagramsOfAPromotion(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte(fakePromotionSVG), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: "../../../examples/csdfpromote/MEMBERS.puml", RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spy.Stdout.String(), `"families":{"members":{"states":{"memActive":"ent0004"}`) {
		t.Error("the page does not highlight the local diagram of members")
	}
}

func TestMainCarriesTheIndexTheTableAndTheSourceOfTheDiagram(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte(fakeSVG), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spy.Stdout.String(), `{"src":"vmIdle","dst":"vmCoinsInserted","event":"insert?coin","channel":"insert","line":19}`) {
		t.Error("the page does not index the edge insert?coin")
	}
	if !strings.Contains(spy.Stdout.String(), `"text":"→ vmCoinsInserted","goto":"vmCoinsInserted"`) {
		t.Error("the page does not hold the table of the diagram")
	}
	if !strings.Contains(spy.Stdout.String(), `"source":{"files":[{"path":"vending_machine.puml","text":"@startuml`) {
		t.Error("the page does not hold the source of the diagram")
	}
}

func TestMainRefusesADiagramItCannotRead(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte(fakeSVG), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: "no-such.puml", RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestMainRefusesAPageWhoseEngineOrScriptsItCannotLoadSayingWhatToDo(t *testing.T) {
	failingEngine := func(err error) ChooseEngine {
		return func(*Options) engineload.Source {
			return func() (web.Engine, error) { return web.Engine{}, err }
		}
	}
	failingScripts := func(err error) ChooseScripts {
		return func(*Options) scriptload.Source {
			return func() (fs.FS, error) { return nil, err }
		}
	}
	tests := map[string]struct {
		engine  ChooseEngine
		scripts ChooseScripts
		want    []string
	}{
		"no engine":     {engine: failingEngine(errors.New("no engine")), scripts: fakeScripts, want: []string{"no engine"}},
		"no go":         {engine: failingEngine(engineload.ErrNoGo), scripts: fakeScripts, want: []string{"-engine", "release binary of csdfreplweb"}},
		"no tsc":        {engine: fakeEngine, scripts: failingScripts(scriptload.ErrNoTsc), want: []string{"-tsc-cmd", "TypeScript", "release"}},
		"a failing tsc": {engine: fakeEngine, scripts: failingScripts(&scriptload.TscError{Cmd: []string{"tsc"}, Err: errors.New("exit status 2"), Output: "a.ts(1,7): error TS2322"}), want: []string{"-tsc-cmd", "TS2322"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Env = glueEnv
			render := func([]string, string, io.Reader) ([]byte, error) { return []byte(fakeSVG), nil }
			opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}}

			// Execute
			err := newMainFunc(render, tt.engine, tt.scripts)(opts, spy.New(t.Context()))

			// Assert
			if spy.Stdout.Len() != 0 {
				t.Errorf("%d bytes written, want none", spy.Stdout.Len())
			}
			msg := usererr.Message(err)
			for _, want := range tt.want {
				if !strings.Contains(msg, want) {
					t.Errorf("message = %q, want one naming %s", msg, want)
				}
			}
		})
	}
}

const printerFormal = "../../../examples/csdfirbmc/printer_formal.puml"
const printerDefs = "../../../examples/csdfirbmc/printer_formal_defs.py"

// liftingPython names the Python glue without a checks module: it lifts the
// markers of printerFormal, which records Python, and suggests nothing.
var liftingPython = bmc.Checker{EvaluatorModule: "csdfbmc.python_glue"}

// proseGlues lift the prose versions of printerFormal, which record Python,
// in each language these tests write them in.
var proseGlues = toolglue.ProseGlues{
	"en": {EvaluatorModule: "csdfbmc.python_glue"},
	"ja": {EvaluatorModule: "csdfbmc.python_glue"},
	"fr": {EvaluatorModule: "csdfbmc.python_glue"},
}

func TestMainCarriesTheCheckerAndTheFilesItNames(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	checker := bmc.Checker{Checks: printerDefs, EvaluatorModule: "csdfbmc.python_glue " + printerDefs}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Checker: checker, Pyodide: "https://example.com/py/"}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	out := spy.Stdout.String()
	for _, want := range []string{`"url":"https://example.com/py/"`, `"evaluator_module":"csdfbmc.python_glue ../../../examples/csdfirbmc/printer_formal_defs.py"`,
		`"/examples/csdfirbmc/printer_formal_defs.py":"\"\"\"The domains of examples/csdfirbmc/printer_formal.puml`} {
		if !strings.Contains(out, want) {
			t.Errorf("the page does not hold %s", want)
		}
	}
}

func TestMainCarriesNoPythonWithoutAChecker(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(spy.Stdout.String(), `"python":`) {
		t.Error("the page carries Python without a checker")
	}
}

func TestMainFailsOnAChecksModuleItCannotRead(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	checker := bmc.Checker{Checks: "no/such/checks.py", EvaluatorModule: "csdfbmc.python_glue"}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Checker: checker, Pyodide: web.DefaultPyodide}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "no/such/checks.py") {
		t.Errorf("err = %v, want one naming the checks module", err)
	}
}

func TestMainCarriesTheShapes(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	shapes := filepath.Join(t.TempDir(), "shapes.json")
	if err := os.WriteFile(shapes, []byte(`{"types": {"Nat": {"kind": "scalar", "numeric": true}}, "vars": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide, Shapes: shapes}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := `"shapes":{"types":{"Nat":{"kind":"scalar","numeric":true}},"vars":{}}`; !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("the page does not hold %s", want)
	}
}

func TestMainRefusesShapesThatAreNoJSON(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	shapes := filepath.Join(t.TempDir(), "shapes.json")
	if err := os.WriteFile(shapes, []byte(`{"types":`), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide, Shapes: shapes}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "shapes.json") {
		t.Errorf("err = %v, want one naming the shapes file", err)
	}
}

// writeProse writes printer_formal.puml with its clauses replaced as
// replacements say, as printer_prose.puml, and returns its path. The prose
// records Python, as printer_formal.puml does: its markers are lifted
// through proseGlues.
func writeProse(t *testing.T, replacements ...string) string {
	t.Helper()
	return writeProseAs(t, "printer_prose.puml", replacements...)
}

// writeProseAs is writeProse writing the file name.
func writeProseAs(t *testing.T, name string, replacements ...string) string {
	t.Helper()
	bs, err := os.ReadFile(printerFormal)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(strings.NewReplacer(replacements...).Replace(string(bs))), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMainCarriesTheClausesOfTheProse(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	prose := writeProse(t, "$用紙' == INITIAL", "用紙は初期枚数")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide, Prose: map[string]string{"ja": prose}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := `"prose":{"ja":{"init_post":{"text":"用紙は初期枚数"`; !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("the page does not hold %s", want)
	}
}

func TestMainRefusesAProseOfALanguageWithoutPhrases(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	prose := writeProse(t, "$用紙' == INITIAL", "用紙は初期枚数")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide, Prose: map[string]string{"fr": prose}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, `"fr"`) || spy.Stdout.Len() != 0 {
		t.Errorf("message = %q, want one naming the language, and nothing written", msg)
	}
}

func TestMainRefusesAProseOfAnotherDiagram(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	prose := writeProse(t, "printing --> idle : 排紙", "printing --> printing : 排紙")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide, Prose: map[string]string{"ja": prose}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, "printing --> idle") || !strings.Contains(msg, prose) || spy.Stdout.Len() != 0 {
		t.Errorf("message = %q, want one naming the prose and its edge, and nothing written", msg)
	}
}

func TestMainCarriesTheProseOfEachLanguageByTheLanguageGivenNotItsFileName(t *testing.T) {
	// Setup: each file is named after the other language
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	en := writeProseAs(t, "printer_ja.puml", "$用紙' == INITIAL", "the tray holds the initial sheets")
	ja := writeProseAs(t, "printer_en.puml", "$用紙' == INITIAL", "用紙は初期枚数")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Pyodide: web.DefaultPyodide, Prose: map[string]string{"en": en, "ja": ja}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"en":{"init_post":{"text":"the tray holds the initial sheets"`, `"ja":{"init_post":{"text":"用紙は初期枚数"`} {
		if !strings.Contains(spy.Stdout.String(), want) {
			t.Errorf("the page does not hold %s", want)
		}
	}
}

const printerRetryGo = "../../../examples/csdfirbmc/printer_retry_go"

func TestMainCarriesTheGoGlueCompiledToWebAssembly(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	// The build of the go command needs the environment of the test; the
	// diagram's markers are read through the csdfglue-go built for it, ahead
	// of any installed.
	spy.Env = cli.EnvMapOf(os.Environ())
	spy.Env["PATH"] = glueEnv["PATH"] + string(os.PathListSeparator) + spy.Env["PATH"]
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	glue := &GoGlueOptions{Defs: filepath.Join(printerRetryGo, "defs"), Module: filepath.Join(printerRetryGo, "checks.json"), Cache: t.TempDir()}
	checker := bmc.Checker{GoModule: glue.Module}
	opts := &Options{Common: &tools.CommonOptions{}, File: filepath.Join(printerRetryGo, "printer_retry_go.puml"), RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}},
		Checker: checker, GoGlue: glue, Pyodide: web.DefaultPyodide}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	out := spy.Stdout.String()
	if strings.Contains(out, `"python":`) {
		t.Error("the page carries Python with the Go glue")
	}
	for _, want := range []string{`"go":{"wasm":"H4sI`, `"checker":{"checks":"","go_module":"../../../examples/csdfirbmc/printer_retry_go/checks.json"}`, `globalThis.Go`} {
		if !strings.Contains(out, want) {
			t.Errorf("the page does not hold %s", want)
		}
	}
}

// fakeScripts gives stubs of the scripts of a page, which these tests do
// not run.
func fakeScripts(*Options) scriptload.Source { return scripttest.Scripts(web.ScriptNames()) }
