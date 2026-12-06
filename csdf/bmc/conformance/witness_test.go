package conformance

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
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
	var traces []tracechk.Trace
	for _, path := range paths {
		bs, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		trace, err := tracechk.ReadTrace(path, bytes.NewReader(bs))
		if err != nil {
			t.Fatal(err)
		}
		traces = append(traces, trace)
	}
	ir, err := core.UnmarshalDiagram(c.diagram)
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
	// The end is reached by a tau step after the last event, which no trace
	// without ✓ covers, so neither it nor that step has a witness until
	// witnesses end in ✓ (#429).
	want := []string{"counting --> stopped : jump?v (L15)", "counting --> counting_done : tau (L17)", "counting_done --> [*]"}
	if diff := cmp.Diff(want, uncovered); diff != "" {
		t.Errorf("items no witness covers (-want +got):\n%s", diff)
	}
	if !strings.Contains(stderr.String(), "edge #1 (jump?v) has no witness") {
		t.Errorf("stderr = %q", stderr.String())
	}
}
