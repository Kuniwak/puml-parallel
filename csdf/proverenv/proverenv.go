// Package proverenv reads which provers a test environment requires, so that
// a test whose prover is missing fails instead of being skipped.
package proverenv

import (
	"os"
	"strings"
)

// Variable names the provers whose absence is a failure rather than a skip,
// as a comma-separated list of provers ("lean", "isabelle") and "all". CI sets
// it to whichever prover the job installs, so a job that lost its prover fails
// instead of reporting a pass having checked nothing.
const Variable = "CSDF_REQUIRE_PROVERS"

// Required reports whether Variable names prover, as Requires.
func Required(prover string) bool {
	return Requires(os.Getenv(Variable), prover)
}

// Requires reports whether list, a value of Variable, names prover, either
// directly or through "all".
func Requires(list, prover string) bool {
	for _, want := range strings.Split(list, ",") {
		switch strings.TrimSpace(want) {
		case prover, "all":
			return true
		}
	}
	return false
}
