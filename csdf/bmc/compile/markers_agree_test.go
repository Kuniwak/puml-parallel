package compile

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/gomarkers"
	"github.com/google/go-cmp/cmp"
)

// withMarkers are the example's diagram with its builtins spelled as the
// Go glue's markers, by name: spelled by gomarkers.Marked, and written so
// by hand (examples/bmc/markers).
func withMarkers(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(exampleDiagram)
	if err != nil {
		t.Fatal(err)
	}
	marked, err := gomarkers.Marked(data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "marked.json")
	if err := os.WriteFile(path, marked, 0o644); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"marked": path, "written with markers": "../../../examples/bmc/markers/printer_retry_go.json"}
}

// executableOf is the executable of the example's definitions and checks
// module built of the diagram at path.
func executableOf(t *testing.T, path string) string {
	t.Helper()
	exe, err := builder(t, filepath.Join(cacheRoot, "shared")).Build(inputs(t, path, ""))
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

func TestTheExecutableFindsOfTheExampleWithMarkersWhatItFindsWithBuiltins(t *testing.T) {
	for spelled, path := range withMarkers(t) {
		exe := executableOf(t, path)
		for reduced, flags := range reductionArgs {
			args := append([]string{"--json"}, flags...)
			t.Run(spelled+" "+reduced, func(t *testing.T) {
				// Setup
				want := verdictOf(t, exec.Command(exampleExecutable(t), slices.Concat([]string{exampleDiagram}, args)...)).compacted(t)

				// Execute
				got := verdictOf(t, exec.Command(exe, slices.Concat([]string{path}, args)...)).compacted(t)

				// Assert
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-builtins +markers):\n%s", d)
				}
			})
		}
	}
}

func TestAnAtomCallingTheMarkerPackageCompilesToWhatItMeans(t *testing.T) {
	// Setup: the end edge's guard Eq($未回収損紙, Int(0)) written as an
	// atom that is no marker but calls one.
	data, err := os.ReadFile(exampleDiagram)
	if err != nil {
		t.Fatal(err)
	}
	old := `"function":"Eq($_0, Int(0))","holes":[0],"kind":"atom","pieces":["Eq(",", Int(0))"],"primed":[false],"text":["Eq(",", Int(0))"]`
	if strings.Count(string(data), old) != 1 {
		t.Fatal("the example's end edge changed")
	}
	calling := strings.Replace(string(data), old,
		`"function":"!csdfbuiltin.Ne($_0, Int(0))","holes":[0],"kind":"atom","pieces":["!csdfbuiltin.Ne(",", Int(0))"],"primed":[false],"text":["!csdfbuiltin.Ne(",", Int(0))"]`, 1)
	path := filepath.Join(t.TempDir(), "calling.json")
	if err := os.WriteFile(path, []byte(calling), 0o644); err != nil {
		t.Fatal(err)
	}
	want := verdictOf(t, exec.Command(exampleExecutable(t), exampleDiagram, "--json")).compacted(t)

	// Execute
	got := verdictOf(t, exec.Command(executableOf(t, path), path, "--json")).compacted(t)

	// Assert
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-Eq +!csdfbuiltin.Ne):\n%s", d)
	}
}

func TestTheExecutableAdmitsAtAValuePromptOfTheExampleWithMarkersWhatItAdmitsWithBuiltins(t *testing.T) {
	// Setup
	builtins := exampleExecutable(t)
	data, err := os.ReadFile(exampleDiagram)
	if err != nil {
		t.Fatal(err)
	}
	m, err := explore.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	queries := nextQueries(t, m, func(args ...string) *exec.Cmd {
		return exec.Command(builtins, append([]string{"next", exampleDiagram}, args...)...)
	}, 30)

	for spelled, path := range withMarkers(t) {
		exe := executableOf(t, path)
		for name, args := range queries {
			t.Run(spelled+" "+name, func(t *testing.T) {
				// Setup
				want, _ := answerOf(t, exec.Command(builtins, append([]string{"next", exampleDiagram}, args...)...))

				// Execute
				got, _ := answerOf(t, exec.Command(exe, append([]string{"next", path}, args...)...))

				// Assert
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-builtins +markers):\n%s", d)
				}
			})
		}
	}
}
