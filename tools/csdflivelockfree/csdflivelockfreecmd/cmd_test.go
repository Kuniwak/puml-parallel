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
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	toolsgluetest "github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/obligationtest"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// formula is the diagram of testdata/formula named file, whose expected
// obligations are beside it.
func formula(file string) string {
	return filepath.Join("..", "..", "..", "csdf", "obligationir", "testdata", "formula", file)
}

// runOut runs the command as obligationtest.Run does, in glueEnv, its obligation
// isabelle.LivelockTheory.
func runOut(t *testing.T, stdin string, tg target.Name, args []string) (int, *cli.ProcInoutSpy, string) {
	t.Helper()
	return obligationtest.Run(t, tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), glueEnv, stdin, tg, isabelle.LivelockTheory, args)
}

func TestNewMainFuncTellsAStructuralCandidate(t *testing.T) {
	type testCase struct {
		Args  []string
		Stdin string
		// Glue says whether the case runs a glue, the diagram recording
		// a language.
		Glue bool
		Want bool
	}

	testCases := map[string]testCase{
		"a tau edge on no cycle is structurally free": {
			Args: []string{filepath.Join("testdata", "free.puml")},
			Want: true,
		},
		"a reachable tau self-loop is a candidate": {
			Args: []string{"../../../examples/csdfparallel/user.puml"},
			Glue: true,
			Want: false,
		},
		"a tau self-loop whose guard is false is still a candidate, and exits 0": {
			Stdin: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"a\" as a\na : n ; n\n[*] --> a : csdfbuiltin.Eq($n', $n')\na --> a : tau ; csdfbuiltin.Ne($n, $n) ; csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
			Glue:  true,
			Want:  false,
		},
		"standard input is a file": {
			Stdin: "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\ns0 --> s1 : a\n' CSDF-POST-MODE predicate\n@enduml\n",
			Want:  true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := cli.RunSpied(t.Context(), command(), toolsgluetest.EnvIfGlue(tc.Glue, glueEnv), tc.Stdin, tc.Args...)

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
	for name, file := range map[target.Name]string{target.NameIRJSON: "countdown.json", target.NameIsabelle: "countdown.thy", target.NameLean: "countdown.lean"} {
		t.Run(string(name), func(t *testing.T) {
			// Setup
			want, err := os.ReadFile(formula(file))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			exitStatus, spy, got := runOut(t, "", name, []string{formula("countdown.puml")})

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
	exitStatus, spy, got := runOut(t, "", target.NameIsabelle, []string{"-prover", "isabelle" + "=" + gluetest.ProofGlue(t, "isabelle"), filepath.Join("testdata", "define.puml")})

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
	exitStatus, spy, got := runOut(t, "", target.NameLean, []string{"-checks", filepath.Join("testdata", "define_checks.json"), filepath.Join("testdata", "define.puml")})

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
		Glue   []string // the arguments naming that glue, none for the Go glue on the PATH of glueEnv
		Marked string
	}
	ja := []string{"-evaluator", toolsgluetest.Evaluator(glueEnv, "ja")}
	python := []string{"-evaluator", toolsgluetest.Evaluator(glueEnv, "python")}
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
			if tc.Glue != nil {
				pythontest.Require(t)
			}
			args := obligationtest.ProverGlue(t, tc.Prover)

			// Execute
			wantStatus, wantSpy, want := runOut(t, "", target.Name(tc.Prover), slices.Concat(args, tc.Glue, []string{tc.Plain}))
			gotStatus, gotSpy, got := runOut(t, "", target.Name(tc.Prover), slices.Concat(args, []string{tc.Marked}))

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
	stdin := "@startuml\n' CSDF-LANGUAGE isabelle 2\nstate \"a\" as a\na : n ; n\n[*] --> a : csdf_nothing $n'\n' CSDF-POST-MODE predicate\n@enduml\n"
	args := append([]string{"-target", "isabelle", "-o", t.TempDir()}, obligationtest.ProverGlue(t, "isabelle")...)

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, stdin, args...)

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
	exitStatus := cmdFunc([]string{"-v"}, spy.New(t.Context()))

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
		"isabelle": {"CsdfDefs.thy", "Csdf_Value.thy", "Livelock_Obligation.thy", "ROOT"},
		"lean":     {"CsdfDefs.lean", "CsdfValue.lean", "Livelock_Obligation.lean", "lakefile.toml"},
	} {
		t.Run(prover, func(t *testing.T) {
			// Setup: the test glue answers defs with gluetest.Defs.
			dir := filepath.Join(t.TempDir(), "obligation")

			// Execute
			exitStatus, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", []string{"-target", prover, "-o", dir, "-prover", prover + "=" + gluetest.ProofGlue(t, prover), filepath.Join("testdata", "define.puml")}...)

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
	// Setup: a directory holding a file, and the cases.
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
			exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", append(args, filepath.Join("testdata", "define.puml"))...)

			// Assert
			if exitStatus != 1 || spy.Stdout.String() != "" {
				t.Errorf("want exit 1 and nothing written, got %d (stdout: %s, stderr: %s)", exitStatus, spy.Stdout.String(), spy.Stderr.String())
			}
		})
	}
}

// command is the command under test.
func command() cli.CommandFunc { return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()) }

func TestNewMainFuncWritesTheObligationOverTheProofModelGivenAProofGlueAndNoTarget(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "obligation")
	checks := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(checks, []byte(`{"csdf-checks": 2, "types": {"Count": "CountValues"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	args := slices.Concat(obligationtest.ProverGlue(t, "isabelle"), []string{"-checks", checks, "-o", dir, filepath.Join("..", "..", "toolobligation", "testdata", "counter_isabelle.puml")})

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", args...)

	// Assert
	if exitStatus != 0 {
		t.Fatalf("exit %d: %s", exitStatus, spy.Stderr.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, "Csdf_Obligation.thy"))
	if err != nil {
		t.Fatal(err)
	}
	if want := `theorem livelock_free: "csdf_livelock_free csdf_init csdf_trans"`; !strings.Contains(string(got), want) {
		t.Errorf("the obligation lacks %q:\n%s", want, got)
	}
}

func TestNewParseOptionsFuncRefusesAnObligationOverTheProofModelWithoutChecksData(t *testing.T) {
	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-prover", "isabelle=g", "-o", "d", "a.puml")

	// Assert
	if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), "-checks FILE") {
		t.Errorf("exit %d, stderr %q; want a refusal naming -checks FILE", exitStatus, spy.Stderr.String())
	}
}
