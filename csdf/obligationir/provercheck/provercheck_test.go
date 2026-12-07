// Package provercheck runs generated proof obligations through the provers
// themselves.
//
// The golden tests in the backend packages compare strings, so they cannot tell
// a well-formed theory from one that does not parse - and they let several
// through: an unparenthesised replicated internal choice, an unparenthesised
// prefix in an IF branch, and encoded names ending in "_", each of which made
// every affected obligation unusable. Completeness starts here: a diagram that
// refines itself must at least yield a theory the prover accepts.
//
// The provers are not vendored, so each check is skipped unless its library is
// pointed at by an environment variable:
//
//	CSDF_LEAN_CSP_PROVER  a built github.com/Kuniwak/lean-csp-prover checkout
//	CSDF_CSP_PROVER       a github.com/Kuniwak/CSP-Prover checkout (Isabelle2025 fork)
//	CSDF_ISABELLE         the isabelle executable (default: "isabelle" on PATH)
//
// CSDF_REQUIRE_PROVERS names the provers whose absence is a failure rather than a
// skip, as a comma-separated list of "lean", "isabelle" and "all". CI sets it to
// whichever prover the job installs, so a job that lost its library fails instead
// of reporting a pass having checked nothing.
package provercheck

import (
	"context"
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irname"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proverenv"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrefinement/csdfrefinementcmd"
)

const (
	envLean     = "CSDF_LEAN_CSP_PROVER"
	envCSP      = "CSDF_CSP_PROVER"
	envIsabelle = "CSDF_ISABELLE"
)

// The provers, named as CSDF_REQUIRE_PROVERS names them. A job that installs one
// prover cannot be asked to have the other, so the requirement is per prover
// rather than one flag for the package.
const (
	proverLean     = "lean"
	proverIsabelle = "isabelle"
)

// proverTimeout bounds one prover invocation. Isabelle takes a few seconds per
// session and Lean a few seconds per file, so this is slack, not a budget.
const proverTimeout = 15 * time.Minute

// obligation is one generated artifact together with what the prover needs to
// know about it: the theory name Isabelle requires the file to be named after,
// the session its ROOT has to extend, and the theories, or modules, it imports
// by their file names: the base theory and DEFS (docs/GLUE_COMMANDS.md, Proof
// definitions).
type obligation struct {
	name      string
	theory    string
	parent    string
	leanSrc   string
	isaSrc    string
	leanFiles map[string]string
	isaFiles  map[string]string
}

// supplied is the DEFS a proof glue gives each prover, by file name.
type supplied struct {
	lean, isabelle map[string]string
}

// defsOnly is a definer of no definitions whose DEFS are the files given,
// so the skeleton is laid out as the obligation tools lay it out.
type defsOnly map[string]string

func (defsOnly) Definitions([]obligationir.Symbol, target.Name) (obligationir.Definitions, error) {
	return obligationir.Definitions{}, nil
}

func (d defsOnly) Defs() (map[string]string, error) { return d, nil }

// split is the text of the obligation named theory of the skeleton files
// and the files it imports, the file building them (ROOT, lakefile.toml)
// left out, as the prover checks run them.
func split(t *testing.T, name target.Name, theory string, files target.Files) (string, map[string]string) {
	t.Helper()
	main, err := target.ObligationFile(name, theory)
	if err != nil {
		t.Fatalf("target.ObligationFile error = %v", err)
	}
	rest := map[string]string{}
	for f, text := range files {
		if f != main && f != "ROOT" && f != "lakefile.toml" {
			rest[f] = string(text)
		}
	}
	return string(files[main]), rest
}

// defsReadingABuiltin is DEFS reading a builtin, csdf_in, that the base
// theory defines (docs/GLUE_COMMANDS.md, Proof definitions).
var defsReadingABuiltin = supplied{
	lean:     map[string]string{"CsdfDefs.lean": "import CsdfValue\n\ndef Holds (k m : Val) : Prop := csdf_in k m\n"},
	isabelle: map[string]string{"CsdfDefs.thy": "theory CsdfDefs\n  imports Csdf_Value\nbegin\n\ndefinition Holds :: \"val \\<Rightarrow> val \\<Rightarrow> bool\" where \"Holds k m \\<equiv> csdf_in k m\"\n\nend\n"},
}

// defsImportingALibrary is DEFS importing a theory of a library beside the
// base theory, which DEFS written after the skeleton's header could not:
// finite sets, of HOL-Library and of Mathlib.
var defsImportingALibrary = supplied{
	lean: map[string]string{"Lib_Defs.lean": "import CsdfValue\nimport Mathlib.Data.Finset.Basic\n\n" +
		"def Held (k m : Val) (s : Finset Val) : Prop := csdf_in k m ∧ k ∈ s\n"},
	isabelle: map[string]string{"Lib_Defs.thy": "theory Lib_Defs\n  imports Csdf_Value \"HOL-Library.FSet\"\nbegin\n\n" +
		"definition Held :: \"val \\<Rightarrow> val \\<Rightarrow> val fset \\<Rightarrow> bool\" where \"Held k m s \\<equiv> csdf_in k m \\<and> k |\\<in>| s\"\n\nend\n"},
}

// livelockObligation builds the livelock-freedom obligation for one diagram,
// with what s gives.
func livelockObligation(t *testing.T, name, path string, s supplied) obligation {
	t.Helper()
	ir, err := obligationir.BuildLivelockFree(load(t, path))
	if err != nil {
		t.Fatalf("BuildLivelockFree(%s) error = %v", name, err)
	}

	leanFiles, err := target.Skeleton(ir, target.NameLean, defsOnly(s.lean))
	if err != nil {
		t.Fatalf("target.Skeleton(%s, lean) error = %v", name, err)
	}
	isaFiles, err := target.Skeleton(ir, target.NameIsabelle, defsOnly(s.isabelle))
	if err != nil {
		t.Fatalf("target.Skeleton(%s, isabelle) error = %v", name, err)
	}
	o := obligation{name: name, theory: isabelle.LivelockTheory, parent: "HOL"}
	o.leanSrc, o.leanFiles = split(t, target.NameLean, lean.LivelockModule, leanFiles)
	o.isaSrc, o.isaFiles = split(t, target.NameIsabelle, isabelle.LivelockTheory, isaFiles)
	return o
}

