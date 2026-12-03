package csdfpromotecmd

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// The jq program of the README drops a map from the JSON csdfpromote
// prints: its family, its variable and every conjunct reading it, leaving
// a diagram the tools read.
func TestTheJqProgramOfTheReadmeDropsAMap(t *testing.T) {
	for _, tool := range []string{"jq", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not on the PATH")
		}
	}
	// Setup
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(resolvedTreeOf(t, "../../../examples/promote/RECEIPTS.puml"))
	if exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-evaluator-module", "csdfbmc.nl_glue ja", "-format", "json"}, spy.New()); exit != 0 {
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
	d, err := core.UnmarshalDiagram(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Families) != 1 || d.Families[0].Map != "receipts" {
		t.Errorf("want the family of receipts alone, got %+v", d.Families)
	}
}
