package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
	"github.com/Kuniwak/puml-parallel/v14/internal/tsctest"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageload"
)

func TestRunWritesTheScriptsOfEachPageUnderTheDigestOfItsSources(t *testing.T) {
	// Setup
	out := t.TempDir()
	for _, name := range []string{".gitignore", "stale.js"} {
		if err := os.WriteFile(filepath.Join(out, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Execute
	err := run(out, tsctest.Cmd(t))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for name, page := range map[string]struct {
		sources []fs.FS
		scripts []string
	}{
		"a page":     {sources: pageload.PageSources(), scripts: web.ScriptNames()},
		"a tutorial": {sources: pageload.TutorialSources(), scripts: tutorial.ScriptNames()},
	} {
		digest, err := scriptload.SourcesDigest(page.sources...)
		if err != nil {
			t.Fatal(err)
		}
		for _, script := range page.scripts {
			if _, err := os.Stat(filepath.Join(out, digest, script)); err != nil {
				t.Errorf("%s: no %s: %v", name, script, err)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(out, "stale.js")); err == nil {
		t.Error("stale.js, written before, is still there")
	}
	if _, err := os.Stat(filepath.Join(out, ".gitignore")); err != nil {
		t.Errorf(".gitignore is gone: %v", err)
	}
}

func TestOptionsRefuseATscCmdNamingNoCommand(t *testing.T) {
	// Execute
	_, _, err := options([]string{"-tsc-cmd", " "})

	// Assert
	if err == nil {
		t.Error("want -tsc-cmd naming no command refused")
	}
}
