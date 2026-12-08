package isabelleglue_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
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

func TestTheCITestsTheGlueOnEveryReleaseItSupports(t *testing.T) {
	// Setup
	workflow, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "provers.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	m := regexp.MustCompile(`(?m)^\s*isabelle: \[([^\]]*)\]`).FindSubmatch(workflow)

	// Assert
	if m == nil {
		t.Fatal("provers.yaml has no matrix isabelle: [...]")
	}
	var tested []string
	for _, r := range strings.Split(string(m[1]), ",") {
		tested = append(tested, strings.TrimSpace(r))
	}
	if got := strings.Join(tested, ", "); got != isabelleglue.Supported() {
		t.Errorf("the CI tests %s; want the releases supported, %s", got, isabelleglue.Supported())
	}

	// Teardown: nothing to undo.
}
