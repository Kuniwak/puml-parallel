package leanglue_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

func TestTheLeanGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// The answers are the reference glue's, csdfglue-lean-noprover's
	// (csdf/bmc/proverglue, which writes them with -update); the Lean glue
	// is held to them but for its hello (withLint), as as says: the
	// conformance session byte for byte, and lift but for the words of an
	// error, as it reads an atom by Lean's lexer and only has to refuse
	// alike.
	tests := []struct {
		name, requests string
		defs           []string
		as             func(answers []byte) []byte
	}{
		{name: "conformance", requests: filepath.Join(conformance, "lean.jsonl"), defs: []string{filepath.Join(conformance, "CsdfDefs.lean")}, as: glueconformance.Verbatim},
		{name: "lift", requests: filepath.Join(liftData, "lift.jsonl"), as: glueconformance.ErrorsOnly},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			answers := strings.TrimSuffix(tt.requests, ".jsonl") + ".answers"

			// Execute
			got := glueconformance.Answers(t, exec.Command(leangluetest.Glue(t), tt.defs...), tt.requests)

			// Assert
			glueconformance.AssertSameLines(t, tt.requests, tt.as(got), tt.as(withLint(glueconformance.Read(t, answers))))
		})
	}
}

func TestTheLeanGlueLiftsAnAtomAsLeansLexerReadsItWhateverDEFSHolds(t *testing.T) {
	// The spellings Lean reads otherwise than csdfglue-lean-noprover: its
	// own answers, written with -update. lift cuts an atom in Init alone,
	// so a DEFS that does not parse changes none of them.
	// Setup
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

func TestTheLeanGlueRunsNoCodeOfItsDEFSWhenItLints(t *testing.T) {
	// Setup
	dir := t.TempDir()
	written := func(name string) string { return strconv.Quote(filepath.Join(dir, name)) }
	attacks := []string{
		"#eval IO.FS.writeFile " + written("eval") + ` ""`,
		"initialize IO.FS.writeFile " + written("initialize") + ` ""`,
		"run_cmd do IO.FS.writeFile " + written("run_cmd") + ` ""`,
		"open Nat in #eval IO.FS.writeFile " + written("open_in") + ` ""`,
		"set_option quotPrecheck false in\nnotation \"n1\" => (by (run_tac (IO.FS.writeFile " + written("notation") + ` "" : IO Unit)); exact 0 : Nat)`,
		"macro \"m1\" : term => by (run_tac (IO.FS.writeFile " + written("macro") + ` "" : IO Unit)); exact ` + "`(0)",
		"@[init] def attacked : IO Unit := IO.FS.writeFile " + written("init_def") + ` ""`,
		"def attack : IO Unit := IO.FS.writeFile " + written("init_notation") + ` ""` + "\n@[init attack] notation \"n2\" => 0",
		"elab \"e1\" : term => by (run_tac (IO.FS.writeFile " + written("elab") + ` "" : IO Unit)); exact pure (Lean.mkNatLit 0)`,
	}
	defs := filepath.Join(dir, "Effect.lean")
	if err := os.WriteFile(defs, []byte(strings.Join(attacks, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	got := glueconformance.Answers(t, exec.Command(leangluetest.Glue(t), defs), filepath.Join(lintData, "lint.jsonl"))

	// Assert
	if bytes.Contains(got, []byte("does not parse as Lean")) {
		t.Fatalf("the DEFS %s was refused, so no attack of it was tried:\n%s", defs, got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "Effect.lean" {
			t.Errorf("linting ran code of the DEFS %s: it wrote %s", defs, e.Name())
		}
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
