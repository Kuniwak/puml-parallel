package csdflintcmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// holdersChecks are the checks data of testdata/holders, its holders of
// the type L symmetric, naming the invariant function holds, none for "".
func holdersChecks(t *testing.T, holds string) string {
	t.Helper()
	data := `{"csdf-checks": 1, "types": {"L": {"values": ["l0", "l1", "l2"]}}, "symmetric": ["L"]`
	if holds != "" {
		data += `, "invariants": [{"name": "i", "holds": "` + holds + `"}]`
	}
	path := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(path, []byte(data+"}"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCsdflintChecksJudgesSymmetricAskingCsdfglueGo(t *testing.T) {
	// Setup: csdfglue-go built, its go command and caches those of the test.
	goGlue := gluetest.Built(t, "csdfglue-go")
	dir := filepath.Join("testdata", "holders")
	env := gluetest.GoCommandEnv(t.TempDir())
	evaluator := "go=" + glue.ShellQuote(goGlue) + " " + glue.ShellQuote(filepath.Join(dir, "defs.go"))
	tests := map[string]struct {
		holds      string
		wantStatus int
		want       []string
	}{
		"atoms comparing the IDs only, nothing found":                     {},
		"a function the data names comparing the IDs only, nothing found": {holds: "Held"},
		"a function the data names naming an ID, an ERROR saying why": {holds: "First", wantStatus: 1, want: []string{
			"symmetric-tells-ids-apart\tERROR\tSYMMETRIC is declared of types whose IDs this tells apart, so --symmetry would be unsound: ",
			"First tells the IDs apart",
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			checks := holdersChecks(t, tc.holds)

			// Execute
			status, spy := cli.RunSpied(t.Context(), command(), env, "", "-evaluator", evaluator, "-checks", checks, filepath.Join(dir, "holders.puml"))

			// Assert
			assertSymmetricFindings(t, status, spy.Stdout.String(), spy.Stderr.String(), tc.wantStatus, tc.want)
		})
	}
}

func TestCsdflintJudgesSymmetricWithChecksOnly(t *testing.T) {
	tests := map[string]struct {
		checks     bool
		path       string
		wantStatus int
		want       []string
	}{
		"of no glue on the PATH, a diagram recording no language, a WARN that it is not judged": {checks: true,
			path: filepath.Join("testdata", "holders", "nolanguage.puml"), want: []string{"symmetric-unjudged\tWARN\t"}},
		"without -checks, nothing of SYMMETRIC": {path: filepath.Join("testdata", "holders", "nolanguage.puml")},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: no glue on the PATH.
			var args []string
			if tc.checks {
				args = append(args, "-checks", holdersChecks(t, ""))
			}

			// Execute
			status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"PATH": ""}, "", append(args, tc.path)...)

			// Assert
			assertSymmetricFindings(t, status, spy.Stdout.String(), spy.Stderr.String(), tc.wantStatus, tc.want)
		})
	}
}

// assertSymmetricFindings asserts a run exited wantStatus, its stdout
// holding each of want, and no finding of SYMMETRIC when want is none.
func assertSymmetricFindings(t *testing.T, status int, stdout, stderr string, wantStatus int, want []string) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status %d, want %d; stdout: %s; stderr: %s", status, wantStatus, stdout, stderr)
	}
	if len(want) == 0 && strings.Contains(stdout, "symmetric-") {
		t.Errorf("want no finding of SYMMETRIC, got:\n%s", stdout)
	}
	for _, w := range want {
		if !strings.Contains(stdout, w) {
			t.Errorf("stdout lacks %q:\n%s", w, stdout)
		}
	}
}
