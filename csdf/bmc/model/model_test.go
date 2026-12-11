package model

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestFollowIsTheStateATransitionLeadsToNoneAfterTick(t *testing.T) {
	// Setup
	next := State{Control: "b"}
	tests := map[string]struct {
		transition Transition
		wantState  State
		wantOK     bool
	}{
		"an event": {transition: Transition{Event: "a", Next: next}, wantState: next, wantOK: true},
		"✓":        {transition: Transition{Event: Tick, Next: Terminated}, wantState: Terminated, wantOK: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := tc.transition.Follow()

			// Verify
			if diff := cmp.Diff(tc.wantState, got); diff != "" {
				t.Errorf("Follow() state (-want +got):\n%s", diff)
			}
			if ok != tc.wantOK {
				t.Errorf("Follow() ok = %t, want %t", ok, tc.wantOK)
			}
		})
	}
}

func TestFieldIndexIsThePlaceOfAFieldOfTheEvent(t *testing.T) {
	e := Edge{Channel: "c", Fields: []Field{{Name: "a"}, {Name: "b", Send: true}}}
	tests := map[string]struct {
		name   string
		want   int
		wantOK bool
	}{
		"the first": {name: "a", want: 0, wantOK: true},
		"a sent":    {name: "b", want: 1, wantOK: true},
		"none":      {name: "z", want: -1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := e.FieldIndex(tc.name)

			// Verify
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("FieldIndex(%q) = %d, %t; want %d, %t", tc.name, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestReceivedAreTheValuesOfTheFieldsAnEdgeReceivesInOrder(t *testing.T) {
	// Setup
	e := Edge{Fields: []Field{{Name: "x"}, {Name: "y", Send: true}, {Name: "z"}}}
	x, y, z := value.Int(1), value.Int(2), value.Int(3)

	// Execute
	got := e.Received([]*value.Value{x, y, z})

	// Verify
	if !e.Receives() || len(got) != 2 || got[0] != x || got[1] != z {
		t.Errorf("Received = %v, Receives = %t, want [x z], true", got, e.Receives())
	}
	if (Edge{Fields: []Field{{Name: "y", Send: true}}}).Receives() {
		t.Error("Receives of an edge sending alone = true, want false")
	}
}
