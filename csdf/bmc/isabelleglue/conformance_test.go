package isabelleglue_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

var update = flag.Bool("update", false, "write testdata/*/*.answers from csdfbmc.prover_glue isabelle")

func TestMain(m *testing.M) {
	os.Exit(isabellegluetest.Main(m))
}

func TestTheGluesAnswerEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// The Python glue writes the answers with -update and is held to them
	// byte for byte; the Isabelle glue, after it, is held to them as as
	// says: the handshake byte for byte, render and lift but for the words
	// of an error, which it only has to refuse alike.
	tests := []struct {
		name string
		defs []string
		as   func(answers []byte) []byte
	}{
		{name: "handshake", defs: []string{"CsdfDefs.thy"}, as: glueconformance.Verbatim},
		{name: "render", as: glueconformance.ErrorsOnly},
		{name: "lift", as: glueconformance.ErrorsOnly},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			dir := filepath.Join("testdata", tt.name)
			requests := filepath.Join(dir, tt.name+".jsonl")
			answers := filepath.Join(dir, tt.name+".answers")
			var defs []string
			for _, d := range tt.defs {
				// Absolute, for the Python glue runs where csdfbmc is.
				def, err := filepath.Abs(filepath.Join(dir, d))
				if err != nil {
					t.Fatal(err)
				}
				defs = append(defs, def)
			}

			t.Run("python", func(t *testing.T) {
				// Execute
				got := glueconformance.Answers(t, gluetest.Python(t, "csdfbmc.prover_glue", append([]string{"isabelle"}, defs...)...), requests)

				// Assert
				glueconformance.AssertSameLines(t, requests, got, glueconformance.Golden(t, answers, *update, got))

				// Teardown: nothing to undo.
			})
			t.Run("isabelle", func(t *testing.T) {
				// Execute
				got := glueconformance.Answers(t, exec.Command(isabellegluetest.Glue(t), defs...), requests)

				// Assert
				glueconformance.AssertSameLines(t, requests, tt.as(got), tt.as(glueconformance.Read(t, answers)))

				// Teardown: TestMain removes the glue's command.
			})
		})
	}
}

func TestTheIsabelleGlueRefusesDEFSItCannotReadWithExit2BeforeHello(t *testing.T) {
	// Setup
	cmd := exec.Command(isabellegluetest.Glue(t), "/no/such/CsdfDefs.thy")
	cmd.Stdin = strings.NewReader(gluetest.Hello)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	out, err := cmd.Output()

	// Assert
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 2 || len(out) != 0 || !strings.Contains(stderr.String(), "/no/such/CsdfDefs.thy") {
		t.Errorf("got %v, stdout %q, stderr %q; want exit 2, nothing answered, and the DEFS named", err, out, stderr.String())
	}

	// Teardown: TestMain removes the glue's command.
}
