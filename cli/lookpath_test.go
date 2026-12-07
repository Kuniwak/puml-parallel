package cli_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

func TestLookPathFindsTheFileInTheFirstDirectoryOfThePathOfTheEnvironment(t *testing.T) {
	// Setup
	if runtime.GOOS == "windows" {
		t.Skip("the command here has no extension")
	}
	empty, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	for _, dir := range []string{first, second} {
		if err := os.WriteFile(filepath.Join(dir, "tool"), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	environ := []string{"PATH=" + filepath.Join(t.TempDir(), "gone"), "PATH=" + empty + string(filepath.ListSeparator) + first + string(filepath.ListSeparator) + second}

	// Execute
	got, err := cli.LookPath(environ, "tool")

	// Assert
	if err != nil || got != filepath.Join(first, "tool") {
		t.Errorf("LookPath() = %q, %v; want %q", got, err, filepath.Join(first, "tool"))
	}
}

func TestLookPathOfAnEnvironmentWithoutAPathFindsNothing(t *testing.T) {
	// Execute
	_, err := cli.LookPath(nil, "go")

	// Assert
	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("error = %v, want exec.ErrNotFound", err)
	}
}
