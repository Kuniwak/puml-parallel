package csdfpromotecmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// The jq program of the README drops a map from the JSON csdfpromote
// prints: its family, its variable and every conjunct reading it, leaving
// a diagram the tools read through the glue it was written by.
func TestTheJqProgramOfTheReadmeDropsAMap(t *testing.T) {
	for _, tool := range []string{"jq", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not on the PATH")
		}
	}
	// Setup
	spy := cli.SpyProcInout()
	if exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-evaluator-module", "csdfbmc.nl_glue ja", "-format", "json", "../../../examples/promote/RECEIPTS.puml"}, spy.New()); exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	jq := exec.Command("jq", "--argjson", "drop", `["cycles"]`, "-f", "../../../examples/promote/drop_maps.jq")
	jq.Stdin = strings.NewReader(spy.Stdout.String())

	// Execute
	out, err := jq.Output()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"cycles"`) {
		t.Errorf("want nothing of cycles left, got\n%s", out)
	}
	d := liftedThrough(t, csdfbmc.GlueCommand{EvaluatorModule: "csdfbmc.nl_glue ja"}, out)
	if len(d.Families) != 1 || d.Families[0].Map != "receipts" {
		t.Errorf("want the family of receipts alone, got %+v", d.Families)
	}
}

// liftedThrough is the diagram of the JSON raw with its markers read by
// the glue g, as a tool reads it.
func liftedThrough(t *testing.T, g csdfbmc.GlueCommand, raw []byte) *core.Diagram {
	t.Helper()
	composing, closeGlue, err := csdfbmc.Composing(csdfbmc.RenderingGlue{Command: g}, os.Getenv, os.Stderr)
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
