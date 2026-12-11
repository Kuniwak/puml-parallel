package gluelaunch

import (
	"errors"
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Interpreter is the python3 to run: named (a -python option), then
// $CSDFBMC_PYTHON, then python3, looked up as Command looks them up. env
// reads the environment.
func Interpreter(named string, env func(string) string) (string, error) {
	return Command(Choice{Named: named, Option: "-python", Variable: "CSDFBMC_PYTHON", Default: "python3"}, env)
}

// GoCommand is the go command that builds the Go glue: named (a -go
// option), then $CSDFBMC_GO, then go, looked up as Command looks them up.
// env reads the environment.
func GoCommand(named string, env func(string) string) (string, error) {
	return Command(Choice{Named: named, Option: "-go", Variable: "CSDFBMC_GO", Default: "go"}, env)
}

// Choice is how a user chooses a command a tool runs: Named by the
// option Option, else by the environment variable Variable, else Default.
type Choice struct {
	Named, Option, Variable, Default string
}

// Command is the command c chooses, a path or a name exec.LookPath finds
// on the PATH, or a CommandNotFoundError. env reads the environment.
func Command(c Choice, env func(string) string) (string, error) {
	named := c.Named
	if named == "" {
		named = env(c.Variable)
	}
	if named == "" {
		named = c.Default
	}
	path, err := LookPath(named)
	var notFound *CommandNotFoundError
	if errors.As(err, &notFound) {
		notFound.Option, notFound.Variable = c.Option, c.Variable
	}
	return path, err
}

// LookPath is the command name found on the PATH, as a glue finds what it
// runs, no option nor variable choosing another; or a CommandNotFoundError.
func LookPath(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", &CommandNotFoundError{Command: name, Err: err}
	}
	return path, nil
}

// Find finds a command a glue runs, its path or a CommandNotFoundError.
type Find func() (string, error)

// OnPath is the Find of the command name on the PATH (LookPath).
func OnPath(name string) Find {
	return func() (string, error) { return LookPath(name) }
}

// Found is the Find of the command at path, looking up nothing.
func Found(path string) Find {
	return func() (string, error) { return path, nil }
}

// CommandNotFoundError is a command Command cannot find: Command, as
// named by Option or Variable, or by default.
type CommandNotFoundError struct {
	Command, Option, Variable string
	Err                       error
}

func (e *CommandNotFoundError) Error() string {
	var by []string
	if e.Option != "" {
		by = append(by, e.Option)
	}
	if e.Variable != "" {
		by = append(by, "$"+e.Variable)
	}
	if len(by) == 0 {
		return fmt.Sprintf("the command %s cannot be found (%v); install it", e.Command, e.Err)
	}
	return fmt.Sprintf("the command %s cannot be found (%v); install it, or name another with %s", e.Command, e.Err, strings.Join(by, " or "))
}

func (e *CommandNotFoundError) Unwrap() error { return e.Err }

// CacheRoot is where the sources are unpacked (Materialize): $variable,
// else the user cache directory; with neither, an error.
func CacheRoot(env func(string) string, variable string) (string, error) {
	if root := env(variable); root != "" {
		return root, nil
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no directory to cache in (%v); name one with $%s", err, variable)
	}
	return root, nil
}

// GoCache is where the Go glue is kept built (compile.Builder.Cache), by
// csdfbmc go and csdfreplweb alike: csdfbmc-go under CacheRoot.
func GoCache(env func(string) string) (string, error) {
	root, err := CacheRoot(env, "CSDFBMC_CACHE")
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "csdfbmc-go"), nil
}

// ModuleCommand is the command running module of the package, unpacked
// under root (Materialize), with python and args (ModuleArgs).
func ModuleCommand(python, root, module string, args ...string) (*exec.Cmd, error) {
	dir, err := csdfbmc.Materialize(root)
	if err != nil {
		return nil, err
	}
	return exec.Command(python, csdfbmc.ModuleArgs(dir, module, args...)...), nil
}
