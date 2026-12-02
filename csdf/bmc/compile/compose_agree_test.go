package compile

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/tools/pipetest"
	"github.com/google/go-cmp/cmp"
)

// examplePUML is the diagram of the example as its author wrote it.
var examplePUML = filepath.Join(example, "printer_retry_go.puml")

// composed are the example's diagram JSON as pipelines of the composing
// tools print it, given the glue arguments glue, by name.
var composed = map[string]func(t *testing.T, glue ...string) string{
	"csdfpromote": func(t *testing.T, glue ...string) string {
		return pipetest.ExpandedJSON(t, examplePUML, "", glue...)
	},
	"csdfparallel then csdfpromote": func(t *testing.T, glue ...string) string {
		puml := pipetest.Pipe(t, pipetest.Parallel, append(glue, examplePUML), "")
		return pipetest.ExpandedJSON(t, "-", puml, glue...)
	},
}

// written is the path of a file named name holding data.
func written(t *testing.T, name, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTheExecutableFindsOfTheExampleComposedWithTheGoGlueWhatItFindsComposedWithBuiltins(t *testing.T) {
	for name, jsonOf := range composed {
		t.Run(name, func(t *testing.T) {
			// Setup
			builtins := written(t, "builtins.json", jsonOf(t))
			marked := jsonOf(t, "-evaluator-go")
			if !strings.Contains(marked, `"language":{"name":"go","version":"1"}`) || strings.Contains(marked, `"kind":"builtin"`) {
				t.Fatalf("composed with the Go glue, the diagram holds builtins or records no language:\n%s", marked)
			}
			markers := written(t, "markers.json", marked)
			builtinsExe, markersExe := executableOf(t, builtins), executableOf(t, markers)
			for reduced, flags := range reductionArgs {
				args := append([]string{"--json"}, flags...)
				want := verdictOf(t, exec.Command(builtinsExe, slices.Concat([]string{builtins}, args)...)).compacted(t)

				// Execute
				got := verdictOf(t, exec.Command(markersExe, slices.Concat([]string{markers}, args)...)).compacted(t)

				// Assert
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("%s: (-builtins +markers):\n%s", reduced, d)
				}
			}
		})
	}
}
