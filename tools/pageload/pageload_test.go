package pageload

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

func TestLoadEngineWithoutGoNamesTheReleaseBinaryOfTheCommand(t *testing.T) {
	// Setup
	noGo := func() (web.Engine, error) { return web.Engine{}, engineload.ErrNoGo }

	// Execute
	_, err := LoadEngine("csdftutor", noGo)

	// Assert
	if msg := usererr.Message(err); !strings.Contains(msg, "release binary of csdftutor") {
		t.Errorf("message = %q, want one naming the release binary of csdftutor", msg)
	}
}

func TestLoadScriptsNamesTheTscOfTscCmdOnlyWhenItFailed(t *testing.T) {
	tests := map[string]struct {
		err      error
		namesTsc bool
	}{
		"the tsc failed":     {err: &scriptload.TscError{Cmd: []string{"tsc"}, Err: errors.New("exit status 2"), Output: "a.ts(1,7): error TS2322"}, namesTsc: true},
		"something else did": {err: errors.New("cannot read the cache"), namesTsc: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			failing := func() (fs.FS, error) { return nil, tc.err }

			// Execute
			_, err := LoadScripts(failing)

			// Assert
			msg := usererr.Message(err)
			if got := strings.Contains(msg, "-tsc-cmd"); got != tc.namesTsc {
				t.Errorf("message = %q, naming -tsc-cmd: %t, want %t", msg, got, tc.namesTsc)
			}
			if tc.namesTsc && !strings.Contains(msg, "TS2322") {
				t.Errorf("message = %q, want what the tsc wrote", msg)
			}
		})
	}
}

func TestCachesOfAUserWithNoCacheDirectoryKeepNothing(t *testing.T) {
	key := func() (string, error) { return "k", nil }
	tests := map[string]func(asked *int) error{
		"the engine": func(asked *int) error {
			engines, _ := Caches("csdfreplweb")
			_, err := engines(key, func() (web.Engine, error) { *asked++; return web.Engine{}, nil })()
			return err
		},
		"the scripts": func(asked *int) error {
			_, scripts := Caches("csdfreplweb")
			_, err := scripts(key, func() (fs.FS, error) { *asked++; return fstest.MapFS{}, nil })()
			return err
		},
	}
	for name, load := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: os.UserCacheDir has neither of these to go by.
			t.Setenv("HOME", "")
			t.Setenv("XDG_CACHE_HOME", "")
			t.Setenv("LocalAppData", "")
			asked := 0

			// Execute
			for range 2 {
				if err := load(&asked); err != nil {
					t.Fatal(err)
				}
			}

			// Assert
			if asked != 2 {
				t.Errorf("asked the source %d times, want 2", asked)
			}
		})
	}
}

func TestCachesKeepUnderTheUserCacheDirectoryOfTheTool(t *testing.T) {
	// Setup
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("LocalAppData", filepath.Join(home, "cache"))
	root, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	key := func() (string, error) { return "k", nil }
	engines, _ := Caches("csdftutor")

	// Execute
	_, err = engines(key, func() (web.Engine, error) { return web.Engine{WasmGz: []byte("w"), Glue: []byte("g")}, nil })()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "csdftutor", "k", "engine.wasm.gz")); err != nil {
		t.Errorf("the engine is not kept under the tool's directory: %v", err)
	}
}
