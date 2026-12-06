package csdftutorcmd

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
)

func TestScriptSourcesCompileToTheTutorialsScriptsAndTheAnimators(t *testing.T) {
	tsc, err := filepath.Abs("../../../node_modules/.bin/tsc")
	if err != nil {
		t.Fatal(err)
	}

	scripts, err := scriptload.Tsc{Cmd: []string{tsc}, Sources: ScriptSources()}.Source()()
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"tutorial.js", "tutorial_messages.js", "messages.js", "worker.js", "app.js"} {
		if _, err := fs.Stat(scripts, name); err != nil {
			t.Errorf("no %s: %v", name, err)
		}
	}
}
