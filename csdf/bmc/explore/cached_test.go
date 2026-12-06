package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

func TestCachedAsksTheSideOnlyTheListsOfValuesItWasNotAskedBefore(t *testing.T) {
	one, two := value.Int(1), value.Int(2)
	atom := clause.AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{false}}
	other := clause.AtomWire{Text: []string{"", " > 1"}, Holes: []int{0}, Primed: []bool{false}}
	testCases := map[string]struct {
		Ask       func(s Side) (any, error)
		WantAsked []int // the lists of values each request to the side carried
		Want      any
	}{
		"guard": {
			Ask: func(s Side) (any, error) {
				s.Guard(atom, [][]*value.Value{{one}})
				s.Guard(other, [][]*value.Value{{one}})
				return s.Guard(atom, [][]*value.Value{{one}, {two}, {two}})
			},
			WantAsked: []int{1, 1, 1}, Want: []bool{true, true, true},
		},
		"post": {
			Ask: func(s Side) (any, error) {
				s.Post(atom, [][]*value.Value{{one}})
				got, err := s.Post(atom, [][]*value.Value{{one}})
				return len(got[0]), err
			},
			WantAsked: []int{1}, Want: 1,
		},
		"decide": {
			Ask: func(s Side) (any, error) {
				s.Decide("f", [][]*value.Value{{one}})
				got, err := s.Decide("f", [][]*value.Value{{one}, {two}})
				return []bool{*got[0], *got[1]}, err
			},
			WantAsked: []int{1, 1}, Want: []bool{true, true},
		},
		"apply": {
			Ask: func(s Side) (any, error) {
				s.Apply("f", [][]*value.Value{{one}})
				got, err := s.Apply("f", [][]*value.Value{{one}})
				return got[0].String(), err
			},
			WantAsked: []int{1}, Want: "1",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var asked []int
			side := &fakeSide{
				guard:  func(clause.AtomWire, []*value.Value) bool { return true },
				post:   func(_ clause.AtomWire, vs []*value.Value) [][]*value.Value { return [][]*value.Value{vs} },
				decide: func(string, []*value.Value) *bool { return truth(true) },
				apply:  func(_ string, vs []*value.Value) *value.Value { return vs[0] },
			}
			side.onAsk = func(n int) { asked = append(asked, n) }

			// Execute
			got, err := tc.Ask(Cached(side))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.Want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
			if d := cmp.Diff(tc.WantAsked, asked); d != "" {
				t.Errorf("requests (-want +got):\n%s", d)
			}
		})
	}
}

func TestCachedSidesGivesEachCallACacheOfItsOwn(t *testing.T) {
	// Setup
	var asked []int
	side := &fakeSide{guard: func(clause.AtomWire, []*value.Value) bool { return true }}
	side.onAsk = func(n int) { asked = append(asked, n) }
	atom := clause.AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{false}}
	sides := CachedSides(side)
	first, second := sides(), sides()

	// Execute
	for _, s := range []Side{first, first, second} {
		if _, err := s.Guard(atom, [][]*value.Value{{value.Int(1)}}); err != nil {
			t.Fatal(err)
		}
	}

	// Assert: the first side asks once, the second once of its own.
	if d := cmp.Diff([]int{1, 1}, asked); d != "" {
		t.Errorf("requests (-want +got):\n%s", d)
	}
}
