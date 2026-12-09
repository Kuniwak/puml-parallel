package checks

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestTypeListsAreWhatTypeValuesGivesOfEachTypeAndReadBackAsWritten(t *testing.T) {
	// Setup
	m := Module{Types: map[string]Domain{
		"Prio": Sample(Listed(value.Int(0), value.Int(1)), Listed(value.Int(2))),
		"Job":  OnDemandRecord(Field{Name: "n", Domain: Listed(value.Int(0))}),
	}}
	want := map[string]TypeList{
		"Prio": {Values: value.Tuple(value.Int(0), value.Int(1))},
		"Job":  {Err: &spec.Error{Kind: spec.TypeError, Msg: "Job is an on_demand_record, whose values are not listed"}},
	}

	// Execute
	got := m.TypeLists()
	var b bytes.Buffer
	if err := WriteTypeLists(&b, got); err != nil {
		t.Fatal(err)
	}
	read, err := ReadTypeLists(bytes.NewReader(b.Bytes()))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	opt := cmp.Comparer(value.Equal)
	if diff := cmp.Diff(want, got, opt); diff != "" {
		t.Errorf("TypeLists() (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(want, read, opt); diff != "" {
		t.Errorf("ReadTypeLists(WriteTypeLists()) (-want +got):\n%s", diff)
	}
}
