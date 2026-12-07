package csdfbmc_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// lifted is f, a post, as the lift WithSpelling gives with no glue named reads
// it in a diagram recording recorded.
func lifted(t *testing.T, f clause.And, recorded *core.Language) (clause.And, error) {
	t.Helper()
	var got clause.And
	err := csdfbmc.WithSpelling(csdfbmc.GlueCommand{}, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
		var err error
		got, err = lift(f, core.RolePost, recorded)
		return err
	})
	return got, err
}

func TestWithSpellingLiftReadsTheGoGluesMarkersInProcess(t *testing.T) {
	// Setup
	marker, err := clause.Parse("csdfbuiltin.Eq($n', csdfbuiltin.Int(0))")
	if err != nil {
		t.Fatal(err)
	}
	want, err := step2test.Clause("@eq(n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := lifted(t, marker, &core.Language{Name: "go", Version: "2"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestWithSpellingLiftReadsADiagramRecordingNoLanguageAsWritten(t *testing.T) {
	// Setup
	f, err := clause.Parse("$n' == 0")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := lifted(t, f, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(f, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestWithSpellingLiftRefusesAnotherLanguageWithoutItsGlue(t *testing.T) {
	// Setup
	f, err := clause.Parse("csdfbuiltin.eq($n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = lifted(t, f, &core.Language{Name: "python", Version: "2"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "python 2") || !strings.Contains(err.Error(), "-evaluator-module") {
		t.Errorf("want an error naming python 1 and the options, got %v", err)
	}
}

// noEnv is an environment holding no variable.
func noEnv(string) string { return "" }

// plain is a glue of the protocol providing no rendering.
const plain = `sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`

func TestWithSpellingLiftAsksTheGlueForRenderingOnlyWhenAForeignDiagramIsMet(t *testing.T) {
	tests := map[string]struct {
		recorded *core.Language
		wantErr  bool
	}{
		"a diagram of the Go glue":     {recorded: &core.Language{Name: "go", Version: "2"}},
		"a diagram of no language":     {recorded: nil},
		"a diagram of the Python glue": {recorded: &core.Language{Name: "python", Version: "2"}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse("$n' == 0")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = csdfbmc.WithSpelling(csdfbmc.GlueCommand{Evaluator: plain}, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
				_, err := lift(f, core.RolePost, tt.recorded)
				return err
			})

			// Assert
			if (err != nil) != tt.wantErr {
				t.Errorf("want an error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr && !strings.Contains(err.Error(), "rendering") {
				t.Errorf("want rendering named, got %v", err)
			}
		})
	}
}

func TestWithSpellingLiftStartsAGlueProvidingNoRenderingOnce(t *testing.T) {
	// Setup
	starts := filepath.Join(t.TempDir(), "starts")
	counted := `sh -c 'echo started >> ` + starts + `; read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`
	f, err := clause.Parse("$n' == 0")
	if err != nil {
		t.Fatal(err)
	}
	python := &core.Language{Name: "python", Version: "2"}

	// Execute
	var errs []error
	err = csdfbmc.WithSpelling(csdfbmc.GlueCommand{Evaluator: counted}, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
		for range 2 {
			_, err := lift(f, core.RolePost, python)
			errs = append(errs, err)
		}
		return nil
	})

	// Assert
	if err != nil {
		t.Fatalf("WithSpelling() error = %v", err)
	}
	for i, err := range errs {
		if err == nil || !strings.Contains(err.Error(), "rendering") {
			t.Errorf("lift %d: want an error naming rendering, got %v", i, err)
		}
	}
	got, err := os.ReadFile(starts)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(got), "started"); n != 1 {
		t.Errorf("the glue started %d times, want once", n)
	}
}

// spelled is f, a post, as the spell WithSpelling gives with no glue named
// writes it back in a diagram recording recorded.
func spelled(t *testing.T, f clause.And, recorded *core.Language) (clause.And, error) {
	t.Helper()
	var got clause.And
	err := csdfbmc.WithSpelling(csdfbmc.GlueCommand{}, noEnv, io.Discard, func(_ coreio.Lift, spell core.Spell) error {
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
		"go, by the Go glue's table":           {recorded: &core.Language{Name: "go", Version: "2"}, want: "csdfbuiltin.Eq($n', $n)"},
		"no language, as it is":                {recorded: nil, want: "@eq(n', n)"},
		"another language, refused without it": {recorded: &core.Language{Name: "python", Version: "2"}, wantErr: "-evaluator-module"},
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
func countedGlue(starts string) csdfbmc.GlueCommand {
	return csdfbmc.GlueCommand{Evaluator: `sh -c 'echo started >> ` + starts + `; read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`}
}

func TestWithSpellingByStartsEachGlueItNamesOnce(t *testing.T) {
	python := &core.Language{Name: "python", Version: "2"}
	ja := &core.Language{Name: "ja", Version: "2"}
	tests := map[string]struct {
		sameGlue   bool
		wantStarts map[string]int
	}{
		"a glue of each language": {sameGlue: false, wantStarts: map[string]int{"python": 1, "ja": 1}},
		"one glue of both":        {sameGlue: true, wantStarts: map[string]int{"python": 1, "ja": 0}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			dir := t.TempDir()
			glueOf := func(l *core.Language) csdfbmc.GlueCommand {
				if tt.sameGlue {
					return countedGlue(filepath.Join(dir, "python"))
				}
				return countedGlue(filepath.Join(dir, l.Name))
			}
			f, err := clause.Parse("$n' == 0")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = csdfbmc.WithSpellingBy(glueOf, noEnv, io.Discard, func(lift coreio.Lift, _ core.Spell) error {
				for _, l := range []*core.Language{python, ja, python, ja} {
					_, _ = lift(f, core.RolePost, l)
				}
				return nil
			})

			// Assert
			if err != nil {
				t.Fatalf("WithSpellingBy() error = %v", err)
			}
			for glue, want := range tt.wantStarts {
				got, _ := os.ReadFile(filepath.Join(dir, glue))
				if n := strings.Count(string(got), "started"); n != want {
					t.Errorf("the glue %s started %d times, want %d", glue, n, want)
				}
			}
		})
	}
}
