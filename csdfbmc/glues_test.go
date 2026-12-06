package csdfbmc_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// -rewrite with no glue names every option that gives one.
func TestRewriteWithNoGlueNamesEveryGlueOption(t *testing.T) {
	// Execute
	_, err := csdfbmc.Rewrite(csdfbmc.RenderingGlue{}, func(string) string { return "" }, io.Discard, "@startuml\n@enduml\n")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "give -evaluator-go, -evaluator or -evaluator-module") {
		t.Errorf("want every glue option named, got %v", err)
	}
}
