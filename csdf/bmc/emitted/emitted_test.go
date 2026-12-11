package emitted_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/emitted"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// newModel is emitted.New of d, mod and the identity "id", which t
// fails of an error.
func newModel(t *testing.T, d emitted.Diagram, mod checks.Module) model.Model {
	t.Helper()
	m, err := emitted.New(d, mod, "id")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// count is the type of the counter: 0 and 1, and 2 beyond the sample.
var count = []model.Typed{{Name: "n", Type: "Count"}}

// counter is a diagram written as code, as the generated package writes
// it: a counter starting at 0, set?v to a value other than its own, stop
// at 1 to any value (its post leaves n open), and from waiting jump?v to
// done only at v = 2, beyond the sample; counted and done end.
func counter() emitted.Diagram {
	return emitted.Diagram{
		States:   []string{"counting", "counted", "waiting", "done"},
		Vars:     map[string][]model.Typed{"counting": count, "counted": count, "waiting": nil, "done": nil},
		Channels: map[string][]string{"set": {"Count"}, "stop": nil, "jump": {"Count"}},
		Init:     "counting",
		Initial: func(emitted.Calls, []*value.Value, []*value.Value, [][]*value.Value) ([][]*value.Value, error) {
			return [][]*value.Value{{value.Int(0)}}, nil
		},
		Edges: []emitted.Edge{
			{Src: "counting", Dst: "counting", Channel: "set", Fields: []model.Field{{Name: "v"}}, Received: []model.Typed{{Name: "v", Type: "Count"}},
				Step: func(_ emitted.Calls, vars, fields []*value.Value, chosen [][]*value.Value) ([][]*value.Value, error) {
					if value.Equal(fields[0], vars[0]) {
						return nil, nil
					}
					return [][]*value.Value{{fields[0]}}, nil
				},
				Guard: func(_ emitted.Calls, vars, fields []*value.Value) ([][]*bool, error) {
					return [][]*bool{{new(!value.Equal(fields[0], vars[0]))}}, nil
				}, Label: model.Edge{Channel: "set", Fields: []model.Field{{Name: "v"}}, SelfLoop: true}},
			{Src: "counting", Dst: "counted", Channel: "stop", Chosen: count,
				Step: func(_ emitted.Calls, vars, _ []*value.Value, chosen [][]*value.Value) ([][]*value.Value, error) {
					if !value.Equal(vars[0], value.Int(1)) {
						return nil, nil
					}
					return chosen, nil
				},
				Guard: func(_ emitted.Calls, vars, _ []*value.Value) ([][]*bool, error) {
					return [][]*bool{{new(value.Equal(vars[0], value.Int(1)))}}, nil
				}, Label: model.Edge{Channel: "stop"}},
			{Src: "waiting", Dst: "done", Channel: "jump", Fields: []model.Field{{Name: "v"}}, Received: []model.Typed{{Name: "v", Type: "Count"}},
				Step: func(_ emitted.Calls, _, fields []*value.Value, _ [][]*value.Value) ([][]*value.Value, error) {
					if !value.Equal(fields[0], value.Int(2)) {
						return nil, nil
					}
					return [][]*value.Value{{}}, nil
				},
				Guard: func(_ emitted.Calls, _, fields []*value.Value) ([][]*bool, error) {
					return [][]*bool{{new(value.Equal(fields[0], value.Int(2)))}}, nil
				}, Label: model.Edge{Channel: "jump", Fields: []model.Field{{Name: "v"}}}},
		},
		Ends:    []string{"counted", "done"},
		Removed: map[string][]string{"cone": {"k"}},
	}
}

// module is the checks module of the counter: Count a sample, the ghost
// sets counting each set, and the invariant that n is below 1.
func module() checks.Module {
	return checks.Module{
		Types: map[string]checks.Domain{"Count": checks.Sample(checks.Listed(value.Int(0), value.Int(1)), checks.Listed(value.Int(2)))},
		Ghosts: []checks.Ghost{{Name: "sets", Initial: value.Int(0), Updates: map[string]checks.Update{
			"set": {Reads: []string{"sets"}, Fn: func(b glue.Binding) *value.Value { return spec.Add(b["sets"], value.Int(1)) }},
		}}},
		Invariants: []checks.Invariant{{Name: "n < 1", Reads: []string{"n"}, Holds: func(b glue.Binding) bool { return spec.Lt(b["n"], value.Int(1)) }}},
	}
}

func state(control string, n, sets int64) model.State {
	return model.State{Control: control, Values: []*value.Value{value.Int(n)}, Ghosts: []*value.Value{value.Int(sets)}}
}

var eq = cmp.Comparer(value.Equal)

func newCounter(t *testing.T) model.Model {
	t.Helper()
	return newModel(t, counter(), module())
}

func TestInitialAreTheStartsOfTheStartPostWithTheGhostsInitial(t *testing.T) {
	// Setup
	m := newCounter(t)

	// Execute
	got, err := m.Initial(t.Context())

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]model.State{state("counting", 0, 0)}, got, eq); diff != "" {
		t.Errorf("Initial (-want +got):\n%s", diff)
	}
}

