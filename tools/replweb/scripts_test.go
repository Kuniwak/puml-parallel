package replweb

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools/replweb/scriptload"
)

// RepoTsc is the tsc of the work tree, which npm ci installs.
func repoTsc(t *testing.T) []string {
	t.Helper()
	tsc, err := filepath.Abs("../../node_modules/.bin/tsc")
	if err != nil {
		t.Fatal(err)
	}
	return []string{tsc}
}

func TestScriptSourcesCompileToEveryScriptAPageRuns(t *testing.T) {
	scripts, err := scriptload.Tsc{Cmd: repoTsc(t), Sources: ScriptSources()}.Source()()
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range append([]string{"messages.js", "worker.js", "page.js"}, appScripts...) {
		if _, err := fs.Stat(scripts, name); err != nil {
			t.Errorf("no %s: %v", name, err)
		}
	}
	if _, err := KitOf(Engine{WasmGz: []byte("e"), Glue: []byte("g")}, scripts); err != nil {
		t.Errorf("no kit of the scripts: %v", err)
	}
}
