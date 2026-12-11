package conformance

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/cover"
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
	b := compile.Builder{Go: goCommand(t), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ()}
	dir, exe := emittedBuilt(t, b, c)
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
