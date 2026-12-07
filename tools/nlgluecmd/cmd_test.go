package nlgluecmd_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/nlgluecmd"
)

func run(language, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = map[string]string{}
	status := tools.NewCommandFunc(nlgluecmd.NewParseOptionsFunc(language), nlgluecmd.NewMainFunc(language))(args, spy.New())
	return status, spy
}

func TestTheGlueRendersAConstructInItsLanguage(t *testing.T) {
	tests := map[string]struct{ language, want string }{
		"ja": {"ja", `{"atom": {"text": ["{|", " は空である|}"], "holes": [0], "primed": [false]}}`},
		"en": {"en", `{"atom": {"text": ["{|", " is empty|}"], "holes": [0], "primed": [false]}}`},
	}
	render := `{"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": [false]}` + "\n"
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := run(tt.language, gluetest.Hello+render)

			// Assert
			lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
			if status != 0 || len(lines) != 2 || !strings.Contains(lines[0], `"language": "`+tt.language+`"`) || lines[1] != tt.want {
				t.Errorf("status = %d, stdout %q, stderr %q; want %s", status, spy.Stdout.String(), spy.Stderr.String(), tt.want)
			}
		})
	}
}

func TestAnyDEFSIsRefusedWithExit2BeforeHello(t *testing.T) {
	// Execute
	status, spy := run("ja", gluetest.Hello, "defs.txt")

	// Assert
	want := "csdfglue-ja: takes no DEFS, as it provides rendering only, which reads none; given defs.txt"
	if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("status = %d, stdout %q, stderr %q; want 2 and %q", status, spy.Stdout.String(), spy.Stderr.String(), want)
	}
}

func TestHelpSaysTheGlueTakesNoDEFS(t *testing.T) {
	// Execute
	status, spy := run("en", "", "-h")

	// Assert
	if status != 0 || !strings.Contains(spy.Stderr.String(), "Usage: csdfglue-en") || !strings.Contains(spy.Stderr.String(), "any DEFS is refused") {
		t.Errorf("status = %d, stderr %q", status, spy.Stderr.String())
	}
}

func TestEveryLanguageOfAGlueHasASummary(t *testing.T) {
	for _, language := range nlglue.Languages() {
		// Execute: Summary panics of a language of no name.
		if nlgluecmd.Summary(language) == "" {
			t.Errorf("no summary of %s", language)
		}
	}
}
