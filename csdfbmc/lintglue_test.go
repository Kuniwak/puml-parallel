package csdfbmc_test

import (
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// The Go glue's table answers no lint, and its language is go.
func TestLintGlueOfTheGoGlueAnswersNoLint(t *testing.T) {
	// Execute
	g, closeGlue, err := csdfbmc.LintGlue(csdfbmc.RenderingGlue{Go: true}, "go", func(string) string { return "" }, io.Discard)
	if err != nil {
		t.Fatalf("want nil, got %v", err)
	}
	defer closeGlue()

	// Assert
	if g.Supports("lint") || g.Language() != "go" {
		t.Errorf("want go answering no lint, got %q answering lint %v", g.Language(), g.Supports("lint"))
	}
}
