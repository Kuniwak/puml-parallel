package value

import (
	"math"
	"slices"
	"testing"
)

func TestEqualTellsValuesOfDifferentKindsOrContentApart(t *testing.T) {
	cases := []struct {
		name string
		a, b *Value
	}{
		{"1 and true", Int(1), Bool(true)},
		{"1 and 1.0", Int(1), float(1)},
		{"true and 1.0", Bool(true), float(1)},
		{"null and false", Null, Bool(false)},
		{"null and left out", Null, LeftOut},
		{"left out and the empty string", LeftOut, str("")},
		{"0 and 0.0", Int(0), float(0)},
		{"two strings", str("a"), str("b")},
		{"two big integers", BigInt(bigText(t, "123456789012345678901234567890")), BigInt(bigText(t, "123456789012345678901234567891"))},
		{"tuples in another order", Tuple(Int(1), str("b")), Tuple(str("b"), Int(1))},
		{"tuples of 1 and true", Tuple(Int(1)), Tuple(Bool(true))},
		{"tuples of two lengths", Tuple(Int(1), str("b")), Tuple(Int(1))},
		{"a tuple and its element", Tuple(Int(1)), Int(1)},
		{"a set and a tuple", Set(str("a")), Tuple(str("a"))},
		{"maps of different values", Map(e("a", Int(1))), Map(e("a", Int(2)))},
		{"recs of two states", Rec("s0", Map()), Rec("s1", Map())},
		{"recs of different fields", Rec("s0", Map(e("n", Int(0)))), Rec("s0", Map(e("n", Int(1))))},
		{"a rec and its fields", Rec("s0", Map()), Map()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if Equal(c.a, c.b) {
				t.Errorf("Equal(%v, %v) = true", c.a, c.b)
			}
		})
	}
}

func TestEqualTakesValuesOfOneKindAndContentAsOne(t *testing.T) {
	cases := []struct {
		name string
		a, b *Value
	}{
		{"negative zero and zero", float(math.Copysign(0, -1)), float(0)},
		{"two strings of one text", str("a"), str("a")},
		{"a big integer that fits a machine word", BigInt(bigText(t, "-7")), Int(-7)},
		{"two big integers", BigInt(bigText(t, "123456789012345678901234567890")), BigInt(bigText(t, "123456789012345678901234567890"))},
		{"two tuples", Tuple(Int(1), str("b")), Tuple(Int(1), str("b"))},
		{"sets in another order", Set(str("a"), str("b")), Set(str("b"), str("a"))},
		{"a set given an element twice", Set(str("a"), str("a")), Set(str("a"))},
		{"maps in another order", Map(e("a", Int(1)), e("b", Int(2))), Map(e("b", Int(2)), e("a", Int(1)))},
		{"a map given a key twice, its last value", Map(e("k", Int(1)), e("k", Int(2))), Map(e("k", Int(2)))},
		{"two recs", Rec("s0", Map(e("n", Int(0)))), Rec("s0", Map(e("n", Int(0))))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !Equal(c.a, c.b) {
				t.Errorf("Equal(%v, %v) = false", c.a, c.b)
			}
		})
	}
}

func TestSetKeepsOneTrueAndOnePointZeroAsThreeElements(t *testing.T) {
	if n := Set(Int(1), Bool(true), float(1)).Len(); n != 3 {
		t.Errorf("Len = %d, want 3", n)
	}
}

func TestCompareOrdersIntegersByTheirValueWhateverTheirSize(t *testing.T) {
	huge := bigText(t, "100000000000000000000")
	ordered := []*Value{BigInt(bigText(t, "-100000000000000000000")), Int(-1), Int(0), Int(2), BigInt(huge)}
	for i := 1; i < len(ordered); i++ {
		if Compare(ordered[i-1], ordered[i]) >= 0 || Compare(ordered[i], ordered[i-1]) <= 0 {
			t.Errorf("%v and %v are out of order", ordered[i-1], ordered[i])
		}
	}
}

func TestMapTellsKeysApartByKind(t *testing.T) {
	m := Map(Entry{Int(1), str("a")}, Entry{Bool(true), str("b")})
	if m.Len() != 2 {
		t.Errorf("Len = %d, want 2", m.Len())
	}
}

func TestGetOfAMapIsTheValueOfTheKeyOfItsKind(t *testing.T) {
	m := Map(Entry{Int(1), str("a")}, Entry{Bool(true), str("b")})
	if v, ok := m.Get(Bool(true)); !ok || !Equal(v, str("b")) {
		t.Errorf("Get(true) = %v, %v; want \"b\", true", v, ok)
	}
}

func TestGetOfAMapFindsNoKeyOfAnotherKind(t *testing.T) {
	m := Map(Entry{Int(1), str("a")})
	if v, ok := m.Get(float(1)); ok {
		t.Errorf("Get(1.0) = %v, true", v)
	}
}

