// Package outdir writes the files of a tool's -o directory: a directory
// new or empty, so that what is written into it is all it holds.
package outdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// NewOrEmpty refuses dir unless it does not exist or is an empty directory,
// so that what is written into it is all it holds.
func NewOrEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("%s: %w; give a directory new or empty", dir, err)
	case len(entries) > 0:
		return fmt.Errorf("%s is not empty; give a directory new or empty", dir)
	}
	return nil
}

// WriteFiles writes files, by their slash-separated paths, under dir,
// making the directories they are in.
func WriteFiles(dir string, files map[string][]byte) error {
	for p, bs := range files {
		f := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return fmt.Errorf("outdir.WriteFiles: %w", err)
		}
		if err := os.WriteFile(f, bs, 0o644); err != nil {
			return fmt.Errorf("outdir.WriteFiles: %w", err)
		}
	}
	return nil
}
