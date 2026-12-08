package outdir_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/outdir"
)

func TestNewOrEmpty(t *testing.T) {
	// Setup: a directory holding a file, and the file.
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(full, "x")

	tests := map[string]struct {
		dir     string
		wantErr string
	}{
		"a directory missing":   {dir: filepath.Join(t.TempDir(), "new")},
		"an empty directory":    {dir: t.TempDir()},
		"a directory not empty": {dir: full, wantErr: full + " is not empty; give a directory new or empty"},
		"a file":                {dir: file, wantErr: "give a directory new or empty"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := outdir.NewOrEmpty(tc.dir)

			// Assert
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("want nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("want an error saying %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestWriteFilesWritesEachFileUnderTheDirectoryByItsSlashSeparatedPath(t *testing.T) {
	// Setup
	dir := t.TempDir()
	files := map[string][]byte{"go.mod": []byte("module m\n"), "a/b/c.go": []byte("package b\n")}

	// Execute
	err := outdir.WriteFiles(dir, files)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for p, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s = %q, %v; want %q", p, got, err, want)
		}
	}
}
