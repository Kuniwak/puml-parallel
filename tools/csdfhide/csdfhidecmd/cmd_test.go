package csdfhidecmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncHide(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "an event without fields becomes tau",
			args: []string{"-channels", "sync", "../../../examples/valid/in.puml"},
			want: `@startuml
state "s0" as s0
state "s1" as s1
state "s2" as s2
[*] --> s0
s0 --> s1 : in
s1 --> s2 : tau
@enduml
`,
		},
		{
			name: "a field the guard and post read is bound by ∃ in both",
			args: []string{"-channels", "put", "testdata/put.puml"},
			want: `@startuml
state "a" as a
a : x ; x
[*] --> a : $x' = 0
a --> a : tau ; @exists(k : k) ($k < 2) ; @exists(k : k) ($k < 2 ∧ $x' = $k)
@enduml
`,
		},
		{
			name: "a field an input function gives is bound by ∃ with its @inputs, in a CSDF recording its post mode",
			args: []string{"-channels", "start", "testdata/inputs.puml"},
			want: `@startuml
' CSDF-POST-MODE predicate
state "a" as a
a : n ; N
[*] --> a : @eq(n', 0)
a --> a : tau ; @exists(job : Job) (@inputs(Jobs | n | job)) ; @exists(job : Job) (@inputs(Jobs | n | job) ∧ @eq(n', job))
@enduml
`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()

			// Execute
			exitStatus := cmdFunc(c.args, spy.New())

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Fatalf("want 0, got %d", exitStatus)
			}
			if diff := cmp.Diff(c.want, spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncGivenAGlueWritesTheExistsOfHidingAsAMarker(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exitStatus := cmdFunc([]string{"-evaluator-go", "-channels", "put", "testdata/put_go.puml"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	want := `@startuml
' CSDF-LANGUAGE go 1
state "a" as a
a : x ; Small
[*] --> a : csdfbuiltin.Eq($x', csdfbuiltin.Int(0))
a --> a : tau ; csdfbuiltin.Exists("Small", $k, $k < 2) ; csdfbuiltin.Exists("Small", $k, $k < 2 && csdfbuiltin.Eq($x', $k))
@enduml
`
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncGivenNoGlueCarriesTheLanguageThrough(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exitStatus := cmdFunc([]string{"-channels", "put", "testdata/put_python.puml"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	for _, w := range []string{"' CSDF-LANGUAGE python 1\n", "@exists(k : Small)"} {
		if !strings.Contains(spy.Stdout.String(), w) {
			t.Errorf("want %q in\n%s", w, spy.Stdout.String())
		}
	}
}

func TestNewMainFuncRefusesADiagramOfAnotherLanguage(t *testing.T) {
	cases := map[string]struct {
		args []string
		said string
	}{
		"given another glue": {[]string{"-evaluator-go", "-channels", "put", "testdata/put_python.puml"}, "records the language python 1, but the go glue reads go, marker version 1"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()

			// Execute
			exitStatus := cmdFunc(c.args, spy.New())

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
