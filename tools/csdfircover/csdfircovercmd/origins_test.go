package csdfircovercmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
)

// The jq program of the README joins each edge item of a promoted diagram
// with the origins of its edge in the diagram's JSON, by its index.
func TestTheJqProgramOfTheReadmeJoinsTheOriginsOfEachEdgeItem(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not on the PATH")
	}
	// Setup
	promote := cli.SpyProcInout()
	if exit := tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())([]string{"-evaluator-go", "-format", "json", "../../../examples/csdfpromote/RECEIPTS.puml"}, promote.New()); exit != 0 {
		t.Fatalf("csdfpromote: want 0, got %d: %s", exit, promote.Stderr.String())
	}
	ir := filepath.Join(t.TempDir(), "d.json")
	if err := os.WriteFile(ir, []byte(promote.Stdout.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	universe := cli.SpyProcInout()
	if exit := tools.NewSubcommandFunc("csdfircover", Description, Subcommands())([]string{"universe", ir}, universe.New()); exit != 0 {
		t.Fatalf("csdfircover: want 0, got %d: %s", exit, universe.Stderr.String())
	}
	jq := exec.Command("jq", "-c", "--slurpfile", "ir", ir, "-f", "../../../examples/csdfpromote/origins.jq")
	jq.Stdin = strings.NewReader(universe.Stdout.String())

	// Execute
	out, err := jq.Output()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	type origin struct {
		File string `json:"file"`
		Line int    `json:"line"`
	}
	var receive []origin
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var row struct {
			Criterion string    `json:"criterion"`
			Item      string    `json:"item"`
			Origins   *[]origin `json:"origins"`
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		if (row.Criterion == "edge") != (row.Origins != nil) {
			t.Errorf("want origins on the edge rows alone, got %s", line)
		}
		if strings.Contains(row.Item, "RECEIVE?") && row.Origins != nil {
			receive = *row.Origins
		}
	}
	if len(receive) != 1 || receive[0] != (origin{File: "local/RECEIPT.puml", Line: 16}) {
		t.Errorf("want RECEIVE from local/RECEIPT.puml:16, got %v", receive)
	}
}
