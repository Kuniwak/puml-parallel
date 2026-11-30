package explore_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v9/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v9/tools"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdfinclude/csdfincludecmd"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdfparse/csdfparsecmd"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdfpromote/csdfpromotecmd"
	"github.com/google/go-cmp/cmp"
)

// root is the repository root, where python3 -m finds csdfbmc.
const root = "../../.."

// example is a worked example of examples/bmc that needs no families: its
// diagram, its checks module, and the bound on the states.
type example struct {
	puml, checks string
	maxStates    int
}

var examples = map[string]example{
	"printer":         {puml: "examples/bmc/printer_formal.puml", checks: "examples/bmc/printer_formal_defs.py"},
	"printer_retry":   {puml: "examples/bmc/printer_retry_formal.puml", checks: "examples/bmc/printer_retry_formal_checks.py"},
	"client_server":   {puml: "examples/bmc/client_server_formal.puml", checks: "examples/bmc/client_server_formal_defs.py"},
	"vending_machine": {puml: "examples/bmc/vending_machine_formal.puml", checks: "examples/bmc/vending_machine_formal_defs.py"},
	// The vending machines with stock have more states than a test walks:
	// the bound cuts them where both walks must agree on the order too.
	"vending_stock":    {puml: "examples/bmc/vending_stock_formal.puml", checks: "examples/bmc/vending_stock_formal_defs.py", maxStates: 3000},
	"vending_stock_ja": {puml: "examples/bmc/vending_stock_ja_formal.puml", checks: "examples/bmc/vending_stock_ja_formal_defs.py", maxStates: 3000},
}

// bound is the bound on the states of the example.
func (ex example) bound() int {
	if ex.maxStates > 0 {
		return ex.maxStates
	}
	return explore.DefaultMaxStates
}

func python(t testing.TB) string {
	t.Helper()
	path, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	return path
}

// diagramJSON is what csdfparse | csdfinclude | csdfpromote -format json
// print of the diagram puml, a path from the repository root.
func diagramJSON(t testing.TB, puml string) []byte {
	t.Helper()
	tree := pipe(t, tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc()), []string{filepath.Join(root, puml)}, "")
	resolved := pipe(t, tools.NewCommandFunc(csdfincludecmd.NewParseOptionsFunc(), csdfincludecmd.NewMainFunc()), nil, tree)
	return []byte(pipe(t, tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()), []string{"-format", "json"}, resolved))
}

func pipe(t testing.TB, run func([]string, *cli.ProcInout) int, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	if exit := run(args, spy.New()); exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}

