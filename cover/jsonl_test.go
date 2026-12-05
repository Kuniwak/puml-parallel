package cover

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestReadRows(t *testing.T) {
	two := 2.0
	cases := map[string]struct {
		in   string
		want []Row
	}{
		"one row is read per line": {
			in: `{"candidate":"a","criterion":"edge","item":"e1"}
{"candidate":"b","criterion":"guard","item":"g1","weight":2}
`,
			want: []Row{
				{Candidate: "a", Criterion: "edge", Item: "e1"},
				{Candidate: "b", Criterion: "guard", Item: "g1", Weight: &two},
			},
		},
		"blank lines are skipped": {
			in:   "\n" + `{"candidate":"a","criterion":"edge","item":"e1"}` + "\n\n",
			want: []Row{{Candidate: "a", Criterion: "edge", Item: "e1"}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := ReadRows(strings.NewReader(c.in))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestReadRowsRefusal(t *testing.T) {
	cases := map[string]struct {
		in   string
		want string
	}{
		"a line missing a field": {
			in:   `{"candidate":"a","item":"e1"}` + "\n",
			want: `line 1: no "criterion"`,
		},
		"a weight of zero": {
			in:   `{"candidate":"a","criterion":"edge","item":"e1","weight":0}` + "\n",
			want: `line 1: "weight" 0 is not positive`,
		},
		"a negative weight": {
			in:   `{"candidate":"a","criterion":"edge","item":"e1","weight":-1}` + "\n",
			want: `line 1: "weight" -1 is not positive`,
		},
		"an unknown field": {
			in:   `{"candidate":"a","criterion":"edge","item":"e1","wieght":2}` + "\n",
			want: `line 1: json: unknown field "wieght"`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadRows(strings.NewReader(c.in))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want a refusal saying %q", err, c.want)
			}
		})
	}
}

func TestReadKeys(t *testing.T) {
	cases := map[string]struct {
		in   string
		want []Key
	}{
		"the universe is read": {
			in:   `{"criterion":"edge","item":"e1"}` + "\n",
			want: []Key{{"edge", "e1"}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := ReadKeys(strings.NewReader(c.in))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestReadKeysRefusal(t *testing.T) {
	cases := map[string]struct {
		in   string
		want string
	}{
		"a candidate": {
			in:   `{"candidate":"a","criterion":"edge","item":"e1"}` + "\n",
			want: `line 1: unknown field "candidate"`,
		},
		"a weight": {
			in:   `{"criterion":"edge","item":"e1","weight":2}` + "\n",
			want: `line 1: unknown field "weight"`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadKeys(strings.NewReader(c.in))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want a refusal saying %q", err, c.want)
			}
		})
	}
}

func TestReadWeightsRefusal(t *testing.T) {
	cases := map[string]struct {
		in   string
		want string
	}{
		"a weight of zero": {
			in:   `{"edge": 1, "guard": 0}`,
			want: `criterion "guard" weighs 0, which is not positive`,
		},
		"a negative weight": {
			in:   `{"edge": -2}`,
			want: `criterion "edge" weighs -2, which is not positive`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadWeights(strings.NewReader(c.in))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want a refusal saying %q", err, c.want)
			}
		})
	}
}

func TestWriteKeysWritesOneLinePerKey(t *testing.T) {
	// Setup
	keys := []Key{{"edge", "a --> b : go (L3)"}, {"edge", "b --> a : back (L4)"}}
	var buf bytes.Buffer

	// Execute
	if err := WriteKeys(&buf, keys); err != nil {
		t.Fatal(err)
	}

	// Assert
	want := `{"criterion":"edge","item":"a --> b : go (L3)"}
{"criterion":"edge","item":"b --> a : back (L4)"}
`
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Error(diff)
	}
}

func TestWriteRowsWritesOneLinePerRow(t *testing.T) {
	// Setup
	rows := []Row{{Candidate: "t1.tsv", Criterion: "edge", Item: "a --> b : go (L3)"}}
	var buf bytes.Buffer

	// Execute
	if err := WriteRows(&buf, rows); err != nil {
		t.Fatal(err)
	}

	// Assert
	want := `{"candidate":"t1.tsv","criterion":"edge","item":"a --> b : go (L3)"}
`
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Error(diff)
	}
}

func TestWriteJSONLDoesNotEscapeAnArrow(t *testing.T) {
	// Setup
	chosen := []Choice{{Candidate: "t1.tsv", Gain: 1, New: []Key{{"edge", "a --> b : go (L3)"}}}}
	var buf bytes.Buffer

	// Execute
	if err := WriteJSONL(&buf, chosen); err != nil {
		t.Fatal(err)
	}

	// Assert
	want := `{"rank":1,"candidate":"t1.tsv","gain":1,"new":[{"criterion":"edge","item":"a --> b : go (L3)"}]}
`
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Error(diff)
	}
}