func TestLabelledTransitionsTakeEachEdgeOfTheValuesTheSourcesGiveEachWithTheLeavesOfItsGuard(t *testing.T) {
	given := model.Sources{
		Inputs: func(context.Context, model.State, string) ([][]*value.Value, error) {
			return [][]*value.Value{{value.Int(2)}}, nil
		},
		Choose: func(context.Context, model.State, int) ([][]*value.Value, error) {
			return [][]*value.Value{{value.Int(7)}}, nil
		},
	}
	own := func(m model.Model) model.Sources { return model.Own(m) }
	for name, c := range map[string]struct {
		s    model.State
		src  func(model.Model) model.Sources
		want []model.Labelled
	}{
		"the model's own sources, the guard dropping the value of n": {state("counting", 0, 0), own, []model.Labelled{
			{Transition: model.Transition{Event: "set(v=1)", Next: state("counting", 1, 1)}, Edge: 0, Values: []*value.Value{value.Int(1)}, Guard: [][]*bool{{new(true)}}},
		}},
		"a post leaving n open, of the chooser": {state("counting", 1, 0), own, []model.Labelled{
			{Transition: model.Transition{Event: "set(v=0)", Next: state("counting", 0, 1)}, Edge: 0, Values: []*value.Value{value.Int(0)}, Guard: [][]*bool{{new(true)}}},
			{Transition: model.Transition{Event: "stop", Next: state("counted", 0, 0)}, Edge: 1, Values: []*value.Value{}, Guard: [][]*bool{{new(true)}}},
			{Transition: model.Transition{Event: "stop", Next: state("counted", 1, 0)}, Edge: 1, Values: []*value.Value{}, Guard: [][]*bool{{new(true)}}},
		}},
		"sources given, beyond the sample": {state("counting", 1, 0), func(model.Model) model.Sources { return given }, []model.Labelled{
			{Transition: model.Transition{Event: "set(v=2)", Next: state("counting", 2, 1)}, Edge: 0, Values: []*value.Value{value.Int(2)}, Guard: [][]*bool{{new(true)}}},
			{Transition: model.Transition{Event: "stop", Next: state("counted", 7, 0)}, Edge: 1, Values: []*value.Value{}, Guard: [][]*bool{{new(true)}}},
		}},
		"an end edge, as ✓": {state("counted", 1, 0), own, []model.Labelled{
			{Transition: model.Transition{Event: model.Tick, Next: model.Terminated}, Edge: -1},
		}},
		"after ✓, none": {model.Terminated, own, nil},
	} {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := newCounter(t)
			src := c.src(m)

			// Execute
			got, err := m.LabelledTransitions(t.Context(), c.s, src)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got, eq); diff != "" {
				t.Errorf("LabelledTransitions (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLabelledTransitionsEvaluateNoGuardLeavesOfAnEdgeNotTaken(t *testing.T) {
	// Setup
	d := counter()
	d.Edges[1].Guard = func(emitted.Calls, []*value.Value, []*value.Value) ([][]*bool, error) {
		return nil, errors.New("a leaf the guard would not evaluate")
	}
	m := newModel(t, d, module())

	// Execute
	_, err := m.LabelledTransitions(t.Context(), state("counting", 0, 0), model.Own(m))

	// Verify
	if err != nil {
		t.Errorf("LabelledTransitions error = %v, want the leaves of stop, not taken at n = 0, not evaluated", err)
	}
}

func TestLabelledTransitionsRefuseATakenEdgeGivingNoGuardLeaves(t *testing.T) {
	// Setup
	d := counter()
	d.Edges[0].Guard = nil
	m := newModel(t, d, module())

	// Execute
	_, err := m.LabelledTransitions(t.Context(), state("counting", 0, 0), model.Own(m))

	// Verify
	if err == nil {
		t.Error("LabelledTransitions error = nil, want an edge of no Guard refused")
	}
}

func TestLabelledTransitionsRefuseATupleOfAnotherLengthThanTheFieldsReceived(t *testing.T) {
	// Setup
	m := newCounter(t)
	src := model.Own(m)
	src.Inputs = func(context.Context, model.State, string) ([][]*value.Value, error) { return [][]*value.Value{{}}, nil }

	// Execute
	_, err := m.LabelledTransitions(t.Context(), state("counting", 0, 0), src)

	// Verify
	if err == nil {
		t.Error("LabelledTransitions error = nil, want the tuple refused")
	}
}

func TestInputsAreTheProductOfTheSamplesOfTheFieldsAChannelReceives(t *testing.T) {
	// Setup
	m := newCounter(t)

	// Execute
	set, err1 := m.Inputs(t.Context(), state("counting", 0, 0), "set")
	stop, err2 := m.Inputs(t.Context(), state("counting", 0, 0), "stop")

	// Verify
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	if diff := cmp.Diff([][]*value.Value{{value.Int(0)}, {value.Int(1)}}, set, eq); diff != "" {
		t.Errorf("Inputs(set) (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([][]*value.Value{{}}, stop, eq); diff != "" {
		t.Errorf("Inputs(stop) (-want +got):\n%s", diff)
	}
}

// takes is a diagram written as code of an edge receiving take?job?v,
// job given by an input function of n, the job after it and the one after
// that but n + v, and v of its type; and of another edge of take
// receiving job given by a function giving n alone, v again of its type.
func takes() emitted.Diagram {
	received := []model.Typed{{Name: "job", Type: "Count"}, {Name: "v", Type: "Count"}}
	fields := []model.Field{{Name: "job"}, {Name: "v"}}
	return emitted.Diagram{
		States:   []string{"taking"},
		Vars:     map[string][]model.Typed{"taking": count},
		Channels: map[string][]string{"take": {"Count", "Count"}},
		Init:     "taking",
		Edges: []emitted.Edge{
			{Src: "taking", Dst: "taking", Channel: "take", Fields: fields, Received: received,
				Given: []emitted.Given{{Fields: []int{0}, Valuations: func(_ emitted.Calls, vars, fields []*value.Value) ([][]*value.Value, error) {
					return [][]*value.Value{{spec.Add(vars[0], value.Int(1))}, {spec.Add(vars[0], fields[1])}}, nil
				}}}},
			{Src: "taking", Dst: "taking", Channel: "take", Fields: fields, Received: received,
				Given: []emitted.Given{{Fields: []int{0}, Valuations: func(_ emitted.Calls, vars, _ []*value.Value) ([][]*value.Value, error) {
					return [][]*value.Value{{vars[0]}}, nil
				}}}},
		},
	}
}

func TestInputsAreTheValuationsOfTheInputFunctionsOfEachEdgeOfAChannel(t *testing.T) {
	// Setup
	m := newModel(t, takes(), module())

	// Execute
	got, err := m.Inputs(t.Context(), state("taking", 1, 0), "take")

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	ints := func(a, b int64) []*value.Value { return []*value.Value{value.Int(a), value.Int(b)} }
	want := [][]*value.Value{ints(2, 0), ints(1, 0), ints(2, 1), ints(1, 1)}
	if diff := cmp.Diff(want, got, eq); diff != "" {
		t.Errorf("Inputs(take) (-want +got):\n%s", diff)
	}
}

func TestGivesSaysWhetherTheFieldsAreAValuationOfTheInputFunction(t *testing.T) {
	// Setup
	jobs := func(ins []*value.Value) ([][]*value.Value, error) {
		return [][]*value.Value{{ins[0], value.Int(0)}, {ins[0], value.Int(1)}}, nil
	}
	for name, c := range map[string]struct {
		fields []*value.Value
		want   bool
	}{
		"a valuation":   {[]*value.Value{value.Int(5), value.Int(1)}, true},
		"no valuation":  {[]*value.Value{value.Int(5), value.Int(2)}, false},
		"another input": {[]*value.Value{value.Int(4), value.Int(0)}, false},
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := emitted.Calls{}.Gives(jobs, []*value.Value{value.Int(5)}, c.fields)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("Gives = %v, want %v", got, c.want)
			}
		})
	}
}

