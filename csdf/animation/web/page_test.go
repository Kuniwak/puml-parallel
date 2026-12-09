package web

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"io"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload/scripttest"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/google/go-cmp/cmp"
)

// stubScripts are stubs of the scripts of a page, which these tests do
// not run.
func stubScripts(t *testing.T) fs.FS {
	t.Helper()
	scripts, err := scripttest.Scripts(ScriptNames())()
	if err != nil {
		t.Fatal(err)
	}
	return scripts
}

func writeTestPage(t *testing.T, page Page) string {
	t.Helper()
	var buf bytes.Buffer
	if err := WriteStaticPage(&buf, page, "csdfreplweb", testEngine, stubScripts(t)); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// testEngine stands for an engine: gzipped bytes starting with the
// WebAssembly magic.
var testEngine = Engine{WasmGz: func() []byte {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write([]byte("\x00asm\x01\x00\x00\x00"))
	w.Close()
	return buf.Bytes()
}(), Glue: []byte("globalThis.Go = class {};")}

func TestKitOfRefusesAnEngineWithoutItsWasmExec(t *testing.T) {
	// Execute
	_, err := KitOf(Engine{WasmGz: testEngine.WasmGz}, stubScripts(t))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "wasm_exec.js") {
		t.Errorf("err = %v, want one naming wasm_exec.js", err)
	}
}

