package pageload

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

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
		"the tsc failed":     {err: &scriptload.TscError{Cmd: []string{"tsc"}, Err: errors.New("exit status 2")}, namesTsc: true},
		"something else did": {err: errors.New("cannot read the cache"), namesTsc: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			failing := func() (fs.FS, error) { return nil, tc.err }

			// Execute
			_, err := LoadScripts(failing)

			// Assert
			if got := strings.Contains(err.Error(), "-tsc-cmd"); got != tc.namesTsc {
				t.Errorf("error = %q, naming -tsc-cmd: %t, want %t", err, got, tc.namesTsc)
			}
		})
	}
}
