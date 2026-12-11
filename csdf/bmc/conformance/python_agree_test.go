package conformance

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/google/go-cmp/cmp"
)

// verdict is what a JSON report says of the findings of a walk, as both
// an emitted model and csdfbmc print it.
type verdict struct {
	States       int       `json:"states"`
	Truncated    bool      `json:"truncated"`
	Deadlocks    []finding `json:"deadlocks"`
	BoundReached []finding `json:"bound_reached"`
	Violations   []finding `json:"violations"`
	Stats        []stat    `json:"stats"`
}

// stat is an edge the stats name, by its place among the diagram's edges:
// the counts are left out, since an emitted model draws and tests the
// values csdfbmc's planner solves and prunes.
type stat struct {
	Edge  string `json:"edge"`
	Index int    `json:"index"`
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

// lineOfAnEdge is where the stats name an edge was drawn: the example is
// written apart in Python and in Go, its edges on other lines of each.
var lineOfAnEdge = regexp.MustCompile(` \([^()]*:L\d+(, [^()]*:L\d+)*\):`)

// verdictOf is the verdict cmd prints, a finding exiting 1, its values
// compacted and its edges named without where they were drawn; with
// valuesDropped, the values of the states are left out, as a pass
// removing variables changes their columns.
func verdictOf(t *testing.T, cmd *exec.Cmd, valuesDropped bool) verdict {
	t.Helper()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, _ := cmd.Output()
	var v verdict
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("%v printed no JSON: %v\n%s", cmd.Args, err, stderr.String())
	}
	for i := range v.Stats {
		v.Stats[i].Edge = strings.TrimSuffix(lineOfAnEdge.ReplaceAllString(v.Stats[i].Edge+":", ":"), ":")
	}
	slices.SortFunc(v.Stats, func(a, b stat) int { return a.Index - b.Index })
	for _, fs := range [][]finding{v.Deadlocks, v.BoundReached, v.Violations} {
		for i := range fs {
			fs[i].At.Values = compacted(t, fs[i].At.Values)
			fs[i].At.Ghosts = compacted(t, fs[i].At.Ghosts)
			if valuesDropped {
				fs[i].At.Values = nil
			}
		}
	}
	return v
}

