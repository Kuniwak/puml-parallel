package provermarkers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// A form round-trips through its rendering, lift reads exactly what render
// writes, and a reserved csdf_ constant of the wrong shape is an error
// wherever it stands.

func decode[T any](t *testing.T, text string) T {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader([]byte(text)))
	dec.UseNumber()
	var v T
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return v
}

func markers(t *testing.T, prover string) *provermarkers.Glue {
	t.Helper()
	g, err := provermarkers.New(prover)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func assertForm(t *testing.T, want string, got rendering.Form, ok bool) {
	t.Helper()
	if want == "null" {
		if ok {
			t.Errorf("lifted %v, want an opaque atom", got)
		}
		return
	}
	if equal, err := rendering.Equal(decode[any](t, want), got); err != nil || !equal || !ok {
		b, _ := json.Marshal(got)
		t.Errorf("lifted %s, want %s", b, want)
	}
}

func roundTrip(t *testing.T, prover, form, primed string) {
	t.Helper()
	g := markers(t, prover)
	atom, err := g.Render(decode[rendering.Form](t, form), core.RoleGuard, decode[[]bool](t, primed))
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := g.Lift(atom, core.RoleGuard, provermarkers.Markers)
	if err != nil {
		t.Fatal(err)
	}
	assertForm(t, form, got, ok)
}

func lift(t *testing.T, prover, atom string) (rendering.Form, bool, error) {
	t.Helper()
	return markers(t, prover).Lift(decode[clause.AtomWire](t, atom), core.RoleGuard, provermarkers.Markers)
}

func TestALiteralLiftsFromItsRendering(t *testing.T) {
	literals := map[string]string{
		"a non-ASCII string":                 `"鍵"`,
		"a string of quotes and a backslash": `"a\"b'c\\d"`,
		"a string of control characters":     `"a\nb\u007f"`,
		"the empty string":                   `""`,
		"a negative integer":                 `-12345678901234567890`,
		"zero":                               `0`,
		"a float":                            `1.5`,
		"a negative float":                   `-0.25`,
		"the smallest float":                 `5e-324`,
		"a large float":                      `-2.5e+300`,
		"a float zero":                       `0.0`,
		"a truth value":                      `false`,
		"a tuple":                            `{"tuple": [1, "a", {"tuple": [true]}]}`,
		"the empty tuple":                    `{"tuple": []}`,
		"a map":                              `{"map": [["xs", {"tuple": [1.5, true, -3]}], ["名前", "a\"b"]]}`,
		"the empty map":                      `{"map": []}`,
	}
	for _, prover := range provermarkers.Provers {
		for name, v := range literals {
			t.Run(prover+": "+name, func(t *testing.T) {
				roundTrip(t, prover, `{"eq": [{"arg": 0}, {"value": `+v+`}]}`, `[true]`)
			})
		}
	}
}

func TestEverySharedFormLiftsFromItsRenderingInEachProver(t *testing.T) {
	data, err := os.ReadFile("../../csdfbmc/tests/marker_forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string          `json:"name"`
		Primed json.RawMessage `json:"primed"`
		Form   json.RawMessage `json:"form"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, prover := range provermarkers.Provers {
		for _, c := range cases {
			t.Run(prover+": "+c.Name, func(t *testing.T) { roundTrip(t, prover, string(c.Form), string(c.Primed)) })
		}
	}
}

func TestRenderRefusesWhatHasNoLiteral(t *testing.T) {
	for _, prover := range provermarkers.Provers {
		for _, v := range []any{0.0 / zero(), json.Number("1e400"), nil, map[string]any{"set": []any{}}, []any{1}} {
			form := rendering.Form{"eq": []any{map[string]any{"arg": 0}, map[string]any{"value": v}}}
			if _, err := markers(t, prover).Render(form, core.RoleGuard, []bool{true}); err == nil {
				t.Errorf("%s rendered %v", prover, v)
			}
		}
	}
}

func zero() float64 { return 0 }

func TestAConjunctionAtTheTopLiftsFromItsRendering(t *testing.T) {
	forms := map[string]string{
		"of markers":              `{"and": [{"empty": [{"arg": 0}]}, {"empty": [{"arg": 1}]}]}`,
		"of a marker and an atom": `{"and": [{"empty": [{"arg": 0}]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [false, false]}}]}`,
		"of atoms":                `{"and": [{"atom": {"text": ["", " > 0"], "holes": [0], "primed": [false, false]}}, {"atom": {"text": ["", " < 3"], "holes": [1], "primed": [false, false]}}]}`,
	}
	for _, prover := range provermarkers.Provers {
		for name, f := range forms {
			t.Run(prover+": "+name, func(t *testing.T) { roundTrip(t, prover, f, `[false, false]`) })
		}
	}
}

func TestLiftReadsWhatTheMarkersSpell(t *testing.T) {
	cases := map[string]struct{ prover, atom, want string }{
		"a conjunction of no marker, in Isabelle": {"isabelle", `{"text": ["", " > 0 \\<and> ", " < 3"], "holes": [0, 1], "primed": [false, false]}`,
			`{"and": [{"atom": {"text": ["", " > 0"], "holes": [0], "primed": [false, false]}}, {"atom": {"text": ["", " < 3"], "holes": [1], "primed": [false, false]}}]}`},
		"a conjunction of no marker, in Lean": {"lean", `{"text": ["", " > 0 ∧ ", " < 3"], "holes": [0, 1], "primed": [false, false]}`,
			`{"and": [{"atom": {"text": ["", " > 0"], "holes": [0], "primed": [false, false]}}, {"atom": {"text": ["", " < 3"], "holes": [1], "primed": [false, false]}}]}`},
		"a conjunction in a form argument": {"isabelle", `{"text": ["csdf_exists ''T'' ", " (csdf_empty ", " \\<and> (", " > 0))"], "holes": [1, 0, 1], "primed": [false, false]}`,
			`{"exists": {"type": "T", "bound": 1, "body": {"and": [{"empty": [{"arg": 0}]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [false, false]}}]}}}`},
		"a disjunction":      {"isabelle", `{"text": ["", " > 0 \\<or> ", " < 3"], "holes": [0, 1], "primed": [false, false]}`, "null"},
		"a non-ASCII string": {"isabelle", `{"text": ["f ''鍵'' \\<and> ", " > 0"], "holes": [0], "primed": [false]}`, "null"},
		"a binder":           {"isabelle", `{"text": ["\\<forall>x. x > ", " \\<and> x < 3"], "holes": [0], "primed": [false]}`, "null"},
		"a marker of its shape under a disjunction": {"isabelle", `{"text": ["csdf_empty ", " \\<or> ", " > 0"], "holes": [0, 1], "primed": [false, false]}`, "null"},
		"a marker of its shape as an argument":      {"isabelle", `{"text": ["f (csdf_at ", " [''Busy''])"], "holes": [0], "primed": [false]}`, "null"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok, err := lift(t, c.prover, c.atom)
			if err != nil {
				t.Fatal(err)
			}
			assertForm(t, c.want, got, ok)
		})
	}
}

func TestLiftRefusesWhatRenderDoesNotWrite(t *testing.T) {
	cases := map[string]struct{ prover, atom string }{
		"an escape render does not write":                   {"lean", `{"text": ["csdf_at ", " [\"a\\nb\"]"], "holes": [0], "primed": [false]}`},
		"a malformed hexadecimal escape":                    {"lean", `{"text": ["csdf_at ", " [\"\\xZZ\"]"], "holes": [0], "primed": [false]}`},
		"a hexadecimal escape of a printable character":     {"lean", `{"text": ["csdf_at ", " [\"\\x41\"]"], "holes": [0], "primed": [false]}`},
		"a non-ASCII string in quotes":                      {"isabelle", `{"text": ["csdf_at ", " [''鍵'']"], "holes": [0], "primed": [false]}`},
		"an ASCII string as bytes":                          {"isabelle", `{"text": ["csdf_at ", " [[CHR 0x41]]"], "holes": [0], "primed": [false]}`},
		"a literal string as bytes":                         {"isabelle", `{"text": ["csdf_eq ", " (ValString [CHR 0x41])"], "holes": [0], "primed": [false]}`},
		"a constant of the wrong shape under a disjunction": {"isabelle", `{"text": ["csdf_eq ", " \\<or> ", " > 0"], "holes": [0, 1], "primed": [false, false]}`},
		"a constant of the wrong shape as an argument":      {"isabelle", `{"text": ["f (csdf_at ", " [Busy])"], "holes": [0], "primed": [false]}`},
		"a constant of the wrong shape after an operator":   {"isabelle", `{"text": ["", " > 0 \\<longrightarrow> csdf_empty"], "holes": [0], "primed": [false]}`},
	}
	for name, c := range cases {
		t.Run(c.prover+": "+name, func(t *testing.T) {
			var m *provermarkers.MarkerError
			if _, _, err := lift(t, c.prover, c.atom); !errors.As(err, &m) {
				t.Errorf("lift gave %v, want a MarkerError", err)
			}
		})
	}
}

func TestATermConstructRenderedAsAConjunctIsAnError(t *testing.T) {
	for _, prover := range provermarkers.Provers {
		t.Run(prover, func(t *testing.T) {
			_, err := markers(t, prover).Render(decode[rendering.Form](t, `{"index": {"map": {"arg": 0}, "key": {"arg": 1}}}`), core.RoleGuard, []bool{false, false})
			want := "provermarkers.Render: the construct index is a TERM, which does not stand as a conjunct"
			if err == nil || err.Error() != want {
				t.Errorf("render gave %v, want %s", err, want)
			}
		})
	}
}
