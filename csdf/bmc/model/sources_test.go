package model_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestChooserOfIsTheProductOfTheValuesOfTheTypesOfAnEdgesChosenNames(t *testing.T) {
	// Setup
	g := modeltest.Chain(3)
	g.Types = map[string][]*value.Value{"B": {value.Bool(true), value.Bool(false)}, "N": {value.Int(0), value.Int(1)}}
	g.Chosen = [][]model.Typed{{{Name: "x", Type: "B"}, {Name: "y", Type: "N"}}, nil}
	choose := model.ChooserOf(g)

	// Execute
	got0, err0 := choose(t.Context(), modeltest.State("s0"), 0)
	got1, err1 := choose(t.Context(), modeltest.State("s1"), 1)

	// Verify
	if err0 != nil || err1 != nil {
		t.Fatal(err0, err1)
	}
	want0 := [][]*value.Value{
		{value.Bool(true), value.Int(0)}, {value.Bool(true), value.Int(1)},
		{value.Bool(false), value.Int(0)}, {value.Bool(false), value.Int(1)},
	}
	if diff := cmp.Diff(want0, got0, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("ChooserOf(g)(s0, 0) (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([][]*value.Value{{}}, got1, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("ChooserOf(g)(s1, 1) (-want +got):\n%s", diff)
	}
}

func TestChooserOfGivesTheErrorOfTheValuesOfAType(t *testing.T) {
	// Setup
	g := modeltest.Chain(2)
	g.Chosen = [][]model.Typed{{{Name: "x", Type: "Missing"}}}

	// Execute
	_, err := model.ChooserOf(g)(t.Context(), modeltest.State("s0"), 0)

	// Verify
	if err == nil {
		t.Error("ChooserOf(g)(s0, 0) error = nil, want the error of Values")
	}
}

func TestOwnSourcesAreTheInputsAndTheChooserOfTheModel(t *testing.T) {
	// Setup
	g := modeltest.Chain(2)
	g.Types = map[string][]*value.Value{"N": {value.Int(7)}}
	g.Chosen = [][]model.Typed{{{Name: "n", Type: "N"}}}

	// Execute
	src := model.Own(g)
	chosen, err := src.Choose(t.Context(), modeltest.State("s0"), 0)
	inputs, errIn := src.Inputs(t.Context(), modeltest.State("s0"), "e0")

	// Verify
	if err != nil || errIn != nil {
		t.Fatal(err, errIn)
	}
	if diff := cmp.Diff([][]*value.Value{{value.Int(7)}}, chosen, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("Own(g).Choose (-want +got):\n%s", diff)
	}
	if inputs != nil {
		t.Errorf("Own(g).Inputs = %v, want g's, none", inputs)
	}
}
