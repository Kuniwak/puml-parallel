package csdfbmc_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

func TestEachBundledGlueAnswersHelloWithItsLanguage(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	for _, g := range []csdfbmc.BundledGlue{csdfbmc.GluePython, csdfbmc.GlueJa, csdfbmc.GlueEn, csdfbmc.GlueIsabelle, csdfbmc.GlueLean} {
		t.Run(g.Name, func(t *testing.T) {
			// Setup
			cmd, err := g.Command(python, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			cmd.Stdin = strings.NewReader(`{"op": "hello", "protocol": 3}` + "\n")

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
