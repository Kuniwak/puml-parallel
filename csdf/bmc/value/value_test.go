package value

import (
	"math"
	"math/big"
	"slices"
	"testing"
)

func TestEqualTellsOneTrueAndOnePointZeroApart(t *testing.T) {
	vs := []*Value{Int(1), Bool(true), Float(1.0)}
	for i, a := range vs {
		for j, b := range vs {
			if Equal(a, b) != (i == j) {
				t.Errorf("Equal(%v, %v) = %v, want %v", a, b, !(i == j), i == j)
			}
		}
	}
}

func TestEqualReadsNegativeZeroAsZero(t *testing.T) {
	if !Equal(Float(math.Copysign(0, -1)), Float(0)) {
		t.Error("-0.0 and 0.0 are two values, want one")
	}
}

func TestEqualComparesStringsByTheirText(t *testing.T) {
	if !Equal(String("a"), String("a")) || Equal(String("a"), String("b")) {
		t.Error("strings are not compared by their text")
	}
}

func TestEqualTellsNullAndLeftOutFromEveryOtherValue(t *testing.T) {
	vs := []*Value{Null, LeftOut, Bool(false), Int(0), Float(0), String("")}
	for i, a := range vs {
		for j, b := range vs {
			if Equal(a, b) != (i == j) {
				t.Errorf("Equal(%v, %v) = %v", a, b, !(i == j))
			}
		}
	}
}

func TestBigIntIsTheIntWhenItFitsAMachineWord(t *testing.T) {
	if !Equal(BigInt(big.NewInt(-7)), Int(-7)) {
		t.Error("BigInt(-7) is not Int(-7)")
	}
}

func TestEqualComparesIntegersBeyondAMachineWordByTheirValue(t *testing.T) {
	a, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	b, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	c, _ := new(big.Int).SetString("123456789012345678901234567891", 10)
	if !Equal(BigInt(a), BigInt(b)) || Equal(BigInt(a), BigInt(c)) {
		t.Error("integers beyond a machine word are not compared by their value")
	}
}

func TestEqualComparesTuplesElementByElementInOrder(t *testing.T) {
	ab := Tuple(Int(1), String("b"))
	if !Equal(ab, Tuple(Int(1), String("b"))) {
		t.Error("equal tuples are two values")
	}
	for _, other := range []*Value{Tuple(String("b"), Int(1)), Tuple(Bool(true), String("b")), Tuple(Int(1)), Int(1)} {
		if Equal(ab, other) {
			t.Errorf("Equal(%v, %v) = true", ab, other)
		}
	}
}

func TestSetKeepsOneTrueAndOnePointZeroAsThreeElements(t *testing.T) {
	if n := Set(Int(1), Bool(true), Float(1)).Len(); n != 3 {
		t.Errorf("Len = %d, want 3", n)
	}
}

func TestSetKeepsEachElementOnce(t *testing.T) {
	if !Equal(Set(String("a"), String("a")), Set(String("a"))) {
		t.Error("{a, a} is not {a}")
	}
}

func TestEqualComparesSetsWhateverTheOrderOfTheirElements(t *testing.T) {
	if !Equal(Set(String("a"), String("b")), Set(String("b"), String("a"))) {
		t.Error("{a, b} is not {b, a}")
	}
	if Equal(Set(String("a")), Tuple(String("a"))) {
		t.Error("a set is a tuple")
	}
}

func TestCompareOrdersIntegersByTheirValueWhateverTheirSize(t *testing.T) {
	huge, _ := new(big.Int).SetString("100000000000000000000", 10)
	ordered := []*Value{BigInt(new(big.Int).Neg(huge)), Int(-1), Int(0), Int(2), BigInt(huge)}
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 || Compare(ordered[i], ordered[i-1]) <= 0 {
			t.Errorf("%v and %v are out of order", ordered[i-1], ordered[i])
		}
	}
}

func TestMapTellsKeysApartByKind(t *testing.T) {
	m := Map(Entry{Int(1), String("a")}, Entry{Bool(true), String("b")})
	if m.Len() != 2 {
		t.Fatalf("Len = %d, want 2", m.Len())
	}
	if v, ok := m.Get(Bool(true)); !ok || !Equal(v, String("b")) {
		t.Errorf("Get(true) = %v, %v; want b, true", v, ok)
	}
	if _, ok := m.Get(Float(1)); ok {
		t.Error("Get(1.0) found an entry")
	}
}

func TestMapKeepsTheLastValueGivenForAKey(t *testing.T) {
	m := Map(Entry{String("k"), Int(1)}, Entry{String("k"), Int(2)})
	if !Equal(m, Map(Entry{String("k"), Int(2)})) {
		t.Errorf("%v is not {k: 2}", m)
	}
}

func TestEqualComparesMapsByTheirEntriesWhateverTheirOrder(t *testing.T) {
	ab := Map(Entry{String("a"), Int(1)}, Entry{String("b"), Int(2)})
	if !Equal(ab, Map(Entry{String("b"), Int(2)}, Entry{String("a"), Int(1)})) {
		t.Error("maps of equal entries are two values")
	}
	if Equal(ab, Map(Entry{String("a"), Int(1)}, Entry{String("b"), Int(3)})) {
		t.Error("maps of different values are one value")
	}
}

