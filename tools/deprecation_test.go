package tools_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/tools/csdfhide/csdfhidecmd"
	"github.com/Kuniwak/puml-parallel/v11/tools/csdfparse/csdfparsecmd"
)

const deprecatedDiagram = `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : @eq(n', 0)
idle --> idle : tick ; @ne(n, 3) ; @eq(n', 1) ∧ $n' \@ 2
idle --> idle : tock ; @ne(n, 2) ; @exists(m : Count) (@eq(n', m))
@enduml
`

// Reading a diagram written with the @ syntax warns, once per construct
// and run, naming the file, the line and what to write instead, and
// changes neither what the tool prints nor its exit status.
func TestReadingTheBuiltinSyntaxWarnsOncePerConstruct(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "D.puml")
	if err := os.WriteFile(path, []byte(deprecatedDiagram), 0o644); err != nil {
		t.Fatal(err)
	}
	run := tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc())
	quiet := cli.SpyProcInout()
	quiet.Stdin = strings.NewReader(strings.NewReplacer("@eq(n', 0)", "$n' == 0", "@ne(n, 3) ; @eq(n', 1) ∧ $n' \\@ 2", "$n != 3", "@ne(n, 2) ; @exists(m : Count) (@eq(n', m))", "$n != 2").Replace(deprecatedDiagram))
	if exit := run(nil, quiet.New()); exit != 0 || quiet.Stderr.String() != "" {
		t.Fatalf("want a quiet run of the diagram without the @ syntax, got %d: %s", exit, quiet.Stderr.String())
	}
	spy := cli.SpyProcInout()

	// Execute
	exit := run([]string{path}, spy.New())

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	stderr := spy.Stderr.String()
	for _, want := range []string{
		path + ":4: @eq is deprecated",
		path + ":5: @ne is deprecated",
		path + ":5: the escape \\@ is deprecated",
		path + ":6: @exists is deprecated",
		"csdflint -rewrite",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("want %q in\n%s", want, stderr)
		}
	}
	if n := strings.Count(stderr, "@eq is deprecated"); n != 1 {
		t.Errorf("want one warning of @eq, got %d:\n%s", n, stderr)
	}
	if n := strings.Count(stderr, "Warning: "); n != 4 {
		t.Errorf("want 4 warnings, got %d:\n%s", n, stderr)
	}
}

// A composing tool started without a glue warns that a later major release
// requires one, and composes as before; given one, it does not warn.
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
			want := "Warning: composing without a glue is deprecated"
			if got := strings.Contains(spy.Stderr.String(), want); got != tt.want {
				t.Errorf("want %q in stderr %v, got %q", want, tt.want, spy.Stderr.String())
			}
		})
	}
}
