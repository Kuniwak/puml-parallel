package web

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/google/go-cmp/cmp"
)

func TestPythonOf(t *testing.T) {
	// Setup
	dir := t.TempDir()
	checks, defs := filepath.Join(dir, "checks.py"), filepath.Join(dir, "defs.py")
	for path, text := range map[string]string{checks: "TYPES = {}\n", defs: "X = 1\n"} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	module := "csdfbmc.python_glue " + defs + " " + filepath.Join(dir, "none.py")
	tests := map[string]struct {
		checker bmc.Checker
		want    *Python
	}{
		"a checker asking nothing": {},
		"the checks module and the files the glue's words name": {
			checker: bmc.Checker{Checks: checks, EvaluatorModule: module},
			want: &Python{URL: DefaultPyodide, Checker: bmc.Checker{Checks: checks, EvaluatorModule: module},
				Files: map[string][]byte{checks: []byte("TYPES = {}\n"), defs: []byte("X = 1\n")}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := PythonOf(tt.checker, DefaultPyodide)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
