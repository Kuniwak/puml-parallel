package csdflintcmd_test

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf"
	"github.com/Kuniwak/puml-parallel/v11/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v11/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/tools/csdfpromote/csdfpromotecmd"
	"github.com/Kuniwak/puml-parallel/v11/tools/diagramtest"
	"github.com/google/go-cmp/cmp"
)

const pythonGlueModule = "csdfbmc.python_glue"

// examplesWithBuiltins are the examples written with the tools' own clause
// syntax.
func examplesWithBuiltins(t *testing.T) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir("../../../examples", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".puml") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tree, err := csdf.Parse(path, string(src))
		if err != nil {
			return nil
		}
		if len(csdf.DeprecatedUses(tree)) > 0 {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// expanded is what csdfpromote -format json prints, with args, of source
// read from path, its includes resolved.
func expanded(t *testing.T, path, source string, args ...string) []byte {
	t.Helper()
	tree, err := csdf.Parse(path, source)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := coreio.ResolveFileIncludes(tree, csdf.BaseDirOfTree(tree))
	if err != nil {
		t.Fatal(err)
	}
	bs, err := csdf.MarshalSyntaxTree(resolved)
	if err != nil {
		t.Fatal(err)
	}
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(string(bs))
	if exit := tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())(append([]string{"-format", "json"}, args...), spy.New()); exit != 0 {
		t.Fatalf("csdfpromote %v of %s: want 0, got %d: %s", args, path, exit, spy.Stderr.String())
	}
	return []byte(spy.Stdout.String())
}

// naturalLanguageExamples are the examples whose ∃ bodies hold atoms of a
// natural language, which only that language's glue carries; every other
// example is rewritten through the Python glue.
var naturalLanguageExamples = map[string]string{
	"../../../examples/promote/RECEIPTS.expanded.puml": "csdfbmc.nl_glue ja",
}

// renderingOf is the rendering of the glue module names, ended with t.
func renderingOf(t *testing.T, module string) rendering.Glue {
	t.Helper()
	client, err := csdfbmc.StartGlue(csdfbmc.GlueCommand{EvaluatorModule: module}, func(string) string { return "" }, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	g, err := client.Rendering()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Every example written with the @ syntax, rewritten through a glue, means
// what it meant: the tools read the same diagram of it. Its rewrite is
// unchanged by a second rewrite.
func TestRewritingEveryExampleKeepsWhatTheToolsRead(t *testing.T) {
	requirePython(t)
	paths := examplesWithBuiltins(t)
	if len(paths) == 0 {
		t.Fatal("want an example written with the @ syntax")
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			// Setup
			module, ok := naturalLanguageExamples[path]
			if !ok {
				module = pythonGlueModule
			}
			g := renderingOf(t, module)
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			before := expanded(t, path, string(src))

			// Execute
			exit, text, stderr := rewrite(string(src), "-evaluator-module", module)
			_, again, _ := rewrite(text, "-evaluator-module", module)

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, stderr)
			}
			if d := cmp.Diff(text, again); d != "" {
				t.Errorf("the rewrite of the rewrite differs (-once +twice):\n%s", d)
			}
			after, err := rendering.Lifted(expanded(t, path, text, "-evaluator-module", module), g)
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(diagramtest.Semantic(t, before), diagramtest.Semantic(t, after)); d != "" {
				t.Errorf("the rewrite reads otherwise (-before +after):\n%s", d)
			}
		})
	}
}
