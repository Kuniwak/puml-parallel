package toolglue

import (
	"flag"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// ValidateGlueOptions refuses an interpreter without a module, saying so, for every composing tool declaring the glue
// options.
func TestValidateGlueOptionsRefusesWhatItCannotName(t *testing.T) {
	tests := map[string]struct {
		raw  GlueRawOptions
		said string
	}{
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

// DeclareGlueOptions declares no -evaluator-go: the Go glue is the command
// csdfglue-go, named as every glue is (docs/GLUE_COMMANDS.md, step 9).
func TestDeclareGlueOptionsDeclaresNoEvaluatorGo(t *testing.T) {
	// Setup
	flags := flag.NewFlagSet("tool", flag.ContinueOnError)

	// Execute
	DeclareGlueOptions(flags, &GlueRawOptions{})

	// Assert
	if f := flags.Lookup("evaluator-go"); f != nil {
		t.Errorf("want no -evaluator-go, got %q", f.Usage)
	}
}
