package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestTheWitnessesCoverTheEdgesAndEndsAsCsdfircoverJudgesThem(t *testing.T) {
	// Setup: the sampled counter, whose jump only a value beyond the
	// sample enables.
	c := caseOf(t, "sampled")
	dir, exe := emittedBuilt(t, emittingBuilder(goCommand(t)), c)
	out := t.TempDir()
	cmd := exec.Command(exe, "--witness", out)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	// Execute
	err := cmd.Run()

	// Verify
	if err != nil {
		t.Fatalf("the emitted model: %v: %s", err, stderr.String())
	}
	traces, err := tracechk.ReadTraceFiles(&stdout)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := core.ReadDiagram(bytes.NewReader(c.diagram))
	if err != nil {
		t.Fatal(err)
	}
	items := ircover.New(ir)
	covered := map[cover.Key]bool{}
	rows, err := items.Covered(traces)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		covered[cover.Key{Criterion: r.Criterion, Item: r.Item}] = true
	}
	var uncovered []string
	for _, k := range items.Universe() {
		if (k.Criterion == ircover.CriterionEdge || k.Criterion == ircover.CriterionStartEnd) && !covered[k] {
			uncovered = append(uncovered, k.Item)
		}
	}
	// The witness of the end ends in ✓, so it covers the end and the tau
	// step into its state; only the jump, which the sample leaves disabled,
	// is uncovered.
	want := []string{"counting --> stopped : jump?v (csdf/bmc/conformance/testdata/sampled/diagram.puml:L15)"}
	if diff := cmp.Diff(want, uncovered); diff != "" {
		t.Errorf("items no witness covers (-want +got):\n%s", diff)
	}
	if !strings.Contains(stderr.String(), "edge #1 (jump?v) has no witness") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestTheGuardDriverGivesALeafABuiltModelShortCircuitsPastAsNotEvaluated(t *testing.T) {
	// Setup: a guard Zero($n) || Unread($n) at n = 0, Unread panicking
	// when evaluated, and a probe in the built module printing the leaves
	// of the edges out of the initial state (guard.Out).
	goCmd := goCommand(t)
	b := emittingBuilder(goCmd)
	dir, _ := emittedBuilt(t, b, caseOf(t, "shortcircuit"))
	if err := os.MkdirAll(filepath.Join(dir, "leavesprobe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "leavesprobe", "main.go"), []byte(leavesProbe), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(goCmd, "run", "./leavesprobe")
	cmd.Dir = dir
	cmd.Env = slices.Concat(os.Environ(), compile.BuildEnv, compile.Emitted.Env)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	out, err := cmd.Output()

	// Verify
	if err != nil {
		t.Fatalf("the probe: %v: %s", err, stderr.String())
	}
	if want := `[{"edge":0,"leaves":[{"status":"evaluated","leaves":[true,null]}]}]` + "\n"; string(out) != want {
		t.Errorf("the leaves = %s, want %s", out, want)
	}
}

// leavesProbe is a main of a built module printing, as JSON, the leaves of
// the guard of each edge out of the model's initial state (guard.Out).
var leavesProbe = `package main

import (
	"context"
	"encoding/json"
	"os"

	"csdfgo/csdfmodel"

	"` + pumlparallel.ModulePath + `/csdf/bmc/guard"
	"` + pumlparallel.ModulePath + `/csdf/guardtree"
)

type leaves struct {
	Edge   int       ` + "`json:\"edge\"`" + `
	Leaves []guardtree.Conjunct ` + "`json:\"leaves\"`" + `
}

func main() {
	ctx := context.Background()
	m, err := csdfmodel.New()
	if err != nil {
		panic(err)
	}
	states, err := m.Initial(ctx)
	if err != nil {
		panic(err)
	}
	out, err := guard.Out(ctx, m, states[0])
	if err != nil {
		panic(err)
	}
	printed := []leaves{}
	for _, l := range out {
		printed = append(printed, leaves{Edge: l.Edge, Leaves: l.Values})
	}
	if err := json.NewEncoder(os.Stdout).Encode(printed); err != nil {
		panic(err)
	}
}
`

func TestTheWitnessesOfABuiltModelCoverItsGuardItems(t *testing.T) {
	// Setup: Zero($n) || Unread($n) at n = 0, Zero true and Unread
	// short-circuited past.
	c := caseOf(t, "shortcircuit")
	dir, exe := emittedBuilt(t, emittingBuilder(goCommand(t)), c)
	out := t.TempDir()
	cmd := exec.Command(exe, "--witness", out)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	err := cmd.Run()

	// Verify
	if err != nil {
		t.Fatalf("the emitted model: %v: %s", err, stderr.String())
	}
	got, err := os.ReadFile(filepath.Join(out, "guard-0-0-or.0-true.json"))
	if err != nil {
		t.Fatalf("no witness of Zero true: %v; stderr: %s", err, stderr.String())
	}
	if !strings.Contains(string(got), `{"event":"go"}`) {
		t.Errorf("the witness of Zero true = %s, want go", got)
	}
	if !strings.Contains(stderr.String(), "the guard item of edge #0 (go), conjunct 0, or.1 true has no witness") {
		t.Errorf("stderr = %q, want Unread true without a witness", stderr.String())
	}
}

func TestTheWitnessSearchOfABuiltModelWhoseGuardReadsAMissingEntryAfterTrueConjunctsCompletes(t *testing.T) {
	// Setup: n = 0 && m[k] = 0, m holding k1 alone, so the guard at k2
	// fails reading m[k2] after n = 0 true.
	c := caseOf(t, "guard_missing")
	dir, exe := emittedBuilt(t, emittingBuilder(goCommand(t)), c)
	out := t.TempDir()
	cmd := exec.Command(exe, "--witness", out)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	err := cmd.Run()

	// Verify
	if err != nil {
		t.Fatalf("the emitted model: %v: %s", err, stderr.String())
	}
	if _, err := os.ReadFile(filepath.Join(out, "guard-0-1-leaf-true.json")); err != nil {
		t.Errorf("no witness of m[k] = 0 true: %v; stderr: %s", err, stderr.String())
	}
}

func TestTheGuardJudgeOfABuiltModelFindsEachGuardItemCoveredByItsWitness(t *testing.T) {
	// Setup: the witnesses of a model receiving values, its events
	// written as literals of the Go glue and read back by its guard judge.
	c := caseOf(t, "printer_retry")
	dir, exe := emittedBuilt(t, emittingBuilder(goCommand(t)), c)
	out := t.TempDir()
	witness := exec.Command(exe, "--witness", out)
	witness.Dir = dir
	var list, stderr bytes.Buffer
	witness.Stdout, witness.Stderr = &list, &stderr
	if err := witness.Run(); err != nil {
		t.Fatalf("the witness search: %v: %s", err, stderr.String())
	}
	judge := exec.Command(exe, "--guard-traces", "-")
	judge.Dir = dir
	var judged bytes.Buffer
	judge.Stdin, judge.Stdout, judge.Stderr = &list, &judged, &stderr

	// Execute
	err := judge.Run()

	// Verify
	if err != nil {
		t.Fatalf("the guard judge: %v: %s", err, stderr.String())
	}
	witnessed := 0
	for line := range strings.Lines(judged.String()) {
		var j guardjudge.Judged
		if err := json.Unmarshal([]byte(line), &j); err != nil {
			t.Fatal(err)
		}
		var e, c int
		var leaf, v string
		if _, err := fmt.Sscanf(filepath.Base(j.Trace), "guard-%d-%d-%s", &e, &c, &leaf); err != nil {
			continue
		}
		leaf, v = splitLast(strings.TrimSuffix(leaf, ".json"))
		want := guard.Item{Edge: e, Conjunct: c, Leaf: strings.ReplaceAll(leaf, "-", "/"), Value: v == "true"}
		witnessed++
		if j.Runs == 0 || !slices.Contains(slices.Concat(j.All, j.Some), want) {
			t.Errorf("%s: %+v, want it to cover %+v", j.Trace, j, want)
		}
	}
	if witnessed == 0 {
		t.Errorf("no witness of a guard item judged: %s", judged.String())
	}
}

// splitLast is s split at its last "-".
func splitLast(s string) (string, string) {
	i := strings.LastIndex(s, "-")
	return s[:i], s[i+1:]
}
