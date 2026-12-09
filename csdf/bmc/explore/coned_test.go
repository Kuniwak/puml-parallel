package explore

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// coneJSON is testdata/cone/cone.json: a counter n and a variable k
// nothing reads.
func coneJSON(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/cone/cone.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// diagramOf is the diagram of raw.
func diagramOf(t *testing.T, raw []byte) *core.Diagram {
	t.Helper()
	d, err := core.ReadDiagram(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestConedRemovesTheVariablesOutsideTheConeAndWhatGivesThem(t *testing.T) {
	reads := []string{"k"}
	tests := map[string]struct {
		checks         glue.Checks
		wantVars       map[string][]string
		wantPrimed     []string
		wantAnnotation string
	}{
		"k, which nothing reads, removed": {checks: glue.Checks{},
			wantVars: map[string][]string{"counting": {"n"}, "stopped": {"n"}}, wantPrimed: []string{"n"}, wantAnnotation: `{"removed":["k"]}`},
		"k, which a property reads, kept": {checks: glue.Checks{Invariants: []glue.Invariant{{Name: "k small", Reads: &reads}}},
			wantVars: map[string][]string{"counting": {"n", "k"}, "stopped": {"n", "k"}}, wantPrimed: []string{"n", "k"}, wantAnnotation: `{"removed":[]}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw := coneJSON(t)

			// Execute
			out, err := Coned(bytes.NewReader(raw), tc.checks)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			got := diagramOf(t, out)
			if diff := cmp.Diff(tc.wantVars, got.Vars); diff != "" {
				t.Errorf("vars (-want +got):\n%s", diff)
			}
			if _, ok := got.Types["k"]; ok != slices.Contains(tc.wantPrimed, "k") {
				t.Errorf("k among the types %v: %v, want %v", got.Types, ok, !ok)
			}
			for _, post := range []clause.And{got.InitPost, got.Edges[0].Post, got.Edges[1].Post} {
				if diff := cmp.Diff(tc.wantPrimed, clause.PrimedNames(post)); diff != "" {
					t.Errorf("a post gives (-want +got):\n%s", diff)
				}
			}
			if diff := cmp.Diff(tc.wantAnnotation, string(got.Annotations[ConeAnnotation])); diff != "" {
				t.Errorf("annotation (-want +got):\n%s", diff)
			}
		})
	}
}

func TestConedWritesWhatItDoesNotReadAsItIsRead(t *testing.T) {
	// Setup: an edge with a key this release does not read.
	var tree map[string]any
	if err := json.Unmarshal(coneJSON(t), &tree); err != nil {
		t.Fatal(err)
	}
	unread := []any{map[string]any{"note": "a key of a later release"}}
	tree["edges"].([]any)[0].(map[string]any)["unread"] = unread
	raw, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	out, err := Coned(bytes.NewReader(raw), glue.Checks{})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(unread, got["edges"].([]any)[0].(map[string]any)["unread"]); diff != "" {
		t.Errorf("unread (-want +got):\n%s", diff)
	}
}

func TestConedKeepsWhereTheEdgesWereDrawn(t *testing.T) {
	// Setup
	d := diagramOf(t, coneJSON(t))
	drawn := []core.Position{{File: "local/A.puml", Line: 17}, {File: "B.puml", Line: 3}}
	d.Edges[0].Drawn = drawn
	raw, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	out, err := Coned(bytes.NewReader(raw), glue.Checks{})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	got := diagramOf(t, out)
	if diff := cmp.Diff(drawn, got.Edges[0].Drawn); diff != "" {
		t.Errorf("drawn (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(d.Edges[1].Drawn, got.Edges[1].Drawn); diff != "" {
		t.Errorf("drawn of the second edge (-want +got):\n%s", diff)
	}
}

func TestTheWalkOfTheConedDiagramFindsWhatTheWalkWithConeFinds(t *testing.T) {
	// Setup
	raw := coneJSON(t)
	checks := glue.Checks{Types: map[string]glue.Type{"Count": {Domain: glue.Domain{Values: &[]*value.Value{value.Int(0), value.Int(1), value.Int(2)}}}}}
	m, err := LoadDiagram(diagramOf(t, raw))
	if err != nil {
		t.Fatal(err)
	}
	want, err := Run(m, checks, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates, Cone: true})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Coned(bytes.NewReader(raw), checks)
	if err != nil {
		t.Fatal(err)
	}
	cm, err := LoadDiagram(diagramOf(t, out))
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
				d.Edges[0].Post.Conjuncts[1] = clause.Builtin{Op: clause.OpIn, Args: []clause.Term{clause.Free{Name: "k", Primed: true}, clause.Free{Name: "v"}}}
			},
			want: "gives k', outside the cone of influence"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := diagramOf(t, coneJSON(t))
			if tc.change != nil {
				tc.change(d)
			}
			raw, err := core.MarshalDiagram(d)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = Coned(bytes.NewReader(raw), tc.checks)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Coned() = %v, want an error saying %q", err, tc.want)
			}
		})
	}
}

func TestRemoveVarsRefusesAVariableThatIsNotAnObjectWithAName(t *testing.T) {
	tests := map[string]any{
		"not an object":  "k",
		"with no name":   map[string]any{"type": "Count"},
		"a name no text": map[string]any{"name": 1},
	}
	for name, v := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree := map[string]any{"vars": map[string]any{"counting": []any{v}}}

			// Execute
			err := removeVars(tree, map[string]bool{"k": true})

			// Verify
			if err == nil || !strings.Contains(err.Error(), "a variable of counting") {
				t.Errorf("removeVars() = %v, want an error naming a variable of counting", err)
			}
		})
	}
}

func TestDroppedRefusesAConjunctItCannotPrintWithWhyItCannot(t *testing.T) {
	// Setup
	post := clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpIn, Args: []clause.Term{clause.Free{Name: "k", Primed: true}}}}}

	// Execute
	_, err := dropped(post, map[string]bool{"k": true}, "the start edge")

	// Verify
	if err == nil || !strings.Contains(err.Error(), "clause.Print") {
		t.Errorf("dropped() = %v, want the error of clause.Print", err)
	}
}
