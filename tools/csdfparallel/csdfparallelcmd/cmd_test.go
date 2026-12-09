package csdfparallelcmd

import (
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// recorded is the file at path, which a test compares untitled.
func recorded(t *testing.T, path string) string {
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(bs)
}

func TestNewMainFuncCompose(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "two diagrams synchronised on a channel",
			args: []string{"-evaluator", "go=csdfglue-go", "-sync", "sync", "../../../csdf/coreio/testdata/in.puml", "../../../csdf/coreio/testdata/out.puml"},
			want: `@startuml
' CSDF-LANGUAGE go 2
state "(s0, s0)" as s0_s0
state "(s1, s0)" as s1_s0
state "(s2, s1)" as s2_s1
state "(s2, s2)" as s2_s2
[*] --> s0_s0
s0_s0 --> s1_s0 : in
s1_s0 --> s2_s1 : sync
s2_s1 --> s2_s2 : out
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			// A diagram whose clauses hold ∃, as csdfhide prints them.
			name: "what csdfhide printed",
			args: []string{"testdata/hidden.puml", "testdata/other.puml"},
			want: `@startuml
' CSDF-LANGUAGE go 2
state "(a, b)" as a_b
a_b : x ; x
[*] --> a_b : $x' == 0
a_b --> a_b : go ; ; csdfbuiltin.Eq($x', $x)
a_b --> a_b : tau ; csdfbuiltin.Exists("y", ?y, ?y < 2) ; csdfbuiltin.Exists("y", ?y, ?y < 2 && $x' == ?y)
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "an input function, its marker written in the guard",
			args: []string{"testdata/inputs.puml", "testdata/other.puml"},
			want: `@startuml
' CSDF-LANGUAGE go 2
state "(a, b)" as a_b
a_b : n ; N
[*] --> a_b : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
a_b --> a_b : go ; ; csdfbuiltin.Eq($n', $n)
a_b --> a_b : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job)) ; csdfbuiltin.Eq($n', $job)
note as channels
  channel start : Job
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "the vending machine and its user, as examples/csdfparallel records them",
			args: []string{"-evaluator-module", "csdfbmc.nl_glue en", "-sync", "insert;showAvailable;showPurchasable;choose;drop",
				"../../../examples/csdfparallel/user.puml", "../../../examples/csdfparallel/vending_machine.puml"},
			want: tools.Untitled(recorded(t, "../../../examples/csdfparallel/user_vending_machine.puml")),
		},
		{
			name: "the MCP client and server, as examples/csdfparallel records them",
			args: []string{"-evaluator-module", "csdfbmc.nl_glue en", "-sync", "start;initializeReq;initializeRes;initialized;toolsListReq;toolsListRes;toolsCallReq;toolsCallRes",
				"../../../examples/csdfparallel/client.puml", "../../../examples/csdfparallel/server.puml"},
			want: tools.Untitled(recorded(t, "../../../examples/csdfparallel/client_server.puml")),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = gluetest.GoGlueEnv(t)

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Fatalf("want 0, got %d", exitStatus)
			}
			if diff := cmp.Diff(c.want, tools.Untitled(spy.Stdout.String())); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefusesAnInputFunctionOnAFieldTheOtherSideSends(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Env = gluetest.GoGlueEnv(t)

	// Execute
	exitStatus := cmdFunc([]string{"-sync", "start", "testdata/inputs.puml", "testdata/sender.puml"}, spy.New(t.Context()))

	// Assert
	want := "start!m: the input function Jobs gives the field m of the channel start, which another process sends; an input function gives only an input from the environment"
	if exitStatus != 2 || !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("exit %d, stderr %q; want 2 and %q", exitStatus, spy.Stderr.String(), want)
	}
	if spy.Stdout.Len() != 0 {
		t.Errorf("want no output, got %q", spy.Stdout.String())
	}
}

func TestNewMainFuncTitlesTheDiagramWithItsCommandLine(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Env = gluetest.GoGlueEnv(t)
	want := "@startuml auto-generated-by: csdfparallel -evaluator go=csdfglue-go -sync sync ../../../csdf/coreio/testdata/in.puml ../../../csdf/coreio/testdata/out.puml\n"

	// Execute
	cmdFunc([]string{"-evaluator", "go=csdfglue-go", "-sync", "sync", "../../../csdf/coreio/testdata/in.puml", "../../../csdf/coreio/testdata/out.puml"}, spy.New(t.Context()))

	// Assert
	if !strings.HasPrefix(spy.Stdout.String(), want) {
		t.Errorf("want %q first, got %q", want, spy.Stdout.String())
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

func TestNewMainFuncGivenAGlueWritesMarkersOfIt(t *testing.T) {
	cases := map[string]struct {
		args     []string
		want     []string
		wantNone []string
	}{
		"∃ and a builtin": {
			args:     []string{"testdata/hidden_go.puml", "testdata/other.puml"},
			want:     []string{"' CSDF-LANGUAGE go 2\n", `csdfbuiltin.Exists("Small", `, `csdfbuiltin.Eq($x', csdfbuiltin.Int(0))`},
			wantNone: []string{"@exists", "@eq"},
		},
		"an input function": {
			args:     []string{"testdata/inputs.puml", "testdata/other.puml"},
			want:     []string{"' CSDF-LANGUAGE go 2\n", "' CSDF-POST-MODE predicate\n", `csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job))`},
			wantNone: []string{"@inputs", "@eq"},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = gluetest.GoGlueEnv(t)

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
			}
			out := spy.Stdout.String()
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("want %q in\n%s", w, out)
				}
			}
			for _, w := range c.wantNone {
				if strings.Contains(out, w) {
					t.Errorf("want no %q in\n%s", w, out)
				}
			}
		})
	}
}

