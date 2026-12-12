package csdfdeadlockfreecmd_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfdeadlockfree/csdfdeadlockfreecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/obligationtest"
)

func command() func([]string, *cli.ProcInout) int {
	return tools.NewCommandFunc(csdfdeadlockfreecmd.NewParseOptionsFunc(), csdfdeadlockfreecmd.NewMainFunc())
}

func TestTheCommandWritesTheObligationTheProofGlueAnswers(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "obligation")
	checks := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(checks, []byte(`{"csdf-checks": 2, "types": {"Count": "CountValues"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	args := slices.Concat(obligationtest.ProverGlue(t, "isabelle"), []string{"-checks", checks, "-o", dir, filepath.Join("..", "..", "toolobligation", "testdata", "counter_isabelle.puml")})

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", args...)

	// Assert
	if exitStatus != 0 {
		t.Fatalf("exit %d: %s", exitStatus, spy.Stderr.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, "Csdf_Obligation.thy"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "theorem deadlock_free: \"csdf_deadlock_free csdf_init csdf_trans csdf_ends\""; !strings.Contains(string(got), want) {
		t.Errorf("the obligation lacks %q:\n%s", want, got)
	}
}

func TestTheCommandRefusesToRunWithoutAProofGlue(t *testing.T) {
	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-checks", "c.json", "-o", "d", "a.puml")

	// Assert
	if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), "-prover LANG=CMD") {
		t.Errorf("exit %d, stderr %q; want a refusal naming -prover LANG=CMD", exitStatus, spy.Stderr.String())
	}
}
