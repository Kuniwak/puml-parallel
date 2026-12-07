// Package clitest holds helpers for tests of code that runs commands.
package clitest

import (
	"os"
	"path/filepath"
	"testing"
)

// Script is the path of an executable shell script named name, running
// body, in a directory of its own that t removes.
func Script(t testing.TB, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
