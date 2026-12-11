package gluelaunch_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// fakeGo is an executable file named go in a directory of its own.
func fakeGo(t *testing.T) string { return fakeCommand(t, "go") }

// fakeCommand is an executable file named name in a directory of its own.
func fakeCommand(t *testing.T, name string) string { return clitest.Script(t, name, "") }

// envOf is an environment of the variables vars and no other.
func envOf(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestGoCommandIsTheNamedOneThenCSDFBMC_GOThenTheGoOnThePATH(t *testing.T) {
	named, fromEnv, onPath := fakeGo(t), fakeGo(t), fakeGo(t)
	missing := filepath.Join(t.TempDir(), "nothing")
	cases := []struct {
		name, named, env, path string
		want                   string // the go found, or the go not found
		found                  bool
	}{
		{name: "named", named: named, env: fromEnv, path: filepath.Dir(onPath), want: named, found: true},
		{name: "$CSDFBMC_GO", env: fromEnv, path: filepath.Dir(onPath), want: fromEnv, found: true},
		{name: "the PATH", path: filepath.Dir(onPath), want: onPath, found: true},
		{name: "named, not found", named: missing, path: filepath.Dir(onPath), want: missing},
		{name: "on the PATH, not found", path: t.TempDir(), want: "go"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			t.Setenv("PATH", c.path)
			env := envOf(map[string]string{"CSDFBMC_GO": c.env})

			// Execute
			got, err := gluelaunch.GoCommand(c.named, env)

			// Assert
			if c.found {
				if err != nil || got != c.want {
					t.Errorf("GoCommand = %q, %v; want %q", got, err, c.want)
				}
				return
			}
			var notFound *gluelaunch.CommandNotFoundError
			if !errors.As(err, &notFound) || notFound.Command != c.want {
				t.Errorf("err = %v, want a CommandNotFoundError of %s", err, c.want)
			}
		})
	}
}

func TestInterpreterIsLookedUpAsTheGoCommandIs(t *testing.T) {
	onPath := fakeCommand(t, "python3.12")
	cases := []struct {
		name, named, env, path string
		want                   string // the interpreter found, or the one not found
		found                  bool
	}{
		{name: "named by its name on the PATH", named: "python3.12", path: filepath.Dir(onPath), want: onPath, found: true},
		{name: "$CSDFBMC_PYTHON by its name on the PATH", env: "python3.12", path: filepath.Dir(onPath), want: onPath, found: true},
		{name: "named, not found", named: "python9", path: filepath.Dir(onPath), want: "python9"},
		{name: "on the PATH, not found", path: t.TempDir(), want: "python3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			t.Setenv("PATH", c.path)
			env := envOf(map[string]string{"CSDFBMC_PYTHON": c.env})

			// Execute
			got, err := gluelaunch.Interpreter(c.named, env)

			// Assert
			if c.found {
				if err != nil || got != c.want {
					t.Errorf("Interpreter = %q, %v; want %q", got, err, c.want)
				}
				return
			}
			var notFound *gluelaunch.CommandNotFoundError
			if !errors.As(err, &notFound) || notFound.Command != c.want {
				t.Errorf("err = %v, want a CommandNotFoundError of %s", err, c.want)
			}
		})
	}
}

func TestGoCacheIsCsdfbmcGoUnderTheCacheRoot(t *testing.T) {
	// Setup
	env := func(k string) string { return map[string]string{"CSDFBMC_CACHE": "/c"}[k] }

	// Execute
	got, err := gluelaunch.GoCache(env)

	// Assert
	if err != nil || got != filepath.Join("/c", "csdfbmc-go") {
		t.Errorf("GoCache() = %q, want /c/csdfbmc-go", got)
	}
}

func TestCacheRootWithoutTheVariableOrAUserCacheDirectoryIsAnError(t *testing.T) {
	// Setup
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("LocalAppData", "")
	env := func(string) string { return "" }

	// Execute
	_, err := gluelaunch.CacheRoot(env, "CSDF_CACHE")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "$CSDF_CACHE") {
		t.Errorf("err = %v, want an error naming $CSDF_CACHE", err)
	}
}

func TestACommandChosenByAVariableAloneIsReportedWithoutAnOption(t *testing.T) {
	// Setup
	env := func(k string) string { return map[string]string{"CSDF_PYTHON": "/no/such/python3"}[k] }

	// Exercise
	_, err := gluelaunch.Command(gluelaunch.Choice{Variable: "CSDF_PYTHON", Default: "python3"}, env)

	// Verify
	if err == nil || !strings.HasSuffix(err.Error(), "install it, or name another with $CSDF_PYTHON") {
		t.Errorf("err = %v, want it to name $CSDF_PYTHON alone", err)
	}

	// Teardown: nothing to undo.
}

// LookPath reads no environment and names no option: a command not found
// is to be installed.
func TestLookPathAsksToInstallTheCommand(t *testing.T) {
	// Setup
	name := "csdf-no-such-command"

	// Execute
	_, err := gluelaunch.LookPath(name)

	// Assert
	if err == nil || !strings.HasSuffix(err.Error(), "; install it") {
		t.Errorf("err = %v, want it to end %q", err, "; install it")
	}

	// Teardown: nothing to undo.
}

func TestFoundIsThePathGiven(t *testing.T) {
	// Execute
	got, err := gluelaunch.Found("/some/glue")()

	// Assert
	if got != "/some/glue" || err != nil {
		t.Errorf("Found() = %q, %v; want /some/glue", got, err)
	}

	// Teardown: nothing to undo.
}

func TestOnPathLooksTheNameUpOnThePath(t *testing.T) {
	// Execute
	_, err := gluelaunch.OnPath("csdf-no-such-command")()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "csdf-no-such-command") {
		t.Errorf("err = %v, want csdf-no-such-command not found", err)
	}

	// Teardown: nothing to undo.
}
