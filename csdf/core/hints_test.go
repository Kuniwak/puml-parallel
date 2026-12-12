package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestOneHintsIsTheHintsOfTheOneHoldingAny(t *testing.T) {
	h := core.Hints{Unchanged: []string{"n"}}
	cases := map[string]struct {
		given   []core.Hints
		want    core.Hints
		wantErr string
	}{
		"none":         {},
		"one of two":   {given: []core.Hints{{}, h}, want: h},
		"two, not yet": {given: []core.Hints{h, h}, wantErr: "the hints of 2 next-state functions on one edge are not written yet"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := core.OneHints(c.given...)

			// Assert
			if c.wantErr != "" {
				if err == nil || err.Error() != c.wantErr {
					t.Errorf("error = %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestRenamedRenamesTheStateVariablesAndTheHolesApart(t *testing.T) {
	// Setup
	h := core.Hints{
		Unchanged: []string{"n"},
		Copies:    []core.HintCopy{{To: "n", From: "m"}},
		Reads:     []core.HintRead{{Key: "m", Holes: []string{"n", "x"}}},
	}
	v := func(s string) string { return s + "_1" }
	hole := func(s string) string { return s + "_h" }

	// Execute
	got := h.Renamed(v, hole)

	// Assert
	want := core.Hints{
		Unchanged: []string{"n_1"},
		Copies:    []core.HintCopy{{To: "n_1", From: "m_1"}},
		Reads:     []core.HintRead{{Key: "m_1", Holes: []string{"n_h", "x_h"}}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestRenamingRenamesTheNamesItHoldsAndKeepsTheRest(t *testing.T) {
	// Setup
	v := core.Renaming(map[string]string{"n": "n_1"})

	// Execute
	got := []string{v("n"), v("m"), core.Same("n")}

	// Assert
	if diff := cmp.Diff([]string{"n_1", "m", "n"}, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestFieldNameIsTheInverseOfFieldOf(t *testing.T) {
	cases := map[string]struct {
		m, x   string
		want   string
		wantOK bool
	}{
		"a field of the map":     {m: "cs", x: core.FieldOf("cs")("n"), want: "n", wantOK: true},
		"a field of a field":     {m: "M", x: core.FieldOf("M")("cs.n"), want: "cs.n", wantOK: true},
		"a name of no map":       {m: "cs", x: "n"},
		"a field of another map": {m: "cs", x: "ks.n"},
		"a map with no field":    {m: "cs", x: "cs."},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := core.FieldName(c.m, c.x)

			// Assert
			if got != c.want || ok != c.wantOK {
				t.Errorf("FieldName(%q, %q) = %q, %v; want %q, %v", c.m, c.x, got, ok, c.want, c.wantOK)
			}
		})
	}
}

func TestJoinedHoldsTheHintsOfEachInOrder(t *testing.T) {
	a := core.Hints{Unchanged: []string{"a.n"}, Reads: []core.HintRead{{Key: "a.k", Holes: []string{"x"}}}}
	b := core.Hints{Copies: []core.HintCopy{{To: "b.n", From: "b.m"}}, Reads: []core.HintRead{{Key: "b.k"}}}
	cases := map[string]struct {
		given []core.Hints
		want  core.Hints
	}{
		"none":           {},
		"one":            {given: []core.Hints{a}, want: a},
		"two, in order":  {given: []core.Hints{a, b}, want: core.Hints{Unchanged: []string{"a.n"}, Copies: []core.HintCopy{{To: "b.n", From: "b.m"}}, Reads: []core.HintRead{{Key: "a.k", Holes: []string{"x"}}, {Key: "b.k"}}}},
		"an empty among": {given: []core.Hints{{}, a, {}}, want: a},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.Joined(c.given...)

			// Assert
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
