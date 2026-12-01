package inprocess

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseRuntimeStateReadsTheStateAndItsValuesInOrder(t *testing.T) {
	// Execute
	sid, values, err := ParseRuntimeState([]byte(`{"state_id": "idle", "values": [{"name": "a", "value": [1, 2]}, {"name": "b", "value": null}]}`))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]json.RawMessage{json.RawMessage(`[1, 2]`), json.RawMessage(`null`)}, values); sid != "idle" || d != "" {
		t.Errorf("state %q, values (-want +got):\n%s", sid, d)
	}
}

func TestParseRuntimeStateRefusesWhatIsNoRuntimeState(t *testing.T) {
	for _, text := range []string{`[1]`, `{"state_id": 1}`, ``} {
		t.Run(text, func(t *testing.T) {
			if _, _, err := ParseRuntimeState([]byte(text)); err == nil || !strings.Contains(err.Error(), "ParseRuntimeState") {
				t.Errorf("got %v, want an error", err)
			}
		})
	}
}