func TestWitnessIsTheFirstStepAValueBeyondTheSampleEnables(t *testing.T) {
	// Setup
	m := newCounter(t)
	waiting := model.State{Control: "waiting", Values: []*value.Value{}, Ghosts: []*value.Value{value.Int(0)}}

	// Execute
	pairs, err1 := m.LabelledTransitions(t.Context(), waiting, model.Own(m))
	got, err2 := m.Witness(t.Context(), waiting)

	// Verify
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	if len(pairs) != 0 {
		t.Errorf("LabelledTransitions(waiting) = %v, want none of the sample", pairs)
	}
	if got != "jump(v=2)" {
		t.Errorf("Witness(waiting) = %q, want jump(v=2)", got)
	}
}

func TestBrokenAreTheInvariantsBrokenAtAState(t *testing.T) {
	// Setup
	m := newCounter(t)

	// Execute
	got, err := m.Broken(t.Context(), state("counting", 1, 0))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"n < 1"}, got); diff != "" {
		t.Errorf("Broken (-want +got):\n%s", diff)
	}
}

func TestSchemaIsTheLayoutOfTheDiagramAndWhatEachEdgeChooses(t *testing.T) {
	// Setup
	m := newCounter(t)

	// Execute
	got := m.Schema()

	// Verify
	want := model.Schema{
		States:   []string{"counting", "counted", "waiting", "done"},
		Vars:     map[string][]model.Typed{"counting": count, "counted": count, "waiting": nil, "done": nil},
		Channels: map[string][]string{"set": {"Count"}, "stop": nil, "jump": {"Count"}},
		Ghosts:   []string{"sets"},
		Chosen:   [][]model.Typed{nil, count, nil},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Schema (-want +got):\n%s", diff)
	}
}

