package csdfreplwebcmd

import (
	"flag"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFunc(t *testing.T) {
	tests := map[string]struct {
		args       []string
		wantFile   string
		wantExec   []string
		wantEngine string
		wantErr    bool
	}{
		"a diagram": {
			args:     []string{"d.puml"},
			wantFile: "d.puml",
			wantExec: []string{"plantuml", "-pipe", "-tsvg"},
		},
		"a PlantUML command quoting a path": {
			args:     []string{"-puml-exec", `java -jar "my dir/plantuml.jar" -pipe -tsvg`, "d.puml"},
			wantFile: "d.puml",
			wantExec: []string{"java", "-jar", "my dir/plantuml.jar", "-pipe", "-tsvg"},
		},
		"an engine": {
			args:       []string{"-engine", "e.wasm.gz", "d.puml"},
			wantFile:   "d.puml",
			wantExec:   []string{"plantuml", "-pipe", "-tsvg"},
			wantEngine: "e.wasm.gz",
		},
		"a PlantUML command whose quote is not closed": {
			args:    []string{"-puml-exec", `java "x`, "d.puml"},
			wantErr: true,
		},
		"no diagram": {
			args:    []string{},
			wantErr: true,
		},
		"two diagrams": {
			args:    []string{"a.puml", "b.puml"},
			wantErr: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()

			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, spy.New())

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Error("want an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if opts.File != tt.wantFile {
				t.Errorf("File = %q, want %q", opts.File, tt.wantFile)
			}
			if opts.Engine != tt.wantEngine {
				t.Errorf("Engine = %q, want %q", opts.Engine, tt.wantEngine)
			}
			if diff := cmp.Diff(tt.wantExec, opts.PumlExec); diff != "" {
				t.Errorf("PumlExec mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewParseOptionsFuncRefusesTheRendererAndTheJSRuntime(t *testing.T) {
	// -puml-exec "sh -c 'pumllayout | pumllayoutsvg'" draws as they did.
	for _, args := range [][]string{{"-renderer", "pumllayoutsvg", "d.puml"}, {"-js-cmd", "node", "d.puml"}} {
		if _, err := NewParseOptionsFunc()(args, cli.SpyProcInout().New()); err == nil {
			t.Errorf("%q: want an error, got nil", args)
		}
	}
}

func TestNewParseOptionsFuncTakesHelp(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()

	// Execute
	opts, err := NewParseOptionsFunc()([]string{"-h"}, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !opts.Common.Help {
		t.Error("Help = false, want true")
	}
}

func TestNewParseOptionsFuncTakesTheChecker(t *testing.T) {
	tests := map[string]struct {
		args        []string
		wantChecker bmc.Checker
		wantPyodide string
		wantErr     bool
	}{
		"no checker": {
			args:        []string{"d.puml"},
			wantPyodide: DefaultPyodide,
		},
		"a checker with a glue module and the environment": {
			args: []string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue c.py", "-env", "$_0 ok=true",
				"-pyodide", "https://example.com/pyodide/", "d.puml"},
			wantChecker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue c.py", Env: []bmc.Binding{{Name: "$_0 ok", Value: true}}},
			wantPyodide: "https://example.com/pyodide/",
		},
		"a glue command, which a browser cannot start": {
			args:    []string{"-checks", "c.py", "-evaluator", "python3 -m csdfbmc.python_glue", "d.puml"},
			wantErr: true,
		},
		"a checks module without a glue": {
			args:    []string{"-checks", "c.py", "d.puml"},
			wantErr: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()

			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, spy.New())

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Error("want an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.wantChecker, opts.Checker); diff != "" {
				t.Errorf("Checker mismatch (-want +got):\n%s", diff)
			}
			if opts.Pyodide != tt.wantPyodide {
				t.Errorf("Pyodide = %q, want %q", opts.Pyodide, tt.wantPyodide)
			}
		})
	}
}

func TestNewParseOptionsFuncTakesTheShapes(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()

	// Execute
	opts, err := NewParseOptionsFunc()([]string{"-shapes", "s.json", "d.puml"}, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if opts.Shapes != "s.json" {
		t.Errorf("Shapes = %q, want s.json", opts.Shapes)
	}
}

func TestNewParseOptionsFuncTakesTheProse(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()

	// Execute
	opts, err := NewParseOptionsFunc()([]string{"-prose", "en=p.puml", "-prose", "ja=p_en.puml", "d.puml"}, spy.New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]string{"en": "p.puml", "ja": "p_en.puml"}, opts.Prose); diff != "" {
		t.Errorf("Prose mismatch (-want +got):\n%s", diff)
	}
}

func TestNewParseOptionsFuncRefusesAProseOfNoKnownLanguage(t *testing.T) {
	tests := map[string][]string{
		"no language":      {"-prose", "p_ja.puml", "d.puml"},
		"unknown language": {"-prose", "fr=p.puml", "d.puml"},
		"no file":          {"-prose", "ja=", "d.puml"},
		"language twice":   {"-prose", "ja=p.puml", "-prose", "ja=q.puml", "d.puml"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()

			// Execute
			_, err := NewParseOptionsFunc()(args, spy.New())

			// Assert
			if err == nil {
				t.Errorf("NewParseOptionsFunc(%q) error = nil, want one", args)
			}
		})
	}
}

func TestNewParseOptionsFuncTakesTheLanguageOfThePage(t *testing.T) {
	tests := map[string]struct {
		args    []string
		want    string
		wantErr bool
	}{
		"none":     {args: []string{"d.puml"}, want: "en"},
		"Japanese": {args: []string{"-lang", "ja", "d.puml"}, want: "ja"},
		"unknown":  {args: []string{"-lang", "fr", "d.puml"}, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			opts, err := NewParseOptionsFunc()(tc.args, cli.SpyProcInout().New())

			// Assert
			if tc.wantErr {
				if err == nil {
					t.Fatalf("err = nil, want a refusal")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if opts.Language != tc.want {
				t.Errorf("Language = %q, want %q", opts.Language, tc.want)
			}
		})
	}
}

func TestNewParseOptionsFuncTakesTheGoGlue(t *testing.T) {
	tests := map[string]struct {
		args        []string
		wantChecker bmc.Checker
		wantGlue    *GoGlueOptions
		wantErr     bool
	}{
		"the definitions, the checks module and the environment": {
			args:        []string{"-go-defs", "defs", "-go-module", "module", "-env", "f=true", "d.puml"},
			wantChecker: bmc.Checker{GoModule: "module", Env: []bmc.Binding{{Name: "f", Value: true}}},
			wantGlue:    &GoGlueOptions{Defs: "defs", Module: "module", Cache: defaultGoCache(t)},
		},
		"the cache": {
			args:        []string{"-go-cache", "/c", "-go-defs", "defs", "-go-module", "module", "d.puml"},
			wantChecker: bmc.Checker{GoModule: "module"},
			wantGlue:    &GoGlueOptions{Defs: "defs", Module: "module", Cache: "/c"},
		},
		"the go command": {
			args:        []string{"-go", "/opt/go/bin/go", "-go-defs", "defs", "-go-module", "module", "d.puml"},
			wantChecker: bmc.Checker{GoModule: "module"},
			wantGlue:    &GoGlueOptions{Defs: "defs", Module: "module", Go: "/opt/go/bin/go", Cache: defaultGoCache(t)},
		},
		"the definitions alone":     {args: []string{"-go-defs", "defs", "d.puml"}, wantErr: true},
		"the checks module alone":   {args: []string{"-go-module", "module", "d.puml"}, wantErr: true},
		"the go command alone":      {args: []string{"-go", "go", "d.puml"}, wantErr: true},
		"the cache alone":           {args: []string{"-go-cache", "/c", "d.puml"}, wantErr: true},
		"a checks module of Python": {args: []string{"-go-defs", "defs", "-go-module", "module", "-checks", "c.py", "d.puml"}, wantErr: true},
		"a glue module of Python": {
			args: []string{"-go-defs", "defs", "-go-module", "module", "-evaluator-module", "csdfbmc.python_glue", "d.puml"}, wantErr: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()

			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, spy.New())

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Error("want an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.wantChecker, opts.Checker); diff != "" {
				t.Errorf("Checker mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantGlue, opts.GoGlue); diff != "" {
				t.Errorf("GoGlue mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// defaultGoCache is the cache of the Go glue when -go-cache is not given.
func defaultGoCache(t *testing.T) string {
	t.Helper()
	cache, err := csdfbmc.GoCache(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	return cache
}

func TestNewParseOptionsFuncTakesTheTsc(t *testing.T) {
	tests := map[string]struct {
		args []string
		want []string
	}{
		"tsc by default": {args: []string{"d.puml"}, want: []string{"tsc"}},
		"split in words": {args: []string{"-tsc-cmd", "npx tsc", "d.puml"}, want: []string{"npx", "tsc"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			opts, err := NewParseOptionsFunc()(tt.args, cli.SpyProcInout().New())
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, opts.TscCmd); diff != "" {
				t.Errorf("TscCmd mismatch (-want +got):\n%s", diff)
			}
		})
	}
	if _, err := NewParseOptionsFunc()([]string{"-tsc-cmd", "npx '", "d.puml"}, cli.SpyProcInout().New()); err == nil {
		t.Error("want an error for a command line of no words")
	}
}

// The options a page tool draws and runs its page by, which csdfreplweb and
// csdftutor share.
func TestDeclareRenderOptions(t *testing.T) {
	plantuml := []string{"plantuml", "-pipe", "-tsvg"}
	tests := map[string]struct {
		args    []string
		want    RenderOptions
		wantErr bool
	}{
		"none":                              {want: RenderOptions{PumlExec: plantuml, TscCmd: []string{"tsc"}}},
		"a PlantUML command quoting a path": {args: []string{"-puml-exec", `java -jar "my dir/plantuml.jar" -pipe -tsvg`}, want: RenderOptions{PumlExec: []string{"java", "-jar", "my dir/plantuml.jar", "-pipe", "-tsvg"}, TscCmd: []string{"tsc"}}},
		"an engine":                         {args: []string{"-engine", "e.wasm.gz"}, want: RenderOptions{PumlExec: plantuml, TscCmd: []string{"tsc"}, Engine: "e.wasm.gz"}},
		"a TypeScript compiler":             {args: []string{"-tsc-cmd", "npx tsc"}, want: RenderOptions{PumlExec: plantuml, TscCmd: []string{"npx", "tsc"}}},
		"a PlantUML command whose quote is not closed": {args: []string{"-puml-exec", `java "x`}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("test", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			render := DeclareRenderOptions(flags)
			if err := flags.Parse(tt.args); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := render()

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("want an error %v, got %v", tt.wantErr, err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
