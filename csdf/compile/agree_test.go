package compile

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/google/go-cmp/cmp"
)

// verdict is what csdfirbmc --json says of the findings of a walk, as both
// the compiled executable and csdfirbmc print it.
type verdict struct {
	States       int       `json:"states"`
	Truncated    bool      `json:"truncated"`
	Deadlocks    []finding `json:"deadlocks"`
	BoundReached []finding `json:"bound_reached"`
	Violations   []finding `json:"violations"`
	LeftOut      []string  `json:"left_out"`
	Reductions   []string  `json:"reductions"`
	Stats        []stat    `json:"stats"`
}

// stat is what a walk took at an edge, as csdfirbmc --stats --json prints it.
type stat struct {
	Edge           string         `json:"edge"`
	Index          int            `json:"index"`
	Tried          int            `json:"tried"`
	Pruned         int            `json:"pruned"`
	PrunedBy       map[string]int `json:"pruned_by"`
	GuardEvaluated int            `json:"guard_evaluated"`
	GuardHeld      int            `json:"guard_held"`
	Checked        int            `json:"checked"`
	Successors     int            `json:"successors"`
	Ranged         []string       `json:"ranged"`
}

// lineOfAnEdge is where the stats name an edge was drawn. The example
// is written apart in Python and in Go, its edges in other files or on
// other lines of each, so the stats are compared without them.
var lineOfAnEdge = regexp.MustCompile(` \([^()]*:L\d+(, [^()]*:L\d+)*\):`)

// withoutLines is text with its lines of stats, those that begin with two
// spaces and name an edge, not saying where the edge is.
func withoutLines(text string) string {
	lines := strings.SplitAfter(text, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "  ") {
			lines[i] = lineOfAnEdge.ReplaceAllString(l, ":")
		}
	}
	return strings.Join(lines, "")
}

// unreduced is the walk of an example no reduction changes the walk of:
// walking it again with each reduction tells nothing new.
var unreduced = map[string][]string{"unreduced": nil}

// reductionArgs are the reductions the agreement tests take, by name,
// some with the counts of what each edge took.
var reductionArgs = map[string][]string{
	"unreduced":      nil,
	"cone":           {"--cone"},
	"por":            {"--por"},
	"cone por":       {"--cone", "--por"},
	"stats":          {"--stats"},
	"stats cone por": {"--stats", "--cone", "--por"},
}

type finding struct {
	Invariant string `json:"invariant"`
	Witness   string `json:"witness"`
	At        struct {
		State  string          `json:"state"`
		Values json.RawMessage `json:"values"`
		Ghosts json.RawMessage `json:"ghosts"`
	} `json:"at"`
	Trace []string `json:"trace"`
}

func verdictOf(t *testing.T, cmd *exec.Cmd) verdict {
	t.Helper()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, _ := cmd.Output() // a finding exits 1
	var v verdict
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("%s printed no JSON: %v\n%s", cmd.Path, err, stderr.String())
	}
	return v
}

// compact is raw without the spaces between its tokens.
func compact(t *testing.T, raw json.RawMessage) string {
	var b bytes.Buffer
	if len(raw) > 0 {
		if err := json.Compact(&b, raw); err != nil {
			t.Fatal(err)
		}
	}
	return b.String()
}

func (v verdict) compacted(t *testing.T) verdict {
	for i := range v.Stats {
		v.Stats[i].Edge = strings.TrimSuffix(lineOfAnEdge.ReplaceAllString(v.Stats[i].Edge+":", ":"), ":")
	}
	for _, fs := range [][]finding{v.Deadlocks, v.BoundReached, v.Violations} {
		for i := range fs {
			fs[i].At.Values = json.RawMessage(compact(t, fs[i].At.Values))
			fs[i].At.Ghosts = json.RawMessage(compact(t, fs[i].At.Ghosts))
		}
	}
	return v
}

