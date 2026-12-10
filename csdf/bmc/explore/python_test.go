//go:generate sh testdata/generate.sh

package explore_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// root is the repository root, where python3 -m finds csdfbmc.
const root = "../../.."

// example is a worked example of examples/csdfirbmc that needs no families: the
// name of its diagram in testdata, its checks module, and the bound on the
// states; and whether its checks module declares SYMMETRIC.
type example struct {
	diagram, checks string
	maxStates       int
	symmetric       bool
}

var examples = map[string]example{
	"printer":         {diagram: "printer_formal", checks: "examples/csdfirbmc/printer_formal_defs.py"},
	"printer_retry":   {diagram: "printer_retry_formal", checks: "examples/csdfirbmc/printer_retry_formal_checks.py", maxStates: 100},
	"client_server":   {diagram: "client_server_formal", checks: "csdf/bmc/explore/testdata/client_server_formal_defs.py"},
	"vending_machine": {diagram: "vending_machine_formal", checks: "csdf/bmc/explore/testdata/vending_machine_formal_defs.py"},
	// An example of hundreds of states or more (maxStates 100) is walked as far as
	// 100 states: every edge of it is taken by then, and findings of it
	// are met; both walks must agree on the order too.
	"vending_stock":        {diagram: "vending_stock_formal", checks: "examples/csdfirbmc/vending_stock_formal_defs.py", maxStates: 100},
	"vending_stock_ja":     {diagram: "vending_stock_ja_formal", checks: "examples/csdfirbmc/vending_stock_ja_formal_defs.py", maxStates: 100},
	"user":                 {diagram: "user_formal", checks: "csdf/bmc/explore/testdata/vending_machine_formal_defs.py"},
	"user_vending_machine": {diagram: "user_vending_machine_formal", checks: "csdf/bmc/explore/testdata/vending_machine_formal_defs.py"},
	"attempts":             {diagram: "ATTEMPTS", checks: "examples/csdfirbmc/attempts/checks.py", maxStates: 100, symmetric: true},
	"fields":               {diagram: "FIELDS", checks: "csdf/bmc/explore/testdata/fields/fields_checks.py"},
	"members":              {diagram: "MEMBERS", checks: "csdf/bmc/explore/testdata/promote/members_checks.py", symmetric: true},
	"modes":                {diagram: "MODES", checks: "csdf/bmc/explore/testdata/promote/modes_checks.py", maxStates: 100},
	"receipts":             {diagram: "RECEIPTS", checks: "examples/csdfirbmc/promote/receipts_checks.py", maxStates: 100},
	"waits":                {diagram: "WAITS", checks: "csdf/bmc/explore/testdata/waits/waits_checks.py"},
	"tickets":              {diagram: "TICKETS", checks: "csdf/bmc/explore/testdata/tickets/tickets_checks.py"},
	"tickets_watched":      {diagram: "TICKETS", checks: "csdf/bmc/explore/testdata/tickets/tickets_watched_checks.py"},
	"inputs":               {diagram: "INPUTS", checks: "csdf/bmc/explore/testdata/inputs/checks.py"},
	"candidates":           {diagram: "CANDIDATES", checks: "csdf/bmc/explore/testdata/candidates/checks.py", maxStates: 100},
	"bound":                {diagram: "BOUND", checks: "csdf/bmc/explore/testdata/bound/bound_checks.py"},
	"lanes":                {diagram: "LANES", checks: "csdf/bmc/explore/testdata/lanes/lanes_checks.py"},
	"prios":                {diagram: "PRIOS", checks: "csdf/bmc/explore/testdata/prios/prios_checks.py"},
	"joined":               {diagram: "JOINED", checks: "csdf/bmc/explore/testdata/joined/joined_checks.py"},
	"hidden":               {diagram: "HIDDEN", checks: "csdf/bmc/explore/testdata/hidden/hidden_checks.py"},
}

// bound is the bound on the states of the example.
func (ex example) bound() int {
	if ex.maxStates > 0 {
		return ex.maxStates
	}
	return report.DefaultMaxStates
}

func python(t testing.TB) string {
	t.Helper()
	path := pythontest.Require(t)
	return path
}

