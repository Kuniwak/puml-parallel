package tools_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhide/csdfhidecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfparse/csdfparsecmd"
)

const deprecatedDiagram = `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : @eq(n', 0)
idle --> idle : tick ; @ne(n, 3) ; @eq(n', 1) ∧ $n' \@ 2
idle --> idle : tock ; @ne(n, 2) ; @exists(m : Count) (@eq(n', m))
@enduml
`

const plainDiagram = `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : $n' == 0
idle --> idle : tick ; $n != 3 ; $n' == 1
@enduml
`

// Reading a diagram warns, once per construct and run, of each use of the
// @ syntax, at the file and line, and changes neither what the tool prints
// nor its exit status; a diagram without it warns of nothing.
func TestReadingTheBuiltinSyntaxWarnsOncePerConstruct(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []string
	}{
		"with the @ syntax (representative value)": {
			source: deprecatedDiagram,
			want:   []string{":4: @eq is deprecated; a later major release refuses it", ":5: @ne is deprecated", ":5: the escape \\@ is deprecated", ":6: @exists is deprecated"},
		},
		"without the @ syntax (lower boundary value)": {
			source: plainDiagram,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			path := filepath.Join(t.TempDir(), "D.puml")
			if err := os.WriteFile(path, []byte(tt.source), 0o644); err != nil {
				t.Fatal(err)
			}
			spy := cli.SpyProcInout()

			// Execute
			exit := tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc())([]string{path}, spy.New())

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
			}
			stderr := spy.Stderr.String()
			if n := strings.Count(stderr, "Warning: "); n != len(tt.want) {
				t.Errorf("want %d warnings, got %d:\n%s", len(tt.want), n, stderr)
			}
			for _, want := range tt.want {
				if !strings.Contains(stderr, "Warning: "+path+want) {
					t.Errorf("want %q in\n%s", path+want, stderr)
				}
			}
		})
	}
}

// A composing tool started without a glue warns that a later major release
// refuses it, and composes as before; given one, it does not warn.
func TestComposingWithoutAGlueWarns(t *testing.T) {
	tests := map[string]struct {
		args []string
		want bool
	}{
		"without a glue (representative value)":   {args: []string{"-channels", "a"}, want: true},
		"with the Go glue (representative value)": {args: []string{"-channels", "a", "-evaluator-go"}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader("@startuml\nstate \"A\" as a\n[*] --> a\na --> a : a\n@enduml\n")

			// Execute
			exit := tools.NewCommandFunc(csdfhidecmd.NewParseOptionsFunc(), csdfhidecmd.NewMainFunc())(tt.args, spy.New())

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
			}
			want := "Warning: composing without a glue is deprecated; a later major release refuses it: give -evaluator-go, -evaluator or -evaluator-module (docs/NO_BUILTIN_SYNTAX.md)"
			if got := strings.Contains(spy.Stderr.String(), want); got != tt.want {
				t.Errorf("want %q in stderr %v, got %q", want, tt.want, spy.Stderr.String())
			}
		})
	}
}
