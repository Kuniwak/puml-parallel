package inprocess

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseRuntimeStateReadsTheStateAndItsValuesInOrder(t *testing.T) {
	tests := map[string]struct {
		text       string
		wantState  string
		wantValues []json.RawMessage
		wantErr    bool
	}{
		"a runtime state": {
			text:       `{"state_id": "idle", "values": [{"name": "a", "value": [1, 2]}, {"name": "b", "value": null}]}`,
			wantState:  "idle",
			wantValues: []json.RawMessage{json.RawMessage(`[1, 2]`), json.RawMessage(`null`)},
		},
		"an array of values":   {text: `[1]`, wantErr: true},
		"a state id no string": {text: `{"state_id": 1}`, wantErr: true},
		"nothing":              {text: ``, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := []byte(tc.text)

			// Execute
			sid, values, err := ParseRuntimeState(bytes.NewReader(data))

			// Assert
			if (err != nil) != tc.wantErr {
				t.Fatalf("error %v, want an error: %v", err, tc.wantErr)
			}
			if d := cmp.Diff(tc.wantValues, values); sid != tc.wantState || (!tc.wantErr && d != "") {
				t.Errorf("state %q, want %q; values (-want +got):\n%s", sid, tc.wantState, d)
			}
		})
	}
}
