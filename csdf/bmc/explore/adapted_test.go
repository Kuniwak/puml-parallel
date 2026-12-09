package explore

import (
	"context"
	"errors"
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// reachable are the states of mo reachable from its initial states, breadth
// first, and those with no pair, in the order met.
func reachable(t *testing.T, mo model.Model) (states, stuck []model.State) {
	t.Helper()
	initial, err := mo.Initial(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	isStuck := func(_ model.State, ts []model.Transition) (bool, error) { return len(ts) == 0, nil }
	r, err := bfs.Traverse(initial, math.MaxInt, 1, bfs.AsItIs, func(s model.State) ([]model.Transition, error) { return model.Transitions(t.Context(), mo, s) }, model.Transition.Follow, bfs.Every[model.Transition], isStuck, func(id int, stuckAt bool, r *bfs.Record[model.Transition]) error {
		if stuckAt {
			stuck = append(stuck, r.State(id))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for id := range r.Len() {
		states = append(states, r.State(id))
	}
	return states, stuck
}

// adaptedPrinter is the model of testdata/printer_formal.json, the
// diagram m, whose side breaks the invariants broken at every state.
func adaptedPrinter(t *testing.T, broken ...string) (*Model, *Adapted) {
	t.Helper()
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	for _, n := range broken {
		checks.Invariants = append(checks.Invariants, glue.Invariant{Name: n})
	}
	side.invariants = func(glue.Binding) []string { return broken }
	mo, err := Adapt(m, checks, CachedSides(side), nil, "", NoSymmetry)
	if err != nil {
		t.Fatal(err)
	}
	return m, mo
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
	mo, err := Adapt(m, checks, CachedSides(side), nil, "", NoSymmetry)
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
	mo, err := Adapt(m, checks, CachedSides(side), nil, "", NoSymmetry)
	if err != nil {
		t.Fatal(err)
	}
	states, _ := reachable(t, mo)

	// Execute
	pairs := make([][]model.Transition, len(states))
	for i, s := range states {
		if pairs[i], err = model.Transitions(t.Context(), mo, s); err != nil {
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
	m, mo := adaptedPrinter(t)
	initial, err := mo.Initial(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	ls, err := mo.LabelledTransitions(t.Context(), initial[0], model.Own(mo))
	if err != nil {
		t.Fatal(err)
	}
	ts, err := model.Transitions(t.Context(), mo, initial[0])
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
	_, mo := adaptedPrinter(t)
	initial, err := mo.Initial(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := mo.Inputs(t.Context(), initial[0], "印刷")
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
	_, mo := adaptedPrinter(t, "never")
	initial, err := mo.Initial(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := mo.Broken(t.Context(), initial[0])
	if err != nil {
		t.Fatal(err)
	}

	// Verify
	if diff := cmp.Diff([]string{"never"}, got); diff != "" {
		t.Errorf("broken (-want +got):\n%s", diff)
	}
}

// pairs are the pairs out of s, asked with ctx, each as its event and next state.
func pairs(ctx context.Context, mo *Adapted, s model.State, _ bool) ([]string, error) {
	ts, err := model.Transitions(ctx, mo, s)
	var out []string
	for _, tr := range ts {
		out = append(out, tr.Event+" "+value.PythonList(tr.Next.Key()))
	}
	return out, err
}

// labelsBreaksAndWitness are what the further parts a visitor asks answer
// of s: each labelled pair as its edge, event and next state, the
// invariants broken and, of a stuck state, the witness.
func labelsBreaksAndWitness(ctx context.Context, mo *Adapted, s model.State, stuck bool) ([]string, error) {
	ls, err := mo.LabelledTransitions(ctx, s, model.Own(mo))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range ls {
		out = append(out, fmt.Sprintf("%d %s %s", l.Edge, l.Event, value.PythonList(l.Next.Key())))
	}
	broken, err := mo.Broken(ctx, s)
	if err != nil || !stuck {
		return append(out, broken...), err
	}
	witness, err := mo.Witness(ctx, s)
	return append(append(out, broken...), witness), err
}

func TestAdaptedAnswersFromManyGoroutinesAsFromOne(t *testing.T) {
	tests := map[string]func(ctx context.Context, mo *Adapted, s model.State, stuck bool) ([]string, error){
		"the pairs":                            pairs,
		"the labels, the breaks and witnesses": labelsBreaksAndWitness,
	}
	for name, ask := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			_, mo := adaptedPrinter(t, "never")
			states, stuck := reachable(t, mo)
			all := slices.Concat(states, stuck)
			want := make([][]string, len(all))
			for i, s := range all {
				var err error
				if want[i], err = ask(t.Context(), mo, s, i >= len(states)); err != nil {
					t.Fatal(err)
				}
			}

			// Execute
			got := make([][]string, len(all))
			errs := make([]error, len(all))
			var wg sync.WaitGroup
			for i, s := range all {
				wg.Go(func() { got[i], errs[i] = ask(t.Context(), mo, s, i >= len(states)) })
			}
			wg.Wait()

			// Verify
			if err := errors.Join(errs...); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("at once (-alone +at once):\n%s", diff)
			}
		})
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
			mo, err := AdaptOpen(m, checks, CachedSides(side), "", NoSymmetry)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := mo.WithEnvironment(env)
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
	mo, err := AdaptOpen(m, checks, CachedSides(side), "", NoSymmetry)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = mo.Initial(t.Context())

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
	got := needsOf(checks)

	// Verify
	want := model.Needs{Declared: []string{"a", "b", "c", "d"}, LeftToEnv: []string{"c", "d"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Needs (-want +got):\n%s", diff)
	}
}

func TestAdaptedGivesTheChannelAndFieldsOfEachEdgeAndTheirValuesOfEachPair(t *testing.T) {
	// Setup
	m, mo := adaptedPrinter(t)
	initial, err := mo.Initial(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	ls, err := mo.LabelledTransitions(t.Context(), initial[0], model.Own(mo))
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

func TestAdaptedValuesAreTheValuesOfATypeOrUnboundedOfAnOnDemandRecord(t *testing.T) {
	// Setup
	m := load(t, "testdata/printer_formal.json")
	checks, side := printerSide()
	checks.Types["Job"] = glue.Type{Domain: glue.Domain{OnDemandRecord: map[string]glue.Domain{}}}
	mo, err := Adapt(m, checks, CachedSides(side), nil, "", NoSymmetry)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	sizes, sizesErr := mo.Values(t.Context(), "JobSize")
	_, jobErr := mo.Values(t.Context(), "Job")
	_, noneErr := mo.Values(t.Context(), "None")

	// Verify
	if sizesErr != nil {
		t.Fatal(sizesErr)
	}
	if diff := cmp.Diff([]string{"1", "2", "3"}, texts(sizes)); diff != "" {
		t.Errorf("Values(JobSize) (-want +got):\n%s", diff)
	}
	if !errors.Is(jobErr, model.ErrUnbounded) {
		t.Errorf("Values(Job) error = %v, want model.ErrUnbounded", jobErr)
	}
	if noneErr == nil || errors.Is(noneErr, model.ErrUnbounded) {
		t.Errorf("Values(None) error = %v, want an error of no type", noneErr)
	}
}

// texts are the values vs, each as it prints.
func texts(vs []*value.Value) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.String()
	}
	return out
}

func TestCountingCountsWhatEachEdgeTookAsTheWalkWithStats(t *testing.T) {
	tests := map[string]bool{"alone": false, "at once": true}
	for name, atOnce := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "testdata/printer_formal.json")
			checks, side := printerSide()
			want, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates, Stats: true})
			if err != nil {
				t.Fatal(err)
			}
			_, plain := adaptedPrinter(t)
			states, _ := reachable(t, plain)
			_, mo := adaptedPrinter(t)

			// Execute
			counted, stats := mo.Counting()
			errs := make([]error, len(states))
			var wg sync.WaitGroup
			for i, s := range states {
				ask := func() { _, errs[i] = counted.LabelledTransitions(t.Context(), s, model.Sources{}) }
				if atOnce {
					wg.Go(ask)
				} else {
					ask()
				}
			}
			wg.Wait()
			got, err := stats()

			// Verify
			if err := errors.Join(append(errs, err)...); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want.Stats, got); diff != "" {
				t.Errorf("stats (-walk +model):\n%s", diff)
			}
		})
	}
}
