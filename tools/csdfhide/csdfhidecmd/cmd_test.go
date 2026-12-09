package csdfhidecmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/version"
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
			args: []string{"-evaluator", "go=csdfglue-go", "-channels", "sync", "../../../csdf/coreio/testdata/in.puml"},
			want: `@startuml
' CSDF-LANGUAGE go 2
state "s0" as s0
state "s1" as s1
state "s2" as s2
[*] --> s0
s0 --> s1 : in
s1 --> s2 : tau
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "a field the guard and post read is bound by ∃ in both",
			args: []string{"-evaluator", "go=csdfglue-go", "-channels", "put", "testdata/put.puml"},
			want: `@startuml
' CSDF-LANGUAGE go 2
state "a" as a
a : x ; x
[*] --> a : $x' == 0
a --> a : tau ; csdfbuiltin.Exists("k", ?k, ?k < 2) ; csdfbuiltin.Exists("k", ?k, ?k < 2 && $x' == ?k)
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "a field an input function gives is bound by ∃ with its @inputs, in a CSDF recording its post mode",
			args: []string{"-channels", "start", "testdata/inputs.puml"},
			want: `@startuml
' CSDF-LANGUAGE go 2
state "a" as a
a : n ; N
[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
a --> a : tau ; csdfbuiltin.Exists("Job", ?job, csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names(?job))) ; csdfbuiltin.Exists("Job", ?job, csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names(?job)) && csdfbuiltin.Eq($n', ?job))
' CSDF-POST-MODE predicate
@enduml
`,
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
	spy.Env = gluetest.GoGlueEnv(t)

	// Execute
	exitStatus := cmdFunc([]string{"-channels", "put", "testdata/put_go.puml"}, spy.New(t.Context()))

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	want := `@startuml
' CSDF-LANGUAGE go 2
state "a" as a
a : x ; Small
[*] --> a : csdfbuiltin.Eq($x', csdfbuiltin.Int(0))
a --> a : tau ; csdfbuiltin.Exists("Small", ?k, ?k < 2) ; csdfbuiltin.Exists("Small", ?k, ?k < 2 && csdfbuiltin.Eq($x', ?k))
' CSDF-POST-MODE predicate
@enduml
`
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncRefusesADiagramOfAnotherLanguage(t *testing.T) {
	cases := map[string]struct {
		args []string
		said string
	}{
		"given another glue": {[]string{"-evaluator-go", "-channels", "put", "testdata/put_python.puml"}, "records the language python, but the glue given reads go"},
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

func TestNewMainFuncRefusesAnExistsAroundAnAtomOfAnotherLanguage(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Env = gluetest.GoGlueEnv(t)
	spy.Stdin = strings.NewReader("@startuml\nstate \"a\" as a\na : x ; Small\n[*] --> a : $x' == 0\na --> a : put?k ; ; $x' becomes $k\nnote as channels\n  channel put : Small\nend note\n' CSDF-POST-MODE predicate\n@enduml\n")

	// Execute
	exitStatus := cmdFunc([]string{"-evaluator", "go=csdfglue-go", "-channels", "put", "-"}, spy.New(t.Context()))

	// Assert
	if exitStatus != 2 || !strings.Contains(spy.Stderr.String(), "give the glue of the language of its atoms") {
		t.Errorf("want 2 saying to give the glue of the atoms' language, got %d: %s", exitStatus, spy.Stderr.String())
	}
}
