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

// A command not found is reported naming what chose it: the option, the
// variable, or both.
func TestACommandNotFoundNamesWhatChoseIt(t *testing.T) {
	tests := map[string]struct {
		choice     gluelaunch.Choice
		env        map[string]string
		wantSuffix string
	}{
		"an option alone, as a glue chooses its own": {
			choice:     gluelaunch.Choice{Named: "/no/such/python3", Option: "--python"},
			wantSuffix: "install it, or name another with --python",
		},
		"a variable alone": {
			choice:     gluelaunch.Choice{Variable: "CSDF_PYTHON", Default: "python3"},
			env:        map[string]string{"CSDF_PYTHON": "/no/such/python3"},
			wantSuffix: "install it, or name another with $CSDF_PYTHON",
		},
		"an option and a variable": {
			choice:     gluelaunch.Choice{Named: "/no/such/python3", Option: "-python", Variable: "CSDF_PYTHON"},
			wantSuffix: "install it, or name another with -python or $CSDF_PYTHON",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := func(k string) string { return tt.env[k] }

			// Execute
			_, err := gluelaunch.Command(tt.choice, env)

			// Assert
			if err == nil || !strings.HasSuffix(err.Error(), tt.wantSuffix) {
				t.Errorf("err = %v, want it to end %q", err, tt.wantSuffix)
			}

			// Teardown: nothing to undo.
		})
	}
}

// LookPath reads no environment: the command named alone, reported naming
// the option.
func TestLookPathNamesTheOptionAlone(t *testing.T) {
	// Setup
	named := "/no/such/go"

	// Execute
	_, err := gluelaunch.LookPath(named, "--go")

	// Assert
	if err == nil || !strings.HasSuffix(err.Error(), "install it, or name another with --go") {
		t.Errorf("err = %v, want it to name --go alone", err)
	}

	// Teardown: nothing to undo.
}
