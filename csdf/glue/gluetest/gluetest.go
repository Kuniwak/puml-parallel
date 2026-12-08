// Package gluetest gives tests a proof glue to run (proof_glue.py).
package gluetest

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

// ProofGlue is the command line of the test proof glue reading language,
// skipping t when python3 is not on the PATH.
func ProofGlue(t testing.TB, language string) string {
	t.Helper()
	pythontest.Require(t)
	_, file, _, _ := runtime.Caller(0)
	return "python3 -E -s -B " + filepath.Join(filepath.Dir(file), "proof_glue.py") + " " + language
}

// Defs are the files the glue ProofGlue gives answers defs with, for the
// prover language, as proof_glue.py's DEFS says.
func Defs(language string) map[string]string {
	return map[string]map[string]string{
		"isabelle": {"CsdfDefs.thy": "theory CsdfDefs imports Csdf_Value begin\nend\n"},
		"lean":     {"CsdfDefs.lean": "import CsdfValue\n"},
	}[language]
}
