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

var update = flag.Bool("update", false, "write testdata/lint/*.answers and testdata/lift/lexer.answers from the Lean glue (csdfglue-lean-noprover writes testdata/conformance/lean.answers and testdata/lift/lift.answers, csdf/bmc/proverglue)")

const (
	conformance = "testdata/conformance"
	liftData    = "testdata/lift"
	lintData    = "testdata/lint"
)

// withLint is the answers of the reference glue, csdfglue-lean-noprover, as the
// Lean glue gives them: the one difference, the only line not byte for byte
// the same, is gluetest.Hello, whose supports lists lint and lint_function
// too, which only the Lean glue answers.
func withLint(answers []byte) []byte {
	return bytes.ReplaceAll(answers, []byte(`"reads": ["1", "2"], "supports": ["lift"]}`), []byte(`"reads": ["1", "2"], "supports": ["lift", "lint", "lint_function"]}`))
}

func leanAnswers(t *testing.T) []byte {
	t.Helper()
	return glueconformance.Answers(t, exec.Command(leangluetest.Glue(t), filepath.Join(conformance, "CsdfDefs.lean")), filepath.Join(conformance, "lean.jsonl"))
}

func TestTheLeanGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// The answers are the reference glue's, csdfglue-lean-noprover's
	// (csdf/bmc/proverglue, which writes them with -update), which the Lean
	// glue is held to byte for byte but for its hello (withLint).

	// Execute
	got := leanAnswers(t)

	// Assert
	glueconformance.AssertSameLines(t, filepath.Join(conformance, "lean.jsonl"), got, withLint(glueconformance.Read(t, filepath.Join(conformance, "lean.answers"))))
}

func TestTheLeanGlueLiftsEveryAtomAsTheLiftAnswersSay(t *testing.T) {
	// The answers are the reference glue's, csdfglue-lean-noprover's
	// (csdf/bmc/proverglue, which writes them with -update), which the Lean
	// glue is held to but for its hello (withLint) and the words of an
	// error: it reads an atom by Lean's lexer, and only has to refuse alike.
	requests := filepath.Join(liftData, "lift.jsonl")

	// Execute
	got := glueconformance.Answers(t, exec.Command(leangluetest.Glue(t)), requests)

	// Assert
	glueconformance.AssertSameLines(t, requests, glueconformance.ErrorsOnly(got), glueconformance.ErrorsOnly(withLint(glueconformance.Read(t, filepath.Join(liftData, "lift.answers")))))
}

func TestTheLeanGlueLiftsAnAtomAsLeansLexerReadsItWhateverDEFSHolds(t *testing.T) {
	// The spellings Lean reads otherwise than csdfglue-lean-noprover: its
	// own answers, written with -update. lift cuts an atom in Init alone,
	// so a DEFS that does not parse changes none of them.
	glue := leangluetest.Glue(t)
	requests := filepath.Join(liftData, "lexer.jsonl")
	tests := map[string][]string{
		"no DEFS":                    nil,
		"a DEFS that does not parse": {filepath.Join(lintData, "broken.lean")},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := glueconformance.Answers(t, exec.Command(glue, args...), requests)

			// Assert
			glueconformance.AssertSameLines(t, requests, got, glueconformance.Golden(t, filepath.Join(liftData, "lexer.answers"), *update, got))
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
