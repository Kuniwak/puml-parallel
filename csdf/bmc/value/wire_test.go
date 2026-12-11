package value

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFromWireReadsAValueInTheTaggedEncoding(t *testing.T) {
	cases := []struct {
		name string
		text string
		want *Value
	}{
		{"an integer", `1`, Int(1)},
		{"a float with a point", `1.0`, float(1)},
		{"a float with an exponent", `1e0`, float(1)},
		{"an integer negative zero", `-0`, Int(0)},
		{"a float negative zero", `-0.0`, float(0)},
		{"an integer beyond a machine word", `123456789012345678901234567890`, BigInt(bigText(t, "123456789012345678901234567890"))},
		{"true", `true`, Bool(true)},
		{"null", `null`, Null},
		{"a string", `"a"`, str("a")},
		{"a tuple", `{"tuple": [1, "a"]}`, Tuple(Int(1), str("a"))},
		{"a set", `{"set": [1, true, 1.0, 1]}`, Set(Int(1), Bool(true), float(1))},
		{"a map", `{"map": [[1, "a"], [true, "b"]]}`, Map(Entry{Int(1), str("a")}, Entry{Bool(true), str("b")})},
		{"a map of containers", `{"map": [[{"tuple": []}, {"set": []}]]}`, Map(Entry{Tuple(), Set()})},
		{"an instance, at the views it is at", `{"instance": {"fields": [["n", 1]], "at": ["v1"], "views": ["v1", "v2"]}}`, Instance(Map(e("n", Int(1))), []string{"v1"}, []string{"v1", "v2"})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := FromWire([]byte(c.text))
			if err != nil || !Equal(got, c.want) {
				t.Errorf("FromWire(%s) = %v, %v; want %v", c.text, got, err, c.want)
			}
		})
	}
}

func TestFromWireRefusesWhatIsNotInTheTaggedEncoding(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"a float beyond the largest", `1e400`},
		{"a value followed by another", `1 2`},
		{"a string not UTF-8", "\"\xff\""},
		{"a value followed by a stray bracket", `1]`},
		{"an array", `[1]`},
		{"an object of no tag", `{"a": 1}`},
		{"a tag of no list", `{"tuple": 1}`},
		{"two tags", `{"tuple": [], "set": []}`},
		{"an entry of one item", `{"map": [[1]]}`},
		{"an entry of no list", `{"map": [1]}`},
		{"an instance without views", `{"instance": {"fields": [["n", 1]], "at": ["v1"]}}`},
		{"an instance of a bad field", `{"instance": {"fields": [["n"]], "at": [], "views": []}}`},
		{"an instance at no string", `{"instance": {"fields": [], "at": [1], "views": []}}`},
		{"an instance of no object", `{"instance": []}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v, err := FromWire([]byte(c.text)); err == nil {
				t.Errorf("FromWire(%s) = %v, want an error", c.text, v)
			}
		})
	}
}

func TestToWireWritesAValueInTheTaggedEncoding(t *testing.T) {
	cases := []struct {
		name string
		v    *Value
		want string
	}{
		{"a float of no fraction", float(1), `1.0`},
		{"a float of a large exponent", float(1e16), `1e+16`},
		{"a float of a fraction", float(0.5), `0.5`},
		{"an integer", Int(1), `1`},
		{"an integer beyond a machine word", BigInt(bigText(t, "-123456789012345678901234567890")), `-123456789012345678901234567890`},
		{"true", Bool(true), `true`},
		{"null", Null, `null`},
		{"a string", str("a"), `"a"`},
		{"a string of characters HTML escapes", str("<a>&"), `"<a>&"`},
		{"a string of escapes", str("\"\\\n\t\x01\u2028é"), `"\"\\\n\t\u0001` + "\u2028é" + `"`},
		{"nested containers", Map(Entry{Int(1), Tuple(str("a"), Set(float(2), Int(2)))}), `{"map":[[1,{"tuple":["a",{"set":[2.0,2]}]}]]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ToWire(c.v)
			if err != nil || string(got) != c.want {
				t.Errorf("ToWire(%v) = %s, %v; want %s", c.v, got, err, c.want)
			}
		})
	}
}

func TestFromWireReadsBackWhatToWireWrites(t *testing.T) {
	v := Map(Entry{Int(1), Tuple(str("a"), Set(float(2), Int(2)))})
	got, _ := ToWire(v)
	if back, err := FromWire(got); err != nil || !Equal(back, v) {
		t.Errorf("FromWire(ToWire(v)) = %v, %v; want %v", back, err, v)
	}
}

func TestToWireRefusesWhatTheProtocolDoesNotCarry(t *testing.T) {
	cases := []struct {
		name string
		v    *Value
	}{
		{"the value left out", LeftOut},
		{"a rec", Rec("s", Map())},
		{"a tuple of the value left out", Tuple(LeftOut)},
		{"a string not UTF-8", str("\xff")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, err := ToWire(c.v); err == nil {
				t.Errorf("ToWire(%v) = %s, want an error", c.v, got)
			}
		})
	}
}

