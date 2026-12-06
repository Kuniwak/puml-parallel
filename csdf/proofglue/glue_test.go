package proofglue_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/proofglue"
)

// The proof glue answers define: an atom by its text, a function by its
// call; prelude by its DEFS; and renders and lifts the constructs as
// applications of the skeleton's csdf_* constants.

const hello = `{"op": "hello", "protocol": 3}`

var provers = []string{"isabelle", "lean"}

func lift(atom string) string { return `{"op": "lift", "role": "guard", "atom": ` + atom + `}` }

const defs ="definition next :: \"val \\<Rightarrow> val\" where \"next v \\<equiv> v\"\n"

func greeted(t *testing.T, prover, prelude string) *proofglue.Glue {
	t.Helper()
	g, err := proofglue.New(prover, prelude)
	if err != nil {
		t.Fatal(err)
	}
	ask(t, g, hello)
	return g
}

func ask(t *testing.T, g *proofglue.Glue, request string) string {
	t.Helper()
	answer, ok := g.Answer(request)
	if !ok {
		t.Fatalf("no answer to %s", request)
	}
	return answer
}

func TestHelloNamesTheProverAndProvidesProof(t *testing.T) {
	g, err := proofglue.New("isabelle", defs)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"language": "isabelle", "protocol": 3, "provides": ["proof", "rendering"], "markers": "2", "reads": ["1", "2"], "supports": ["lift"]}`
	if got := ask(t, g, hello); got != want {
		t.Errorf("hello answered %s, want %s", got, want)
	}
}

func TestDefineGivesTheTextWithTheParams(t *testing.T) {
	cases := map[string]struct{ request, want string }{
		"an atom": {`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1", "p2"], "atom": {"text": ["", " > ", ""], "holes": [1, 0], "primed": [false, false]}}`,
			`{"definition": "p2 > p1"}`},
		"a function, by its call":     {`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1"], "function": "next"}`, `{"definition": "next p1"}`},
		"a function of two arguments": {`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1", "p2"], "function": "pair"}`, `{"definition": "pair p1 p2"}`},
		"a function of none":          {`{"op": "define", "target": "isabelle", "name": "c", "params": [], "function": "origin"}`, `{"definition": "origin"}`},
		"a type, left declared":       {`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1"], "type": "Nat"}`, `{"definition": null}`},
		"no target":                   {`{"op": "define", "name": "c", "params": ["v"], "function": "next"}`, `{"definition": "next v"}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := ask(t, greeted(t, "isabelle", defs), c.request); got != c.want {
				t.Errorf("define answered %s, want %s", got, c.want)
			}
		})
	}
}

func TestDefineRefusesAnotherTarget(t *testing.T) {
	got := ask(t, greeted(t, "isabelle", defs), `{"op": "define", "target": "lean", "type": "Nat", "name": "c", "params": ["p1"]}`)
	if got != `{"error": "this glue reads isabelle, not lean"}` {
		t.Errorf("define answered %s", got)
	}
}

func TestPreludeIsTheDEFSVerbatim(t *testing.T) {
	cases := map[string]struct{ prelude, want string }{
		"DEFS":    {defs, `{"text": "definition next :: \"val \\<Rightarrow> val\" where \"next v \\<equiv> v\"\n"}`},
		"no DEFS": {"", `{"text": ""}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := ask(t, greeted(t, "lean", c.prelude), `{"op": "prelude"}`); got != c.want {
				t.Errorf("prelude answered %s, want %s", got, c.want)
			}
		})
	}
}

func TestAProverItDoesNotKnowIsRefused(t *testing.T) {
	if _, err := proofglue.New("coq", ""); err == nil {
		t.Error("started a glue of coq")
	}
}

