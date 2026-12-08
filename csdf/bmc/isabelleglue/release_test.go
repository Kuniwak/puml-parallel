package isabelleglue_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

func TestIdentifyFindsTheReleaseOfTheIsabelleItAsksOrRefusesItByName(t *testing.T) {
	// Setup
	tests := map[string]struct {
		identifier  string
		want        isabelleglue.Release
		wantRefused bool
	}{
		"a supported release":    {identifier: "Isabelle2025-2", want: isabelleglue.Release{Identifier: "Isabelle2025-2", Tool: "ML_process"}},
		"an unsupported release": {identifier: "Isabelle2025", wantRefused: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			isabelle := isabellegluetest.FakeIsabelle(t, tt.identifier)

			// Execute
			got, err := isabelleglue.Identify(isabelle, os.Environ())

			// Assert
			var unsupported *isabelleglue.UnsupportedError
			if tt.wantRefused {
				if !errors.As(err, &unsupported) || !strings.Contains(err.Error(), tt.identifier) || !strings.Contains(err.Error(), "Isabelle2025-2") {
					t.Errorf("got %v; want an UnsupportedError naming %s and the supported releases", err, tt.identifier)
				}
			} else if err != nil || got != tt.want {
				t.Errorf("got %v, %v; want %v", got, err, tt.want)
			}

			// Teardown: nothing to undo; t's directory is removed.
		})
	}
}
