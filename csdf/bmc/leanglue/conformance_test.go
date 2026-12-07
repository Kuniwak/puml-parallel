package leanglue_test

import (
	"bytes"
	"flag"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
)

var update = flag.Bool("update", false, "write testdata/conformance/lean.answers from csdfbmc.prover_glue lean, and testdata/lint/*.answers from the Lean glue")

const (
	conformance = "testdata/conformance"
	lintData    = "testdata/lint"
)

func pythonAnswers(t *testing.T) []byte {
	t.Helper()
	defs, err := filepath.Abs(filepath.Join(conformance, "CsdfDefs.lean"))
	if err != nil {
		t.Fatal(err)
	}
	return glueconformance.Answers(t, gluetest.Python(t, "csdfbmc.prover_glue", "lean", defs), filepath.Join(conformance, "lean.jsonl"))
}

// withLint is the answers of the Python glue as the Lean glue gives them:
// the one difference, the only line not byte for byte the same, is gluetest.Hello,
// whose supports lists lint and lint_function too, which only the Lean glue answers.
func withLint(answers []byte) []byte {
	return bytes.ReplaceAll(answers, []byte(`"reads": ["1", "2"], "supports": ["lift"]}`), []byte(`"reads": ["1", "2"], "supports": ["lift", "lint", "lint_function"]}`))
}

func leanAnswers(t *testing.T) []byte {
	t.Helper()
	return glueconformance.Answers(t, exec.Command(leangluetest.Glue(t), filepath.Join(conformance, "CsdfDefs.lean")), filepath.Join(conformance, "lean.jsonl"))
}

func TestTheGluesAnswerEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// In order: with -update the Python glue writes lean.answers, which the
	// Lean glue, tested after, is held to.
	tests := []struct {
		name    string
		answers func(t *testing.T) []byte
		want    func(t *testing.T, path string, got []byte) []byte
		as      func(answers []byte) []byte
	}{
		{name: "python", answers: pythonAnswers, want: func(t *testing.T, path string, got []byte) []byte {
			return glueconformance.Golden(t, path, *update, got)
		}, as: func(answers []byte) []byte { return answers }},
		{name: "lean", answers: leanAnswers, want: func(t *testing.T, path string, _ []byte) []byte { return glueconformance.Read(t, path) }, as: withLint},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got := tt.answers(t)

			// Assert
			glueconformance.AssertSameLines(t, filepath.Join(conformance, "lean.jsonl"), got, tt.as(tt.want(t, filepath.Join(conformance, "lean.answers"), got)))
		})
	}
}

func TestTheLeanGlueLintsAnAtomByItsSyntaxUnderTheNotationOfItsDEFS(t *testing.T) {
	glue := leangluetest.Glue(t)
	tests := map[string][]string{
		"defs.answers":   {filepath.Join(lintData, "CsdfDefs.lean")},
		"nodefs.answers": nil,
		"broken.answers": {filepath.Join(lintData, "broken.lean")},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := glueconformance.Answers(t, exec.Command(glue, args...), filepath.Join(lintData, "lint.jsonl"))

			// Assert
			glueconformance.AssertSameLines(t, filepath.Join(lintData, "lint.jsonl"), got, glueconformance.Golden(t, filepath.Join(lintData, name), *update, got))
		})
	}
}

func TestTheLeanGlueRefusesDEFSItCannotReadWithExit2BeforeHello(t *testing.T) {
	// Setup
	cmd := exec.Command(leangluetest.Glue(t), "/no/such/defs.lean")
	cmd.Stdin = strings.NewReader(gluetest.Hello)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	out, err := cmd.Output()

	// Assert
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 2 || len(out) != 0 || !strings.Contains(stderr.String(), "/no/such/defs.lean") {
		t.Errorf("got %v, stdout %q, stderr %q; want exit 2, nothing answered, and the DEFS named", err, out, stderr.String())
	}
}
