package proofglue_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/proofglue"
)

// The proof glue answers define: an atom by its text, a function by its
// call; defs by its DEFS; and renders and lifts the constructs as
// applications of the skeleton's csdf_* constants.

const (
	hello = `{"op": "hello", "protocol": 3}`
	defs  = "theory Defs imports Csdf_Value begin\ndefinition next :: \"val \\<Rightarrow> val\" where \"next v \\<equiv> v\"\nend\n"
)

// wrapped is DEFS of an Isabelle glue.
var wrapped = map[string]string{"Defs.thy": defs}

func lift(atom string) string { return `{"op": "lift", "role": "guard", "atom": ` + atom + `}` }

func render(form, primed string) string {
	return `{"op": "render", "form": ` + form + `, "role": "post", "primed": ` + primed + `}`
}

func define(fields string) string {
	return `{"op": "define", "name": "c", ` + fields + `}`
}

func value(t *testing.T, text string) any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader([]byte(text)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return v
}

// TestTheGlueAnswersEachRequest asks a glue greeted with hello the request
// of each case; an answer wanted as "error: TEXT" is an error holding
// TEXT, any other the JSON wanted.
func TestTheGlueAnswersEachRequest(t *testing.T) {
	hide := `{"hide": {"body": {"and": [{"empty": [{"arg": 0}]}, {"atom": {"text": ["", " > 0"], "holes": [1], "primed": [true, false]}}]}, "field": 1}}`
	cases := map[string]struct {
		prover  string
		defs    map[string]string
		request string
		want    string
	}{
		"hello names the prover and provides proof": {"isabelle", wrapped, hello,
			`{"language": "isabelle", "protocol": 3, "provides": ["proof", "rendering"], "markers": "2", "reads": ["1", "2"], "supports": ["lift"]}`},
		"define of an atom gives its text with the params": {"isabelle", wrapped,
			define(`"target": "isabelle", "params": ["p1", "p2"], "atom": {"text": ["", " > ", ""], "holes": [1, 0], "primed": [false, false]}`), `{"definition": "p2 > p1"}`},
		"define of a function gives its call":      {"isabelle", wrapped, define(`"target": "isabelle", "params": ["p1"], "function": "next"`), `{"definition": "next p1"}`},
		"define of a function of two arguments":    {"isabelle", wrapped, define(`"target": "isabelle", "params": ["p1", "p2"], "function": "pair"`), `{"definition": "pair p1 p2"}`},
		"define of a function of none":             {"isabelle", wrapped, define(`"target": "isabelle", "params": [], "function": "origin"`), `{"definition": "origin"}`},
		"define of a type leaves it declared":      {"isabelle", wrapped, define(`"target": "isabelle", "params": ["p1"], "type": "Nat"`), `{"definition": null}`},
		"define with no target":                    {"isabelle", wrapped, define(`"params": ["v"], "function": "next"`), `{"definition": "next v"}`},
		"define refuses another target":            {"isabelle", wrapped, define(`"target": "lean", "type": "Nat", "params": ["p1"]`), "error: this glue reads isabelle, not lean"},
		"define refuses an atom beyond its params": {"isabelle", wrapped, define(`"params": ["a"], "atom": {"text": ["", ""], "holes": [3], "primed": []}`), "error: the argument 3"},
		"define needs params":                      {"isabelle", wrapped, define(`"type": "Nat"`), "error: malformed request"},
		"defs is the DEFS verbatim by its name":    {"lean", map[string]string{"Defs.lean": defs}, `{"op": "defs"}`, `{"files": {"Defs.lean": ` + quote(defs) + `}}`},
		"defs without DEFS is no file":             {"lean", nil, `{"op": "defs"}`, `{"files": {}}`},
		"an unknown request is refused":            {"lean", nil, `{"op": "guard"}`, `error: this proof glue has no request "guard"`},
		"render of a literal in Isabelle": {"isabelle", nil, render(`{"eq": [{"arg": 0}, {"value": 0}]}`, `[true]`),
			`{"atom": {"text": ["csdf_eq ", " (ValInt 0)"], "holes": [0], "primed": [true]}}`},
		"render of a literal in Lean": {"lean", nil, render(`{"eq": [{"arg": 0}, {"value": 0}]}`, `[true]`),
			`{"atom": {"text": ["csdf_eq ", " (Val.ValInt 0)"], "holes": [0], "primed": [true]}}`},
		"render of two states in Isabelle": {"isabelle", nil, render(`{"at": [{"arg": 0}, "Busy", "Done"]}`, `[false]`),
			`{"atom": {"text": ["csdf_at ", " [''Busy'', ''Done'']"], "holes": [0], "primed": [false]}}`},
		"render of two states in Lean": {"lean", nil, render(`{"at": [{"arg": 0}, "Busy", "Done"]}`, `[false]`),
			`{"atom": {"text": ["csdf_at ", " [\"Busy\", \"Done\"]"], "holes": [0], "primed": [false]}}`},
		"render of a conjunction in a form argument in Isabelle": {"isabelle", nil, render(hide, `[true, false]`),
			`{"atom": {"text": ["csdf_hide (csdf_empty ", " \\<and> (", " > 0)) ", ""], "holes": [0, 1, 1], "primed": [true, false]}}`},
		"render of a conjunction in a form argument in Lean": {"lean", nil, render(hide, `[true, false]`),
			`{"atom": {"text": ["csdf_hide (csdf_empty ", " ∧ (", " > 0)) ", ""], "holes": [0, 1, 1], "primed": [true, false]}}`},
		"render of any_value in Isabelle": {"isabelle", nil, render(`{"any_value": {"var": 0, "type": "Nat"}}`, `[true]`),
			`{"atom": {"text": ["csdf_any_value ", " ''Nat''"], "holes": [0], "primed": [true]}}`},
		"render of any_value in Lean": {"lean", nil, render(`{"any_value": {"var": 0, "type": "Nat"}}`, `[true]`),
			`{"atom": {"text": ["csdf_any_value ", " \"Nat\""], "holes": [0], "primed": [true]}}`},
		"render of a let": {"isabelle", nil, render(`{"let": {"body": {"atom": {"text": ["", " > 0"], "holes": [0], "primed": [false, false, false]}}, "bindings": [{"hole": 0, "primed": false, "term": {"index": {"map": {"arg": 1}, "key": {"arg": 2}}}}]}}`, `[false, false, false]`),
			`{"atom": {"text": ["csdf_let (", " > 0) [(", ", (csdf_index ", " ", "))]"], "holes": [0, 0, 1, 2], "primed": [false, false, false]}}`},
		"lift refuses a let binding a hole twice in Isabelle": {"isabelle", nil, lift(`{"text": ["csdf_let (", " > 0) [(", ", ", "), (", ", ", ")]"], "holes": [0, 0, 1, 0, 2], "primed": [false, false, false]}`),
			"error: each hole bound once"},
		"lift refuses a let binding a hole twice in Lean": {"lean", nil, lift(`{"text": ["csdf_let (", " > 0) [(", ", ", "), (", ", ", ")]"], "holes": [0, 0, 1, 0, 2], "primed": [false, false, false]}`),
			"error: each hole bound once"},
		"lift reads an application spaced otherwise": {"isabelle", nil, lift(`{"text": ["csdf_at  ", "   [ ''Busy'' ,''Done'' ]"], "holes": [0], "primed": [false]}`),
			`{"lifted": {"at": [{"arg": 0}, "Busy", "Done"]}}`},
		"lift leaves an atom of no constant opaque": {"isabelle", nil, lift(`{"text": ["", " > 0"], "holes": [0], "primed": [false]}`), `{"lifted": null}`},
		"lift leaves a marker under a disjunction opaque": {"isabelle", nil, lift(`{"text": ["csdf_empty ", " \\<or> ", " > 0"], "holes": [0, 1], "primed": [false, false]}`),
			`{"lifted": null}`},
		"lift refuses a constant of no construct": {"isabelle", nil, lift(`{"text": ["csdf_nothing ", ""], "holes": [0], "primed": [false]}`), "error: the atom"},
		"lift refuses too few arguments":          {"isabelle", nil, lift(`{"text": ["csdf_eq ", ""], "holes": [0], "primed": [false]}`), "error: the atom"},
		"lift refuses a state that is no string":  {"isabelle", nil, lift(`{"text": ["csdf_at ", " [Busy]"], "holes": [0], "primed": [false]}`), "error: the atom"},
		"lift gives a literal in the tagged encoding": {"lean", nil, lift(`{"text": ["csdf_eq ", " (Val.ValArray [Val.ValInt 1, Val.ValFloat false 3 (-1)])"], "holes": [0], "primed": [false]}`),
			`{"lifted": {"eq": [{"arg": 0}, {"value": {"tuple": [1, 1.5]}}]}}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			g, err := proofglue.New(c.prover, c.defs)
			if err != nil {
				t.Fatal(err)
			}
			if c.request != hello {
				g.Answer([]byte(hello))
			}

			// Execute
			got := g.Answer([]byte(c.request))

			// Assert
			if said, ok := strings.CutPrefix(c.want, "error: "); ok {
				var answer struct{ Error string }
				if json.Unmarshal(got, &answer) != nil || !strings.Contains(answer.Error, said) {
					t.Errorf("answered %s, want an error saying %q", got, said)
				}
				return
			}
			if !reflect.DeepEqual(value(t, string(got)), value(t, c.want)) {
				t.Errorf("answered %s, want %s", got, c.want)
			}
		})
	}
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestARequestBeforeHelloIsRefused(t *testing.T) {
	g, err := proofglue.New("lean", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(g.Answer([]byte(`{"op": "defs"}`))); !strings.Contains(got, "say hello first") {
		t.Errorf("answered %s", got)
	}
}

func TestAProverItDoesNotKnowIsRefused(t *testing.T) {
	if _, err := proofglue.New("coq", nil); err == nil {
		t.Error("started a glue of coq")
	}
}
