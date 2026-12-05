package csdfbmc_test

import (
	"encoding/json"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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
		"printer":          {json: "../examples/csdfirbmc/printer_formal.json", puml: "../examples/csdfirbmc/printer_formal.puml", glue: python},
		"printer_retry":    {json: "../examples/csdfirbmc/printer_retry_formal.json", puml: "../examples/csdfirbmc/printer_retry_formal.puml", glue: python},
		"attempts":         {json: "../examples/csdfirbmc/attempts/attempts.json", puml: "../examples/csdfirbmc/attempts/ATTEMPTS.puml", glue: python},
		"printer_retry_go": {json: "../examples/csdfirbmc/printer_retry_go/printer_retry_go.json", puml: "../examples/csdfirbmc/printer_retry_go/printer_retry_go.puml", glue: golang},
		"inputs":           {json: "../csdf/bmc/explore/testdata/inputs/inputs.json", puml: "../csdf/bmc/explore/testdata/inputs/INPUTS.puml", glue: python},
		"candidates":       {json: "../csdf/bmc/explore/testdata/candidates/candidates.json", puml: "../csdf/bmc/explore/testdata/candidates/CANDIDATES.puml", glue: python},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			recorded, err := os.ReadFile(tt.json)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			out := pipe(t, tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()), append(tt.glue, "-format", "json", tt.puml), "")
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
	promote := tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())
	python := []string{"-evaluator-module", "csdfbmc.python_glue"}
	printed := pipe(t, promote, append(python, "../csdf/bmc/explore/testdata/inputs/INPUTS.puml"), "")
	recorded, err := os.ReadFile("../csdf/bmc/explore/testdata/inputs/inputs.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	again := pipe(t, promote, append(python, "-format", "json"), printed)

	// Assert
	if !strings.Contains(printed, "' CSDF-POST-MODE predicate\n") {
		t.Errorf("csdfpromote printed no CSDF-POST-MODE line:\n%s", printed)
	}
	g := csdfbmc.RenderingGlue{Command: csdfbmc.GlueCommand{EvaluatorModule: python[1]}}
	want, got := liftedThrough(t, g, recorded), liftedThrough(t, g, []byte(again))
	// PlantUML keeps no families and no lines; the guards are what an
	// input function is in.
	guards := func(d *core.Diagram) []clause.And {
		var out []clause.And
		for _, e := range d.Edges {
			out = append(out, e.Guard)
		}
		return out
	}
	if d := cmp.Diff(guards(want), guards(got), cmp.Comparer(func(a, b clause.And) bool { return clause.AlphaEqual(a, b) })); d != "" {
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

// liftedThrough is the diagram of the JSON raw with each conjunction of
// its atoms read by the glue g as its conjuncts, as a tool reads it.
func liftedThrough(t *testing.T, g csdfbmc.RenderingGlue, raw []byte) *core.Diagram {
	t.Helper()
	composing, closeGlue, err := csdfbmc.Composing(g, os.Getenv, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = closeGlue() }()
	doc, err := core.ReadDiagramDoc(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.RewriteClauses(&doc, func(f clause.And, role core.Role) (clause.And, bool, error) {
		lifted, err := composing.Lift(f, role, doc.Language)
		return lifted, true, err
	}); err != nil {
		t.Fatal(err)
	}
	lifted, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.UnmarshalDiagram(lifted)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
