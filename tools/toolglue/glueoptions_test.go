package toolglue

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// ValidateGlueOptions refuses -evaluator-go beside another glue, and an interpreter
// without a module, saying so, for every composing tool declaring the glue
// options.
func TestValidateGlueOptionsRefusesWhatItCannotName(t *testing.T) {
	const twoGlues = "give -evaluator-go, or -evaluator and -evaluator-module, not both"
	tests := map[string]struct {
		raw  GlueRawOptions
		said string
	}{
		"-evaluator-go and -evaluator (representative value)": {
			raw:  GlueRawOptions{Go: true, Glues: gluelaunch.GivenGlues{Evaluators: map[string]string{"python": "glue"}}},
			said: twoGlues,
		},
		"-evaluator-go and -evaluator-module (representative value)": {
			raw:  GlueRawOptions{Go: true, Glues: gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.python_glue"}},
			said: twoGlues,
		},
		"-python without -evaluator-module (representative value)": {
			raw:  GlueRawOptions{Glues: gluelaunch.GivenGlues{Evaluators: map[string]string{"python": "glue"}, Python: "python3"}},
			said: "-python names the interpreter of -evaluator-module, which is not given",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			g, err := ValidateGlueOptions(&tt.raw)

			// Assert
			if err == nil {
				t.Fatalf("want an error, got %#v", g)
			}
			if !strings.Contains(err.Error(), tt.said) {
				t.Errorf("want %q said, got %q", tt.said, err.Error())
			}
		})
	}
}
