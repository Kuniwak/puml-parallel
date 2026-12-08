package gluelaunch_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// -rewrite with no glue names every option that gives one.
func TestRewriteOfADiagramRecordingNoLanguageWithNoGlueAsksForOne(t *testing.T) {
	// Execute
	_, err := gluelaunch.Rewrite(gluelaunch.RenderingGlue{}, func(string) string { return "" }, io.Discard, "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n", core.PostModePredicate)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "records no language, and not one glue is given") {
		t.Errorf("want one glue asked for, got %v", err)
	}
}
