package csdflivelockfreecmd

import (
	"encoding/json"
	"github.com/Kuniwak/puml-parallel/v14/tools/proofgluecmd/proofgluetest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// formula is the diagram of testdata/formula named file, whose expected
// obligations are beside it.
func formula(file string) string {
	return filepath.Join("..", "..", "..", "csdf", "obligationir", "testdata", "formula", file)
}

// run runs the command on args and stdin.
func run(stdin string, args []string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(stdin))
	exitStatus := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
	return exitStatus, spy
}

func TestNewMainFuncTellsAStructuralCandidate(t *testing.T) {
	type testCase struct {
		Args  []string
		Stdin string
		Want  bool
	}

	testCases := map[string]testCase{
		"a tau edge on no cycle is structurally free": {
			Args: []string{filepath.Join("testdata", "free.puml")},
			Want: true,
		},
		"a reachable tau self-loop is a candidate": {
			Args: []string{"../../../examples/csdfparallel/user.puml"},
			Want: false,
		},
		"a tau self-loop whose guard is false is still a candidate, and exits 0": {
			Stdin: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"a\" as a\na : n ; n\n[*] --> a : csdfbuiltin.Eq($n', $n')\na --> a : tau ; csdfbuiltin.Ne($n, $n) ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
			Want:  false,
		},
		"standard input is a file": {
			Stdin: "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\ns0 --> s1 : a\n@enduml\n",
			Want:  true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := run(tc.Stdin, tc.Args)

			// Assert
			if exitStatus != 0 || withoutDeprecations(spy.Stderr.String()) != "" {
				t.Fatalf("exit %d, stderr %q; want 0 and nothing but the warnings of the @ syntax", exitStatus, spy.Stderr.String())
			}
			var ir obligationir.LivelockFree
			if err := json.Unmarshal([]byte(spy.Stdout.String()), &ir); err != nil {
				t.Fatalf("stdout is not valid obligation IR JSON: %v\n%s", err, spy.Stdout.String())
			}
			if ir.Structurally != tc.Want {
				t.Errorf("structurally = %v, want %v", ir.Structurally, tc.Want)
			}
		})
	}
}

