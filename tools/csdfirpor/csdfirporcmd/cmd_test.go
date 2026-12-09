package csdfirporcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func TestCsdfirporAnnotatesTheIndependenceOfTheInstances(t *testing.T) {
	// Setup
	raw, err := os.ReadFile("../../../csdf/bmc/explore/testdata/TICKETS.json")
	if err != nil {
		t.Fatal(err)
	}
	checks := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(checks, []byte(`{"csdf-checks": 1, "types": {}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), nil, string(raw), checks)

	// Assert
	want := `"csdfirpor":{"independent":{"open":{"tickets":{"0":"id","1":"id","3":"id"}}}}`
	if status != 0 || !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("status %d, want 0 and %s in\n%s\nstderr: %s", status, want, spy.Stdout.String(), spy.Stderr.String())
	}
}