func TestGetStringOfAMapIsTheValueOfTheStringKeyAlone(t *testing.T) {
	m := Map(Entry{Int(1), str("a")}, Entry{str("x"), str("b")}, Entry{str("y"), str("c")})
	cases := map[string]struct {
		key    string
		want   *Value
		wantOK bool
	}{
		"a string key":                {"x", str("b"), true},
		"the text of a key of an int": {"1", nil, false},
		"a key the map has not":       {"z", nil, false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := m.GetString(c.key)

			// Assert
			if ok != c.wantOK || (ok && !Equal(got, c.want)) {
				t.Errorf("GetString(%s) = %v, %v; want %v, %v", c.key, got, ok, c.want, c.wantOK)
			}
		})
	}
}

func TestAReaderOfTheRightKindAllocatesNothing(t *testing.T) {
	m := Map(Entry{str("x"), str("b")})
	r, tu, x := Rec("s", m), Tuple(Int(1)), str("x")
	tests := map[string]func(){
		"GetString of a map": func() { m.GetString("x") },
		"Get of a map":       func() { m.Get(x) },
		"Len of a map":       func() { m.Len() },
		"Len of a tuple":     func() { tu.Len() },
		"Elem of a tuple":    func() { tu.Elem(0) },
		"Fields of a record": func() { r.Fields() },
		"State of a record":  func() { r.State() },
		"Str of a string":    func() { x.Str() },
	}
	for name, read := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			n := testing.AllocsPerRun(100, read)

			// Assert
			if n != 0 {
				t.Errorf("allocates %v times, want 0", n)
			}
		})
	}
}

func TestSetOfAMapGivesTheMapWithTheEntry(t *testing.T) {
	n := Map(e("a", Int(1))).Set(str("a"), Int(2)).Set(str("b"), Int(3))
	if want := Map(e("a", Int(2)), e("b", Int(3))); !Equal(n, want) {
		t.Errorf("Set gave %v, want %v", n, want)
	}
}

func TestSetOfAMapLeavesTheMapAsItWas(t *testing.T) {
	m := Map(e("a", Int(1)))
	m.Set(str("a"), Int(2))
	if want := Map(e("a", Int(1))); !Equal(m, want) {
		t.Errorf("Set changed the map to %v", m)
	}
}

func TestWithoutOfAMapGivesTheMapWithoutTheKey(t *testing.T) {
	cases := []struct {
		name      string
		key, want *Value
	}{
		{"a key it has", str("a"), Map(e("b", Int(2)))},
		{"a key it has not", str("c"), Map(e("a", Int(1)), e("b", Int(2)))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Map(e("a", Int(1)), e("b", Int(2))).Without(c.key); !Equal(got, c.want) {
				t.Errorf("Without(%v) = %v, want %v", c.key, got, c.want)
			}
		})
	}
}

func TestWithoutOfAMapLeavesTheMapAsItWas(t *testing.T) {
	m := Map(e("a", Int(1)), e("b", Int(2)))
	m.Without(str("a"))
	if m.Len() != 2 {
		t.Errorf("Without changed the map to %v", m)
	}
}

func TestEntriesOfAMapAreInTheOrderOfTheirKeys(t *testing.T) {
	m := Map(e("b", Int(2)), e("a", Int(1)))
	var keys []string
	for k := range m.Entries() {
		keys = append(keys, k.Str())
	}
	if !slices.Equal(keys, []string{"a", "b"}) {
		t.Errorf("keys = %v, want [a b]", keys)
	}
}

func TestHashIsEqualForEqualValuesHoweverBuilt(t *testing.T) {
	cases := []struct {
		name string
		a, b *Value
	}{
		{"negative zero and zero", float(math.Copysign(0, -1)), float(0)},
		{"two big integers", BigInt(bigText(t, "100000000000000000000")), BigInt(bigText(t, "100000000000000000000"))},
		{"sets in another order", Set(str("a"), str("b")), Set(str("b"), str("a"), str("a"))},
		{"a map and one set entry by entry", Map(e("a", Int(1)), e("b", Int(2))), Map(e("b", Int(0))).Set(str("a"), Int(1)).Set(str("b"), Int(2))},
		{"a map and one with an entry dropped", Map(e("a", Int(1))), Map(e("a", Int(1)), e("c", Int(3))).Without(str("c"))},
		{"two recs", Rec("s", Map(e("n", Tuple(Int(1))))), Rec("s", Map(e("n", Tuple(Int(1)))))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.a.Hash() != c.b.Hash() {
				t.Errorf("Hash(%v) != Hash(%v)", c.a, c.b)
			}
		})
	}
}

