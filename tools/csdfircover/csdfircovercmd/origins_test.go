package csdfircovercmd

import (
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

// An edge item of a promoted diagram names the local edges it was promoted
// from, so its rows group by local diagram (README.md, Coverage by local
// diagram). testdata/receipts.json is what
// csdfpromote -evaluator go=csdfglue-go -format json ../../../examples/csdfpromote/RECEIPTS.puml
// prints in this directory (TestReceiptsIsWhatCsdfpromotePrints).
func TestAnEdgeItemOfAPromotedDiagramNamesTheLocalEdgesItWasPromotedFrom(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()

	// Execute
	exit := tools.NewSubcommandFunc("csdfircover", Description, Subcommands())([]string{"universe", "testdata/receipts.json"}, spy.New(t.Context()))

	// Assert
	if exit != 0 {
		t.Fatalf("csdfircover universe: want 0, got %d: %s", exit, spy.Stderr.String())
	}
	for _, want := range []string{
		`{"criterion":"edge","item":"running --> running : RECEIVE?入荷ID?数量 (local/RECEIPT.puml:L16)"}`,
		`{"criterion":"edge","item":"running --> running : LOG?入荷ID?基準日?数量 (local/RECEIPT.puml:L17, local/CYCLE.puml:L20)"}`,
	} {
		if !strings.Contains(spy.Stdout.String(), want+"\n") {
			t.Errorf("want the row %s in\n%s", want, spy.Stdout.String())
		}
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
	promote.Env = goGlueEnv

	// Execute
	exit := tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())([]string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv), "-format", "json", "../../../examples/csdfpromote/RECEIPTS.puml"}, promote.New(t.Context()))

	// Assert
	if exit != 0 {
		t.Fatalf("csdfpromote: want 0, got %d: %s", exit, promote.Stderr.String())
	}
	// The title records the glue as csdfglue-go on the PATH names it, not
	// the path of the one built.
	got := strings.Replace(promote.Stdout.String(), gluetest.GoGlueEvaluator(goGlueEnv), "go=csdfglue-go", 1)
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Errorf("record it again (-want +got):\n%s", diff)
	}
}
