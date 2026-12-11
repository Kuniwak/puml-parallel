// Package lifttest checks that a tool reading constructs lifts the markers
// of the diagrams it reads (docs/NO_BUILTIN_SYNTAX.md, Tools).
package lifttest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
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
' CSDF-POST-MODE predicate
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
' CSDF-POST-MODE predicate
@enduml
`

// goClauses are the clauses GoMarkers writes, the start edge's post first,
// each written in PythonMarkers as the same index of pythonClauses.
var (
	goClauses     = []string{"csdfbuiltin.Eq($n', csdfbuiltin.Int(0))", "csdfbuiltin.Ne($n, csdfbuiltin.Int(2))", "csdfbuiltin.Eq($n', $n)"}
	pythonClauses = []string{"csdfbuiltin.eq($n', 0)", "csdfbuiltin.ne($n, 2)", "csdfbuiltin.eq($n', $n)"}
)

// pythonGlue are the arguments naming the Python glue built into env's
// PATH (gluetest.BuildGlues).
func pythonGlue(env map[string]string) []string {
	return []string{"-evaluator", gluetest.Evaluator(env, "python")}
}

// Run is what run prints and exits with given args.
type Run struct {
	Exit           int
	Stdout, Stderr string
}

// run is what run prints and exits with given args in the environment env.
func run(ctx context.Context, run cli.CommandFunc, env map[string]string, args []string) Run {
	spy := cli.SpyProcInout()
	spy.Env = env
	exit := run(args, spy.New(ctx))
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
// diagram and, reading GoMarkers, glueEnv, the environment whose PATH
// holds csdfglue-go (gluetest.BuildGlues), refuses PythonMarkers without a glue with exit 2, naming its
// language (refusesWithoutGlue); reads GoMarkers as it reads PythonMarkers
// lifted by the Python glue (goEqualsPython); and prints no marker of
// GoMarkers as text (noMarkerText).
func Check(t *testing.T, cmd cli.CommandFunc, glueEnv map[string]string, args func(path string) []string) {
	t.Helper()
	t.Run("refusesWithoutGlue", func(t *testing.T) { refusesWithoutGlue(t, cmd, args) })
	t.Run("goEqualsPython", func(t *testing.T) {
		readsAlike(t, cmd, glueEnv, args, func(out string) string { return out })
	})
	t.Run("noMarkerText", func(t *testing.T) {
		// Setup
		path := Written(t, GoMarkers)

		// Execute
		got := run(t.Context(), cmd, glueEnv, args(path))

		// Assert
		if strings.Contains(got.Stdout, "csdfbuiltin.") {
			t.Errorf("a marker is printed as text, not lifted:\n%s", got.Stdout)
		}
	})
}

// CheckDisplayed checks, as subtests of t, that cmd, a tool displaying the
// clauses it reads, given args of the path of a diagram and, reading
// GoMarkers, glueEnv, the environment whose PATH holds csdfglue-go
// (gluetest.BuildGlues), refuses
// PythonMarkers without a glue with exit 2, naming its language
// (refusesWithoutGlue), and shows GoMarkers as it shows PythonMarkers lifted
// by the Python glue but for the clauses, each written as its diagram
// writes it, the start edge's post among them (docs/NO_BUILTIN_SYNTAX.md,
// Display) (spelledAsWritten).
func CheckDisplayed(t *testing.T, cmd cli.CommandFunc, glueEnv map[string]string, args func(path string) []string) {
	t.Helper()
	t.Run("refusesWithoutGlue", func(t *testing.T) { refusesWithoutGlue(t, cmd, args) })
	t.Run("spelledAsWritten", func(t *testing.T) {
		byGo, byPython := readsAlike(t, cmd, glueEnv, args, asPython)
		if !strings.Contains(byGo.Stdout, goClauses[0]) || !strings.Contains(byPython.Stdout, pythonClauses[0]) {
			t.Errorf("want the start edge's post shown as each diagram writes it:\n%+v\n%+v", byGo, byPython)
		}
	})
}

// readsAlike checks that cmd shows GoMarkers, read in glueEnv, its output
// written by normalize, as it shows PythonMarkers lifted by the Python glue, and is
// what cmd shows of each; it skips t when python3 is not on the PATH.
func readsAlike(t *testing.T, cmd cli.CommandFunc, glueEnv map[string]string, args func(path string) []string, normalize func(string) string) (byGo, byPython Run) {
	t.Helper()
	// Setup
	pythontest.Require(t)
	goPath, pyPath := Written(t, GoMarkers), Written(t, PythonMarkers)

	// Execute
	byGo = run(t.Context(), cmd, glueEnv, args(goPath))
	byPython = run(t.Context(), cmd, nil, append(gluetest.EvaluatorArgs(glueEnv, "python"), args(pyPath)...))

	// Assert
	if byGo.Exit != byPython.Exit || normalize(unpathed(byGo.Stdout, goPath)) != unpathed(byPython.Stdout, pyPath) {
		t.Errorf("the Go glue's markers and the Python glue's read apart:\n%+v\n%+v", byGo, byPython)
	}
	return byGo, byPython
}

// asPython is out with each clause of GoMarkers written as PythonMarkers
// writes it.
func asPython(out string) string {
	for i, c := range goClauses {
		out = strings.ReplaceAll(out, c, pythonClauses[i])
	}
	return out
}

// refusesWithoutGlue checks that cmd refuses PythonMarkers without a glue
// with exit 2, naming its language.
func refusesWithoutGlue(t *testing.T, cmd cli.CommandFunc, args func(path string) []string) {
	// Setup
	path := Written(t, PythonMarkers)

	// Execute
	got := run(t.Context(), cmd, nil, args(path))

	// Assert
	if got.Exit != 2 || !strings.Contains(got.Stderr, "records the language python 2") {
		t.Errorf("want exit 2 naming python 2, got %d: %s", got.Exit, got.Stderr)
	}
}

// unpathed is out with path replaced by a placeholder.
func unpathed(out, path string) string {
	return strings.ReplaceAll(out, path, "<diagram>")
}
