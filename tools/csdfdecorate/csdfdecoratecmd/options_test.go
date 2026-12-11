package csdfdecoratecmd

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

func TestNewParseOptionsFuncTakesTheGlue(t *testing.T) {
	type testCase struct {
		Args []string
		Want gluelaunch.GivenGlues
	}

	testCases := map[string]testCase{
		"no glue": {
			Args: []string{"-"},
			Want: gluelaunch.GivenGlues{},
		},
		"-evaluator": {
			Args: []string{"-evaluator", "python=csdfglue-python", "-"},
			Want: gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "csdfglue-python"}},
		},
	}

	for desc, testCase := range testCases {
		t.Run(desc, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(diagram))

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))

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
