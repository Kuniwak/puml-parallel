package value

import "testing"

func TestAddOfVisitedTellsANewStateFromOneSeenBefore(t *testing.T) {
	v := NewVisited(NewInterner())
	id, added := v.Add(State{Int(1), Set(String("a"), String("b"))})
	if !added || id != 0 {
		t.Fatalf("first Add = %d, %v; want 0, true", id, added)
	}
	again, added := v.Add(State{Int(1), Set(String("b"), String("a"))})
	if added || again != id {
		t.Errorf("Add of an equal state = %d, %v; want %d, false", again, added, id)
	}
	other, added := v.Add(State{Bool(true), Set(String("a"), String("b"))})
	if !added || other != 1 {
		t.Errorf("Add of a state holding true for 1 = %d, %v; want 1, true", other, added)
	}
	if v.Len() != 2 {
		t.Errorf("Len = %d, want 2", v.Len())
	}
}

func TestAtOfVisitedIsTheStateAddedWithItsPartsInterned(t *testing.T) {
	in := NewInterner()
	v := NewVisited(in)
	id, _ := v.Add(State{Map(Entry{String("k"), Int(1)})})
	s := v.At(id)
	if !s.Equal(State{Map(Entry{String("k"), Int(1)})}) {
		t.Errorf("At = %v", s)
	}
	if s[0] != in.Intern(Map(Entry{String("k"), Int(1)})) {
		t.Error("the state's part is not the one the interner kept")
	}
}
