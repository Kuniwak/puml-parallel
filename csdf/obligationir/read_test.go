package obligationir_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
)

func TestReadLivelockFreeReadsTheFieldsItKnows(t *testing.T) {
	// Setup
	raw := []byte(`{"version": 1, "structurally": true, "init": "a"}`)

	// Execute
	ir, err := obligationir.ReadLivelockFree(bytes.NewReader(raw))

	// Assert
	if err != nil {
		t.Fatalf("ReadLivelockFree: %v", err)
	}
	if ir.Version != 1 || !ir.Structurally || ir.Init != "a" {
		t.Errorf("ReadLivelockFree = %#v", ir)
	}
}

func TestReadLivelockFreeRefusesWhatIsNoLivelockFree(t *testing.T) {
	cases := []struct {
		name, raw, want string
	}{
		{"a field it does not know", `{"version": 1, "extra": 0}`, `"extra"`},
		{"no JSON", `{`, "unexpected EOF"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(c.raw)

			// Execute
			_, err := obligationir.ReadLivelockFree(bytes.NewReader(raw))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ReadLivelockFree(%s) = %v, want an error naming %q", c.raw, err, c.want)
			}
		})
	}
}
