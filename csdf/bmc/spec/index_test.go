package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// fieldOf is Field of the name the string k is, read as Index is.
func fieldOf(c, k *value.Value) *value.Value { return Field(c, k.Str()) }

func TestIndexAndFieldReadTheEntryOfAKey(t *testing.T) {
	cases := []struct {
		name string
		read func(c, k *value.Value) *value.Value
		c, k *value.Value
		want *value.Value
	}{
		{"a map's entry", Index, Dict(Str("a"), Int(1)), Str("a"), Int(1)},
		{"a map keyed by a tuple", Index, Dict(Tup(Int(1), Str("x")), Int(2)), Tup(Int(1), Str("x")), Int(2)},
		{"a field of an instance", Index, value.Rec("s0", Dict(Str("n"), Int(3))), Str("n"), Int(3)},
		{"an element of a tuple", Index, Tup(Str("a"), Str("b")), Int(1), Str("b")},
		{"an element of a tuple from its end", Index, Tup(Str("a"), Str("b")), Int(-1), Str("b")},
		{"a character of a string", Index, Str("añb"), Int(1), Str("ñ")},
		{"a field by its name", fieldOf, value.Rec("s0", Dict(Str("n"), Int(3))), Str("n"), Int(3)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.read(c.c, c.k); !value.Equal(got, c.want) {
				t.Errorf("read(%v, %v) = %v, want %v", c.c, c.k, got, c.want)
			}
		})
	}
}

func TestLookupTellsAKeyAMapHasNotFromAKeyOfNull(t *testing.T) {
	m := Dict(Str("a"), None)
	cases := []struct {
		name   string
		k      *value.Value
		want   *value.Value
		wantOK bool
	}{
		{"a key of null", Str("a"), None, true},
		{"a key it has not", Str("b"), nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := Lookup(m, c.k)
			if ok != c.wantOK || (ok && !value.Equal(got, c.want)) {
				t.Errorf("Lookup(%v, %v) = %v, %v, want %v, %v", m, c.k, got, ok, c.want, c.wantOK)
			}
		})
	}
}

func TestGetReadsAKeyOrGivesTheDefault(t *testing.T) {
	m := Dict(Str("a"), Int(1))
	cases := []struct {
		name string
		k    *value.Value
		want *value.Value
	}{
		{"a key it has", Str("a"), Int(1)},
		{"a key it has not", Str("b"), Int(0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Get(m, c.k, Int(0)); !value.Equal(got, c.want) {
				t.Errorf("Get(%v, %v, 0) = %v, want %v", m, c.k, got, c.want)
			}
		})
	}
}

func TestIndexAndFieldRaiseWhatTheyCannotRead(t *testing.T) {
	cases := []struct {
		name string
		read func(c, k *value.Value) *value.Value
		c, k *value.Value
		want Kind
	}{
		{"a key a map does not have", Index, Dict(Str("a"), Int(1)), Str("b"), KeyError},
		{"a key of another kind", Index, Dict(Int(1), Int(1)), value.Bool(true), KeyError},
		{"an int", Index, Int(1), Int(0), TypeError},
		{"an index out of a tuple", Index, Tup(Int(1)), Int(1), ValueError},
		{"an index out of a tuple from its end", Index, Tup(Int(1)), Int(-2), ValueError},
		{"a tuple read by a string", Index, Tup(Int(1)), Str("a"), TypeError},
		{"a field an instance has not", Index, value.Rec("s0", Dict()), Str("n"), KeyError},
		{"a field by a name it has not", fieldOf, value.Rec("s0", Dict(Str("n"), Int(3))), Str("m"), KeyError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := raised(func() { c.read(c.c, c.k) })
			if !IsKind(err, c.want) {
				t.Errorf("read(%v, %v) raised %v, want a %v", c.c, c.k, err, c.want)
			}
		})
	}
}
