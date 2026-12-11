package csdftranstablecmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncOK(t *testing.T) {
	type testCase struct {
		Args       []string
		Stdin      string
		GoGlue     bool
		WantStdout string
		WantStderr string
	}

	testCases := map[string]testCase{
		"a file argument, with the defaults": {
			Args: []string{filepath.Join("testdata", "a.puml")},
			WantStdout: "state\tname\tinsert?coin\treset\n" +
				"a\ta\t\"[\"\"$_0 holds only $_1\"\"(coins', coin)] → b\"\t×\n" +
				"b\tb\t×\t→ a\n",
		},
		"-expr-mode logical": {
			Stdin: `@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : insert?coin ; g
note as channels
  channel insert : coin
end note
' CSDF-POST-MODE predicate
@enduml
`,
			Args: []string{"-expr-mode", "logical"},
			WantStdout: "state\tname\tinsert?coin\n" +
				"a\ta\t\"[\"\"g\"\"] → b\n[¬\"\"g\"\"] ×\"\n" +
				"b\tb\t×\n",
		},
		"a post naming a literal": {
			Stdin: `@startuml
' CSDF-LANGUAGE go 2
state "a" as a
state "b" as b
b : n ; Nat
[*] --> a
a --> b : go ; ; csdfbuiltin.Eq($n', csdfbuiltin.Int(1))
' CSDF-POST-MODE predicate
@enduml
`,
			Args:   []string{"-conditions", "enabling"},
			GoGlue: true,
			WantStdout: "state\tname\tgo\n" +
				"a\ta\t→ b\n" +
				"b\tb\t×\n",
		},
		"-conditions enabling leaves out the postconditions nothing reads": {
			Args: []string{"-conditions", "enabling", filepath.Join("testdata", "a.puml")},
			WantStdout: "state\tname\tinsert?coin\treset\n" +
				"a\ta\t→ b\t×\n" +
				"b\tb\t×\t→ a\n",
		},
		"-format json keeps every postcondition by default": {
			Args: []string{"-format", "json", filepath.Join("testdata", "a.puml")},
			WantStdout: `{"columns":[{"kind":"event","event":"insert?coin"},{"kind":"event","event":"reset"}],` +
				`"rows":[` +
				`{"state":"a","name":"a","cells":[[{"result":"goto","state":"b","condition":{"op":"atom","name":"$_0 holds only $_1","quoted":true,"terms":[{"op":"var","name":"coins'"},{"op":"var","name":"coin"}]}}],[{"result":"refuse","condition":{"op":"true"}}]]},` +
				`{"state":"b","name":"b","cells":[[{"result":"refuse","condition":{"op":"true"}}],[{"result":"goto","state":"a","condition":{"op":"true"}}]]}],` +
				`"unreachable":[]}` + "\n",
		},
		"-format json -conditions enabling": {
			Args: []string{"-format", "json", "-conditions", "enabling", filepath.Join("testdata", "a.puml")},
			WantStdout: `{"columns":[{"kind":"event","event":"insert?coin"},{"kind":"event","event":"reset"}],` +
				`"rows":[` +
				`{"state":"a","name":"a","cells":[[{"result":"goto","state":"b","condition":{"op":"true"}}],[{"result":"refuse","condition":{"op":"true"}}]]},` +
				`{"state":"b","name":"b","cells":[[{"result":"refuse","condition":{"op":"true"}}],[{"result":"goto","state":"a","condition":{"op":"true"}}]]}],` +
				`"unreachable":[]}` + "\n",
		},
		"the ID of an unreachable state is written to standard error": {
			Stdin: `@startuml
state "S0" as s0
state "Z" as z
[*] --> s0
' CSDF-POST-MODE predicate
@enduml
`,
			WantStdout: "state\tname\n" +
				"s0\tS0\n",
			WantStderr: "warning: unreachable states have no row: z\n",
		},
		"-v (representative value)": {
			Args:       []string{"-v"},
			WantStdout: version.Version + "\n",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))
			spy.Env = gluetest.EnvIfGlue(testCase.GoGlue, glueEnv)

			// Act
			exitStatus := cmdFunc(testCase.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Errorf("want 0, got %d", exitStatus)
			}
			if got := spy.Stdout.String(); got != testCase.WantStdout {
				t.Error(cmp.Diff(testCase.WantStdout, got))
			}
			if got := spy.Stderr.String(); got != testCase.WantStderr {
				t.Error(cmp.Diff(testCase.WantStderr, got))
			}
		})
	}
}

func TestNewMainFuncNG(t *testing.T) {
	type testCase struct {
		Stdin      string
		Args       []string
		WantStderr string
	}

	testCases := map[string]testCase{
		"a reachable tau cycle": {
			Stdin: `@startuml
state "A" as A
state "B" as B
[*] --> A
A --> B : tau
B --> A : tau
' CSDF-POST-MODE predicate
@enduml
`,
			WantStderr: "the states A, B are on a reachable tau cycle",
		},
		"an undeclared state": {
			Stdin: `@startuml
state "A" as A
[*] --> A
A --> B : a
' CSDF-POST-MODE predicate
@enduml
`,
			WantStderr: "no state B, which the edge on a names",
		},
		"a parse error": {
			Stdin:      "not a diagram\n",
			WantStderr: "Error: ",
		},
		// A global diagram's edges are not the whole of its behaviour, so every
		// tool but csdfpromote has to refuse one.
		"a global diagram": {
			Args:       []string{"../../../examples/csdfpromote/RECEIPTS.puml"},
			WantStderr: "expand it first: csdfpromote x.puml",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Act
			exitStatus := cmdFunc(testCase.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != 1 {
				t.Errorf("want 1, got %d", exitStatus)
			}
			if !strings.Contains(spy.Stderr.String(), testCase.WantStderr) {
				t.Errorf("want %q on stderr, got %q", testCase.WantStderr, spy.Stderr.String())
			}
			if spy.Stdout.String() != "" {
				t.Errorf("want nothing on stdout, got %q", spy.Stdout.String())
			}
		})
	}
}
