package engineload

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

func TestLoad(t *testing.T) {
	other := errors.New("broken")
	tests := map[string]struct {
		err  error
		said []string
	}{
		"an engine":                             {},
		"no go to build one, saying what to do": {err: ErrNoGo, said: []string{"-engine", "release"}},
		"another error, as it is":               {err: other, said: []string{"broken"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := func() (web.Engine, error) { return web.Engine{WasmGz: []byte("e")}, tt.err }

			// Execute
			_, err := Load(source)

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
