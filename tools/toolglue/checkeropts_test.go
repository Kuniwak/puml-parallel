package toolglue_test

import (
	"errors"
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/google/go-cmp/cmp"
)

func TestDeclareCheckerOptions(t *testing.T) {
	tests := map[string]struct {
		args    []string
		want    bmc.Checker
		wantErr string
	}{
		"none":                      {args: nil, want: bmc.Checker{}},
		"checks and a glue command": {args: []string{"-checks", "c.py", "-evaluator", "python=glue"}, want: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "glue"}}},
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
			toolglue.DeclareCheckerOptions(fs, &checker)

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
		"checks and a glue command": {checker: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "glue"}}},
		"checks and a glue module":  {checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue"}},
		"checks without a glue":     {checker: bmc.Checker{Checks: "c.py"}, wantErr: true},
		"a glue without checks":     {checker: bmc.Checker{EvaluatorModule: "m"}},
		"both forms of the glue":    {checker: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "a"}, EvaluatorModule: "b"}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := toolglue.ValidateCheckerOptions(tt.checker)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateCheckerOptions() = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

// A page's checker, in the browser, starts no command: it names the glue
// module it needs.
func TestValidateCheckerOptionsWithoutAGlueAsksForAGlueModule(t *testing.T) {
	// Execute
	err := toolglue.ValidateCheckerOptions(bmc.Checker{Checks: "c.py"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "pass -evaluator-module") {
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
			err := toolglue.ValidateCheckerOptions(checker)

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
		Glue   gluelaunch.RenderingGlue
		Want   bmc.Checker
	}

	module := gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.python_glue"}}
	testCases := map[string]testCase{
		"checks and a glue module run by an interpreter": {
			Checks: "c.py", Glue: gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.python_glue", Python: "python3.12"}},
			Want: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue", Python: "python3.12"},
		},
		"nothing": {Want: bmc.Checker{}},
		"checks without a glue, csdfirbmc taking the default glue": {Checks: "c.py", Want: bmc.Checker{Checks: "c.py"}},
		"a glue alone":      {Glue: module, Want: bmc.Checker{}},
		"the Go glue alone": {Glue: gluelaunch.RenderingGlue{Go: true}, Want: bmc.Checker{}},
		"checks and a glue command": {
			Checks: "c.py", Glue: gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{Evaluators: map[string]string{"python": "glue"}}},
			Want: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "glue"}},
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
			got, err := toolglue.CheckerOf(checks, env, glue)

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
		Glue   gluelaunch.RenderingGlue
		Want   error
	}

	testCases := map[string]testCase{
		"checks with the Go glue": {
			Checks: "c.py", Glue: gluelaunch.RenderingGlue{Go: true}, Want: toolglue.ErrChecksNeedGlueCommand,
		},
		"the environment without checks": {
			Env: []bmc.Binding{{Name: "f", Value: true}}, Glue: gluelaunch.RenderingGlue{Go: true}, Want: toolglue.ErrEnvNeedsChecks,
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			checks, env, glue := testCase.Checks, testCase.Env, testCase.Glue

			// Execute
			got, err := toolglue.CheckerOf(checks, env, glue)

			// Assert
			if !errors.Is(err, testCase.Want) {
				t.Errorf("want %v, got %v (%#v)", testCase.Want, err, got)
			}
		})
	}
}

// The glue and the checker csdfrepl and csdfrepld take: the glue options,
// -checks and -env, the checker read through the glue command.
func TestValidateGlueCheckerOptions(t *testing.T) {
	const twoGlues = "give -evaluator-go, or -evaluator and -evaluator-module, not both"
	tests := map[string]struct {
		args        []string
		wantGlue    gluelaunch.RenderingGlue
		wantChecker bmc.Checker
		wantErr     string
	}{
		"no glue": {},
		"-evaluator-go": {
			args:     []string{"-evaluator-go"},
			wantGlue: gluelaunch.RenderingGlue{Go: true},
		},
		"-evaluator-module with -python": {
			args:        []string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue", "-python", "python3"},
			wantGlue:    gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.python_glue", Python: "python3"}},
			wantChecker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue", Python: "python3"},
		},
		"a function of the environment": {
			args:        []string{"-checks", "c.py", "-evaluator-module", "g", "-env", "f=true"},
			wantGlue:    gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{EvaluatorModule: "g"}},
			wantChecker: bmc.Checker{Checks: "c.py", EvaluatorModule: "g", Env: []bmc.Binding{{Name: "f", Value: true}}},
		},
		"-evaluator-go and -evaluator": {args: []string{"-evaluator-go", "-evaluator", "python=glue"}, wantErr: twoGlues},
		"-python without -evaluator-module": {
			args:    []string{"-evaluator", "python=glue", "-python", "python3"},
			wantErr: "-python names the interpreter of -evaluator-module, which is not given",
		},
		"-checks with -evaluator-go":         {args: []string{"-checks", "c.py", "-evaluator-go"}, wantErr: toolglue.ErrChecksNeedGlueCommand.Error()},
		"a function without a checks module": {args: []string{"-env", "f=true"}, wantErr: toolglue.ErrEnvNeedsChecks.Error()},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("test", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			var raw toolglue.GlueCheckerRawOptions
			toolglue.DeclareGlueCheckerOptions(flags, &raw)
			if err := flags.Parse(tt.args); err != nil {
				t.Fatal(err)
			}

			// Execute
			glue, checker, err := toolglue.ValidateGlueCheckerOptions(&raw)

			// Assert
			if (err != nil) != (tt.wantErr != "") || err != nil && !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want an error saying %q, got %v", tt.wantErr, err)
			}
			if diff := cmp.Diff(tt.wantGlue, glue); diff != "" {
				t.Errorf("glue mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantChecker, checker); diff != "" {
				t.Errorf("checker mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
