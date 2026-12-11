package provercheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// emitCheck is the theory, and module, of the checks of the counter's
// emitted model.
const emitCheck = "Csdf_Diagram_Check"

// emitAnswer is the line of the answers of emit.jsonl answering the
// counter's emit, after hello's.
const emitAnswer = 1

// emitted is the counter's model as the reference glue answers emit of
// it (the conformance answers of the glue under testdata/emit of dir),
// with the DEFS it was emitted with, defs, by file name.
func emitted(t *testing.T, dir, defs string) map[string]string {
	t.Helper()
	emit := filepath.Join("..", "..", "bmc", dir, "testdata", "emit")
	answers, err := os.ReadFile(filepath.Join(emit, "emit.answers"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(answers), "\n")
	if len(lines) <= emitAnswer {
		t.Fatalf("%s holds %d answers, no emit's", emit, len(lines))
	}
	var a struct{ Files map[string]string }
	if err := json.Unmarshal([]byte(lines[emitAnswer]), &a); err != nil {
		t.Fatalf("the emit answer of %s: %v", emit, err)
	}
	if a.Files == nil {
		t.Fatalf("the emit answer of %s holds no files: %s", emit, lines[emitAnswer])
	}
	text, err := os.ReadFile(filepath.Join(emit, defs))
	if err != nil {
		t.Fatal(err)
	}
	a.Files[defs] = string(text)
	return a.Files
}

// emittedCheck is the obligation of the checks of the counter's emitted
// model, and their text in each prover.
func emittedCheck(t *testing.T) obligation {
	t.Helper()
	o := obligation{name: "emit_counter", theory: emitCheck, parent: "HOL",
		isaFiles: emitted(t, "isabelleglue", "CsdfDefs.thy"), leanFiles: emitted(t, "leanglue", "CsdfDefs.lean")}
	isa, err := os.ReadFile(filepath.Join("testdata", emitCheck+".thy"))
	if err != nil {
		t.Fatal(err)
	}
	lean, err := os.ReadFile(filepath.Join("testdata", emitCheck+".lean"))
	if err != nil {
		t.Fatal(err)
	}
	o.isaSrc, o.leanSrc = string(isa), string(lean)
	return o
}

// falsified is src with the claim of old turned to new, failing t when src
// does not hold old once.
func falsified(t *testing.T, src, old, new string) string {
	t.Helper()
	if strings.Count(src, old) != 1 {
		t.Fatalf("the checks no longer hold %q once", old)
	}
	return strings.Replace(src, old, new, 1)
}

func TestTheProversProveTheEmittedModelIsTheCounter(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o := emittedCheck(t)

			// Execute
			out, err := p.run(t, o, p.src(o))

			// Assert
			if err != nil {
				t.Fatalf("%s rejected the checks of the emitted model: %v\n%s", p.name, err, out)
			}
		})
	}
}

// TestTheProversRefuseAStopOfTheEmittedCounterAwayFromZero is the negative
// control of TestTheProversProveTheEmittedModelIsTheCounter: the stop at 3
// the checks prove false, claimed true.
func TestTheProversRefuseAStopOfTheEmittedCounterAwayFromZero(t *testing.T) {
	tests := []struct {
		prover   prover
		old, new string
	}{
		{isabelleProver, "\\<notin> csdf_trans", "\\<in> csdf_trans"},
		{leanProver, "∉ csdf_trans", "∈ csdf_trans"},
	}
	for _, tt := range tests {
		t.Run(tt.prover.name, func(t *testing.T) {
			// Setup
			o := emittedCheck(t)
			src := falsified(t, tt.prover.src(o), tt.old, tt.new)

			// Execute
			out, err := tt.prover.run(t, o, src)

			// Assert
			if err == nil {
				t.Errorf("%s proved the counter stops at 3\n%s", tt.prover.name, out)
			}
		})
	}
}
