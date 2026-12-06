package engineload

import (
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

func sourceOf(name string) Source {
	return func() (web.Engine, error) { return web.Engine{Glue: []byte(name)}, nil }
}

func TestChoose(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.wasm")
	tests := map[string]struct {
		path string
		want string
	}{
		"the engine of the release":     {want: "release"},
		"the file over the release one": {path: missing, want: "file"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			engine, err := Choose(tt.path, sourceOf("release"))()

			// Assert
			got := string(engine.Glue)
			if err != nil {
				got = "file"
			}
			if got != tt.want {
				t.Errorf("chose %q, want %q", got, tt.want)
			}
		})
	}
}
