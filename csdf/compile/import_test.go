package compile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
)

func TestBuildRefusesAnImportOfAModuleNotInTheBuild(t *testing.T) {
	tests := map[string]struct {
		path string
	}{
		"a third-party module":                           {path: "github.com/google/go-cmp/cmp"},
		"a package of the checker's module not embedded": {path: pumlparallel.ModulePath + "/tools"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			defs := t.TempDir()
			src := "package defs\n\nimport _ \"" + tc.path + "\"\n"
			if err := os.WriteFile(filepath.Join(defs, "defs.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			b := Builder{Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Target: Native}
			in := inputs(t, exampleDiagram, "")
			in.Defs = defs

			// Execute
			_, err := b.Build(t.Context(), in)

			// Assert
			var ie *ImportError
			if !errors.As(err, &ie) || ie.Path != tc.path || ie.Line != 3 || filepath.Base(ie.File) != "defs.go" {
				t.Errorf("err = %v, want an ImportError of %s at defs.go:3", err, tc.path)
			}
		})
	}
}