func TestHashTellsOneTrueAndOnePointZeroApart(t *testing.T) {
	cases := []struct {
		name string
		a, b *Value
	}{
		{"1 and true", Int(1), Bool(true)},
		{"1 and 1.0", Int(1), float(1)},
		{"true and 1.0", Bool(true), float(1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.a.Hash() == c.b.Hash() {
				t.Errorf("Hash(%v) == Hash(%v)", c.a, c.b)
			}
		})
	}
}

func TestStringWritesAValueAsItsKindReads(t *testing.T) {
	v := Tuple(Null, LeftOut, Bool(false), Int(1), float(1), str("a"), Set(), Set(Int(2)), Map(e("k", Rec("s", Map()))))
	want := `(null, left out, false, 1, 1.0, "a", set(), {2}, {"k": Rec(s, {})})`
	if got := v.String(); got != want {
		t.Errorf("String = %s, want %s", got, want)
	}
}

func TestKindIsTheKindTheValueWasMadeOf(t *testing.T) {
	cases := []struct {
		name string
		v    *Value
		want Kind
	}{
		{"an int", Int(3), KindInt},
		{"a set", Set(), KindSet},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.v.Kind(); got != c.want {
				t.Errorf("Kind = %v, want %v", got, c.want)
			}
		})
	}
}

func TestTruthIsTheTruthValue(t *testing.T) {
	cases := []struct {
		name string
		b    bool
	}{{"true", true}, {"false", false}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Bool(c.b).Truth(); got != c.b {
				t.Errorf("Truth = %v, want %v", got, c.b)
			}
		})
	}
}

func TestBigIntIsTheInteger(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{{"an int64", "-3"}, {"beyond a machine word", "100000000000000000000"}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := bigText(t, c.text)
			if got := BigInt(want).BigInt(); got.Cmp(want) != 0 {
				t.Errorf("BigInt = %v, want %v", got, want)
			}
		})
	}
}

func TestFloat64IsTheFloat(t *testing.T) {
	if got := float(0.5).Float64(); got != 0.5 {
		t.Errorf("Float64 = %v, want 0.5", got)
	}
}

func TestStateOfARecIsItsState(t *testing.T) {
	if got := Rec("s0", Map()).State(); got != "s0" {
		t.Errorf("State = %q, want s0", got)
	}
}

func TestFieldsOfARecIsTheMapOfItsFields(t *testing.T) {
	fields := Map(e("n", Int(0)))
	if got := Rec("s0", fields).Fields(); !Equal(got, fields) {
		t.Errorf("Fields = %v, want %v", got, fields)
	}
}

func TestFloatRefusesWhatIsNotFinite(t *testing.T) {
	cases := []struct {
		name string
		f    float64
	}{{"NaN", math.NaN()}, {"infinity", math.Inf(1)}, {"negative infinity", math.Inf(-1)}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v, err := Float(c.f); err == nil {
				t.Errorf("Float(%v) = %v, want an error", c.f, v)
			}
		})
	}
}

func TestTupleIsNotChangedByAChangeToTheSliceItWasGiven(t *testing.T) {
	elems := []*Value{Int(1)}
	v := Tuple(elems...)
	elems[0] = Int(2)
	if want := Tuple(Int(1)); !Equal(v, want) {
		t.Errorf("tuple = %v, want %v", v, want)
	}
}

func TestElemsAreTheElementsOfATupleInOrder(t *testing.T) {
	got := slices.Collect(Tuple(str("b"), str("a")).Elems())
	if !slices.EqualFunc(got, []*Value{str("b"), str("a")}, Equal) {
		t.Errorf("Elems = %v, want [b a]", got)
	}
}

func TestElemsAreTheElementsOfASetInTheirOrder(t *testing.T) {
	got := slices.Collect(Set(str("b"), str("a")).Elems())
	if !slices.EqualFunc(got, []*Value{str("a"), str("b")}, Equal) {
		t.Errorf("Elems = %v, want [a b]", got)
	}
}

func TestElemIsTheElementOfATupleAtAnIndex(t *testing.T) {
	if got := Tuple(str("b"), str("a")).Elem(1); !Equal(got, str("a")) {
		t.Errorf("Elem(1) = %v, want a", got)
	}
}

func TestAReaderOfAnotherKindPanics(t *testing.T) {
	huge := BigInt(bigText(t, "100000000000000000000"))
	cases := []struct {
		name string
		use  func()
	}{
		{"Truth of an int", func() { Int(1).Truth() }},
		{"BigInt of a string", func() { str("1").BigInt() }},
		{"Float64 of an int", func() { Int(1).Float64() }},
		{"Str of a big integer", func() { huge.Str() }},
		{"Str of a rec", func() { Rec("s", Map()).Str() }},
		{"Elems of a map", func() { Map().Elems() }},
		{"Elem of a set", func() { Set(Int(1)).Elem(0) }},
		{"Len of an int", func() { Int(1).Len() }},
		{"Get of a set", func() { Set().Get(Int(1)) }},
		{"GetString of a set", func() { Set().GetString("x") }},
		{"Set of a set", func() { Set().Set(Int(1), Int(2)) }},
		{"Without of a set", func() { Set().Without(Int(1)) }},
		{"Entries of a set", func() { Set().Entries() }},
		{"State of a map", func() { Map().State() }},
		{"Fields of a map", func() { Map().Fields() }},
		{"Rec of no fields", func() { Rec("s", nil) }},
		{"Rec of a set for fields", func() { Rec("s", Set()) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("did not panic")
				}
			}()
			c.use()
		})
	}
}

