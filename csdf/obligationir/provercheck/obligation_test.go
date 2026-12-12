package provercheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// gluesAnswers are the answers of the session at path of the conformance
// cases of a proof glue, after hello's.
func gluesAnswers(t *testing.T, path string) []map[string]string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]string
	for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n")[1:] {
		var a struct{ Files map[string]string }
		if err := json.Unmarshal([]byte(line), &a); err != nil {
			t.Fatalf("an answer of %s: %v", path, err)
		}
		out = append(out, a.Files)
	}
	return out
}

// counterObligations are the obligations of the counter the reference
// glue answers (testdata/obligation of the glue of dir), by kind, each
// with the counter's model, the base library and DEFS, and the theorem
// file, of the extension ext.
func counterObligations(t *testing.T, dir, ext string) map[string]obligationFiles {
	t.Helper()
	glue := filepath.Join("..", "..", "glue", dir, "testdata")
	model := emitted(t, dir, "CsdfDefs"+ext)
	defs, err := os.ReadFile(filepath.Join(glue, "obligation", "CsdfDefs"+ext))
	if err != nil {
		t.Fatal(err)
	}
	model["CsdfDefs"+ext] = string(defs)
	answers := gluesAnswers(t, filepath.Join(glue, "obligation", "obligation.answers"))
	out := map[string]obligationFiles{}
	for i, kind := range []string{"invariant", "deadlock_free", "livelock_free"} {
		out[kind] = obligationFiles{imports: model, theorem: answers[i]["Csdf_Obligation"+ext]}
	}
	return out
}

// obligationFiles is the text of an obligation's theorem file and the
// files it imports by name.
type obligationFiles struct {
	imports map[string]string
	theorem string
}

// unproved matches a theorem an obligation leaves unproved.
var unproved = regexp.MustCompile(`theorem .*\n  (oops|sorry)`)

// counterProof is the obligation of kind of the counter in p with the
// shipped proof (testdata/obligation/KIND.thy, .lean), held to be the
// glue's theorem file with the theorem proved and no proof left open.
func counterProof(t *testing.T, p prover, kind string) (obligation, string) {
	t.Helper()
	dir, ext, open := "isabelle", ".thy", []string{"oops", "sorry"}
	if p.name == "lean" {
		dir, ext, open = "lean", ".lean", []string{"sorry", "admit"}
	}
	o := counterObligations(t, dir, ext)[kind]
	stated := unproved.FindString(o.theorem)
	theorem := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(stated, "\n  oops"), "\n  sorry"), " := by")
	src := shippedProof(t, filepath.Join("testdata", "obligation", kind+ext), o.theorem, stated, []string{theorem}, open)
	if p.name == "lean" {
		src += "\n#print axioms Csdf_Obligation." + strings.Fields(theorem)[1] + "\n"
	}
	ob := obligation{name: "counter_" + kind, theory: "Csdf_Obligation", parent: "HOL", isaFiles: o.imports, leanFiles: o.imports}
	return ob, src
}

// TestTheProversProveTheObligationsOfTheCounter holds the obligations the
// proof glues answer of the counter, its invariant, deadlock freedom and
// livelock freedom, to proofs the provers check, resting on no sorry.
func TestTheProversProveTheObligationsOfTheCounter(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		for _, kind := range []string{"invariant", "deadlock_free", "livelock_free"} {
			t.Run(p.name+" "+kind, func(t *testing.T) {
				// Setup
				o, src := counterProof(t, p, kind)

				// Execute
				out, err := p.run(t, o, src)

				// Assert
				if err != nil {
					t.Fatalf("%s rejected the proof of %s: %v\n%s", p.name, kind, err, out)
				}
			})
		}
	}
}

// TestTheProversRefuseAFalseObligationOfTheCounter is the negative control
// of TestTheProversProveTheObligationsOfTheCounter: the counter is not
// livelock free once its tau counts up, Dec read the other way round.
func TestTheProversRefuseAFalseObligationOfTheCounter(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o, src := counterProof(t, p, "livelock_free")
			defs := map[string]string{}
			for name, text := range o.isaFiles {
				defs[name] = text
				if strings.HasPrefix(name, "CsdfDefs") {
					defs[name] = falsified(t, text, decForward[p.name], decBackward[p.name])
				}
			}
			o.isaFiles, o.leanFiles = defs, defs

			// Execute
			out, err := p.run(t, o, src)

			// Assert
			if err == nil {
				t.Errorf("%s proved a counter counting up livelock free\n%s", p.name, out)
			}
		})
	}
}

// decForward is Dec of the DEFS of the obligation cases in each prover, and
// decBackward it counting up.
var (
	decForward  = map[string]string{"isabelle": "n' = ValInt (i - 1)", "lean": "n' = .ValInt (i - 1)"}
	decBackward = map[string]string{"isabelle": "n' = ValInt (i + 1)", "lean": "n' = .ValInt (i + 1)"}
)
