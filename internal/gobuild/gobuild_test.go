package gobuild_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/gobuild"
)

func TestBuildWritesTheCommandOfAPackageOrSaysWhyItCannot(t *testing.T) {
	// Setup: a module whose main says hi, and one that does not compile.
	write := func(src string) string {
		dir := t.TempDir()
		for name, text := range map[string]string{"go.mod": "module m\n\ngo 1.21\n", "main.go": src} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	good := write("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Print(\"hi\") }\n")
	bad := write("package main\n\nfunc main() { undefined() }\n")
	out := filepath.Join(t.TempDir(), "cmd")

	// Execute
	goodErr := gobuild.Build(good, ".", out)
	badErr := gobuild.Build(bad, ".", filepath.Join(t.TempDir(), "cmd"))

	// Assert
	if goodErr != nil {
		t.Fatalf("got %v; want the command built", goodErr)
	}
	if said, err := exec.Command(out).Output(); err != nil || string(said) != "hi" {
		t.Errorf("the command built said %q, %v; want hi", said, err)
	}
	if badErr == nil || !strings.Contains(badErr.Error(), "undefined") {
		t.Errorf("got %v; want an error carrying go build's output", badErr)
	}

	// Teardown: nothing to undo; t's directories are removed.
}
