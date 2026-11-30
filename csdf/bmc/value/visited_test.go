package value

import "testing"

func TestAddOfVisitedTellsANewState(t *testing.T) {
	v := NewVisited(NewInterner())
	if id, added := v.Add(State{Int(1), Set(str("a"), str("b"))}); !added || id != 0 {
		t.Errorf("Add = %d, %v; want 0, true", id, added)
	}
}

func TestAddOfVisitedGivesAStateSeenBeforeItsNumber(t *testing.T) {
	v := NewVisited(NewInterner())
	v.Add(State{Int(1), Set(str("a"), str("b"))})
	if id, added := v.Add(State{Int(1), Set(str("b"), str("a"))}); added || id != 0 {
		t.Errorf("Add of an equal state = %d, %v; want 0, false", id, added)
	}
}

func TestAddOfVisitedTellsAStateHoldingTrueFromOneHolding1(t *testing.T) {
	v := NewVisited(NewInterner())
	v.Add(State{Int(1)})
	if id, added := v.Add(State{Bool(true)}); !added || id != 1 {
		t.Errorf("Add = %d, %v; want 1, true", id, added)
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
