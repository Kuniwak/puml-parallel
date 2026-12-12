package noprover_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/noprover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

var update = flag.Bool("update", false, "write the conformance answers of the Isabelle and the Lean glue (csdf/glue/isabelle, csdf/glue/lean, testdata) from this glue")

// answers is what the glue of prover, started with the DEFS defs (none
// when empty), answers the requests of the file at requests.
func answers(t *testing.T, prover target.Name, defs, requests string) []byte {
	t.Helper()
	var defsArgs []string
	if defs != "" {
		defsArgs = []string{defs}
	}
	g, err := noprover.Open(prover, defsArgs...)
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
	isabelle := filepath.Join("..", "isabelle", "testdata")
	lean := filepath.Join("..", "lean", "testdata")
	tests := []struct {
		name                    string
		prover                  target.Name
		defs, requests, answers string
	}{
		{"isabelle handshake", "isabelle", filepath.Join(isabelle, "handshake", "CsdfDefs.thy"), filepath.Join(isabelle, "handshake", "handshake.jsonl"), filepath.Join(isabelle, "handshake", "handshake.answers")},
		{"isabelle render", "isabelle", "", filepath.Join(isabelle, "render", "render.jsonl"), filepath.Join(isabelle, "render", "render.answers")},
		{"isabelle lift", "isabelle", "", filepath.Join(isabelle, "lift", "lift.jsonl"), filepath.Join(isabelle, "lift", "lift.answers")},
		{"lean", "lean", filepath.Join(lean, "conformance", "CsdfDefs.lean"), filepath.Join(lean, "conformance", "lean.jsonl"), filepath.Join(lean, "conformance", "lean.answers")},
		{"lean lift", "lean", "", filepath.Join(lean, "lift", "lift.jsonl"), filepath.Join(lean, "lift", "lift.answers")},
		{"isabelle emit", "isabelle", filepath.Join(isabelle, "emit", "CsdfDefs.thy"), filepath.Join(isabelle, "emit", "emit.jsonl"), filepath.Join(isabelle, "emit", "emit.answers")},
		{"lean emit", "lean", filepath.Join(lean, "emit", "CsdfDefs.lean"), filepath.Join(lean, "emit", "emit.jsonl"), filepath.Join(lean, "emit", "emit.answers")},
		{"isabelle obligation", "isabelle", filepath.Join(isabelle, "obligation", "CsdfDefs.thy"), filepath.Join(isabelle, "obligation", "obligation.jsonl"), filepath.Join(isabelle, "obligation", "obligation.answers")},
		{"lean obligation", "lean", filepath.Join(lean, "obligation", "CsdfDefs.lean"), filepath.Join(lean, "obligation", "obligation.jsonl"), filepath.Join(lean, "obligation", "obligation.answers")},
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
