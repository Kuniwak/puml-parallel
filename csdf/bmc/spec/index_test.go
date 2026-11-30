package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

func TestIndexReadsTheEntryOfAKey(t *testing.T) {
	cases := []struct {
		name string
		c, k *value.Value
		want *value.Value
	}{
		{"a map's entry", Dict(Str("a"), Int(1)), Str("a"), Int(1)},
		{"a map keyed by a tuple", Dict(Tup(Int(1), Str("x")), Int(2)), Tup(Int(1), Str("x")), Int(2)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Index(c.c, c.k); !value.Equal(got, c.want) {
				t.Errorf("Index(%v, %v) = %v, want %v", c.c, c.k, got, c.want)
			}
		})
	}
}

func TestIndexRaisesWhatItCannotRead(t *testing.T) {
	cases := []struct {
		name string
		c, k *value.Value
		want Kind
	}{
		{"a key a map does not have", Dict(Str("a"), Int(1)), Str("b"), Missing},
		{"a key of another kind", Dict(Int(1), Int(1)), value.Bool(true), Missing},
		{"an int", Int(1), Int(0), TypeError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := raised(func() { Index(c.c, c.k) })
			if !IsKind(err, c.want) {
				t.Errorf("Index(%v, %v) raised %v, want a %v", c.c, c.k, err, c.want)
			}
		})
	}
}
