package csdfreplwebcmd

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/webtest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
	"github.com/google/go-cmp/cmp"
)

const vendingMachine = "../../../examples/csdfparallel/vending_machine.puml"

// fakeSVG is a drawing whose start edge is the one vending_machine.puml
// reads on its 15th line.
const fakeSVG = `<svg xmlns="http://www.w3.org/2000/svg"><g class="link" data-entity-1="ent0009" data-entity-2="ent0001" data-source-line="14" id="lnk10"><path/></g></svg>`

// fakeEngine gives an engine without building one.
func fakeEngine(*Options) engineload.Source {
	return func() (web.Engine, error) {
		return web.Engine{WasmGz: []byte("engine"), Glue: []byte("globalThis.Go = class {};")}, nil
	}
}

func TestMainWritesThePageOfTheDiagram(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	var gotArgv []string
	var gotDir, gotSource string
	render := func(argv []string, dir string, source []byte) ([]byte, error) {
		gotArgv, gotDir, gotSource = argv, dir, string(source)
		return []byte(fakeSVG), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, PumlExec: []string{"plantuml", "-pipe", "-tsvg"}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakePromotionSVG), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: "../../../examples/csdfpromote/MEMBERS.puml", PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakeSVG), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spy.Stdout.String(), `{"src":"vmIdle","dst":"vmCoinsInserted","event":"insert?coin","channel":"insert","line":18}`) {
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
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakeSVG), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: "no-such.puml", PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

	// Assert
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestRunPlantUMLRendersSVG(t *testing.T) {
	if _, err := exec.LookPath("plantuml"); err != nil {
		t.Skip("plantuml is not on the PATH")
	}
	// Execute
	svg, err := RunPlantUML([]string{"plantuml", "-pipe", "-tsvg"}, ".", []byte("@startuml\nstate a\n[*] --> a\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "<svg") {
		t.Errorf("output = %.100q, want SVG", svg)
	}
}

func TestRunPlantUMLSaysWhatTheCommandWrote(t *testing.T) {
	// Execute
	_, err := RunPlantUML([]string{"sh", "-c", "echo broken >&2; exit 3"}, ".", nil)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("error = %v, want one holding the standard error", err)
	}
}

func TestMainRefusesWhenThereIsNoEngine(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakeSVG), nil }
	noEngine := func(*Options) engineload.Source {
		return func() (web.Engine, error) { return web.Engine{}, errors.New("no engine") }
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, noEngine, fakeScripts)(opts, spy.New())

	// Assert
	if err == nil || spy.Stdout.Len() != 0 {
		t.Errorf("error = %v and %d bytes written, want an error and nothing written", err, spy.Stdout.Len())
	}
}

func TestMainSaysWhatToDoWithoutGo(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakeSVG), nil }
	noGo := func(*Options) engineload.Source {
		return func() (web.Engine, error) { return web.Engine{}, engineload.ErrNoGo }
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, noGo, fakeScripts)(opts, spy.New())

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, "-engine") || !strings.Contains(msg, "release") {
		t.Errorf("message = %q, want one naming -engine and the release binary", msg)
	}
}

func TestMainSaysWhatToDoWithoutTsc(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakeSVG), nil }
	noTsc := func(*Options) scriptload.Source {
		return func() (fs.FS, error) { return nil, scriptload.ErrNoTsc }
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine, noTsc)(opts, spy.New())

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, "-tsc-cmd") || !strings.Contains(msg, "TypeScript") || !strings.Contains(msg, "release") {
		t.Errorf("message = %q, want one naming -tsc-cmd, TypeScript and the release binary", msg)
	}
}

func TestMainNamesTheTscItWasGivenWhenItFails(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte(fakeSVG), nil }
	failing := func(*Options) scriptload.Source {
		return func() (fs.FS, error) { return nil, errors.New("a.ts(1,7): error TS2322") }
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: vendingMachine, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine, failing)(opts, spy.New())

	// Assert
	if err == nil || !strings.Contains(err.Error(), "-tsc-cmd") || !strings.Contains(err.Error(), "TS2322") {
		t.Errorf("err = %v, want one naming -tsc-cmd and what tsc said", err)
	}
}

