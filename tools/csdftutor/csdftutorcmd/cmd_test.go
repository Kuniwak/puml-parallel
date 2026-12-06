package csdftutorcmd

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb/engineload"
)

const vmSource = "@startuml\nstate \"Idle\" as idle\nstate \"Paid\" as paid\n[*] --> idle\nidle --> paid : coin\n@enduml\n"

func fakeEngine(*Options) engineload.Source {
	return func() (replweb.Engine, error) {
		return replweb.Engine{WasmGz: []byte("engine"), Glue: []byte("globalThis.Go = class {};")}, nil
	}
}

func TestMainWritesTheTutorialWithEachDiagramDrawnInItsDirectory(t *testing.T) {
	// Setup
	path := writeScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "", "vm.puml": vmSource})
	spy := cli.SpyProcInout()
	var gotDir, gotSource string
	render := func(_ []string, dir string, source []byte) ([]byte, error) {
		gotDir, gotSource = dir, string(source)
		return []byte(`<svg id="drawn"></svg>`), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine)(opts, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, "/scenario.json") || gotDir+"/scenario.json" != path || gotSource != vmSource {
		t.Errorf("rendered %q in %q", gotSource, gotDir)
	}
	out := spy.Stdout.String()
	if !strings.Contains(out, `<svg id="drawn"></svg>`) || !strings.Contains(out, `"index":{"states":["idle","paid"]`) {
		t.Error("the tutorial does not hold the animator of the diagram")
	}
}

func TestMainDrawsEachDiagramAsCsdfsvgDoesWithoutPlantUMLWhenTold(t *testing.T) {
	needNode(t)
	// Setup
	path := writeScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "", "vm.puml": vmSource})
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) {
		t.Error("PlantUML ran")
		return []byte("<svg></svg>"), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, PumlExec: []string{"x"}, Renderer: csdfreplwebcmd.RendererCSDF, JSCmd: []string{"node"}}

	// Execute
	err := newMainFunc(render, fakeEngine)(opts, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spy.Stdout.String(), `"states":{"idle":"`) {
		t.Error("the tutorial does not highlight the drawing of csdflayoutsvg")
	}
}

func TestMainSaysWhichDiagramItCannotRead(t *testing.T) {
	// Setup
	path := writeScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "", "vm.puml": "@startuml\nnot a diagram\n@enduml\n"})
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, PumlExec: []string{"x"}}

	// Execute
	err := newMainFunc(render, fakeEngine)(opts, cli.SpyProcInout().New())

	// Assert
	if err == nil || !strings.Contains(err.Error(), "diagram vm") {
		t.Errorf("err = %v, want one naming the diagram vm", err)
	}
}

const twinScenario = `{
  "title": {"ja": "はじめて"},
  "source_lang": "ja",
  "diagrams": {"vm": {"formal": "vm_formal.puml", "prose": "vm_ja.puml"}},
  "chapters": [{"title": {"ja": "状態"}, "steps": [{"text": {"ja": "1.md"}, "diagram": "vm"}]}]
}`

const (
	vmFormal = "@startuml\nstate \"Idle\" as idle\nstate \"Paid\" as paid\npaid : x ; Nat\n[*] --> idle\nidle --> paid : coin ; ; $x' == 1\n@enduml\n"
	vmProse  = "@startuml\nstate \"Idle\" as idle\nstate \"Paid\" as paid\npaid : x ; Nat\n[*] --> idle\nidle --> paid : coin ; ; $x' は 1\n@enduml\n"
)

func TestMainDrawsTheProseOfATwinAndExploresItsFormalVersionShowingTheProseClauses(t *testing.T) {
	// Setup
	path := writeScenario(t, map[string]string{"scenario.json": twinScenario, "1.md": "", "vm_formal.puml": vmFormal, "vm_ja.puml": vmProse})
	spy := cli.SpyProcInout()
	var gotSource string
	render := func(_ []string, _ string, source []byte) ([]byte, error) {
		gotSource = string(source)
		return []byte(`<svg id="drawn"></svg>`), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, PumlExec: []string{"x"}, Language: "ja"}

	// Execute
	err := newMainFunc(render, fakeEngine)(opts, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if gotSource != vmProse {
		t.Errorf("rendered %q, want the prose", gotSource)
	}
	out := spy.Stdout.String()
	if !strings.Contains(out, `"path":"vm_formal.puml"`) {
		t.Error("the animator does not explore the formal version")
	}
	if !strings.Contains(out, `"prose":{"ja":`) || !strings.Contains(out, `$x' は 1`) {
		t.Error("the animator does not show the clauses of the prose")
	}
	if !strings.Contains(out, `"files":[{"path":"vm_ja.puml"`) || strings.Contains(out, `"path":"vm_formal.puml","text"`) {
		t.Error("the source the animator shows is not the prose")
	}
}

func TestMainGivesTheAnimatorOfADiagramWithChecksTheCheckerOfIt(t *testing.T) {
	// Setup
	scenario := strings.Replace(twinScenario, `"prose": "vm_ja.puml"}`, `"prose": "vm_ja.puml", "checks": "checks.py"}`, 1)
	path := writeScenario(t, map[string]string{"scenario.json": scenario, "1.md": "", "vm_formal.puml": vmFormal, "vm_ja.puml": vmProse, "checks.py": "TYPES = {}\n"})
	spy := cli.SpyProcInout()
	render := func([]string, string, []byte) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, PumlExec: []string{"x"}, Language: "ja", Pyodide: "https://pyodide/"}

	// Execute
	err := newMainFunc(render, fakeEngine)(opts, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	checks := filepath.Join(filepath.Dir(path), "checks.py")
	want := `"checker":{"checks":` + strconv.Quote(checks) + `,"evaluator_module":` + strconv.Quote("csdfbmc.python_glue "+strconv.Quote(checks)) + `}`
	if out := spy.Stdout.String(); !strings.Contains(out, want) || !strings.Contains(out, `"url":"https://pyodide/"`) {
		t.Errorf("the animator does not carry the checker %s", want)
	}
}

// needNode skips a test where node, the JavaScript runtime -js-cmd names
// by default, is not on the PATH.
func needNode(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not on the PATH")
	}
}
