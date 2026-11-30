package value

import "testing"

func TestAddOfVisitedGivesTheNumberOfAStateAndWhetherItIsNew(t *testing.T) {
	cases := []struct {
		name      string
		before    []State
		add       State
		wantID    int
		wantAdded bool
	}{
		{"a new state", nil, State{Int(1), Set(str("a"), str("b"))}, 0, true},
		{"a state seen before", []State{{Int(1), Set(str("a"), str("b"))}}, State{Int(1), Set(str("b"), str("a"))}, 0, false},
		{"a state holding true after one holding 1", []State{{Int(1)}}, State{Bool(true)}, 1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := NewVisited(NewInterner())
			for _, s := range c.before {
				v.Add(s)
			}
			if id, added := v.Add(c.add); id != c.wantID || added != c.wantAdded {
				t.Errorf("Add = %d, %v; want %d, %v", id, added, c.wantID, c.wantAdded)
			}
		})
	}
}

func TestLenOfVisitedIsTheNumberOfStatesSeen(t *testing.T) {
	v := NewVisited(NewInterner())
	v.Add(State{Int(1)})
	v.Add(State{Int(1)})
	v.Add(State{Int(2)})
	if v.Len() != 2 {
		t.Errorf("Len = %d, want 2", v.Len())
	}
}

func TestAtOfVisitedIsTheStateAdded(t *testing.T) {
	v := NewVisited(NewInterner())
	id, _ := v.Add(State{Map(e("k", Int(1)))})
	if s := v.At(id); !s.Equal(State{Map(e("k", Int(1)))}) {
		t.Errorf("At = %v", s)
	}
}

func TestAtOfVisitedIsTheStateWithItsPartsInterned(t *testing.T) {
	in := NewInterner()
	v := NewVisited(in)
	id, _ := v.Add(State{Map(e("k", Int(1)))})
	if v.At(id)[0] != in.Intern(Map(e("k", Int(1)))) {
		t.Error("the state's part is not the one the interner kept")
	}
}

func TestAtOfVisitedIsNotChangedByAChangeToAStateItGave(t *testing.T) {
	v := NewVisited(NewInterner())
	id, _ := v.Add(State{Int(1)})
	v.At(id)[0] = Int(2)
	if s := v.At(id); !s.Equal(State{Int(1)}) {
		t.Errorf("At = %v, want (1)", s)
	}
}

func TestFindOfVisitedGivesTheNumberOfAStateSeenWithoutAddingOne(t *testing.T) {
	v := NewVisited(NewInterner())
	v.Add(State{Int(1)})
	v.Add(State{Int(2)})
	if id, ok := v.Find(State{Int(2)}); id != 1 || !ok {
		t.Errorf("Find of a state seen = %d, %v; want 1, true", id, ok)
	}
	if _, ok := v.Find(State{Bool(true)}); ok || v.Len() != 2 {
		t.Errorf("Find of a state not seen = _, %v with %d states; want false with 2", ok, v.Len())
	}
}
