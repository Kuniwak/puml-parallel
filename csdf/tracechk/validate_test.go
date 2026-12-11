package tracechk_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

func TestValidateTakesATraceEveryReaderAndWriterTakes(t *testing.T) {
	// Setup
	taken := &tracechk.EdgeGuard{Edge: 0, Values: [][]*bool{{tv, nil}}}
	trace := tracechk.Trace{
		Events:   []string{"a", "b c", "✓"},
		Refusals: []tracechk.Refusal{{After: 0, Events: []string{"x y", "✓"}}, {After: 3, Events: []string{"a"}}},
		Guards:   [][]tracechk.GuardStep{{{Taken: taken}, {Taken: taken}}, nil, {{Taken: taken}, {}}},
	}

	// Execute
	err := tracechk.Validate(trace)

	// Verify
	if err != nil {
		t.Error(err)
	}
}

func TestValidateRefuses(t *testing.T) {
	taken := &tracechk.EdgeGuard{Edge: 0, Values: [][]*bool{}}
	tests := map[string]struct {
		trace tracechk.Trace
		want  string
	}{
		"an empty event":            {trace: tracechk.Trace{Events: []string{""}}, want: "event 1: an empty event"},
		"tau":                       {trace: tracechk.Trace{Events: []string{"tau"}}, want: "event 1: \"tau\" is internal"},
		"[*]":                       {trace: tracechk.Trace{Events: []string{"[*]"}}, want: "event 1: \"[*]\" is no event"},
		"✓ before another event":    {trace: tracechk.Trace{Events: []string{"✓", "a"}}, want: "event 1: nothing happens after"},
		"too few guards":            {trace: tracechk.Trace{Events: []string{"a", "b"}, Guards: [][]tracechk.GuardStep{nil}}, want: "1 guards for 2 events"},
		"an end taking an edge":     {trace: tracechk.Trace{Events: []string{"✓"}, Guards: [][]tracechk.GuardStep{{{Taken: taken}}}}, want: "event 1: an end takes no edge"},
		"an event taking no edge":   {trace: tracechk.Trace{Events: []string{"a"}, Guards: [][]tracechk.GuardStep{{{}}}}, want: "event 1: an event takes an edge"},
		"a tau step taking no edge": {trace: tracechk.Trace{Events: []string{"a"}, Guards: [][]tracechk.GuardStep{{{}, {Taken: taken}}}}, want: "event 1: tau step 1 takes no edge"},
		"a guard of no step":        {trace: tracechk.Trace{Events: []string{"a"}, Guards: [][]tracechk.GuardStep{{}}}, want: "event 1: a guard of no step"},
		"a negative edge":           {trace: tracechk.Trace{Events: []string{"a"}, Guards: [][]tracechk.GuardStep{{{Taken: &tracechk.EdgeGuard{Edge: -1}}}}}, want: "edge -1"},
		"a conjunct of no leaf": {trace: tracechk.Trace{Events: []string{"a"}, Guards: [][]tracechk.GuardStep{{{Untaken: []tracechk.EdgeGuard{{Values: [][]*bool{{}}}}, Taken: taken}}}},
			want: "conjunct 1 of no leaf"},
		"a refusal too late":    {trace: tracechk.Trace{Events: []string{}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"a"}}}}, want: "refusal 1: after 1"},
		"a refusal of no event": {trace: tracechk.Trace{Events: []string{}, Refusals: []tracechk.Refusal{{After: 0}}}, want: "refusal 1: no event"},
		"a refusal of tau":      {trace: tracechk.Trace{Events: []string{}, Refusals: []tracechk.Refusal{{Events: []string{"tau"}}}}, want: "refusal 1: \"tau\" is internal"},
		"a refusal of [*]":      {trace: tracechk.Trace{Events: []string{}, Refusals: []tracechk.Refusal{{Events: []string{"[*]"}}}}, want: "refusal 1: \"[*]\" is no event"},
		"a refusal of an empty": {trace: tracechk.Trace{Events: []string{}, Refusals: []tracechk.Refusal{{Events: []string{""}}}}, want: "refusal 1: an empty event"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tracechk.Validate(tc.trace)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error containing %q, got %v", tc.want, err)
			}
		})
	}
}
