package compile

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

// candidate is one of what csdfbmc next prints: the values of the fields
// and of the variables after the step.
type candidate struct {
	Params map[string]any `json:"params"`
	Values []any          `json:"values"`
}

// candidatesOf are the candidates cmd prints, each as its canonical text
// (clause.CanonicalJSONValue, as csdfrepl compares a value with them),
// sorted: csdfbmc next does not say in what order it lists them.
func candidatesOf(t *testing.T, cmd *exec.Cmd) ([]string, []candidate) {
	t.Helper()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %v\n%s", cmd.Args, err, stderr.String())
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
	return texts, got.Candidates
}

// diagramVar is a variable of a state of a diagram as JSON.
type diagramVar struct {
	Name string `json:"name"`
}

// runtimeState is a state as csdfrepl prints it.
func runtimeState(t *testing.T, sid string, vars []diagramVar, values []any) string {
	t.Helper()
	type named struct {
		Name  string `json:"name"`
		Value any    `json:"value"`
	}
	vs := make([]named, len(vars))
	for i, v := range vars {
		vs[i] = named{v.Name, values[i]}
	}
	data, err := json.Marshal(map[string]any{"state_id": sid, "values": vs})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestTheExecutableAdmitsAtAValuePromptWhatCsdfbmcNextAdmitsOfTheExampleInPython(t *testing.T) {
	// Setup
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	exe := exampleExecutable(t)
	checks := "examples/bmc/printer_retry_formal_checks.py"
	csdfbmcNext := func(args ...string) *exec.Cmd {
		py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc.next", "examples/bmc/printer_retry_formal.json", checks,
			"--evaluator-module", "csdfbmc.python_glue " + checks}, args...)...)
		py.Dir = "../../.."
		return py
	}
	var d struct {
		Vars  map[string][]diagramVar `json:"vars"`
		Edges []struct {
			Src string `json:"src"`
		} `json:"edges"`
	}
	data, err := os.ReadFile(exampleDiagram)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	outEdges := func(sid string) int {
		n := 0
		for _, e := range d.Edges {
			if e.Src == sid {
				n++
			}
		}
		return n
	}
	type query struct {
		sid    string
		values []any
	}

	// Execute and assert: the start state, then the states the candidates
	// lead to, breadth first, every outgoing edge of each, until 40 questions.
	want, starts := candidatesOf(t, csdfbmcNext("--initial"))
	got, _ := candidatesOf(t, exec.Command(exe, "next", exampleDiagram, "--initial"))
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("--initial (-csdfbmc next +the executable):\n%s", d)
	}
	var queue []query
	for _, c := range starts {
		queue = append(queue, query{"idle", c.Values})
	}
	asked, seen := 0, map[string]bool{}
	for len(queue) > 0 && asked < 40 {
		q := queue[0]
		queue = queue[1:]
		state := runtimeState(t, q.sid, d.Vars[q.sid], q.values)
		if seen[state] {
			continue
		}
		seen[state] = true
		for edge := range outEdges(q.sid) {
			asked++
			n := strconv.Itoa(edge)
			want, nexts := candidatesOf(t, csdfbmcNext("--state", state, "--edge", n))
			got, _ := candidatesOf(t, exec.Command(exe, "next", exampleDiagram, "--state", state, "--edge", n))
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("--state %s --edge %s (-csdfbmc next +the executable):\n%s", state, n, d)
			}
			t.Logf("--state %s --edge %s: %d candidates", state, n, len(want))
			for _, c := range nexts {
				queue = append(queue, query{dstOf(t, data, q.sid, edge), c.Values})
			}
		}
	}
}

// dstOf is the destination of the edge-th outgoing edge of sid in the
// diagram data.
func dstOf(t *testing.T, data []byte, sid string, edge int) string {
	t.Helper()
	var d struct {
		Edges []struct {
			Src string `json:"src"`
			Dst string `json:"dst"`
		} `json:"edges"`
	}
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	for _, e := range d.Edges {
		if e.Src == sid {
			if edge == 0 {
				return e.Dst
			}
			edge--
		}
	}
	t.Fatalf("%s has no edge %d", sid, edge)
	return ""
}
