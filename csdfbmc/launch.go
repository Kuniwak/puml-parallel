package csdfbmc

import (
	"fmt"
	"os"
	"os/exec"
)

// Interpreter is the python3 to run: named (a -python option), then
// $CSDFBMC_PYTHON, then the first python3 on the PATH. env reads the
// environment.
func Interpreter(named string, env func(string) string) (string, error) {
	if named == "" {
		named = env("CSDFBMC_PYTHON")
	}
	if named != "" {
		if _, err := os.Stat(named); err != nil {
			return "", fmt.Errorf("the interpreter %s cannot be used: %v", named, err)
		}
		return named, nil
	}
	path, err := exec.LookPath("python3")
	if err != nil {
		return "", fmt.Errorf("python3 is not on the PATH; install Python 3.11 or later, or name an interpreter with -python or $CSDFBMC_PYTHON")
	}
	return path, nil
}

// GoCommand is the go command that builds the Go glue: named (a -go
// option), then $CSDFBMC_GO, then the first go on the PATH, each looked up
// as exec.LookPath looks up a command. env reads the environment.
func GoCommand(named string, env func(string) string) (string, error) {
	if named == "" {
		named = env("CSDFBMC_GO")
	}
	if named == "" {
		named = "go"
	}
	path, err := exec.LookPath(named)
	if err != nil {
		return "", &GoNotFoundError{Command: named, Err: err}
	}
	return path, nil
}

// GoNotFoundError is a go command GoCommand cannot find: Command, as named
// by -go or $CSDFBMC_GO, or go of the PATH.
type GoNotFoundError struct {
	Command string
	Err     error
}

func (e *GoNotFoundError) Error() string {
	return fmt.Sprintf("the go command %s cannot be found (%v); install Go, or name a go command with -go or $CSDFBMC_GO", e.Command, e.Err)
}

func (e *GoNotFoundError) Unwrap() error { return e.Err }

// CacheRoot is where the sources are unpacked (Materialize): $CSDFBMC_CACHE,
// else the user cache directory, else a temporary directory.
func CacheRoot(env func(string) string) string {
	if root := env("CSDFBMC_CACHE"); root != "" {
		return root
	}
	if root, err := os.UserCacheDir(); err == nil {
		return root
	}
	return os.TempDir()
}
