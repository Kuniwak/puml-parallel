package value

import "testing"

func TestInternGivesBackTheValueItKeptForAnEqualOne(t *testing.T) {
	in := NewInterner()
	a := in.Intern(Map(Entry{String("k"), Set(Int(1), Int(2))}))
	b := in.Intern(Map(Entry{String("k"), Set(Int(2), Int(1))}))
	if a != b {
		t.Error("equal maps are kept twice")
	}
}

func TestInternKeepsThePartsOfAValueOnceAllTheWayDown(t *testing.T) {
	in := NewInterner()
	whole := in.Intern(Tuple(Rec("s", Map(Entry{String("k"), Set(Int(1))}))))
	part := in.Intern(Set(Int(1)))
	got, _ := whole.Elems()[0].Fields().Get(String("k"))
	if got != part {
		t.Error("the set inside the tuple is not the set kept")
	}
}

func TestInternKeepsValuesOfOneHashButUnequalApart(t *testing.T) {
	in := NewInterner()
	a, b := tupleOfHash(7, Int(1)), tupleOfHash(7, Int(2))
	if Equal(in.Intern(a), in.Intern(b)) {
		t.Error("unequal tuples of one hash are kept as one")
	}
}
