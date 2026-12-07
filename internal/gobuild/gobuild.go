// Package gobuild builds a Go command for a test to run: a glue's command
// (tools/csdfglue-go, tools/csdfglue-isabelle) or the model a tool writes.
package gobuild

import (
	"fmt"
	"os/exec"
)

// Build runs go build in dir, writing the command of the package pkg to
// out; its error carries what go build said.
func Build(dir, pkg, out string) error {
	cmd := exec.Command("go", "build", "-o", out, pkg)
	cmd.Dir = dir
	if said, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go build %s: %w\n%s", pkg, err, said)
	}
	return nil
}
