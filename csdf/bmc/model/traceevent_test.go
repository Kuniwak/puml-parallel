package model_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestTraceEventWritesEachValueAsALiteralOfTheGoGlue(t *testing.T) {
	// Setup
	edges := []model.Edge{{Channel: "put", Fields: []model.Field{{Name: "n"}, {Name: "s", Send: true}}}}
	l := model.Labelled{Edge: 0, Values: []*value.Value{value.Int(1), value.String("1")}}

	// Execute
	got, err := model.TraceEvent(edges, l)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if want := `put?1!"1"`; got != want {
		t.Errorf("TraceEvent = %q, want %q", got, want)
	}
}
