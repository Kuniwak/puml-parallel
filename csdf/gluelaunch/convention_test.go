package gluelaunch_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

var goLanguage = &core.Language{Name: "go"}

func TestLanguageOf(t *testing.T) {
	tests := map[string]struct {
		given    gluelaunch.GivenGlues
		recorded *core.Language
		want     string
		wantErr  bool
	}{
		"the language recorded":             {given: gluelaunch.GivenGlues{Evaluators: glue.Lines{"python": "p"}}, recorded: goLanguage, want: "go"},
		"none recorded, one glue given":     {given: gluelaunch.GivenGlues{Evaluators: glue.Lines{"python": "p"}}, want: "python"},
		"none recorded, -evaluator-module":  {given: gluelaunch.GivenGlues{EvaluatorModule: "m"}},
		"none recorded, no glue given":      {wantErr: true},
		"none recorded, more than one glue": {given: gluelaunch.GivenGlues{Evaluators: glue.Lines{"python": "p", "go": "g"}}, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tc.given.LanguageOf(tc.recorded)

			// Assert
			if got != tc.want || (err != nil) != tc.wantErr {
				t.Errorf("got %q, %v; want %q, an error %v", got, err, tc.want, tc.wantErr)
			}

			// Teardown: nothing to undo.
		})
	}
}
