package pageload_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/engineload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageload"
)

func TestEngine(t *testing.T) {
	other := errors.New("broken")
	tests := map[string]struct {
		err  error
		said []string
	}{
		"an engine": {},
		"no go to build one, saying what the tool takes instead": {err: engineload.ErrNoGo, said: []string{"release binary of csdftutor", "-engine"}},
		"another error, as it is":                                {err: other, said: []string{"broken"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := func() (web.Engine, error) { return web.Engine{WasmGz: []byte("e")}, tt.err }

			// Execute
			_, err := pageload.Engine("csdftutor", source)

			// Assert
			if (err != nil) != (tt.err != nil) || err != nil && !errors.Is(err, tt.err) {
				t.Fatalf("want an error wrapping %v, got %v", tt.err, err)
			}
			for _, word := range tt.said {
				if !strings.Contains(err.Error(), word) {
					t.Errorf("message %q; want %q said", err.Error(), word)
				}
			}
		})
	}
}

func TestScripts(t *testing.T) {
	other := errors.New("a.ts(1,7): error TS2322")
	tests := map[string]struct {
		err  error
		said []string
	}{
		"the scripts":                         {},
		"no tsc, saying what to do":           {err: scriptload.ErrNoTsc, said: []string{"-tsc-cmd", "TypeScript", "release"}},
		"a tsc that fails, naming it and why": {err: other, said: []string{"-tsc-cmd", "TS2322"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := func() (fs.FS, error) { return fstest.MapFS{}, tt.err }

			// Execute
			_, err := pageload.Scripts(source)

			// Assert
			if (err != nil) != (tt.err != nil) || err != nil && !errors.Is(err, tt.err) {
				t.Fatalf("want an error wrapping %v, got %v", tt.err, err)
			}
			for _, word := range tt.said {
				if !strings.Contains(err.Error(), word) {
					t.Errorf("message %q; want %q said", err.Error(), word)
				}
			}
		})
	}
}