// compacted is raw written again, the keys of each object sorted: the
// order of a record's fields is not specified.
func compacted(t *testing.T, raw json.RawMessage) json.RawMessage {
	t.Helper()
	if len(raw) == 0 {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// caseIn is the case of the directory dir: its diagram, its checks data
// and its DEFS in Go under go/.
func caseIn(t *testing.T, dir string) testCase {
	t.Helper()
	c := testCase{name: filepath.Base(dir), dir: dir}
	var err error
	if c.diagram, err = os.ReadFile(filepath.Join(dir, "diagram.json")); err != nil {
		t.Fatal(err)
	}
	if c.checks, err = os.ReadFile(filepath.Join(dir, "checks.json")); err != nil {
		t.Fatal(err)
	}
	return c
}

// passed is c with its diagram annotated by the passes the reductions of
// flags read, csdfircone for --cone, csdfirpor for --por and csdfirsym
// for --symmetry, and the options the driver takes of flags.
func passed(t *testing.T, c testCase, flags []string) (testCase, []string) {
	t.Helper()
	var args []string
	for _, f := range flags {
		var err error
		switch f {
		case "--cone":
			c.diagram, err = explore.Coned(bytes.NewReader(c.diagram), readsOf(t, c))
		case "--por":
			c.diagram, err = explore.Independence(bytes.NewReader(c.diagram), readsOf(t, c))
			args = append(args, f)
		case "--symmetry":
			var d *core.Diagram
			if d, err = core.ReadDiagram(bytes.NewReader(c.diagram)); err == nil {
				c.diagram, err = explore.SymmetryAnnotated(c.diagram, d, declared(t, c))
			}
			args = append(args, f)
		default:
			args = append(args, f)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return c, args
}

// declared is the checks of c with the values its DEFS give its types,
// which the groups of a symmetry are of; its environment, which no
// symmetry reads, left out.
func declared(t *testing.T, c testCase) protocol.Checks {
	t.Helper()
	d, err := checks.ReadData(bytes.NewReader(c.checks))
	if err != nil {
		t.Fatal(err)
	}
	d.Environment = nil
	g, err := inProcess(t, d, valuesOf(t, c)).Checks.Glue()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// inPython is an example as csdfbmc walks it: the diagram, the checks
// module and the DEFS, each a path from the root of the repository.
type inPython struct{ diagram, checks, defs string }

// csdfbmc is the command running csdfbmc on p with args.
func (p inPython) csdfbmc(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	python := pythontest.Require(t)
	cmd := exec.Command(python, slices.Concat([]string{"-E", "-s", "-B", "-m", "csdfbmc", p.diagram, p.checks,
		"--evaluator-module", "csdfbmc.python_glue " + p.defs}, args)...)
	cmd.Dir = filepath.Join("..", "..", "..")
	return cmd
}

// reductionArgs are the reductions an example is walked with, by name.
var reductionArgs = map[string][]string{
	"unreduced":      nil,
	"cone":           {"--cone"},
	"por":            {"--por"},
	"cone por":       {"--cone", "--por"},
	"stats":          {"--stats"},
	"stats cone por": {"--stats", "--cone", "--por"},
}

// symmetryArgs are the reductions with symmetry an example declaring
// SYMMETRIC is walked with, by name.
var symmetryArgs = map[string][]string{
	"unreduced":         nil,
	"symmetry":          {"--symmetry"},
	"cone por symmetry": {"--cone", "--por", "--symmetry"},
}

// unreduced is the walk of an example no reduction is asked of.
var unreduced = map[string][]string{"unreduced": nil}

// examples are the examples written in Go, each a case directory, with
// its twin in Python, the bound both walk to and the reductions. members,
// spare and promoted promote a family whose instances hold variables,
// which the emitted model puts at a state and reads the fields of.
var examples = map[string]struct {
	dir        string
	python     inPython
	bound      []string
	reductions map[string][]string
}{
	"printer_retry": {"testdata/printer_retry",
		inPython{"examples/csdfirbmc/printer_retry_formal.json", "examples/csdfirbmc/printer_retry_formal_checks.py", "examples/csdfirbmc/printer_retry_formal_checks.py"}, nil, reductionArgs},
	"lanes": {"testdata/lanes",
		inPython{"csdf/bmc/explore/testdata/LANES.json", "csdf/bmc/explore/testdata/lanes/lanes_checks.py", "csdf/bmc/explore/testdata/lanes/lanes_checks.py"}, nil, unreduced},
	"prios": {"testdata/prios",
		inPython{"csdf/bmc/explore/testdata/PRIOS.json", "csdf/bmc/explore/testdata/prios/prios_checks.json", "csdf/bmc/explore/testdata/prios/prios_defs.py"}, nil, unreduced},
	"candidates": {"testdata/candidates",
		inPython{"csdf/bmc/explore/testdata/CANDIDATES.json", "csdf/bmc/explore/testdata/candidates/checks.py", "csdf/bmc/explore/testdata/candidates/checks.py"}, nil, unreduced},
	// Its ghosts grow without end: the bound cuts the walk where both
	// must agree on the order too.
	"vending_machine": {"agreement/vending_machine",
		inPython{"csdf/bmc/explore/testdata/vending_stock_formal.json", "examples/csdfirbmc/vending_stock_formal_defs.py", "examples/csdfirbmc/vending_stock_formal_defs.py"},
		[]string{"--max-states", "3000"}, unreduced},
	"members": {"agreement/members",
		inPython{"csdf/bmc/explore/testdata/MEMBERS.json", "csdf/bmc/explore/testdata/promote/members_checks.py", "csdf/bmc/explore/testdata/promote/members_checks.py"}, nil, symmetryArgs},
	// Its atom takes the min of a count a definition computes of an ID,
	// and its function of the environment reads the whole map of
	// instances.
	"spare": {"agreement/spare",
		inPython{"csdf/bmc/conformance/agreement/spare/diagram_python.json", "csdf/bmc/conformance/agreement/spare/checks.py", "csdf/bmc/conformance/agreement/spare/defs.py"}, nil, symmetryArgs},
	"promoted": {"agreement/promoted",
		inPython{"csdf/bmc/explore/testdata/INPUTS.json", "csdf/bmc/explore/testdata/inputs/checks.py", "csdf/bmc/explore/testdata/inputs/checks.py"}, nil, reductionArgs},
}

func TestTheEmittedModelsFindWhatCsdfbmcFindsOfTheExamplesInPython(t *testing.T) {
	goCmd := goCommand(t)
	for example, ex := range examples {
		for name, flags := range ex.reductions {
			t.Run(example+" "+name, func(t *testing.T) {
				t.Parallel()
				// Setup
				flags := slices.Concat(ex.bound, flags)
				c, args := passed(t, caseIn(t, ex.dir), flags)
				dir, exe := emittedBuilt(t, emittingBuilder(goCmd), c)
				coned := slices.Contains(flags, "--cone")
				want := verdictOf(t, ex.python.csdfbmc(t, append([]string{"--json"}, flags...)...), coned)

				// Execute
				run := exec.Command(exe, append([]string{"--json"}, args...)...)
				run.Dir = dir
				got := verdictOf(t, run, coned)

				// Assert
				t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-csdfbmc +the emitted model):\n%s", d)
				}
			})
		}
	}
}
