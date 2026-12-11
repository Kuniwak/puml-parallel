package web

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

//go:embed assets/*.html.tmpl assets/style.css assets/wasm_exec.js assets/icons/*.svg assets/*.ts assets/tsconfig.json
var assets embed.FS

// appScripts are the scripts of an animator, in the order a page runs
// them: each puts what it defines in globalThis.CSDFREPL, which those
// after it read. The page of csdfreplweb runs page.js after them.
var appScripts = []string{
	"words.js", "transport.js", "session.js", "targets.js",
	"dom.js", "values.js", "clauses.js", "editors.js",
	"controls.js", "history.js", "drawing.js", "views.js",
	"app.js",
}

// The scripts of a page besides those of its animator: its messages, its
// engine's worker, and what starts the page of csdfreplweb.
const (
	messagesScript = "messages.js"
	workerScript   = "worker.js"
	pageScript     = "page.js"
)

// KitScriptNames are the names of the scripts KitOf reads of the scripts
// it is given.
func KitScriptNames() []string {
	return append([]string{messagesScript, workerScript}, appScripts...)
}

// ScriptNames are the names of the scripts WriteStaticPage reads of the
// scripts it is given: those of the kit, and page.js.
func ScriptNames() []string { return append(KitScriptNames(), pageScript) }

// ScriptSources are the sources of the scripts of a page, a TypeScript
// project whose tsconfig.json is at its root, which tsc compiles to the
// scripts KitOf and WriteStaticPage read (scriptload.Tsc).
func ScriptSources() fs.FS {
	sources, err := fs.Sub(assets, "assets")
	if err != nil {
		panic(fmt.Sprintf("web.ScriptSources: %v", err))
	}
	return sources
}

// Engine is the exploration engine a page carries: the gzipped WebAssembly
// of ./engine (WasmGz) and the wasm_exec.js of the Go toolchain that built
// it (Glue), BundledWasmExec for an engine of unknown origin.
type Engine struct {
	WasmGz []byte
	Glue   []byte
}

// Page is what the page shows: the diagram the session explores (Diagram,
// a .puml text or a .png, with the source of every file a promotion in it
// includes, by the path its !include writes), named Path, the drawing
// PlantUML renders of it, and which of its elements draw what.
type Page struct {
	Title string
	// Language is the language the page shows its words in, en or ja.
	Language string
	Path     string
	Diagram  []byte
	Includes map[string]string
	// Lifted is the clauses of the diagram lifted, each with its
	// conjuncts, as proto.RecordingLift records them, with which the
	// session reads the diagram, so that the page needs no glue to lift.
	Lifted json.RawMessage
	// Spelled is the conjuncts of the diagram the tools made, which no
	// lift gave, written back for display, as proto.RecordingSpell records
	// them (core.ShowingLifted), which the session shows, so that the page
	// needs no glue to spell.
	Spelled    json.RawMessage
	SVG        []byte
	Highlights Highlights
	// Python, when set, makes the page suggest values as csdfrepl -checks
	// does: it loads Python and runs csdfirbmc next in it.
	Python *Python
	// Go, when set in place of Python, makes the page suggest values with
	// the Go glue compiled to WebAssembly.
	Go *GoGlue
	// Shapes, when set, is what csdfirbmc shapes prints of the diagram: the
	// page shows by each input what the values of its type look like.
	Shapes json.RawMessage
	// Prose are the clauses of other versions of the diagram, written for
	// people, which the page shows in place of its own, by the language
	// they are written in.
	Prose map[string]*Prose
	// Index is IndexOf the diagram, by which the page finds an edge it is
	// told of by what it is.
	Index Index
	// Table is TableOf the diagram, which the page shows beside the
	// drawing; nil shows none.
	Table *Table
	// Source is SourceOf the diagram, which the page shows beside the
	// drawing.
	Source Source
}

// ReadDiagram is the diagram the page's session explores: Diagram, read
// from Path, its
// includes Includes, read with the clauses Lifted records, as the session
// reads it with no glue.
func (p Page) ReadDiagram() (*core.Diagram, []core.Warning, error) {
	lift, err := proto.ReplayedLift(p.Lifted)
	if err != nil {
		return nil, nil, fmt.Errorf("web.Page.ReadDiagram: %w", err)
	}
	return animation.ReadDiagram(p.Path, bytes.NewReader(p.Diagram), coreio.SourcesIncluder(p.Includes), lift)
}

// Python is what the page's Python reads to suggest values: Pyodide from
// URL (the directory holding pyodide.js), the checker it asks csdfirbmc next
// with, and the files the checker names (Files, by the paths the checker
// writes, relative ones read from the directory csdfreplweb ran in).
type Python struct {
	URL     string
	Checker bmc.Checker
	Files   map[string][]byte
}