// refinementObligation builds the refinement obligation for one pair of diagrams
// in one model, with what s gives.
func refinementObligation(t *testing.T, name string, mode obligationir.IRRefinementMode, specPath, implPath string, s supplied) obligation {
	t.Helper()
	ir, err := obligationir.BuildRefinement(mode, load(t, specPath), load(t, implPath))
	if err != nil {
		t.Fatalf("BuildRefinement(%s) error = %v", name, err)
	}

	leanFiles, err := target.RefinementSkeleton(ir, target.NameLean, defsOnly(s.lean))
	if err != nil {
		t.Fatalf("target.RefinementSkeleton(%s, lean) error = %v", name, err)
	}
	isaFiles, err := target.RefinementSkeleton(ir, target.NameIsabelle, defsOnly(s.isabelle))
	if err != nil {
		t.Fatalf("target.RefinementSkeleton(%s, isabelle) error = %v", name, err)
	}

	// The T model lives in its own CSP-Prover session; F backs both f and fd.
	o := obligation{name: name, theory: isabelle.RefinementTheory, parent: isabelle.RefinementSession(mode)}
	o.leanSrc, o.leanFiles = split(t, target.NameLean, lean.Namespace, leanFiles)
	o.isaSrc, o.isaFiles = split(t, target.NameIsabelle, isabelle.RefinementTheory, isaFiles)
	return o
}

func load(t *testing.T, path string) *core.Diagram {
	t.Helper()
	d, err := step2test.Load(path, gomarkers.LiftRecorded(coreio.NoLift))
	if err != nil {
		t.Fatalf("step2test.Load(%q, gomarkers.LiftRecorded(coreio.NoLift)) error = %v", path, err)
	}
	return d
}

// obligations is the corpus both provers are held to. Between them the cases
// cover every construct of the encoding: state variables and the replicated
// internal choice they force, tau and its hiding, an end edge's guarded SKIP, a
// side that is structurally livelock free and one that is not, and names that are
// legal CSDF but not identifiers.
func obligations(t *testing.T) []obligation {
	t.Helper()
	const (
		hostileSpec = "testdata/hostile_spec.puml"
		hostileImpl = "testdata/hostile_impl.puml"
		groundSpec  = "testdata/refinement_spec.puml"
		groundImpl  = "testdata/refinement_impl.puml"
		countdown   = "../testdata/formula/countdown.puml"
		counter     = "../testdata/formula/counter.puml"
		maps        = "../testdata/formula/map.puml"
	)
	return []obligation{
		livelockObligation(t, "livelock_countdown", countdown, supplied{}),
		livelockObligation(t, "livelock_maps_and_lemmas", maps, supplied{}),
		livelockObligation(t, "livelock_every_builtin", "../testdata/formula/builtins.puml", supplied{}),
		livelockObligation(t, "livelock_literals", "../testdata/formula/literals.puml", supplied{}),
		livelockObligation(t, "livelock_nested_maps", "../testdata/formula/nested.puml", supplied{}),
		livelockObligation(t, "livelock_hostile_names", hostileSpec, supplied{}),
		livelockObligation(t, "livelock_defs_reading_a_builtin", countdown, defsReadingABuiltin),
		refinementObligation(t, "refinement_defs_reading_a_builtin_t", obligationir.IRRefinementModeTrace, counter, countdown, defsReadingABuiltin),
		refinementObligation(t, "refinement_defs_reading_a_builtin_f", obligationir.IRRefinementModeStableFailure, counter, counter, defsReadingABuiltin),
		livelockObligation(t, "livelock_defs_importing_a_library", countdown, defsImportingALibrary),
		refinementObligation(t, "refinement_defs_importing_a_library_f", obligationir.IRRefinementModeStableFailure, counter, counter, defsImportingALibrary),
		refinementObligation(t, "refinement_ground_f", obligationir.IRRefinementModeStableFailure, groundSpec, groundImpl, supplied{}),
		refinementObligation(t, "refinement_values_t", obligationir.IRRefinementModeTrace, counter, countdown, supplied{}),
		refinementObligation(t, "refinement_values_f", obligationir.IRRefinementModeStableFailure, counter, counter, supplied{}),
		refinementObligation(t, "refinement_lemmas_fd", obligationir.IRRefinementModeFailuresDivergence, maps, countdown, supplied{}),
		refinementObligation(t, "refinement_hostile_t", obligationir.IRRefinementModeTrace, hostileSpec, hostileImpl, supplied{}),
		refinementObligation(t, "refinement_hostile_f", obligationir.IRRefinementModeStableFailure, hostileSpec, hostileImpl, supplied{}),
		refinementObligation(t, "refinement_hostile_fd", obligationir.IRRefinementModeFailuresDivergence, hostileSpec, hostileImpl, supplied{}),
		// A diagram compared with itself refines itself, so this is the plainest
		// completeness case there is: it must at least be checkable.
		refinementObligation(t, "refinement_reflexive_f", obligationir.IRRefinementModeStableFailure, hostileSpec, hostileSpec, supplied{}),
	}
}

func TestLeanAcceptsTheGeneratedObligations(t *testing.T) {
	leanDir := requireEnv(t, proverLean, envLean)
	for _, o := range obligations(t) {
		t.Run(o.name, func(t *testing.T) {
			src := o.leanSrc + printAxioms(o.leanFiles[lean.BaseModule+".lean"]) + printAxioms(o.leanSrc)
			out, err := runLean(t, leanDir, o.leanFiles, o.theory, src)
			if err != nil {
				t.Fatalf("lean rejected the obligation: %v\n%s\n--- source ---\n%s", err, out, src)
			}
			if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
				t.Errorf("lean reported %v\n--- source ---\n%s", diags, src)
			}
			if bad := foreignAxioms(out); len(bad) > 0 {
				t.Errorf("the model rests on %v\n%s", bad, out)
			}
		})
	}
}

func TestIsabelleAcceptsTheGeneratedObligations(t *testing.T) {
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	for _, o := range obligations(t) {
		t.Run(o.name, func(t *testing.T) {
			t.Parallel()
			out, err := runIsabelle(t, cspDir, o, o.isaSrc)
			if err != nil {
				t.Fatalf("isabelle rejected the obligation: %v\n%s\n--- source ---\n%s", err, out, o.isaSrc)
			}
		})
	}
}

// TestLeanAcceptsTheShippedArtifacts guards the checked-in obligations, whose
// predicate bodies and proofs are filled in by hand and so drift out of step with
// the generator silently.
func TestLeanAcceptsTheShippedArtifacts(t *testing.T) {
	leanDir := requireEnv(t, proverLean, envLean)
	for _, path := range []string{
		"testdata/Livelock_Obligation.lean",
		"testdata/Refinement_Obligation.lean",
	} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", path, err)
			}
			out, err := runLean(t, leanDir, nil, strings.TrimSuffix(filepath.Base(path), ".lean"), string(src))
			if err != nil {
				t.Fatalf("lean rejected %s: %v\n%s", path, err, out)
			}
			if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
				t.Errorf("lean reported %v on %s", diags, path)
			}
		})
	}
}

