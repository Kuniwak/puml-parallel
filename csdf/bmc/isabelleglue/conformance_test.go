package isabelleglue_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

func TestMain(m *testing.M) {
	os.Exit(isabellegluetest.Main(m))
}

func TestTheIsabelleGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// The answers are the reference glue's, csdfglue-isabelle-noprover's
	// (csdf/bmc/proverglue, which writes them with -update); the Isabelle
	// glue is held to them as as says: the handshake byte for byte, render
	// and lift but for the words of an error, which it only has to refuse
	// alike.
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
			var defs []string
			for _, d := range tt.defs {
				def, err := filepath.Abs(filepath.Join(dir, d))
				if err != nil {
					t.Fatal(err)
				}
				defs = append(defs, def)
			}

			// Execute
			got := glueconformance.Answers(t, exec.Command(isabellegluetest.Glue(t), defs...), requests)

			// Assert
			glueconformance.AssertSameLines(t, requests, tt.as(got), tt.as(glueconformance.Read(t, filepath.Join(dir, tt.name+".answers"))))

			// Teardown: TestMain removes the glue's command.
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
