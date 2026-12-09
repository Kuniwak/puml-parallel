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

func TestIndependentIsTheIndependenceAPassAnnotates(t *testing.T) {
	tests := map[string]struct {
		annotations map[string]json.RawMessage
		want        map[string]map[string]map[int]string
		wantErr     bool
	}{
		"none": {},
		"a pass's": {annotations: map[string]json.RawMessage{"csdfirpor": json.RawMessage(`{"independent":{"open":{"tickets":{"0":"id","3":"id"}}}}`)},
			want: map[string]map[string]map[int]string{"open": {"tickets": {0: "id", 3: "id"}}}},
		"a pass finding none": {annotations: map[string]json.RawMessage{"csdfirpor": json.RawMessage(`{"independent":{}}`)},
			want: map[string]map[string]map[int]string{}},
		"a pass saying another thing": {annotations: map[string]json.RawMessage{"csdfircone": json.RawMessage(`{"removed":[]}`)}},
		"an edge not an index":        {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"independent":{"s":{"m":{"x":"id"}}}}`)}, wantErr: true},
		"two passes saying it": {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"independent":{}}`), "q": json.RawMessage(`{"independent":{}}`)},
			wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &Diagram{Annotations: tc.annotations}

			// Execute
			got, err := d.Independent()

			// Verify
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Independent (-want +got):\n%s", diff)
			}
		})
	}
}
