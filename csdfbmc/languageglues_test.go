package csdfbmc_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// fakeGlue writes, in dir, the script name of a glue whose hello reports
// language, which touches started in dir when it starts and records its
// arguments there, and is its path.
func fakeGlue(t *testing.T, dir, name, language string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	script := `#!/bin/sh
echo "$@" > "` + filepath.Join(dir, name+".started") + `"
read line
printf '{"protocol": 3, "language": "` + language + `", "provides": []}\n'
while read line; do printf '{"error": "unasked"}\n'; done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// started says whether the fake glue name of dir was started, and with
// what arguments.
func started(dir, name string) (string, bool) {
	bs, err := os.ReadFile(filepath.Join(dir, name+".started"))
	return strings.TrimSpace(string(bs)), err == nil
}

func TestLanguageGluesChooseTheGlueGivenForALanguageStartingNoOther(t *testing.T) {
	// Setup
	dir := t.TempDir()
	given := csdfbmc.GivenGlues{Evaluators: map[string]string{
		"python": fakeGlue(t, dir, "a", "python"),
		"lean":   fakeGlue(t, dir, "b", "lean"),
	}}
	glues := csdfbmc.NewLanguageGlues(given, envOf(nil), io.Discard)
	defer glues.Close()

	// Execute
	c, err := glues.Of("lean")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if c.Language() != "lean" {
		t.Errorf("want the glue of lean, got one of %s", c.Language())
	}
	if _, ok := started(dir, "a"); ok {
		t.Error("want the glue of python not started, python not asked")
	}
}

func TestLanguageGluesStartNoGlueUntilALanguageIsAsked(t *testing.T) {
	// Setup
	dir := t.TempDir()
	given := csdfbmc.GivenGlues{Evaluators: map[string]string{"python": fakeGlue(t, dir, "a", "python")}}

	// Execute
	glues := csdfbmc.NewLanguageGlues(given, envOf(nil), io.Discard)
	err := glues.Close()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := started(dir, "a"); ok {
		t.Error("want no glue started, none asked")
	}
}

func TestLanguageGluesRefuseAGlueGivenForALanguageItsHelloDoesNotReport(t *testing.T) {
	// Setup
	bin, dir := t.TempDir(), t.TempDir()
	fakeGlue(t, bin, "csdfglue-python", "python")
	given := csdfbmc.GivenGlues{Evaluators: map[string]string{"python": fakeGlue(t, dir, "a", "lean")}}
	glues := csdfbmc.NewLanguageGlues(given, envOf(map[string]string{"PATH": bin}), io.Discard)
	defer glues.Close()

	// Execute
	_, err := glues.Of("python")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "python") || !strings.Contains(err.Error(), "lean") {
		t.Errorf("want the glue given for python refused, naming python and lean, got %v", err)
	}
	if _, ok := started(bin, "csdfglue-python"); ok {
		t.Error("want the default of python not started in place of the glue given")
	}
}

func TestLanguageGluesChooseTheModuleByTheLanguageItsHelloReports(t *testing.T) {
	// Setup: -evaluator-module, which names no language, until #431
	// removes it.
	given := csdfbmc.GivenGlues{EvaluatorModule: "csdfbmc.python_glue"}
	glues := csdfbmc.NewLanguageGlues(given, envOf(map[string]string{"PATH": os.Getenv("PATH")}), io.Discard)
	defer glues.Close()

	// Execute
	c, err := glues.Of("python")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if c.Language() != "python" {
		t.Errorf("want the module's glue, of python, got one of %s", c.Language())
	}
}

func TestLanguageGluesStartTheDefaultGlueOfALanguageNoGlueIsGivenFor(t *testing.T) {
	// Setup
	bin, other := t.TempDir(), t.TempDir()
	fakeGlue(t, bin, "csdfglue-lean", "lean")
	given := csdfbmc.GivenGlues{Evaluators: map[string]string{"python": fakeGlue(t, other, "a", "python")}}
	glues := csdfbmc.NewLanguageGlues(given, envOf(map[string]string{"PATH": bin}), io.Discard)
	defer glues.Close()

	// Execute
	c, err := glues.Of("lean")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if c.Language() != "lean" {
		t.Errorf("want the glue of lean, got one of %s", c.Language())
	}
	if args, ok := started(bin, "csdfglue-lean"); !ok || args != "" {
		t.Errorf("want csdfglue-lean started with no argument, got started %v with %q", ok, args)
	}
}

func TestLanguageGluesPreferAGivenGlueToTheDefault(t *testing.T) {
	// Setup
	bin, other := t.TempDir(), t.TempDir()
	fakeGlue(t, bin, "csdfglue-lean", "lean")
	given := csdfbmc.GivenGlues{Evaluators: map[string]string{"lean": fakeGlue(t, other, "a", "lean")}}
	glues := csdfbmc.NewLanguageGlues(given, envOf(map[string]string{"PATH": bin}), io.Discard)
	defer glues.Close()

	// Execute
	_, err := glues.Of("lean")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := started(bin, "csdfglue-lean"); ok {
		t.Error("want the default not started, a given glue reporting lean")
	}
}

func TestLanguageGluesSkipAnEntryOfThePathThatIsNotAbsolute(t *testing.T) {
	// Setup
	bin := t.TempDir()
	fakeGlue(t, bin, "csdfglue-lean", "lean")
	rel, err := filepath.Rel(mustGetwd(t), bin)
	if err != nil {
		t.Fatal(err)
	}
	glues := csdfbmc.NewLanguageGlues(csdfbmc.GivenGlues{}, envOf(map[string]string{"PATH": rel}), io.Discard)
	defer glues.Close()

	// Execute
	_, err = glues.Of("lean")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "csdfglue-lean") {
		t.Errorf("want no glue of lean, the relative entry skipped, named csdfglue-lean, got %v", err)
	}
}

func TestLanguageGluesRefuseALanguageOfAnotherGrammar(t *testing.T) {
	// Setup
	bin := t.TempDir()
	glues := csdfbmc.NewLanguageGlues(csdfbmc.GivenGlues{}, envOf(map[string]string{"PATH": bin}), io.Discard)
	defer glues.Close()

	// Execute
	_, err := glues.Of("../lean")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "[a-z0-9][a-z0-9-]*") {
		t.Errorf("want the language refused by its grammar, got %v", err)
	}
}

func mustGetwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}
