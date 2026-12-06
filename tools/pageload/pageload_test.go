package pageload

import (
	"errors"
	"io/fs"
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
	// Setup: os.UserCacheDir has neither of these to go by.
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("LocalAppData", "")
	asked := 0
	counted := func() (fs.FS, error) { asked++; return fstest.MapFS{}, nil }
	key := func() (string, error) { return "k", nil }

	// Execute
	_, scripts := Caches()
	for range 2 {
		if _, err := scripts(key, counted)(); err != nil {
			t.Fatal(err)
		}
	}

	// Assert
	if asked != 2 {
		t.Errorf("asked the source %d times, want 2", asked)
	}
}

func TestEngineWithoutAWorkingDirectorySaysSo(t *testing.T) {
	// Setup
	noWd := func() (string, error) { return "", errors.New("getwd: no such file or directory") }

	// Execute
	_, err := engineIn("", noWd)()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "working directory") {
		t.Errorf("error = %v, want one about the working directory", err)
	}
}
