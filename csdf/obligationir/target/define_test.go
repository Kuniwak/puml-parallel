package target_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// defineSrc reads an atom, a function and a type.
const defineSrc = "@startuml\nstate \"s\" as s\ns : n ; Nat\n[*] --> s : @eq(n', 0)\ns --> s : tau ; $n > 0 ; @eq(n', next(n))\n@enduml\n"

// spy is a definer that records the requests and answers the atom with
// its text, the holes replaced by params, and anything else with null.
type spy struct{ requests []glue.DefineRequest }

func (s *spy) define(r glue.DefineRequest) (*string, error) {
	s.requests = append(s.requests, r)
	if r.Atom == nil {
		return nil, nil
	}
	text := r.Atom.Text[0]
	for i, h := range r.Atom.Holes {
		text += r.Params[h] + r.Atom.Text[i+1]
	}
	return &text, nil
}

func TestCompileAsksTheDefinerOfEachConstantOfTheEnvironment(t *testing.T) {
	type testCase struct {
		Target target.Name
		Said   []string
	}
	testCases := map[string]testCase{
		"isabelle": {Target: target.NameIsabelle, Said: []string{
			"\n\n(* $_0 > 0 *)\ndefinition csdf_atom__u24u__0_u20u_u3eu_u20u0 :: \"val \\<Rightarrow> bool\"\n  where \"csdf_atom__u24u__0_u20u_u3eu_u20u0 p1 \\<equiv> p1 > 0\"\n",
			"(* TODO(csdf): not formalised; this predicate is uninterpreted. *)\n(* next *)\nconsts csdf_fn_next :: \"val \\<Rightarrow> val\"\n",
			"consts csdf_type_Nat :: \"val \\<Rightarrow> bool\"\n",
		}},
		"lean": {Target: target.NameLean, Said: []string{
			"\n\n-- $_0 > 0\ndef csdf_atom__u24u__0_u20u_u3eu_u20u0 (p1 : Val) : Prop := p1 > 0\n",
			"-- TODO(csdf): not formalised; this predicate is uninterpreted.\n-- next\nopaque csdf_fn_next : Val → Val\n",
			"opaque csdf_type_Nat : Val → Prop\n",
		}},
	}
	compilers := map[string]func(w *strings.Builder, n target.Name, define target.Definer) error{
		"livelock freedom": func(w *strings.Builder, n target.Name, define target.Definer) error {
			return target.CompileDiagram(w, step2test.MustRead(t, defineSrc), n, define)
		},
		"refinement": func(w *strings.Builder, n target.Name, define target.Definer) error {
			return target.CompileDiagrams(w, obligationir.IRRefinementModeTrace, step2test.MustRead(t, defineSrc), step2test.MustRead(t, defineSrc), n, define)
		},
	}
	for name, tc := range testCases {
		for obligation, compile := range compilers {
			t.Run(name+" "+obligation, func(t *testing.T) {
				// Setup
				var s spy
				var sb strings.Builder

				// Execute
				err := compile(&sb, tc.Target, target.Ask{Define: s.define, AskPrelude: target.NoPrelude})

				// Assert
				if err != nil {
					t.Fatal(err)
				}
				want := []glue.DefineRequest{
					{Target: string(tc.Target), Atom: &clause.AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{false}}, Name: "csdf_atom__u24u__0_u20u_u3eu_u20u0", Params: []string{"p1"}},
					{Target: string(tc.Target), Function: "next", Name: "csdf_fn_next", Params: []string{"p1"}},
					{Target: string(tc.Target), Type: "Nat", Name: "csdf_type_Nat", Params: []string{"p1"}},
				}
				if diff := cmp.Diff(want, s.requests); diff != "" {
					t.Errorf("requests mismatch (-want +got):\n%s", diff)
				}
				for _, said := range tc.Said {
					if !strings.Contains(sb.String(), said) {
						t.Errorf("want %q in\n%s", said, sb.String())
					}
				}
			})
		}
	}
}

func TestCompileFailsWhenTheDefinerFails(t *testing.T) {
	// Setup
	failing := func(glue.DefineRequest) (*string, error) { return nil, errFailed }
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, step2test.MustRead(t, defineSrc), target.NameLean, target.Ask{Define: failing, AskPrelude: target.NoPrelude})

	// Assert
	if err == nil || !strings.Contains(err.Error(), errFailed.Error()) {
		t.Errorf("want the definer's error, got %v", err)
	}
	if sb.Len() != 0 {
		t.Errorf("want nothing written, got %q", sb.String())
	}
}

func TestCompileRefusesToDefineAnAtomReadBeforeAndAfterTheStep(t *testing.T) {
	// Setup: the guard and the post are one atom text, read before the step
	// and after it.
	src := "@startuml\nstate \"s\" as s\ns : n ; Nat\n[*] --> s : @eq(n', 0)\ns --> s : tau ; $n > 0 ; $n' > 0\n@enduml\n"
	var s spy
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, step2test.MustRead(t, src), target.NameIsabelle, target.Ask{Define: s.define, AskPrelude: target.NoPrelude})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the atom $_0 > 0 is read with an argument after the step in one clause and before it in another") {
		t.Errorf("want the atom refused, got %v", err)
	}
	if sb.Len() != 0 {
		t.Errorf("want nothing written, got %q", sb.String())
	}
}

