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

	"github.com/Kuniwak/puml-parallel/v11/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/tools/replweb"
	"github.com/google/go-cmp/cmp"
)

// workerAsker runs, in Node, the worker of a page (worker.js) on the go of
// the page's config read from the file argv[2], keeps the diagram JSON of
// argv[3] in the checker as the engine keeps a session's, and asks it
// csdfbmc next with every list of arguments of the JSON file argv[4], after
// those of the page's checker (bmc.Checker.NextArgs), printing the
// results, each as the host answers it, as a JSON array, and the
// milliseconds each took.
const workerAsker = `
const fs = require("node:fs");
const [config, diagram, queries] = process.argv.slice(2).map((f) => fs.readFileSync(f, "utf8"));
require(process.env.WORKER_JS);
const scope = { loadURL: async () => {}, loadScript: async (text) => (0, eval)(text) };
scope.postMessage = ({ ok, error }) => {
  if (!ok) { console.error(error); process.exit(1); }
  const checker = globalThis.csdfreplChecker;
  checker.writeFile("/csdfrepl/diagram-1.json", diagram);
  const out = JSON.parse(queries).map((args) => {
    const started = performance.now();
    const result = JSON.parse(checker.run(["next", "/csdfrepl/diagram-1.json", ...args]));
    return { ...result, ms: performance.now() - started };
  });
  console.log(JSON.stringify(out));
  process.exit(0);
};
globalThis.CSDFREPL.serveWorker(scope);
scope.onmessage({ data: { id: 0, kind: "go", body: JSON.parse(config).go } });
`

// answer is what csdfbmc next answers: its exit status and, on 0, the
// candidates, each as its canonical text, sorted.
type answer struct {
	Status     int
	Candidates []string
}

// candidate is one of what csdfbmc next prints.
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

// pythonNext is csdfbmc next in Python on the formal version of the
// example, asked args.
func pythonNext(t *testing.T, python string, args []string) (answer, []candidate) {
	t.Helper()
	checks := "examples/bmc/printer_retry_formal_checks.py"
	cmd := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc.next", "examples/bmc/printer_retry_formal.json", checks,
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
	_, d, err := replweb.ReadPage(filepath.Join(printerRetryGo, "printer_retry_go.puml"))
	if err != nil {
		t.Fatal(err)
	}
	glue := GoGlueOptions{Defs: filepath.Join(printerRetryGo, "defs"), Module: filepath.Join(printerRetryGo, "module")}
	env := map[string]string{"CSDFBMC_CACHE": t.TempDir()}
	page, err := GoGlueOf(glue, bmc.Checker{Checks: glue.Module, Go: true}, d, filepath.Join(printerRetryGo, "printer_retry_go.puml"), func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	config, err := replweb.ConfigOf(replweb.Page{Go: page})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../../examples/bmc/printer_retry_formal.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := explore.Load(data)
	if err != nil {
		t.Fatal(err)
	}
	qs := queries(t, python, m, 30)
	dir := t.TempDir()
	write := func(name string, v any) string {
		bs, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, bs, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	diagram, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "ask.js")
	if err := os.WriteFile(script, []byte(workerAsker), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, script, write("config.json", json.RawMessage(config)), write("diagram.json", json.RawMessage(diagram)), write("queries.json", qs))
	workerJS, err := filepath.Abs("../../replweb/assets/worker.js")
	if err != nil {
		t.Fatal(err)
	}
	cmd.Env = append(os.Environ(), "WORKER_JS="+workerJS)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	out, err := cmd.Output()

	// Assert
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	var results []struct {
		Code   int     `json:"code"`
		Stdout string  `json:"stdout"`
		Stderr string  `json:"stderr"`
		Ms     float64 `json:"ms"`
	}
	if err := json.Unmarshal(out, &results); err != nil {
		t.Fatal(err)
	}
	for i, args := range qs {
		want, _ := pythonNext(t, python, args)
		got, _ := answerOf(t, results[i].Code, []byte(results[i].Stdout))
		t.Logf("%v: status %d, %d candidates, %.1f ms in WebAssembly", args, got.Status, len(got.Candidates), results[i].Ms)
		if d := cmp.Diff(want, got); d != "" {
			t.Errorf("%v (-csdfbmc next +the page's Go glue):\n%s\n%s", args, d, results[i].Stderr)
		}
	}
}