// TestLeanAcceptsTheDefinitionsOfTheVendingMachine holds the Lean
// representation of examples/csdfswitch/vending_machine.puml and the
// definitions beside it, given to the Lean proof glue as its DEFS, to an
// obligation Lean accepts: the trace refinement of the machine by itself,
// every atom of which is defined by its text over those definitions.
func TestLeanAcceptsTheDefinitionsOfTheVendingMachine(t *testing.T) {
	// Setup: the proof glue runs under python3, which the check, required
	// by its environment, does not skip without.
	leanDir := requireEnv(t, proverLean, envLean)
	pythontest.Must(t)
	dir := filepath.Join("..", "..", "..", "examples", "csdfswitch")
	diagram := filepath.Join(dir, "vending_machine.lean.puml")
	out := filepath.Join(t.TempDir(), "obligation")
	spy := cli.SpyProcInout()

	// Execute
	status := tools.NewCommandFunc(csdfrefinementcmd.NewParseOptionsFunc(), csdfrefinementcmd.NewMainFunc())(
		[]string{"-m", "t", "-target", "lean", "-o", out, "-prover-module", "csdfbmc.prover_glue lean " + filepath.Join(dir, "VendingMachineDefs.lean"), diagram, diagram},
		spy.New())

	// Assert
	if status != 0 {
		t.Fatalf("csdfrefinement exited %d: %s", status, spy.Stderr.String())
	}
	files := readDir(t, out)
	src := files["Refinement_Obligation.lean"]
	if opaquePredicate.MatchString(src) || strings.Contains(src, "opaque csdf_atom_") {
		t.Fatalf("an atom is left undefined:\n%s", src)
	}
	delete(files, "Refinement_Obligation.lean")
	delete(files, "lakefile.toml")
	diags, err := runLean(t, leanDir, files, "Refinement_Obligation", src)
	if err != nil {
		t.Fatalf("lean rejected the obligation: %v\n%s\n--- source ---\n%s", err, diags, src)
	}
	if bad := unexpectedLeanDiagnostics(diags); len(bad) > 0 {
		t.Errorf("lean reported %v\n--- source ---\n%s", bad, src)
	}
}

// readDir are the files of dir by their names.
func readDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(b)
	}
	return files
}

func TestIsabelleAcceptsTheShippedArtifacts(t *testing.T) {
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	for _, tt := range []struct {
		path   string
		theory string
		parent string
	}{
		{path: "testdata/Livelock_Obligation.thy", theory: "Livelock_Obligation", parent: "HOL"},
		{path: "testdata/Refinement_Obligation.thy", theory: "Refinement_Obligation", parent: "CSP_F"},
	} {
		t.Run(filepath.Base(tt.path), func(t *testing.T) {
			src, err := os.ReadFile(tt.path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", tt.path, err)
			}
			o := obligation{name: "shipped_" + tt.theory, theory: tt.theory, parent: tt.parent}
			if out, err := runIsabelle(t, cspDir, o, string(src)); err != nil {
				t.Fatalf("isabelle rejected %s: %v\n%s", tt.path, err, out)
			}
		})
	}
}

// TestIsabelleProvesTheRefinementOfAnInternalChoiceByAnExternalOne holds a
// proof to what csdfrefinement writes: the shipped theory is the generated
// obligation with refines_f proved in place of its oops, and the reverse
// refinement proved false, and Isabelle accepts it. The diagrams are what cspmcsdf writes of
// SPEC = a -> STOP |~| b -> STOP and IMPL = a -> STOP [] b -> STOP, which
// docs/CSPM.md checks by samples.
func TestIsabelleProvesTheRefinementOfAnInternalChoiceByAnExternalOne(t *testing.T) {
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	const (
		proofPath = "testdata/Choice_Refinement_Proved.thy"
		theorem   = "theorem refines_f: \"SpecProc <=F ImplProc\""
	)
	o := refinementObligation(t, "refinement_choice_f", obligationir.IRRefinementModeStableFailure, "testdata/choice_spec.puml", "testdata/choice_impl.puml", supplied{})
	src := shippedProof(t, proofPath, o.isaSrc, theorem+"\n  oops", []string{theorem, "theorem not_refines_f_reverse: \"~ (ImplProc <=F SpecProc)\""}, []string{"oops", "sorry"})
	if out, err := runIsabelle(t, cspDir, o, src); err != nil {
		t.Fatalf("isabelle rejected %s: %v\n%s", proofPath, err, out)
	}
}

// TestLeanProvesTheRefinementOfAnInternalChoiceByAnExternalOne holds the
// Lean proof of the obligation TestIsabelleProvesTheRefinementOfAnInternalChoiceByAnExternalOne
// holds, so that the two libraries agree: refines_f proved, the reverse
// proved false, and neither resting on sorry.
func TestLeanProvesTheRefinementOfAnInternalChoiceByAnExternalOne(t *testing.T) {
	leanDir := requireEnv(t, proverLean, envLean)
	const (
		proofPath = "testdata/Choice_Refinement_Proved.lean"
		theorem   = "theorem refines_f : refFfix SpecProc ImplProc := by"
	)
	o := refinementObligation(t, "refinement_choice_f", obligationir.IRRefinementModeStableFailure, "testdata/choice_spec.puml", "testdata/choice_impl.puml", supplied{})
	src := shippedProof(t, proofPath, o.leanSrc, theorem+"\n  sorry", []string{theorem, "theorem not_refines_f_reverse : ¬ refFfix ImplProc SpecProc := by"}, []string{"sorry", "admit"})
	src += "\n#print axioms Refinement_Obligation.refines_f\n#print axioms Refinement_Obligation.not_refines_f_reverse\n"
	out, err := runLean(t, leanDir, o.leanFiles, strings.TrimSuffix(filepath.Base(proofPath), ".lean"), src)
	if err != nil {
		t.Fatalf("lean rejected %s: %v\n%s", proofPath, err, out)
	}
	if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
		t.Errorf("lean reported %v on %s", diags, proofPath)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "depends on axioms") && strings.Contains(line, "sorryAx") {
			t.Errorf("a proof of %s rests on sorry: %s", proofPath, line)
		}
	}
	if strings.Count(out, "depends on axioms") != 2 {
		t.Errorf("lean printed the axioms of %d theorems, want 2:\n%s", strings.Count(out, "depends on axioms"), out)
	}
}

// shippedProof reads the proof at path and checks that it is the generated
// obligation with stated, the theorem left unproved, replaced by a proof:
// one that states each of theorems and holds none of unproved. refines_f
// alone would hold as well of an encoding that made every pair refine, so
// theorems name the reverse refinement, proved false, too.
func shippedProof(t *testing.T, path, generated, stated string, theorems, unproved []string) string {
	t.Helper()
	shipped, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	before, after, ok := strings.Cut(generated, stated)
	if !ok {
		t.Fatalf("the generated obligation states no %q", stated)
	}
	src := string(shipped)
	if !strings.HasPrefix(src, before) || !strings.HasSuffix(src, after) || len(src) < len(before)+len(after) {
		t.Fatalf("%s is not the generated obligation with refines_f proved: write it again by csdfrefinement -m f and prove refines_f", path)
	}
	proof := src[len(before) : len(src)-len(after)]
	for _, th := range theorems {
		if !strings.Contains(proof, th) {
			t.Fatalf("%s does not state %q:\n%s", path, th, proof)
		}
	}
	for _, u := range unproved {
		if strings.Contains(proof, u) {
			t.Fatalf("%s leaves a proof open by %q:\n%s", path, u, proof)
		}
	}
	return src
}