func scriptOf(t *testing.T, html, id string) string {
	t.Helper()
	m := regexp.MustCompile(`<script type="[^"]+" id="` + id + `">([^<]*)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no script %s in the page", id)
	}
	return m[1]
}

func TestWriteStaticPageCarriesTheDiagramAndItsDrawing(t *testing.T) {
	// Setup
	page := Page{
		Title:      "vending <machine>",
		Path:       "vm.puml",
		Diagram:    []byte("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"),
		Includes:   map[string]string{"a.puml": "x"},
		SVG:        []byte(`<svg id="drawing"></svg>`),
		Highlights: Highlights{States: map[string]string{"s": "ent1"}, Links: map[int]string{3: "lnk2"}},
	}

	// Execute
	html := writeTestPage(t, page)

	// Assert
	if !strings.Contains(html, `<div data-part="diagram"><svg id="drawing"></svg></div>`) {
		t.Error("the page does not hold the drawing")
	}
	if !strings.Contains(html, "<title>vending &lt;machine&gt;</title>") {
		t.Error("the page does not hold the escaped title")
	}
	var config struct {
		Title       string            `json:"title"`
		Path        string            `json:"path"`
		Diagram     []byte            `json:"diagram"`
		Includes    map[string]string `json:"includes"`
		Highlights  Highlights        `json:"highlights"`
		Highlighted bool              `json:"highlighted"`
		Transport   string            `json:"transport"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if config.Title != page.Title || config.Path != "vm.puml" || string(config.Diagram) != string(page.Diagram) ||
		config.Transport != "wasm" || !config.Highlighted {
		t.Errorf("config = %+v", config)
	}
	if diff := cmp.Diff(page.Includes, config.Includes); diff != "" {
		t.Errorf("includes mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(page.Highlights, config.Highlights); diff != "" {
		t.Errorf("highlights mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteStaticPageCarriesTheEngine(t *testing.T) {
	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>")})

	// Assert
	gz, err := base64.StdEncoding.DecodeString(scriptOf(t, html, "csdfrepl-engine"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatal(err)
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(r, head); err != nil {
		t.Fatal(err)
	}
	if string(head) != "\x00asm" {
		t.Errorf("the engine starts with %q, want the WebAssembly magic", head)
	}
	worker := regexp.MustCompile(`(?s)<script type="text/plain" id="csdfrepl-worker">(.*?)</script>`).FindStringSubmatch(html)
	if worker == nil || !strings.Contains(worker[1], "globalThis.Go") || !strings.Contains(worker[1], "// worker.js") {
		t.Error("the page carries no worker holding wasm_exec.js and worker.js")
	}
}

func TestWriteStaticPageSaysWhenNothingIsHighlighted(t *testing.T) {
	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>")})

	// Assert
	if !strings.Contains(scriptOf(t, html, "csdfrepl-config"), `"highlighted":false`) {
		t.Error("the config does not say the drawing is not highlighted")
	}
}

func TestWriteStaticPageSaysALocalDiagramIsHighlighted(t *testing.T) {
	// Setup
	families := map[string]FamilyHighlights{"xs": {States: map[string]string{"on": "ent4"}}}

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Highlights: Highlights{Families: families}})

	// Assert
	if !strings.Contains(scriptOf(t, html, "csdfrepl-config"), `"highlighted":true`) {
		t.Error("the config does not say the drawing is highlighted")
	}
}

func TestWriteStaticPageKeepsTheConfigInsideItsScript(t *testing.T) {
	// Execute
	html := writeTestPage(t, Page{Title: "</script><b>", Path: "</script>", SVG: []byte("<svg></svg>")})

	// Assert
	if strings.Count(html, "</script>") != 5 {
		t.Errorf("the page closes %d scripts, want 5", strings.Count(html, "</script>"))
	}
}

// pythonOf is the python of the page's config.
func pythonOf(t *testing.T, html string) *pythonConfig {
	t.Helper()
	var config struct {
		Python *pythonConfig `json:"python"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	return config.Python
}

func TestWriteStaticPageCarriesNoPythonWithoutAChecker(t *testing.T) {
	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>")})

	// Assert
	if got := pythonOf(t, html); got != nil {
		t.Errorf("python = %+v, want none", got)
	}
}

func TestWriteStaticPageCarriesTheCheckerAndWhatItReads(t *testing.T) {
	// Setup
	checker := bmc.Checker{Checks: "examples/defs.py", EvaluatorModule: "csdfbmc.python_glue examples/defs.py",
		Env: []bmc.Binding{{Name: "$_0 ok", Value: true}}}
	python := &Python{URL: "https://example.com/pyodide/", Checker: checker,
		Files: map[string][]byte{"examples/defs.py": []byte("TYPES = {}\n"), "/abs/x.py": []byte("X = 1\n"), "../up.py": []byte("U = 1\n")}}

	// Execute
	got := pythonOf(t, writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Python: python}))

	// Assert
	if got == nil {
		t.Fatal("the page carries no python")
	}
	if got.URL != python.URL || got.Work != WorkDir || got.Lib != LibDir {
		t.Errorf("python = %+v", got)
	}
	if diff := cmp.Diff(checker, got.Checker); diff != "" {
		t.Errorf("checker mismatch (-want +got):\n%s", diff)
	}
	want := map[string]string{"/work/examples/defs.py": "TYPES = {}\n", "/abs/x.py": "X = 1\n", "/up.py": "U = 1\n"}
	for path, text := range want {
		if got.Files[path] != text {
			t.Errorf("files[%q] = %q, want %q", path, got.Files[path], text)
		}
	}
	// The package reads its tables of the constructs, which are no Python.
	for _, name := range []string{"next.py", "constructs/constructs.json", "constructs/languages.json"} {
		text, err := csdfbmc.Sources.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if got.Files["/lib/csdfbmc/"+name] != string(text) {
			t.Errorf("the page does not carry csdfbmc's %s", name)
		}
	}
}

func TestWriteStaticPageCarriesTheGoGlueAndItsChecker(t *testing.T) {
	// Setup
	checker := bmc.Checker{GoModule: "module", Env: []bmc.Binding{{Name: "f", Value: true}}}
	glue := &GoGlue{WasmGz: []byte("gzipped"), Glue: []byte("class Go {}"), Checker: checker}

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Go: glue})

	// Assert
	var config struct {
		Python *pythonConfig `json:"python"`
		Go     *struct {
			Wasm    string      `json:"wasm"`
			Glue    string      `json:"glue"`
			Checker bmc.Checker `json:"checker"`
		} `json:"go"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if config.Python != nil || config.Go == nil {
		t.Fatalf("python = %+v, go = %+v; want no python and the go", config.Python, config.Go)
	}
	want := base64.StdEncoding.EncodeToString(glue.WasmGz)
	if config.Go.Wasm != want || config.Go.Glue != "class Go {}" {
		t.Errorf("go = %+v, want the WebAssembly in base64 and its glue", config.Go)
	}
	if diff := cmp.Diff(checker, config.Go.Checker); diff != "" {
		t.Errorf("checker mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteStaticPageCarriesTheShapes(t *testing.T) {
	// Setup
	shapes := json.RawMessage(`{"types":{"Role":{"kind":"record","fields":{}}},"vars":{"r":"Role"}}`)

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Shapes: shapes})

	// Assert
	var config struct {
		Shapes json.RawMessage `json:"shapes"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if string(config.Shapes) != string(shapes) {
		t.Errorf("shapes = %s, want %s", config.Shapes, shapes)
	}
}

func TestWriteStaticPageCarriesTheProse(t *testing.T) {
	// Setup
	prose := &Prose{InitPost: spelledOf("empty", "empty"), Edges: map[string][]Clauses{"a": {{Guard: spelledOf("always", "always"), Post: spelledOf("one more", "one more")}}}, And: "and"}

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Prose: map[string]*Prose{"ja": prose}})

	// Assert
	var config struct {
		Prose map[string]*Prose `json:"prose"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]*Prose{"ja": prose}, config.Prose); diff != "" {
		t.Errorf("prose mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteStaticPageCarriesTheIndex(t *testing.T) {
	// Setup
	index := Index{States: []string{"a", "b"}, Edges: []IndexedEdge{{Src: "a", Dst: "b", Event: "go", Channel: "go", Line: 3}}}

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Index: index})

	// Assert
	var config struct {
		Index Index `json:"index"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(index, config.Index); diff != "" {
		t.Errorf("index mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteStaticPageCarriesTheTable(t *testing.T) {
	// Setup
	table := &Table{Columns: []string{"go"}, Rows: []TableRow{{State: "a", Name: "A", Cells: [][]TableOutcome{{{Text: "×", Refuse: true}}}}}}

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Table: table})

	// Assert
	var config struct {
		Table *Table `json:"table"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(table, config.Table); diff != "" {
		t.Errorf("table mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteStaticPageCarriesTheSource(t *testing.T) {
	// Setup
	source := Source{Files: []SourceFile{{Path: "a.puml", Text: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n", States: map[string][]int{"s": {2}}}}}

	// Execute
	html := writeTestPage(t, Page{Title: "t", SVG: []byte("<svg></svg>"), Source: source})

	// Assert
	var config struct {
		Source Source `json:"source"`
	}
	if err := json.Unmarshal([]byte(scriptOf(t, html, "csdfrepl-config")), &config); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(source, config.Source); diff != "" {
		t.Errorf("source mismatch (-want +got):\n%s", diff)
	}
}
