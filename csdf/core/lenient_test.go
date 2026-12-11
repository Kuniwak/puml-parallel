package core_test

import (
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestReadDiagramLenientPassesOverKeysThisReleaseDoesNotRead(t *testing.T) {
	cone, err := os.ReadFile("../bmc/explore/testdata/cone/cone.json")
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		raw     []byte
		wantErr bool
	}{
		"a diagram":              {raw: cone},
		"a key it does not read": {raw: append(append([]byte(`{"future":1,`), cone[1:]...))},
		"no JSON":                {raw: []byte(`{`), wantErr: true},
		"no diagram":             {raw: []byte(`{"version":7}`), wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, err := core.ReadDiagramLenient(tc.raw)

			// Assert
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if !tc.wantErr && d.Init != "counting" {
				t.Errorf("init %q, want counting", d.Init)
			}
		})
	}
}
