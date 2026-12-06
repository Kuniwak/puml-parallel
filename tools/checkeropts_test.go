package tools_test

import (
	"errors"
	"flag"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestDeclareCheckerOptions(t *testing.T) {
	tests := map[string]struct {
		args    []string
		want    bmc.Checker
		wantErr string
	}{
		"none":                      {args: nil, want: bmc.Checker{}},
		"checks and a glue command": {args: []string{"-checks", "c.py", "-evaluator", "glue"}, want: bmc.Checker{Checks: "c.py", Evaluator: "glue"}},
		"checks and a glue module":  {args: []string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue"}, want: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue"}},
		"functions in the order given": {
			args: []string{"-env", "$_0 が 正=true", "-env", "f=false"},
			want: bmc.Checker{Env: []bmc.Binding{{Name: "$_0 が 正", Value: true}, {Name: "f", Value: false}}},
		},
		"a function whose name holds =": {args: []string{"-env", "a=b=true"}, want: bmc.Checker{Env: []bmc.Binding{{Name: "a=b", Value: true}}}},
		"a seed, which is no option":    {args: []string{"-seed", "0"}, wantErr: "flag provided but not defined: -seed"},
		"a function without a value":    {args: []string{"-env", "f"}, wantErr: "-env expects NAME=true or NAME=false, not 'f'"},
		"a function without a name":     {args: []string{"-env", "=true"}, wantErr: "-env expects NAME=true or NAME=false, not '=true'"},
		"a function of no truth value":  {args: []string{"-env", "f=maybe"}, wantErr: "-env expects NAME=true or NAME=false, not 'f=maybe'"},
		"a capitalised truth value":     {args: []string{"-env", "f=True"}, wantErr: "-env expects NAME=true or NAME=false, not 'f=True'"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			fs := flag.NewFlagSet("test", flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			var checker bmc.Checker
			tools.DeclareCheckerOptions(fs, &checker)

			// Execute
			err := fs.Parse(tt.args)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse(%q) = %v, want an error saying %q", tt.args, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, checker); diff != "" {
				t.Errorf("checker mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateCheckerOptions(t *testing.T) {
	tests := map[string]struct {
		checker bmc.Checker
		wantErr bool
	}{
		"none":                      {checker: bmc.Checker{}},
		"checks and a glue command": {checker: bmc.Checker{Checks: "c.py", Evaluator: "glue"}},
		"checks and a glue module":  {checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue"}},
		"checks without a glue":     {checker: bmc.Checker{Checks: "c.py"}, wantErr: true},
		"a glue without checks":     {checker: bmc.Checker{EvaluatorModule: "m"}},
		"both forms of the glue":    {checker: bmc.Checker{Checks: "c.py", Evaluator: "a", EvaluatorModule: "b"}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tools.ValidateCheckerOptions(tt.checker)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateCheckerOptions() = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

// The message is csdfirbmc's own for a walk without a glue
// (csdfbmc/tests/test_labels.py), so the REPLs and the checker say the same.
func TestValidateCheckerOptionsWithoutAGlueSaysWhatCsdfbmcSays(t *testing.T) {
	// Execute
	err := tools.ValidateCheckerOptions(bmc.Checker{Checks: "c.py"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "csdfirbmc reads every clause through one; pass -evaluator or -evaluator-module") {
		t.Errorf("ValidateCheckerOptions() = %v", err)
	}
}

func TestValidateCheckerOptionsRefusesAnEnvironmentWithoutChecks(t *testing.T) {
	tests := map[string]bmc.Checker{
		"a function without checks": {Env: []bmc.Binding{{Name: "$_0 が 正", Value: true}}},
	}
	for name, checker := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tools.ValidateCheckerOptions(checker)

			// Assert
			if err == nil || !strings.Contains(err.Error(), "needs -checks") {
				t.Errorf("ValidateCheckerOptions() = %v, want -env to need -checks", err)
			}
		})
	}
}

func TestCheckerOf(t *testing.T) {
	type testCase struct {
		Checks string
		Env    []bmc.Binding
		Glue   csdfbmc.RenderingGlue
		Want   bmc.Checker
	}

	module := csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue"}}
	testCases := map[string]testCase{
		"checks and a glue module run by an interpreter": {
			Checks: "c.py", Glue: csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue", Python: "python3.12"}},
			Want: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue", Python: "python3.12"},
		},
		"nothing":           {Want: bmc.Checker{}},
		"a glue alone":      {Glue: module, Want: bmc.Checker{EvaluatorModule: "csdfbmc.python_glue"}},
		"the Go glue alone": {Glue: csdfbmc.RenderingGlue{Go: true}, Want: bmc.Checker{}},
		"checks and a glue command": {
			Checks: "c.py", Glue: csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{Evaluator: "glue"}},
			Want: bmc.Checker{Checks: "c.py", Evaluator: "glue"},
		},
		"checks, a glue module and the environment": {
			Checks: "c.py", Env: []bmc.Binding{{Name: "f", Value: true}}, Glue: module,
			Want: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue", Env: []bmc.Binding{{Name: "f", Value: true}}},
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			checks, env, glue := testCase.Checks, testCase.Env, testCase.Glue

			// Execute
			got, err := tools.CheckerOf(checks, env, glue)

			// Assert
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}
			if diff := cmp.Diff(testCase.Want, got); diff != "" {
				t.Errorf("CheckerOf() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCheckerOfRefuses(t *testing.T) {
	type testCase struct {
		Checks string
		Env    []bmc.Binding
		Glue   csdfbmc.RenderingGlue
		Want   error
	}

	testCases := map[string]testCase{
		"checks without a glue": {Checks: "c.py", Want: tools.ErrChecksNeedGlue},
		"checks with the Go glue": {
			Checks: "c.py", Glue: csdfbmc.RenderingGlue{Go: true}, Want: tools.ErrChecksNeedGlueCommand,
		},
		"the environment without checks": {
			Env: []bmc.Binding{{Name: "f", Value: true}}, Glue: csdfbmc.RenderingGlue{Go: true}, Want: tools.ErrEnvNeedsChecks,
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			checks, env, glue := testCase.Checks, testCase.Env, testCase.Glue

			// Execute
			got, err := tools.CheckerOf(checks, env, glue)

			// Assert
			if !errors.Is(err, testCase.Want) {
				t.Errorf("want %v, got %v (%#v)", testCase.Want, err, got)
			}
		})
	}
}