func TestCompileKeepsAnAtomReadBeforeAndAfterTheStepWithNoDefinitions(t *testing.T) {
	// Setup
	src := "@startuml\nstate \"s\" as s\ns : n ; Nat\n[*] --> s : @eq(n', 0)\ns --> s : tau ; $n > 0 ; $n' > 0\n@enduml\n"
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, step2test.MustRead(t, src), target.NameIsabelle, target.NoDefinitions)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sb.String(), "consts csdf_atom__u24u__0_u20u_u3eu_u20u0 :: ") {
		t.Errorf("want the atom declared, got\n%s", sb.String())
	}
}

func TestCompileToIRJSONAsksNoDefiner(t *testing.T) {
	// Setup
	var s spy
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, step2test.MustRead(t, defineSrc), target.NameIRJSON, target.Ask{Define: s.define, AskPrelude: target.NoPrelude})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(s.requests) != 0 {
		t.Errorf("want no request, got %v", s.requests)
	}
}

var errFailed = errors.New("the definer failed")

// TestCompilePutsThePreludeAfterTheBuiltinsBeforeTheFirstDeclaration holds
// the prelude a proof glue gives to its place: after the header, the value
// type and the builtins, before the first declaration of the skeleton that
// is no builtin, of its states or its alphabet (docs/GLUE_COMMANDS.md,
// Proof definitions). The prelude reads a builtin, as a prelude may.
func TestCompilePutsThePreludeAfterTheBuiltinsBeforeTheFirstDeclaration(t *testing.T) {
	type testCase struct {
		Target       target.Name
		Prelude      string
		ValueTypeEnd string
		In, Index    string
	}
	testCases := map[string]testCase{
		"isabelle": {
			Target:       target.NameIsabelle,
			Prelude:      "definition Holds :: \"val \\<Rightarrow> val \\<Rightarrow> bool\" where \"Holds k m \\<equiv> csdf_in k m\"\n",
			ValueTypeEnd: `| ValMap "(val \<times> val) list"`,
			In:           "definition csdf_in ::",
			Index:        "definition csdf_index ::",
		},
		"lean": {
			Target:       target.NameLean,
			Prelude:      "def Holds (k m : Val) : Prop := csdf_in k m\n",
			ValueTypeEnd: "| ValMap (kvs : List (Val × Val))",
			In:           "def csdf_in ",
			Index:        "def csdf_index ",
		},
	}
	compilers := map[string]func(w *strings.Builder, n target.Name, define target.Definer) error{
		"livelock freedom": func(w *strings.Builder, n target.Name, define target.Definer) error {
			return target.CompileDiagram(w, step2test.MustRead(t, defineSrc), n, define)
		},
		"refinement": func(w *strings.Builder, n target.Name, define target.Definer) error {
			return target.CompileDiagrams(w, obligationir.IRRefinementModeTrace, step2test.MustRead(t, defineSrc), step2test.MustRead(t, defineSrc), n, define)
		},
	}
	for name, tc := range testCases {
		for obligation, compile := range compilers {
			t.Run(name+" "+obligation, func(t *testing.T) {
				// Setup
				var s spy
				var sb strings.Builder
				ask := target.Ask{Define: s.define, AskPrelude: func() (string, error) { return tc.Prelude, nil }}

				// Execute
				err := compile(&sb, tc.Target, ask)

				// Assert
				if err != nil {
					t.Fatal(err)
				}
				out := sb.String()
				first := -1
				if loc := firstDeclaration.FindStringIndex(out); loc != nil {
					first = loc[0]
				}
				order := []int{strings.Index(out, tc.ValueTypeEnd), strings.Index(out, tc.In), strings.Index(out, tc.Index), strings.Index(out, tc.Prelude), first}
				if !inOrder(order) {
					t.Errorf("want the value type, csdf_in, csdf_index, the prelude and the first declaration of the skeleton in this order, got them at %v in\n%s", order, out)
				}
			})
		}
	}
}

// firstDeclaration finds the first declaration of a skeleton that is no
// builtin: of its states or of its alphabet.
var firstDeclaration = regexp.MustCompile(`(?m)^(datatype|inductive) (st|St|alphabet)\b`)

// inOrder is whether every index is found and each is after the one before.
func inOrder(indexes []int) bool {
	for i, at := range indexes {
		if at < 0 || (i > 0 && at <= indexes[i-1]) {
			return false
		}
	}
	return true
}

func TestCompileFailsWhenThePreludeFails(t *testing.T) {
	// Setup
	var s spy
	var sb strings.Builder
	ask := target.Ask{Define: s.define, AskPrelude: func() (string, error) { return "", errFailed }}

	// Execute
	err := target.CompileDiagram(&sb, step2test.MustRead(t, defineSrc), target.NameIsabelle, ask)

	// Assert
	if err == nil || !strings.Contains(err.Error(), errFailed.Error()) {
		t.Errorf("want the prelude's error, got %v", err)
	}
	if sb.Len() != 0 {
		t.Errorf("want nothing written, got %q", sb.String())
	}
}

func TestCompileRefusesAnAskWithNoPrelude(t *testing.T) {
	// Setup
	var s spy
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, step2test.MustRead(t, defineSrc), target.NameIsabelle, target.Ask{Define: s.define})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "prelude") {
		t.Errorf("want the missing prelude refused, got %v", err)
	}
	if sb.Len() != 0 {
		t.Errorf("want nothing written, got %q", sb.String())
	}
}