// TestLeanRejectsABrokenObligation is the negative control for the Lean checks:
// without it a misconfigured runner that never really invokes Lean would report a
// clean pass.
func TestLeanRejectsABrokenObligation(t *testing.T) {
	leanDir := requireEnv(t, proverLean, envLean)
	o := obligations(t)[0]
	broken := strings.Replace(o.leanSrc, "inductive St where", "inductive St where BROKEN(", 1)
	if broken == o.leanSrc {
		t.Fatal("the obligation no longer contains the text this control breaks")
	}
	if out, err := runLean(t, leanDir, o.leanFiles, o.theory, broken); err == nil {
		t.Errorf("lean accepted a deliberately broken obligation\n%s", out)
	}
}

func TestIsabelleRejectsABrokenObligation(t *testing.T) {
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	o := obligations(t)[0]
	broken := strings.Replace(o.isaSrc, "datatype st =", "datatype st = BROKEN(", 1)
	if broken == o.isaSrc {
		t.Fatal("the obligation no longer contains the text this control breaks")
	}
	if out, err := runIsabelle(t, cspDir, o, broken); err == nil {
		t.Errorf("isabelle accepted a deliberately broken obligation\n%s", out)
	}
}

// TestLeanCannotDischargeAnUnformalisedPredicate is the soundness control. The
// Impl's only "a" edge is guarded by a predicate nobody has formalised, so
// nothing about its enabledness may be provable. Defining the predicate as True
// instead - as the generator once did - makes it provable by trivial, which is
// the second half of this test: it shows the probe has teeth rather than failing
// for some unrelated reason.
func TestLeanCannotDischargeAnUnformalisedPredicate(t *testing.T) {
	leanDir := requireEnv(t, proverLean, envLean)
	o := refinementObligation(t, "disabled", obligationir.IRRefinementModeStableFailure,
		"testdata/disabled_spec.puml", "testdata/disabled_impl.puml", supplied{})

	// The atom names come from the IR rather than from the fixture's text: a
	// name that does not exist would be auto-bound as an implicit argument and
	// the probe would fail for that reason instead, which is exactly what the
	// True control below caught the first time round. autoImplicit is switched
	// off so that cannot happen silently again.
	ir, err := obligationir.BuildRefinement(obligationir.IRRefinementModeStableFailure,
		load(t, "testdata/disabled_spec.puml"), load(t, "testdata/disabled_impl.puml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ir.Impl.Edges) != 1 {
		t.Fatalf("the fixture has %d Impl edges, want exactly the one guarded edge", len(ir.Impl.Edges))
	}
	syms, err := obligationir.Symbols(nil, ir.Impl.Edges[0].Step)
	if err != nil {
		t.Fatal(err)
	}
	var atoms []string
	for _, s := range syms {
		if s.Kind == obligationir.KindAtom {
			atoms = append(atoms, s.Name)
		}
	}
	probe := "\nset_option autoImplicit false in\nexample : " + strings.Join(atoms, " ∧ ") + " := by trivial\n"

	withProbe := strings.Replace(o.leanSrc, "end Refinement_Obligation", probe+"\nend Refinement_Obligation", 1)
	if withProbe == o.leanSrc {
		t.Fatal("could not place the probe: the namespace footer is gone")
	}

	if out, err := runLean(t, leanDir, o.leanFiles, o.theory, withProbe); err == nil {
		t.Errorf("lean discharged the enabledness of an unformalised guard\n%s", out)
	}

	// The same probe against the True-placeholder encoding the generator used to
	// emit, which is what made the obligation unsound.
	asTrue := opaquePredicate.ReplaceAllString(withProbe, "def $1 : Prop := True")
	if asTrue == withProbe {
		t.Fatal("the obligation no longer declares an opaque nullary predicate")
	}
	if out, err := runLean(t, leanDir, o.leanFiles, o.theory, asTrue); err != nil {
		t.Errorf("the control did not reproduce the True-placeholder proof, so the probe above proves nothing: %v\n%s", err, out)
	}
}

// opaquePredicate matches the nullary atoms of a variable-free obligation,
// which the soundness control rewrites into True definitions.
var opaquePredicate = regexp.MustCompile(`(?m)^opaque (csdf_atom_\w+) : Prop$`)

// runLean elaborates the module named module, of the text src, after the
// modules it imports, files by their file names: the base module first,
// then the others in the order of their names. Each is compiled inside the
// lean-csp-prover checkout, which is what puts the library and Mathlib on
// the search path, with the directory of the modules on it too, so a module
// imports those compiled before it.
func runLean(t *testing.T, leanDir string, files map[string]string, module, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	var order []string
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatalf("WriteFile(%q) error = %v", name, err)
		}
		if name != lean.BaseModule+".lean" {
			order = append(order, strings.TrimSuffix(name, ".lean"))
		}
	}
	sort.Strings(order)
	if _, ok := files[lean.BaseModule+".lean"]; ok {
		order = append([]string{lean.BaseModule}, order...)
	}
	if err := os.WriteFile(filepath.Join(dir, module+".lean"), []byte(src), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", module, err)
	}
	order = append(order, module)

	var all strings.Builder
	for _, m := range order {
		ctx, cancel := context.WithTimeout(context.Background(), proverTimeout)
		cmd := exec.CommandContext(ctx, "lake", "env", "sh", "-c", `LEAN_PATH="$LEAN_PATH:$0" exec lean -R "$0" -o "$1" "$2"`,
			dir, filepath.Join(dir, m+".olean"), filepath.Join(dir, m+".lean"))
		cmd.Dir = leanDir
		out, err := cmd.CombinedOutput()
		cancel()
		all.Write(out)
		if err != nil {
			return all.String(), fmt.Errorf("%s: %w", m, err)
		}
	}
	return all.String(), nil
}

// runIsabelle builds a session holding this theory, and the theories it
// imports beside it (o.isaFiles), on top of the session its imports need. The file has to be named after the theory, and the session name
// has to be an identifier, so both are derived rather than taken verbatim.
func runIsabelle(t *testing.T, cspDir string, o obligation, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, o.theory+".thy"), []byte(src), 0o644); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}
	for name, text := range o.isaFiles {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatalf("WriteFile error = %v", err)
		}
	}
	session := "Csdf_" + irname.Mangle(o.name)
	root := isabelle.Root(session, o.parent, o.theory)
	if err := os.WriteFile(filepath.Join(dir, "ROOT"), []byte(root), 0o644); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), proverTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, isabelleBin(), "build", "-d", cspDir, "-d", dir, session)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func isabelleBin() string {
	if bin := os.Getenv(envIsabelle); bin != "" {
		return bin
	}
	return "isabelle"
}

