package engineload

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/google/go-cmp/cmp"
)

func TestCachedGivesBackTheEngineItKept(t *testing.T) {
	// Setup
	dir := t.TempDir()
	key := func() (string, error) { return "v1.0.0", nil }
	built := web.Engine{WasmGz: []byte("gz"), Glue: []byte("glue")}
	if _, err := Cached(dir)(key, func() (web.Engine, error) { return built, nil })(); err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := Cached(dir)(key, func() (web.Engine, error) { return web.Engine{}, nil })()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(built, got); diff != "" {
		t.Errorf("the kept engine differs (-built +got):\n%s", diff)
	}
}
