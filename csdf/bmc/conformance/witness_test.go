package conformance

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/godriver"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestTheWitnessesCoverTheEdgesAndEndsAsCsdfircoverJudgesThem(t *testing.T) {
	// Setup: the sampled counter, whose jump only a value beyond the
	// sample enables.
	dir := filepath.Join("testdata", "sampled")
	diagram, err := os.ReadFile(filepath.Join(dir, "diagram.json"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "checks.json"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := checks.ReadData(data)
	if err != nil {
		t.Fatal(err)
	}
	module, err := d.Module(checks.Functions{})
	if err != nil {
		t.Fatal(err)
	}
	m, needs, err := inprocess.Model(diagram, inprocess.Atoms{}, module)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	var stdout, stderr bytes.Buffer

	// Execute
	status := godriver.Main([]string{"--witness", out}, &stdout, &stderr, m, needs)

	// Verify
	if status != 0 {
		t.Fatalf("status %d: %s", status, stderr.String())
	}
	ir, err := core.UnmarshalDiagram(diagram)
	if err != nil {
		t.Fatal(err)
	}
	items := ircover.New(ir)
	covered := map[cover.Key]bool{}
	for _, path := range strings.Split(strings.TrimSpace(stdout.String()), "\n")[1:] {
		bs, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		trace, err := tracechk.ReadTrace(path, bytes.NewReader(bs))
		if err != nil {
			t.Fatal(err)
		}
		rows, _, ok := items.Rows(tracechk.MatchExact, trace)
		if !ok {
			t.Errorf("%s: no run performs %v", path, trace.Events)
		}
		for _, r := range rows {
			covered[cover.Key{Criterion: r.Criterion, Item: r.Item}] = true
		}
	}
	var uncovered []string
	for _, k := range items.Universe() {
		if (k.Criterion == ircover.CriterionEdge || k.Criterion == ircover.CriterionStartEnd) && !covered[k] {
			uncovered = append(uncovered, k.Item)
		}
	}
	if diff := cmp.Diff([]string{"counting --> stopped : jump?v (L15)"}, uncovered); diff != "" {
		t.Errorf("items no witness covers (-want +got):\n%s", diff)
	}
	if want := "warning: edge #1 (jump?v) has no witness among the states explored\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}
