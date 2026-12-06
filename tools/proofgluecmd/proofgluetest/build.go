// Package proofgluetest builds the proof glues for the tests of the tools
// that take one by -prover.
package proofgluetest

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Line is the command line of the proof glue of prover, csdfglue-PROVER,
// built into a directory of t's own, with args after it; without go on the
// PATH, t is skipped.
func Line(t testing.TB, prover string, args ...string) string {
	t.Helper()
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go, which builds the proof glue, is not on the PATH")
	}
	bin := filepath.Join(t.TempDir(), "csdfglue-"+prover)
	out, err := exec.Command(goCmd, "build", "-o", bin, "github.com/Kuniwak/puml-parallel/v14/tools/csdfglue-"+prover).CombinedOutput()
	if err != nil {
		t.Fatalf("go build csdfglue-%s: %v\n%s", prover, err, out)
	}
	line := bin
	for _, a := range args {
		line += " " + a
	}
	return line
}
