package spec

import (
	"math"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
)

func TestConstructorsBuildTheValuesTheyName(t *testing.T) {
	half, err := value.Float(0.5)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		got, want *value.Value
	}{
		{"Bool", Bool(true), True},
		{"Float", Float(0.5), half},
		{"SetOf keeps each element once", SetOf(Int(1), Int(1), True), value.Set(Int(1), True)},
		{"Dict keeps the last value of a key", Dict(Str("a"), Int(1), Str("a"), Int(2)), value.Map(value.Entry{Key: Str("a"), Val: Int(2)})},
		{"Range", Range(1, 4), Tup(Int(1), Int(2), Int(3))},
		{"Range of nothing", Range(3, 1), Tup()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !value.Equal(c.got, c.want) {
				t.Errorf("got %v, want %v", c.got, c.want)
			}
		})
	}
}

func TestConstructorsRaiseWhatIsNoValue(t *testing.T) {
	cases := []struct {
		name string
		f    func()
		want Kind
	}{
		{"Dict of an odd number of values", func() { Dict(Str("a")) }, TypeError},
		{"Float of NaN", func() { Float(math.NaN()) }, ValueError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := raised(c.f); !IsKind(err, c.want) {
				t.Errorf("raised %v, want a %v", err, c.want)
			}
		})
	}
}