func TestLabelsAreTheEdgesAndWhatWasRemoved(t *testing.T) {
	// Setup
	m := newCounter(t)

	// Execute
	edges, removed := m.Edges(), m.Removed()

	// Verify
	if len(edges) != 3 || edges[0].Channel != "set" || !edges[0].SelfLoop {
		t.Errorf("Edges = %v, want the labels of the three edges", edges)
	}
	if diff := cmp.Diff(map[string][]string{"cone": {"k"}}, removed); diff != "" {
		t.Errorf("Removed (-want +got):\n%s", diff)
	}
}

func TestValuesAreUnboundedOfAnOnDemandRecord(t *testing.T) {
	// Setup
	mod := module()
	mod.Types["Big"] = checks.OnDemandRecord(checks.Field{Name: "n", Domain: checks.Listed(value.Int(0))})
	m := newModel(t, counter(), mod)

	// Execute
	_, err := m.Values(t.Context(), "Big")

	// Verify
	if !errors.Is(err, model.ErrUnbounded) {
		t.Errorf("Values(Big) error = %v, want model.ErrUnbounded", err)
	}
}

// allowed is the counter whose set?v is taken only where the function of
// the environment Allowed($_0) holds of v.
func allowed() emitted.Diagram {
	d := counter()
	step := d.Edges[0].Step
	d.Edges[0].Step = func(c emitted.Calls, vars, fields []*value.Value, chosen [][]*value.Value) ([][]*value.Value, error) {
		ok, err := c.Decide("Allowed($_0)", fields[0])
		if err != nil || !ok {
			return nil, err
		}
		return step(c, vars, fields, chosen)
	}
	return d
}