func TestNewMainFuncGivenAGlueOfTheProtocolWritesMarkersOfIt(t *testing.T) {
	for _, glue := range gluetest.PythonGlues("../../..") {
		t.Run(glue.Name, func(t *testing.T) {
			// Setup
			glue.Require(t)
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()

			// Execute
			exitStatus := cmdFunc(append(glue.Args, "testdata/hidden_python.puml", "testdata/other.puml"), spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
			}
			out := spy.Stdout.String()
			for _, w := range []string{"' CSDF-LANGUAGE python 2\n", `csdfbuiltin.exists("Small", `, `csdfbuiltin.eq($x', 0)`, `csdfbuiltin.eq($x', $x)`} {
				if !strings.Contains(out, w) {
					t.Errorf("want %q in\n%s", w, out)
				}
			}
			if strings.Contains(out, "@eq") || strings.Contains(out, "@exists") {
				t.Errorf("want no builtin in\n%s", out)
			}
		})
	}
}

func TestNewMainFuncRefusesAGlueProvidingNoRendering(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	glue := `sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"python\"}"; cat > /dev/null'`

	// Execute
	exitStatus := cmdFunc([]string{"-evaluator", "python=" + glue, "testdata/hidden_python.puml"}, spy.New(t.Context()))

	// Assert
	if exitStatus != 2 {
		t.Errorf("want 2, got %d", exitStatus)
	}
	if want := "the python glue does not provide rendering"; !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("want %q in %q", want, spy.Stderr.String())
	}
}

func TestNewMainFuncGivenAGlueReadsMarkersAsTheBuiltinsTheySpell(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	fromMarkers, fromBuiltins := cli.SpyProcInout(), cli.SpyProcInout()
	fromMarkers.Env = gluetest.GoGlueEnv(t)
	fromBuiltins.Env = gluetest.GoGlueEnv(t)

	// Execute
	markersExit := cmdFunc([]string{"testdata/marked.puml", "testdata/other.puml"}, fromMarkers.New(t.Context()))
	builtinsExit := cmdFunc([]string{"testdata/hidden_go.puml", "testdata/other.puml"}, fromBuiltins.New(t.Context()))

	// Assert
	if markersExit != 0 || builtinsExit != 0 {
		t.Fatalf("want 0 and 0, got %d and %d: %s%s", markersExit, builtinsExit, fromMarkers.Stderr.String(), fromBuiltins.Stderr.String())
	}
	if diff := cmp.Diff(tools.Untitled(fromBuiltins.Stdout.String()), tools.Untitled(fromMarkers.Stdout.String())); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncRefusesAnOperandOfAnotherLanguage(t *testing.T) {
	cases := map[string]struct {
		args []string
		said string
	}{
		"given another glue": {[]string{"-evaluator-go", "testdata/python.puml", "testdata/other.puml"}, "records the language python, but the glue given reads go"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = gluetest.GoGlueEnv(t)

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus != 2 {
				t.Errorf("want 2, got %d", exitStatus)
			}
			if !strings.Contains(spy.Stderr.String(), c.said) {
				t.Errorf("want %q in %q", c.said, spy.Stderr.String())
			}
		})
	}
}

// expandedWith is an expansion whose map m has the family of the local
// states <p>None and <p>On, written in the state s.
func expandedWith(s, m, p string) string {
	return "@startuml\nstate \"" + s + "\" as " + s + " {\n  " + s + " : " + m + " ; K ⇸ V\n" +
		"  state \"" + m + " : (k : K) ⇸ V\" as " + s + "Block <<family>> {\n" +
		"    state \"" + p + "None\" as " + p + "None\n    state \"" + p + "On\" as " + p + "On\n    [*] --> " + p + "None\n  }\n}\n" +
		"[*] --> " + s + "\n" + s + " --> " + s + " : tick" + p + "\n' CSDF-POST-MODE predicate\n@enduml\n"
}

func TestNewMainFuncKeepsTheFamiliesOfBothSides(t *testing.T) {
	// Setup
	dir := t.TempDir()
	left, right := dir+"/left.puml", dir+"/right.puml"
	for path, src := range map[string]string{left: expandedWith("a", "xs", "x"), right: expandedWith("b", "ys", "y")} {
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Env = gluetest.GoGlueEnv(t)

	// Execute
	status := cmdFunc([]string{"-evaluator", "go=csdfglue-go", left, right}, spy.New(t.Context()))

	// Assert
	if status != 0 {
		t.Fatalf("exit %d: %s", status, spy.Stderr.String())
	}
	d, err := coreio.Read("test.puml", strings.NewReader(spy.Stdout.String()))
	if err != nil {
		t.Fatalf("%v in\n%s", err, spy.Stdout.String())
	}
	var maps []string
	for _, f := range d.Families {
		maps = append(maps, f.Map)
	}
	if diff := cmp.Diff([]string{"xs", "ys"}, maps); diff != "" {
		t.Errorf("the families read back (-want +got):\n%s\nin\n%s", diff, spy.Stdout.String())
	}
}
