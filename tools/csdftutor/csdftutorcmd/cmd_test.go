package csdftutorcmd

import (
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload/enginetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload/scripttest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial/tutorialtest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageopts"
)

// oneStep is a scenario of one step, of the diagram vm.puml.
const oneStep = `{
  "title": {"ja": "はじめて"},
  "source_lang": "ja",
  "diagrams": {"vm": "vm.puml"},
  "chapters": [{"title": {"ja": "状態"}, "steps": [
    {"text": {"ja": "1.md"}, "diagram": "vm", "view": "source",
     "actions": [{"op": "enter", "values": []}, {"op": "choose", "event": "coin"}],
     "emphasis": {"states": ["idle"]}, "ui": {"hide": ["save"]}}
  ]}]
}`

const vmSource = "@startuml\nstate \"Idle\" as idle\nstate \"Paid\" as paid\n[*] --> idle\nidle --> paid : coin\n' CSDF-POST-MODE predicate\n@enduml\n"

// fakeEngine gives an engine without building one (enginetest.Engine).
func fakeEngine(*Options) engineload.Source { return enginetest.Engine() }

func TestMainWritesTheTutorialWithEachDiagramDrawnInItsDirectory(t *testing.T) {
	// Setup
	path := tutorialtest.WriteScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "", "vm.puml": vmSource})
	spy := gluetest.Spy(glueEnv)
	var gotDir, gotSource string
	render := func(_ []string, dir string, source io.Reader) ([]byte, error) {
		raw, err := io.ReadAll(source)
		if err != nil {
			t.Fatal(err)
		}
		gotDir, gotSource = dir, string(raw)
		return []byte(`<svg id="drawn"></svg>`), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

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

func TestMainSaysWhichDiagramItCannotRead(t *testing.T) {
	// Setup
	path := tutorialtest.WriteScenario(t, map[string]string{"scenario.json": oneStep, "1.md": "", "vm.puml": "@startuml\nnot a diagram\n' CSDF-POST-MODE predicate\n@enduml\n"})
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, cli.SpyProcInout().New(t.Context()))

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
	vmFormal = "@startuml\n' CSDF-LANGUAGE python 2\nstate \"Idle\" as idle\nstate \"Paid\" as paid\npaid : x ; Nat\n[*] --> idle\nidle --> paid : coin ; ; $x' == 1\n' CSDF-POST-MODE predicate\n@enduml\n"
	vmProse  = "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"Idle\" as idle\nstate \"Paid\" as paid\npaid : x ; Nat\n[*] --> idle\nidle --> paid : coin ; ; $x' は 1\n' CSDF-POST-MODE predicate\n@enduml\n"
)

func TestMainDrawsTheProseOfATwinAndExploresItsFormalVersionShowingTheProseClauses(t *testing.T) {
	// Setup
	path := tutorialtest.WriteScenario(t, map[string]string{"scenario.json": twinScenario, "1.md": "", "vm_formal.puml": vmFormal, "vm_ja.puml": vmProse})
	spy := gluetest.Spy(glueEnv)
	var gotSource string
	render := func(_ []string, _ string, source io.Reader) ([]byte, error) {
		raw, err := io.ReadAll(source)
		if err != nil {
			t.Fatal(err)
		}
		gotSource = string(raw)
		return []byte(`<svg id="drawn"></svg>`), nil
	}
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Language: "ja"}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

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
	path := tutorialtest.WriteScenario(t, map[string]string{"scenario.json": scenario, "1.md": "", "vm_formal.puml": vmFormal, "vm_ja.puml": vmProse, "checks.py": "TYPES = {}\n"})
	spy := gluetest.Spy(glueEnv)
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Language: "ja", Pyodide: "https://pyodide/"}

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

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

func TestMainRefusesADiagramWithChecksRecordingALanguageItsCheckerDoesNotRead(t *testing.T) {
	// Setup: the checker of the page reads the diagram through the Python
	// glue, which reads no markers of the Go glue.
	scenario := strings.Replace(twinScenario, `"prose": "vm_ja.puml"}`, `"prose": "vm_ja.puml", "checks": "checks.py"}`, 1)
	formal := strings.Replace(vmFormal, "' CSDF-LANGUAGE python 2\n", "' CSDF-LANGUAGE go 2\n", 1)
	path := tutorialtest.WriteScenario(t, map[string]string{"scenario.json": scenario, "1.md": "", "vm_formal.puml": formal, "vm_ja.puml": vmProse, "checks.py": "TYPES = {}\n"})
	render := func([]string, string, io.Reader) ([]byte, error) { return []byte("<svg></svg>"), nil }
	opts := &Options{Common: &tools.CommonOptions{}, Scenario: path, RenderOptions: pageopts.RenderOptions{PumlExec: []string{"x"}}, Language: "ja"}
	spy := gluetest.Spy(glueEnv)

	// Execute
	err := newMainFunc(render, fakeEngine, fakeScripts)(opts, spy.New(t.Context()))

	// Assert
	shown := tools.UserFacingError(err, false)
	if err == nil || !strings.Contains(shown, "checks.py") || !strings.Contains(shown, "the language go") {
		t.Errorf("shown %q, want a message naming the checks and the language go the diagram records", shown)
	}
}

// fakeScripts gives stubs of the scripts of a tutorial, which these tests
// do not run.
func fakeScripts(*Options) scriptload.Source { return scripttest.Scripts(tutorial.ScriptNames()) }
