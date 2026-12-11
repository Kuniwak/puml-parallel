package gluelaunch

import (
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"os"
	"os/exec"
	"path/filepath"
)

// Interpreter is the python3 to run: named (a -python option), then
// $CSDF_PYTHON, then python3, looked up as Command looks them up. env
// reads the environment.
func Interpreter(named string, env func(string) string) (string, error) {
	return Command(Choice{Named: named, Option: "-python", Variable: "CSDF_PYTHON", Default: "python3"}, env)
}

// GoCommand is the go command that builds the Go glue: named (a -go
// option), then $CSDF_GO, then go, looked up as Command looks them up.
// env reads the environment.
func GoCommand(named string, env func(string) string) (string, error) {
	return Command(Choice{Named: named, Option: "-go", Variable: "CSDF_GO", Default: "go"}, env)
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
	path, err := exec.LookPath(named)
	if err != nil {
		return "", &CommandNotFoundError{Command: named, Option: c.Option, Variable: c.Variable, Err: err}
	}
	return path, nil
}

// CommandNotFoundError is a command Command cannot find: Command, as
// named by Option or Variable, or by default.
type CommandNotFoundError struct {
	Command, Option, Variable string
	Err                       error
}

func (e *CommandNotFoundError) Error() string {
	if e.Option == "" {
		return fmt.Sprintf("the command %s cannot be found (%v); install it, or name another with $%s", e.Command, e.Err, e.Variable)
	}
	return fmt.Sprintf("the command %s cannot be found (%v); install it, or name another with %s or $%s", e.Command, e.Err, e.Option, e.Variable)
}

func (e *CommandNotFoundError) Unwrap() error { return e.Err }

// CacheVariable is the environment variable naming the root of every
// cache of the tools and the glues (CacheRoot).
const CacheVariable = "CSDF_CACHE"

// CacheRoot is where the sources are unpacked (Materialize) and the Go glue
// kept built (GoCache): $CSDF_CACHE (CacheVariable), else the user cache
// directory; with neither, an error.
func CacheRoot(env func(string) string) (string, error) {
	if root := env(CacheVariable); root != "" {
		return root, nil
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no directory to cache in (%v); name one with $%s", err, CacheVariable)
	}
	return root, nil
}

// GoCache is where the Go glue is kept built (compile.Builder.Cache), by
// csdfbmc go and csdfreplweb alike: csdfbmc-go under CacheRoot.
func GoCache(env func(string) string) (string, error) {
	root, err := CacheRoot(env)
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
