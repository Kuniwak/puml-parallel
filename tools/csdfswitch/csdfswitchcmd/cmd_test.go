package csdfswitchcmd

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

// twoGo declares two representations, both recording go.
const twoGo = "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns : m ; N\n"

func TestNewMainFunc(t *testing.T) {
	testCases := map[string]struct {
		Args       []string
		Stdin      string
		WantStatus int
		WantStdout string
		WantStderr string
	}{
		"a diagram in one representation (representative value)": {
			Args:       []string{"-representation", "b"},
			Stdin:      twoGo + "s --> s : e ; $n > 0 && $m > 0 \\n ; $m > 0 && $n > 0\n@enduml\n",
			WantStdout: "@startuml\n\n\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns : m ; N\ns --> s : e ; $m > 0 && $n > 0\n@enduml\n",
		},
		"guards the Go glue splits unlike (representative value)": {
			Args:       []string{"-representation", "b"},
			Stdin:      twoGo + "s --> s : e ; $n > 0 && $m > 0 \\n ; $n > 0 ∧ $m > 0\n@enduml\n",
			WantStatus: 1,
			WantStderr: "the guard has 2 conjuncts in a and 1 in b",
		},
		"an edge missing the representation (representative value)": {
			Args:       []string{"-representation", "b"},
			Stdin:      twoGo + "[*] --> s : $n == 0\n@enduml\n",
			WantStatus: 1,
			WantStderr: "the edge [*] --> s at line 8 writes no clause in the representation b",
		},
		"a representation recording no language": {
			Args:       []string{"-representation", "python"},
			Stdin:      "@startuml\n' CSDF-REPRESENTATIONS ja python\n' CSDF-LANGUAGE python go 2\nstate \"S\" as s\n[*] --> s\n@enduml\n",
			WantStatus: 1,
			WantStderr: "the representation ja records no language",
		},
		"a language no glue given reads": {
			Args:       []string{"-representation", "b"},
			Stdin:      "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b python 2\nstate \"S\" as s\n[*] --> s\n@enduml\n",
			WantStatus: 1,
			WantStderr: "no glue given reads the language python of the representation b",
		},
		"a representation not declared (representative value)": {
			Args:       []string{"-representation", "c"},
			Stdin:      twoGo + "[*] --> s\n@enduml\n",
			WantStatus: 1,
			WantStderr: "the diagram declares no representation c (a, b)",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tc.Stdin))

			// Execute
			exitStatus := cmdFunc(tc.Args, spy.New())

			// Verify
			if (exitStatus == 0) != (tc.WantStatus == 0) {
				t.Fatalf("want status %d, got %d: %s", tc.WantStatus, exitStatus, spy.Stderr.String())
			}
			if tc.WantStatus == 0 {
				if diff := cmp.Diff(tc.WantStdout, spy.Stdout.String()); diff != "" {
					t.Error(diff)
				}
				return
			}
			if !strings.Contains(spy.Stderr.String(), tc.WantStderr) {
				t.Errorf("want stderr containing %q, got %s", tc.WantStderr, spy.Stderr.String())
			}
		})
	}
}

func TestNewMainFuncSplitsTheClausesOfEachRepresentationByItsGlue(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	ja := "sh -c 'cd " + root + " && exec python3 -E -s -B -m csdfbmc.nl_glue ja'"
	source := "@startuml\n' CSDF-REPRESENTATIONS ja go\n' CSDF-LANGUAGE ja ja 2\n' CSDF-LANGUAGE go go 2\nstate \"S\" as s\ns : n ; N\ns : m ; N\n"
	tests := map[string]struct {
		guard      string
		wantStderr string
	}{
		"two conjuncts each":                {guard: "[|$n は 0|] かつ [|$m は 0|] \\n ; $n == 0 && $m == 0"},
		"an unbracketed かつ is one conjunct": {guard: "$n は 0 かつ $m は 0 \\n ; $n == 0 && $m == 0", wantStderr: "the guard has 1 conjuncts in ja and 2 in go"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(source + "s --> s : e ; " + tt.guard + "\n@enduml\n"))

			// Execute
			exitStatus := cmdFunc([]string{"-representation", "go", "-evaluator", ja}, spy.New())

			// Verify
			if tt.wantStderr == "" {
				if exitStatus != 0 {
					t.Errorf("want status 0, got %d: %s", exitStatus, spy.Stderr.String())
				}
				return
			}
			if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), tt.wantStderr) {
				t.Errorf("want stderr containing %q, got %d: %s", tt.wantStderr, exitStatus, spy.Stderr.String())
			}
		})
	}
}
