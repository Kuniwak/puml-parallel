package proverglue_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/proverglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

var update = flag.Bool("update", false, "write the conformance answers of the Isabelle and the Lean glue (csdf/bmc/isabelleglue, csdf/bmc/leanglue, testdata) from this glue")

// answers is what the glue of prover, started with the DEFS defs (none
// when empty), answers the requests of the file at requests.
func answers(t *testing.T, prover target.Name, defs, requests string) []byte {
	t.Helper()
	files := map[string]string{}
	if defs != "" {
		var err error
		if files, err = proverglue.Files(prover, defs); err != nil {
			t.Fatal(err)
		}
	}
	g, err := proverglue.New(prover, files)
	if err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(requests)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	var out bytes.Buffer
	if err := g.Serve(in, &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The glue is the reference of the Isabelle and the Lean glue: with
// -update it writes the answers they are held to, byte for byte but as
// their tests say.
func TestTheGlueAnswersEveryRequestAsTheConformanceAnswersSayByteForByte(t *testing.T) {
	isabelle := filepath.Join("..", "isabelleglue", "testdata")
	lean := filepath.Join("..", "leanglue", "testdata", "conformance")
	tests := []struct {
		name                    string
		prover                  target.Name
		defs, requests, answers string
	}{
		{"isabelle handshake", "isabelle", filepath.Join(isabelle, "handshake", "CsdfDefs.thy"), filepath.Join(isabelle, "handshake", "handshake.jsonl"), filepath.Join(isabelle, "handshake", "handshake.answers")},
		{"isabelle render", "isabelle", "", filepath.Join(isabelle, "render", "render.jsonl"), filepath.Join(isabelle, "render", "render.answers")},
		{"isabelle lift", "isabelle", "", filepath.Join(isabelle, "lift", "lift.jsonl"), filepath.Join(isabelle, "lift", "lift.answers")},
		{"lean", "lean", filepath.Join(lean, "CsdfDefs.lean"), filepath.Join(lean, "lean.jsonl"), filepath.Join(lean, "lean.answers")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got := answers(t, tt.prover, tt.defs, tt.requests)

			// Assert
			glueconformance.AssertSameLines(t, tt.requests, got, glueconformance.Golden(t, tt.answers, *update, got))
		})
	}
}
