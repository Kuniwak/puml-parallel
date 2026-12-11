package csdfreplcmd

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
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
			Args: []string{"-checks", "c.py", "-evaluator", "python=csdfglue-python", "a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), File: "a.puml",
				Glue:    gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "csdfglue-python"}},
				Checker: bmc.Checker{Checks: "c.py", Evaluators: protocol.Lines{"python": "csdfglue-python"}}},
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
		"an environment, which csdfrepl does not take": {
			Args: []string{"-checks", "c.py", "-evaluator", "python=g", "-env", "f=true", "a.puml"},
		},
		"a seed, which csdfrepl does not take": {
			Args: []string{"-checks", "c.py", "-evaluator", "python=g", "-seed", "1", "a.puml"},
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
