package inprocess

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// The walk takes a Side.
var _ explore.Side = (*Side)(nil)

// lessThan is the atom $_0 < $_1, next the atom $_1' == $_0 + 1, and
// step the next-state function Step($_0).
var (
	lessThan = clause.AtomWire{Text: []string{"", " < ", ""}, Holes: []int{0, 1}, Primed: []bool{false, false}}
	next     = clause.AtomWire{Text: []string{"", " == ", " + 1"}, Holes: []int{1, 0}, Primed: []bool{false, true}}
	step     = clause.AtomWire{Text: []string{"Step(", ")"}, Holes: []int{0}, Primed: []bool{false}}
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
		Transforms: map[string]Transform{Key(step): func(before []*value.Value) ([]map[string]*value.Value, error) {
			return []map[string]*value.Value{{"n": value.Int(before[0].BigInt().Int64() + 1)}}, nil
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
	one, two, three := value.Int(1), value.Int(2), value.Int(3)
	yes := true
	tests := map[string]struct {
		ask  func(s *Side) (any, error)
		want any
	}{
		"Guard": {func(s *Side) (any, error) { return s.Guard(lessThan, [][]*value.Value{{one, two}, {two, one}}) }, []bool{true, false}},
		"Post":  {func(s *Side) (any, error) { return s.Post(next, [][]*value.Value{{two}}) }, [][][]*value.Value{{{three}}}},
		"Transform": {func(s *Side) (any, error) { return s.Transform(step, [][]*value.Value{{one}, {two}}) },
			[][]map[string]*value.Value{{{"n": two}}, {{"n": three}}}},
		"Decide":     {func(s *Side) (any, error) { return s.Decide("it rains", [][]*value.Value{{}}) }, []*bool{&yes}},
		"Apply":      {func(s *Side) (any, error) { return s.Apply("f($_0)", [][]*value.Value{{two}}) }, []*value.Value{two}},
		"Ghosts":     {func(s *Side) (any, error) { return s.Ghosts("e", []glue.Binding{{"g": one}}) }, [][]*value.Value{{two}}},
		"Invariants": {func(s *Side) (any, error) { return s.Invariants([]glue.Binding{{"g": zero()}, {"g": one}}) }, [][]string{nil, {"small"}}},
		"Inputs": {func(s *Side) (any, error) { return s.Inputs("Jobs", [][]*value.Value{{one}, {two}}) },
			[][][]*value.Value{{{one, value.String("a")}}, {{two, value.String("a")}}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := aSide()

			// Execute
			got, err := tc.ask(s)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want, got, cmp.Comparer(value.Equal)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestAnInputFunctionTheExecutableWasNotCompiledFromIsAnError(t *testing.T) {
	// Setup
	s := aSide()

	// Execute
	_, err := s.Inputs("More", [][]*value.Value{{}})

	// Assert
	var missing *MissingInputError
	if !errors.As(err, &missing) || missing.Function != "More" {
		t.Errorf("Inputs of More: %v, want a MissingInputError", err)
	}
}

func zero() *value.Value { return value.Int(0) }

func TestAnAtomTheExecutableWasNotCompiledFromIsAnError(t *testing.T) {
	tests := map[string]func(s *Side) error{
		"Guard of a post atom": func(s *Side) error { _, err := s.Guard(next, [][]*value.Value{{}}); return err },
		"Post of a guard atom": func(s *Side) error { _, err := s.Post(lessThan, [][]*value.Value{{}}); return err },
		"Transform of a guard atom": func(s *Side) error {
			_, err := s.Transform(lessThan, [][]*value.Value{{}})
			return err
		},
	}
	for name, ask := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := aSide()

			// Execute
			err := ask(s)

			// Assert
			var missing *MissingAtomError
			if !errors.As(err, &missing) {
				t.Errorf("%v, want a MissingAtomError", err)
			}
		})
	}
}
