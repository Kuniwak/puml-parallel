package web

import (
	"io/fs"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/internal/tsctest"
)

func TestScriptSourcesCompileToEveryScriptAPageRuns(t *testing.T) {
	// Execute
	scripts, err := scriptload.Tsc{Cmd: tsctest.Cmd(t), Sources: []fs.FS{ScriptSources()}}.Source()()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range ScriptNames() {
		if _, err := fs.Stat(scripts, name); err != nil {
			t.Errorf("no %s: %v", name, err)
		}
	}
	if _, err := KitOf(Engine{WasmGz: []byte("e"), Glue: []byte("g")}, scripts); err != nil {
		t.Errorf("no kit of the scripts: %v", err)
	}
}
