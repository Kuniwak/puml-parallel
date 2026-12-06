package pyvalue_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// The wants are what Python 3 prints of json.loads of the text.
func TestReprStrAndDumpsOfLoadsAreWhatPythonPrints(t *testing.T) {
	cases := map[string]struct {
		text, repr, str, dumps string
	}{
		"a list of every kind": {
			`[1, 2.5, NaN, -Infinity, 123456789012345678901234567890, "\u00e9", {"a": null, "a": true}]`,
			`[1, 2.5, nan, -inf, 123456789012345678901234567890, 'é', {'a': True}]`,
			`[1, 2.5, nan, -inf, 123456789012345678901234567890, 'é', {'a': True}]`,
			`[1, 2.5, NaN, -Infinity, 123456789012345678901234567890, "é", {"a": true}]`,
		},
		"a float past 1e16":        {`1e16`, `1e+16`, `1e+16`, `1e+16`},
		"a float under 1e-4":       {`0.00001`, `1e-05`, `1e-05`, `1e-05`},
		"a string holding a quote": {`"it's"`, `"it's"`, `it's`, `"it's"`},
		"a string holding a surrogate pair": {
			`"\ud83d\ude00"`, "'😀'", "😀", "\"😀\"",
		},
		"a string holding a control and a combining character": {
			`"a\u0000̀"`, `'a\x00` + "̀" + `'`, "a\x00̀", `"a\u0000` + "̀" + `"`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			v, err := pyvalue.Loads(c.text)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got := pyvalue.Repr(v); got != c.repr {
				t.Errorf("Repr = %s; want %s", got, c.repr)
			}
			if got := pyvalue.Str(v); got != c.str {
				t.Errorf("Str = %s; want %s", got, c.str)
			}
			if got := pyvalue.Dumps(v); got != c.dumps {
				t.Errorf("Dumps = %s; want %s", got, c.dumps)
			}
		})
	}
}

func TestLoadsFailsAsPythonFails(t *testing.T) {
	cases := map[string]struct {
		text string
		want pyvalue.Error
	}{
		"extra data": {`[1] x`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Extra data: line 1 column 5 (char 4)"}},
		"no value":   {`x`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Expecting value: line 1 column 1 (char 0)"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := pyvalue.Loads(c.text)

			// Assert
			var got *pyvalue.Error
			if !errors.As(err, &got) || *got != c.want {
				t.Errorf("Loads(%q) error = %#v; want %#v", c.text, err, c.want)
			}
		})
	}
}
