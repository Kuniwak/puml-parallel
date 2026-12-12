package gluelaunch_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// lifted is f, a post, as the lift WithSpelling gives with no glue named reads
// it in a diagram recording recorded.
func lifted(t *testing.T, f clause.And, recorded *core.Language) (clause.And, error) {
	t.Helper()
	var got clause.And
	err := gluelaunch.WithSpelling(gluelaunch.GivenGlues{}, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
		l, err := lift(f, core.RolePost, recorded)
		got = l.Clause
		return err
	})
	return got, err
}

func TestWithSpellingLiftsByTheLanguageRecorded(t *testing.T) {
	tests := map[string]struct {
		source   string
		recorded *core.Language
		want     string
		wantErr  string
	}{
		"go, refused without its glue, as every language": {source: "csdfbuiltin.Eq($n', csdfbuiltin.Int(0))", recorded: &core.Language{Name: "go", Version: "2"}, wantErr: "go 2"},
		"no language, refused":                            {source: "$n' == 0", recorded: nil, wantErr: "records no language"},
		"another language, refused without it":            {source: "csdfbuiltin.eq($n', 0)", recorded: &core.Language{Name: "python", Version: "2"}, wantErr: "python 2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tt.source)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := lifted(t, f, tt.recorded)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("want an error naming %s, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			text, err := clause.Print(got)
			if err != nil {
				t.Fatal(err)
			}
			if text != tt.want {
				t.Errorf("got %q, want %q", text, tt.want)
			}
		})
	}
}

// noEnv is an environment holding no variable.
func noEnv(string) string { return "" }

// plain is a glue of the protocol of the language python providing no
// rendering.
const plain = `sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"python\"}"; cat > /dev/null'`

func TestWithSpellingLiftAsksTheGlueForRenderingOnlyWhenAForeignDiagramIsMet(t *testing.T) {
	tests := map[string]struct {
		recorded *core.Language
		// wantErr is what the error says; "" for none.
		wantErr string
	}{
		"a diagram of no language, refused without asking a glue":       {recorded: nil, wantErr: "records no language"},
		"a diagram of the Python glue":                                  {recorded: &core.Language{Name: "python", Version: "2"}, wantErr: "rendering"},
		"a diagram of a language no glue given reports, by its default": {recorded: &core.Language{Name: "ja", Version: "2"}, wantErr: "csdfglue-ja"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse("$n' == 0")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = gluelaunch.WithSpelling(gluelaunch.GivenGlues{Evaluators: map[string]string{"python": plain}}, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
				_, err := lift(f, core.RolePost, tt.recorded)
				return err
			})

			// Assert
			if (err != nil) != (tt.wantErr != "") || err != nil && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("want an error saying %q, got %v", tt.wantErr, err)
			}
		})
	}
}

// spelled is f, a post, as the spell WithSpelling gives with no glue named
// writes it back in a diagram recording recorded.
func spelled(t *testing.T, f clause.And, recorded *core.Language) (clause.And, error) {
	t.Helper()
	var got clause.And
	err := gluelaunch.WithSpelling(gluelaunch.GivenGlues{}, noEnv, io.Discard, func(_ coreio.Lift, spell core.Spell) error {
		var err error
		got, err = spell(f, core.RolePost, recorded)
		return err
	})
	return got, err
}

func TestWithSpellingWritesAConstructBackByTheLanguageRecorded(t *testing.T) {
	tests := map[string]struct {
		recorded *core.Language
		want     string
		wantErr  string
	}{
		"no language, as it is":                {recorded: nil, want: "@eq(n', n)"},
		"another language, refused without it": {recorded: &core.Language{Name: "python", Version: "2"}, wantErr: "python 2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := step2test.Clause("@eq(n', n)")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := spelled(t, f, tt.recorded)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("want an error naming %s, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			text, err := clause.Print(got)
			if err != nil {
				t.Fatal(err)
			}
			if text != tt.want {
				t.Errorf("got %q, want %q", text, tt.want)
			}
		})
	}
}

// countedGlue is a glue of the protocol providing no rendering, writing a
// line to starts each time it starts.
func countedGlue(starts string) gluelaunch.GlueCommand {
	return gluelaunch.GlueCommand{Evaluator: `sh -c 'echo started >> ` + starts + `; read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`}
}

func TestWithSpellingByStartsEachGlueItNamesOnce(t *testing.T) {
	python := &core.Language{Name: "python", Version: "2"}
	ja := &core.Language{Name: "ja", Version: "2"}
	tests := map[string]struct {
		// glueFile is the file the glue of each language counts its
		// starts in.
		glueFile   map[string]string
		wantStarts map[string]int
	}{
		"a glue of each language": {glueFile: map[string]string{"python": "python", "ja": "ja"}, wantStarts: map[string]int{"python": 1, "ja": 1}},
		"one glue of both":        {glueFile: map[string]string{"python": "one", "ja": "one"}, wantStarts: map[string]int{"one": 1}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			dir := t.TempDir()
			glueOf := func(l *core.Language) gluelaunch.GlueCommand {
				return countedGlue(filepath.Join(dir, tt.glueFile[l.Name]))
			}
			f, err := clause.Parse("$n' == 0")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			var errs []error
			err = gluelaunch.WithSpellingBy(glueOf, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
				for _, l := range []*core.Language{python, ja, python, ja} {
					_, err := lift(f, core.RolePost, l)
					errs = append(errs, err)
				}
				return nil
			})

			// Assert
			if err != nil {
				t.Fatalf("WithSpellingBy() error = %v", err)
			}
			for i, err := range errs {
				if err == nil || !strings.Contains(err.Error(), "rendering") {
					t.Errorf("lift %d: want an error naming rendering, got %v", i, err)
				}
			}
			for glue, want := range tt.wantStarts {
				got, err := os.ReadFile(filepath.Join(dir, glue))
				if err != nil {
					t.Fatal(err)
				}
				if n := strings.Count(string(got), "started"); n != want {
					t.Errorf("the glue %s started %d times, want %d", glue, n, want)
				}
			}
		})
	}
}

// A language glueOf names no glue of is read through csdfglue-LANG on the
// PATH, as a tool given no glue of it reads it (LanguageGlues).
func TestWithSpellingByStartsCsdfglueLangOnThePathOfALanguageItNamesNoGlueOf(t *testing.T) {
	// Setup
	dir := t.TempDir()
	gluetest.FakeGlue(t, dir, "csdfglue-ja", "ja")
	env := func(name string) string { return map[string]string{"PATH": dir}[name] }
	f, err := clause.Parse("$n' == 0")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = gluelaunch.WithSpellingBy(func(*core.Language) gluelaunch.GlueCommand { return gluelaunch.GlueCommand{} }, env, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
		_, err := lift(f, core.RolePost, &core.Language{Name: "ja", Version: "2"})
		return err
	})

	// Assert
	if _, started := gluetest.Started(dir, "csdfglue-ja"); !started {
		t.Errorf("want csdfglue-ja on the PATH started, got %v", err)
	}
}
