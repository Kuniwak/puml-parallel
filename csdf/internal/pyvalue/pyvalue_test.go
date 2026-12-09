package pyvalue_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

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
		// Where a value within fails, on the line it fails on.
		"no value within, on line 2":    {"{\"op\": \n", pyvalue.Error{Class: "JSONDecodeError", Msg: "Expecting value: line 2 column 1 (char 8)"}},
		"no colon":                      {`{"op" 1}`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Expecting ':' delimiter: line 1 column 7 (char 6)"}},
		"no quoted name":                {`{op}`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Expecting property name enclosed in double quotes: line 1 column 2 (char 1)"}},
		"no comma":                      {`[1 2]`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Expecting ',' delimiter: line 1 column 4 (char 3)"}},
		"an unterminated string":        {`"ab`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Unterminated string starting at: line 1 column 1 (char 0)"}},
		"an escape JSON has none of":    {`"a\qb"`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Invalid \\escape: line 1 column 3 (char 2)"}},
		"a short \\u escape":            {`"\u12"x`, pyvalue.Error{Class: "JSONDecodeError", Msg: "Invalid \\uXXXX escape: line 1 column 3 (char 2)"}},
		"a control character unescaped": {"{\"a\": \"x\x01\"}", pyvalue.Error{Class: "JSONDecodeError", Msg: "Invalid control character at: line 1 column 9 (char 8)"}},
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

func TestToWireEncodesATupleAndAMapAsTaggedObjects(t *testing.T) {
	cases := map[string]struct {
		value any
		want  string
	}{
		"a tuple":       {pyvalue.Tuple{pyvalue.IntOf(1), "a"}, `{"tuple": [1, "a"]}`},
		"an empty map":  {pyvalue.Mapping{}, `{"map": []}`},
		"a map, nested": {pyvalue.Mapping{Keys: []any{"a"}, Vals: []any{pyvalue.Tuple{true}}}, `{"map": [["a", {"tuple": [true]}]]}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyvalue.ToWire(c.value)

			// Assert
			if err != nil || pyvalue.Dumps(got) != c.want {
				t.Errorf("ToWire(%s) = %v, %v; want %s", pyvalue.Repr(c.value), got, err, c.want)
			}
		})
	}
}

func TestMustLoadsIsTheValueLoadsReads(t *testing.T) {
	// Execute
	got := pyvalue.MustLoads(`{"a": [1]}`)

	// Assert
	if g := pyvalue.Dumps(got); g != `{"a": [1]}` {
		t.Errorf("got %s", g)
	}
}

func TestMustLoadsPanicsOnTextLoadsRefuses(t *testing.T) {
	// Assert
	defer func() {
		if recover() == nil {
			t.Error("MustLoads of text that is no JSON did not panic")
		}
	}()

	// Execute
	pyvalue.MustLoads(`{`)
}

func TestFromGoIsTheValueOfWhatEncodingJSONWrites(t *testing.T) {
	// Execute
	got, err := pyvalue.FromGo(map[string]any{"a": []int{1}, "b": json.Number("2.5")})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if g := pyvalue.Dumps(got); g != `{"a": [1], "b": 2.5}` {
		t.Errorf("got %s", g)
	}
}

func TestToGoDecodesTheValueIntoDstKeepingItsNumbersAsWritten(t *testing.T) {
	// Setup
	var got map[string]any

	// Execute
	err := pyvalue.ToGo(pyvalue.MustLoads(`{"a": [1], "b": 2.5}`), &got)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"a": []any{json.Number("1")}, "b": json.Number("2.5")}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestItemOfIsTheItemAtTheKeyOfEachValue(t *testing.T) {
	tests := map[string]struct {
		values  string
		want    string
		wantErr bool
	}{
		"each holding the key": {`[{"a": 1}, {"a": [2]}]`, `[1, [2]]`, false},
		"one without the key":  {`[{"a": 1}, {"b": 2}]`, ``, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyvalue.ItemOf(pyvalue.MustLoads(tt.values).(pyvalue.List), "a")

			// Assert
			if (err != nil) != tt.wantErr {
				t.Fatalf("want an error %v, got %v", tt.wantErr, err)
			}
			if !tt.wantErr && pyvalue.Dumps(pyvalue.List(got)) != tt.want {
				t.Errorf("got %s, want %s", pyvalue.Dumps(pyvalue.List(got)), tt.want)
			}
		})
	}
}
