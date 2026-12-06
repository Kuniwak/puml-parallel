// Package gluetest gives tests a proof glue to run (proof_glue.py).
package gluetest

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// ProofGlue is the command line of the test proof glue reading language,
// skipping t when python3 is not on the PATH.
func ProofGlue(t testing.TB, language string) string {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	_, file, _, _ := runtime.Caller(0)
	return "python3 -E -s -B " + filepath.Join(filepath.Dir(file), "proof_glue.py") + " " + language
}

// Defs are the files the glue ProofGlue gives answers defs with, for the
// prover language, as proof_glue.py's DEFS says.
func Defs(language string) map[string]string {
	return map[string]map[string]string{
		"isabelle": {"Test_Defs.thy": "theory Test_Defs imports Csdf_Value begin\nend\n"},
		"lean":     {"TestDefs.lean": "import CsdfValue\n"},
	}[language]
}
