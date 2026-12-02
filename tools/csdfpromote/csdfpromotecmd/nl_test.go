package csdfpromotecmd

import (
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v11/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/google/go-cmp/cmp"
)

// promoted is what csdfpromote prints with args of the standard input
// stdin; a nonzero exit fails the test.
func promoted(t *testing.T, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	if exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New()); exit != 0 {
		t.Fatalf("%v: want 0, got %d: %s", args, exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}

// withoutLanguage is the diagram JSON bs with no language recorded, no
// name, which holds the command line, and no line numbers, which the
// directive recording the language shifts.
func withoutLanguage(t *testing.T, bs []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(bs, &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "language")
	delete(doc, "name")
	withoutLines(doc)
	return doc
}

func withoutLines(x any) {
	switch x := x.(type) {
	case map[string]any:
		for k, v := range x {
			if k == "line" || strings.HasSuffix(k, "_line") {
				delete(x, k)
				continue
			}
			withoutLines(v)
		}
	case []any:
		for _, v := range x {
			withoutLines(v)
		}
	}
}

// A purely natural-language diagram promoted through a natural-language
// glue is written in that glue's phrases, and its text reads back through
// it as the text promoted without a glue, in builtins, reads.
func TestNewMainFuncGivenANaturalLanguageGlueWritesPhrasesReadBackAsTheBuiltins(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	for _, language := range []string{"ja", "en"} {
		t.Run(language, func(t *testing.T) {
			// Setup
			module := "csdfbmc.nl_glue " + language
			source := resolvedTreeOf(t, membersPath)
			builtins := promoted(t, []string{"-format", "json"}, resolvedTreeOfSource(t, membersPath, promoted(t, nil, source)))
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
			reread := promoted(t, []string{"-evaluator-module", module, "-format", "json"}, resolvedTreeOfSource(t, membersPath, text))
			lifted, err := rendering.Lifted([]byte(reread), g)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if want := "' CSDF-LANGUAGE " + language + " 1\n"; !strings.Contains(text, want) {
				t.Errorf("want %q in\n%s", want, text)
			}
			for _, builtin := range []string{"@at", "@frame", "@empty", "@in(", "@notin", "@eq"} {
				if strings.Contains(text, builtin) {
					t.Errorf("want no %s in\n%s", builtin, text)
				}
			}
			if diff := cmp.Diff(withoutLanguage(t, []byte(builtins)), withoutLanguage(t, lifted)); diff != "" {
				t.Errorf("mismatch (-builtins +lifted):\n%s", diff)
			}
		})
	}
}
