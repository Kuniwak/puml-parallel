package csdfpromotecmd

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

// promoted is what csdfpromote prints with args of the standard input
// stdin, run in env; a nonzero exit fails the test.
// opencloseOnlyConstructsPath is an example whose clauses are the
// promotion's constructs alone, written by every glue alike.
const opencloseOnlyConstructsPath = "../../../examples/csdfpromote/OPENCLOSE.puml"

func promoted(t *testing.T, env map[string]string, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	if exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New(t.Context())); exit != 0 {
		t.Fatalf("%v: want 0, got %d: %s", args, exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}

// The marker brackets of a natural-language glue are its namespace: text
// holding them that is no exact phrase is refused, naming the nearest
// construct.
func TestNewMainFuncGivenANaturalLanguageGlueRefusesANearMissOfAPhrase(t *testing.T) {
	// Setup
	pythontest.Require(t)
	source := `@startuml
' CSDF-LANGUAGE ja 2
state "Idle" as idle
idle : n ; Count
[*] --> idle : {|$n' は 0に等しい|}
' CSDF-POST-MODE predicate
@enduml
`
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(source)

	// Execute
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-evaluator", gluetest.Evaluator(glueEnv, "ja")}, spy.New(t.Context()))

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
	for _, language := range []string{"ja", "en"} {
		t.Run(language, func(t *testing.T) {
			// Setup
			pythontest.Require(t)
			evaluator := gluetest.Evaluator(glueEnv, language)
			builtins, err := rendering.Lifted(strings.NewReader(promoted(t, glueEnv, []string{"-evaluator", gluetest.GoGlueEvaluator(glueEnv), "-format", "json", "-base", promoteDir}, promoted(t, glueEnv, []string{"-evaluator", gluetest.GoGlueEvaluator(glueEnv), opencloseOnlyConstructsPath}, ""))), gomarkers.Glue{})
			if err != nil {
				t.Fatal(err)
			}
			client, err := gluelaunch.StartGlue(gluelaunch.GlueCommand{Evaluator: filepath.Join(glueEnv["PATH"], "csdfglue-"+language)}, func(string) string { return "" }, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			g, err := client.Rendering()
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			text := promoted(t, nil, []string{"-evaluator", evaluator, opencloseOnlyConstructsPath}, "")
			reread := promoted(t, nil, []string{"-evaluator", evaluator, "-format", "json", "-base", promoteDir}, text)
			lifted, err := rendering.Lifted(strings.NewReader(reread), g)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if want := "' CSDF-LANGUAGE " + language + " 2\n"; !strings.Contains(text, want) {
				t.Errorf("want %q in\n%s", want, text)
			}
			for _, line := range strings.Split(text, "\n") {
				if strings.Contains(line, " --> ") && strings.Contains(strings.TrimLeft(line, " "), "  ") {
					t.Errorf("want no double space in %q", line)
				}
			}
			for _, builtin := range []string{"@at", "@frame", "@empty", "@in(", "@notin", "@eq"} {
				if strings.Contains(text, builtin) {
					t.Errorf("want no %s in\n%s", builtin, text)
				}
			}
			if diff := cmp.Diff(diagramtest.Semantic(t, bytes.NewReader(builtins)), diagramtest.Semantic(t, bytes.NewReader(lifted))); diff != "" {
				t.Errorf("mismatch (-builtins +lifted):\n%s", diff)
			}
		})
	}
}

// A clause of a diagram recording a natural language is written back in
// that language's spelling, its conjunction and its atoms holding a
// bracket included, and reads back as written through the next tool.
func TestNewMainFuncGivenANaturalLanguageGlueWritesAClauseInItsSpelling(t *testing.T) {
	tests := map[string]string{
		"a conjunction of atoms":                 "[|$n' は古い|] かつ [|$n' は新しい|]",
		"an atom holding a marker bracket":       "[|{|x|}|]",
		"a marker and an atom holding a bracket": "{|$n' は0に等しい|} かつ [|$n' は {|x|} 新しい|]",
	}
	glue := []string{"-evaluator", gluetest.Evaluator(glueEnv, "ja")}
	for name, clause := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)
			source := "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : " + clause + "\n' CSDF-POST-MODE predicate\n@enduml\n"
			glue := append(glue, "-base", "../../../examples/csdfparallel")

			// Execute
			once := promoted(t, nil, glue, source)
			twice := promoted(t, nil, glue, once)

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
