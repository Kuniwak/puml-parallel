package gluelaunch_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

func TestEachBundledGlueAnswersHelloWithItsLanguage(t *testing.T) {
	for _, g := range gluelaunch.BundledGlues {
		t.Run(g.Name, func(t *testing.T) {
			// Setup
			python := pythontest.Require(t)
			cmd, err := g.Command(python, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			cmd.Stdin = strings.NewReader(gluetest.Hello)

			// Exercise
			out, err := cmd.Output()

			// Verify
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			var answer struct{ Language string }
			if err := json.Unmarshal(out, &answer); err != nil || answer.Language != g.Language {
				t.Errorf("hello answered %q, want the language %q", out, g.Language)
			}

			// Teardown: t.TempDir removes the unpacked sources.
		})
	}
}