func TestNewRefusesASentFieldNamingNoVariableOfItsSource(t *testing.T) {
	// Setup
	d := counter()
	d.Edges[1].Fields = []model.Field{{Name: "x", Send: true}}

	// Execute
	_, err := emitted.New(d, module(), "id")

	// Verify
	var sent *emitted.SentFieldError
	if !errors.As(err, &sent) || *sent != (emitted.SentFieldError{Edge: 1, Src: "counting", Dst: "counted", Field: "x"}) {
		t.Errorf("New error = %v, want the SentFieldError of x on the edge 1", err)
	}
}

func TestASentFieldIsTheVariableOfItsNameInTheSource(t *testing.T) {
	// Setup
	d := counter()
	d.Edges[1].Fields = []model.Field{{Name: "n", Send: true}}
	d.Edges[1].Label.Fields = d.Edges[1].Fields
	m := newModel(t, d, module())

	// Execute
	got, err := m.LabelledTransitions(t.Context(), state("counting", 1, 0), model.Own(m))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1].Event != "stop(n=1)" || !value.Equal(got[1].Values[0], value.Int(1)) {
		t.Errorf("LabelledTransitions = %v, want stop(n=1) of n sent", got)
	}
}
func TestCountingCountsTheWorkEachEdgeDoesAsItIsAsked(t *testing.T) {
	// Setup
	d := counter()
	d.Edges[0].Described = "counting --> counting : set?v"
	d.Edges[1].Described = "counting --> counted : stop"
	d.Edges[0].Step = func(c emitted.Calls, vars, fields []*value.Value, _ [][]*value.Value) ([][]*value.Value, error) {
		c.Conjunct()
		if value.Equal(fields[0], vars[0]) {
			return nil, nil
		}
		c.Held()
		c.Checked()
		return [][]*value.Value{{fields[0]}}, nil
	}
	m, stats := newModel(t, d, module()).Counting()

	// Execute
	_, err := m.LabelledTransitions(t.Context(), state("counting", 0, 0), model.Own(m))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	got, err := stats()
	if err != nil {
		t.Fatal(err)
	}
	want := []report.EdgeStats{
		{Edge: "counting --> counting : set?v", Index: 0, Tried: 2, PrunedBy: map[string]int{}, GuardEvaluated: 2, GuardHeld: 1, Checked: 1, Successors: 1, Ranged: []string{"?v"}},
		{Edge: "counting --> counted : stop", Index: 1, Tried: 1, PrunedBy: map[string]int{}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("stats (-want +got):\n%s", diff)
	}
}

func TestAWitnessIsNotCounted(t *testing.T) {
	// Setup
	m, stats := newModel(t, counter(), module()).Counting()
	waiting := model.State{Control: "waiting", Values: []*value.Value{}, Ghosts: []*value.Value{value.Int(0)}}

	// Execute
	_, err := m.Witness(t.Context(), waiting)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if got, err := stats(); err != nil || len(got) != 0 {
		t.Errorf("stats = %v, %v, want none", got, err)
	}
}

func TestTheBoundedModelCheckerRefusesWhatAnEmittedModelDoesNotGive(t *testing.T) {
	tests := map[string]struct {
		options bmc.Options
		want    error
	}{
		"--symmetry of a diagram not annotated": {bmc.Options{MaxStates: 10, Jobs: 1, Symmetry: true}, bmc.ErrNotRenaming},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := newModel(t, counter(), module())

			// Execute
			_, err := bmc.Run(t.Context(), m, tc.options)

			// Verify
			if !errors.Is(err, tc.want) {
				t.Errorf("bmc.Run error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestTheModelOfADiagramAnnotatedWithItsSymmetryRenamesAStateByIt(t *testing.T) {
	// Setup: the counter's n read as an ID of the group a, b.
	d := counter()
	d.Symmetry = &core.Symmetry{Groups: [][]string{{"a", "b"}}, Names: []string{"n"}, Fields: []string{}, Maps: []string{}}
	m := newModel(t, d, module())
	of := func(id string) model.State {
		return model.State{Control: "counting", Values: []*value.Value{value.String(id)}, Ghosts: []*value.Value{value.Int(0)}}
	}
	representative, err := m.Symmetric()
	if err != nil || representative == nil {
		t.Fatalf("Symmetric = %v, %v", representative, err)
	}

	// Execute
	a, errA := representative(of("a"))
	b, errB := representative(of("b"))

	// Assert
	if err := errors.Join(errA, errB); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(a, b, eq); diff != "" {
		t.Errorf("the representatives differ (-a +b):\n%s", diff)
	}
}

func TestADefinitionSeesAnInstanceAsItsFamilyShowsIt(t *testing.T) {
	// Setup
	d := counter()
	d.Seen = map[string]value.Seen{"on": {At: []string{"on"}, Views: []string{"on"}}}
	var got []*value.Value
	d.Edges[0].Given = []emitted.Given{{Fields: []int{0}, Valuations: func(c emitted.Calls, vars, _ []*value.Value) ([][]*value.Value, error) {
		got = c.Seen([]*value.Value{value.Map(value.Entry{Key: value.String("a"), Val: value.Rec("on", value.Map())})})
		return [][]*value.Value{{value.Int(0)}}, nil
	}}}
	m := newModel(t, d, module())

	// Execute
	_, err := m.Inputs(t.Context(), state("counting", 0, 0), "set")

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := value.Map(value.Entry{Key: value.String("a"), Val: value.Instance(value.Map(), []string{"on"}, []string{"on"})})
	if len(got) != 1 || !value.Equal(got[0], want) {
		t.Errorf("Seen = %v, want %v", got, want)
	}
}

func TestLeavesAreThoseOfTheGuardOfAnEdgeTakenOrNotOfTheReceivedValuesGiven(t *testing.T) {
	for name, c := range map[string]struct {
		s        model.State
		edge     int
		received []*value.Value
		want     [][]*bool
	}{
		"an edge its guard enables":  {state("counting", 0, 0), 0, []*value.Value{value.Int(1)}, [][]*bool{{new(true)}}},
		"an edge its guard disables": {state("counting", 0, 0), 0, []*value.Value{value.Int(0)}, [][]*bool{{new(false)}}},
		"an edge receiving nothing":  {state("counting", 0, 0), 1, nil, [][]*bool{{new(false)}}},
	} {
		t.Run(name, func(t *testing.T) {
			// Setup
			leaves := newCounter(t).Leaves()

			// Execute
			got, err := leaves(t.Context(), c.s, c.edge, c.received)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("Leaves (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLeavesRefuseAnEdgeNotOutOfTheStateOrValuesNotOnePerReceivedField(t *testing.T) {
	for name, c := range map[string]struct {
		s        model.State
		edge     int
		received []*value.Value
		want     string
	}{
		"an edge out of another state": {state("counting", 0, 0), 2, []*value.Value{value.Int(2)}, "the edge 2 is out of waiting, not counting"},
		"no edge of the index":         {state("counting", 0, 0), 3, nil, "no edge 3"},
		"too few values":               {state("counting", 0, 0), 0, nil, "the edge 0 receives 1 fields, but 0 values are given"},
	} {
		t.Run(name, func(t *testing.T) {
			// Setup
			leaves := newCounter(t).Leaves()

			// Execute
			_, err := leaves(t.Context(), c.s, c.edge, c.received)

			// Verify
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Leaves error = %v, want one holding %q", err, c.want)
			}
		})
	}
}