// GoGlue is the Go glue a page suggests values with: compiled to
// WebAssembly (compile.Builder.WebAssembly), gzipped (WasmGz), the
// wasm_exec.js of the Go toolchain that built it (Glue), and the checker
// the engine asks it with (Checker, whose GoModule is set).
type GoGlue struct {
	WasmGz  []byte
	Glue    []byte
	Checker bmc.Checker
}

// goConfig is GoGlue as the page's script reads it.
type goConfig struct {
	Wasm    []byte      `json:"wasm"`
	Glue    string      `json:"glue"`
	Checker bmc.Checker `json:"checker"`
}

func (g *GoGlue) config() *goConfig {
	if g == nil {
		return nil
	}
	return &goConfig{Wasm: g.WasmGz, Glue: string(g.Glue), Checker: g.Checker}
}

// WorkDir is the directory of the page's Python that the checker's
// relative paths are read from, and LibDir the one holding csdfirbmc's
// package.
const (
	WorkDir = "/work"
	LibDir  = "/lib"
)

// pythonConfig is Python as the page's script reads it: Files by their
// absolute paths in the page's Python, csdfirbmc's package among them.
type pythonConfig struct {
	URL     string            `json:"url"`
	Checker bmc.Checker       `json:"checker"`
	Work    string            `json:"work"`
	Lib     string            `json:"lib"`
	Files   map[string]string `json:"files"`
}

func (p *Python) config() (*pythonConfig, error) {
	if p == nil {
		return nil, nil
	}
	files := map[string]string{}
	for name, text := range p.Files {
		files[hostPath(name)] = string(text)
	}
	names, err := csdfbmc.Files()
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		bs, err := csdfbmc.Sources.ReadFile(name)
		if err != nil {
			return nil, err
		}
		files[path.Join(LibDir, "csdfbmc", name)] = string(bs)
	}
	return &pythonConfig{URL: p.URL, Checker: p.Checker, Work: WorkDir, Lib: LibDir, Files: files}, nil
}

// hostPath is where the page's Python keeps the file the checker names
// name: an absolute path as it is, a relative one under WorkDir.
func hostPath(name string) string {
	name = filepath.ToSlash(name)
	if path.IsAbs(name) {
		return path.Clean(name)
	}
	return path.Join(WorkDir, name)
}

// config is what the page's script reads.
type config struct {
	Title       string            `json:"title"`
	Language    string            `json:"language"`
	Path        string            `json:"path"`
	Diagram     []byte            `json:"diagram"`
	Includes    map[string]string `json:"includes,omitempty"`
	Lifted      json.RawMessage   `json:"lifted,omitempty"`
	Spelled     json.RawMessage   `json:"spelled,omitempty"`
	Highlights  Highlights        `json:"highlights"`
	Highlighted bool              `json:"highlighted"`
	// Transport names how the script reaches the engine: "wasm", the
	// engine carried by the page.
	Transport string `json:"transport"`
	// Python is what the page's Python reads, when it suggests values.
	Python *pythonConfig `json:"python,omitempty"`
	// Go is the page's Go glue, when it suggests values with it.
	Go *goConfig `json:"go,omitempty"`
	// Shapes is the page's Shapes.
	Shapes json.RawMessage `json:"shapes,omitempty"`
	// Prose is the page's Prose.
	Prose map[string]*Prose `json:"prose,omitempty"`
	// Index is the page's Index.
	Index Index `json:"index"`
	// Table is the page's Table.
	Table *Table `json:"table,omitempty"`
	// Source is the page's Source.
	Source Source `json:"source"`
}

// pageData fills page.html.tmpl; every field is put in as it is, so each
// is HTML already or text a <script> or <style> holds.
type pageData struct {
	Kit
	Lang, Generator, Title, SVG, Config, App string
}

// Kit is what a page holding animators carries once, whatever animators
// it holds: the style sheet, the messages, the scripts of an animator
// (createRepl) in the order they run, the engine gzipped in base64, and
// the script of the worker that runs it (Worker): the wasm_exec.js that
// runs the engine, then worker.js.
type Kit struct {
	CSS, Messages, Scripts, Engine, Worker string
}

// BundledWasmExec is the wasm_exec.js csdfreplweb carries, of the Go
// version go.mod names.
func BundledWasmExec() ([]byte, error) { return assets.ReadFile("assets/wasm_exec.js") }

