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
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

const deprecatedDiagram = `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : @eq(n', 0)
idle --> idle : tick ; @ne(n, 3) ; @eq(n', 1) ∧ $n' \@ 2
idle --> idle : tock ; @ne(n, 2) ; @exists(m : Count) (@eq(n', m))
' CSDF-POST-MODE predicate
@enduml
`

// Reading a diagram that holds the @ syntax is refused, naming the rewrite
// mode of csdflint, whatever the tool.
func TestReadingTheBuiltinSyntaxIsRefusedNamingTheRewriteMode(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "A.puml")
	if err := os.WriteFile(path, []byte(deprecatedDiagram), 0o644); err != nil {
		t.Fatal(err)
	}
	spy := cli.SpyProcInout()

	// Execute
	exit := tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc())([]string{path}, spy.New(t.Context()))

	// Assert
	if exit == 0 || !strings.Contains(spy.Stderr.String(), "csdflint -rewrite") {
		t.Errorf("want a refusal naming csdflint -rewrite, got %d: %s", exit, spy.Stderr.String())
	}
}

// A composing tool started without a glue refuses to start with exit 2,
// saying no glue is given; given one, it composes.
func TestComposingWithoutAGlueIsRefused(t *testing.T) {
	tests := map[string]struct {
		args   []string
		goGlue bool
		want   int
	}{
		"without a glue (representative value)":   {args: []string{"-channels", "a"}, want: 2},
		"with the Go glue (representative value)": {args: []string{"-channels", "a", "-evaluator", gluetest.GoGlueEvaluator(goGlueEnv)}, goGlue: true, want: 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader("@startuml\nstate \"A\" as a\n[*] --> a\na --> a : a\n' CSDF-POST-MODE predicate\n@enduml\n")
			spy.Env = gluetest.EnvIfGoGlue(tt.goGlue, goGlueEnv)

			// Execute
			exit := tools.NewCommandFunc(csdfhidecmd.NewParseOptionsFunc(), csdfhidecmd.NewMainFunc())(tt.args, spy.New(t.Context()))

			// Assert
			if exit != tt.want {
				t.Fatalf("want %d, got %d: %s", tt.want, exit, spy.Stderr.String())
			}
			if tt.want == 2 && !strings.Contains(spy.Stderr.String(), "not one glue is given") {
				t.Errorf("want the missing glue named, got %q", spy.Stderr.String())
			}
		})
	}
}