// vendingMachine is the executable of the Go representation of
// examples/csdfswitch/vending_machine.puml, with its definitions and checks
// module, and its diagram as csdfswitch and csdfpromote print it.
func vendingMachine(t *testing.T) (exe, diagram string) {
	t.Helper()
	dir := filepath.Join("..", "..", "examples", "csdfswitch")
	diagram = filepath.Join(dir, "vending_machine.go.json")
	in := Inputs{Defs: filepath.Join(dir, "go", "defs"), Module: filepath.Join(dir, "go", "module")}
	var err error
	if in.Diagram, err = os.ReadFile(diagram); err != nil {
		t.Fatal(err)
	}
	if exe, err = builder(t, filepath.Join(cacheRoot, "vending_machine")).Build(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	return exe, diagram
}

// builtExample is the executable of the example of testdata/name, written
// in its file source, and its diagram.
func builtExample(t *testing.T, name string) (exe, diagram string) {
	t.Helper()
	return builtExampleOf(t, name, "module")
}

// builtExampleOf is builtExample of the checks module or the checks data
// checks, of the example's directory.
func builtExampleOf(t *testing.T, name, checks string) (exe, diagram string) {
	t.Helper()
	dir := filepath.Join("testdata", name)
	diagram = filepath.Join(dir, "diagram.json")
	in := Inputs{Defs: filepath.Join(dir, "defs"), Module: filepath.Join(dir, checks)}
	var err error
	if in.Diagram, err = os.ReadFile(diagram); err != nil {
		t.Fatal(err)
	}
	if exe, err = builder(t, filepath.Join(cacheRoot, name)).Build(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	return exe, diagram
}

func TestTheExecutableFindsWhatCsdfbmcFindsOfTheExamplesInPython(t *testing.T) {
	// Each example in the Go glue, with the diagram, the checks and the
	// DEFS of the example in Python (a checks module is its own DEFS):
	// printer_retry_go, and the examples of input functions of
	// csdf/bmc/explore/testdata and examples/csdfirbmc in testdata, prios
	// enumerating a type for a field (TypeValues) of its checks data, and
	// the vending machine of examples/csdfswitch with its twin
	// vending_stock_formal.
	examples := map[string]struct {
		build                 func(t *testing.T) (exe, diagram string)
		diagram, checks, defs string
		bound                 []string
		reductions            map[string][]string
	}{
		"printer_retry": {func(t *testing.T) (string, string) { return exampleExecutable(t), exampleDiagram },
			"examples/csdfirbmc/printer_retry_formal.json", "examples/csdfirbmc/printer_retry_formal_checks.py", "examples/csdfirbmc/printer_retry_formal_checks.py", nil, unreduced},
		"lanes": {func(t *testing.T) (string, string) { return builtExample(t, "lanes") },
			"csdf/bmc/explore/testdata/LANES.json", "csdf/bmc/explore/testdata/lanes/lanes_checks.py", "csdf/bmc/explore/testdata/lanes/lanes_checks.py", nil, unreduced},
		"prios": {func(t *testing.T) (string, string) { return builtExampleOf(t, "prios", "checks.json") },
			"csdf/bmc/explore/testdata/PRIOS.json", "csdf/bmc/explore/testdata/prios/prios_checks.json", "csdf/bmc/explore/testdata/prios/prios_defs.py", nil, unreduced},
		"promoted": {func(t *testing.T) (string, string) { return builtExample(t, "promoted") },
			"csdf/bmc/explore/testdata/INPUTS.json", "csdf/bmc/explore/testdata/inputs/checks.py", "csdf/bmc/explore/testdata/inputs/checks.py", nil, reductionArgs},
		"candidates": {func(t *testing.T) (string, string) { return builtExample(t, "candidates") },
			"csdf/bmc/explore/testdata/CANDIDATES.json", "csdf/bmc/explore/testdata/candidates/checks.py", "csdf/bmc/explore/testdata/candidates/checks.py", nil, unreduced},
		"vending_machine": {vendingMachine,
			// Its ghosts grow without end: the bound cuts the walk where
			// both must agree on the order too.
			"csdf/bmc/explore/testdata/vending_stock_formal.json", "examples/csdfirbmc/vending_stock_formal_defs.py", "examples/csdfirbmc/vending_stock_formal_defs.py",
			[]string{"--max-states", "3000"}, unreduced},
	}
	for example, ex := range examples {
		for name, flags := range ex.reductions {
			flags := append(slices.Clone(ex.bound), flags...)
			t.Run(example+" "+name, func(t *testing.T) {
				t.Parallel()
				// Setup
				python := pythontest.Require(t)
				exe, diagram := ex.build(t)
				py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc", ex.diagram, ex.checks,
					"--evaluator-module", "csdfbmc.python_glue " + ex.defs, "--json"}, flags...)...)
				py.Dir = "../.."
				want := verdictOf(t, py).compacted(t)

				// Execute
				got := verdictOf(t, exec.Command(exe, append([]string{diagram, "--json"}, flags...)...)).compacted(t)

				// Assert
				t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}

// supportedLines are the lines of csdfirbmc's text the executable prints:
// every line but those saying why a deadlock is stuck.
func supportedLines(text string) string {
	var out []string
	for _, l := range strings.SplitAfter(text, "\n") {
		if !strings.HasPrefix(l, "  stuck: ") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "")
}

func TestTheExecutablePrintsWhatCsdfbmcPrintsOfTheExampleInPython(t *testing.T) {
	// No reduction changes the walk of printer_retry; the counts of
	// --stats change what is printed.
	printed := map[string][]string{"unreduced": nil, "stats": {"--stats"}}
	for name, shown := range map[string][]string{"by shape": nil, "every finding": {"--all"}} {
		for reduced, flags := range printed {
			args := append(slices.Clone(shown), flags...)
			t.Run(name+" "+reduced, func(t *testing.T) {
				t.Parallel()
				// Setup
				python := pythontest.Require(t)
				exe := exampleExecutable(t)
				checks := "examples/csdfirbmc/printer_retry_formal_checks.py"
				py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc", "examples/csdfirbmc/printer_retry_formal.json", checks,
					"--evaluator-module", "csdfbmc.python_glue " + checks}, args...)...)
				py.Dir = "../.."
				want, _ := py.Output() // a finding exits 1

				// Execute
				got, _ := exec.Command(exe, append([]string{exampleDiagram}, args...)...).Output()

				// Assert
				if d := cmp.Diff(withoutLines(supportedLines(string(want))), withoutLines(string(got))); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}

// symmetryArgs are the reductions with symmetry the agreement tests take
// of an example that declares SYMMETRIC, by name.
var symmetryArgs = map[string][]string{
	"unreduced":         nil,
	"symmetry":          {"--symmetry"},
	"cone por symmetry": {"--cone", "--por", "--symmetry"},
}

// members is the executable of testdata/members, built once for every
// test that runs it.
var members struct {
	once sync.Once
	exe  string
	err  error
}

func membersExecutable(t testing.TB) string {
	t.Helper()
	b := builder(t, filepath.Join(cacheRoot, "members"))
	members.once.Do(func() {
		members.exe, members.err = buildOnce(t.Context(), b, "testdata/members/diagram.json", "testdata/members/module")
	})
	if members.err != nil {
		t.Fatal(members.err)
	}
	return members.exe
}

func TestTheExecutableFindsWhatCsdfbmcFindsWithSymmetry(t *testing.T) {
	for name, flags := range symmetryArgs {
		for shown, all := range map[string][]string{"by shape": nil, "every finding": {"--all"}} {
			t.Run(name+" "+shown, func(t *testing.T) {
				t.Parallel()
				// Setup
				python := pythontest.Require(t)
				exe := membersExecutable(t)
				checks := "csdf/bmc/explore/testdata/promote/members_checks.py"
				args := slices.Concat(flags, all)
				csdfirbmc := func(more ...string) *exec.Cmd {
					cmd := exec.Command(python, slices.Concat([]string{"-E", "-s", "-B", "-m", "csdfbmc", "csdf/bmc/explore/testdata/MEMBERS.json", checks,
						"--evaluator-module", "csdfbmc.python_glue " + checks}, args, more)...)
					cmd.Dir = "../.."
					return cmd
				}
				want := verdictOf(t, csdfirbmc("--json")).compacted(t)
				wantText, _ := csdfirbmc().Output() // a finding exits 1

				// Execute
				got := verdictOf(t, exec.Command(exe, slices.Concat([]string{"testdata/members/diagram.json", "--json"}, args)...)).compacted(t)
				gotText, _ := exec.Command(exe, slices.Concat([]string{"testdata/members/diagram.json"}, args)...).Output()

				// Assert
				t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
				if d := cmp.Diff(supportedLines(string(wantText)), string(gotText)); d != "" {
					t.Errorf("text (-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}

// spareDir is a diagram whose atom takes the min of a count a definition
// computes of an ID, and whose function of the environment, given by a
// body, reads the whole map of instances, in Go (diagram.json, defs/, module/) and in Python
// (diagram_python.json, defs.py, checks.py).
const spareDir = "testdata/spare"

func TestSymmetryFindsWhatTheUnreducedWalkFindsOfACountADefinitionComputes(t *testing.T) {
	// Setup
	python := pythontest.Require(t)
	diagram := filepath.Join(spareDir, "diagram.json")
	data, err := os.ReadFile(diagram)
	if err != nil {
		t.Fatal(err)
	}
	exe, err := builder(t, filepath.Join(cacheRoot, "spare")).Build(t.Context(), Inputs{Diagram: data,
		Defs: filepath.Join(spareDir, "defs"), Module: filepath.Join(spareDir, "module")})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("csdf/compile", spareDir)
	csdfirbmc := func(more ...string) *exec.Cmd {
		cmd := exec.Command(python, slices.Concat([]string{"-E", "-s", "-B", "-m", "csdfbmc", filepath.Join(dir, "diagram_python.json"),
			filepath.Join(dir, "checks.py"), "--evaluator-module", "csdfbmc.python_glue " + filepath.Join(dir, "defs.py"), "--json"}, more)...)
		cmd.Dir = "../.."
		return cmd
	}
	findings := func(v verdict) verdict {
		v.States, v.Reductions = 0, nil
		return v.compacted(t)
	}

	// Execute
	walks := map[string]verdict{
		"Go unreduced":     verdictOf(t, exec.Command(exe, diagram, "--json")),
		"Go symmetry":      verdictOf(t, exec.Command(exe, diagram, "--json", "--symmetry")),
		"Python unreduced": verdictOf(t, csdfirbmc()),
		"Python symmetry":  verdictOf(t, csdfirbmc("--symmetry")),
	}

	// Assert
	want := findings(walks["Go unreduced"])
	for name, v := range walks {
		if strings.HasSuffix(name, "symmetry") && !slices.Equal(v.Reductions, []string{"symmetry"}) {
			t.Errorf("%s was reduced by %v", name, v.Reductions)
		}
		if d := cmp.Diff(want, findings(v)); d != "" {
			t.Errorf("(-Go unreduced +%s):\n%s", name, d)
		}
	}
}
