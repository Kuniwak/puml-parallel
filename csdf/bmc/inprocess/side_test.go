package inprocess

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// The walk takes a Side.
var _ explore.Side = (*Side)(nil)

// lessThan is the atom $_0 < $_1, and next the atom $_1' == $_0 + 1.
var (
	lessThan = clause.AtomWire{Text: []string{"", " < ", ""}, Holes: []int{0, 1}, Primed: []bool{false, false}}
	next     = clause.AtomWire{Text: []string{"", " == ", " + 1"}, Holes: []int{1, 0}, Primed: []bool{false, true}}
)

func TestKeyWritesAnAtomWithItsHolesAndWhichArePrimed(t *testing.T) {
	tests := map[string]struct {
		atom clause.AtomWire
		want string
	}{
		"a guard": {atom: lessThan, want: "$_0 < $_1"},
		"a post":  {atom: next, want: "$_1' == $_0 + 1"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := Key(tc.atom); got != tc.want {
				t.Errorf("Key = %q, want %q", got, tc.want)
			}
		})
	}
}

func aSide() *Side {
	atoms := Atoms{
		Guards: map[string]Guard{Key(lessThan): func(args []*value.Value) (bool, error) {
			return args[0].BigInt().Cmp(args[1].BigInt()) < 0, nil
		}},
		Posts: map[string]Post{Key(next): func(before []*value.Value) ([][]*value.Value, error) {
			return [][]*value.Value{{value.Int(before[0].BigInt().Int64() + 1)}}, nil
		}},
		Inputs: map[string]Input{"Jobs": func(ins []*value.Value) ([][]*value.Value, error) {
			return Valuations(value.Tuple(value.Tuple(ins[0], value.String("a")))), nil
		}},
	}
	module := checks.Module{
		Ghosts: []checks.Ghost{{Name: "g", Initial: value.Int(0), Updates: map[string]checks.Update{
			"e": {Reads: []string{"g"}, Fn: func(b glue.Binding) *value.Value { return value.Int(b["g"].BigInt().Int64() + 1) }},
		}}},
		Invariants:  []checks.Invariant{{Name: "small", Reads: []string{"g"}, Holds: func(b glue.Binding) bool { return b["g"].BigInt().Int64() < 1 }}},
		Environment: map[string]checks.Given{"it rains": checks.Truth(true), "f($_0)": checks.Apply(func(args ...*value.Value) *value.Value { return args[0] })},
	}
	return New(atoms, module)
}

func TestTheSideAnswersEachListOfValues(t *testing.T) {
	s := aSide()
	one, two, three := value.Int(1), value.Int(2), value.Int(3)
	yes := true

	guards, err := s.Guard(lessThan, [][]*value.Value{{one, two}, {two, one}})
	if err != nil || !cmp.Equal(guards, []bool{true, false}) {
		t.Errorf("Guard = %v, %v", guards, err)
	}
	posts, err := s.Post(next, [][]*value.Value{{two}})
	if err != nil || !cmp.Equal(posts, [][][]*value.Value{{{three}}}, cmp.Comparer(value.Equal)) {
		t.Errorf("Post = %v, %v", posts, err)
	}
	decided, err := s.Decide("it rains", [][]*value.Value{{}})
	if err != nil || !cmp.Equal(decided, []*bool{&yes}) {
		t.Errorf("Decide = %v, %v", decided, err)
	}
	applied, err := s.Apply("f($_0)", [][]*value.Value{{two}})
	if err != nil || !cmp.Equal(applied, []*value.Value{two}, cmp.Comparer(value.Equal)) {
		t.Errorf("Apply = %v, %v", applied, err)
	}
	ghosts, err := s.Ghosts("e", []glue.Binding{{"g": one}})
	if err != nil || !cmp.Equal(ghosts, [][]*value.Value{{two}}, cmp.Comparer(value.Equal)) {
		t.Errorf("Ghosts = %v, %v", ghosts, err)
	}
	broken, err := s.Invariants([]glue.Binding{{"g": zero()}, {"g": one}})
	if err != nil || !cmp.Equal(broken, [][]string{nil, {"small"}}) {
		t.Errorf("Invariants = %v, %v", broken, err)
	}
	valuations, err := s.Inputs("Jobs", [][]*value.Value{{one}, {two}})
	if err != nil || !cmp.Equal(valuations, [][][]*value.Value{{{one, value.String("a")}}, {{two, value.String("a")}}}, cmp.Comparer(value.Equal)) {
		t.Errorf("Inputs = %v, %v", valuations, err)
	}
}

func TestAnInputFunctionTheExecutableWasNotCompiledFromIsAnError(t *testing.T) {
	var missing *MissingInputError
	if _, err := aSide().Inputs("More", [][]*value.Value{{}}); !errors.As(err, &missing) || missing.Function != "More" {
		t.Errorf("Inputs of More: %v, want a MissingInputError", err)
	}
}

func zero() *value.Value { return value.Int(0) }

func TestAnAtomTheExecutableWasNotCompiledFromIsAnError(t *testing.T) {
	s := aSide()
	var missing *MissingAtomError
	if _, err := s.Guard(next, [][]*value.Value{{}}); !errors.As(err, &missing) || missing.Key != Key(next) {
		t.Errorf("Guard of a post atom: %v, want a MissingAtomError", err)
	}
	if _, err := s.Post(lessThan, [][]*value.Value{{}}); !errors.As(err, &missing) {
		t.Errorf("Post of a guard atom: %v, want a MissingAtomError", err)
	}
}
