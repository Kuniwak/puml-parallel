package leanglue_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
)

var update = flag.Bool("update", false, "write testdata/conformance/lean.answers from csdfbmc.prover_glue lean, and testdata/lint/*.answers from the Lean glue")

const (
	conformance = "testdata/conformance"
	lintData    = "testdata/lint"
)

// answers is what cmd answers the requests of the file at path.
func answers(t *testing.T, cmd *exec.Cmd, path string) []byte {
	t.Helper()
	requests, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin = bytes.NewReader(requests)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v\n%s", cmd, err, stderr.String())
	}
	return out
}

func pythonAnswers(t *testing.T) []byte {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	defs, err := filepath.Abs(filepath.Join(conformance, "defs.lean"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, "-E", "-s", "-B", "-m", "csdfbmc.prover_glue", "lean", defs)
	cmd.Dir = "../../.."
	return answers(t, cmd, filepath.Join(conformance, "lean.jsonl"))
}

// want is the answers of the file at path, written by write first with
// -update.
func want(t *testing.T, path string, write func() []byte) []byte {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, write(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

// withLint is the answers of the Python glue as the Lean glue gives them:
// the one difference, the only line not byte for byte the same, is hello,
// whose supports lists lint and lint_function too, which only the Lean glue answers.
func withLint(answers []byte) []byte {
	return bytes.ReplaceAll(answers, []byte(`"reads": ["1", "2"], "supports": ["lift"]}`), []byte(`"reads": ["1", "2"], "supports": ["lift", "lint", "lint_function"]}`))
}

// assertSameLines fails t on each line got answers otherwise than want.
func assertSameLines(t *testing.T, requestsPath string, got, want []byte) {
	t.Helper()
	requests, err := os.ReadFile(requestsPath)
	if err != nil {
		t.Fatal(err)
	}
	asked := strings.Split(string(requests), "\n")
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	if len(g) != len(w) {
		t.Errorf("%d answers; want %d", len(g)-1, len(w)-1)
	}
	for k := 0; k < len(g) && k < len(w); k++ {
		if g[k] != w[k] {
			t.Errorf("request %d %s\n got  %s\n want %s", k+1, asked[k], g[k], w[k])
		}
	}
}

func TestTheLeanGlueAnswersEveryRequestAsThePythonGlueDoes(t *testing.T) {
	// Setup
	glue := leangluetest.Glue(t)
	wanted := want(t, filepath.Join(conformance, "lean.answers"), func() []byte { return pythonAnswers(t) })

	// Execute
	got := answers(t, exec.Command(glue, filepath.Join(conformance, "defs.lean")), filepath.Join(conformance, "lean.jsonl"))

	// Assert
	assertSameLines(t, filepath.Join(conformance, "lean.jsonl"), got, withLint(wanted))
}

func TestThePythonGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// Execute
	got := pythonAnswers(t)

	// Assert
	assertSameLines(t, filepath.Join(conformance, "lean.jsonl"), got, want(t, filepath.Join(conformance, "lean.answers"), func() []byte { return got }))
}

func TestTheLeanGlueLintsAnAtomByItsSyntaxUnderTheNotationOfItsDEFS(t *testing.T) {
	glue := leangluetest.Glue(t)
	tests := map[string][]string{
		"defs.answers":   {filepath.Join(lintData, "defs.lean")},
		"nodefs.answers": nil,
		"broken.answers": {filepath.Join(lintData, "broken.lean")},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := answers(t, exec.Command(glue, args...), filepath.Join(lintData, "lint.jsonl"))

			// Assert
			assertSameLines(t, filepath.Join(lintData, "lint.jsonl"), got, want(t, filepath.Join(lintData, name), func() []byte { return got }))
		})
	}
}

func TestTheLeanGlueRefusesDEFSItCannotReadWithExit2BeforeHello(t *testing.T) {
	// Setup
	cmd := exec.Command(leangluetest.Glue(t), "/no/such/defs.lean")
	cmd.Stdin = strings.NewReader(`{"op": "hello", "protocol": 3}` + "\n")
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
