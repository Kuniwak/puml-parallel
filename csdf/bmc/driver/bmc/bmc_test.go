package bmc_test

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestRunExploresTheModelInWhichTheEnvironmentHasTheValuesGiven(t *testing.T) {
	// Setup
	gated := &modeltest.Gated{
		Graph: modeltest.Chain(1).Needing(model.Needs{Declared: []string{"open"}, LeftToEnv: []string{"open"}}),
		Open:  map[bool]*modeltest.Graph{false: modeltest.Chain(2).EndingAt("s1"), true: modeltest.Chain(2)},
	}

	// Execute
	got, err := bmc.Run(t.Context(), gated, bmc.Options{MaxStates: 10, Jobs: 2, Env: map[string]bool{"open": true}})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := &report.Result{States: 2, Deadlocks: []report.Finding{{State: "s1", Values: []*value.Value{}, Ghosts: []*value.Value{}, Trace: []string{"e0"}}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Run() (-want +got):\n%s", diff)
	}
}

func TestRunRefusesOptionsWithoutABoundOrAJobAndAnEnvironmentTheModelDoesNotTake(t *testing.T) {
	tests := map[string]struct {
		options bmc.Options
		want    string
	}{
		"no bound":               {options: bmc.Options{Jobs: 1}, want: "bmc.Run: MaxStates 0 is not positive"},
		"no job":                 {options: bmc.Options{MaxStates: 1}, want: "bmc.Run: Jobs 0 is not positive"},
		"an undeclared function": {options: bmc.Options{MaxStates: 1, Jobs: 1, Env: map[string]bool{"f": true}}, want: `the environment gives "f", which the checks module's ENVIRONMENT does not declare`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := bmc.Run(t.Context(), modeltest.Chain(2), tc.options)

			// Verify
			if err == nil || err.Error() != tc.want {
				t.Errorf("Run() error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestReductionsAreTheReductionsTheOptionsUse(t *testing.T) {
	tests := map[string]struct {
		options bmc.Options
		want    []string
	}{
		"none":  {options: bmc.Options{MaxStates: 1, Jobs: 1}},
		"--por": {options: bmc.Options{MaxStates: 1, Jobs: 1, POR: true}, want: []string{"por"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.options.Reductions()

			// Verify
			if !slices.Equal(got, tc.want) {
				t.Errorf("Reductions() = %q, want %q", got, tc.want)
			}
		})
	}
}