// diagramJSON is the diagram of the example name as csdfpromote -format json
// prints it, kept in testdata by generate.sh.
func diagramJSON(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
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
// any, the state, its values and ghosts as csdfirbmc encodes them, and the
// trace.
type found struct {
	Invariant string
	Witness   string
	State     string
	Values    string
	Ghosts    string
	Trace     []string
}

type outcome struct {
	States       int
	Truncated    bool
	Deadlocks    []found
	BoundReached []found
	Violations   []found
	EmptyPosts   int
	LeftOut      []string
	Stats        []report.EdgeStats
}

// pythonOutcome is what csdfirbmc --json reports of the diagram, with the
// arguments flags besides.
func pythonOutcome(t *testing.T, diagram []byte, ex example, flags ...string) outcome {
	t.Helper()
	path := filepath.Join(t.TempDir(), "diagram.json")
	if err := os.WriteFile(path, diagram, 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"-E", "-s", "-B", "-m", "csdfbmc", path, ex.checks, "--evaluator-module", "csdfbmc.python_glue " + ex.checks, "--json",
		"--max-states", strconv.Itoa(ex.bound())}
	args = append(args, flags...)
	cmd := exec.Command(python(t), args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, _ := cmd.Output() // a finding exits nonzero
	var doc struct {
		States       int  `json:"states"`
		Truncated    bool `json:"truncated"`
		Deadlocks    []pyFinding
		BoundReached []pyFinding `json:"bound_reached"`
		Violations   []pyFinding
		EmptyPosts   []json.RawMessage `json:"empty_posts"`
		LeftOut      []string          `json:"left_out"`
		Stats        []struct {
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
		} `json:"stats"`
	}
	d := json.NewDecoder(bytes.NewReader(out))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		t.Fatalf("csdfirbmc printed no JSON: %v\n%s", err, stderr.String())
	}
	o := outcome{States: doc.States, Truncated: doc.Truncated, EmptyPosts: len(doc.EmptyPosts)}
	for _, s := range doc.Stats {
		o.Stats = append(o.Stats, report.EdgeStats(s))
	}
	if len(doc.LeftOut) > 0 {
		o.LeftOut = doc.LeftOut
	}
	for _, f := range doc.Deadlocks {
		o.Deadlocks = append(o.Deadlocks, f.found(t))
	}
	for _, f := range doc.BoundReached {
		o.BoundReached = append(o.BoundReached, f.found(t))
	}
	for _, f := range doc.Violations {
		o.Violations = append(o.Violations, f.found(t))
	}
	return o
}

type pyFinding struct {
	Invariant string `json:"invariant"`
	Witness   string `json:"witness"`
	At        struct {
		State  string                     `json:"state"`
		Values []any                      `json:"values"`
		Ghosts map[string]json.RawMessage `json:"ghosts"`
	} `json:"at"`
	Trace []string `json:"trace"`
}

func (f pyFinding) found(t *testing.T) found {
	return found{Invariant: f.Invariant, Witness: f.Witness, State: f.At.State, Values: canonical(t, f.At.Values), Ghosts: ghostsText(t, f.At.Ghosts), Trace: f.Trace}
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

// encoded is v as csdfirbmc encodes it in its JSON (csdfbmc.values.encode).
func encoded(v *value.Value) any {
	switch v.Kind() {
	case value.KindNull:
		return nil
	case value.KindLeftOut:
		return map[string]any{"left_out": true}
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
	case value.KindRec:
		return map[string]any{"at": v.State(), "fields": encoded(v.Fields())}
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

// goOutcome is what explore.Run reports of the diagram, with the options
// opts but the bound, which ex gives, and with symmetry reduction asking
// the reference glue when symmetric.
func goOutcome(t *testing.T, diagram []byte, ex example, opts explore.Options, symmetric bool) outcome {
	t.Helper()
	m, err := explore.Load(bytes.NewReader(diagram))
	if err != nil {
		t.Fatal(err)
	}
	side := sideProcess(t, ex.checks)
	checks, err := side.Checks()
	if err != nil {
		t.Fatal(err)
	}
	opts.MaxStates = ex.bound()
	if symmetric {
		opts.Symmetry = &explore.Symmetry{TellsApart: side.Symmetric, ModuleTellsApart: side.ModuleSymmetric, EnvironmentTellsApart: explore.ReadsNoBody}
	}
	r, err := explore.Run(m, checks, explore.Cached(side), opts)
	if err != nil {
		t.Fatal(err)
	}
	o := outcome{States: r.States, Truncated: r.Truncated, EmptyPosts: r.EmptyPosts, LeftOut: r.LeftOut, Stats: r.Stats}
	convert := func(invariant string, f report.Finding) found {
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
	for _, b := range r.BoundReached {
		f := convert("", b.Finding)
		f.Witness = b.Witness
		o.BoundReached = append(o.BoundReached, f)
	}
	for _, v := range r.Violations {
		o.Violations = append(o.Violations, convert(v.Invariant, v.Finding))
	}
	return o
}

func TestRunFindsWhatCsdfbmcFinds(t *testing.T) {
	for name, ex := range examples {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Setup
			python(t)
			diagram := diagramJSON(t, ex.diagram)
			want := pythonOutcome(t, diagram, ex)

			// Execute
			got := goOutcome(t, diagram, ex, explore.Options{}, false)

			// Assert
			t.Logf("%d states, %d deadlocks, %d violations, %d empty posts", got.States, len(got.Deadlocks), len(got.Violations), got.EmptyPosts)
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-csdfbmc +explore):\n%s", d)
			}
		})
	}
}

// reductions are the reductions both walks take, by csdfirbmc's arguments,
// and whether both count what each edge took (--stats).
var reductions = map[string]struct {
	flags []string
	opts  explore.Options
	stats bool
}{
	"cone":       {flags: []string{"--cone"}, opts: explore.Options{Cone: true}},
	"por":        {flags: []string{"--por"}, opts: explore.Options{POR: true}},
	"cone por":   {flags: []string{"--cone", "--por"}, opts: explore.Options{Cone: true, POR: true}},
	"stats":      {stats: true},
	"stats cone": {flags: []string{"--cone"}, opts: explore.Options{Cone: true}, stats: true},
	"stats por":  {flags: []string{"--por"}, opts: explore.Options{POR: true}, stats: true},
}

// reducedExamples are the examples a reduction changes the walk of: cone leaves
// out a variable of client_server, tickets and tickets_watched, and por
// walks fewer states of inputs and tickets. The others walk alike with
// every reduction, so walking them again tells nothing new.
var reducedExamples = []string{"client_server", "inputs", "tickets", "tickets_watched"}

func TestRunFindsWhatCsdfbmcFindsWithTheReductions(t *testing.T) {
	for _, name := range reducedExamples {
		ex := examples[name]
		for reduced, r := range reductions {
			t.Run(name+" "+reduced, func(t *testing.T) {
				t.Parallel()
				// Setup
				python(t)
				diagram := diagramJSON(t, ex.diagram)
				flags, opts := r.flags, r.opts
				if r.stats {
					flags, opts.Stats = append([]string{"--stats"}, flags...), true
				}
				want := pythonOutcome(t, diagram, ex, flags...)

				// Execute
				got := goOutcome(t, diagram, ex, opts, false)

				// Assert
				t.Logf("%d states, left out %v", got.States, got.LeftOut)
				if d := cmp.Diff(want, got, cmpopts.EquateEmpty()); d != "" {
					t.Errorf("(-csdfbmc +explore):\n%s", d)
				}
			})
		}
	}
}

// symmetries are the reductions with symmetry both walks take, by
// csdfirbmc's arguments, of the examples that declare SYMMETRIC.
var symmetries = map[string]struct {
	flags []string
	opts  explore.Options
}{
	"symmetry":          {flags: []string{"--symmetry"}, opts: explore.Options{}},
	"cone por symmetry": {flags: []string{"--cone", "--por", "--symmetry"}, opts: explore.Options{Cone: true, POR: true}},
}

func TestRunFindsWhatCsdfbmcFindsWithSymmetry(t *testing.T) {
	for name, ex := range examples {
		if !ex.symmetric {
			continue
		}
		for reduced, r := range symmetries {
			t.Run(name+" "+reduced, func(t *testing.T) {
				t.Parallel()
				// Setup
				python(t)
				diagram := diagramJSON(t, ex.diagram)
				want := pythonOutcome(t, diagram, ex, r.flags...)

				// Execute
				got := goOutcome(t, diagram, ex, r.opts, true)

				// Assert
				t.Logf("%d states, left out %v", got.States, got.LeftOut)
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-csdfbmc +explore):\n%s", d)
				}
			})
		}
	}
}

