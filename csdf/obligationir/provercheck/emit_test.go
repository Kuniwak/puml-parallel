package provercheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The checks of the counter's emitted model, and the claim each refutes
// turned true: the negative control.
const (
	emitCheck    = "Csdf_Diagram_Check"
	stopIsabelle = "\\<notin> csdf_trans"
	stopLean     = "∉ csdf_trans"
)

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
	for _, line := range strings.Split(string(answers), "\n") {
		var a struct{ Files map[string]string }
		if err := json.Unmarshal([]byte(line), &a); err != nil || a.Files == nil {
			continue
		}
		text, err := os.ReadFile(filepath.Join(emit, defs))
		if err != nil {
			t.Fatal(err)
		}
		a.Files[defs] = string(text)
		return a.Files
	}
	t.Fatalf("%s answers no files", emit)
	return nil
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

func TestIsabelleProvesTheEmittedModelIsTheCounter(t *testing.T) {
	// Setup
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	o := emittedCheck(t)

	// Execute
	out, err := runIsabelle(t, cspDir, o, o.isaSrc)

	// Assert
	if err != nil {
		t.Fatalf("isabelle rejected the checks of the emitted model: %v\n%s", err, out)
	}
}

// TestIsabelleRefusesAStopOfTheEmittedCounterAwayFromZero is the negative
// control of TestIsabelleProvesTheEmittedModelIsTheCounter.
func TestIsabelleRefusesAStopOfTheEmittedCounterAwayFromZero(t *testing.T) {
	// Setup
	cspDir := requireEnv(t, proverIsabelle, envCSP)
	o := emittedCheck(t)
	src := falsified(t, o.isaSrc, stopIsabelle, "\\<in> csdf_trans")

	// Execute
	out, err := runIsabelle(t, cspDir, o, src)

	// Assert
	if err == nil {
		t.Errorf("isabelle proved the counter stops at 3\n%s", out)
	}
}

func TestLeanProvesTheEmittedModelIsTheCounter(t *testing.T) {
	// Setup
	leanDir := requireEnv(t, proverLean, envLean)
	o := emittedCheck(t)
	src := o.leanSrc + "\n#print axioms Csdf_Diagram.csdf_reaches_two\n#print axioms Csdf_Diagram.csdf_stops_only_at_zero\n"

	// Execute
	out, err := runLean(t, leanDir, o.leanFiles, o.theory, src)

	// Assert
	if err != nil {
		t.Fatalf("lean rejected the checks of the emitted model: %v\n%s", err, out)
	}
	if diags := unexpectedLeanDiagnostics(out); len(diags) > 0 {
		t.Errorf("lean reported %v", diags)
	}
	if bad := foreignAxioms(out); len(bad) > 0 {
		t.Errorf("the checks rest on %v\n%s", bad, out)
	}
}

// TestLeanRefusesAStopOfTheEmittedCounterAwayFromZero is the negative
// control of TestLeanProvesTheEmittedModelIsTheCounter.
func TestLeanRefusesAStopOfTheEmittedCounterAwayFromZero(t *testing.T) {
	// Setup
	leanDir := requireEnv(t, proverLean, envLean)
	o := emittedCheck(t)
	src := falsified(t, o.leanSrc, stopLean, "∈ csdf_trans")

	// Execute
	out, err := runLean(t, leanDir, o.leanFiles, o.theory, src)

	// Assert
	if err == nil {
		t.Errorf("lean proved the counter stops at 3\n%s", out)
	}
}