// leanDiagnostic matches a line Lean attributes to a source position. Only the
// intended sorry and the unused-variable linter are tolerated: an obligation is
// meant to elaborate with its theorem open and nothing else to say.
var (
	leanDiagnostic  = regexp.MustCompile(`^[^ ].*:\d+:\d+: (error|warning)`)
	toleratedLeanRe = regexp.MustCompile(`declaration uses .sorry.|unused variable`)
)

func unexpectedLeanDiagnostics(out string) []string {
	var res []string
	for _, line := range strings.Split(out, "\n") {
		if leanDiagnostic.MatchString(line) && !toleratedLeanRe.MatchString(line) {
			res = append(res, line)
		}
	}
	return res
}

// requireEnv returns the path configured for prover, skipping the test when it is
// not available - unless CSDF_REQUIRE_PROVERS names that prover, which is what
// stops CI from passing without checking anything.
func requireEnv(t *testing.T, prover, name string) string {
	t.Helper()
	if v := os.Getenv(name); v != "" {
		return v
	}
	if proverenv.Required(prover) {
		t.Fatalf("%s requires %s but %s is not set, so this check would silently do nothing", proverenv.Variable, prover, name)
	}
	t.Skipf("%s is not set; set it to a checkout of the prover library to run this check", name)
	return ""
}

// TestTheProversDoNotDischargeAFalseRefinement is a control on the encoding:
// an Impl that does go, with no clause that could stop it, refines no Spec
// that never does, so no proof of the trace refinement may go through. It is
// weak - a tactic can fail for reasons of its own - but a generator whose
// refinement held vacuously, say under a hypothesis that is false, would let
// the tactic through.
func TestTheProversDoNotDischargeAFalseRefinement(t *testing.T) {
	o := refinementObligation(t, "false_refinement_t", obligationir.IRRefinementModeTrace,
		"testdata/never_spec.puml", "testdata/go_impl.puml", supplied{})
	t.Run("lean", func(t *testing.T) {
		leanDir := requireEnv(t, proverLean, envLean)
		src := strings.Replace(o.leanSrc, ": refTfix SpecProc ImplProc := by\n  sorry", ": refTfix SpecProc ImplProc := by\n  trivial", 1)
		if src == o.leanSrc {
			t.Fatal("the obligation no longer states refines_t as this control expects")
		}
		if out, err := runLean(t, leanDir, o.leanFiles, o.theory, src); err == nil {
			t.Errorf("lean discharged a false refinement\n%s", out)
		}
	})
	t.Run("isabelle", func(t *testing.T) {
		cspDir := requireEnv(t, proverIsabelle, envCSP)
		src := strings.Replace(o.isaSrc, "\"SpecProc <=T ImplProc\"\n  oops", "\"SpecProc <=T ImplProc\"\n  by auto", 1)
		if src == o.isaSrc {
			t.Fatal("the obligation no longer states refines_t as this control expects")
		}
		if out, err := runIsabelle(t, cspDir, o, src); err == nil {
			t.Errorf("isabelle discharged a false refinement\n%s", out)
		}
	})
}

