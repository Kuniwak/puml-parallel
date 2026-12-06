package explore

import (
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// coneDiagram is testdata/cone/cone.json: a counter n and a variable k
// nothing reads.
func coneDiagram(t *testing.T) *core.Diagram {
	t.Helper()
	raw, err := os.ReadFile("testdata/cone/cone.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := core.UnmarshalDiagram(raw)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestConedRemovesTheVariablesOutsideTheConeAndWhatGivesThem(t *testing.T) {
	// Setup
	d := coneDiagram(t)

	// Execute
	got, err := Coned(d, glue.Checks{})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"counting": {"n"}, "stopped": {"n"}}
	if diff := cmp.Diff(want, got.Vars); diff != "" {
		t.Errorf("vars (-want +got):\n%s", diff)
	}
	if _, ok := got.Types["k"]; ok {
		t.Errorf("the type of k is left: %v", got.Types)
	}
	for _, post := range []clause.And{got.InitPost, got.Edges[0].Post, got.Edges[1].Post} {
		if names := clause.PrimedNames(post); len(names) != 1 || names[0] != "n" {
			t.Errorf("a post gives %v, want n alone", names)
		}
	}
	if diff := cmp.Diff(`{"removed":["k"]}`, string(got.Annotations[ConeAnnotation])); diff != "" {
		t.Errorf("annotation (-want +got):\n%s", diff)
	}
	if _, err := core.MarshalDiagram(got); err != nil {
		t.Errorf("the coned diagram is not written: %v", err)
	}
	if len(d.Vars["counting"]) != 2 {
		t.Errorf("the diagram given is changed: %v", d.Vars)
	}
}

func TestConedKeepsWhatAPropertyReads(t *testing.T) {
	// Setup
	d := coneDiagram(t)
	reads := []string{"k"}

	// Execute
	got, err := Coned(d, glue.Checks{Invariants: []glue.Invariant{{Name: "k small", Reads: &reads}}})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"n", "k"}, got.Vars["counting"]); diff != "" {
		t.Errorf("vars (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(`{"removed":[]}`, string(got.Annotations[ConeAnnotation])); diff != "" {
		t.Errorf("annotation (-want +got):\n%s", diff)
	}
}

func TestTheWalkOfTheConedDiagramFindsWhatTheWalkWithConeFinds(t *testing.T) {
	// Setup
	d := coneDiagram(t)
	checks := glue.Checks{Types: map[string]glue.Type{"Count": {Domain: glue.Domain{Values: &[]*value.Value{value.Int(0), value.Int(1), value.Int(2)}}}}}
	m, err := LoadDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	want, err := Run(m, checks, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates, Cone: true})
	if err != nil {
		t.Fatal(err)
	}
	coned, err := Coned(d, checks)
	if err != nil {
		t.Fatal(err)
	}
	cm, err := LoadDiagram(coned)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := Run(cm, checks, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	traces := func(r *report.Result) []string {
		var out []string
		for _, f := range r.Deadlocks {
			out = append(out, f.State+" "+strings.Join(f.Trace, " "))
		}
		return out
	}
	if diff := cmp.Diff(map[string][]string{ConeAnnotation: {"k"}}, got.Removed); diff != "" {
		t.Errorf("removed (-want +got):\n%s", diff)
	}
	if got.States != want.States || len(traces(got)) == 0 || !cmp.Equal(traces(want), traces(got)) {
		t.Errorf("coned: %d states, deadlocks %v; with --cone: %d, %v", got.States, traces(got), want.States, traces(want))
	}
}

func TestConedRefuses(t *testing.T) {
	tests := map[string]struct {
		change func(d *core.Diagram)
		checks glue.Checks
		want   string
	}{
		"an invariant reading any name": {checks: glue.Checks{Invariants: []glue.Invariant{{Name: "any"}}},
			want: `the cone of influence needs to know what the invariant "any" reads`},
		"a post giving a removed variable other than by an equality": {
			change: func(d *core.Diagram) {
				p := &d.Edges[0].Post
				p.Conjuncts[1] = clause.Builtin{Op: clause.OpIn, Args: []clause.Term{clause.Free{Name: "k", Primed: true}, clause.Free{Name: "v"}}}
			},
			want: "k"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := coneDiagram(t)
			if tc.change != nil {
				tc.change(d)
			}

			// Execute
			_, err := Coned(d, tc.checks)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Coned() = %v, want an error saying %q", err, tc.want)
			}
		})
	}
}
