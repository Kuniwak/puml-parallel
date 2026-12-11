package csdfbmc_test

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the JSON of the worked examples")

// The JSON of each worked example is what the tools print of its diagram
// today, so the examples csdfbmc walks are the diagrams beside them.
func TestTheExamplesJSONIsWhatTheToolsPrint(t *testing.T) {
	python := []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")}
	golang := []string{"-evaluator", gluetest.GoGlueEvaluator(glueEnv)}
	tests := map[string]struct {
		json, puml string
		glue       []string
		goGlue     bool
	}{
		"printer":          {json: "../examples/csdfirbmc/printer_formal.json", puml: "../examples/csdfirbmc/printer_formal.puml", glue: python},
		"printer_retry":    {json: "../examples/csdfirbmc/printer_retry_formal.json", puml: "../examples/csdfirbmc/printer_retry_formal.puml", glue: python},
		"attempts":         {json: "../examples/csdfirbmc/attempts/attempts.json", puml: "../examples/csdfirbmc/attempts/ATTEMPTS.puml", glue: python},
		"printer_retry_go": {json: "../examples/csdfirbmc/printer_retry_go/printer_retry_go.json", puml: "../examples/csdfirbmc/printer_retry_go/printer_retry_go.puml", glue: golang, goGlue: true},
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
			out := pipe(t, gluetest.EnvIfGoGlue(tt.goGlue, glueEnv), tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()), append(tt.glue, "-format", "json", tt.puml), "")
			if *update {
				if err := os.WriteFile(tt.json, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			// Assert
			want, err := core.ReadDiagram(bytes.NewReader(recorded))
			if err != nil {
				t.Fatal(err)
			}
			got, err := core.ReadDiagram(strings.NewReader(out))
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
	python := []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")}
	printed := pipe(t, nil, promote, append(python, "../csdf/bmc/explore/testdata/inputs/INPUTS.puml"), "")
	recorded, err := os.ReadFile("../csdf/bmc/explore/testdata/inputs/inputs.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	again := pipe(t, nil, promote, append(python, "-format", "json"), printed)

	// Assert
	if !strings.Contains(printed, "' CSDF-POST-MODE predicate\n") {
		t.Errorf("csdfpromote printed no CSDF-POST-MODE line:\n%s", printed)
	}
	var g gluelaunch.GivenGlues
	if err := g.Evaluators.Give(python[1]); err != nil {
		t.Fatal(err)
	}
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

// pipe is what run prints with args and stdin in env, as a stage of a
// shell pipeline; a nonzero exit fails the test.
func pipe(t *testing.T, env map[string]string, run func([]string, *cli.ProcInout) int, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	if exit := run(args, spy.New(t.Context())); exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}

// liftedThrough is the diagram of the JSON raw with its markers read by
// the glue g, as rendering.Lifted reads them.
func liftedThrough(t *testing.T, g gluelaunch.GivenGlues, raw []byte) *core.Diagram {
	t.Helper()
	c, closeGlue, err := gluelaunch.ClientOf(g, "", os.Getenv, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = closeGlue() }()
	r, err := c.Rendering()
	if err != nil {
		t.Fatal(err)
	}
	lifted, err := rendering.Lifted(bytes.NewReader(raw), r)
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(lifted))
	if err != nil {
		t.Fatal(err)
	}
	return d
}