func TestAppendWireAppendsTheWireOfAValueToWhatIsGiven(t *testing.T) {
	got, err := AppendWire([]byte(`{"values":[`), Tuple(Int(1)))
	if want := `{"values":[{"tuple":[1]}`; err != nil || string(got) != want {
		t.Errorf("AppendWire = %s, %v; want %s", got, err, want)
	}
}

func TestAppendInstanceWireWritesAnInstanceOfItsFieldsAndViewsSorted(t *testing.T) {
	got, err := AppendInstanceWire(nil, Map(e("n", Int(1))), []string{"v2", "v1"}, []string{"v3", "v1", "v2"})
	want := `{"instance":{"fields":[["n",1]],"at":["v1","v2"],"views":["v1","v2","v3"]}}`
	if err != nil || string(got) != want {
		t.Errorf("AppendInstanceWire = %s, %v; want %s", got, err, want)
	}
}

func TestFromWireReadsAnInstanceAppendInstanceWireWrites(t *testing.T) {
	fields := Map(e("n", Tuple(Int(1))))
	text, _ := AppendInstanceWire(nil, fields, []string{"v1"}, []string{"v1"})
	want := Instance(fields, []string{"v1"}, []string{"v1"})
	if got, err := FromWire(text); err != nil || !Equal(got, want) {
		t.Errorf("FromWire = %v, %v; want %v", got, err, want)
	}
}

func TestAnAppendRefusingGivesBackWhatIsGiven(t *testing.T) {
	cases := []struct {
		name   string
		append func([]byte) ([]byte, error)
	}{
		{"AppendWire of the value left out", func(dst []byte) ([]byte, error) { return AppendWire(dst, LeftOut) }},
		{"AppendInstanceWire of a field left out", func(dst []byte) ([]byte, error) {
			return AppendInstanceWire(dst, Map(e("n", LeftOut)), nil, nil)
		}},
		{"AppendInstanceWire at a view not UTF-8", func(dst []byte) ([]byte, error) {
			return AppendInstanceWire(dst, Map(), []string{"\xff"}, []string{"\xff"})
		}},
		{"AppendInstanceWire of a view not UTF-8", func(dst []byte) ([]byte, error) {
			return AppendInstanceWire(dst, Map(), nil, []string{"\xff"})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.append([]byte(`[`))
			if err == nil || string(got) != `[` {
				t.Errorf("got %s, %v; want [ and an error", got, err)
			}
		})
	}
}

func TestToWireWritesAnInstanceAsAppendInstanceWireDoes(t *testing.T) {
	// Setup
	fields := Map(e("n", Int(1)))
	want, _ := AppendInstanceWire(nil, fields, []string{"v1"}, []string{"v2", "v1"})

	// Execute
	got, err := ToWire(Instance(fields, []string{"v1"}, []string{"v2", "v1"}))

	// Assert
	if err != nil || string(got) != string(want) {
		t.Errorf("ToWire = %s, %v; want %s", got, err, want)
	}
}

func TestWireCarriesTheOrderAMapWasBuiltIn(t *testing.T) {
	// Setup
	text := `{"map":[["b",1],["a",2]]}`

	// Execute
	v, err := FromWire([]byte(text))
	got, _ := ToWire(v)

	// Assert
	if err != nil || string(got) != text {
		t.Errorf("got %s, %v; want %s", got, err, text)
	}
}

func TestWireListsOfListsReadBackAsUnwiredListsOfListsAreTheValues(t *testing.T) {
	cases := map[string][][][]*Value{
		"no lists of lists":   {},
		"an empty list":       {{}},
		"a list of no values": {{{}}},
		"lists of lists":      {{{Int(1), str("a")}, {Set(Bool(true))}}, {{Tuple(Int(2))}}},
	}
	for name, values := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			text, err := json.Marshal(WireListsOfLists(values))
			if err != nil {
				t.Fatal(err)
			}
			var wsss [][][]Wire

			// Execute
			err = json.Unmarshal(text, &wsss)

			// Assert
			if err != nil {
				t.Fatalf("json.Unmarshal(%s): %v", text, err)
			}
			if got := UnwiredListsOfLists(wsss); !cmp.Equal(got, values, cmp.Comparer(Equal)) {
				t.Errorf("UnwiredListsOfLists of %s = %v; want %v", text, got, values)
			}
		})
	}
}

func TestWireRecordListsCarryEachRecordAsAnObjectOfItsNames(t *testing.T) {
	cases := map[string]struct {
		records [][]map[string]*Value
		want    string
	}{
		"no lists":             {[][]map[string]*Value{}, `[]`},
		"a list of no records": {[][]map[string]*Value{{}}, `[[]]`},
		"records":              {[][]map[string]*Value{{{"n": Int(1), "s": Set(Bool(true))}}, {{}}}, `[[{"n":1,"s":{"set":[true]}}],[{}]]`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			text, err := json.Marshal(WireRecordLists(c.records))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if string(text) != c.want {
				t.Errorf("json.Marshal(WireRecordLists(...)) = %s; want %s", text, c.want)
			}
		})
	}
}
