package cspmcsdfcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncPrintsTheProcessAsACSDF(t *testing.T) {
	tests := map[string]struct {
		args  []string
		stdin string
		want  string
	}{
		"a script in a file": {
			args: []string{"testdata/choice.csp", "P"},
			want: `@startuml P
state "P" as s0
state "a -> P" as s1
state "b -> P" as s2
[*] --> s0
s0 --> s1 : tau
s0 --> s2 : tau
s1 --> s0 : a
s2 --> s0 : b
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  P = a -> P |~| b -> P
end note
' CSDF-IGNORE-END
@enduml
`,
		},
		"a script on standard input": {
			args:  []string{"-", "Q"},
			stdin: "Q = STOP\n",
			want: `@startuml Q
state "Q" as s0
[*] --> s0
' CSDF-POST-MODE predicate
' CSDF-IGNORE-BEGIN
note as definitions
  Q = STOP
end note
' CSDF-IGNORE-END
@enduml
`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tt.stdin))

			// Execute
			exitStatus := cmdFunc(tt.args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
			}
			if diff := cmp.Diff(tt.want, spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	tests := map[string]struct {
		args  []string
		stdin string
		want  string
	}{
		"a syntax error, at its position": {
			args:  []string{"-", "P"},
			stdin: "P = ->\n",
			want:  "line 1, col 5",
		},
		"more states than -max-states": {
			args:  []string{"-max-states", "2", "-", "P"},
			stdin: "channel a\nP = a -> a -> a -> P\n",
			want:  "P reaches more than 2 states",
		},
		"no process named": {
			args: []string{"testdata/choice.csp"},
			want: "want a script and the name of a process, got 1 argument",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tt.stdin))

			// Execute
			exitStatus := cmdFunc(tt.args, spy.New(t.Context()))

			// Assert
			if exitStatus == 0 {
				t.Fatal("want a nonzero exit status")
			}
			if !strings.Contains(spy.Stderr.String(), tt.want) {
				t.Errorf("want %q in stderr, got %q", tt.want, spy.Stderr.String())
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
		t.Errorf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	if diff := cmp.Diff(version.Version+"\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}
