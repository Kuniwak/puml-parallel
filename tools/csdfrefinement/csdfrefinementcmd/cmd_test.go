package csdfrefinementcmd

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	toolsgluetest "github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/obligationtest"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// formula is the file of testdata/formula named file: a diagram, or the
// obligations expected of a pair of them under refinement/.
func formula(file string) string {
	return filepath.Join("..", "..", "..", "csdf", "obligationir", "testdata", "formula", file)
}

// runOut runs the command as obligationtest.Run does, in glueEnv, its obligation
// isabelle.RefinementTheory.
func runOut(t *testing.T, stdin string, tg target.Name, args []string) (int, *cli.ProcInoutSpy, string) {
	t.Helper()
	return obligationtest.Run(t, tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), glueEnv, stdin, tg, isabelle.RefinementTheory, args)
}

// TestNewMainFuncCompilesToTheTarget holds -m and -target to the obligation
// expected of the pair, the abstract diagram first.
func TestNewMainFuncCompilesToTheTarget(t *testing.T) {
	type testCase struct {
		Target target.Name
		Args   []string
		Stdin  string
		Want   string
	}

	testCases := map[string]testCase{
		"traces, as JSON": {
			Target: target.NameIRJSON,
			Args:   []string{"-m", "t", formula("counter.puml"), formula("countdown.puml")},
			Want:   "refinement/counter_countdown.t.json",
		},
		"stable failures, for Isabelle": {
			Target: target.NameIsabelle,
			Args:   []string{"-m", "f", formula("counter.puml"), formula("counter.puml")},
			Want:   "refinement/counter_counter.f.thy",
		},
		"failures-divergences, for Lean, the impl from standard input": {
			Target: target.NameLean,
			Args:   []string{"-evaluator", toolsgluetest.Evaluator(glueEnv, "ja"), "-m", "fd", formula("map_ja.puml"), "-"},
			Stdin:  mustRead(formula("countdown.puml")),
			Want:   "refinement/map_countdown.fd.lean",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			want := mustRead(formula(tc.Want))

			// Execute
			exitStatus, spy, got := runOut(t, tc.Stdin, tc.Target, tc.Args)

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// prover is the diagram of testdata/formula named name written in the
// prover's language, beside csdflivelockfree's tests.
func prover(name, language string) string {
	return filepath.Join("..", "..", "csdflivelockfree", "csdflivelockfreecmd", "testdata", "prover", name+"_"+language+".puml")
}

// TestNewMainFuncReadsTheProversMarkersAsTheBuiltins holds a pair whose
// spec, impl or both are written in a prover's language to the obligation
// of the pair written with the @ builtins (docs/NO_BUILTIN_SYNTAX.md, Proof
// glues).
func TestNewMainFuncReadsTheProversMarkersAsTheBuiltins(t *testing.T) {
	type testCase struct {
		Prover     string
		Spec, Impl string
		// Marked are the arguments naming the spec and the impl as given,
		// some in the prover's markers, and Unmarked the plain diagrams
		// among them, whose glue is named.
		Marked   []string
		Unmarked []string
	}
	testCases := map[string]testCase{
		"both marked, in Isabelle": {Prover: "isabelle", Spec: "map", Impl: "builtins", Marked: []string{prover("map", "isabelle"), prover("builtins", "isabelle")}},
		"both marked, in Lean":     {Prover: "lean", Spec: "literals", Impl: "builtins", Marked: []string{prover("literals", "lean"), prover("builtins", "lean")}},
		"only the spec marked":     {Prover: "isabelle", Spec: "literals", Impl: "builtins", Marked: []string{prover("literals", "isabelle"), formula(plain["builtins"])}, Unmarked: []string{"builtins"}},
		"only the impl marked":     {Prover: "lean", Spec: "builtins", Impl: "map", Marked: []string{formula(plain["builtins"]), prover("map", "lean")}, Unmarked: []string{"builtins"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: the plain diagrams read through glues of Python.
			pythontest.Require(t)
			args := append([]string{"-m", "fd"}, obligationtest.ProverGlue(t, tc.Prover)...)

			// Execute
			wantStatus, wantSpy, want := runOut(t, "", target.Name(tc.Prover), slices.Concat(args, glueOf(tc.Spec, tc.Impl), []string{formula(plain[tc.Spec]), formula(plain[tc.Impl])}))
			gotStatus, gotSpy, got := runOut(t, "", target.Name(tc.Prover), slices.Concat(args, glueOf(tc.Unmarked...), tc.Marked))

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

func TestNewMainFuncRefusesAChannelOfTwoArities(t *testing.T) {
	// Setup: inc carries one field in the spec and none in the impl.
	impl := "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : inc\n' CSDF-POST-MODE predicate\n@enduml\n"

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), glueEnv, impl, []string{"-m", "t", formula("counter.puml"), "-"}...)

	// Assert
	if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), "the channel inc has") {
		t.Errorf("exit %d, stderr %q; want the channel refused", exitStatus, spy.Stderr.String())
	}
}

// plain is each diagram of the formula test data written with the markers
// of the glue of its atoms' language.
var plain = map[string]string{"builtins": "builtins.puml", "map": "map_ja.puml", "literals": "literals_python.puml"}

// glueOf are the arguments naming the glue the plain diagrams of names read
// through, none for the Go glue's, found on the PATH of glueEnv; at most
// one language other than go.
func glueOf(names ...string) []string {
	for _, n := range names {
		switch n {
		case "map":
			return []string{"-evaluator", toolsgluetest.Evaluator(glueEnv, "ja")}
		case "literals":
			return []string{"-evaluator", toolsgluetest.Evaluator(glueEnv, "python")}
		}
	}
	return nil
}

func mustRead(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// TestNewMainFuncDefinesWhatTheProofGlueDefines holds -prover to writing
// the definition the glue gives in place of the declaration.
func TestNewMainFuncDefinesWhatTheProofGlueDefines(t *testing.T) {
	// Execute
	exitStatus, spy, got := runOut(t, "", target.NameLean, []string{"-evaluator", toolsgluetest.Evaluator(glueEnv, "ja"), "-m", "t", "-prover", "lean" + "=" + gluetest.ProofGlue(t, "lean"), formula("map_ja.puml"), formula("map_ja.puml")})

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	want := "\ndef csdf_atom__u24u__0_u20u_u306fu_u53e4u_u3044u (p1 : Val) : Prop := p1 は古い\n"
	if !strings.Contains(got, want) {
		t.Errorf("want %q in\n%s", want, got)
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

// command is the command under test.
func command() cli.CommandFunc { return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()) }

func TestNewMainFuncWritesTheRefinementOverTheProofModelGivenAProofGlueAndNoTarget(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "obligation")
	checks := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(checks, []byte(`{"csdf-checks": 2, "types": {"Count": "CountValues"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	counter := filepath.Join("..", "..", "toolobligation", "testdata", "counter_isabelle.puml")
	args := slices.Concat([]string{"-m", "fd"}, obligationtest.ProverGlue(t, "isabelle"), []string{"-checks", checks, "-o", dir, counter, counter})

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
	for _, want := range []string{
		"theorem refines_f: \"csdf_failures_refine Spec.csdf_init Spec.csdf_trans Spec.csdf_ends Impl.csdf_init Impl.csdf_trans Impl.csdf_ends\"",
		"theorem spec_livelock_free:",
		"theorem impl_livelock_free:",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the obligation lacks %q:\n%s", want, got)
		}
	}
	for _, model := range []string{"Csdf_Spec.thy", "Csdf_Impl.thy"} {
		if _, err := os.Stat(filepath.Join(dir, model)); err != nil {
			t.Errorf("no model %s: %v", model, err)
		}
	}
}
