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
		want       string
	}{
		"atoms comparing the IDs only, nothing found":                     {},
		"a function the data names comparing the IDs only, nothing found": {holds: "Held"},
		"a function the data names naming an ID, an ERROR saying why": {holds: "First", wantStatus: 1,
			want: "symmetric-tells-ids-apart\tERROR\tSYMMETRIC is declared of types whose IDs this tells apart, so --symmetry would be unsound: "},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := cli.RunSpied(t.Context(), command(), env, "",
				"-evaluator", evaluator, "-checks", holdersChecks(t, tc.holds), filepath.Join(dir, "holders.puml"))

			// Assert
			stdout, stderr := spy.Stdout.String(), spy.Stderr.String()
			if status != tc.wantStatus {
				t.Fatalf("status %d, want %d; stdout: %s; stderr: %s", status, tc.wantStatus, stdout, stderr)
			}
			if tc.want == "" && strings.Contains(stdout, "symmetric-") {
				t.Errorf("want no finding of SYMMETRIC, got:\n%s", stdout)
			}
			if !strings.Contains(stdout, tc.want) || tc.want != "" && !strings.Contains(stdout, "First tells the IDs apart") {
				t.Errorf("stdout lacks %q:\n%s", tc.want, stdout)
			}
		})
	}
}

func TestCsdflintChecksWarnsOfSymmetricItCannotJudge(t *testing.T) {
	// Setup: no glue on the PATH, and a diagram recording no language.
	path := filepath.Join("testdata", "holders", "nolanguage.puml")

	// Execute
	status, spy := cli.RunSpied(t.Context(), command(), map[string]string{"PATH": ""}, "", "-checks", holdersChecks(t, ""), path)

	// Assert
	stdout := spy.Stdout.String()
	if status != 0 {
		t.Fatalf("status %d, want 0; stderr: %s", status, spy.Stderr.String())
	}
	if !strings.Contains(stdout, "symmetric-unjudged\tWARN\t") {
		t.Errorf("want a WARN that SYMMETRIC is not judged, got:\n%s", stdout)
	}
}

func TestCsdflintWithoutChecksJudgesNoSymmetric(t *testing.T) {
	// Execute
	_, spy := cli.RunSpied(t.Context(), command(), map[string]string{"PATH": ""}, "", filepath.Join("testdata", "holders", "holders.puml"))

	// Assert
	if strings.Contains(spy.Stdout.String(), "symmetric-") {
		t.Errorf("want no finding of SYMMETRIC without -checks, got:\n%s", spy.Stdout.String())
	}
}
