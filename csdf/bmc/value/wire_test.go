package value

import (
	"math/big"
	"testing"
)

func TestFromWireReadsANumberWithAPointOrAnExponentAsAFloat(t *testing.T) {
	cases := map[string]*Value{
		`1`: Int(1), `1.0`: Float(1), `1e0`: Float(1), `-0`: Int(0), `-0.0`: Float(0), `true`: Bool(true), `null`: Null, `"a"`: String("a"),
	}
	for text, want := range cases {
		got, err := FromWire([]byte(text))
		if err != nil || !Equal(got, want) {
			t.Errorf("FromWire(%s) = %v, %v; want %v", text, got, err, want)
		}
	}
}

func TestFromWireRefusesAFloatBeyondTheLargest(t *testing.T) {
	if v, err := FromWire([]byte(`1e400`)); err == nil {
		t.Errorf("FromWire(1e400) = %v, want an error", v)
	}
}

func TestFromWireReadsAnIntegerBeyondAMachineWord(t *testing.T) {
	text := "123456789012345678901234567890"
	want, _ := new(big.Int).SetString(text, 10)
	if got, err := FromWire([]byte(text)); err != nil || !Equal(got, BigInt(want)) {
		t.Errorf("FromWire(%s) = %v, %v", text, got, err)
	}
}

func TestFromWireReadsTheTaggedContainers(t *testing.T) {
	cases := map[string]*Value{
		`{"tuple": [1, "a"]}`:                     Tuple(Int(1), String("a")),
		`{"set": [1, true, 1.0, 1]}`:              Set(Int(1), Bool(true), Float(1)),
		`{"map": [[1, "a"], [true, "b"]]}`:        Map(Entry{Int(1), String("a")}, Entry{Bool(true), String("b")}),
		`{"map": [[{"tuple": []}, {"set": []}]]}`: Map(Entry{Tuple(), Set()}),
	}
	for text, want := range cases {
		got, err := FromWire([]byte(text))
		if err != nil || !Equal(got, want) {
			t.Errorf("FromWire(%s) = %v, %v; want %v", text, got, err, want)
		}
	}
}

func TestFromWireRefusesWhatIsNotInTheTaggedEncoding(t *testing.T) {
	for _, text := range []string{`[1]`, `{"a": 1}`, `{"tuple": 1}`, `{"tuple": [], "set": []}`, `{"map": [[1]]}`, `{"map": [1]}`} {
		if v, err := FromWire([]byte(text)); err == nil {
			t.Errorf("FromWire(%s) = %v, want an error", text, v)
		}
	}
}

func TestFromWireReadsAnInstanceAsTheMapOfItsFields(t *testing.T) {
	got, err := FromWire([]byte(`{"instance": {"fields": [["n", 1]], "at": ["v1"], "views": ["v1", "v2"]}}`))
	if want := Map(Entry{String("n"), Int(1)}); err != nil || !Equal(got, want) {
		t.Errorf("FromWire = %v, %v; want %v", got, err, want)
	}
}

func TestFromWireRefusesAnInstanceNotOfItsShape(t *testing.T) {
	for _, text := range []string{
		`{"instance": {"fields": [["n", 1]], "at": ["v1"]}}`,
		`{"instance": {"fields": [["n"]], "at": [], "views": []}}`,
		`{"instance": {"fields": [], "at": [1], "views": []}}`,
		`{"instance": []}`,
	} {
		if v, err := FromWire([]byte(text)); err == nil {
			t.Errorf("FromWire(%s) = %v, want an error", text, v)
		}
	}
}

func TestToWireSpellsAFloatWithAPointAndAnIntegerWithout(t *testing.T) {
	huge, _ := new(big.Int).SetString("-123456789012345678901234567890", 10)
	cases := map[string]*Value{`1.0`: Float(1), `1e+16`: Float(1e16), `0.5`: Float(0.5), `1`: Int(1), huge.String(): BigInt(huge), `true`: Bool(true), `null`: Null, `"a"`: String("a")}
	for want, v := range cases {
		got, err := ToWire(v)
		if err != nil || string(got) != want {
			t.Errorf("ToWire(%v) = %s, %v; want %s", v, got, err, want)
		}
	}
}

func TestToWireTagsTheContainers(t *testing.T) {
	v := Map(Entry{Int(1), Tuple(String("a"), Set(Float(2), Int(2)))})
	got, err := ToWire(v)
	if want := `{"map":[[1,{"tuple":["a",{"set":[2,2.0]}]}]]}`; err != nil || string(got) != want {
		t.Errorf("ToWire = %s, %v; want %s", got, err, want)
	}
	back, err := FromWire(got)
	if err != nil || !Equal(back, v) {
		t.Errorf("FromWire(ToWire(v)) = %v, %v; want %v", back, err, v)
	}
}

func TestToWireRefusesWhatTheProtocolDoesNotCarry(t *testing.T) {
	for _, v := range []*Value{LeftOut, Rec("s", Map()), Tuple(LeftOut)} {
		if got, err := ToWire(v); err == nil {
			t.Errorf("ToWire(%v) = %s, want an error", v, got)
		}
	}
}
