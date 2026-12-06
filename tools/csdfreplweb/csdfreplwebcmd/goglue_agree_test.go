package csdfreplwebcmd

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

// workerResult is what the host of the page's worker answers a run with.
type workerResult struct {
	Code   int    `json:"code"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// askWorker is what the page's worker, run in node on the go of the page's
// config, answers csdfirbmc next of diagram, the JSON the engine keeps,
// with each of queries (testdata/ask_worker.js).
func askWorker(t *testing.T, node string, config, diagram []byte, queries [][]string) []workerResult {
	t.Helper()
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	qs, err := json.Marshal(queries)
	if err != nil {
		t.Fatal(err)
	}
	workerJS, err := filepath.Abs("../../../csdf/animation/web/assets/worker.ts")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "testdata/ask_worker.js", write("config.json", config), write("diagram.json", diagram), write("queries.json", qs))
	cmd.Env = append(os.Environ(), "WORKER_JS="+workerJS)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	var results []workerResult
	if err := json.Unmarshal(out, &results); err != nil {
		t.Fatal(err)
	}
	return results
}

// answer is what csdfirbmc next answers: its exit status and, on 0, the
// candidates, each as its canonical text, sorted.
type answer struct {
	Status     int
	Candidates []string
}

// candidate is one of what csdfirbmc next prints.
type candidate struct {
	Params map[string]any `json:"params"`
	Values []any          `json:"values"`
}

// answerOf is the answer of stdout, printed with the exit status code, and
// the candidates it prints.
func answerOf(t *testing.T, code int, stdout []byte) (answer, []candidate) {
	t.Helper()
	if code != 0 {
		return answer{Status: code}, nil
	}
	d := json.NewDecoder(bytes.NewReader(stdout))
	d.UseNumber()
	var got struct {
		Candidates []candidate `json:"candidates"`
	}
	if err := d.Decode(&got); err != nil {
		t.Fatalf("no candidates: %v\n%s", err, stdout)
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

// pythonNext is csdfirbmc next in Python on the formal version of the
// example, asked args.
func pythonNext(t *testing.T, python string, args []string) (answer, []candidate) {
	t.Helper()
	checks := "examples/csdfirbmc/printer_retry_formal_checks.py"
	cmd := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc.next", "examples/csdfirbmc/printer_retry_formal.json", checks,
		"--evaluator-module", "csdfbmc.python_glue " + checks}, args...)...)
	cmd.Dir = "../../.."
	out, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		return answerOf(t, exit.ExitCode(), nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return answerOf(t, 0, out)
}

// stateArg is --state of the state sid holding values, as csdfrepl prints
// it.
func stateArg(t *testing.T, sid string, names []string, values []any) string {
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

// queries are the arguments next is asked with: --initial and, breadth
// first from the start state, every outgoing edge of each state Python's
// candidates lead to, until limit.
func queries(t *testing.T, python string, m *explore.Model, limit int) [][]string {
	t.Helper()
	out := [][]string{{"--initial"}}
	type at struct {
		sid    string
		values []any
	}
	var queue []at
	_, starts := pythonNext(t, python, out[0])
	for _, c := range starts {
		queue = append(queue, at{"idle", c.Values})
	}
	seen := map[string]bool{}
	for len(queue) > 0 && len(out) < limit {
		q := queue[0]
		queue = queue[1:]
		state := stateArg(t, q.sid, m.Vars(q.sid), q.values)
		if seen[state] {
			continue
		}
		seen[state] = true
		for edge, dst := range m.OutDsts(q.sid) {
			args := []string{"--state", state, "--edge", strconv.Itoa(edge)}
			out = append(out, args)
			_, nexts := pythonNext(t, python, args)
			for _, c := range nexts {
				queue = append(queue, at{dst, c.Values})
			}
		}
	}
	return out
}

func TestAPageOfTheGoGlueSuggestsWhatCsdfbmcNextSuggestsOfTheExampleInPython(t *testing.T) {
	// Setup
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on the PATH")
	}
	_, d, err := web.ReadPage(filepath.Join(printerRetryGo, "printer_retry_go.puml"), web.Lift)
	if err != nil {
		t.Fatal(err)
	}
	glue := GoGlueOptions{Defs: filepath.Join(printerRetryGo, "defs"), Module: filepath.Join(printerRetryGo, "checks.json"), Cache: t.TempDir()}
	page, err := GoGlueOf(glue, bmc.Checker{GoModule: glue.Module}, d, filepath.Join(printerRetryGo, "printer_retry_go.puml"), cli.NewProcInout())
	if err != nil {
		t.Fatal(err)
	}
	config, err := web.ConfigOf(web.Page{Go: page})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../../csdf/bmc/explore/testdata/printer_retry_formal.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := explore.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	qs := queries(t, python, m, 30)
	diagram, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	results := askWorker(t, node, config, diagram, qs)

	// Assert
	for i, args := range qs {
		want, _ := pythonNext(t, python, args)
		got, _ := answerOf(t, results[i].Code, []byte(results[i].Stdout))
		if d := cmp.Diff(want, got); d != "" {
			t.Errorf("%v (-csdfbmc next +the page's Go glue):\n%s\n%s", args, d, results[i].Stderr)
		}
	}
}

func TestGoGlueOfBuildsInTheEnvironmentOfTheTool(t *testing.T) {
	// Setup: a go command that writes $MARK to a file and fails.
	dir := t.TempDir()
	got := filepath.Join(dir, "mark")
	goCmd := filepath.Join(dir, "go")
	if err := os.WriteFile(goCmd, []byte("#!/bin/sh\nprintf '%s' \"$MARK\" > '"+got+"'\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, d, err := web.ReadPage(filepath.Join(printerRetryGo, "printer_retry_go.puml"), web.Lift)
	if err != nil {
		t.Fatal(err)
	}
	glue := GoGlueOptions{Defs: filepath.Join(printerRetryGo, "defs"), Module: filepath.Join(printerRetryGo, "checks.json"), Go: goCmd, Cache: t.TempDir()}
	spy := cli.SpyProcInout()
	spy.Env = map[string]string{"MARK": "of the tool"}

	// Execute
	_, err = GoGlueOf(glue, bmc.Checker{GoModule: glue.Module}, d, "printer_retry_go.puml", spy.New())

	// Assert
	mark, readErr := os.ReadFile(got)
	if err == nil || readErr != nil || string(mark) != "of the tool" {
		t.Errorf("err = %v, $MARK %q (%v); want an error and %q", err, mark, readErr, "of the tool")
	}
}
