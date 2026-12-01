package state

import (
	"os"
	"path/filepath"
)

// FileIncluder reads an !include from the file system: a path written in
// the diagram itself relative to base, and one written in an included file
// relative to the directory of that file.
func FileIncluder(base string) Includer {
	return func(from, path string) (string, []byte, error) {
		dir := base
		if from != "" {
			dir = filepath.Dir(from)
		}
		name := path
		if !filepath.IsAbs(path) {
			name = filepath.Join(dir, path)
		}
		src, err := os.ReadFile(name)
		return name, src, err
	}
}
