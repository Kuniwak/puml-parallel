// Package pythontest finds python3 for a test that runs it.
package pythontest

import (
	"os/exec"
	"testing"
)

// Require is the path of python3 on the PATH, t being skipped without it.
func Require(t testing.TB) string {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	return python
}

// Must is the path of python3 on the PATH, t failing without it: for a
// check its environment requires, which must not skip silently.
func Must(t testing.TB) string {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3 is not on the PATH")
	}
	return python
}
