package csdfircovercmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/google/go-cmp/cmp"
)

// The jq program of the README joins each edge item of a promoted diagram
// with the origins of its edge in the diagram's JSON, by its index.
// testdata/receipts.json is what
// csdfpromote -evaluator-go -format json ../../../examples/csdfpromote/RECEIPTS.puml
// prints in this directory (TestReceiptsIsWhatCsdfpromotePrints).
func TestTheJqProgramOfTheReadmeJoinsTheOriginsOfEachEdgeItem(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not on the PATH")
	}
	// Setup
	ir := "testdata/receipts.json"
	bs, err := os.ReadFile(ir)
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.UnmarshalDiagram(bs)
	if err != nil {
		t.Fatal(err)
	}
	var universe strings.Builder
	if err := cover.WriteKeys(&universe, ircover.New(d).Universe()); err != nil {
		t.Fatal(err)
	}
	jq := exec.Command("jq", "-c", "--slurpfile", "ir", ir, "-f", "../../../examples/csdfpromote/origins.jq")
	jq.Stdin = strings.NewReader(universe.String())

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

// testdata/receipts.json is still what csdfpromote prints for its source.
func TestReceiptsIsWhatCsdfpromotePrints(t *testing.T) {
	// Setup
	want, err := os.ReadFile("testdata/receipts.json")
	if err != nil {
		t.Fatal(err)
	}
	promote := cli.SpyProcInout()

	// Execute
	exit := tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())([]string{"-evaluator-go", "-format", "json", "../../../examples/csdfpromote/RECEIPTS.puml"}, promote.New())

	// Assert
	if exit != 0 {
		t.Fatalf("csdfpromote: want 0, got %d: %s", exit, promote.Stderr.String())
	}
	if diff := cmp.Diff(string(want), promote.Stdout.String()); diff != "" {
		t.Errorf("record it again (-want +got):\n%s", diff)
	}
}
