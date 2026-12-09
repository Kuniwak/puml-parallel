package csdfcompplantumlcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// composedBody is everything after the @startuml line, whose diagram name
// records the command that generated the composition and so varies per case.
const composedBody = `' CSDF-LANGUAGE go 2
state "(s0, s0)" as s0_s0
state "(s1, s0)" as s1_s0
state "(s2, s1)" as s2_s1
state "(s2, s2)" as s2_s2
[*] --> s0_s0
s0_s0 --> s1_s0 : in
s1_s0 --> s2_s1 : tau
s2_s1 --> s2_s2 : out
' CSDF-POST-MODE predicate
@enduml
`

func TestNewMainFuncComposesATree(t *testing.T) {
	testCases := map[string]struct {
		Args  []string
		Stdin string
	}{
		"a tree file (paths resolved against the directory of the tree file)": {
			Args: []string{"-evaluator", "go=csdfglue-go", "../../../csdf/coreio/testdata/in_out_tree.json"},
		},
		"a tree on standard input (paths resolved against -base)": {
			Args: []string{"-evaluator", "go=csdfglue-go", "-base", "../../../csdf/coreio/testdata", "-"},
			Stdin: `{
				"op": "HIDE",
				"proc": {
					"op": "INTERFACE_PARALLEL",
					"sync": ["sync"],
					"procs": [
						{"op": "REFER", "path": "in.puml"},
						{"op": "REFER", "path": "out.puml"}
					]
				},
				"channels": ["sync"]
			}`,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			gluetest.RequireBuilt(t, goGlueEnv)
			spy.Env = goGlueEnv
			spy.Stdin = strings.NewReader(testCase.Stdin)

			// Execute
			exitStatus := cmdFunc(testCase.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Errorf("want 0, got %d", exitStatus)
			}
			want := "@startuml " + tools.GeneratedBy("csdfcompplantuml", testCase.Args) + "\n" + composedBody
			if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncVersion(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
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

// A tree the tool cannot compose is refused, its standard error naming why.
func TestNewMainFuncRefusesATreeItCannotCompose(t *testing.T) {
	testCases := map[string]struct {
		Args       []string
		Stdin      string
		WantExit   int
		WantStderr string
	}{
		"a broken tree, naming the unknown op (representative value)": {
			Args: []string{"-"}, Stdin: `{"op": "SEQ"}`, WantExit: 1, WantStderr: "SEQ",
		},
		"no glue, saying none is given (representative value)": {
			Args: []string{"../../../csdf/coreio/testdata/in_out_tree.json"}, WantExit: 2, WantStderr: "not one glue is given",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(tc.Stdin)

			// Execute
			exitStatus := cmdFunc(tc.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != tc.WantExit || !strings.Contains(spy.Stderr.String(), tc.WantStderr) {
				t.Errorf("want %d naming %q, got %d: %s", tc.WantExit, tc.WantStderr, exitStatus, spy.Stderr.String())
			}
		})
	}
}

// A composition is written through the glue given, each of wantIn in what
// it prints: the constructs as the glue's markers, and the tree the README
// shows, so that the example stays one the tool reads.
func TestNewMainFuncWritesTheCompositionThroughTheGlue(t *testing.T) {
	testCases := map[string]struct {
		Args   []string
		Stdin  string
		WantIn []string
	}{
		"the constructs of the composition as the Go glue's markers (representative value)": {
			Args:   []string{"-base", "../../csdfhide/csdfhidecmd/testdata", "-"},
			Stdin:  `{"op": "HIDE", "channels": ["put"], "proc": {"op": "REFER", "path": "put_go.puml"}}`,
			WantIn: []string{"' CSDF-LANGUAGE go 2\n", `csdfbuiltin.Exists("Small", ?k, ?k < 2 && csdfbuiltin.Eq($x', ?k))`},
		},
		"the tree of the examples (representative value)": {
			Args:   []string{"-evaluator-module", "csdfbmc.nl_glue en", "../../../examples/csdfparallel/user_vending_machine_tree.json"},
			WantIn: []string{`state "(userChoosing, vmWaitingChoosing)"`},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			gluetest.RequireBuilt(t, goGlueEnv)
			spy.Env = goGlueEnv
			spy.Stdin = strings.NewReader(tc.Stdin)

			// Execute
			exitStatus := cmdFunc(tc.Args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
			}
			for _, want := range tc.WantIn {
				if !strings.Contains(spy.Stdout.String(), want) {
					t.Errorf("want %q in\n%s", want, spy.Stdout.String())
				}
			}
		})
	}
}
