package isabelleglue_test

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

// asErrors is answers with every error's message dropped: render is held
// to the Python glue's text byte for byte, an error only to being one.
func asErrors(answers []byte) []byte {
	lines := bytes.SplitAfter(answers, []byte("\n"))
	for i, l := range lines {
		if bytes.HasPrefix(l, []byte(`{"error": `)) {
			lines[i] = []byte("{\"error\": ...}\n")
		}
	}
	return bytes.Join(lines, nil)
}

func TestTheIsabelleGlueRendersAFormAsThePythonGlueDoes(t *testing.T) {
	dir := "testdata/render"
	requests := filepath.Join(dir, "render.jsonl")
	answers := filepath.Join(dir, "render.answers")
	t.Run("python", func(t *testing.T) {
		got := gluetest.Answers(t, gluetest.Python(t, "csdfbmc.prover_glue", "isabelle"), requests)
		gluetest.AssertSameLines(t, requests, got, gluetest.Golden(t, answers, *update, got))
	})
	t.Run("isabelle", func(t *testing.T) {
		got := gluetest.Answers(t, exec.Command(isabellegluetest.Glue(t)), requests)
		gluetest.AssertSameLines(t, requests, asErrors(got), asErrors(gluetest.Read(t, answers)))
	})
}

func TestTheIsabelleGlueLiftsAnAtomAsThePythonGlueDoes(t *testing.T) {
	dir := "testdata/lift"
	requests := filepath.Join(dir, "lift.jsonl")
	answers := filepath.Join(dir, "lift.answers")
	t.Run("python", func(t *testing.T) {
		got := gluetest.Answers(t, gluetest.Python(t, "csdfbmc.prover_glue", "isabelle"), requests)
		gluetest.AssertSameLines(t, requests, got, gluetest.Golden(t, answers, *update, got))
	})
	t.Run("isabelle", func(t *testing.T) {
		got := gluetest.Answers(t, exec.Command(isabellegluetest.Glue(t)), requests)
		gluetest.AssertSameLines(t, requests, asErrors(got), asErrors(gluetest.Read(t, answers)))
	})
}
