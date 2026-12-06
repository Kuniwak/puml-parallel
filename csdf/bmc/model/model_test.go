package model

import "testing"

func TestFollowIsTheStateATransitionLeadsToNoneAfterTick(t *testing.T) {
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
			if got.Control != tc.wantState.Control || ok != tc.wantOK {
				t.Errorf("Follow() = %v, %t; want %v, %t", got, ok, tc.wantState, tc.wantOK)
			}
		})
	}
}
