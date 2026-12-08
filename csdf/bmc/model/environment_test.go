package model_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
)

func TestWithEnvironmentOfAModelOfNoFunctionIsItselfOrRefusesTheFunctionsItHasNot(t *testing.T) {
	// Setup
	graph := modeltest.Chain(1)
	checked := &modeltest.Checked{Graph: modeltest.Chain(1)}
	sampled := &modeltest.Sampled{Graph: modeltest.Chain(1)}
	reduced := &modeltest.Reduced{Graph: modeltest.Chain(1)}
	tests := map[string]struct {
		model     model.Model
		env       map[string]bool
		wantModel model.Model
		wantErr   string
	}{
		"a graph, no function":              {model: graph, env: map[string]bool{}, wantModel: graph},
		"a graph, no map":                   {model: graph, env: nil, wantModel: graph},
		"a graph with invariants":           {model: checked, env: nil, wantModel: checked},
		"a graph with a sample":             {model: sampled, env: nil, wantModel: sampled},
		"a graph a pass removed from":       {model: reduced, env: nil, wantModel: reduced},
		"a graph given two functions":       {model: graph, env: map[string]bool{"g": false, "f": true}, wantErr: `the model has no function of the environment "f", "g"`},
		"a graph with invariants given one": {model: checked, env: map[string]bool{"f": true}, wantErr: `the model has no function of the environment "f"`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tc.model.WithEnvironment(tc.env)

			// Verify
			if got != tc.wantModel {
				t.Errorf("WithEnvironment() = %v, want %v", got, tc.wantModel)
			}
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tc.wantErr {
				t.Errorf("WithEnvironment() error = %q, want %q", gotErr, tc.wantErr)
			}
		})
	}
}

func TestTransitionsAreTheLabelledTransitionsWithoutTheirEdges(t *testing.T) {
	// Setup
	g := modeltest.Chain(2).EndingAt("s1")

	// Execute
	got0, err0 := model.Transitions(t.Context(), g, modeltest.State("s0"))
	got1, err1 := model.Transitions(t.Context(), g, modeltest.State("s1"))

	// Verify
	if err0 != nil || err1 != nil {
		t.Fatal(err0, err1)
	}
	want0 := []model.Transition{{Event: "e0", Next: modeltest.State("s1")}}
	want1 := []model.Transition{{Event: model.Tick, Next: model.Terminated}}
	if diff := cmp.Diff(want0, got0); diff != "" {
		t.Errorf("Transitions(s0) (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(want1, got1); diff != "" {
		t.Errorf("Transitions(s1) (-want +got):\n%s", diff)
	}
}