const printerFormal = "../../../examples/csdfirbmc/printer_formal.puml"
const printerDefs = "../../../examples/csdfirbmc/printer_formal_defs.py"

// liftingPython names the Python glue without a checks module: it lifts the
// markers of printerFormal, which records Python, and suggests nothing.
var liftingPython = bmc.Checker{EvaluatorModule: "csdfbmc.python_glue"}

// proseGlues lift the prose versions of printerFormal, which record Python,
// in each language these tests write them in.
var proseGlues = tools.ProseGlues{
	"en": {EvaluatorModule: "csdfbmc.python_glue"},
	"ja": {EvaluatorModule: "csdfbmc.python_glue"},
	"fr": {EvaluatorModule: "csdfbmc.python_glue"},
}

func TestMainCarriesTheCheckerAndTheFilesItNames(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	checker := bmc.Checker{Checks: printerDefs, EvaluatorModule: "csdfbmc.python_glue " + printerDefs}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, PumlExec: []string{"x"}, Checker: checker, Pyodide: "https://example.com/py/"}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	checker := bmc.Checker{Checks: "no/such/checks.py", EvaluatorModule: "csdfbmc.python_glue"}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, PumlExec: []string{"x"}, Checker: checker, Pyodide: DefaultPyodide}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

	// Assert
	if err == nil || !strings.Contains(err.Error(), "no/such/checks.py") {
		t.Errorf("err = %v, want one naming the checks module", err)
	}
}

func TestMainCarriesTheShapes(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	shapes := filepath.Join(t.TempDir(), "shapes.json")
	if err := os.WriteFile(shapes, []byte(`{"types": {"Nat": {"kind": "scalar", "numeric": true}}, "vars": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide, Shapes: shapes}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	shapes := filepath.Join(t.TempDir(), "shapes.json")
	if err := os.WriteFile(shapes, []byte(`{"types":`), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide, Shapes: shapes}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	prose := writeProse(t, "$用紙' == INITIAL", "用紙は初期枚数")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide, Prose: map[string]string{"ja": prose}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	prose := writeProse(t, "$用紙' == INITIAL", "用紙は初期枚数")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide, Prose: map[string]string{"fr": prose}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, `"fr"`) || spy.Stdout.Len() != 0 {
		t.Errorf("message = %q, want one naming the language, and nothing written", msg)
	}
}

func TestMainRefusesAProseOfAnotherDiagram(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	prose := writeProse(t, "printing --> idle : 排紙", "printing --> printing : 排紙")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide, Prose: map[string]string{"ja": prose}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, "printing --> idle") || !strings.Contains(msg, prose) || spy.Stdout.Len() != 0 {
		t.Errorf("message = %q, want one naming the prose and its edge, and nothing written", msg)
	}
}

func TestMainCarriesTheProseOfEachLanguageByTheLanguageGivenNotItsFileName(t *testing.T) {
	// Setup: each file is named after the other language
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	en := writeProseAs(t, "printer_ja.puml", "$用紙' == INITIAL", "the tray holds the initial sheets")
	ja := writeProseAs(t, "printer_en.puml", "$用紙' == INITIAL", "用紙は初期枚数")
	opts := &Options{Common: &tools.CommonOptions{}, File: printerFormal, Checker: liftingPython, PumlExec: []string{"x"}, Pyodide: DefaultPyodide, Prose: map[string]string{"en": en, "ja": ja}, ProseGlues: proseGlues}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	spy := cli.SpyProcInout()
	// The build of the go command needs the environment of the test.
	spy.Env = map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		spy.Env[name] = value
	}
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	glue := &GoGlueOptions{Defs: filepath.Join(printerRetryGo, "defs"), Module: filepath.Join(printerRetryGo, "checks.json"), Cache: t.TempDir()}
	checker := bmc.Checker{GoModule: glue.Module}
	opts := &Options{Common: &tools.CommonOptions{}, File: filepath.Join(printerRetryGo, "printer_retry_go.puml"), PumlExec: []string{"x"},
		Checker: checker, GoGlue: glue, Pyodide: DefaultPyodide}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New())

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
func fakeScripts(*Options) scriptload.Source { return webtest.Scripts(web.ScriptNames) }
