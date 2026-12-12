package csdftutorcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageopts"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFunc(t *testing.T) {
	plantuml := []string{"plantuml", "-pipe", "-tsvg"}
	tests := map[string]struct {
		args       []string
		wantFile   string
		wantRender pageopts.RenderOptions
		wantErr    bool
	}{
		"a file": {
			args:       []string{"s.json"},
			wantFile:   "s.json",
			wantRender: pageopts.RenderOptions{PumlExec: plantuml, TscCmd: []string{"tsc"}},
		},
		"a PlantUML command, a tsc and an engine": {
			args:       []string{"-puml-exec", `java -jar "a b.jar" -pipe -tsvg`, "-tsc-cmd", "npx tsc", "-engine", "e.wasm.gz", "s.json"},
			wantFile:   "s.json",
			wantRender: pageopts.RenderOptions{PumlExec: []string{"java", "-jar", "a b.jar", "-pipe", "-tsvg"}, TscCmd: []string{"npx", "tsc"}, Engine: "e.wasm.gz"},
		},
		"no file":   {args: []string{}, wantErr: true},
		"two files": {args: []string{"a", "b"}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, cli.SpyProcInout().New(t.Context()))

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
			if opts.Scenario != tt.wantFile {
				t.Errorf("Scenario = %q, want %q", opts.Scenario, tt.wantFile)
			}
			if diff := cmp.Diff(tt.wantRender, opts.RenderOptions); diff != "" {
				t.Errorf("RenderOptions mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// -puml-exec "sh -c 'pumllayout | pumllayoutsvg'" draws as -renderer and
// -js-cmd did, so they are refused.
func TestNewParseOptionsFuncRefusesTheRendererAndTheJSRuntime(t *testing.T) {
	tests := map[string][]string{
		"-renderer": {"-renderer", "pumllayoutsvg", "s.json"},
		"-js-cmd":   {"-js-cmd", "node", "s.json"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := NewParseOptionsFunc()(args, cli.SpyProcInout().New(t.Context()))

			// Assert
			if err == nil {
				t.Error("want an error, got nil")
			}
		})
	}
}

// csdftutor names the glue of a prose version as every glue, by -evaluator
// for the language it records, else csdfglue-LANG on the PATH: it takes no
// -prose-evaluator or -prose-evaluator-module (docs/GLUE_PROTOCOL.md, Naming a glue).
func TestNewParseOptionsFuncRefusesTheProseGlueOptions(t *testing.T) {
	tests := map[string][]string{
		"-prose-evaluator":        {"-prose-evaluator", "ja=csdfglue-ja", "s.json"},
		"-prose-evaluator-module": {"-prose-evaluator-module", "ja=csdfbmc.nl_glue ja", "s.json"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			opts, err := NewParseOptionsFunc()(args, cli.SpyProcInout().New(t.Context()))

			// Assert
			if err == nil {
				t.Errorf("want an error, got %+v", opts)
			}
		})
	}
}