func TestRenderSpellsAnApplicationOfTheSkeletonsConstant(t *testing.T) {
	hide := `{"hide": {"body": {"and": [{"empty": [{"arg": 0}]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [true, false]}}]}, "field": 1}}`
	cases := map[string]struct{ prover, form, primed, want string }{
		"isabelle: eq of a literal":  {"isabelle", `{"eq": [{"arg": 0}, {"value": 0}]}`, `[true]`, `{"text": ["csdf_eq ", " (ValInt 0)"], "holes": [0], "primed": [true]}`},
		"lean: eq of a literal":      {"lean", `{"eq": [{"arg": 0}, {"value": 0}]}`, `[true]`, `{"text": ["csdf_eq ", " (Val.ValInt 0)"], "holes": [0], "primed": [true]}`},
		"isabelle: at of two states": {"isabelle", `{"at": [{"arg": 0}, "Busy", "Done"]}`, `[false]`, `{"text": ["csdf_at ", " [''Busy'', ''Done'']"], "holes": [0], "primed": [false]}`},
		"lean: at of two states":     {"lean", `{"at": [{"arg": 0}, "Busy", "Done"]}`, `[false]`, `{"text": ["csdf_at ", " [\"Busy\", \"Done\"]"], "holes": [0], "primed": [false]}`},
		"isabelle: a conjunction":    {"isabelle", hide, `[true, false]`, `{"text": ["csdf_hide (csdf_empty ", " \\<and> (", " > 0)) ", ""], "holes": [0, 1, 1], "primed": [true, false]}`},
		"lean: a conjunction":        {"lean", hide, `[true, false]`, `{"text": ["csdf_hide (csdf_empty ", " ∧ (", " > 0)) ", ""], "holes": [0, 1, 1], "primed": [true, false]}`},
		"isabelle: any_value":        {"isabelle", `{"any_value": {"var": 0, "type": "Nat"}}`, `[true]`, `{"text": ["csdf_any_value ", " ''Nat''"], "holes": [0], "primed": [true]}`},
		"lean: any_value":            {"lean", `{"any_value": {"var": 0, "type": "Nat"}}`, `[true]`, `{"text": ["csdf_any_value ", " \"Nat\""], "holes": [0], "primed": [true]}`},
		"isabelle: let":              {"isabelle", `{"let": {"body": {"atom": {"text": ["", " > 0"], "holes": [0], "primed": [false, false, false]}}, "bindings": [{"hole": 0, "primed": false, "term": {"index": {"map": {"arg": 1}, "key": {"arg": 2}}}}]}}`, `[false, false, false]`, `{"text": ["csdf_let (", " > 0) [(", ", (csdf_index ", " ", "))]"], "holes": [0, 0, 1, 2], "primed": [false, false, false]}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := ask(t, greeted(t, c.prover, ""), `{"op": "render", "form": `+c.form+`, "role": "post", "primed": `+c.primed+`}`)
			if want := `{"atom": ` + c.want + `}`; got != want {
				t.Errorf("render answered %s, want %s", got, want)
			}
		})
	}
}

func TestLiftRefusesALetBindingOneHoleTwice(t *testing.T) {
	for _, prover := range provers {
		t.Run(prover, func(t *testing.T) {
			got := ask(t, greeted(t, prover, ""), lift(`{"text": ["csdf_let (", " > 0) [(", ", ", "), (", ", ", ")]"], "holes": [0, 0, 1, 0, 2], "primed": [false, false, false]}`))
			if !strings.Contains(got, "each hole bound once") {
				t.Errorf("lift answered %s", got)
			}
		})
	}
}

func TestLiftReadsAnApplicationSpacedOtherwise(t *testing.T) {
	got := ask(t, greeted(t, "isabelle", ""), lift(`{"text": ["csdf_at  ", "   [ ''Busy'' ,''Done'' ]"], "holes": [0], "primed": [false]}`))
	if want := `{"lifted": {"at": [{"arg": 0}, "Busy", "Done"]}}`; got != want {
		t.Errorf("lift answered %s, want %s", got, want)
	}
}

func TestLiftLeavesAnAtomOfNoMarkerOpaque(t *testing.T) {
	for name, a := range map[string]string{
		"no constant of the skeleton":  `{"text": ["", " > 0"], "holes": [0], "primed": [false]}`,
		"a marker under a disjunction": `{"text": ["csdf_empty ", " \\<or> ", " > 0"], "holes": [0, 1], "primed": [false, false]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got := ask(t, greeted(t, "isabelle", ""), lift(a)); got != `{"lifted": null}` {
				t.Errorf("lift answered %s", got)
			}
		})
	}
}

func TestLiftRefusesAReservedConstantOfTheWrongShape(t *testing.T) {
	for name, a := range map[string]string{
		"no construct":              `{"text": ["csdf_nothing ", ""], "holes": [0], "primed": [false]}`,
		"too few arguments":         `{"text": ["csdf_eq ", ""], "holes": [0], "primed": [false]}`,
		"a state that is no string": `{"text": ["csdf_at ", " [Busy]"], "holes": [0], "primed": [false]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got := ask(t, greeted(t, "isabelle", ""), lift(a)); !strings.HasPrefix(got, `{"error": "the atom `) {
				t.Errorf("lift answered %s", got)
			}
		})
	}
}
