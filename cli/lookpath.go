package cli

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

// LookPath is the executable file named file in the first directory of
// path, a PATH, that holds it, an absolute path. An empty or relative entry
// of path is passed over, as exec.LookPath refuses what it finds there, so
// what is found does not hang on the working directory; on Windows the
// extensions tried are those of the PATHEXT of the process. It fails with
// exec.ErrNotFound when no directory holds it.
func LookPath(path, file string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		if path, err := exec.LookPath(filepath.Join(dir, file)); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("cli.LookPath: %s: %w", file, exec.ErrNotFound)
}