// TestNewMainFuncCompilesToTheTarget holds -target to the obligation
// expected of the diagram in that format.
func TestNewMainFuncCompilesToTheTarget(t *testing.T) {
	for name, ext := range map[string]string{"ir-json": ".json", "isabelle": ".thy", "lean": ".lean"} {
		t.Run(name, func(t *testing.T) {
			// Setup
			want, err := os.ReadFile(formula("countdown" + ext))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			exitStatus, spy := run("", []string{"-target", name, formula("countdown.puml")})

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
			}
			if diff := cmp.Diff(string(want), spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// TestNewMainFuncDefinesWhatTheProofGlueDefines holds -prover to writing
// the definition the glue gives in place of the declaration.
func TestNewMainFuncDefinesWhatTheProofGlueDefines(t *testing.T) {
	// Execute
	exitStatus, spy := run("", []string{"-target", "isabelle", "-prover", gluetest.ProofGlue(t, "isabelle"), filepath.Join("testdata", "define.puml")})

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	want := "\ndefinition csdf_atom__u24u__0_u20u_u3eu_u20u0 :: \"val \\<Rightarrow> bool\"\n  where \"csdf_atom__u24u__0_u20u_u3eu_u20u0 p1 \\<equiv> p1 > 0\"\n"
	if !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("want %q in\n%s", want, spy.Stdout.String())
	}
}

// TestNewMainFuncDefinesTheTypesOfTheChecksData holds -checks to defining
// the predicate of a type by the values the checks data lists.
func TestNewMainFuncDefinesTheTypesOfTheChecksData(t *testing.T) {
	// Execute
	exitStatus, spy := run("", []string{"-target", "lean", "-checks", filepath.Join("testdata", "define_checks.json"), filepath.Join("testdata", "define.puml")})

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	want := "def csdf_type_Nat (v : Val) : Prop := (v = Val.ValInt 0) ∨ (v = Val.ValInt 1) ∨ (v = Val.ValInt 2)\n"
	if !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("want %q in\n%s", want, spy.Stdout.String())
	}
}

// TestNewMainFuncReadsTheProversMarkersAsTheBuiltins holds a diagram
// written in a prover's language, its constructs applications of the
// skeleton's csdf_* constants, to the obligation of the same diagram
// written with the @ builtins: the proof glue lifts its markers into the
// same clauses (docs/NO_BUILTIN_SYNTAX.md, Proof glues).
func TestNewMainFuncReadsTheProversMarkersAsTheBuiltins(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3, which runs the glues of the plain diagrams, is not on the PATH")
	}
	glues := map[string]string{"isabelle": proofgluetest.Line(t, "isabelle"), "lean": proofgluetest.Line(t, "lean")}
	type testCase struct {
		Prover string
		Plain  string   // the diagram written with another glue's markers
		Glue   []string // the arguments naming that glue, none for the Go glue
		Marked string
	}
	ja := []string{"-evaluator-module", "csdfbmc.nl_glue ja"}
	python := []string{"-evaluator-module", "csdfbmc.python_glue"}
	testCases := map[string]testCase{
		"builtins in Isabelle": {Prover: "isabelle", Plain: formula("builtins.puml"), Marked: filepath.Join("testdata", "prover", "builtins_isabelle.puml")},
		"builtins in Lean":     {Prover: "lean", Plain: formula("builtins.puml"), Marked: filepath.Join("testdata", "prover", "builtins_lean.puml")},
		"map in Isabelle":      {Prover: "isabelle", Plain: formula("map_ja.puml"), Glue: ja, Marked: filepath.Join("testdata", "prover", "map_isabelle.puml")},
		"map in Lean":          {Prover: "lean", Plain: formula("map_ja.puml"), Glue: ja, Marked: filepath.Join("testdata", "prover", "map_lean.puml")},
		"literals in Isabelle": {Prover: "isabelle", Plain: formula("literals_python.puml"), Glue: python, Marked: filepath.Join("testdata", "prover", "literals_isabelle.puml")},
		"literals in Lean":     {Prover: "lean", Plain: formula("literals_python.puml"), Glue: python, Marked: filepath.Join("testdata", "prover", "literals_lean.puml")},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			args := []string{"-target", tc.Prover, "-prover", glues[tc.Prover]}

			// Execute
			wantStatus, wantSpy := run("", slices.Concat(args, tc.Glue, []string{tc.Plain}))
			gotStatus, gotSpy := run("", slices.Concat(args, []string{tc.Marked}))

			// Assert
			if wantStatus != 0 || gotStatus != 0 {
				t.Fatalf("want exit 0 of both, got %d (stderr: %s) and %d (stderr: %s)", wantStatus, wantSpy.Stderr.String(), gotStatus, gotSpy.Stderr.String())
			}
			if diff := cmp.Diff(wantSpy.Stdout.String(), gotSpy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// TestNewMainFuncRefusesAMarkerTheProofGlueCannotLift holds a reserved
// csdf_ constant of no construct to exit 2.
func TestNewMainFuncRefusesAMarkerTheProofGlueCannotLift(t *testing.T) {
	// Setup
	stdin := "@startuml\n' CSDF-LANGUAGE isabelle 2\nstate \"a\" as a\na : n ; n\n[*] --> a : csdf_nothing $n'\n@enduml\n"

	// Execute
	exitStatus, spy := run(stdin, []string{"-target", "isabelle", "-prover", proofgluetest.Line(t, "isabelle")})

	// Assert
	if exitStatus != 2 || !strings.Contains(spy.Stderr.String(), "csdf_nothing") {
		t.Errorf("want exit 2 naming csdf_nothing, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
}

func TestNewMainFuncVersion(t *testing.T) {
	// Arrange
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Act
	exitStatus := cmdFunc([]string{"-v"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	want := version.Version + "\n"
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

// withoutDeprecations is stderr without the warnings of the tools' own
// clause syntax, which a case written in it gets.
func withoutDeprecations(stderr string) string {
	var kept []string
	for _, l := range strings.SplitAfter(stderr, "\n") {
		if !strings.HasPrefix(l, "Warning: ") || !strings.Contains(l, " is deprecated") {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "")
}

// TestNewMainFuncWritesTheProofGluesPrelude holds -prover to writing the
// prelude the glue gives (docs/GLUE_COMMANDS.md, Proof definitions).
func TestNewMainFuncWritesTheProofGluesPrelude(t *testing.T) {
	// Setup: the test glue answers prelude with gluetest.Prelude.

	// Execute
	exitStatus, spy := run("", []string{"-target", "isabelle", "-prover", gluetest.ProofGlue(t, "isabelle"), filepath.Join("testdata", "define.puml")})

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	if !strings.Contains(spy.Stdout.String(), gluetest.Prelude("isabelle")) {
		t.Errorf("want the prelude %q in\n%s", gluetest.Prelude("isabelle"), spy.Stdout.String())
	}
}
