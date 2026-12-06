package target_test

import (
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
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
			return target.CompileDiagram(to(w), read(t, defineSrc), n, define)
		},
		"refinement": func(w *strings.Builder, n target.Name, define target.Definer) error {
			return target.CompileDiagrams(to(w), obligationir.IRRefinementModeTrace, read(t, defineSrc), read(t, defineSrc), n, define)
		},
	}
	for name, tc := range testCases {
		for obligation, compile := range compilers {
			t.Run(name+" "+obligation, func(t *testing.T) {
				// Setup
				var s spy
				var sb strings.Builder

				// Execute
				err := compile(&sb, tc.Target, target.Ask{Define: s.define, AskDefs: target.NoDefs})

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
	err := target.CompileDiagram(to(&sb), read(t, defineSrc), target.NameLean, target.Ask{Define: failing, AskDefs: target.NoDefs})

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
	err := target.CompileDiagram(to(&sb), read(t, src), target.NameIsabelle, target.Ask{Define: s.define, AskDefs: target.NoDefs})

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
	err := target.CompileDiagram(to(&sb), read(t, src), target.NameIsabelle, target.NoDefinitions)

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
	err := target.CompileDiagram(to(&sb), read(t, defineSrc), target.NameIRJSON, target.Ask{Define: s.define, AskDefs: target.NoDefs})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(s.requests) != 0 {
		t.Errorf("want no request, got %v", s.requests)
	}
}

var errFailed = errors.New("the definer failed")

// TestCompileWritesTheBaseTheoryDEFSAndTheObligationImportingThem holds a
// prover's skeleton to its three theories, or modules, and the file
// building them (docs/GLUE_COMMANDS.md, Proof definitions): the base
// theory holds the value type and the builtins of maps, the same for
// every diagram; DEFS is written verbatim; the obligation imports both and
// declares neither the value type nor the builtins of maps.
func TestCompileWritesTheBaseTheoryDEFSAndTheObligationImportingThem(t *testing.T) {
	type testCase struct {
		Target     target.Name
		Defs       map[string]string
		Obligation string
		Imports    string
		Build      string
		BuildHas   []string
		ValueType  string
	}
	isabelleDefs := map[string]string{"Defs.thy": "theory Defs imports Csdf_Value \"HOL-Library.FSet\" begin\nend\n"}
	leanDefs := map[string]string{"Defs.lean": "import CsdfValue\nimport Mathlib.Data.Finset.Basic\n"}
	testCases := map[string]struct {
		testCase
		compile func(o target.Out, n target.Name, define target.Definer) error
	}{
		"isabelle livelock freedom": {testCase{Target: target.NameIsabelle, Defs: isabelleDefs, Obligation: "Livelock_Obligation.thy",
			Imports: "theory Livelock_Obligation\n  imports Csdf_Value Defs\nbegin\n", Build: "ROOT",
			BuildHas: []string{"session Csdf_Obligation = HOL +", "Livelock_Obligation"}, ValueType: "datatype val ="}, livelockOf(t)},
		"isabelle refinement": {testCase{Target: target.NameIsabelle, Defs: isabelleDefs, Obligation: "Refinement_Obligation.thy",
			Imports: "theory Refinement_Obligation\n  imports CSP_T.CSP_T Csdf_Value Defs\nbegin\n", Build: "ROOT",
			BuildHas: []string{"session Csdf_Obligation = CSP_T +", "Refinement_Obligation"}, ValueType: "datatype val ="}, refinementOf(t)},
		"lean livelock freedom": {testCase{Target: target.NameLean, Defs: leanDefs, Obligation: "Livelock_Obligation.lean",
			Imports: "import CsdfValue\nimport Defs\n", Build: "lakefile.toml",
			BuildHas: []string{`name = "mathlib"`, `roots = ["CsdfValue", "Defs", "Livelock_Obligation"]`}, ValueType: "inductive Val where"}, livelockOf(t)},
		"lean refinement": {testCase{Target: target.NameLean, Defs: leanDefs, Obligation: "Refinement_Obligation.lean",
			Imports: "import LeanCspProver.CSP_T.CSP_T_Main\nimport CsdfValue\nimport Defs\n", Build: "lakefile.toml",
			BuildHas: []string{`name = "mathlib"`, `name = "lean-csp-prover"`, `roots = ["CsdfValue", "Defs", "Refinement_Obligation"]`}, ValueType: "inductive Val where"}, refinementOf(t)},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var s spy
			var files target.Files
			ask := target.Ask{Define: s.define, AskDefs: func() (map[string]string, error) { return tc.Defs, nil }}

			// Execute
			err := tc.compile(into(&files), tc.Target, ask)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			base := map[target.Name]string{target.NameIsabelle: "Csdf_Value.thy", target.NameLean: "CsdfValue.lean"}[tc.Target]
			var paths []string
			for p := range files {
				paths = append(paths, p)
			}
			sort.Strings(paths)
			want := []string{base, tc.Build, tc.Obligation}
			for p := range tc.Defs {
				want = append(want, p)
			}
			sort.Strings(want)
			if diff := cmp.Diff(want, paths); diff != "" {
				t.Fatalf("files (-want +got):\n%s", diff)
			}
			for p, text := range tc.Defs {
				if string(files[p]) != text {
					t.Errorf("want the DEFS %s verbatim, got %q", p, files[p])
				}
			}
			obligation := string(files[tc.Obligation])
			if !strings.HasPrefix(obligation, tc.Imports) {
				t.Errorf("want the obligation to begin %q, got\n%s", tc.Imports, obligation)
			}
			for _, def := range []string{tc.ValueType, "csdf_map_ext", "csdf_index ::", "def csdf_index"} {
				if strings.Contains(obligation, def) {
					t.Errorf("want %q in the base theory alone, found it in the obligation\n%s", def, obligation)
				}
			}
			for _, def := range []string{tc.ValueType, "csdf_map_ext", "csdf_in"} {
				if !strings.Contains(string(files[base]), def) {
					t.Errorf("want %q in the base theory, got\n%s", def, files[base])
				}
			}
			for _, has := range tc.BuildHas {
				if !strings.Contains(string(files[tc.Build]), has) {
					t.Errorf("want %q in %s, got\n%s", has, tc.Build, files[tc.Build])
				}
			}
		})
	}
}

func livelockOf(t *testing.T) func(o target.Out, n target.Name, define target.Definer) error {
	return func(o target.Out, n target.Name, define target.Definer) error {
		return target.CompileDiagram(o, read(t, defineSrc), n, define)
	}
}

func refinementOf(t *testing.T) func(o target.Out, n target.Name, define target.Definer) error {
	return func(o target.Out, n target.Name, define target.Definer) error {
		return target.CompileDiagrams(o, obligationir.IRRefinementModeTrace, read(t, defineSrc), read(t, defineSrc), n, define)
	}
}

// TestCompileWritesTheSameBaseTheoryForEveryDiagram holds the base theory
// to text depending on the target alone.
func TestCompileWritesTheSameBaseTheoryForEveryDiagram(t *testing.T) {
	for _, tc := range []struct {
		Target target.Name
		Base   string
	}{{target.NameIsabelle, "Csdf_Value.thy"}, {target.NameLean, "CsdfValue.lean"}} {
		t.Run(string(tc.Target), func(t *testing.T) {
			// Setup
			var a, b target.Files

			// Execute
			errA := target.CompileDiagram(into(&a), read(t, defineSrc), tc.Target, target.NoDefinitions)
			errB := target.CompileDiagrams(into(&b), obligationir.IRRefinementModeFailuresDivergence, read(t, defineSrc), read(t, "@startuml\nstate \"t\" as t\n[*] --> t\nt --> t : go\n@enduml\n"), tc.Target, target.NoDefinitions)

			// Assert
			if errA != nil || errB != nil {
				t.Fatal(errA, errB)
			}
			if diff := cmp.Diff(string(a[tc.Base]), string(b[tc.Base])); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestCompileRefusesADEFSNamedAfterNoTheoryOfItsOwn(t *testing.T) {
	testCases := map[string]struct {
		Target target.Name
		File   string
	}{
		"the base theory":     {target.NameIsabelle, "Csdf_Value.thy"},
		"the base module":     {target.NameLean, "CsdfValue.lean"},
		"the obligation":      {target.NameIsabelle, "Livelock_Obligation.thy"},
		"another extension":   {target.NameLean, "Defs.thy"},
		"a path":              {target.NameIsabelle, "sub/Defs.thy"},
		"no name but the ext": {target.NameLean, ".lean"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var s spy
			var files target.Files
			ask := target.Ask{Define: s.define, AskDefs: func() (map[string]string, error) { return map[string]string{tc.File: ""}, nil }}

			// Execute
			err := target.CompileDiagram(into(&files), read(t, defineSrc), tc.Target, ask)

			// Assert
			if err == nil {
				t.Errorf("want the DEFS %s refused", tc.File)
			}
			if files != nil {
				t.Errorf("want nothing written, got %v", files)
			}
		})
	}
}

func TestCompileFailsWhenDefsFails(t *testing.T) {
	// Setup
	var s spy
	var files target.Files
	ask := target.Ask{Define: s.define, AskDefs: func() (map[string]string, error) { return nil, errFailed }}

	// Execute
	err := target.CompileDiagram(into(&files), read(t, defineSrc), target.NameIsabelle, ask)

	// Assert
	if err == nil || !strings.Contains(err.Error(), errFailed.Error()) {
		t.Errorf("want the error of defs, got %v", err)
	}
	if files != nil {
		t.Errorf("want nothing written, got %v", files)
	}
}

func TestCompileRefusesAnAskWithNoDefs(t *testing.T) {
	// Setup
	var s spy
	var files target.Files

	// Execute
	err := target.CompileDiagram(into(&files), read(t, defineSrc), target.NameIsabelle, target.Ask{Define: s.define})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "DEFS") {
		t.Errorf("want the missing DEFS refused, got %v", err)
	}
	if files != nil {
		t.Errorf("want nothing written, got %v", files)
	}
}
