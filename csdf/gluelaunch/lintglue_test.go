package gluelaunch_test

import (
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/google/go-cmp/cmp"
)

// With no glue found, the rules of a language recorded say its atoms are
// not checked, and a file recording no language has none.
func TestLintRulesOfALanguageWhoseGlueIsNotFound(t *testing.T) {
	tests := map[string]struct {
		recorded *core.Language
		want     []lint.Rule
	}{
		"a language recorded": {recorded: &core.Language{Name: "go", Version: "2"}, want: lint.NoGlueRules("go", "no glue given reports the language go, and csdfglue-go is not on the PATH")},
		"no language":         {recorded: nil, want: nil},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			rules := gluelaunch.NewLintRules(gluelaunch.RenderingGlue{}, func(string) string { return "" }, io.Discard, func(error) {})

			// Execute
			got, err := rules.Of(tc.recorded)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
			if err := rules.Close(); err != nil {
				t.Errorf("Close() = %v", err)
			}
		})
	}
}
