package model

import (
	"testing"

	"github.com/google/go-cmp/cmp"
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

func TestWithoutEnvironmentIsTheModelItselfOrRefusesTheFunctionsItHasNot(t *testing.T) {
	// Setup
	m := Model(nil)
	tests := map[string]struct {
		env     map[string]bool
		wantErr string
	}{
		"no function":   {env: map[string]bool{}},
		"no map":        {env: nil},
		"two functions": {env: map[string]bool{"g": false, "f": true}, wantErr: `the model has no function of the environment "f", "g"`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := WithoutEnvironment(m, tc.env)

			// Verify
			if tc.wantErr == "" && (err != nil || got != m) {
				t.Errorf("WithoutEnvironment() = %v, %v; want the model itself", got, err)
			}
			if tc.wantErr != "" && (err == nil || err.Error() != tc.wantErr) {
				t.Errorf("WithoutEnvironment() error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
