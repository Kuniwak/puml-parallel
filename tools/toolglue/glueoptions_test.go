package toolglue

import (
	"flag"
	"testing"
)

// DeclareGlueOptions declares none of the special cases of a glue: the
// Go glue is the command csdfglue-go and the Python glue csdfglue-python,
// each named by -evaluator as every glue is (docs/GLUE_PROTOCOL.md, Naming a glue).
func TestDeclareGlueOptionsDeclaresNoSpecialCase(t *testing.T) {
	for _, name := range []string{"evaluator-go", "evaluator-module", "python"} {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("tool", flag.ContinueOnError)

			// Execute
			DeclareGlueOptions(flags, &GlueRawOptions{})

			// Assert
			if f := flags.Lookup(name); f != nil {
				t.Errorf("want no -%s, got %q", name, f.Usage)
			}
		})
	}
}
