package examples_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// lintHeader is what csdflint prints when it finds nothing.
const lintHeader = "file\tstart_line\tend_line\trule\tseverity\tmessage\n"

var (
	languageLine        = regexp.MustCompile(`(?m)^' CSDF-LANGUAGE (\S+)`)
	representationsLine = regexp.MustCompile(`(?m)^' CSDF-REPRESENTATIONS (.+)$`)
)

// goGlue is the path of csdfglue-go, built, which TestExamplesAreLintClean
// lints a diagram recording go through.
var goGlue string

// recordedLanguage is the language a diagram records, or "" for none.
func recordedLanguage(src string) string {
	if m := languageLine.FindStringSubmatch(src); m != nil {
		return m[1]
	}
	return ""
}

// defsOf is the definitions file of a diagram at path, relative to the
// examples directory: <stem>_defs.py beside it, its stem in lower case, as
// the README names the definitions of a diagram; "" for none.
func defsOf(path string) string {
	dir := filepath.Dir(path)
	stem := strings.ToLower(strings.TrimSuffix(filepath.Base(path), ".puml"))
	if p := filepath.Join(dir, stem+"_defs.py"); fileExists(p) {
		return p
	}
	return ""
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// moduleGlue are the -evaluator-module arguments of the glue reading the
// language, nil for a language read without a glue module. No rule of
// csdflint evaluates an atom; only atom-not-in-language consults a glue,
// asking it without values whether it reads each atom (csdf/lint). A
// diagram recording go is linted through csdfglue-go, built (goGlue), one
// recording no language has no glue to ask, and the lean representation is
// linted through the Lean glue (leanGlue).
func moduleGlue(language, defs string) []string {
	switch language {
	case "go":
		return []string{"-evaluator", "go=" + goGlue}
	case "python":
		module := "csdfbmc.python_glue"
		if defs != "" {
			module += " " + defs
		}
		return []string{"-evaluator-module", module}
	case "en", "ja":
		return []string{"-evaluator-module", "csdfbmc.nl_glue " + language}
	}
	return nil
}

// leanGlue are the csdflint arguments linting the lean representation of
// the diagram at path through the Lean glue, given the module leanDefs
// names beside it. Without the glue built t is skipped, or fails as
// leangluetest.Glue says (csdf/bmc/leanglue).
func leanGlue(t *testing.T, path string) []string {
	t.Helper()
	glue := leangluetest.Glue(t)
	if defs := leanDefs(path); fileExists(defs) {
		return []string{"-evaluator", "lean=" + glue + " " + defs}
	}
	return []string{"-evaluator", "lean=" + glue}
}

// leanDefs is the path of the DEFS of the diagram at path for the Lean
// glue: a module named after the diagram's stem in upper camel case, with
// Defs after it, as vending_machine.puml has VendingMachineDefs.lean,
// since a DEFS is named after its module.
func leanDefs(path string) string {
	stem := strings.TrimSuffix(filepath.Base(path), ".puml")
	var module strings.Builder
	for _, word := range strings.Split(stem, "_") {
		if word != "" {
			module.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}
	return filepath.Join(filepath.Dir(path), module.String()+"Defs.lean")
}

// promoteGlue are the arguments csdfpromote, which requires a glue, is
// given for the language.
func promoteGlue(language, defs string) []string {
	if language == "go" {
		return []string{"-evaluator-go"}
	}
	return moduleGlue(language, defs)
}

// expansionLanguage is the language the recorded expansion of the global
// diagram at path records, for a global diagram recording none.
func expansionLanguage(t *testing.T, path string) string {
	t.Helper()
	for _, e := range diagramtest.RecordedExpansions {
		if e.Diagram != "examples/"+filepath.ToSlash(path) {
			continue
		}
		bs, err := os.ReadFile(filepath.Join("..", e.Expansion))
		if err != nil {
			t.Fatal(err)
		}
		return recordedLanguage(string(bs))
	}
	t.Fatalf("%s records no language and no recorded expansion names it", path)
	return ""
}

// run runs the tool csdfhelp bundles of that name on args and stdin.
func run(t *testing.T, tool string, args []string, stdin string) (int, string, string) {
	t.Helper()
	f, ok := tools()[tool]
	if !ok {
		t.Fatalf("no tool %s", tool)
	}
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(stdin))
	exit := f(args, spy.New(t.Context()))
	return exit, spy.Stdout.String(), spy.Stderr.String()
}

// lintProblems lints src, read from standard input, and says what csdflint
// found, nil for nothing.
func lintProblems(t *testing.T, glue []string, src string) []string {
	t.Helper()
	exit, stdout, stderr := run(t, "csdflint", append(glue, "-"), src)
	if exit != 0 || stdout != lintHeader || stderr != "" {
		return []string{fmt.Sprintf("csdflint %v: want no finding, got exit %d:\n%s%s", glue, exit, stdout, stderr)}
	}
	return nil
}

// exampleProblems are what keeps the diagram at path, relative to the
// examples directory, from being read and lint clean; nil for nothing.
func exampleProblems(t *testing.T, path string) []string {
	t.Helper()
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(bs)
	defs := defsOf(path)
	switch {
	case strings.Contains(src, "<<promote>>"):
		language := recordedLanguage(src)
		if language == "" {
			language = expansionLanguage(t, path)
		}
		args := append(promoteGlue(language, defs), path)
		if exit, _, stderr := run(t, "csdfpromote", args, ""); exit != 0 {
			return []string{fmt.Sprintf("csdfpromote %v: want 0, got %d: %s", args, exit, stderr)}
		}
		return nil
	case representationsLine.MatchString(src):
		var problems []string
		for _, name := range strings.Fields(representationsLine.FindStringSubmatch(src)[1]) {
			t.Run(name, func(t *testing.T) {
				exit, out, stderr := run(t, "csdfswitch", []string{"-representation", name, path}, "")
				if exit != 0 {
					problems = append(problems, fmt.Sprintf("csdfswitch -representation %s: want 0, got %d: %s", name, exit, stderr))
					return
				}
				glue := moduleGlue(recordedLanguage(out), defs)
				if name == "lean" {
					glue = leanGlue(t, path)
				}
				for _, p := range lintProblems(t, glue, out) {
					problems = append(problems, "representation "+name+": "+p)
				}
			})
		}
		return problems
	default:
		return lintProblems(t, moduleGlue(recordedLanguage(src), defs), src)
	}
}

// notYetLintable are the diagrams csdflint cannot yet lint clean, each
// with what stands in the way. TestExamplesAreLintClean wants each still to
// have a problem, so an entry is removed once the tools read its diagram.
var notYetLintable = map[string]string{}

// TestExamplesAreLintClean checks that every diagram of the examples is
// read and csdflint finds nothing in it, at any severity: an example says
// why a finding is intended by CSDF-LINT-DISABLE. A diagram is linted
// through the glue of the language it records, given the definitions file
// beside it. A diagram declaring representations is linted in each, as
// csdfswitch prints it. A global diagram with promotion directives is
// expanded by csdfpromote and its local diagrams are linted as files of
// their own; an expansion is not linted, since its self-loops are there by
// construction, and a recorded expansion (*.expanded.puml) is skipped.
func TestExamplesAreLintClean(t *testing.T) {
	goGlue = gluetest.Built(t, "csdfglue-go")
	var paths []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".puml") && !strings.HasSuffix(path, ".expanded.puml") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no diagram under examples")
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			problems := exampleProblems(t, path)
			if reason, ok := notYetLintable[filepath.ToSlash(path)]; ok {
				if len(problems) == 0 {
					t.Fatalf("%s is now lint clean: remove it from notYetLintable", path)
				}
				t.Skip(reason)
			}
			for _, p := range problems {
				t.Error(p)
			}
		})
	}
}

// TestLeanDefsIsTheModuleBesideTheDiagram checks that leanDefs finds the
// DEFS of the vending machine, so that its lean representation is linted
// with them rather than, silently, without.
func TestLeanDefsIsTheModuleBesideTheDiagram(t *testing.T) {
	// Setup
	path := filepath.Join("csdfswitch", "vending_machine.puml")

	// Exercise
	defs := leanDefs(path)

	// Verify
	if want := filepath.Join("csdfswitch", "VendingMachineDefs.lean"); defs != want || !fileExists(defs) {
		t.Errorf("leanDefs(%q) = %q, want %q, an existing file", path, defs, want)
	}
}
