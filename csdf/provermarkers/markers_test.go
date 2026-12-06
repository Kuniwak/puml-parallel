package provermarkers_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pyjson"
)

// A form round-trips through its rendering, lift reads exactly what render
// writes, and a reserved csdf_ constant of the wrong shape is an error
// wherever it stands.

func value(t *testing.T, text string) pyjson.Value {
	t.Helper()
	v, err := pyjson.Decode([]byte(text))
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return v
}

// form is the FORM of text, its literals decoded from the tagged encoding.
func form(t *testing.T, text string) pyjson.Value {
	t.Helper()
	v, err := pyjson.FormValues(value(t, text), pyjson.FromWire)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// shown is a lifted FORM as text, its literals in the tagged encoding.
func shown(t *testing.T, v pyjson.Value) string {
	t.Helper()
	if v == nil {
		return "null"
	}
	w, err := pyjson.FormValues(v, pyjson.ToWire)
	if err != nil {
		t.Fatal(err)
	}
	return pyjson.Dumps(w)
}

func markers(t *testing.T, prover string) *provermarkers.Glue {
	t.Helper()
	g, err := provermarkers.New(prover)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func roundTrip(t *testing.T, prover, text, primed string) {
	t.Helper()
	g := markers(t, prover)
	atom, err := g.Render(form(t, text), value(t, primed))
	if err != nil {
		t.Fatal(err)
	}
	got, err := g.Lift(atom)
	if err != nil {
		t.Fatal(err)
	}
	if want := pyjson.Dumps(value(t, text)); shown(t, got) != want {
		t.Errorf("lifted %s, want %s", shown(t, got), want)
	}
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

func TestRenderRefusesAFloatOfNoLiteral(t *testing.T) {
	for _, prover := range provermarkers.Provers {
		for _, v := range []string{"NaN", "Infinity", "-Infinity"} {
			t.Run(prover+": "+v, func(t *testing.T) {
				f := pyjson.NewObject("eq", pyjson.List{pyjson.NewObject("arg", pyjson.Int(0)), pyjson.NewObject("value", value(t, v))})
				if _, err := markers(t, prover).Render(f, pyjson.List{true}); err == nil {
					t.Error("rendered a float of no literal")
				}
			})
		}
	}
}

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

func lift(t *testing.T, prover, atom string) (string, error) {
	t.Helper()
	got, err := markers(t, prover).Lift(value(t, atom))
	if err != nil {
		return "", err
	}
	return shown(t, got), nil
}

func TestAConjunctionAtTheTopOfNoMarkerLiftsToItsConjuncts(t *testing.T) {
	atoms := map[string]string{
		"isabelle": `{"text": ["", " > 0 \\<and> ", " < 3"], "holes": [0, 1], "primed": [false, false]}`,
		"lean":     `{"text": ["", " > 0 ∧ ", " < 3"], "holes": [0, 1], "primed": [false, false]}`,
	}
	want := `{"and": [{"atom": {"text": ["", " > 0"], "holes": [0], "primed": [false, false]}}, {"atom": {"text": ["", " < 3"], "holes": [1], "primed": [false, false]}}]}`
	for prover, a := range atoms {
		t.Run(prover, func(t *testing.T) {
			if got, err := lift(t, prover, a); err != nil || got != want {
				t.Errorf("lifted %s, %v; want %s", got, err, want)
			}
		})
	}
}

func TestTextOfNoMarkerTheMarkersCannotReadIsAnOpaqueAtom(t *testing.T) {
	atoms := map[string]string{
		"a disjunction":      `{"text": ["", " > 0 \\<or> ", " < 3"], "holes": [0, 1], "primed": [false, false]}`,
		"a non-ASCII string": `{"text": ["f ''鍵'' \\<and> ", " > 0"], "holes": [0], "primed": [false]}`,
		"a binder":           `{"text": ["\\<forall>x. x > ", " \\<and> x < 3"], "holes": [0], "primed": [false]}`,
	}
	for name, a := range atoms {
		t.Run(name, func(t *testing.T) {
			if got, err := lift(t, "isabelle", a); err != nil || got != "null" {
				t.Errorf("lifted %s, %v; want an opaque atom", got, err)
			}
		})
	}
}

func TestLiftRefusesWhatRenderDoesNotWrite(t *testing.T) {
	cases := map[string]struct{ prover, atom string }{
		"an escape render does not write":               {"lean", `{"text": ["csdf_at ", " [\"a\\nb\"]"], "holes": [0], "primed": [false]}`},
		"a malformed hexadecimal escape":                {"lean", `{"text": ["csdf_at ", " [\"\\xZZ\"]"], "holes": [0], "primed": [false]}`},
		"a hexadecimal escape of a printable character": {"lean", `{"text": ["csdf_at ", " [\"\\x41\"]"], "holes": [0], "primed": [false]}`},
		"a non-ASCII string in quotes":                  {"isabelle", `{"text": ["csdf_at ", " [''鍵'']"], "holes": [0], "primed": [false]}`},
		"an ASCII string as bytes":                      {"isabelle", `{"text": ["csdf_at ", " [[CHR 0x41]]"], "holes": [0], "primed": [false]}`},
		"a literal string as bytes":                     {"isabelle", `{"text": ["csdf_eq ", " (ValString [CHR 0x41])"], "holes": [0], "primed": [false]}`},
	}
	for name, c := range cases {
		t.Run(c.prover+": "+name, func(t *testing.T) {
			if _, err := lift(t, c.prover, c.atom); !provermarkers.IsMarkerError(err) {
				t.Errorf("lift gave %v, want a MarkerError", err)
			}
		})
	}
}

func TestLiftReadsAConjunctionInAFormArgument(t *testing.T) {
	a := `{"text": ["csdf_exists ''T'' ", " (csdf_empty ", " \\<and> (", " > 0))"], "holes": [1, 0, 1], "primed": [false, false]}`
	want := `{"exists": {"type": "T", "bound": 1, "body": {"and": [{"empty": [{"arg": 0}]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [false, false]}}]}}}`
	if got, err := lift(t, "isabelle", a); err != nil || got != want {
		t.Errorf("lifted %s, %v; want %s", got, err, want)
	}
}

func TestAReservedConstantOfTheWrongShapeIsAnErrorAnywhere(t *testing.T) {
	atoms := map[string]string{
		"under a disjunction": `{"text": ["csdf_eq ", " \\<or> ", " > 0"], "holes": [0, 1], "primed": [false, false]}`,
		"as an argument":      `{"text": ["f (csdf_at ", " [Busy])"], "holes": [0], "primed": [false]}`,
		"after an operator":   `{"text": ["", " > 0 \\<longrightarrow> csdf_empty"], "holes": [0], "primed": [false]}`,
	}
	for name, a := range atoms {
		t.Run(name, func(t *testing.T) {
			if _, err := lift(t, "isabelle", a); !provermarkers.IsMarkerError(err) {
				t.Errorf("lift gave %v, want a MarkerError", err)
			}
		})
	}
}

func TestAReservedConstantOfItsShapeElsewhereStaysOpaque(t *testing.T) {
	atoms := map[string]string{
		"under a disjunction": `{"text": ["csdf_empty ", " \\<or> ", " > 0"], "holes": [0, 1], "primed": [false, false]}`,
		"as an argument":      `{"text": ["f (csdf_at ", " [''Busy''])"], "holes": [0], "primed": [false]}`,
	}
	for name, a := range atoms {
		t.Run(name, func(t *testing.T) {
			if got, err := lift(t, "isabelle", a); err != nil || got != "null" {
				t.Errorf("lifted %s, %v; want an opaque atom", got, err)
			}
		})
	}
}

func TestATermConstructRenderedAsAConjunctIsAnError(t *testing.T) {
	for _, prover := range provermarkers.Provers {
		t.Run(prover, func(t *testing.T) {
			_, err := markers(t, prover).Render(form(t, `{"index": {"map": {"arg": 0}, "key": {"arg": 1}}}`), pyjson.List{false, false})
			want := "ValueError: the construct index is a TERM, which does not stand as a conjunct"
			if err == nil || err.Error() != want {
				t.Errorf("render gave %v, want %s", err, want)
			}
		})
	}
}
