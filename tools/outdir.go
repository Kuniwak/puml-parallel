package tools

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// NewOrEmpty refuses the -o directory dir unless it does not exist or is
// an empty directory, so that a tool writing files under it overwrites
// nothing.
func NewOrEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("-o %s: %w; give a directory new or empty", dir, err)
	case len(entries) > 0:
		return fmt.Errorf("-o %s is not empty; give a directory new or empty", dir)
	}
	return nil
}
