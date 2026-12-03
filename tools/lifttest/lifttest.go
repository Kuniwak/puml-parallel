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
' CSDF-LANGUAGE go 1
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
' CSDF-LANGUAGE python 1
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

// Check checks that run, given args of the path of a diagram, reads
// GoMarkers as it reads PythonMarkers lifted by the Python glue, and refuses
// PythonMarkers without a glue with exit 2, naming its language.
func Check(t *testing.T, cmd cli.CommandFunc, args func(path string) []string) {
	t.Helper()
	goPath, pyPath := Written(t, GoMarkers), Written(t, PythonMarkers)

	refused := run(cmd, args(pyPath))
	if refused.Exit != 2 || !strings.Contains(refused.Stderr, "records the language python 1") {
		t.Errorf("without a glue, want exit 2 naming python 1, got %d: %s", refused.Exit, refused.Stderr)
	}

	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	byGo := run(cmd, args(goPath))
	byPython := run(cmd, append(append([]string{}, PythonGlue...), args(pyPath)...))
	if byGo.Exit != byPython.Exit || unpathed(byGo.Stdout, goPath) != unpathed(byPython.Stdout, pyPath) {
		t.Errorf("the Go glue's markers and the Python glue's read apart:\n%+v\n%+v", byGo, byPython)
	}
	if strings.Contains(byGo.Stdout, "csdfbuiltin.") {
		t.Errorf("a marker is printed as text, not lifted:\n%s", byGo.Stdout)
	}
}

// unpathed is out with path replaced by a placeholder.
func unpathed(out, path string) string {
	return strings.ReplaceAll(out, path, "<diagram>")
}
