package csdfdecoratecmd

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

func TestNewParseOptionsFuncTakesTheGlue(t *testing.T) {
	type testCase struct {
		Args []string
		Want csdfbmc.RenderingGlue
	}

	testCases := map[string]testCase{
		"no glue": {
			Args: []string{"-"},
			Want: csdfbmc.RenderingGlue{},
		},
		"-evaluator-go": {
			Args: []string{"-evaluator-go", "-"},
			Want: csdfbmc.RenderingGlue{Go: true},
		},
		"-evaluator-module with -python": {
			Args: []string{"-evaluator-module", "csdfbmc.python_glue", "-python", "python3", "-"},
			Want: csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.python_glue", Python: "python3"}},
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(diagram))

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New())

			// Assert
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}
			if !reflect.DeepEqual(opts.Glue, testCase.Want) {
				t.Errorf("want %#v, got %#v", testCase.Want, opts.Glue)
			}
		})
	}
}
