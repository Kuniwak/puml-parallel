package csdfreplcmd

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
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
				Glue:    gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.python_glue"}},
				Checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue"}},
		},
		"the environment csdfirbmc walks": {
			Args: []string{"-checks", "c.py", "-evaluator-module", "g", "-env", "f=false", "a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), File: "a.puml",
				Glue:    gluelaunch.RenderingGlue{Glues: gluelaunch.GivenGlues{EvaluatorModule: "g"}},
				Checker: bmc.Checker{Checks: "c.py", EvaluatorModule: "g", Env: []bmc.Binding{{Name: "f", Value: false}}}},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Act
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))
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
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))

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
	_, err := parseOptions([]string{"-env", "f=true"}, spy.New(t.Context()))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "-env needs -checks") {
		t.Errorf("want the checker's error, as csdfrepld reports it, got %v", err)
	}
}
