package bfs

import (
	"fmt"
	"testing"
	"time"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func state(c string) model.State {
	return model.State{Control: c, Values: []*value.Value{}, Ghosts: []*value.Value{}}
}

// diamond is a → b, a → c, b → d, c → d, d with ✓.
var diamond = map[string][]model.Transition{
	"a": {{Event: "x", Next: state("b")}, {Event: "y", Next: state("c")}},
	"b": {{Event: "z", Next: state("d")}},
	"c": {{Event: "w", Next: state("d")}},
	"d": {{Event: model.Tick, Next: model.Terminated}},
}

func ask(s model.State) ([]model.Transition, error) { return diamond[s.Control], nil }

// visited is what a fold saw of a state: its control state, the visitor's
// answer and the events reaching it.
type visited struct {
	Control string
	Answer  int
	Path    []string
}

func traverse(t *testing.T, maxStates, jobs int, key Key) ([]visited, *Record[model.Transition]) {
	t.Helper()
	var got []visited
	visit := func(_ model.State, ts []model.Transition) (int, error) { return len(ts), nil }
	fold := func(id int, n int, r *Record[model.Transition]) error {
		path := []string{}
		for _, t := range r.Path(id) {
			path = append(path, t.Event)
		}
		got = append(got, visited{Control: r.State(id).Control, Answer: n, Path: path})
		return nil
	}
	r, err := Traverse([]model.State{state("a")}, maxStates, jobs, key, ask, model.Transition.Follow, Every[model.Transition], visit, fold)
	if err != nil {
		t.Fatal(err)
	}
	return got, r
}

func TestTraverseFoldsTheVisitorsAnswersInBreadthFirstOrderWithTheFirstPathToEachState(t *testing.T) {
	for _, jobs := range []int{1, 3} {
		// Execute
		got, r := traverse(t, 100, jobs, AsItIs)

		// Verify
		want := []visited{
			{"a", 2, []string{}},
			{"b", 1, []string{"x"}},
			{"c", 1, []string{"y"}},
			{"d", 1, []string{"x", "z"}},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("jobs %d (-want +got):\n%s", jobs, diff)
		}
		if r.Truncated || r.Len() != 4 {
			t.Errorf("jobs %d: truncated %t, %d states; want false, 4", jobs, r.Truncated, r.Len())
		}
	}
}

func TestTraverseVisitsEveryStateItAddedWhenTheBoundStopsIt(t *testing.T) {
	// Execute
	got, r := traverse(t, 2, 1, AsItIs)

	// Verify
	want := []visited{{"a", 2, []string{}}, {"b", 1, []string{"x"}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
	if !r.Truncated {
		t.Error("not truncated, want truncated")
	}
}

func TestTraverseVisitsTheStatesAskedAtOnceFromAsManyGoroutines(t *testing.T) {
	// Setup: b and c are asked at once with 2 jobs; the visit of each
	// waits until the other has begun, which visits one at a time never
	// see.
	begun := map[string]chan struct{}{"b": make(chan struct{}), "c": make(chan struct{})}
	other := map[string]string{"b": "c", "c": "b"}
	visit := func(s model.State, ts []model.Transition) (int, error) {
		ch, ok := begun[s.Control]
		if !ok {
			return len(ts), nil
		}
		close(ch)
		select {
		case <-begun[other[s.Control]]:
			return len(ts), nil
		case <-time.After(5 * time.Second):
			return 0, fmt.Errorf("the visit of %s did not overlap the visit of %s", s.Control, other[s.Control])
		}
	}
	var folded []string
	fold := func(id int, _ int, r *Record[model.Transition]) error {
		folded = append(folded, r.State(id).Control)
		return nil
	}

	// Execute
	_, err := Traverse([]model.State{state("a")}, 100, 2, AsItIs, ask, model.Transition.Follow, Every[model.Transition], visit, fold)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"a", "b", "c", "d"}, folded); diff != "" {
		t.Errorf("folded (-want +got):\n%s", diff)
	}
}

func TestTraverseTellsStatesByTheKeyKeepingTheFirstMet(t *testing.T) {
	// Setup
	bAndCAreOne := func(s model.State) (value.State, error) {
		if s.Control == "c" {
			return state("b").Key(), nil
		}
		return s.Key(), nil
	}

	// Execute
	got, _ := traverse(t, 100, 1, bAndCAreOne)

	// Verify
	want := []visited{
		{"a", 2, []string{}},
		{"b", 1, []string{"x"}},
		{"d", 1, []string{"x", "z"}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestTraverseRefusesAStateItsKeyRefuses(t *testing.T) {
	// Setup
	refusingD := func(s model.State) (value.State, error) {
		if s.Control == "d" {
			return nil, fmt.Errorf("no key of d")
		}
		return s.Key(), nil
	}
	visit := func(model.State, []model.Transition) (int, error) { return 0, nil }
	fold := func(int, int, *Record[model.Transition]) error { return nil }

	// Execute
	_, err := Traverse([]model.State{state("a")}, 100, 1, refusingD, ask, model.Transition.Follow, Every[model.Transition], visit, fold)

	// Verify
	if err == nil || err.Error() != "no key of d" {
		t.Errorf("Traverse() error = %v, want no key of d", err)
	}
}

func TestByRepresentativeTellsAStateByItsRepresentative(t *testing.T) {
	tests := map[string]struct {
		representative model.Representative
		want           value.State
		wantErr        string
	}{
		"its representative": {representative: func(model.State) (model.State, error) { return state("b"), nil }, want: state("b").Key()},
		"a refusal":          {representative: func(model.State) (model.State, error) { return model.State{}, fmt.Errorf("no") }, wantErr: "no"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := ByRepresentative(tc.representative)(state("c"))

			// Verify
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || !got.Equal(tc.want) {
				t.Errorf("= %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
