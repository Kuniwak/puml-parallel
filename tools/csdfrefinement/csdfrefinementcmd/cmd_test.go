package csdfrefinementcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/cli"
	"github.com/Kuniwak/puml-parallel/v13/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/version"
	"github.com/google/go-cmp/cmp"
)

// formula is the file of testdata/formula named file: a diagram, or the
// obligations expected of a pair of them under refinement/.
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

// TestNewMainFuncCompilesToTheTarget holds -m and -target to the obligation
// expected of the pair, the abstract diagram first.
func TestNewMainFuncCompilesToTheTarget(t *testing.T) {
	type testCase struct {
		Args  []string
		Stdin string
		Want  string
	}

	testCases := map[string]testCase{
		"traces, as JSON": {
			Args: []string{"-m", "t", formula("counter.puml"), formula("countdown.puml")},
			Want: "refinement/counter_countdown.t.json",
		},
		"stable failures, for Isabelle": {
			Args: []string{"-m", "f", "-target", "isabelle", formula("counter.puml"), formula("counter.puml")},
			Want: "refinement/counter_counter.f.thy",
		},
		"failures-divergences, for Lean, the impl from standard input": {
			Args:  []string{"-m", "fd", "-target", "lean", formula("map.puml"), "-"},
			Stdin: mustRead(formula("countdown.puml")),
			Want:  "refinement/map_countdown.fd.lean",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			want := mustRead(formula(tc.Want))

			// Execute
			exitStatus, spy := run(tc.Stdin, tc.Args)

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
			}
			if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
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
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	type testCase struct {
		Prover     string
		Spec, Impl string
		MarkedSpec bool
		MarkedImpl bool
	}
	testCases := map[string]testCase{
		"both marked, in Isabelle": {Prover: "isabelle", Spec: "map", Impl: "builtins", MarkedSpec: true, MarkedImpl: true},
		"both marked, in Lean":     {Prover: "lean", Spec: "map", Impl: "literals", MarkedSpec: true, MarkedImpl: true},
		"only the spec marked":     {Prover: "isabelle", Spec: "literals", Impl: "map", MarkedSpec: true},
		"only the impl marked":     {Prover: "lean", Spec: "builtins", Impl: "map", MarkedImpl: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			args := []string{"-m", "fd", "-target", tc.Prover, "-prover-module", "csdfbmc.prover_glue " + tc.Prover}
			spec, impl := formula(tc.Spec+".puml"), formula(tc.Impl+".puml")
			if tc.MarkedSpec {
				spec = prover(tc.Spec, tc.Prover)
			}
			if tc.MarkedImpl {
				impl = prover(tc.Impl, tc.Prover)
			}

			// Execute
			wantStatus, wantSpy := run("", append(args, formula(tc.Spec+".puml"), formula(tc.Impl+".puml")))
			gotStatus, gotSpy := run("", append(args, spec, impl))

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

func TestNewMainFuncRefusesAChannelOfTwoArities(t *testing.T) {
	// Setup: inc carries one field in the spec and none in the impl.
	impl := "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : inc\n@enduml\n"

	// Execute
	exitStatus, spy := run(impl, []string{"-m", "t", formula("counter.puml"), "-"})

	// Assert
	if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), "the channel inc has") {
		t.Errorf("exit %d, stderr %q; want the channel refused", exitStatus, spy.Stderr.String())
	}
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
	exitStatus, spy := run("", []string{"-m", "t", "-target", "lean", "-prover", gluetest.ProofGlue(t, "lean"), formula("map.puml"), formula("map.puml")})

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	want := "\ndef atom__u24u__0_u20u_u306fu_u53e4u_u3044u (p1 : Val) : Prop := p1 は古い\n"
	if !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("want %q in\n%s", want, spy.Stdout.String())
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
