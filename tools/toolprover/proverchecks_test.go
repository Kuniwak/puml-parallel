package toolprover_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
)

func writeChecks(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func typeSymbol(name string) obligationir.Symbol {
	return obligationir.Symbol{Name: "type_" + name, Text: name, Arity: 1, Pred: true, Kind: obligationir.KindType}
}

func TestWithProverDefinesTheTypesTheChecksDataListsEveryValueOf(t *testing.T) {
	// Setup
	o := toolprover.ProverOptions{Checks: writeChecks(t, `{"csdf-checks": 1, "types": {
	  "Nat": {"values": [0, 1]},
	  "ID": {"sample": {"values": ["a"], "beyond": {"values": ["b"]}}},
	  "Set": {"values": [{"set": [1]}]}}}`)}

	// Execute
	var got obligationir.Definitions
	err := toolprover.WithProver(o, target.NameLean, cli.SpyProcInout().New(t.Context()), func(p toolprover.Prover) error {
		var err error
		got, err = p.Define.Definitions([]obligationir.Symbol{typeSymbol("Nat"), typeSymbol("ID"), typeSymbol("Set"), typeSymbol("Other")}, target.NameLean)
		return err
	})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if def, ok := got["type_Nat"]; !ok || def.Text != "(v = Val.ValInt 0) ∨ (v = Val.ValInt 1)" {
		t.Errorf("type_Nat = %+v, want it defined by its values", def)
	}
	for _, name := range []string{"type_ID", "type_Set", "type_Other"} {
		if def, ok := got[name]; ok {
			t.Errorf("%s = %+v, want it left declared: its values are not all listed, or no literal writes them", name, def)
		}
	}
}

func TestWithProverRefusesChecksItCannotRead(t *testing.T) {
	testCases := map[string]string{
		"a checks module":       "TYPES = {'Nat': (0, 1)}\n",
		"malformed checks data": `{"csdf-checks": 2, "types": {}}`,
	}
	for name, text := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			o := toolprover.ProverOptions{Checks: writeChecks(t, text)}

			// Execute
			ran := false
			err := toolprover.WithProver(o, target.NameLean, cli.SpyProcInout().New(t.Context()), func(toolprover.Prover) error { ran = true; return nil })

			// Assert
			var exit *tools.ExitStatusError
			if !errors.As(err, &exit) || exit.Status != 2 || ran {
				t.Errorf("want exit 2 before f runs, got %v (ran %v)", err, ran)
			}
		})
	}
}

func TestValidateProverOptionsRefusesChecksForIRJSON(t *testing.T) {
	// Execute
	err := toolprover.ValidateProverOptions(toolprover.ProverOptions{Checks: "checks.json"}, target.NameIRJSON)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "-checks") {
		t.Errorf("want an error naming -checks, got %v", err)
	}
}
