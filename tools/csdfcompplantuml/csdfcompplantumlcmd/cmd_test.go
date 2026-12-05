package csdfcompplantumlcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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
@enduml
`

func TestNewMainFuncComposesATree(t *testing.T) {
	testCases := map[string]struct {
		Args  []string
		Stdin string
	}{
		"a tree file (paths resolved against the directory of the tree file)": {
			Args: []string{"-evaluator-go", "../../../csdf/coreio/testdata/in_out_tree.json"},
		},
		"a tree on standard input (paths resolved against -base)": {
			Args: []string{"-evaluator-go", "-base", "../../../csdf/coreio/testdata", "-"},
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
			// Arrange
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(testCase.Stdin)

			// Act
			exitStatus := cmdFunc(testCase.Args, spy.New())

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

func TestNewMainFuncReportsBrokenTrees(t *testing.T) {
	// Arrange
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(`{"op": "SEQ"}`)

	// Act
	exitStatus := cmdFunc([]string{"-"}, spy.New())

	// Assert
	if exitStatus != 1 {
		t.Errorf("want 1, got %d", exitStatus)
	}
	if !strings.Contains(spy.Stderr.String(), "SEQ") {
		t.Errorf("want an error naming the unknown op, got %q", spy.Stderr.String())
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

func TestNewMainFuncRefusesToComposeWithoutAGlue(t *testing.T) {
	// Arrange
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Act
	exitStatus := cmdFunc([]string{"../../../csdf/coreio/testdata/in_out_tree.json"}, spy.New())

	// Assert
	if exitStatus != 2 || !strings.Contains(spy.Stderr.String(), "rendering") {
		t.Errorf("want 2 naming rendering, got %d: %s", exitStatus, spy.Stderr.String())
	}
}

func TestNewMainFuncWritesTheConstructsOfTheCompositionAsMarkers(t *testing.T) {
	// Arrange
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(`{"op": "HIDE", "channels": ["put"], "proc": {"op": "REFER", "path": "put_go.puml"}}`)

	// Act
	exitStatus := cmdFunc([]string{"-evaluator-go", "-base", "../../csdfhide/csdfhidecmd/testdata", "-"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	for _, want := range []string{"' CSDF-LANGUAGE go 2\n", `csdfbuiltin.Exists("Small", ?k, ?k < 2 && csdfbuiltin.Eq($x', ?k))`} {
		if !strings.Contains(spy.Stdout.String(), want) {
			t.Errorf("want %q in\n%s", want, spy.Stdout.String())
		}
	}
}

// TestNewMainFuncComposesTheTreeOfTheExamples composes the composition tree
// the README shows, so that the example stays one the tool reads.
func TestNewMainFuncComposesTheTreeOfTheExamples(t *testing.T) {
	// Arrange
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Act
	exitStatus := cmdFunc([]string{"-evaluator-module", "csdfbmc.nl_glue en", "../../../examples/csdfparallel/user_vending_machine_tree.json"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("exit status = %d, want 0; stderr:\n%s", exitStatus, spy.Stderr.String())
	}
	if want := `state "(userChoosing, vmWaitingChoosing)"`; !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("stdout lacks %s:\n%s", want, spy.Stdout.String())
	}
}
