package pageprose_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
	"github.com/Kuniwak/puml-parallel/v14/tools/pageprose"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
)

// A prose version written in a natural-language glue's phrases is lifted
// through the glue named for its language, so its ∃ is spelled as one.
func TestOfLiftsAProseVersionThroughItsNaturalLanguageGlue(t *testing.T) {
	// Setup
	pythontest.Require(t)
	_, _, d, err := web.ReadDiagram("../../csdf/animation/web/testdata/exists.puml")
	if err != nil {
		t.Fatal(err)
	}
	prose := lifttest.Written(t, `@startuml
' CSDF-LANGUAGE en 2
state "Idle" as idle
state "Done" as done
[*] --> idle
idle --> done : pick ; {|there is ?x of type <|Item|> such that (|[|x is on the shelf|] and [|x is not taken|]|)|} ;
' CSDF-POST-MODE predicate
@enduml
`)

	// Execute
	got, err := pageprose.Of(map[string]string{"en": prose}, toolglue.ProseGlues{"en": {EvaluatorModule: "csdfbmc.nl_glue en"}}, d, cli.SpyProcInout().New(t.Context()))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	guard := got["en"].Edges["idle"][0].Guard.Text
	if strings.Contains(guard, "{|") || !strings.Contains(guard, "x is on the shelf") {
		t.Errorf("want the ∃ spelled, got %q", guard)
	}
}

// A prose version recording a language no glue is named for is refused,
// naming the language.
func TestOfRefusesAProseVersionOfALanguageNoGlueIsNamedFor(t *testing.T) {
	// Setup
	_, _, d, err := web.ReadDiagram("../../csdf/animation/web/testdata/exists.puml")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = pageprose.Of(map[string]string{"en": "../../csdf/animation/web/testdata/exists_prose.puml"}, toolglue.ProseGlues{}, d, cli.SpyProcInout().New(t.Context()))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "en 2") {
		t.Errorf("want the language en 2 named, got %v", err)
	}
}
