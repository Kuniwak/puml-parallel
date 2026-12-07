package csdftutorcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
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
		"a PlantUML command of no words": {args: []string{"-puml-exec", "  ", "s.json"}, wantErr: true},
		"no scenario":                    {args: []string{}, wantErr: true},
		"two scenarios":                  {args: []string{"a.json", "b.json"}, wantErr: true},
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

func TestNewParseOptionsFuncRefusesTheRendererAndTheJSRuntime(t *testing.T) {
	// -puml-exec "sh -c 'pumllayout | pumllayoutsvg'" draws as they did.
	for _, args := range [][]string{{"-renderer", "pumllayoutsvg", "s.json"}, {"-js-cmd", "node", "s.json"}} {
		if _, err := NewParseOptionsFunc()(args, cli.SpyProcInout().New()); err == nil {
			t.Errorf("%q: want an error, got nil", args)
		}
	}
}

func TestNewParseOptionsFuncTakesTheTsc(t *testing.T) {
	tests := map[string]struct {
		args []string
		want []string
	}{
		"tsc by default": {args: []string{"s.json"}, want: []string{"tsc"}},
		"split in words": {args: []string{"-tsc-cmd", "npx tsc", "s.json"}, want: []string{"npx", "tsc"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, cli.SpyProcInout().New())

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, opts.TscCmd); diff != "" {
				t.Errorf("TscCmd mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
