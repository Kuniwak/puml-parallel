package core

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRemovedAreTheVariablesEachPassSaysItRemoved(t *testing.T) {
	tests := map[string]struct {
		annotations map[string]json.RawMessage
		want        map[string][]string
		wantErr     bool
	}{
		"none":                        {},
		"a pass removing some":        {annotations: map[string]json.RawMessage{"csdfircone": json.RawMessage(`{"removed":["k"]}`)}, want: map[string][]string{"csdfircone": {"k"}}},
		"a pass removing none":        {annotations: map[string]json.RawMessage{"csdfircone": json.RawMessage(`{"removed":[]}`)}, want: map[string][]string{"csdfircone": {}}},
		"a pass saying another thing": {annotations: map[string]json.RawMessage{"other": json.RawMessage(`{"x":1}`)}},
		"removed not names":           {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"removed":1}`)}, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &Diagram{Annotations: tc.annotations}

			// Execute
			got, err := d.Removed()

			// Verify
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Removed (-want +got):\n%s", diff)
			}
		})
	}
}
