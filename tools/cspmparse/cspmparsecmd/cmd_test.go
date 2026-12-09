package cspmparsecmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncPrintsTheSyntaxTreeAsJSON(t *testing.T) {
	tests := map[string]struct {
		args  []string
		stdin string
		want  string
	}{
		"a script on standard input": {
			stdin: "channel a\n",
			want: `{"kind": "cspm-syntax-tree", "version": 1, "body": [
  {"kind": "channel", "line": 1, "col": 1, "names": [{"line": 1, "col": 9, "name": "a"}]}]}`,
		},
		"a script in a file, with its path": {
			args: []string{"testdata/a.csp"},
			want: `{"kind": "cspm-syntax-tree", "version": 1, "path": "testdata/a.csp", "body": [
  {"kind": "channel", "line": 1, "col": 1, "names": [{"line": 1, "col": 9, "name": "a"}]},
  {"kind": "definition", "line": 2, "col": 1, "name": {"line": 2, "col": 1, "name": "P"},
    "body": {"kind": "prefix", "line": 2, "col": 5, "event": {"line": 2, "col": 5, "name": "a"},
      "proc": {"kind": "name", "line": 2, "col": 10, "name": "P"}}}]}`,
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
			var got, want any
			if err := json.Unmarshal([]byte(spy.Stdout.String()), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tt.want), &want); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Error(diff)
			}
			if spy.Stderr.Len() != 0 {
				t.Errorf("want empty stderr, got %q", spy.Stderr.String())
			}
		})
	}
}

func TestNewMainFuncRefusesASyntaxError(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader("channel a\nP = ->\n"))

	// Execute
	exitStatus := cmdFunc(nil, spy.New(t.Context()))

	// Assert
	if exitStatus == 0 {
		t.Fatal("want a nonzero exit status")
	}
	if !strings.Contains(spy.Stderr.String(), "line 2, col 5") {
		t.Errorf("want the position of the error, got %q", spy.Stderr.String())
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