// sideProcess is csdfbmc.serve answering the atoms by the reference glue
// and the requests about the checks module checks.
func sideProcess(t testing.TB, checks string) *glue.Client {
	t.Helper()
	cmd := exec.Command(python(t), "-E", "-s", "-B", "-m", "csdfbmc.serve", "--checks", checks, "csdfbmc.python_glue", checks)
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	c, err := glue.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// found is a finding as both walks report it: the invariant broken, if
// any, the state, its values and ghosts as csdfbmc encodes them, and the
// trace.
type found struct {
	Invariant string
	State     string
	Values    string
	Ghosts    string
	Trace     []string
}

type outcome struct {
	States     int
	Truncated  bool
	Deadlocks  []found
	Violations []found
}

// pythonOutcome is what csdfbmc --json reports of the diagram.
func pythonOutcome(t *testing.T, diagram []byte, ex example) outcome {
	t.Helper()
	path := filepath.Join(t.TempDir(), "diagram.json")
	if err := os.WriteFile(path, diagram, 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"-E", "-s", "-B", "-m", "csdfbmc", path, ex.checks, "--evaluator-module", "csdfbmc.python_glue " + ex.checks, "--json",
		"--max-states", strconv.Itoa(ex.bound())}
	cmd := exec.Command(python(t), args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, _ := cmd.Output() // a finding exits nonzero
	var doc struct {
		States     int  `json:"states"`
		Truncated  bool `json:"truncated"`
		Deadlocks  []pyFinding
		Violations []pyFinding
	}
	d := json.NewDecoder(bytes.NewReader(out))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		t.Fatalf("csdfbmc printed no JSON: %v\n%s", err, stderr.String())
	}
	o := outcome{States: doc.States, Truncated: doc.Truncated}
	for _, f := range doc.Deadlocks {
		o.Deadlocks = append(o.Deadlocks, f.found(t))
	}
	for _, f := range doc.Violations {
		o.Violations = append(o.Violations, f.found(t))
	}
	return o
}

type pyFinding struct {
	Invariant string `json:"invariant"`
	At        struct {
		State  string                     `json:"state"`
		Values []any                      `json:"values"`
		Ghosts map[string]json.RawMessage `json:"ghosts"`
	} `json:"at"`
	Trace []string `json:"trace"`
}

func (f pyFinding) found(t *testing.T) found {
	return found{Invariant: f.Invariant, State: f.At.State, Values: canonical(t, f.At.Values), Ghosts: ghostsText(t, f.At.Ghosts), Trace: f.Trace}
}

// ghostsText is the ghosts by name as canonical JSON.
func ghostsText(t *testing.T, ghosts map[string]json.RawMessage) string {
	if len(ghosts) == 0 {
		return ""
	}
	m := map[string]any{}
	for k, raw := range ghosts {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		m[k] = v
	}
	return canonical(t, m)
}

func canonical(t *testing.T, v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// encoded is v as csdfbmc encodes it in its JSON (csdfbmc.values.encode).
func encoded(v *value.Value) any {
	switch v.Kind() {
	case value.KindNull:
		return nil
	case value.KindBool:
		return v.Truth()
	case value.KindInt, value.KindFloat:
		b, _ := value.ToWire(v)
		return json.Number(b)
	case value.KindString:
		return v.Str()
	case value.KindTuple, value.KindSet:
		out := []any{}
		for e := range v.Elems() {
			out = append(out, encoded(e))
		}
		return out
	case value.KindMap:
		out := map[string]any{}
		for k, x := range v.Entries() {
			key := k.String()
			if k.Kind() == value.KindString {
				key = k.Str()
			}
			out[key] = encoded(x)
		}
		return out
	}
	return v.String()
}

func goOutcome(t *testing.T, diagram []byte, ex example) outcome {
	t.Helper()
	m, err := explore.Load(diagram)
	if err != nil {
		t.Fatal(err)
	}
	side := sideProcess(t, ex.checks)
	checks, err := side.Checks()
	if err != nil {
		t.Fatal(err)
	}
	r, err := explore.Run(m, checks, explore.Cached(side), explore.Options{MaxStates: ex.bound()})
	if err != nil {
		t.Fatal(err)
	}
	o := outcome{States: r.States, Truncated: r.Truncated}
	convert := func(invariant string, f explore.Finding) found {
		values := make([]any, len(f.Values))
		for i, v := range f.Values {
			values[i] = encoded(v)
		}
		ghosts := ""
		if len(f.Ghosts) > 0 {
			m := map[string]any{}
			for i, g := range checks.Ghosts {
				m[g.Name] = encoded(f.Ghosts[i])
			}
			ghosts = canonical(t, m)
		}
		return found{Invariant: invariant, State: f.State, Values: canonical(t, values), Ghosts: ghosts, Trace: f.Trace}
	}
	for _, f := range r.Deadlocks {
		o.Deadlocks = append(o.Deadlocks, convert("", f))
	}
	for _, v := range r.Violations {
		o.Violations = append(o.Violations, convert(v.Invariant, v.Finding))
	}
	return o
}

func TestRunFindsWhatCsdfbmcFinds(t *testing.T) {
	for name, ex := range examples {
		t.Run(name, func(t *testing.T) {
			// Setup
			python(t)
			diagram := diagramJSON(t, ex.puml)
			want := pythonOutcome(t, diagram, ex)

			// Execute
			got := goOutcome(t, diagram, ex)

			// Assert
			t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-csdfbmc +explore):\n%s", d)
			}
		})
	}
}
