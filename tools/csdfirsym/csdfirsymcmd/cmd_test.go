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

func TestCsdfirsymJudgesNothingAndStartsNoGlue(t *testing.T) {
	// Setup: no glue on the PATH, and a function the data names that
	// tells the holders apart, which csdflint judges.
	raw, err := os.ReadFile(filepath.Join("testdata", "holders", "holders.json"))
	if err != nil {
		t.Fatal(err)
	}
	checks := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(checks, []byte(holdersChecks("First")), 0o600); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), map[string]string{"PATH": ""}, string(raw), checks)

	// Assert
	if status != 0 {
		t.Fatalf("status %d, want 0; stderr: %s", status, spy.Stderr.String())
	}
	want := `"csdfirsym":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["h","l"],"fields":[],"maps":[]}}`
	if !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("stdout lacks %q:\n%s", want, spy.Stdout.String())
	}
}

func TestCsdfirsymTakesNoEvaluator(t *testing.T) {
	// Execute
	status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), map[string]string{"PATH": ""}, "", "-evaluator", "go=csdfglue-go", "checks.json")

	// Assert
	if status == 0 || !strings.Contains(spy.Stderr.String(), "-evaluator") {
		t.Errorf("status %d, want a failure refusing -evaluator; stderr: %s", status, spy.Stderr.String())
	}
}
