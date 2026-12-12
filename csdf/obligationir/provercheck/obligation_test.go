package provercheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflivelockfree/csdflivelockfreecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrefinement/csdfrefinementcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/obligationtest"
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

// countdown is what csdflivelockfree writes, given the reference proof
// glue of p, of the countdown of testdata/livelock.puml written in p's
// language (testdata/livelock), with dec the text of its Dec in DEFS: the
// obligation, and the text of its theorem with the shipped proof.
func countdown(t *testing.T, p prover, dec string) (obligation, string) {
	t.Helper()
	ext, open := ".thy", []string{"oops", "sorry"}
	if p.name == "lean" {
		ext, open = ".lean", []string{"sorry", "admit"}
	}
	dir := filepath.Join("testdata", "livelock")
	defs, err := os.ReadFile(filepath.Join(dir, "CsdfDefs"+ext))
	if err != nil {
		t.Fatal(err)
	}
	defsPath := filepath.Join(t.TempDir(), "CsdfDefs"+ext)
	if err := os.WriteFile(defsPath, []byte(falsified(t, string(defs), decForward[p.name], dec)), 0o644); err != nil {
		t.Fatal(err)
	}
	files, theorem := written(t, ext, tools.NewCommandFunc(csdflivelockfreecmd.NewParseOptionsFunc(), csdflivelockfreecmd.NewMainFunc()),
		slices.Concat(obligationtest.ProverGlue(t, p.name, defsPath), []string{"-checks", filepath.Join(dir, "checks.json"), filepath.Join(dir, "countdown_"+p.name+".puml")}))
	stated := unproved.FindString(theorem)
	head := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(stated, "\n  oops"), "\n  sorry"), " := by")
	src := shippedProof(t, filepath.Join(dir, "livelock_free"+ext), theorem, stated, []string{head}, open)
	if p.name == "lean" {
		src += "\n#print axioms Csdf_Obligation.livelock_free\n"
	}
	return obligation{name: "countdown_livelock_free", theory: "Csdf_Obligation", parent: "HOL", isaFiles: files, leanFiles: files}, src
}

// TestTheProversProveTheCountdownLivelockFreeAsCsdflivelockfreeWritesIt
// ports the proof of testdata/Livelock_Obligation onto the proof model:
// the countdown csdflivelockfree writes the obligation of through the
// proof glue is livelock free, proved by each prover.
func TestTheProversProveTheCountdownLivelockFreeAsCsdflivelockfreeWritesIt(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o, src := countdown(t, p, decForward[p.name])

			// Execute
			out, err := p.run(t, o, src)

			// Assert
			if err != nil {
				t.Fatalf("%s rejected the proof: %v\n%s", p.name, err, out)
			}
		})
	}
}

// TestTheProversRefuseTheCountdownCountingUpLivelockFree is the negative
// control of TestTheProversProveTheCountdownLivelockFreeAsCsdflivelockfreeWritesIt.
func TestTheProversRefuseTheCountdownCountingUpLivelockFree(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o, src := countdown(t, p, decBackward[p.name])

			// Execute
			out, err := p.run(t, o, src)

			// Assert
			if err == nil {
				t.Errorf("%s proved the countdown counting up livelock free\n%s", p.name, out)
			}
		})
	}
}

// written runs cmd, a tool of an obligation over the proof model, on args
// with -o of a new directory, and gives what it writes there but the
// theorems and the build file, and the text of the theorems, of the
// extension ext.
func written(t *testing.T, ext string, cmd func([]string, *cli.ProcInout) int, args []string) (map[string]string, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "obligation")
	spy := cli.SpyProcInout()
	if status := cmd(append([]string{"-o", out}, args...), spy.New(t.Context())); status != 0 {
		t.Fatalf("the tool exited %d: %s", status, spy.Stderr.String())
	}
	files := readDir(t, out)
	theorem := files["Csdf_Obligation"+ext]
	delete(files, "Csdf_Obligation"+ext)
	delete(files, "ROOT")
	delete(files, "lakefile.toml")
	return files, theorem
}

// choice is what csdfrefinement -m f writes, given the reference proof
// glue of p, of the refinement of the Spec spec by the Impl impl, each a
// side of the choice of testdata/choice_spec.puml and choice_impl.puml
// written in p's language (testdata/choice), and the text of its theorem
// with the shipped proof of refines_f and of the reverse proved false.
func choice(t *testing.T, p prover, spec, impl string) (obligation, string) {
	t.Helper()
	ext, open := ".thy", []string{"oops", "sorry"}
	if p.name == "lean" {
		ext, open = ".lean", []string{"sorry", "admit"}
	}
	dir := filepath.Join("testdata", "choice")
	files, theorem := written(t, ext, tools.NewCommandFunc(csdfrefinementcmd.NewParseOptionsFunc(), csdfrefinementcmd.NewMainFunc()),
		slices.Concat([]string{"-m", "f"}, obligationtest.ProverGlue(t, p.name, filepath.Join(dir, "CsdfDefs"+ext)),
			[]string{"-checks", filepath.Join(dir, "checks.json"), filepath.Join(dir, spec+"_"+p.name+".puml"), filepath.Join(dir, impl+"_"+p.name+".puml")}))
	stated := unproved.FindString(theorem)
	head := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(stated, "\n  oops"), "\n  sorry"), " := by")
	src := shippedProof(t, filepath.Join(dir, "refines_f"+ext), theorem, stated, []string{head, "theorem not_refines_f_reverse"}, open)
	if p.name == "lean" {
		src += "\n#print axioms Csdf_Obligation.refines_f\n#print axioms Csdf_Obligation.not_refines_f_reverse\n"
	}
	return obligation{name: "choice_refines_f", theory: "Csdf_Obligation", parent: "HOL", isaFiles: files, leanFiles: files}, src
}

// TestTheProversProveTheChoiceRefinementAsCsdfrefinementWritesIt ports
// testdata/Choice_Refinement_Proved onto the proof model: the external
// choice refines the internal one in stable failures, and not the reverse,
// proved by each prover over the models csdfrefinement writes through the
// proof glue.
func TestTheProversProveTheChoiceRefinementAsCsdfrefinementWritesIt(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o, src := choice(t, p, "spec", "impl")

			// Execute
			out, err := p.run(t, o, src)

			// Assert
			if err != nil {
				t.Fatalf("%s rejected the proof: %v\n%s", p.name, err, out)
			}
		})
	}
}

// TestTheProversRefuseTheChoiceRefinementTheOtherWayRound is the negative
// control of TestTheProversProveTheChoiceRefinementAsCsdfrefinementWritesIt:
// the same proof over the sides swapped.
func TestTheProversRefuseTheChoiceRefinementTheOtherWayRound(t *testing.T) {
	for _, p := range []prover{isabelleProver, leanProver} {
		t.Run(p.name, func(t *testing.T) {
			// Setup
			o, src := choice(t, p, "impl", "spec")

			// Execute
			out, err := p.run(t, o, src)

			// Assert
			if err == nil {
				t.Errorf("%s proved the internal choice refines the external one\n%s", p.name, out)
			}
		})
	}
}
