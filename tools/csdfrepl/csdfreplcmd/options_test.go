package csdfreplcmd

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	type testCase struct {
		Args     []string
		Expected *Options
	}

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"single file (representative value)": {
			Args:     []string{"a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), File: "a.puml"},
		},
		"a checks module and the glue csdfirbmc reads the clauses through": {
			Args: []string{"-checks", "c.py", "-evaluator-module", "csdfbmc.python_glue", "a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), File: "a.puml",
				Glue:    csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue"}},
				Checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue"}},
		},
		"the environment csdfirbmc walks": {
			Args: []string{"-checks", "c.py", "-evaluator-module", "g", "-env", "f=false", "a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), File: "a.puml",
				Glue:    csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "g"}},
				Checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "g", Env: []bmc.Binding{{Name: "f", Value: false}}}},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Act
			opts, err := parseOptions(testCase.Args, spy.New())
			if err != nil {
				t.Log(spy.Stderr.String())
				t.Errorf("want nil, got %#v", err)
			}

			// Assert
			if !reflect.DeepEqual(testCase.Expected, opts) {
				t.Error(cmp.Diff(testCase.Expected, opts))
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	type testCase struct {
		Args []string
	}

	testCases := map[string]testCase{
		"missing argument (boundary value)": {
			Args: []string{},
		},
		"too many arguments (representative value)": {
			Args: []string{"a.puml", "b.puml"},
		},
		"a checks module without a glue": {
			Args: []string{"-checks", "c.py", "a.puml"},
		},
		"a function without a checks module": {
			Args: []string{"-env", "f=true", "a.puml"},
		},
		"a seed, which csdfrepl does not take": {
			Args: []string{"-checks", "c.py", "-evaluator-module", "g", "-seed", "1", "a.puml"},
		},
		"-diagram-json, which a promotion's expansion no longer needs": {
			Args: []string{"-diagram-json", "e.json", "a.puml"},
		},
		"a flag csdfrepl does not declare": {
			Args: []string{"-twins", "t.py", "a.puml"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Act
			opts, err := parseOptions(testCase.Args, spy.New())

			// Assert
			if err == nil {
				t.Log(opts)
				t.Error("want not nil, got nil")
			}
		})
	}
}

func TestNewParseOptionsFuncRefusesTheCheckerBeforeTheFiles(t *testing.T) {
	// Arrange
	parseOptions := NewParseOptionsFunc()
	spy := cli.SpyProcInout()

	// Act
	_, err := parseOptions([]string{"-checks", "c.py"}, spy.New())

	// Assert
	if err == nil || !strings.Contains(err.Error(), "-checks needs") {
		t.Errorf("want the checker's error, as csdfrepld reports it, got %v", err)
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
			Args: []string{"a.puml"},
		},
		"-evaluator-go": {
			Args:     []string{"-evaluator-go", "a.puml"},
			WantGlue: csdfbmc.RenderingGlue{Go: true},
		},
		"-evaluator-module with -python": {
			Args:        []string{"-evaluator-module", "csdfbmc.python_glue", "-python", "python3", "a.puml"},
			WantGlue:    csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue", Python: "python3"}},
			WantChecker: bmc.Checker{EvaluatorModule: "csdfbmc.python_glue", Python: "python3"},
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
		Said string
	}

	const twoGlues = "give one of -evaluator-go, -evaluator and -evaluator-module"
	testCases := map[string]testCase{
		"-evaluator and -evaluator-module": {
			Args: []string{"-evaluator", "glue", "-evaluator-module", "csdfbmc.python_glue", "a.puml"},
			Said: twoGlues,
		},
		"-evaluator-go and -evaluator": {
			Args: []string{"-evaluator-go", "-evaluator", "glue", "a.puml"},
			Said: twoGlues,
		},
		"-python without -evaluator-module": {
			Args: []string{"-evaluator", "glue", "-python", "python3", "a.puml"},
			Said: "-python names the interpreter of -evaluator-module, which is not given",
		},
		"-checks with -evaluator-go": {
			Args: []string{"-checks", "c.py", "-evaluator-go", "a.puml"},
			Said: "-checks with the Go glue needs its definitions",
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
			if !strings.Contains(err.Error(), testCase.Said) {
				t.Errorf("want %q said, got %q", testCase.Said, err.Error())
			}
		})
	}
}
