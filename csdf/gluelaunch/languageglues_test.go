package gluelaunch_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

// A language is served by the glue given for it, else by its default on
// the PATH, starting no glue it is not served by.
func TestLanguageGluesChooseTheGlueOfALanguage(t *testing.T) {
	type glueOf struct{ name, reports string }
	tests := map[string]struct {
		given       map[string]glueOf
		defaults    []string
		wantStarted map[string]string
		notStarted  []string
	}{
		"the glue given, no other": {
			given:       map[string]glueOf{"python": {"a", "python"}, "lean": {"b", "lean"}},
			wantStarted: map[string]string{"b": ""},
			notStarted:  []string{"a"},
		},
		"the default, no glue given for the language": {
			given:       map[string]glueOf{"python": {"a", "python"}},
			defaults:    []string{"lean"},
			wantStarted: map[string]string{"csdfglue-lean": ""},
			notStarted:  []string{"a"},
		},
		"the glue given, before the default": {
			given:       map[string]glueOf{"lean": {"a", "lean"}},
			defaults:    []string{"lean"},
			wantStarted: map[string]string{"a": ""},
			notStarted:  []string{"csdfglue-lean"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: one directory, the PATH, holding the glues given and
			// the defaults.
			dir := t.TempDir()
			given := gluelaunch.GivenGlues{Evaluators: protocol.Lines{}}
			for lang, g := range tc.given {
				given.Evaluators[lang] = gluetest.FakeGlue(t, dir, g.name, g.reports)
			}
			for _, lang := range tc.defaults {
				gluetest.FakeGlue(t, dir, "csdfglue-"+lang, lang)
			}
			glues := gluelaunch.NewLanguageGlues(given, envOf(map[string]string{"PATH": dir}), io.Discard)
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
			for name, want := range tc.wantStarted {
				if args, ok := gluetest.Started(dir, name); !ok || args != want {
					t.Errorf("want %s started with %q, got started %v with %q", name, want, ok, args)
				}
			}
			for _, name := range tc.notStarted {
				if _, ok := gluetest.Started(dir, name); ok {
					t.Errorf("want %s not started", name)
				}
			}
		})
	}
}

// A language no glue is found for, the PATH's entries not absolute
// skipped, and a language of another grammar are refused.
func TestLanguageGluesRefuseALanguageTheyCannotServe(t *testing.T) {
	bin := t.TempDir()
	gluetest.FakeGlue(t, bin, "csdfglue-lean", "lean")
	rel, err := filepath.Rel(mustGetwd(t), bin)
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		path, language, wantSaid string
	}{
		"an entry of the PATH not absolute": {path: rel, language: "lean", wantSaid: "csdfglue-lean"},
		"a language of another grammar":     {path: bin, language: "../lean", wantSaid: "[a-z0-9][a-z0-9-]*"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			glues := gluelaunch.NewLanguageGlues(gluelaunch.GivenGlues{}, envOf(map[string]string{"PATH": tc.path}), io.Discard)
			defer glues.Close()

			// Execute
			_, err := glues.Of(tc.language)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.wantSaid) {
				t.Errorf("want an error holding %q, got %v", tc.wantSaid, err)
			}
		})
	}
}

func TestLanguageGluesStartNoGlueUntilALanguageIsAsked(t *testing.T) {
	// Setup
	dir := t.TempDir()
	given := gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": gluetest.FakeGlue(t, dir, "a", "python")}}

	// Execute
	glues := gluelaunch.NewLanguageGlues(given, envOf(nil), io.Discard)
	err := glues.Close()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := gluetest.Started(dir, "a"); ok {
		t.Error("want no glue started, none asked")
	}
}

func TestLanguageGluesRefuseAGlueGivenForALanguageItsHelloDoesNotReport(t *testing.T) {
	// Setup
	bin, dir := t.TempDir(), t.TempDir()
	gluetest.FakeGlue(t, bin, "csdfglue-python", "python")
	given := gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": gluetest.FakeGlue(t, dir, "a", "lean")}}
	glues := gluelaunch.NewLanguageGlues(given, envOf(map[string]string{"PATH": bin}), io.Discard)
	defer glues.Close()

	// Execute
	_, err := glues.Of("python")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "python") || !strings.Contains(err.Error(), "lean") {
		t.Errorf("want the glue given for python refused, naming python and lean, got %v", err)
	}
	if _, ok := gluetest.Started(bin, "csdfglue-python"); ok {
		t.Error("want the default of python not started in place of the glue given")
	}
}

func TestLanguageGluesChooseTheModuleByTheLanguageItsHelloReports(t *testing.T) {
	// Setup: -evaluator-module, which names no language, until #431
	// removes it.
	given := gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.python_glue"}
	glues := gluelaunch.NewLanguageGlues(given, envOf(map[string]string{"PATH": os.Getenv("PATH")}), io.Discard)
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

func mustGetwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}

// ForEveryLanguage gives the same glues for every language.
func TestForEveryLanguageIsTheGluesWhateverTheLanguage(t *testing.T) {
	tests := map[string]string{"a language": "ja", "another": "en", "none": ""}
	for name, language := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			g := gluelaunch.GivenGlues{Evaluators: protocol.Lines{"ja": "csdfglue-ja"}}

			// Execute
			got := g.ForEveryLanguage(language)

			// Assert
			if diff := cmp.Diff(g, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
