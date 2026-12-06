package jsonstrict

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	cases := []struct {
		name, raw, want string
	}{
		{"a known key", `{"a": 1}`, ""},
		{"an unknown key", `{"a": 1, "b": 2}`, `"b"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			var v struct {
				A int `json:"a"`
			}

			// Execute
			err := Decode([]byte(c.raw), &v)

			// Assert
			assertErrorNaming(t, err, c.want)
		})
	}
}

func TestRefuseDuplicateKeys(t *testing.T) {
	cases := []struct {
		name, raw, want string
	}{
		{"keys each once", `{"a": [{"b": 1}, {"b": 2}]}`, ""},
		{"a key twice", `{"a": 1, "a": 2}`, `"a" twice`},
		{"a key twice deep", `{"a": [{"b": 1, "b": 2}]}`, `"b" twice`},
		{"two values", `{} {}`, "more than one"},
		{"no JSON", `{`, "end of JSON"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(c.raw)

			// Execute
			err := RefuseDuplicateKeys(raw)

			// Assert
			assertErrorNaming(t, err, c.want)
		})
	}
}

// assertErrorNaming fails t unless err is nil when want is empty, or an
// error naming want.
func assertErrorNaming(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" && err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("err = %v, want an error naming %q", err, want)
	}
}
