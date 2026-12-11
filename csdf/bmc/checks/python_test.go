package checks

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/google/go-cmp/cmp"
)

// describedInPython is the types of the checks answer csdfirbmc gives of
// TYPES, a Python expression of csdfbmc.values.
func describedInPython(t *testing.T, types string) map[string]protocol.Type {
	t.Helper()
	python := pythontest.Require(t)
	script := `import json
from csdfbmc.values import *
from csdfbmc.checks_requests import describe_types
from csdfbmc.protocol import answer_to_wire
answer = {"types": describe_types(` + types + `), "symmetric": [], "ghosts": [], "invariants": [], "environment": {}}
print(json.dumps(answer_to_wire({"op": "checks"}, answer)["types"]))`
	cmd := exec.Command(python, "-E", "-s", "-B", "-c", script)
	cmd.Dir = "../../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	var got map[string]protocol.Type
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// sameAsWritten says whether a and b are the same value written alike,
// the entries of a map in the same order.
func sameAsWritten(a, b *value.Value) bool {
	wa, errA := value.ToWire(a)
	wb, errB := value.ToWire(b)
	return errA == nil && errB == nil && bytes.Equal(wa, wb)
}

func TestGlueTypesAreWhatCsdfbmcDescribesOfARecordInTheOrderItsFieldsAreWritten(t *testing.T) {
	// Setup
	want := describedInPython(t, `{"T": record(n=sample((0,), (1,)), id=("a", "b"))}`)
	m := Module{Types: map[string]Domain{"T": Record(
		Field{Name: "n", Domain: Sample(Listed(value.Int(0)), Listed(value.Int(1)))},
		Field{Name: "id", Domain: Listed(value.String("a"), value.String("b"))},
	)}}

	// Execute
	got, err := m.Glue()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(want, got.Types, cmp.Comparer(sameAsWritten)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
