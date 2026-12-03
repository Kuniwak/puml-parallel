package csdfbmc_test

import (
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfinclude/csdfincludecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfparse/csdfparsecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the JSON of the worked examples")

// The JSON of each worked example is what the tools print of its diagram
// today, so the examples csdfbmc walks are the diagrams beside them.
func TestTheExamplesJSONIsWhatTheToolsPrint(t *testing.T) {
	python := []string{"-evaluator-module", "csdfbmc.python_glue"}
	golang := []string{"-evaluator-go"}
	tests := map[string]struct {
		json, puml string
		glue       []string
	}{
		"printer":                  {json: "../examples/bmc/printer_formal.json", puml: "../examples/bmc/printer_formal.puml", glue: python},
		"printer_retry":            {json: "../examples/bmc/printer_retry_formal.json", puml: "../examples/bmc/printer_retry_formal.puml", glue: python},
		"attempts":                 {json: "../examples/bmc/attempts/attempts.json", puml: "../examples/bmc/attempts/ATTEMPTS.puml", glue: python},
		"printer_retry_go":         {json: "../examples/bmc/printer_retry_go/printer_retry_go.json", puml: "../examples/bmc/printer_retry_go/printer_retry_go.puml", glue: golang},
		"printer_markers":          {json: "../examples/bmc/markers/printer_formal.json", puml: "../examples/bmc/markers/printer_formal.puml", glue: python},
		"attempts_markers":         {json: "../examples/bmc/markers/attempts/attempts.json", puml: "../examples/bmc/markers/attempts/ATTEMPTS.puml", glue: python},
		"printer_retry_go_markers": {json: "../examples/bmc/markers/printer_retry_go.json", puml: "../examples/bmc/markers/printer_retry_go.puml", glue: golang},
		"inputs":                   {json: "../examples/bmc/inputs/inputs.json", puml: "../examples/bmc/inputs/INPUTS.puml", glue: python},
		"candidates":               {json: "../examples/bmc/candidates/candidates.json", puml: "../examples/bmc/candidates/CANDIDATES.puml", glue: python},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			recorded, err := os.ReadFile(tt.json)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			tree := pipe(t, tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc()), []string{tt.puml}, "")
			resolved := pipe(t, tools.NewCommandFunc(csdfincludecmd.NewParseOptionsFunc(), csdfincludecmd.NewMainFunc()), nil, tree)
			out := pipe(t, tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()), append(tt.glue, "-format", "json"), resolved)
			if *update {
				if err := os.WriteFile(tt.json, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			// Assert
			want, err := core.UnmarshalDiagram(recorded)
			if err != nil {
				t.Fatal(err)
			}
			got, err := core.UnmarshalDiagram([]byte(out))
			if err != nil {
				t.Fatal(err)
			}
			// The title names the command line, which names the path.
			want.Name, got.Name = "", ""
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("%s is not what the tools print; regenerate it (-want +got):\n%s", tt.json, d)
			}
		})
	}
}

// The PlantUML csdfpromote prints of a promoted input function records its
// post mode, and the tools read it back to the same expansion.
func TestAPromotedInputFunctionIsReadBackFromThePlantUMLCsdfpromotePrints(t *testing.T) {
	// Setup
	parse := tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc())
	promote := tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())
	tree := pipe(t, parse, []string{"../examples/bmc/inputs/INPUTS.puml"}, "")
	resolved := pipe(t, tools.NewCommandFunc(csdfincludecmd.NewParseOptionsFunc(), csdfincludecmd.NewMainFunc()), nil, tree)
	python := []string{"-evaluator-module", "csdfbmc.python_glue"}
	printed := pipe(t, promote, python, resolved)
	recorded, err := os.ReadFile("../examples/bmc/inputs/inputs.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	again := pipe(t, promote, append(python, "-format", "json"), pipe(t, parse, nil, printed))

	// Assert
	if !strings.Contains(printed, "' CSDF-POST-MODE predicate\n") {
		t.Errorf("csdfpromote printed no CSDF-POST-MODE line:\n%s", printed)
	}
	want, err := core.UnmarshalDiagram(recorded)
	if err != nil {
		t.Fatal(err)
	}
	got, err := core.UnmarshalDiagram([]byte(again))
	if err != nil {
		t.Fatal(err)
	}
	// PlantUML keeps no families and no lines; the guards are what an
	// input function is in.
	guards := func(d *core.Diagram) []clause.And {
		var out []clause.And
		for _, e := range d.Edges {
			out = append(out, e.Guard)
		}
		return out
	}
	if d := cmp.Diff(guards(want), guards(got)); d != "" {
		t.Errorf("read back, the guards differ (-want +got):\n%s", d)
	}
}

// pipe is what run prints with args and stdin, as a stage of a shell
// pipeline; a nonzero exit fails the test.
func pipe(t *testing.T, run func([]string, *cli.ProcInout) int, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	if exit := run(args, spy.New()); exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}
