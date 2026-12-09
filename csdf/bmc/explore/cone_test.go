package explore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func loadTestdata(t *testing.T, name string) *Model {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func reads(names ...string) *[]string { return &names }

func TestLeftOutIsWhatNothingThatDecidesAStepOrAPropertyReads(t *testing.T) {
	tests := map[string]struct {
		diagram string
		checks  glue.Checks
		want    []string
	}{
		"a variable only a copy carries": {diagram: "client_server_formal", want: []string{"server", "state"}},
		"an invariant keeps what it reads": {diagram: "client_server_formal",
			checks: glue.Checks{Invariants: []glue.Invariant{{Name: "i", Reads: reads("state")}}}, want: []string{"server"}},
		"a ghost update keeps what it reads": {diagram: "client_server_formal",
			checks: glue.Checks{Ghosts: []glue.Ghost{{Name: "g", Updates: map[string]*[]string{"x": reads("server")}}}}, want: []string{"state"}},
		"a memo beside a family":        {diagram: "TICKETS", want: []string{"memo"}},
		"a family's map is always kept": {diagram: "WAITS", want: nil},
		"every variable a guard reads":  {diagram: "printer_formal", want: nil},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loadTestdata(t, tc.diagram)

			// Execute
			got, err := leftOut(m, tc.checks)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestEachReductionRefusesAPropertyReadingAnyNameWithUnknownReadsError(t *testing.T) {
	reductions := map[string]func(*Model, glue.Checks) error{
		"the cone of influence":   func(m *Model, c glue.Checks) error { _, err := leftOut(m, c); return err },
		"partial-order reduction": func(m *Model, c glue.Checks) error { _, err := newPartialOrder(m, c); return err },
	}
	properties := map[string]glue.Checks{
		"an invariant":     {Invariants: []glue.Invariant{{Name: "i"}}},
		"a ghost's update": {Ghosts: []glue.Ghost{{Name: "g", Updates: map[string]*[]string{"x": nil}}}},
	}
	for reduction, reduce := range reductions {
		for property, checks := range properties {
			t.Run(reduction+", "+property, func(t *testing.T) {
				// Setup
				m := loadTestdata(t, "TICKETS")

				// Execute
				err := reduce(m, checks)

				// Assert
				var unknown *UnknownReadsError
				if !errors.As(err, &unknown) {
					t.Errorf("got %v, want an UnknownReadsError", err)
				}
			})
		}
	}
}

func TestABindingLeavesOutTheVariablesLeftOut(t *testing.T) {
	// Setup
	w := &walk{checks: glue.Checks{Ghosts: []glue.Ghost{{Name: "g"}}}}

	// Execute
	got := w.binding(map[string]*value.Value{"memo": value.LeftOut, "n": value.Int(1)}, []*value.Value{value.Int(0)})

	// Assert
	if d := cmp.Diff(glue.Binding{"g": value.Int(0), "n": value.Int(1)}, got, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
