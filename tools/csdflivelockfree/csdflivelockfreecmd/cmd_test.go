package csdflivelockfreecmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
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

// runTo runs the command on args writing a prover's skeleton under -o, a
// new directory, and gives what it writes to standard output and the
// obligation it writes there, of the extension ext.
func runTo(t *testing.T, stdin string, args []string, ext string) (int, *cli.ProcInoutSpy, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "obligation")
	exitStatus, spy := run(stdin, append([]string{"-o", dir}, args...))
	if exitStatus != 0 {
		return exitStatus, spy, ""
	}
	text, err := os.ReadFile(filepath.Join(dir, "Livelock_Obligation"+ext))
	if err != nil {
		t.Fatal(err)
	}
	return exitStatus, spy, string(text)
}

// exts are the extensions of the theories of the provers.
var exts = map[string]string{"isabelle": ".thy", "lean": ".lean"}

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
// expected of the diagram in that format: the IR on standard output, a
// prover's obligation among the files under -o.
func TestNewMainFuncCompilesToTheTarget(t *testing.T) {
	irJSON := func(t *testing.T, args []string) (int, *cli.ProcInoutSpy, string) {
		exitStatus, spy := run("", args)
		return exitStatus, spy, spy.Stdout.String()
	}
	underOut := func(ext string) func(t *testing.T, args []string) (int, *cli.ProcInoutSpy, string) {
		return func(t *testing.T, args []string) (int, *cli.ProcInoutSpy, string) {
			return runTo(t, "", args, ext)
		}
	}
	testCases := map[string]struct {
		Want string
		Run  func(t *testing.T, args []string) (int, *cli.ProcInoutSpy, string)
	}{
		"ir-json":  {Want: "countdown.json", Run: irJSON},
		"isabelle": {Want: "countdown.thy", Run: underOut(".thy")},
		"lean":     {Want: "countdown.lean", Run: underOut(".lean")},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			want, err := os.ReadFile(formula(tc.Want))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			exitStatus, spy, got := tc.Run(t, []string{"-target", name, formula("countdown.puml")})

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
			}
			if diff := cmp.Diff(string(want), got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// TestNewMainFuncDefinesWhatTheProofGlueDefines holds -prover to writing
// the definition the glue gives in place of the declaration.
func TestNewMainFuncDefinesWhatTheProofGlueDefines(t *testing.T) {
	// Execute
	exitStatus, spy, got := runTo(t, "", []string{"-target", "isabelle", "-prover", "isabelle" + "=" + gluetest.ProofGlue(t, "isabelle"), filepath.Join("testdata", "define.puml")}, ".thy")

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	want := "\ndefinition csdf_atom__u24u__0_u20u_u3eu_u20u0 :: \"val \\<Rightarrow> bool\"\n  where \"csdf_atom__u24u__0_u20u_u3eu_u20u0 p1 \\<equiv> p1 > 0\"\n"
	if !strings.Contains(got, want) {
		t.Errorf("want %q in\n%s", want, got)
	}
}

// TestNewMainFuncDefinesTheTypesOfTheChecksData holds -checks to defining
// the predicate of a type by the values the checks data lists.
func TestNewMainFuncDefinesTheTypesOfTheChecksData(t *testing.T) {
	// Execute
	exitStatus, spy, got := runTo(t, "", []string{"-target", "lean", "-checks", filepath.Join("testdata", "define_checks.json"), filepath.Join("testdata", "define.puml")}, ".lean")

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	want := "def csdf_type_Nat (v : Val) : Prop := (v = Val.ValInt 0) ∨ (v = Val.ValInt 1) ∨ (v = Val.ValInt 2)\n"
	if !strings.Contains(got, want) {
		t.Errorf("want %q in\n%s", want, got)
	}
}

// TestNewMainFuncReadsTheProversMarkersAsTheBuiltins holds a diagram
// written in a prover's language, its constructs applications of the
// skeleton's csdf_* constants, to the obligation of the same diagram
// written with the @ builtins: the proof glue lifts its markers into the
// same clauses (docs/NO_BUILTIN_SYNTAX.md, Proof glues).
func TestNewMainFuncReadsTheProversMarkersAsTheBuiltins(t *testing.T) {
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
			pythontest.Require(t)
			args := []string{"-target", tc.Prover, "-prover-module", "csdfbmc.prover_glue " + tc.Prover}

			// Execute
			wantStatus, wantSpy, want := runTo(t, "", slices.Concat(args, tc.Glue, []string{tc.Plain}), exts[tc.Prover])
			gotStatus, gotSpy, got := runTo(t, "", slices.Concat(args, []string{tc.Marked}), exts[tc.Prover])

			// Assert
			if wantStatus != 0 || gotStatus != 0 {
				t.Fatalf("want exit 0 of both, got %d (stderr: %s) and %d (stderr: %s)", wantStatus, wantSpy.Stderr.String(), gotStatus, gotSpy.Stderr.String())
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// TestNewMainFuncRefusesAMarkerTheProofGlueCannotLift holds a reserved
// csdf_ constant of no construct to exit 2.
func TestNewMainFuncRefusesAMarkerTheProofGlueCannotLift(t *testing.T) {
	// Setup
	pythontest.Require(t)
	stdin := "@startuml\n' CSDF-LANGUAGE isabelle 2\nstate \"a\" as a\na : n ; n\n[*] --> a : csdf_nothing $n'\n@enduml\n"

	// Execute
	exitStatus, spy := run(stdin, []string{"-target", "isabelle", "-o", t.TempDir(), "-prover-module", "csdfbmc.prover_glue isabelle"})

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

// TestNewMainFuncWritesTheSkeletonUnderTheOutDirectory holds a prover's
// target to writing the base theory, the proof glue's DEFS, the obligation
// importing them and the file building them under -o (docs/GLUE_COMMANDS.md,
// Proof definitions), and nothing to standard output.
func TestNewMainFuncWritesTheSkeletonUnderTheOutDirectory(t *testing.T) {
	for prover, files := range map[string][]string{
		"isabelle": {"Csdf_Value.thy", "Livelock_Obligation.thy", "ROOT", "Test_Defs.thy"},
		"lean":     {"CsdfValue.lean", "Livelock_Obligation.lean", "TestDefs.lean", "lakefile.toml"},
	} {
		t.Run(prover, func(t *testing.T) {
			// Setup: the test glue answers defs with gluetest.Defs.
			dir := filepath.Join(t.TempDir(), "obligation")

			// Execute
			exitStatus, spy := run("", []string{"-target", prover, "-o", dir, "-prover", prover + "=" + gluetest.ProofGlue(t, prover), filepath.Join("testdata", "define.puml")})

			// Assert
			if exitStatus != 0 || spy.Stdout.String() != "" {
				t.Fatalf("want exit 0 and nothing written to stdout, got %d (stdout: %s, stderr: %s)", exitStatus, spy.Stdout.String(), spy.Stderr.String())
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, e := range entries {
				got = append(got, e.Name())
			}
			if diff := cmp.Diff(files, got); diff != "" {
				t.Errorf("files (-want +got):\n%s", diff)
			}
			for file, text := range gluetest.Defs(prover) {
				if b, err := os.ReadFile(filepath.Join(dir, file)); err != nil || string(b) != text {
					t.Errorf("want the DEFS %s verbatim, got %q (%v)", file, b, err)
				}
			}
		})
	}
}

func TestNewMainFuncRefusesAProversTargetWithoutAnOutDirectoryOrWithOneNotEmpty(t *testing.T) {
	notEmpty := t.TempDir()
	if err := os.WriteFile(filepath.Join(notEmpty, "kept"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][]string{
		"no -o":           {"-target", "lean"},
		"-o not empty":    {"-target", "isabelle", "-o", notEmpty},
		"-o with ir-json": {"-target", "ir-json", "-o", t.TempDir()},
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := run("", append(args, filepath.Join("testdata", "define.puml")))

			// Assert
			if exitStatus != 1 || spy.Stdout.String() != "" {
				t.Errorf("want exit 1 and nothing written, got %d (stdout: %s, stderr: %s)", exitStatus, spy.Stdout.String(), spy.Stderr.String())
			}
		})
	}
}
