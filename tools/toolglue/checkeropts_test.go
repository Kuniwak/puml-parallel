package toolglue_test

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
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
		"none":                               {args: nil, want: bmc.Checker{}},
		"checks and a glue command":          {args: []string{"-checks", "c.py", "-evaluator", "python=glue"}, want: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "glue"}}},
		"checks and a glue module":           {args: []string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue"}, want: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue"}},
		"a seed, which is no option":         {args: []string{"-seed", "0"}, wantErr: "flag provided but not defined: -seed"},
		"an environment, which is no option": {args: []string{"-env", "f=true"}, wantErr: "flag provided but not defined: -env"},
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

func TestCheckerOf(t *testing.T) {
	type testCase struct {
		Checks string
		Glue   gluelaunch.GivenGlues
		Want   bmc.Checker
	}

	command := gluelaunch.GivenGlues{Evaluators: map[string]string{"python": "glue"}}
	testCases := map[string]testCase{
		"nothing": {Want: bmc.Checker{}},
		"checks without a glue, csdfirbmc taking the default glue": {Checks: "c.py", Want: bmc.Checker{Checks: "c.py"}},
		"a glue alone": {Glue: command, Want: bmc.Checker{}},
		"checks and a glue command": {
			Checks: "c.py", Glue: command,
			Want: bmc.Checker{Checks: "c.py", Evaluators: map[string]string{"python": "glue"}},
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			checks, glue := testCase.Checks, testCase.Glue

			// Execute
			got := toolglue.CheckerOf(checks, glue)

			// Assert
			if diff := cmp.Diff(testCase.Want, got); diff != "" {
				t.Errorf("CheckerOf() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// The glue and the checker csdfrepl and csdfrepld take: the glues
// -evaluator names, and -checks, the checker read through them.
func TestGlueCheckerOf(t *testing.T) {
	tests := map[string]struct {
		args        []string
		wantGlue    gluelaunch.GivenGlues
		wantChecker bmc.Checker
	}{
		"no glue": {},
		"-evaluator with -checks": {
			args:        []string{"-checks", "c.py", "-evaluator", "python=csdfglue-python"},
			wantGlue:    gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "csdfglue-python"}},
			wantChecker: bmc.Checker{Checks: "c.py", Evaluators: protocol.Lines{"python": "csdfglue-python"}},
		},
		"-evaluator without -checks": {
			args:     []string{"-evaluator", "python=csdfglue-python"},
			wantGlue: gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "csdfglue-python"}},
		},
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
			g, checker := toolglue.GlueCheckerOf(raw)

			// Assert
			if diff := cmp.Diff(tt.wantGlue, g); diff != "" {
				t.Errorf("glue mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantChecker, checker); diff != "" {
				t.Errorf("checker mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