func TestHashOfIsEqualExactlyForEqualValuesInOrder(t *testing.T) {
	cases := []struct {
		name      string
		a, b      []*Value
		wantEqual bool
	}{
		{"equal values in order", []*Value{Set(str("a"), str("b")), Int(1)}, []*Value{Set(str("b"), str("a")), Int(1)}, true},
		{"values in another order", []*Value{str("a"), str("b")}, []*Value{str("b"), str("a")}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HashOf(c.a...) == HashOf(c.b...); got != c.wantEqual {
				t.Errorf("HashOf(%v) == HashOf(%v) is %v, want %v", c.a, c.b, got, c.wantEqual)
			}
		})
	}
}

func TestEqualTellsInstancesAtOtherViewsApart(t *testing.T) {
	// Setup
	fields := Map(e("n", Int(1)))

	// Execute
	got := Equal(Instance(fields, []string{"v1"}, []string{"v1", "v2"}), Instance(fields, []string{"v2"}, []string{"v1", "v2"}))

	// Assert
	if got {
		t.Error("instances at other views are equal")
	}
}

func TestFieldsOfAnInstanceIsTheMapOfItsFields(t *testing.T) {
	// Setup
	fields := Map(e("n", Int(1)))

	// Execute
	got := Instance(fields, nil, nil).Fields()

	// Assert
	if !Equal(got, fields) {
		t.Errorf("Fields = %v; want %v", got, fields)
	}
}

// keysInOrder are the keys of the map m in the order it was built.
func keysInOrder(m *Value) []string {
	var out []string
	for k := range m.InOrder() {
		out = append(out, k.String())
	}
	return out
}

func TestInOrderIsTheOrderAMapWasBuiltInAsCsdfbmcBuildsIt(t *testing.T) {
	a, b, c := String("a"), String("b"), String("c")
	tests := map[string]struct {
		m    *Value
		want []string
	}{
		"the entries given":                       {m: Map(e("b", Int(1)), e("a", Int(2))), want: []string{`"b"`, `"a"`}},
		"a key given twice keeps its first place": {m: Map(e("b", Int(1)), e("a", Int(2)), e("b", Int(3))), want: []string{`"b"`, `"a"`}},
		"a key set anew goes last":                {m: Map(e("b", Int(1))).Set(a, Int(2)), want: []string{`"b"`, `"a"`}},
		"a key set again keeps its place":         {m: Map(e("b", Int(1)), e("a", Int(2))).Set(b, Int(3)), want: []string{`"b"`, `"a"`}},
		"a key taken out":                         {m: Map(e("c", Int(1)), e("a", Int(2)), e("b", Int(3))).Without(a), want: []string{`"c"`, `"b"`}},
		"a key set anew after one taken out":      {m: Map(e("c", Int(1)), e("a", Int(2))).Without(c).Set(c, Int(1)), want: []string{`"a"`, `"c"`}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := keysInOrder(tc.m)

			// Assert
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEqualTakesMapsBuiltInOtherOrdersAsOne(t *testing.T) {
	// Execute
	got := Equal(Map(e("b", Int(1)), e("a", Int(2))), Map(e("a", Int(2)), e("b", Int(1))))

	// Assert
	if !got {
		t.Error("maps of one content built in other orders are not equal")
	}
}

func TestMembersAreTheElementsOfASetInTheOrderItWasBuiltAsCsdfbmcsFrozenSetKeepsThem(t *testing.T) {
	tests := map[string]struct {
		s    *Value
		want []*Value
	}{
		"in the order given":           {s: Set(Int(3), Int(1), Int(2)), want: []*Value{Int(3), Int(1), Int(2)}},
		"an element given again stays": {s: Set(Int(2), Int(1), Int(2)), want: []*Value{Int(2), Int(1)}},
		"a tuple in order":             {s: Tuple(Int(2), Int(1)), want: []*Value{Int(2), Int(1)}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := slices.Collect(tc.s.Members())
			if !slices.EqualFunc(got, tc.want, Equal) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
	if a, b := Set(Int(1), Int(2)), Set(Int(2), Int(1)); !Equal(a, b) || a.Hash() != b.Hash() || Compare(a, b) != 0 {
		t.Errorf("the order of a set is part of it")
	}
}
