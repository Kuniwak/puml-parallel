package proofmodel

import (
	"strconv"
	"strings"
)

// LeanCspProver is the repository of lean-csp-prover, which a refinement
// obligation is stated in.
const LeanCspProver = "https://github.com/Kuniwak/lean-csp-prover"

// Lakefile is the lakefile.toml of a package whose library is the
// directory it is in, of the modules roots: it requires Mathlib, which the
// base module imports, and lean-csp-prover too when csp is set, for a
// refinement obligation.
func Lakefile(roots []string, csp bool) string {
	var b strings.Builder
	b.WriteString("name = \"csdf_obligation\"\ndefaultTargets = [\"CsdfObligation\"]\n\n")
	b.WriteString("[[require]]\nname = \"mathlib\"\nscope = \"leanprover-community\"\n\n")
	if csp {
		b.WriteString("[[require]]\nname = \"lean-csp-prover\"\ngit = \"" + LeanCspProver + "\"\n\n")
	}
	quoted := make([]string, len(roots))
	for i, r := range roots {
		quoted[i] = strconv.Quote(r)
	}
	b.WriteString("[[lean_lib]]\nname = \"CsdfObligation\"\nroots = [" + strings.Join(quoted, ", ") + "]\n")
	return b.String()
}