func TestRunRefusesSymmetryAsCsdfbmcRefusesIt(t *testing.T) {
	for name, ex := range examples {
		if ex.symmetric {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Setup
			path := filepath.Join(t.TempDir(), "diagram.json")
			diagram := diagramJSON(t, ex.diagram)
			if err := os.WriteFile(path, diagram, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(python(t), "-E", "-s", "-B", "-m", "csdfbmc", path, ex.checks, "--evaluator-module", "csdfbmc.python_glue "+ex.checks, "--symmetry")
			cmd.Dir = root
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			_ = cmd.Run()
			m, err := explore.Load(bytes.NewReader(diagram))
			if err != nil {
				t.Fatal(err)
			}
			side := sideProcess(t, ex.checks)
			checks, err := side.Checks()
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = explore.Run(m, checks, explore.Cached(side), explore.Options{MaxStates: ex.bound(),
				Symmetry: &explore.Symmetry{TellsApart: side.Symmetric, ModuleTellsApart: side.ModuleSymmetric, EnvironmentTellsApart: explore.ReadsNoBody}})

			// Assert
			var se *symmetry.Error
			if !errors.As(err, &se) || "csdfirbmc: "+se.Why+"\n" != stderr.String() {
				t.Errorf("explore refused with %v, csdfirbmc with %q", err, stderr.String())
			}
		})
	}
}
