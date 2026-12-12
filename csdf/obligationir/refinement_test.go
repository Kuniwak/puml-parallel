package obligationir_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irname"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func mustRefinement(t *testing.T) obligationir.Refinement {
	t.Helper()
	spec, err := step2test.Load("testdata/formula/counter.puml", markers.LiftRecorded(coreio.NoLift))
	if err != nil {
		t.Fatal(err)
	}
	impl, err := step2test.Load("testdata/formula/countdown.puml", markers.LiftRecorded(coreio.NoLift))
	if err != nil {
		t.Fatal(err)
	}
	r, err := obligationir.BuildRefinement(obligationir.IRRefinementModeTrace, spec, impl)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRefinementValidateRefusesAnIROfNoPairOfDiagrams(t *testing.T) {
	testCases := map[string]func(r *obligationir.Refinement){
		"another version":                          func(r *obligationir.Refinement) { r.Version = 0 },
		"an unknown model":                         func(r *obligationir.Refinement) { r.Mode = "fdr" },
		"a side Validate refuses":                  func(r *obligationir.Refinement) { r.Impl.Init = "nowhere" },
		"an alphabet missing a channel":            func(r *obligationir.Refinement) { r.Alphabet = r.Alphabet[1:] },
		"an alphabet with a channel's arity wrong": func(r *obligationir.Refinement) { r.Alphabet[0].Arity++ },
	}

	if err := mustRefinement(t).Validate(); err != nil {
		t.Fatalf("the valid IR is refused: %v", err)
	}
	for name, broken := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := mustRefinement(t)
			broken(&r)

			// Execute
			err := r.Validate()

			// Assert
			if err == nil {
				t.Error("err = nil, want the IR refused")
			}
		})
	}
}

func TestBuildRefinementTakesTheChannelsOfBothSides(t *testing.T) {
	// Execute
	r := mustRefinement(t)

	// Assert: the tau of either side is no channel.
	want := []obligationir.Channel{{Name: "inc", Arity: 1}, {Name: "show", Arity: 1}}
	if len(r.Alphabet) != len(want) || r.Alphabet[0] != want[0] || r.Alphabet[1] != want[1] {
		t.Errorf("alphabet = %v, want %v", r.Alphabet, want)
	}
}

func TestRefinementSymbolsAreThoseOfEverythingEitherSideReads(t *testing.T) {
	// Setup: the impl alone reads an atom, in the guard of an edge.
	spec, err := step2test.Read("test.puml", strings.NewReader("@startuml\nstate \"a\" as a\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	impl, err := step2test.Read("test.puml", strings.NewReader("@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : go ; 終わってよい\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := obligationir.BuildRefinement(obligationir.IRRefinementModeTrace, spec, impl)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	syms, err := r.Symbols()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) != 1 || syms[0].Name != irname.AtomName("終わってよい") {
		t.Errorf("symbols = %v, want the atom of the impl's edge", syms)
	}
}

func TestInitSetRefusesAnUnknownStartState(t *testing.T) {
	// Setup
	ir := obligationir.LivelockFree{States: []obligationir.State{{Name: "a"}}, Init: "b", InitPost: logic.Tree{Op: logic.OpTrue}}

	// Execute
	_, _, err := obligationir.InitSet(plain, ir)

	// Assert
	if err == nil {
		t.Error("err = nil, want the unknown start state refused")
	}
}
