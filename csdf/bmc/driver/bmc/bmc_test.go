package bmc_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/check"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/google/go-cmp/cmp"
)

func TestRunRefusesOptionsWithoutABoundOrAJobOrAReductionTheModelDoesNotTake(t *testing.T) {
	tests := map[string]struct {
		options bmc.Options
		want    string
		is      error
	}{
		"no bound":                             {options: bmc.Options{Jobs: 1}, want: "bmc.Run: MaxStates 0 is not positive"},
		"no job":                               {options: bmc.Options{MaxStates: 1}, want: "bmc.Run: Jobs 0 is not positive"},
		"symmetry of a model renaming nothing": {options: bmc.Options{MaxStates: 1, Jobs: 1, Symmetry: true}, is: bmc.ErrNotRenaming},
		"stats of a model counting nothing":    {options: bmc.Options{MaxStates: 1, Jobs: 1, Stats: true}, is: bmc.ErrNotCounting},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := bmc.Run(t.Context(), modeltest.Chain(2), tc.options)

			// Verify
			if tc.is != nil {
				if !errors.Is(err, tc.is) {
					t.Errorf("Run() error = %v, want %v", err, tc.is)
				}
				return
			}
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
		"none":             {options: bmc.Options{MaxStates: 1, Jobs: 1}},
		"--por":            {options: bmc.Options{MaxStates: 1, Jobs: 1, POR: true}, want: []string{"por"}},
		"--por --symmetry": {options: bmc.Options{MaxStates: 1, Jobs: 1, POR: true, Symmetry: true}, want: []string{"por", "symmetry"}},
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

// counting is g counting what each edge takes by the stats it says.
type counting struct {
	*modeltest.Graph
	stats []report.EdgeStats
}

func (c counting) Counting() (model.Model, model.Counted) {
	return c.Graph, func() ([]report.EdgeStats, error) { return c.stats, nil }
}

func TestRunWithStatsSaysWhatTheModelCountedOfEachEdge(t *testing.T) {
	// Setup
	stats := []report.EdgeStats{{Edge: "e0", Tried: 1, GuardEvaluated: 2, GuardHeld: 1, Checked: 1, Successors: 1}}
	m := counting{Graph: modeltest.Chain(2), stats: stats}

	// Execute
	got, err := bmc.Run(t.Context(), m, bmc.Options{MaxStates: 10, Jobs: 1, Stats: true})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(stats, got.Stats); diff != "" {
		t.Errorf("Run().Stats (-want +got):\n%s", diff)
	}
}

// renaming is g storing each state by the representative its
// representative function gives.
type renaming struct {
	*modeltest.Graph
	representative model.Representative
}

func (r renaming) Symmetric() (model.Representative, error) { return r.representative, nil }

func TestRunWithSymmetryStoresAStateByItsRepresentative(t *testing.T) {
	// Setup
	s1AsS2 := func(s model.State) (model.State, error) {
		if s.Control == "s1" {
			s.Control = "s2"
		}
		return s, nil
	}
	m := renaming{Graph: modeltest.Chain(4), representative: s1AsS2}

	// Execute
	got, err := bmc.Run(t.Context(), m, bmc.Options{MaxStates: 10, Jobs: 1, Symmetry: true})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if got.States != 2 {
		t.Errorf("Run().States = %d, want 2: s0, and s1 telling s2 apart from it no more", got.States)
	}
}

// breaching is a chain whose state At breaks a precondition of the edge
// out of it.
type breaching struct {
	*modeltest.Graph
	At string
}

func (b breaching) LabelledTransitions(ctx context.Context, s model.State, src model.Sources) ([]model.Labelled, error) {
	if s.Control == b.At {
		return nil, &model.PreconditionError{Edge: 2, Hint: model.HintKeys, Key: "n", State: s}
	}
	return b.Graph.LabelledTransitions(ctx, s, src)
}

// breachingAtStart is a chain whose start edge's post breaks a
// precondition.
type breachingAtStart struct{ *modeltest.Graph }

func (breachingAtStart) Initial(context.Context) ([]model.State, error) {
	return nil, &model.PreconditionError{Start: true, Hint: model.HintKeys, Key: "n"}
}

func TestRunStopsAtAPreconditionBrokenWithTheTraceToTheStateBeforeIt(t *testing.T) {
	tests := map[string]struct {
		model       model.Model
		jobs        int
		wantTrace   []string
		wantStart   bool
		wantControl string
	}{
		"a step, one job":                     {model: breaching{Graph: modeltest.Chain(5), At: "s2"}, jobs: 1, wantTrace: []string{"e0", "e1"}, wantControl: "s2"},
		"a step, four jobs":                   {model: breaching{Graph: modeltest.Chain(5), At: "s2"}, jobs: 4, wantTrace: []string{"e0", "e1"}, wantControl: "s2"},
		"the start edge, no trace (boundary)": {model: breachingAtStart{modeltest.Chain(2)}, jobs: 1, wantStart: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := bmc.Run(t.Context(), tc.model, bmc.Options{MaxStates: 100, Jobs: tc.jobs})

			// Verify
			var breach *check.BreachError
			if !errors.As(err, &breach) {
				t.Fatalf("Run() error = %v, want a BreachError", err)
			}
			if !slices.Equal(breach.Trace, tc.wantTrace) || breach.Err.Start != tc.wantStart || breach.Err.State.Control != tc.wantControl {
				t.Errorf("breach = %v of %+v, want the trace %v, start %t, at %q", breach.Trace, breach.Err, tc.wantTrace, tc.wantStart, tc.wantControl)
			}
		})
	}
}
