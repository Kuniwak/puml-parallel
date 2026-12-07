package lts

import (
	"slices"
	"testing"
)

func TestCheckTrace(t *testing.T) {
	// a → (τ → b → STOP)
	l := New(0)
	l.Add(0, "a", 1)
	l.Add(1, Tau, 2)
	l.Add(2, "b", 3)
	cases := []struct {
		name  string
		trace []string
		want  string
	}{
		{"the empty trace", nil, ""},
		{"a trace through a τ step", []string{"a", "b"}, ""},
		{"an event the process cannot take there", []string{"a", "a"}, "a, after [a], is no event of the process"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			err := l.CheckTrace(c.trace)

			// Assert
			if c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
}

func TestCheckRefusal(t *testing.T) {
	// (a → STOP □ b → STOP) ⊓ SKIP, after which a, b and ✓ may each be refused,
	// but not a and ✓ together nor b and ✓ together
	l := New(0)
	l.Add(0, Tau, 1)
	l.Add(0, Tau, 2)
	l.Add(1, "a", 3)
	l.Add(1, "b", 4)
	l.Add(2, Tick, 5)
	in := func(labels ...string) func(string) bool {
		return func(l string) bool { return slices.Contains(labels, l) }
	}
	cases := []struct {
		name    string
		trace   []string
		refuses func(string) bool
		want    string
	}{
		{"every event but ✓, where ✓ can happen", nil, in("a", "b"), ""},
		{"✓ where some stable state cannot terminate", nil, in(Tick), ""},
		{"no more than some stable state refuses", nil, in("a", Tick), "after [], the process refuses no set that refuses all of a, ✓"},
		{"everything after the end", []string{Tick}, in("a", "b", Tick), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			err := l.CheckRefusal(c.trace, c.refuses)

			// Assert
			if c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
}
