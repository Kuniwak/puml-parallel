package gocheck

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
)

func TestMainRefusesTheWalkPointingToTheEmittedModel(t *testing.T) {
	tests := map[string][]string{
		"no argument": nil,
		"a diagram":   {"d.json"},
		"with flags":  {"d.json", "--json", "--symmetry"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var stdout, stderr bytes.Buffer

			// Execute
			status := Main(args, &stdout, &stderr, inprocess.Atoms{}, inprocess.Module{})

			// Assert
			if status != 2 || !strings.Contains(stderr.String(), "csdfiremit") {
				t.Errorf("status %d, stderr %q; want 2 and csdfiremit", status, stderr.String())
			}
		})
	}
}
