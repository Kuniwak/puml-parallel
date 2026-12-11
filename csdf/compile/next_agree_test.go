package compile

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/google/go-cmp/cmp"
)

// candidate is one of what csdfirbmc next prints: the values of the fields
// and of the variables after the step.
type candidate struct {
	Params map[string]any `json:"params"`
	Values []any          `json:"values"`
}

// answer is what csdfirbmc next answers: its exit status and, on 0, the
// candidates, each as its canonical text (clause.CanonicalJSONValue, as
// csdfrepl compares a value with them), sorted, since neither the order
// of the candidates nor of the keys of an object is specified.
type answer struct {
	Status     int
	Candidates []string
}

// answerOf is what cmd answers, and the candidates it prints as they are.
func answerOf(t *testing.T, cmd *exec.Cmd) (answer, []candidate) {
	t.Helper()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return answer{Status: exit.ExitCode()}, nil
	}
	if err != nil {
		t.Fatalf("%v: %v", cmd.Args, err)
	}
	d := json.NewDecoder(bytes.NewReader(out))
	d.UseNumber()
	var got struct {
		Candidates []candidate `json:"candidates"`
	}
	if err := d.Decode(&got); err != nil {
		t.Fatalf("%v printed no candidates: %v\n%s", cmd.Args, err, out)
	}
	texts := make([]string, len(got.Candidates))
	for i, c := range got.Candidates {
		text, err := clause.CanonicalJSONValue(map[string]any{"params": c.Params, "values": c.Values})
		if err != nil {
			t.Fatal(err)
		}
		texts[i] = text
	}
	slices.Sort(texts)
	return answer{Candidates: texts}, got.Candidates
}

// runtimeState is the state sid holding values as csdfrepl prints it.
func runtimeState(t *testing.T, sid string, names []string, values []any) string {
	t.Helper()
	type named struct {
		Name  string `json:"name"`
		Value any    `json:"value"`
	}
	vs := make([]named, len(names))
	for i, n := range names {
		vs[i] = named{n, values[i]}
	}
	data, err := json.Marshal(map[string]any{"state_id": sid, "values": vs})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// nextQueries are the arguments of csdfirbmc next the agreement test asks
// with, by name: --initial, the bad inputs and, breadth first from the
// start state, every outgoing edge of each state the candidates csdfirbmc
// next gives lead to, until limit questions.
func nextQueries(t *testing.T, m *explore.Model, csdfbmcNext func(...string) *exec.Cmd, limit int) map[string][]string {
	t.Helper()
	idle := runtimeState(t, "idle", m.Vars("idle"), []any{4, 0, 0})
	queries := map[string][]string{
		"--initial":                           {"--initial"},
		"an edge past the last":               {"--state", idle, "--edge", "3"},
		"too many values":                     {"--state", runtimeState(t, "printing", m.Vars("idle"), []any{4, 0, 0}), "--edge", "0"},
		"too many values, past the last edge": {"--state", runtimeState(t, "idle", m.Vars("printing"), []any{4, 0, 0, 1, 0}), "--edge", "3"},
	}
	_, starts := answerOf(t, csdfbmcNext("--initial"))
	type at struct {
		sid    string
		values []any
	}
	var queue []at
	for _, c := range starts {
		queue = append(queue, at{"idle", c.Values})
	}
	seen := map[string]bool{}
	for len(queue) > 0 && len(queries) < limit {
		q := queue[0]
		queue = queue[1:]
		state := runtimeState(t, q.sid, m.Vars(q.sid), q.values)
		if seen[state] {
			continue
		}
		seen[state] = true
		for edge, dst := range m.OutDsts(q.sid) {
			args := []string{"--state", state, "--edge", strconv.Itoa(edge)}
			queries[state+" --edge "+strconv.Itoa(edge)] = args
			_, nexts := answerOf(t, csdfbmcNext(args...))
			for _, c := range nexts {
				queue = append(queue, at{dst, c.Values})
			}
		}
	}
	return queries
}

func TestTheExecutableAdmitsAtAValuePromptWhatCsdfbmcNextAdmitsOfTheExampleInPython(t *testing.T) {
	// Setup
	python := pythontest.Require(t)
	exe := exampleExecutable(t)
	checks := "examples/csdfirbmc/printer_retry_formal_checks.py"
	csdfbmcNext := func(args ...string) *exec.Cmd {
		py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc.next", "examples/csdfirbmc/printer_retry_formal.json", checks,
			"--evaluator-module", "csdfbmc.python_glue " + checks}, args...)...)
		py.Dir = "../.."
		return py
	}
	data, err := os.ReadFile(exampleDiagram)
	if err != nil {
		t.Fatal(err)
	}
	m, err := explore.Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	queries := nextQueries(t, m, csdfbmcNext, 45)

	for name, args := range queries {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Setup
			want, _ := answerOf(t, csdfbmcNext(args...))

			// Execute
			got, _ := answerOf(t, exec.Command(exe, append([]string{"next", exampleDiagram}, args...)...))

			// Assert
			t.Logf("status %d, %d candidates", want.Status, len(want.Candidates))
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-csdfbmc next +the executable):\n%s", d)
			}
		})
	}
}

// nextAgrees checks that the executable got answers of the diagram at
// gotDiagram, at the value prompts of the example reached from the start,
// what the executable of the example answers.
func nextAgrees(t *testing.T, got, gotDiagram string) {
	t.Helper()
	want := exampleExecutable(t)
	data, err := os.ReadFile(exampleDiagram)
	if err != nil {
		t.Fatal(err)
	}
	m, err := explore.Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	queries := nextQueries(t, m, func(args ...string) *exec.Cmd {
		return exec.Command(want, append([]string{"next", exampleDiagram}, args...)...)
	}, 30)
	for name, args := range queries {
		w, _ := answerOf(t, exec.Command(want, append([]string{"next", exampleDiagram}, args...)...))
		g, _ := answerOf(t, exec.Command(got, append([]string{"next", gotDiagram}, args...)...))
		if d := cmp.Diff(w, g); d != "" {
			t.Errorf("%s (-the example +got):\n%s", name, d)
		}
	}
}
