package csdftutorcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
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
		"a scenario": {
			args:     []string{"s.json"},
			wantFile: "s.json",
			wantExec: []string{"plantuml", "-pipe", "-tsvg"},
		},
		"a PlantUML command and an engine": {
			args:       []string{"-puml-exec", `java -jar "a b.jar" -pipe -tsvg`, "-engine", "e.wasm.gz", "s.json"},
			wantFile:   "s.json",
			wantExec:   []string{"java", "-jar", "a b.jar", "-pipe", "-tsvg"},
			wantEngine: "e.wasm.gz",
		},
		"no scenario":   {args: []string{}, wantErr: true},
		"two scenarios": {args: []string{"a.json", "b.json"}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, cli.SpyProcInout().New())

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
			if opts.Scenario != tt.wantFile || opts.Engine != tt.wantEngine {
				t.Errorf("opts = %+v", opts)
			}
			if diff := cmp.Diff(tt.wantExec, opts.PumlExec); diff != "" {
				t.Errorf("exec mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewParseOptionsFuncTakesTheRenderer(t *testing.T) {
	opts, err := NewParseOptionsFunc()([]string{"-renderer", "csdflayoutsvg", "s.json"}, cli.SpyProcInout().New())
	if err != nil {
		t.Fatal(err)
	}
	if opts.Renderer != csdfreplwebcmd.RendererCSDF {
		t.Errorf("Renderer = %q", opts.Renderer)
	}
	if opts, _ := NewParseOptionsFunc()([]string{"s.json"}, cli.SpyProcInout().New()); opts.Renderer != csdfreplwebcmd.RendererPlantUML {
		t.Errorf("Renderer = %q, want plantuml by default", opts.Renderer)
	}
	if _, err := NewParseOptionsFunc()([]string{"-renderer", "graphviz", "s.json"}, cli.SpyProcInout().New()); err == nil {
		t.Error("want an error for an unknown renderer")
	}
}

func TestNewParseOptionsFuncTakesTheJSRuntime(t *testing.T) {
	opts, err := NewParseOptionsFunc()([]string{"-js-cmd", "deno run", "s.json"}, cli.SpyProcInout().New())
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"deno", "run"}, opts.JSCmd); diff != "" {
		t.Errorf("JSCmd mismatch (-want +got):\n%s", diff)
	}
	if opts, _ := NewParseOptionsFunc()([]string{"s.json"}, cli.SpyProcInout().New()); !cmp.Equal(opts.JSCmd, []string{"node"}) {
		t.Errorf("JSCmd = %q, want node by default", opts.JSCmd)
	}
}
