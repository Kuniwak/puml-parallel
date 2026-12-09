package nlgluecmd_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/nlgluecmd"
)

func TestTheGlueRendersAConstructInItsLanguage(t *testing.T) {
	tests := map[string]struct{ language, want string }{
		"ja": {"ja", `{"atom": {"text": ["{|", " は空である|}"], "holes": [0], "primed": [false]}}`},
		"en": {"en", `{"atom": {"text": ["{|", " is empty|}"], "holes": [0], "primed": [false]}}`},
	}
	render := `{"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": [false]}` + "\n"
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := cli.RunSpied(t.Context(), nlgluecmd.NewCommandFunc(tt.language), map[string]string{}, gluetest.Hello+render)

			// Assert
			lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
			if status != 0 || len(lines) != 2 || !strings.Contains(lines[0], `"language": "`+tt.language+`"`) || lines[1] != tt.want {
				t.Errorf("status = %d, stdout %q, stderr %q; want %s", status, spy.Stdout.String(), spy.Stderr.String(), tt.want)
			}
		})
	}
}

// What the glue says on standard error before gluetest.Hello, answering nothing.
func TestTheGlueSaysBeforeHello(t *testing.T) {
	tests := map[string]struct {
		language, stdin string
		args            []string
		wantStatus      int
		said            []string
	}{
		"any DEFS, refused": {
			language: "ja", stdin: gluetest.Hello, args: []string{"defs.txt"}, wantStatus: 2,
			said: []string{"csdfglue-ja: takes no DEFS, as it provides rendering only, which reads none; given defs.txt"},
		},
		"-h, saying the glue takes no DEFS": {
			language: "en", args: []string{"-h"},
			said: []string{"Usage: csdfglue-en", "any DEFS is refused"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := cli.RunSpied(t.Context(), nlgluecmd.NewCommandFunc(tt.language), map[string]string{}, tt.stdin, tt.args...)

			// Assert
			if status != tt.wantStatus || spy.Stdout.String() != "" {
				t.Errorf("status = %d, stdout %q; want %d and nothing answered", status, spy.Stdout.String(), tt.wantStatus)
			}
			for _, word := range tt.said {
				if !strings.Contains(spy.Stderr.String(), word) {
					t.Errorf("stderr %q; want %q said", spy.Stderr.String(), word)
				}
			}
		})
	}
}

func TestEveryLanguageOfAGlueHasASummary(t *testing.T) {
	// Setup
	languages := nlglue.Languages()

	// Execute: Summary panics of a language of no name.
	summaries := map[string]string{}
	for _, language := range languages {
		summaries[language] = nlgluecmd.Summary(language)
	}

	// Assert
	for language, summary := range summaries {
		if summary == "" {
			t.Errorf("no summary of %s", language)
		}
	}
}

func TestTheGlueNamesNoConvention(t *testing.T) {
	// Execute
	status, spy := cli.RunSpied(t.Context(), nlgluecmd.NewCommandFunc("ja"), map[string]string{}, "", "--convention")

	// Assert
	if status != 0 || spy.Stdout.String() != "" {
		t.Errorf("status = %d, stdout %q; want nothing printed", status, spy.Stdout.String())
	}

	// Teardown: nothing to undo.
}
