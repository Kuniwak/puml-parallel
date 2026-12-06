package explore

import (
	"errors"
	"fmt"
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

func TestAdaptedLabelsBreaksAndWitnessesFromManyGoroutinesAsFromOne(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	checks.Invariants = []glue.Invariant{{Name: "never"}}
	side.invariants = func(glue.Binding) []string { return []string{"never"} }
	mo, err := Adapt(m, checks, side, nil)
	if err != nil {
		t.Fatal(err)
	}
	states, stuck := reachable(t, mo)
	// answer is what the optional parts a visitor asks answer of a state:
	// each labelled pair as its edge, event and next state, the invariants
	// broken and, of a stuck state, the witness.
	type answer struct {
		Labelled []string
		Broken   []string
		Witness  string
	}
	ask := func(s model.State, witness bool) (answer, error) {
		var a answer
		ls, err := mo.LabelledTransitions(s)
		if err != nil {
			return a, err
		}
		for _, l := range ls {
			a.Labelled = append(a.Labelled, fmt.Sprintf("%d %s %s", l.Edge, l.Event, value.PythonList(slices.Concat(value.State{value.String(l.Next.Control)}, l.Next.Values, l.Next.Ghosts))))
		}
		if a.Broken, err = mo.Broken(s); err != nil || !witness {
			return a, err
		}
		a.Witness, err = mo.Witness(s)
		return a, err
	}
	all := slices.Concat(states, stuck)
	want := make([]answer, len(all))
	for i, s := range all {
		if want[i], err = ask(s, i >= len(states)); err != nil {
			t.Fatal(err)
		}
	}

	// Execute
	got := make([]answer, len(all))
	errs := make([]error, len(all))
	var wg sync.WaitGroup
	for i, s := range all {
		wg.Go(func() { got[i], errs[i] = ask(s, i >= len(states)) })
	}
	wg.Wait()

	// Verify
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("at once (-alone +at once):\n%s", diff)
	}
}

// guardFunction is the function of the first atom of a guard of m.
func guardFunction(t *testing.T, m *Model) string {
	t.Helper()
	for _, e := range m.edges {
		for _, c := range e.guard {
			if a, ok := c.(*atom); ok {
				return a.function
			}
		}
	}
	t.Fatal("no guard of an atom")
	return ""
}

// printerLeavingAGuard is the printer whose first atom of a guard the
// environment leaves to Options.Env, and the function of that atom.
func printerLeavingAGuard(t *testing.T) (*Model, glue.Checks, *fakeSide, string) {
	t.Helper()
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	fn := guardFunction(t, m)
	checks.Environment = map[string]glue.Given{fn: {}}
	return m, checks, side, fn
}

func TestAdaptOpenInTheEnvironmentEnvGivesIsTheWalkWithEnv(t *testing.T) {
	for _, open := range []bool{false, true} {
		t.Run(fmt.Sprint(open), func(t *testing.T) {
			// Setup
			m, checks, side, fn := printerLeavingAGuard(t)
			env := map[string]bool{fn: open}
			want, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates, Env: env})
			if err != nil {
				t.Fatal(err)
			}
			mo, err := AdaptOpen(m, checks, side)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := mo.(model.Environment).WithEnvironment(env)
			if err != nil {
				t.Fatal(err)
			}
			states, stuck := reachable(t, got)

			// Verify
			if len(states) != want.States || len(stuck) != len(want.Deadlocks) {
				t.Errorf("%d states, %d stuck; want %d, %d", len(states), len(stuck), want.States, len(want.Deadlocks))
			}
		})
	}
}

func TestAdaptOpenRefusesToExploreUntilTheEnvironmentIsGiven(t *testing.T) {
	// Setup
	m, checks, side, fn := printerLeavingAGuard(t)
	mo, err := AdaptOpen(m, checks, side)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = mo.Initial()

	// Verify
	var undecided *UndecidedError
	if !errors.As(err, &undecided) || !slices.Equal(undecided.Functions, []string{fn}) {
		t.Errorf("Initial() = %v, want nothing deciding %q", err, fn)
	}
}

func TestNeedsSayWhatTheEnvironmentDeclaresAndLeavesToEnv(t *testing.T) {
	// Setup
	yes := true
	checks := glue.Checks{Environment: map[string]glue.Given{"c": {}, "a": {Truth: &yes}, "b": {Function: true}, "d": {}}}

	// Execute
	got := Needs(checks)

	// Verify
	want := model.Needs{Declared: []string{"a", "b", "c", "d"}, LeftToEnv: []string{"c", "d"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Needs (-want +got):\n%s", diff)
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
