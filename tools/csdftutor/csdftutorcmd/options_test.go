package csdftutorcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/cli"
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

func TestNewParseOptionsFuncTakesTheCheckerOfTheAnimators(t *testing.T) {
	// Execute
	opts, err := NewParseOptionsFunc()([]string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue c.py", "s.json"}, cli.SpyProcInout().New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if opts.Checker.Checks != "c.py" || opts.Checker.EvaluatorModule != "csdfbmc.python_glue c.py" || opts.Pyodide == "" {
		t.Errorf("opts = %+v", opts)
	}
}

func TestNewParseOptionsFuncRefusesChecksWithoutAGlue(t *testing.T) {
	// Execute
	_, err := NewParseOptionsFunc()([]string{"-checks", "c.py", "s.json"}, cli.SpyProcInout().New())

	// Assert
	if err == nil {
		t.Error("err = nil, want a refusal")
	}
}
