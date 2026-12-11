package jsonstrict

import (
	"errors"
	"testing"
)

func TestObject(t *testing.T) {
	cases := []struct {
		name, raw, want string
	}{
		{"known keys", `{"v": 1, "a": 2}`, ""},
		{"no JSON", `{`, "the doc is JSON"},
		{"no object", `[]`, "the doc is a JSON object, not []"},
		{"a key twice", `{"a": 1, "a": 2}`, `"a" twice`},
		{"an unknown key", `{"z": 1, "y": 2}`, `the doc has the unknown key "y"; it has "v", "a"`},
		{"after a byte order mark", "\xef\xbb\xbf{\"a\": 1}", "the doc is JSON"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(c.raw)

			// Execute
			_, err := Object(raw, "the doc", []string{"v", "a"})

			// Assert
			assertErrorNaming(t, err, c.want)
		})
	}
}

func TestVersion(t *testing.T) {
	cases := []struct {
		name, raw, want string
	}{
		{"the version", `{"v": 2}`, ""},
		{"no version", `{}`, `the doc says its version by "v"`},
		{"another version", `{"v": 1}`, "the doc is of v 1, and this tool reads 2"},
		{"a version 2.0", `{"v": 2.0}`, "the doc is of v 2.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			doc, err := Object([]byte(c.raw), "the doc", []string{"v"})
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = Version(doc, "the doc", "v", 2)

			// Assert
			assertErrorNaming(t, err, c.want)
		})
	}
}

func TestVersionSaysTheVersionGiven(t *testing.T) {
	// Setup
	doc, err := Object([]byte(`{"v": 1}`), "the doc", []string{"v"})
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = Version(doc, "the doc", "v", 2)

	// Assert
	var v *VersionError
	if !errors.As(err, &v) || v.Got != "1" || v.Want != 2 {
		t.Errorf("err = %#v, want a VersionError of 1 for 2", err)
	}
}

func TestTrimBOM(t *testing.T) {
	cases := []struct {
		name, raw, want string
	}{
		{"a byte order mark", "\xef\xbb\xbf{}", "{}"},
		{"none", "{}", "{}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got := string(TrimBOM([]byte(c.raw)))

			// Assert
			if got != c.want {
				t.Errorf("TrimBOM(%q) = %q, want %q", c.raw, got, c.want)
			}
		})
	}
}
