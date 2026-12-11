package csdfirsymcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// lampsChecks are the checks data of testdata/lamps.json, its lamps of
// the type L, symmetric when symmetric is.
func lampsChecks(symmetric bool) string {
	if symmetric {
		return `{"csdf-checks": 1, "types": {"L": {"values": ["l0", "l1", "l2"]}}, "symmetric": ["L"]}`
	}
	return `{"csdf-checks": 1, "types": {"L": {"values": ["l0", "l1", "l2"]}}}`
}

func TestCsdfirsym(t *testing.T) {
	tests := map[string]struct {
		args       []string
		checks     string
		wantStatus int
		wantStdout string
		wantStderr string
	}{
		"the symmetry annotated": {checks: lampsChecks(true),
			wantStdout: `"csdfirsym":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["l","lamps"],"fields":[],"maps":["lamps"]}}`},
		"a declaration refused, saying why": {checks: lampsChecks(false), wantStatus: 2,
			wantStderr: "--symmetry needs the checks module to declare SYMMETRIC"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: no glue on the PATH.
			raw, err := os.ReadFile(filepath.Join("testdata", "lamps.json"))
			if err != nil {
				t.Fatal(err)
			}
			checks := filepath.Join(t.TempDir(), "checks.json")
			if err := os.WriteFile(checks, []byte(tc.checks), 0o600); err != nil {
				t.Fatal(err)
			}
			args := append(append([]string{}, tc.args...), checks)

			// Execute
			status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), map[string]string{"PATH": ""}, string(raw), args...)

			// Assert
			stdout, stderr := spy.Stdout.String(), spy.Stderr.String()
			if status != tc.wantStatus {
				t.Fatalf("status %d, want %d; stderr: %s", status, tc.wantStatus, stderr)
			}
			if tc.wantStdout == "" && stdout != "" || !strings.Contains(stdout, tc.wantStdout) {
				t.Errorf("stdout lacks %q:\n%s", tc.wantStdout, stdout)
			}
			if tc.wantStderr == "" && stderr != "" || !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr lacks %q:\n%s", tc.wantStderr, stderr)
			}
		})
	}
}

// holdersChecks are the checks data of testdata/holders, its holders of
// the type L symmetric, naming the invariant function holds.
func holdersChecks(holds string) string {
	return `{"csdf-checks": 1, "types": {"L": {"values": ["l0", "l1", "l2"]}}, "symmetric": ["L"], "invariants": [{"name": "i", "holds": "` + holds + `"}]}`
}

func TestCsdfirsymAsksNoGlue(t *testing.T) {
	tests := map[string]struct {
		args       []string
		wantStatus int
		wantStdout string
		wantStderr string
	}{
		"a function the data names telling the holders apart, which csdflint judges, annotated": {
			wantStdout: `"csdfirsym":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["h","l"],"fields":[],"maps":[]}}`},
		"-evaluator refused": {args: []string{"-evaluator", "go=csdfglue-go"}, wantStatus: 1, wantStderr: "flag provided but not defined: -evaluator"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: no glue on the PATH.
			raw, err := os.ReadFile(filepath.Join("testdata", "holders", "holders.json"))
			if err != nil {
				t.Fatal(err)
			}
			checks := filepath.Join(t.TempDir(), "checks.json")
			if err := os.WriteFile(checks, []byte(holdersChecks("First")), 0o600); err != nil {
				t.Fatal(err)
			}
			args := append(append([]string{}, tc.args...), checks)

			// Execute
			status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), map[string]string{"PATH": ""}, string(raw), args...)

			// Assert
			stdout, stderr := spy.Stdout.String(), spy.Stderr.String()
			if status != tc.wantStatus {
				t.Fatalf("status %d, want %d; stderr: %s", status, tc.wantStatus, stderr)
			}
			if !strings.Contains(stdout, tc.wantStdout) {
				t.Errorf("stdout lacks %q:\n%s", tc.wantStdout, stdout)
			}
			if !strings.Contains(stderr, tc.wantStderr) {
				t.Errorf("stderr lacks %q:\n%s", tc.wantStderr, stderr)
			}
		})
	}
}