func TestSetOfAMapGivesANewMapAndLeavesTheMapAsItWas(t *testing.T) {
	m := Map(Entry{String("a"), Int(1)})
	n := m.Set(String("a"), Int(2)).Set(String("b"), Int(3))
	if !Equal(n, Map(Entry{String("a"), Int(2)}, Entry{String("b"), Int(3)})) {
		t.Errorf("Set gave %v", n)
	}
	if !Equal(m, Map(Entry{String("a"), Int(1)})) {
		t.Errorf("Set changed the map to %v", m)
	}
}

func TestWithoutOfAMapGivesANewMapAndLeavesTheMapAsItWas(t *testing.T) {
	m := Map(Entry{String("a"), Int(1)}, Entry{String("b"), Int(2)})
	if n := m.Without(String("a")); !Equal(n, Map(Entry{String("b"), Int(2)})) {
		t.Errorf("Without gave %v", n)
	}
	if n := m.Without(String("c")); !Equal(n, m) {
		t.Errorf("Without of a missing key gave %v", n)
	}
	if m.Len() != 2 {
		t.Errorf("Without changed the map to %v", m)
	}
}

func TestEntriesOfAMapAreInTheOrderOfTheirKeys(t *testing.T) {
	m := Map(Entry{String("b"), Int(2)}, Entry{String("a"), Int(1)})
	var keys []string
	for k := range m.Entries() {
		keys = append(keys, k.Str())
	}
	if !slices.Equal(keys, []string{"a", "b"}) {
		t.Errorf("keys = %v, want [a b]", keys)
	}
}

func TestEqualComparesRecsByTheirStateAndFields(t *testing.T) {
	fields := Map(Entry{String("n"), Int(0)})
	r := Rec("s0", fields)
	if !Equal(r, Rec("s0", Map(Entry{String("n"), Int(0)}))) {
		t.Error("recs of one state and equal fields are two values")
	}
	for _, other := range []*Value{Rec("s1", fields), Rec("s0", Map(Entry{String("n"), Int(1)})), fields} {
		if Equal(r, other) {
			t.Errorf("Equal(%v, %v) = true", r, other)
		}
	}
	if r.State() != "s0" || !Equal(r.Fields(), fields) {
		t.Errorf("State, Fields = %q, %v", r.State(), r.Fields())
	}
}

func TestHashIsEqualForEqualValuesHoweverBuilt(t *testing.T) {
	huge, _ := new(big.Int).SetString("100000000000000000000", 10)
	pairs := [][2]*Value{
		{Float(math.Copysign(0, -1)), Float(0)},
		{BigInt(huge), BigInt(new(big.Int).Set(huge))},
		{Set(String("a"), String("b")), Set(String("b"), String("a"), String("a"))},
		{Map(Entry{String("a"), Int(1)}, Entry{String("b"), Int(2)}),
			Map(Entry{String("b"), Int(0)}).Set(String("a"), Int(1)).Set(String("b"), Int(2))},
		{Map(Entry{String("a"), Int(1)}), Map(Entry{String("a"), Int(1)}, Entry{String("c"), Int(3)}).Without(String("c"))},
		{Rec("s", Map(Entry{String("n"), Tuple(Int(1))})), Rec("s", Map(Entry{String("n"), Tuple(Int(1))}))},
	}
	for _, p := range pairs {
		if p[0].Hash() != p[1].Hash() {
			t.Errorf("Hash(%v) != Hash(%v)", p[0], p[1])
		}
	}
}

func TestHashTellsOneTrueAndOnePointZeroApart(t *testing.T) {
	if Int(1).Hash() == Bool(true).Hash() || Int(1).Hash() == Float(1).Hash() || Bool(true).Hash() == Float(1).Hash() {
		t.Error("1, true and 1.0 hash alike")
	}
}

func TestStringWritesAValueAsItsKindReads(t *testing.T) {
	v := Tuple(Null, LeftOut, Bool(false), Int(1), Float(1), String("a"), Set(), Set(Int(2)),
		Map(Entry{String("k"), Rec("s", Map())}))
	want := `(null, left out, false, 1, 1.0, "a", set(), {2}, {"k": Rec(s, {})})`
	if got := v.String(); got != want {
		t.Errorf("String = %s, want %s", got, want)
	}
}

func TestTheScalarOfAValueIsReadBackAsItWasGiven(t *testing.T) {
	huge, _ := new(big.Int).SetString("100000000000000000000", 10)
	if Int(3).Kind() != KindInt || Set().Kind() != KindSet {
		t.Error("Kind is not the kind the value was made of")
	}
	if !Bool(true).Truth() || Bool(false).Truth() {
		t.Error("Truth is not the truth value")
	}
	if Int(-3).BigInt().Int64() != -3 || BigInt(huge).BigInt().Cmp(huge) != 0 {
		t.Error("BigInt is not the integer")
	}
	if Float(0.5).Float64() != 0.5 {
		t.Error("Float64 is not the float")
	}
}
