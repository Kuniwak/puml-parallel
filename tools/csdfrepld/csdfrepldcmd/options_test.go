package csdfrepldcmd

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncTakesTheEnvironment(t *testing.T) {
	tests := map[string]struct {
		args    []string
		want    bmc.Checker
		wantErr bool
	}{
		"nothing given": {
			args: []string{"-checks", "c.py", "-evaluator-module", "g"},
			want: bmc.Checker{Checks: "c.py", EvaluatorModule: "g"},
		},
		"a function": {
			args: []string{"-checks", "c.py", "-evaluator-module", "g", "-env", "f=true"},
			want: bmc.Checker{Checks: "c.py", EvaluatorModule: "g", Env: []bmc.Binding{{Name: "f", Value: true}}},
		},
		"a seed, which csdfrepld does not take": {
			args:    []string{"-checks", "c.py", "-evaluator-module", "g", "-seed", "3"},
			wantErr: true,
		},
		"a function without a checks module": {
			args:    []string{"-env", "f=true"},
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
			if diff := cmp.Diff(tt.want, opts.Checker); diff != "" {
				t.Errorf("Checker mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewParseOptionsFuncTakesTheGlue(t *testing.T) {
	type testCase struct {
		Args        []string
		WantGlue    csdfbmc.RenderingGlue
		WantChecker bmc.Checker
	}

	testCases := map[string]testCase{
		"no glue": {
			Args: []string{},
		},
		"-evaluator-go": {
			Args:     []string{"-evaluator-go"},
			WantGlue: csdfbmc.RenderingGlue{Go: true},
		},
		"-evaluator-module with -python": {
			Args:        []string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue", "-python", "python3"},
			WantGlue:    csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue", Python: "python3"}},
			WantChecker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue", Python: "python3"},
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New())

			// Assert
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}
			if diff := cmp.Diff(testCase.WantGlue, opts.Glue); diff != "" {
				t.Errorf("Glue mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(testCase.WantChecker, opts.Checker); diff != "" {
				t.Errorf("Checker mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewParseOptionsFuncRefusesTheGlueOptions(t *testing.T) {
	type testCase struct {
		Args []string
		Want error
		Said string
	}

	const twoGlues = "give one of -evaluator-go, -evaluator and -evaluator-module"
	testCases := map[string]testCase{
		"-evaluator and -evaluator-module": {
			Args: []string{"-evaluator", "glue", "-evaluator-module", "csdfbmc.python_glue"},
			Said: twoGlues,
		},
		"-evaluator-go and -evaluator": {
			Args: []string{"-evaluator-go", "-evaluator", "glue"},
			Said: twoGlues,
		},
		"-python without -evaluator-module": {
			Args: []string{"-evaluator", "glue", "-python", "python3"},
			Said: "-python names the interpreter of -evaluator-module, which is not given",
		},
		"-checks with -evaluator-go": {
			Args: []string{"-checks", "c.py", "-evaluator-go"},
			Want: tools.ErrChecksNeedGlueCommand,
		},
		"-checks without a glue": {
			Args: []string{"-checks", "c.py"},
			Want: tools.ErrChecksNeedGlue,
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New())

			// Assert
			if err == nil {
				t.Fatalf("want an error, got %#v", opts)
			}
			if testCase.Want != nil && !errors.Is(err, testCase.Want) {
				t.Errorf("want %v, got %v", testCase.Want, err)
			}
			if !strings.Contains(err.Error(), testCase.Said) {
				t.Errorf("want %q said, got %q", testCase.Said, err.Error())
			}
		})
	}
}