// KitOf is the kit of a page carrying engine, its scripts read from scripts.
func KitOf(engine Engine, scripts fs.FS) (Kit, error) {
	kit := Kit{Engine: base64.StdEncoding.EncodeToString(engine.WasmGz)}
	if engine.Glue == nil {
		return Kit{}, errors.New("web.KitOf: the engine has no wasm_exec.js to run it")
	}
	worker, err := fs.ReadFile(scripts, workerScript)
	if err != nil {
		return Kit{}, err
	}
	kit.Worker = string(engine.Glue) + "\n" + string(worker)
	css, err := assets.ReadFile("assets/style.css")
	if err != nil {
		return Kit{}, err
	}
	kit.CSS = string(css)
	messages, err := fs.ReadFile(scripts, messagesScript)
	if err != nil {
		return Kit{}, err
	}
	kit.Messages = string(messages)
	var app []string
	for _, name := range appScripts {
		bs, err := fs.ReadFile(scripts, name)
		if err != nil {
			return Kit{}, err
		}
		app = append(app, string(bs))
	}
	kit.Scripts = strings.Join(app, "\n")
	return kit, nil
}

// ConfigOf is the config an animator of page reads, as JSON: json.Marshal
// writes <, > and & as \u escapes, so no </script> holding it ends early.
func ConfigOf(page Page) ([]byte, error) {
	python, err := page.Python.config()
	if err != nil {
		return nil, err
	}
	return json.Marshal(config{
		Title:       page.Title,
		Language:    page.Language,
		Path:        page.Path,
		Diagram:     page.Diagram,
		Includes:    page.Includes,
		Lifted:      page.Lifted,
		Spelled:     page.Spelled,
		Highlights:  page.Highlights,
		Highlighted: len(page.Highlights.States) > 0 || len(page.Highlights.Families) > 0,
		Transport:   "wasm",
		Python:      python,
		Go:          page.Go.config(),
		Shapes:      page.Shapes,
		Prose:       page.Prose,
		Index:       page.Index,
		Table:       page.Table,
		Source:      page.Source,
	})
}

// templates are the templates of the pages: page.html.tmpl, the page of
// one animator, and "animator", the parts of an animator.
func templates() (*template.Template, error) {
	return template.New("page.html.tmpl").Funcs(template.FuncMap{"icon": icon}).
		ParseFS(assets, "assets/page.html.tmpl", "assets/animator.html.tmpl")
}

// icon is the SVG of assets/icons/name.svg.
func icon(name string) (string, error) {
	svg, err := assets.ReadFile("assets/icons/" + name + ".svg")
	if err != nil {
		return "", fmt.Errorf("web.icon: no icon %s: %w", name, err)
	}
	return strings.Replace(strings.TrimSpace(string(svg)), "<svg ", `<svg class="icon" aria-hidden="true" focusable="false" fill="currentColor" `, 1), nil
}

// WriteAnimator writes the parts of an animator of page, its drawing in
// them, for a page holding animators to start one on (createRepl).
func WriteAnimator(w io.Writer, page Page) error {
	tmpl, err := templates()
	if err != nil {
		return fmt.Errorf("web.WriteAnimator: %w", err)
	}
	if err := tmpl.ExecuteTemplate(w, "animator", pageData{SVG: string(page.SVG)}); err != nil {
		return fmt.Errorf("web.WriteAnimator: %w", err)
	}
	return nil
}

// WriteStaticPage writes the page as one HTML file that needs nothing but a
// browser: it carries the engine, compiled to WebAssembly, which holds the
// session in the browser, and its scripts, read from scripts. Its generator
// meta element names generator, the program that wrote it.
func WriteStaticPage(w io.Writer, page Page, generator string, engine Engine, scripts fs.FS) error {
	if err := writePage(w, page, generator, engine, scripts); err != nil {
		return fmt.Errorf("web.WriteStaticPage: %w", err)
	}
	return nil
}

func writePage(w io.Writer, page Page, generator string, engine Engine, scripts fs.FS) error {
	encoded, err := ConfigOf(page)
	if err != nil {
		return err
	}
	kit, err := KitOf(engine, scripts)
	if err != nil {
		return err
	}
	started, err := fs.ReadFile(scripts, pageScript)
	if err != nil {
		return err
	}
	data := pageData{
		Kit:       kit,
		Generator: html.EscapeString(generator),
		Lang:      html.EscapeString(page.Language),
		Title:     html.EscapeString(page.Title),
		SVG:       string(page.SVG),
		Config:    string(encoded),
		App:       kit.Scripts + "\n" + string(started),
	}
	tmpl, err := templates()
	if err != nil {
		return err
	}
	return tmpl.Execute(w, data)
}
