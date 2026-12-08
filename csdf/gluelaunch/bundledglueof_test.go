package gluelaunch_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

func TestBundledGlueOfNamesTheGlueThatReadsALanguage(t *testing.T) {
	tests := map[string]struct {
		language core.Language
		want     gluelaunch.GlueCommand
	}{
		"python, the Python glue":              {language: core.Language{Name: "python", Version: "2"}, want: gluelaunch.GlueCommand{EvaluatorModule: "csdfbmc.python_glue"}},
		"ja, the glue of the natural language": {language: core.Language{Name: "ja", Version: "2"}, want: gluelaunch.GlueCommand{EvaluatorModule: "csdfbmc.nl_glue ja"}},
		"en, the glue of the natural language": {language: core.Language{Name: "en", Version: "1"}, want: gluelaunch.GlueCommand{EvaluatorModule: "csdfbmc.nl_glue en"}},
		"a natural language of no version":     {language: core.Language{Name: "en", Version: "9"}, want: gluelaunch.GlueCommand{}},
		"a language no bundled glue reads":     {language: core.Language{Name: "isabelle", Version: "2"}, want: gluelaunch.GlueCommand{}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := gluelaunch.BundledGlueOf(&tt.language)

			// Assert
			if got != tt.want {
				t.Errorf("BundledGlueOf(%v) = %+v, want %+v", tt.language, got, tt.want)
			}
		})
	}
}
