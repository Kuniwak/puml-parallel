// Package tsctest gives the tests that compile TypeScript the tsc of the
// work tree, which npm ci installs: without it they fail rather than skip,
// for the scripts of a page are not built without it either.
package tsctest

import (
	"os"
	"path/filepath"
	"testing"
)

// Cmd is the command line of the tsc of the work tree holding the working
// directory: node_modules/.bin/tsc beside its go.mod.
func Cmd(t *testing.T) []string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return []string{filepath.Join(dir, "node_modules", ".bin", "tsc")}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("tsctest.Cmd: no go.mod above the working directory")
		}
		dir = parent
	}
}
