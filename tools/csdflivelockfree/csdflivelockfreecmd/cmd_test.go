package csdflivelockfreecmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/version"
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
			Args: []string{"../../../examples/valid/user.puml"},
			Want: false,
		},
		"a tau self-loop whose guard is false is still a candidate, and exits 0": {
			Stdin: "@startuml\nstate \"a\" as a\na : n ; n\n[*] --> a : @eq(n', n')\na --> a : tau ; @ne(n, n) ; @eq(n', n)\n@enduml\n",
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
			if exitStatus != 0 || spy.Stderr.String() != "" {
				t.Fatalf("exit %d, stderr %q; want 0 and nothing", exitStatus, spy.Stderr.String())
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

// defineGlue is the command line of the test proof glue reading language.
func defineGlue(t *testing.T, language string) string {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	return "python3 -E -s -B " + filepath.Join("..", "..", "..", "csdf", "glue", "testdata", "define_glue.py") + " " + language
}

// TestNewMainFuncDefinesWhatTheProofGlueDefines holds -prover to writing
// the definition the glue gives in place of each declaration, and to
// keeping the constant the glue answers null for.
func TestNewMainFuncDefinesWhatTheProofGlueDefines(t *testing.T) {
	type testCase struct {
		Want []string
	}
	testCases := map[string]testCase{
		"isabelle": {Want: []string{
			"\n\ndefinition atom__u24u__0_u20u_u3eu_u20u0 :: \"val \\<Rightarrow> bool\"\n  where \"atom__u24u__0_u20u_u3eu_u20u0 p1 \\<equiv> p1 > 0\"\n\n",
			"(* TODO(csdf): not formalised; this predicate is uninterpreted. *)\n(* next *)\nconsts fn_next :: \"val \\<Rightarrow> val\"\n\n",
			"\n\ndefinition type_Nat :: \"val \\<Rightarrow> bool\"\n  where \"type_Nat p1 \\<equiv> True\"\n\n",
		}},
		"lean": {Want: []string{
			"\n\ndef atom__u24u__0_u20u_u3eu_u20u0 (p1 : Val) : Prop := p1 > 0\n\n",
			"-- TODO(csdf): not formalised; this predicate is uninterpreted.\n-- next\nopaque fn_next : Val → Val\n\n",
			"\n\ndef type_Nat (p1 : Val) : Prop := True\n\n",
		}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := run("", []string{"-target", name, "-prover", defineGlue(t, name), filepath.Join("testdata", "define.puml")})

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
			}
			for _, want := range tc.Want {
				if !strings.Contains(spy.Stdout.String(), want) {
					t.Errorf("want %q in\n%s", want, spy.Stdout.String())
				}
			}
		})
	}
}

func TestNewMainFuncKeepsTheConstantsOfAGlueNotSupportingDefine(t *testing.T) {
	// Setup
	glue := `sh -c 'read line; echo "{\"language\": \"isabelle\", \"protocol\": 3}"; cat > /dev/null'`
	path := filepath.Join("testdata", "define.puml")
	_, plain := run("", []string{"-target", "isabelle", path})

	// Execute
	exitStatus, spy := run("", []string{"-target", "isabelle", "-prover", glue, path})

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exitStatus, spy.Stderr.String())
	}
	if diff := cmp.Diff(plain.Stdout.String(), spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncRefusesAProverItCannotUse(t *testing.T) {
	type testCase struct {
		Args     []string
		WantSaid string
	}
	path := filepath.Join("testdata", "define.puml")
	testCases := map[string]testCase{
		"a glue of another prover": {
			Args:     []string{"-target", "lean", "-prover", defineGlue(t, "isabelle"), path},
			WantSaid: "this glue reads isabelle, not lean",
		},
		"the target ir-json": {
			Args:     []string{"-prover", "true", path},
			WantSaid: "need -target isabelle or lean",
		},
		"both forms of a glue": {
			Args:     []string{"-target", "lean", "-prover", "true", "-prover-module", "m", path},
			WantSaid: "not both",
		},
		"a glue that ends at once": {
			Args:     []string{"-target", "lean", "-prover", "sh -c 'exit 0'", path},
			WantSaid: "the glue ended without answering",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := run("", tc.Args)

			// Assert
			if exitStatus == 0 {
				t.Errorf("want a failure, got 0")
			}
			if spy.Stdout.String() != "" {
				t.Errorf("want nothing written, got %q", spy.Stdout.String())
			}
			if !strings.Contains(spy.Stderr.String(), tc.WantSaid) {
				t.Errorf("want %q said, got %q", tc.WantSaid, spy.Stderr.String())
			}
		})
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
