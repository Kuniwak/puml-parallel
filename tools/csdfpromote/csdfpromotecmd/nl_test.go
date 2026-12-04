package csdfpromotecmd

import (
	"io"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/diagramtest"
	"github.com/google/go-cmp/cmp"
)

// promoted is what csdfpromote prints with args of the standard input
// stdin; a nonzero exit fails the test.
// opencloseOnlyConstructsPath is an example whose clauses are the
// promotion's constructs alone, written by every glue alike.
const opencloseOnlyConstructsPath = "../../../examples/promote/OPENCLOSE.puml"

func promoted(t *testing.T, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	if exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New()); exit != 0 {
		t.Fatalf("%v: want 0, got %d: %s", args, exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}

// The marker brackets of a natural-language glue are its namespace: text
// holding them that is no exact phrase is refused, naming the nearest
// construct.
func TestNewMainFuncGivenANaturalLanguageGlueRefusesANearMissOfAPhrase(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	// Setup
	source := resolvedTreeOfSource(t, "../../../examples/valid/skip.puml", `@startuml
' CSDF-LANGUAGE ja 2
state "Idle" as idle
idle : n ; Count
[*] --> idle : {|$n' は 0に等しい|}
@enduml
`)
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(source)

	// Execute
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-evaluator-module", "csdfbmc.nl_glue ja"}, spy.New())

	// Assert
	if exit != 2 {
		t.Errorf("want 2, got %d", exit)
	}
	if want := "nearest is the construct eq"; !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("want %q in %q", want, spy.Stderr.String())
	}
}

// A diagram of the promotion's constructs alone, promoted through a natural-language
// glue is written in that glue's phrases, and its text reads back through
// it as the text promoted through the Go glue reads.
func TestNewMainFuncGivenANaturalLanguageGlueWritesPhrasesReadBackAsTheBuiltins(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	for _, language := range []string{"ja", "en"} {
		t.Run(language, func(t *testing.T) {
			// Setup
			module := "csdfbmc.nl_glue " + language
			source := resolvedTreeOf(t, opencloseOnlyConstructsPath)
			builtins, err := rendering.Lifted([]byte(promoted(t, []string{"-evaluator-go", "-format", "json"}, resolvedTreeOfSource(t, opencloseOnlyConstructsPath, promoted(t, []string{"-evaluator-go"}, source)))), gomarkers.Glue{})
			if err != nil {
				t.Fatal(err)
			}
			client, err := csdfbmc.StartGlue(csdfbmc.GlueCommand{EvaluatorModule: module}, func(string) string { return "" }, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			g, err := client.Rendering()
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			text := promoted(t, []string{"-evaluator-module", module}, source)
			reread := promoted(t, []string{"-evaluator-module", module, "-format", "json"}, resolvedTreeOfSource(t, opencloseOnlyConstructsPath, text))
			lifted, err := rendering.Lifted([]byte(reread), g)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if want := "' CSDF-LANGUAGE " + language + " 2\n"; !strings.Contains(text, want) {
				t.Errorf("want %q in\n%s", want, text)
			}
			for _, line := range strings.Split(text, "\n") {
				if strings.Contains(line, " --> ") && strings.Contains(line, "  ") {
					t.Errorf("want no double space in %q", line)
				}
			}
			for _, builtin := range []string{"@at", "@frame", "@empty", "@in(", "@notin", "@eq"} {
				if strings.Contains(text, builtin) {
					t.Errorf("want no %s in\n%s", builtin, text)
				}
			}
			if diff := cmp.Diff(diagramtest.Semantic(t, builtins), diagramtest.Semantic(t, lifted)); diff != "" {
				t.Errorf("mismatch (-builtins +lifted):\n%s", diff)
			}
		})
	}
}

// A clause of a diagram recording a natural language is written back in
// that language's spelling, its conjunction and its atoms holding a
// bracket included, and reads back as written through the next tool.
func TestNewMainFuncGivenANaturalLanguageGlueWritesAClauseInItsSpelling(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	tests := map[string]string{
		"a conjunction of atoms":                 "[|$n' は古い|] かつ [|$n' は新しい|]",
		"an atom holding a marker bracket":       "[|{|x|}|]",
		"a marker and an atom holding a bracket": "{|$n' は0に等しい|} かつ [|$n' は {|x|} 新しい|]",
	}
	glue := []string{"-evaluator-module", "csdfbmc.nl_glue ja"}
	for name, clause := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : " + clause + "\n@enduml\n"
			path := "../../../examples/valid/skip.puml"

			// Execute
			once := promoted(t, glue, resolvedTreeOfSource(t, path, source))
			twice := promoted(t, glue, resolvedTreeOfSource(t, path, once))

			// Assert
			want := "[*] --> idle : " + clause + "\n"
			if !strings.Contains(once, want) {
				t.Errorf("want %q in\n%s", want, once)
			}
			if !strings.Contains(twice, want) {
				t.Errorf("want %q read back in\n%s", want, twice)
			}
		})
	}
}