// TestTheBuiltinsAreAModel holds the definitions of the builtins to the
// meaning a refinement needs of them, by proofs a prover checks: a frame of
// no key leaves a well-formed map as it was, so an edge whose post is
// @frame(m', m) ∧ m' ≠ m is disabled; a map is represented by exactly one
// well-formed list, so the entries of distinct keys say which map it is; an
// update by a key, and a frame of a key dropping it, has exactly one
// well-formed successor, so a post of either neither disables an edge nor
// lets it branch, while a bare frame of a key is deliberately
// nondeterministic on it, having two; and a diagram starting at a state of
// its local diagram with an empty map, its types formalised, can start.
func TestTheBuiltinsAreAModel(t *testing.T) {
	// Setup
	ir, err := obligationir.BuildRefinement(obligationir.IRRefinementModeTrace,
		load(t, "../testdata/formula/builtins.puml"), load(t, "../testdata/formula/countdown.puml"))
	if err != nil {
		t.Fatal(err)
	}
	// The lemmas the model is held to, each proved in both provers.
	lemmas := []struct{ desc, name, lean, isa string }{
		{"a frame of no key keeps a map", "frame0_keeps",
			"theorem frame0_keeps (n m : Val) (wn : csdf_wf n) (wm : csdf_wf m) (h : csdf_frame0 n m) : n = m :=\n" +
				"  csdf_map_ext n m wn wm (And.left h) (And.left (And.right h)) (fun k =>\n" +
				"    ⟨⟨(And.right (And.right h) k trivial).1, fun hm => ((And.right (And.right h) k trivial).2 hm).1⟩,\n" +
				"     fun hn => ((And.right (And.right h) k trivial).2 ((And.right (And.right h) k trivial).1 hn)).2⟩)",
			"lemma frame0_keeps: \"csdf_wf n \\<Longrightarrow> csdf_wf m \\<Longrightarrow> csdf_frame0 n m \\<Longrightarrow> n = m\"\n" +
				"  by (rule csdf_map_ext) (auto simp: csdf_frame0_def)"},
		{"a map is represented by exactly one well-formed list", "canonical_unique",
			`theorem canonical_unique (kvs : List (Val × Val)) (n : (kvs.map Prod.fst).Nodup)
    (w1 : ∀ p ∈ kvs, csdf_wf p.1) (w2 : ∀ p ∈ kvs, csdf_wf p.2) :
    ∃! l : List (Val × Val), csdf_wf (.ValMap l) ∧ ∀ p, p ∈ l ↔ p ∈ kvs := by
  let le : Val × Val → Val × Val → Bool := fun p q => decide (p.1 ≤ q.1)
  have perm : (kvs.mergeSort le).Perm kvs := List.mergeSort_perm kvs le
  have mem : ∀ p, p ∈ kvs.mergeSort le ↔ p ∈ kvs := fun p => perm.mem_iff
  have so : (kvs.mergeSort le).Pairwise (fun p q => le p q) :=
    List.pairwise_mergeSort (fun a b c h1 h2 => by simp [le] at *; exact le_trans h1 h2)
      (fun a b => by simp [le]; exact le_total _ _) kvs
  have wf : csdf_wf (.ValMap (kvs.mergeSort le)) :=
    csdf_wf.map _ ((perm.map Prod.fst).nodup_iff.mpr n)
      (List.sortedLE_iff_pairwise.mpr (List.pairwise_map.mpr (so.imp (by simp [le]))))
      (fun p hp => w1 p ((mem p).mp hp)) (fun p hp => w2 p ((mem p).mp hp))
  refine ⟨kvs.mergeSort le, ⟨wf, mem⟩, ?_⟩
  rintro l ⟨wl, hl⟩
  have e := csdf_map_ext (.ValMap l) (.ValMap (kvs.mergeSort le)) wl wf trivial trivial
    (fun k => by simp [csdf_in, csdf_index, hl, mem])
  injection e`,
			`lemma canonical_unique:
  assumes "distinct (map fst kvs)" "\<forall>p\<in>set kvs. csdf_wf (fst p)" "\<forall>p\<in>set kvs. csdf_wf (snd p)"
  shows "\<exists>!l. csdf_wf (ValMap l) \<and> set l = set kvs"
proof -
  have d: "distinct (map fst (sort_key fst kvs))"
    using assms(1) by (metis distinct_card card_distinct length_map length_sort set_map set_sort)
  have w: "csdf_wf (ValMap (sort_key fst kvs))"
    using d assms(2,3) by (auto intro!: csdf_wf.intros simp: sorted_sort_key)
  show ?thesis
  proof (rule ex1I[of _ "sort_key fst kvs"])
    show "csdf_wf (ValMap (sort_key fst kvs)) \<and> set (sort_key fst kvs) = set kvs" using w by simp
  next
    fix l assume l: "csdf_wf (ValMap l) \<and> set l = set kvs"
    have dl: "distinct (map fst l)" using l by (auto elim: csdf_wf_map)
    have "map_of l = map_of (sort_key fst kvs)" using map_of_inject_set[OF dl d] l by simp
    then have "ValMap l = ValMap (sort_key fst kvs)"
      using l by (intro csdf_map_ext[OF conjunct1[OF l] w]) (auto simp: csdf_is_map_def csdf_in_def csdf_index_def)
    then show "l = sort_key fst kvs" by simp
  qed
qed`},
		{"an update has a well-formed successor", "update_exists",
			`-- The entries of a map but those of a key.
open Classical in
noncomputable abbrev without (k : Val) (ms : List (Val × Val)) : List (Val × Val) :=
  ms.filter (fun p => decide (p.1 ≠ k))

theorem mem_without {k : Val} {ms : List (Val × Val)} {p : Val × Val} :
    p ∈ without k ms ↔ p ∈ ms ∧ p.1 ≠ k := by
  simp [without]

theorem index_of (l : List (Val × Val)) (n : (l.map Prod.fst).Nodup) (k v : Val) (h : (k, v) ∈ l) :
    csdf_index (.ValMap l) k = v := by
  have e : ∃ v, (k, v) ∈ l := ⟨v, h⟩
  simp only [csdf_index, dif_pos e]
  exact csdf_unique l n k _ _ (Classical.choose_spec e) h

theorem update_exists (m k v : Val) (wm : csdf_wf m) (im : csdf_is_map m) (wk : csdf_wf k) (wv : csdf_wf v) :
    ∃ n, csdf_wf n ∧ csdf_update n m k v := by
  cases wm with
  | map ms nd so w1 w2 => ?_
  | _ => simp [csdf_is_map] at im
  classical
  let r : Val × Val → Val × Val → Prop := fun p q => p.1 ≤ q.1
  haveI : Std.Total r := ⟨fun a b => le_total a.1 b.1⟩
  haveI : IsTrans (Val × Val) r := ⟨fun _ _ _ => le_trans⟩
  let l := (without k ms).orderedInsert r (k, v)
  have lt : (without k ms).Pairwise (fun p q => p.1 < q.1) := (csdf_sorted_entries ms nd so).filter _
  have le : l.Pairwise r := (lt.imp le_of_lt).orderedInsert _ _
  have st0 := List.sortedLT_iff_nodup_and_sortedLE.mp (List.sortedLT_iff_pairwise.mpr (List.pairwise_map.mpr lt))
  have nd' : (l.map Prod.fst).Nodup := by
    refine ((List.perm_orderedInsert r (k, v) _).map Prod.fst).nodup_iff.mpr ?_
    refine List.nodup_cons.mpr ⟨?_, st0.1⟩
    simp only [List.mem_map]
    rintro ⟨p, hp, e⟩; exact (mem_without.mp hp).2 e
  have mem : ∀ p, p ∈ l ↔ p = (k, v) ∨ p ∈ without k ms := fun p => List.mem_orderedInsert r
  refine ⟨.ValMap l, csdf_wf.map _ nd' (List.sortedLE_iff_pairwise.mpr (List.pairwise_map.mpr le)) ?_ ?_,
    trivial, trivial, ⟨v, (mem _).mpr (.inl rfl)⟩, index_of _ nd' k v ((mem _).mpr (.inl rfl)), fun j e => ⟨?_, ?_⟩⟩
  · intro p hp; rcases (mem p).mp hp with rfl | hp; exacts [wk, w1 p (mem_without.mp hp).1]
  · intro p hp; rcases (mem p).mp hp with rfl | hp; exacts [wv, w2 p (mem_without.mp hp).1]
  · rintro ⟨w, hw⟩
    rcases (mem _).mp hw with h | h
    · exact absurd (Prod.mk.inj h).1 e
    · exact ⟨w, (mem_without.mp h).1⟩
  · rintro ⟨w, hw⟩
    have hn : (j, w) ∈ l := (mem _).mpr (.inr (mem_without.mpr ⟨hw, e⟩))
    exact ⟨⟨w, hn⟩, (index_of _ nd' j w hn).trans (index_of ms nd j w hw).symm⟩`,
			`lemma csdf_index_of: "distinct (map fst l) \<Longrightarrow> (j, w) \<in> set l \<Longrightarrow> csdf_index (ValMap l) j = w"
  by (simp add: csdf_index_def)

lemma update_exists:
  assumes "csdf_wf m" "csdf_is_map m" "csdf_wf k" "csdf_wf v"
  shows "\<exists>n. csdf_wf n \<and> csdf_update n m k v"
proof -
  obtain ms where m: "m = ValMap ms" using assms(2) by (cases m) (auto simp: csdf_is_map_def)
  have w: "distinct (map fst ms)" "sorted (map fst ms)" "\<forall>p\<in>set ms. csdf_wf (fst p)" "\<forall>p\<in>set ms. csdf_wf (snd p)"
    using assms(1) unfolding m by (auto elim: csdf_wf_map)
  let ?r = "filter (\<lambda>p. fst p \<noteq> k) ms"
  let ?l = "insort_key fst (k, v) ?r"
  have dr: "distinct (map fst ?r)" using w(1) by (simp add: distinct_map_filter)
  have mi: "\<And>xs. map fst (insort_key fst (k, v) xs) = insort k (map fst xs)" by (induct_tac xs) auto
  have ml: "map fst ?l = insort k (map fst ?r)" by (rule mi)
  have d: "distinct (map fst ?l)" unfolding ml using dr by (auto simp: distinct_insort)
  have "csdf_wf (ValMap ?l)"
    by (rule csdf_wf.intros) (use w d assms(3,4) in \<open>auto simp: ml sorted_insort sorted_filter set_insort_key\<close>)
  moreover have "csdf_update (ValMap ?l) m k v"
    using w(1) d by (auto simp: m csdf_update_def csdf_is_map_def csdf_in_def csdf_index_of set_insort_key)
  ultimately show ?thesis by blast
qed`},
		{"an update has at most one well-formed successor", "update_unique",
			`theorem update_unique (m k v : Val) : ∀ n₁ n₂, csdf_wf n₁ → csdf_wf n₂ →
    csdf_update n₁ m k v → csdf_update n₂ m k v → n₁ = n₂ := by
  intro n₁ n₂ w₁ w₂ ⟨i₁, _, hk₁, hv₁, hj₁⟩ ⟨i₂, _, hk₂, hv₂, hj₂⟩
  refine csdf_map_ext n₁ n₂ w₁ w₂ i₁ i₂ fun j => ?_
  by_cases e : j = k
  · subst e; exact ⟨⟨fun _ => hk₂, fun _ => hk₁⟩, fun _ => hv₁.trans hv₂.symm⟩
  · have a := hj₁ j e; have b := hj₂ j e
    exact ⟨⟨fun h => (b.2 (a.1 h)).1, fun h => (a.2 (b.1 h)).1⟩,
      fun h => (a.2 (a.1 h)).2.trans (b.2 (a.1 h)).2.symm⟩`,
			`lemma update_unique: "csdf_wf n1 \<Longrightarrow> csdf_wf n2 \<Longrightarrow> csdf_update n1 m k v \<Longrightarrow> csdf_update n2 m k v \<Longrightarrow> n1 = n2"
  apply (rule csdf_map_ext, assumption+)
    apply (auto simp: csdf_update_def)
  by metis+`},
		{"a frame of a key, dropping it, has a well-formed successor", "frame1_exists",
			`theorem frame1_exists (m k : Val) (wm : csdf_wf m) (im : csdf_is_map m) :
    ∃ n, csdf_wf n ∧ csdf_frame1 n m k ∧ ¬csdf_in k n := by
  cases wm with
  | map ms nd so w1 w2 => ?_
  | _ => simp [csdf_is_map] at im
  have lt : (without k ms).Pairwise (fun p q => p.1 < q.1) := (csdf_sorted_entries ms nd so).filter _
  have st := List.sortedLT_iff_nodup_and_sortedLE.mp (List.sortedLT_iff_pairwise.mpr (List.pairwise_map.mpr lt))
  refine ⟨.ValMap (without k ms), csdf_wf.map _ st.1 st.2
    (fun p hp => w1 p (mem_without.mp hp).1) (fun p hp => w2 p (mem_without.mp hp).1),
    ⟨trivial, trivial, fun j e => ⟨fun ⟨v, hv⟩ => ⟨v, (mem_without.mp hv).1⟩, fun ⟨v, hv⟩ => ?_⟩⟩, ?_⟩
  · have hn : (j, v) ∈ without k ms := mem_without.mpr ⟨hv, e⟩
    exact ⟨⟨v, hn⟩, (index_of _ st.1 j v hn).trans (index_of ms nd j v hv).symm⟩
  · rintro ⟨v, hv⟩; exact (mem_without.mp hv).2 rfl`,
			`lemma frame1_exists:
  assumes "csdf_wf m" "csdf_is_map m"
  shows "\<exists>n. csdf_wf n \<and> csdf_frame1 n m k \<and> \<not> csdf_in k n"
proof -
  obtain ms where m: "m = ValMap ms" using assms(2) by (cases m) (auto simp: csdf_is_map_def)
  have w: "distinct (map fst ms)" "sorted (map fst ms)" "\<forall>p\<in>set ms. csdf_wf (fst p)" "\<forall>p\<in>set ms. csdf_wf (snd p)"
    using assms(1) unfolding m by (auto elim: csdf_wf_map)
  let ?l = "filter (\<lambda>p. fst p \<noteq> k) ms"
  have d: "distinct (map fst ?l)" using w(1) by (simp add: distinct_map_filter)
  have "csdf_wf (ValMap ?l)"
    by (rule csdf_wf.intros) (use w d in \<open>auto simp: sorted_filter\<close>)
  moreover have "csdf_frame1 (ValMap ?l) m k \<and> \<not> csdf_in k (ValMap ?l)"
    using w(1) d by (auto simp: m csdf_frame1_def csdf_is_map_def csdf_in_def csdf_index_of)
  ultimately show ?thesis by blast
qed`},
		// A bare @frame(m', m, k) says nothing of k in m', so it is
		// deliberately nondeterministic on k: m' may hold k at any value or
		// not at all. A post pins k down with @frame and @notin, or @update.
		{"a bare frame of a key has two different well-formed successors", "frame1_branches",
			`theorem frame1_branches (m k v : Val) (wm : csdf_wf m) (im : csdf_is_map m) (wk : csdf_wf k) (wv : csdf_wf v) :
    ∃ n₁ n₂, csdf_wf n₁ ∧ csdf_wf n₂ ∧ csdf_frame1 n₁ m k ∧ csdf_frame1 n₂ m k ∧ n₁ ≠ n₂ := by
  obtain ⟨n₁, w₁, i₁, i₁', hk₁, _, hj₁⟩ := update_exists m k v wm im wk wv
  obtain ⟨n₂, w₂, f₂, hk₂⟩ := frame1_exists m k wm im
  exact ⟨n₁, n₂, w₁, w₂, ⟨i₁, i₁', hj₁⟩, f₂, fun e => hk₂ (e ▸ hk₁)⟩`,
			`lemma frame1_branches:
  assumes "csdf_wf m" "csdf_is_map m" "csdf_wf k" "csdf_wf v"
  shows "\<exists>n1 n2. csdf_wf n1 \<and> csdf_wf n2 \<and> csdf_frame1 n1 m k \<and> csdf_frame1 n2 m k \<and> n1 \<noteq> n2"
proof -
  obtain n1 where n1: "csdf_wf n1" "csdf_update n1 m k v" using update_exists[OF assms] by blast
  obtain n2 where n2: "csdf_wf n2" "csdf_frame1 n2 m k" "\<not> csdf_in k n2" using frame1_exists[OF assms(1,2)] by blast
  have "csdf_frame1 n1 m k" using n1(2) by (simp add: csdf_update_def csdf_frame1_def)
  moreover have "n1 \<noteq> n2" using n1(2) n2(3) by (auto simp: csdf_update_def)
  ultimately show ?thesis using n1(1) n2(1,2) by blast
qed`},
		{"a frame of a key, dropping it, has at most one well-formed successor", "frame1_unique",
			`theorem frame1_unique (m k : Val) : ∀ n₁ n₂, csdf_wf n₁ → csdf_wf n₂ →
    (csdf_frame1 n₁ m k ∧ ¬csdf_in k n₁) → (csdf_frame1 n₂ m k ∧ ¬csdf_in k n₂) → n₁ = n₂ := by
  intro n₁ n₂ w₁ w₂ ⟨⟨i₁, _, hj₁⟩, hk₁⟩ ⟨⟨i₂, _, hj₂⟩, hk₂⟩
  refine csdf_map_ext n₁ n₂ w₁ w₂ i₁ i₂ fun j => ?_
  by_cases e : j = k
  · subst e; exact ⟨⟨fun h => absurd h hk₁, fun h => absurd h hk₂⟩, fun h => absurd h hk₁⟩
  · have a := hj₁ j e; have b := hj₂ j e
    exact ⟨⟨fun h => (b.2 (a.1 h)).1, fun h => (a.2 (b.1 h)).1⟩,
      fun h => (a.2 (a.1 h)).2.trans (b.2 (a.1 h)).2.symm⟩`,
			`lemma frame1_unique: "csdf_wf n1 \<Longrightarrow> csdf_wf n2 \<Longrightarrow> csdf_frame1 n1 m k \<and> \<not> csdf_in k n1 \<Longrightarrow> csdf_frame1 n2 m k \<and> \<not> csdf_in k n2 \<Longrightarrow> n1 = n2"
  apply (rule csdf_map_ext, assumption+)
    apply (auto simp: csdf_frame1_def)
  by metis+`},
	}
	var leanLemmas, isaLemmas []string
	var printAxioms strings.Builder
	for _, l := range lemmas {
		leanLemmas = append(leanLemmas, l.lean)
		isaLemmas = append(isaLemmas, l.isa)
		printAxioms.WriteString("#print axioms Refinement_Obligation." + l.name + "\n")
	}
	types := map[string]string{"csdf_type_t": "True", "csdf_type_m": "True", "csdf_type__u9375u": "True"}
	leanEdits := lean.Edits{
		Types: types,
		Proofs: map[string]string{"initialisable_S": strings.Join([]string{
			"refine ⟨.ValRecord (.ValInt 0) [], .ValMap [], trivial, ?_, trivial, ?_, rfl, trivial, ?_⟩",
			"  · exact csdf_wf.record _ _ (csdf_wf.int 0) (by simp)",
			"  · exact csdf_wf.map [] List.nodup_nil List.Pairwise.nil.sortedLE (by simp) (by simp)",
			"  · intro k ⟨v, hv⟩; simp at hv"}, "\n")},
		Lemmas: leanLemmas,
	}
	isaEdits := isabelle.Edits{
		Types: types,
		Proofs: map[string]string{"initialisable_S": "apply (rule exI[of _ \"ValRecord (ValInt 0) []\"], rule exI[of _ \"ValMap []\"])\n" +
			"  apply (auto simp: csdf_type_t_def csdf_type_m_def csdf_at_def csdf_state__u2euA_def csdf_empty_def csdf_is_map_def csdf_in_def intro: csdf_wf.intros)\n  done"},
		Lemmas: isaLemmas,
	}
	var leanSrc, isaSrc strings.Builder
	if err := lean.WriteRefinementEdited(&leanSrc, ir, leanEdits); err != nil {
		t.Fatal(err)
	}
	if err := isabelle.WriteRefinementEdited(&isaSrc, ir, isaEdits); err != nil {
		t.Fatal(err)
	}
	o := obligation{name: "builtins_model", theory: "Refinement_Obligation", parent: "CSP_T",
		leanFiles: map[string]string{lean.BaseModule + ".lean": lean.Base()}, isaFiles: map[string]string{isabelle.BaseTheory + ".thy": isabelle.Base()}}

	t.Run("lean", func(t *testing.T) {
		leanDir := requireEnv(t, proverLean, envLean)

		// Execute
		src := leanSrc.String() + "\n" + printAxioms.String() + "#print axioms Refinement_Obligation.initialisable_S\n"
		out, err := runLean(t, leanDir, o.leanFiles, o.theory, src)

		// Assert
		if err != nil {
			t.Fatalf("lean rejected the model: %v\n%s\n--- source ---\n%s", err, out, src)
		}
		if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
			t.Errorf("lean reported %v", diags)
		}
		if bad := foreignAxioms(out); len(bad) > 0 {
			t.Errorf("the model rests on %v\n%s", bad, out)
		}
	})
	t.Run("isabelle", func(t *testing.T) {
		cspDir := requireEnv(t, proverIsabelle, envCSP)

		// Execute
		out, err := runIsabelle(t, cspDir, o, isaSrc.String())

		// Assert
		if err != nil {
			t.Fatalf("isabelle rejected the model: %v\n%s\n--- source ---\n%s", err, out, isaSrc.String())
		}
	})
}

