package csdfirsymcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func TestCsdfirsym(t *testing.T) {
	tests := map[string]struct {
		checks     string
		wantStatus int
		want       string
	}{
		"the symmetry annotated": {
			checks: `{"csdf-checks": 1, "types": {"L": {"values": ["l0", "l1", "l2"]}}, "symmetric": ["L"]}`,
			want:   `"csdfirsym":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["l","lamps"],"fields":[],"maps":["lamps"]}}`,
		},
		"a declaration refused, saying why": {
			checks:     `{"csdf-checks": 1, "types": {"L": {"values": ["l0", "l1", "l2"]}}}`,
			wantStatus: 2,
			want:       "--symmetry needs the checks module to declare SYMMETRIC",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile("../../../csdf/bmc/conformance/testdata/symmetry/diagram.json")
			if err != nil {
				t.Fatal(err)
			}
			checks := filepath.Join(t.TempDir(), "checks.json")
			if err := os.WriteFile(checks, []byte(tc.checks), 0o600); err != nil {
				t.Fatal(err)
			}

			// Execute
			status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), nil, string(raw), checks)

			// Verify
			out := spy.Stdout.String() + spy.Stderr.String()
			if status != tc.wantStatus || !strings.Contains(out, tc.want) {
				t.Errorf("status %d, want %d and %s in\n%s", status, tc.wantStatus, tc.want, out)
			}
		})
	}
}
