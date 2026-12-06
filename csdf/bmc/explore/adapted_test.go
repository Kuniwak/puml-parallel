package explore

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"slices"
	"sync"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// reachable are the states of mo reachable from its initial states, breadth
// first, and those with no pair, in the order met.
func reachable(t *testing.T, mo model.Model) (states, stuck []model.State) {
	t.Helper()
	key := func(s model.State) string {
		vs := slices.Concat(value.State{value.String(s.Control)}, s.Values, s.Ghosts)
		return value.PythonList(vs)
	}
	seen := map[string]bool{}
	add := func(s model.State) {
		if !seen[key(s)] {
			seen[key(s)] = true
			states = append(states, s)
		}
	}
	initial, err := mo.Initial()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range initial {
		add(s)
	}
	for i := 0; i < len(states); i++ {
		ts, err := mo.Transitions(states[i])
		if err != nil {
			t.Fatal(err)
		}
		if len(ts) == 0 {
			stuck = append(stuck, states[i])
		}
		for _, tr := range ts {
			if tr.Event != model.Tick {
				add(tr.Next)
			}
		}
	}
	return states, stuck
}

func TestAdaptedGivesTheStatesAndTheStuckStatesTheWalkFinds(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	want, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates})
	if err != nil {
		t.Fatal(err)
	}
	var wantStuck []string
	for _, d := range want.Deadlocks {
		wantStuck = append(wantStuck, d.State+" "+value.PythonList(d.Values))
	}

	// Execute
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	states, stuck := reachable(t, mo)

	// Verify
	if len(states) != want.States {
		t.Errorf("states = %d, want %d", len(states), want.States)
	}
	var gotStuck []string
	for _, s := range stuck {
		gotStuck = append(gotStuck, s.Control+" "+value.PythonList(s.Values))
	}
	if diff := cmp.Diff(wantStuck, gotStuck); diff != "" {
		t.Errorf("stuck states (-want +got):\n%s", diff)
	}
}

func TestAdaptedGivesTickWhereAnEndEdgeHolds(t *testing.T) {
	// Setup: the diagram ends at idle.
	m := load(t, "testdata/printer_formal.json")
	m.ends = []end{{src: "idle"}}
	checks, side := printerSide()
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	states, _ := reachable(t, mo)

	// Execute
	pairs := make([][]model.Transition, len(states))
	for i, s := range states {
		if pairs[i], err = mo.Transitions(s); err != nil {
			t.Fatal(err)
		}
	}

	// Verify
	for i, s := range states {
		var ticks []model.Transition
		for _, tr := range pairs[i] {
			if tr.Event == model.Tick {
				ticks = append(ticks, tr)
			}
		}
		if want := map[bool]int{true: 1, false: 0}[s.Control == "idle"]; len(ticks) != want {
			t.Errorf("%s: ✓ pairs = %d, want %d", s.Control, len(ticks), want)
		}
		for _, tr := range ticks {
			if tr.Next.Control != model.Tick {
				t.Errorf("the state after ✓ is %q, want %q", tr.Next.Control, model.Tick)
			}
		}
	}
}

func TestAdaptedLabelsEachPairByItsEdge(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := mo.Initial()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	ls, err := mo.LabelledTransitions(initial[0])
	if err != nil {
		t.Fatal(err)
	}
	ts, err := mo.Transitions(initial[0])
	if err != nil {
		t.Fatal(err)
	}

	// Verify
	if len(ls) != len(ts) {
		t.Fatalf("labelled %d pairs, want %d", len(ls), len(ts))
	}
	for i, l := range ls {
		if l.Transition.Event != ts[i].Event {
			t.Errorf("pair %d is %q, want %q", i, l.Event, ts[i].Event)
		}
		if l.Edge >= 0 && m.edges[l.Edge].src != initial[0].Control {
			t.Errorf("pair %d is of edge %d, out of %q, not of %q", i, l.Edge, m.edges[l.Edge].src, initial[0].Control)
		}
	}
	if got := len(mo.Edges()); got != len(m.edges) {
		t.Errorf("edges = %d, want %d", got, len(m.edges))
	}
}

func TestAdaptedInputsAreTheFieldsTheEdgesOfAChannelReceive(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := mo.Initial()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := mo.Inputs(initial[0], "印刷")
	if err != nil {
		t.Fatal(err)
	}

	// Verify: 枚数 of the type JobSize, which the guard bounds by LIMIT.
	var flat []int64
	for _, tuple := range got {
		flat = append(flat, ints(tuple)...)
	}
	if diff := cmp.Diff([]int64{1, 2, 3}, flat); diff != "" {
		t.Errorf("inputs (-want +got):\n%s", diff)
	}
}

func TestAdaptedBreaksTheInvariantsTheSideSaysBroken(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	checks.Invariants = []glue.Invariant{{Name: "never"}}
	side.invariants = func(glue.Binding) []string { return []string{"never"} }
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := mo.Initial()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := mo.Broken(initial[0])
	if err != nil {
		t.Fatal(err)
	}

	// Verify
	if diff := cmp.Diff([]string{"never"}, got); diff != "" {
		t.Errorf("broken (-want +got):\n%s", diff)
	}
}

func TestAdaptedAnswersFromManyGoroutinesAsFromOne(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	states, _ := reachable(t, mo)
	want := make([][]model.Transition, len(states))
	for i, s := range states {
		if want[i], err = mo.Transitions(s); err != nil {
			t.Fatal(err)
		}
	}

	// Execute
	got := make([][]model.Transition, len(states))
	var wg sync.WaitGroup
	for i, s := range states {
		wg.Go(func() { got[i], _ = mo.Transitions(s) })
	}
	wg.Wait()

	// Verify
	for i := range states {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("state %d: %d pairs at once, %d alone", i, len(got[i]), len(want[i]))
		}
		for j := range got[i] {
			if got[i][j].Event != want[i][j].Event || !got[i][j].Next.Key().Equal(want[i][j].Next.Key()) {
				t.Errorf("state %d pair %d: %v at once, %v alone", i, j, got[i][j], want[i][j])
			}
		}
	}
}

func TestAdaptedGivesTheChannelAndFieldsOfEachEdgeAndTheirValuesOfEachPair(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := mo.Initial()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	ls, err := mo.LabelledTransitions(initial[0])
	if err != nil {
		t.Fatal(err)
	}
	edges := mo.Edges()

	// Verify
	for i, e := range m.edges {
		want := []model.Field{}
		for _, f := range e.fields {
			want = append(want, model.Field{Name: f.Name, Send: f.Send})
		}
		if edges[i].Channel != e.channel {
			t.Errorf("edge %d: channel %q, want %q", i, edges[i].Channel, e.channel)
		}
		if diff := cmp.Diff(want, edges[i].Fields); diff != "" {
			t.Errorf("edge %d: fields (-want +got):\n%s", i, diff)
		}
	}
	var sizes []int64
	for _, l := range ls {
		if l.Edge < 0 {
			if l.Values != nil {
				t.Errorf("✓ carries values %v", l.Values)
			}
			continue
		}
		if got, want := len(l.Values), len(edges[l.Edge].Fields); got != want {
			t.Fatalf("%q: %d values, want %d", l.Event, got, want)
		}
		if edges[l.Edge].Channel == "印刷" {
			sizes = append(sizes, ints(l.Values)...)
		}
	}
	if diff := cmp.Diff([]int64{1, 2, 3}, sizes); diff != "" {
		t.Errorf("values of 印刷 (-want +got):\n%s", diff)
	}
}
