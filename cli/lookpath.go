package cli

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

// LookPath is the executable file named file in the first directory of the
// PATH of environ, as os.Environ gives one, that holds it: the command a
// process started in environ runs by that name. It fails with
// exec.ErrNotFound when none holds it, an environ without a PATH included.
func LookPath(environ []string, file string) (string, error) {
	for _, dir := range filepath.SplitList(EnvMapOf(environ)["PATH"]) {
		if dir == "" {
			continue
		}
		if path, err := exec.LookPath(filepath.Join(dir, file)); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("cli.LookPath: %s: %w", file, exec.ErrNotFound)
}
