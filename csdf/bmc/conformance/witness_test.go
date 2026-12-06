package conformance

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/godriver"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestTheWitnessesCoverTheEdgesAndEndsAsCsdfircoverJudgesThem(t *testing.T) {
	// Setup: the sampled counter, whose jump only a value beyond the
	// sample enables.
	c := caseOf(t, "sampled")
	m, needs := modelOfConstructs(t, c)
	out := t.TempDir()
	var stdout, stderr bytes.Buffer

	// Execute
	status := godriver.Main([]string{"--witness", out}, &stdout, &stderr, m, needs)

	// Verify
	if status != 0 {
		t.Fatalf("status %d: %s", status, stderr.String())
	}
	paths, err := tracechk.ReadTraceListTSV(&stdout)
	if err != nil {
		t.Fatal(err)
	}
	traces, err := tracechk.ReadTraces(paths, os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := core.UnmarshalDiagram(c.diagram)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := ircover.New(ir).Uncovered(traces)
	if err != nil {
		t.Fatal(err)
	}
	var uncovered []string
	for _, k := range keys {
		if k.Criterion == ircover.CriterionEdge || k.Criterion == ircover.CriterionStartEnd {
			uncovered = append(uncovered, k.Item)
		}
	}
	if diff := cmp.Diff([]string{"counting --> stopped : jump?v (L15)"}, uncovered); diff != "" {
		t.Errorf("items no witness covers (-want +got):\n%s", diff)
	}
	if !strings.Contains(stderr.String(), "edge #1 (jump?v) has no witness") {
		t.Errorf("stderr = %q", stderr.String())
	}
}
