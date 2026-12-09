package target_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// TestARefinementMeansWhatCSPSays holds the Isabelle encoding to the CSP each
// construct means, written by hand rather than read off the generator.
func TestARefinementMeansWhatCSPSays(t *testing.T) {
	testCases := map[string]struct {
		Impl string
		Want string
	}{
		"a state with no edge is STOP": {
			Impl: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : go\n' CSDF-POST-MODE predicate\n@enduml\n",
			Want: "\"procfun (I_b) =\n     STOP\"",
		},
		"an edge no value enables offers the events of an empty set": {
			Impl: "@startuml\nstate \"a\" as a\na : n ; n\n[*] --> a : @eq(n', n')\na --> a : go ; @ne(n, n) ; @eq(n', n)\n' CSDF-POST-MODE predicate\n@enduml\n",
			Want: `(? ev:{ev. ev = Alphabet Ev_go \<and> (\<exists>(csdf_v_n_u27u::val). csdf_type_n csdf_v_n_u27u \<and> csdf_wf csdf_v_n_u27u \<and> ((\<not> (csdf_v_n = csdf_v_n)) \<and> csdf_v_n_u27u = csdf_v_n))} -> `,
		},
		"an end edge is SKIP": {
			Impl: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : go\nb --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n",
			Want: "\"procfun (I_b) =\n     SKIP\"",
		},
	}
	spec := "@startuml\nstate \"s\" as s\n[*] --> s\ns --> s : go\n' CSDF-POST-MODE predicate\n@enduml\n"

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var sb strings.Builder

			// Execute
			err := target.CompileDiagrams(to(&sb), obligationir.IRRefinementModeStableFailure, step2test.MustRead(t, "test.puml", strings.NewReader(spec)), step2test.MustRead(t, "test.puml", strings.NewReader(tc.Impl)), target.NameIsabelle, target.NoDefinitions)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(sb.String(), tc.Want) {
				t.Errorf("no %q in\n%s", tc.Want, sb.String())
			}
		})
	}
}

func TestARefinementRefusesAChannelOfTwoArities(t *testing.T) {
	// Setup: go carries one field in the spec and none in the impl.
	spec := "@startuml\nstate \"s\" as s\n[*] --> s\ns --> s : go?k\nnote as channels\n  channel go : k\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"
	impl := "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : go\n' CSDF-POST-MODE predicate\n@enduml\n"

	// Execute
	_, err := obligationir.BuildRefinement(obligationir.IRRefinementModeTrace, step2test.MustRead(t, "test.puml", strings.NewReader(spec)), step2test.MustRead(t, "test.puml", strings.NewReader(impl)))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the channel go has") {
		t.Errorf("err = %v, want the channel refused", err)
	}
}

func TestARefinementProvesALemmaBothSidesNeedOnce(t *testing.T) {
	// Setup: both sides start from an empty map.
	src := "@startuml\nstate \"a\" as a\na : m ; m\n[*] --> a : @empty(m')\n' CSDF-POST-MODE predicate\n@enduml\n"
	var sb strings.Builder

	// Execute
	err := target.CompileDiagrams(to(&sb), obligationir.IRRefinementModeTrace, step2test.MustRead(t, "test.puml", strings.NewReader(src)), step2test.MustRead(t, "test.puml", strings.NewReader(src)), target.NameIsabelle, target.NoDefinitions)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(sb.String(), "lemma csdf_lemma_"); n != 1 {
		t.Errorf("%d lemmas, want the one of @empty once\n%s", n, sb.String())
	}
}
