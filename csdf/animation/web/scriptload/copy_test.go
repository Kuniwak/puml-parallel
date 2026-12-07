package scriptload

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCopyWritesTheScriptsIntoANewDirectory(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "scripts")
	scripts := fstest.MapFS{"page.js": {Data: []byte("page")}}

	// Execute
	err := Copy(scripts, dir)

	// Assert
	if b, rerr := os.ReadFile(filepath.Join(dir, "page.js")); err != nil || rerr != nil || string(b) != "page" {
		t.Errorf("Copy() = %v; page.js = %q, %v; want page", err, b, rerr)
	}
}

func TestCopyRefusesADirectoryAlreadyHoldingTheScripts(t *testing.T) {
	// Setup
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page.js"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	err := Copy(fstest.MapFS{"page.js": {Data: []byte("page")}}, dir)

	// Assert
	if err == nil {
		t.Error("Copy() = nil, want an error for the script already there")
	}
}
