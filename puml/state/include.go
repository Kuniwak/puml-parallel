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

// MainFileIncluder reads an !include as FileIncluder(base) does, the
// !include lines of the diagram read as the file main relative to base, as
// those of a diagram read from standard input are, and those of an
// included file relative to that file.
func MainFileIncluder(main, base string) Includer {
	files := FileIncluder(base)
	return func(from, path string) (string, []byte, error) {
		if from == main {
			from = ""
		}
		return files(from, path)
	}
}
