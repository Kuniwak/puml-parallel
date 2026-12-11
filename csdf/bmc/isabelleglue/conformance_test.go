package isabelleglue_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

func TestMain(m *testing.M) {
	os.Exit(isabellegluetest.Main(m))
}

// offered is the hello of the Isabelle glue: the services it provides and
// the requests it supports.
// provides are the services the glue provides; the emit cases are
// asked of it once emit is among them.
var provides = []string{"proof", "rendering"}

var offered = glueconformance.Offering(provides, []string{"lift"})

func TestTheIsabelleGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	// The answers are the reference glue's, csdfglue-isabelle-noprover's
	// (csdf/bmc/proverglue, which writes them with -update), with the
	// hello of the Isabelle glue (offered); the Isabelle glue is held to
	// them as as says: the handshake byte for byte, render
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
	if slices.Contains(provides, "emit") {
		tests = append(tests, struct {
			name string
			defs []string
			as   func(answers []byte) []byte
		}{name: "emit", defs: []string{"CsdfDefs.thy"}, as: glueconformance.Verbatim})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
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
			glueconformance.AssertSameLines(t, requests, tt.as(got), tt.as(offered(glueconformance.Read(t, filepath.Join(dir, tt.name+".answers")))))

			// Teardown: TestMain removes the glue's command.
		})
	}
}