// modelTheorem is a theorem of the model a generated file proves.
var modelTheorem = regexp.MustCompile(`(?m)^theorem (csdf_\w+)`)

// printAxioms asks Lean what each theorem of the model in src rests on.
func printAxioms(src string) string {
	prefix := ""
	if strings.Contains(src, "namespace Refinement_Obligation") {
		prefix = "Refinement_Obligation."
	}
	var sb strings.Builder
	for _, m := range modelTheorem.FindAllStringSubmatch(src, -1) {
		sb.WriteString("\n#print axioms " + prefix + m[1])
	}
	return sb.String() + "\n"
}

// TestNoObligationDeclaresAnAxiom holds every generated file to defining
// what it assumes of the builtins rather than declaring it: an axiom that
// contradicted another would prove anything.
func TestNoObligationDeclaresAnAxiom(t *testing.T) {
	for _, o := range obligations(t) {
		t.Run(o.name, func(t *testing.T) {
			all := o.isaSrc + o.leanSrc + o.isaFiles[isabelle.BaseTheory+".thy"] + o.leanFiles[lean.BaseModule+".lean"]
			if regexp.MustCompile(`(?m)^axiomatization|^axiom `).MatchString(all) {
				t.Errorf("%s declares an axiom", o.name)
			}
		})
	}
}

// axiomsLine is what #print axioms says of a declaration.
var axiomsLine = regexp.MustCompile(`depends on axioms: \[([^\]]*)\]`)

// foreignAxioms are the axioms out says a declaration rests on beyond Lean's
// own: propext, Quot.sound and Classical.choice.
func foreignAxioms(out string) []string {
	var bad []string
	for _, m := range axiomsLine.FindAllStringSubmatch(out, -1) {
		for _, a := range strings.Split(m[1], ",") {
			switch a = strings.TrimSpace(a); a {
			case "propext", "Quot.sound", "Classical.choice":
			default:
				bad = append(bad, a)
			}
		}
	}
	return bad
}
