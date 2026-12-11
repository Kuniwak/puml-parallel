package pyprotocol_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

func TestVerdictAnswerIsYesOrNoWithTheReasonWhy(t *testing.T) {
	why := "it calls a function"
	tests := map[string]struct {
		why  *string
		want string
	}{
		"no reason": {nil, `{"ok": true}`},
		"a reason":  {&why, `{"ok": false, "why": "it calls a function"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := pyprotocol.VerdictAnswer("ok", tt.why)

			// Assert
			if g := pyvalue.Dumps(got); g != tt.want {
				t.Errorf("got %s, want %s", g, tt.want)
			}
		})
	}
}
