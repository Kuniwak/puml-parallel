package quoted

import (
	"reflect"
	"testing"
)

func TestEach(t *testing.T) {
	cases := []struct {
		name string
		ss   []string
		want []string
	}{
		{"none", nil, []string{}},
		{"names in order", []string{"b", "a"}, []string{`"b"`, `"a"`}},
		{"a name with a quote", []string{`a"b`}, []string{`"a\"b"`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			ss := c.ss

			// Execute
			got := Each(ss)

			// Assert
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("Each(%q) = %q, want %q", ss, got, c.want)
			}
		})
	}
}

func TestList(t *testing.T) {
	cases := []struct {
		name string
		ss   []string
		want string
	}{
		{"none", nil, ""},
		{"one name", []string{"a"}, `"a"`},
		{"names in order", []string{"b", "a"}, `"b", "a"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			ss := c.ss

			// Execute
			got := List(ss)

			// Assert
			if got != c.want {
				t.Errorf("List(%q) = %s, want %s", ss, got, c.want)
			}
		})
	}
}

func TestSentence(t *testing.T) {
	cases := []struct {
		name string
		ss   []string
		want string
	}{
		{"none", nil, ""},
		{"one name", []string{"a"}, `"a"`},
		{"two names", []string{"a", "b"}, `"a" and "b"`},
		{"three names in order", []string{"c", "a", "b"}, `"c", "a" and "b"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			ss := c.ss

			// Execute
			got := Sentence(ss)

			// Assert
			if got != c.want {
				t.Errorf("Sentence(%q) = %s, want %s", ss, got, c.want)
			}
		})
	}
}
