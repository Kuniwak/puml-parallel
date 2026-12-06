package pyjson_test

import (
	"math"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/pyjson"
)

func TestFloatReprIsPythons(t *testing.T) {
	cases := map[float64]string{
		0: "0.0", math.Copysign(0, -1): "-0.0", 1.5: "1.5", 1e16: "1e+16", 1e15: "1000000000000000.0", 1e-4: "0.0001",
		1e-5: "1e-05", 5e-324: "5e-324", -2.5e300: "-2.5e+300", 123456789.125: "123456789.125", math.Inf(1): "inf",
	}
	for f, want := range cases {
		if got := pyjson.FloatRepr(f); got != want {
			t.Errorf("FloatRepr(%v) = %s, want %s", f, got, want)
		}
	}
}

func TestStrReprIsPythons(t *testing.T) {
	cases := map[string]string{
		"a": `'a'`, "it's": `"it's"`, `'"`: `'\'"'`, "a\nb\x7f": `'a\nb\x7f'`, "鍵": `'鍵'`, `\`: `'\\'`, " ": `'\xa0'`,
	}
	for s, want := range cases {
		if got := pyjson.StrRepr(s); got != want {
			t.Errorf("StrRepr(%q) = %s, want %s", s, got, want)
		}
	}
}

func TestDumpsKeepsTheOrderOfTheKeysAndWritesAsJSONDumps(t *testing.T) {
	v, err := pyjson.Decode([]byte(`{"b": [1, 2.50, "<\u0001>"], "a": {"c": null, "d": true}, "b": 3}`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pyjson.Dumps(v), `{"b": 3, "a": {"c": null, "d": true}}`; got != want {
		t.Errorf("Dumps = %s, want %s", got, want)
	}
	if got, want := pyjson.Dumps(pyjson.List{2.5, "<\u0001>"}), `[2.5, "<\u0001>"]`; got != want {
		t.Errorf("Dumps = %s, want %s", got, want)
	}
}
