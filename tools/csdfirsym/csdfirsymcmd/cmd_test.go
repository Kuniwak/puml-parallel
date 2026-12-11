package csdfirsymcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// lampsChecks are the checks data of testdata/lamps.json, its lamps of
// the type L, symmetric when symmetric is.
func lampsChecks(symmetric bool) string {
	if symmetric {
		return `{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"]}`
	}
	return `{"csdf-checks": 2, "types": {"L": "Lamps"}}`
}

// lampsGlue is the directory of a csdfglue-go answering checks with the
// lamps of the type L, and nothing else.
func lampsGlue(t *testing.T) string {
	t.Helper()
	return clitest.ChecksGlue(t, "go", `{"types":{"L":{"values":["l0","l1","l2"]}},"ghosts":[],"invariants":[],"environment":{}}`)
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
		"the types without their glue": {args: []string{"-evaluator", "go=/nonexistent/csdfglue-go"}, checks: lampsChecks(true), wantStatus: 2,
			wantStderr: "whose values only their glue gives"},
		"a declaration refused, saying why": {checks: lampsChecks(false), wantStatus: 2,
			wantStderr: "--symmetry needs the checks module to declare SYMMETRIC"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the glue of the lamps alone on the PATH.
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
			status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), map[string]string{"PATH": lampsGlue(t)}, string(raw), args...)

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
// the type L symmetric, naming the invariant function holds, none for "".
func holdersChecks(holds string) string {
	data := `{"csdf-checks": 2, "types": {"L": "Holders"}, "symmetric": ["L"]`
	if holds != "" {
		data += `, "invariants": [{"name": "i", "holds": "` + holds + `"}]`
	}
	return data + "}"
}

func TestCsdfirsymAsksCsdfglueGoOfAtomsAndFunctionsReadingIDs(t *testing.T) {
	// Setup: csdfglue-go built, its go command and caches those of the test.
	goGlue := gluetest.Built(t, "csdfglue-go")
	dir := filepath.Join("testdata", "holders")
	raw, err := os.ReadFile(filepath.Join(dir, "holders.json"))
	if err != nil {
		t.Fatal(err)
	}
	env := gluetest.GoCommandEnv(t.TempDir())
	tests := map[string]struct {
		holds      string
		wantStatus int
		wantStdout string
		wantStderr string
	}{
		"atoms comparing the IDs only, annotated": {
			wantStdout: `"csdfirsym":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["h","l"],"fields":[],"maps":[]}}`},
		"a function the data names comparing the IDs only, annotated": {holds: "Held",
			wantStdout: `"csdfirsym":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["h","l"],"fields":[],"maps":[]}}`},
		"a function the data names naming an ID, refused saying why": {holds: "First", wantStatus: 2,
			wantStderr: "First tells the IDs apart: the constant 'l0' names one symmetric ID"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			checks := filepath.Join(t.TempDir(), "checks.json")
			if err := os.WriteFile(checks, []byte(holdersChecks(tc.holds)), 0o600); err != nil {
				t.Fatal(err)
			}

			// Execute
			status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), env, string(raw),
				"-evaluator", "go="+glue.ShellQuote(goGlue)+" "+glue.ShellQuote(filepath.Join(dir, "defs.go")), checks)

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
