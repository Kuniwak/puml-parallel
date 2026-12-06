// Package lifttest checks that a tool reading constructs lifts the markers
// of the diagrams it reads (docs/NO_BUILTIN_SYNTAX.md, Tools).
package lifttest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

// GoMarkers is a diagram whose clauses are the Go glue's markers.
const GoMarkers = `@startuml
' CSDF-LANGUAGE go 2
state "Idle" as idle
idle : n ; Small
state "Busy" as busy
busy : n ; Small
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
idle --> busy : start ; csdfbuiltin.Ne($n, csdfbuiltin.Int(2)) ; csdfbuiltin.Eq($n', $n)
busy --> idle : stop ; ; csdfbuiltin.Eq($n', $n)
@enduml
`

// PythonMarkers is GoMarkers with its clauses the Python glue's markers.
const PythonMarkers = `@startuml
' CSDF-LANGUAGE python 2
state "Idle" as idle
idle : n ; Small
state "Busy" as busy
busy : n ; Small
[*] --> idle : csdfbuiltin.eq($n', 0)
idle --> busy : start ; csdfbuiltin.ne($n, 2) ; csdfbuiltin.eq($n', $n)
busy --> idle : stop ; ; csdfbuiltin.eq($n', $n)
@enduml
`

// PythonGlue are the arguments naming the Python glue.
var PythonGlue = []string{"-evaluator-module", "csdfbmc.python_glue"}

// Run is what run prints and exits with given args.
type Run struct {
	Exit           int
	Stdout, Stderr string
}

func run(run cli.CommandFunc, args []string) Run {
	spy := cli.SpyProcInout()
	exit := run(args, spy.New())
	return Run{Exit: exit, Stdout: spy.Stdout.String(), Stderr: spy.Stderr.String()}
}

// Written is the path of a file in a temporary directory of t holding
// source.
func Written(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "diagram.puml")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Check checks, as subtests of t, that cmd, given args of the path of a
// diagram, refuses PythonMarkers without a glue with exit 2, naming its
// language (refusesWithoutGlue); reads GoMarkers as it reads PythonMarkers
// lifted by the Python glue (goEqualsPython); and prints no marker of
// GoMarkers as text (noMarkerText).
func Check(t *testing.T, cmd cli.CommandFunc, args func(path string) []string) {
	t.Helper()
	t.Run("refusesWithoutGlue", func(t *testing.T) { refusesWithoutGlue(t, cmd, args) })
	t.Run("goEqualsPython", func(t *testing.T) {
		// Setup
		if _, err := exec.LookPath("python3"); err != nil {
			t.Skip("python3 is not on the PATH")
		}
		goPath, pyPath := Written(t, GoMarkers), Written(t, PythonMarkers)

		// Execute
		byGo := run(cmd, args(goPath))
		byPython := run(cmd, append(append([]string{}, PythonGlue...), args(pyPath)...))

		// Assert
		if byGo.Exit != byPython.Exit || unpathed(byGo.Stdout, goPath) != unpathed(byPython.Stdout, pyPath) {
			t.Errorf("the Go glue's markers and the Python glue's read apart:\n%+v\n%+v", byGo, byPython)
		}
	})
	t.Run("noMarkerText", func(t *testing.T) {
		// Setup
		path := Written(t, GoMarkers)

		// Execute
		got := run(cmd, args(path))

		// Assert
		if strings.Contains(got.Stdout, "csdfbuiltin.") {
			t.Errorf("a marker is printed as text, not lifted:\n%s", got.Stdout)
		}
	})
}

// refusesWithoutGlue checks that cmd refuses PythonMarkers without a glue
// with exit 2, naming its language.
func refusesWithoutGlue(t *testing.T, cmd cli.CommandFunc, args func(path string) []string) {
	// Setup
	path := Written(t, PythonMarkers)

	// Execute
	got := run(cmd, args(path))

	// Assert
	if got.Exit != 2 || !strings.Contains(got.Stderr, "records the language python 2") {
		t.Errorf("want exit 2 naming python 2, got %d: %s", got.Exit, got.Stderr)
	}
}

// unpathed is out with path replaced by a placeholder.
func unpathed(out, path string) string {
	return strings.ReplaceAll(out, path, "<diagram>")
}
