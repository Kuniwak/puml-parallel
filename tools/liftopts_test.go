package tools_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

// lifted is f, a post, as the lift WithLift gives with no glue named reads
// it in a diagram recording recorded.
func lifted(t *testing.T, f clause.And, recorded *core.Language) (clause.And, error) {
	t.Helper()
	var got clause.And
	err := tools.WithLift(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(lift coreio.Lift) error {
		var err error
		got, err = lift(f, core.RolePost, recorded)
		return err
	})
	return got, err
}

func TestWithLiftReadsTheGoGluesMarkersInProcess(t *testing.T) {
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

func TestWithLiftReadsADiagramRecordingNoLanguageAsWritten(t *testing.T) {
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

func TestWithLiftRefusesAnotherLanguageWithoutItsGlue(t *testing.T) {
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

// plain is a glue of the protocol providing no rendering.
const plain = `sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`

func TestWithLiftAsksTheGlueForRenderingOnlyWhenAForeignDiagramIsMet(t *testing.T) {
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
			err = tools.WithLift(csdfbmc.GlueCommand{Evaluator: plain}, cli.SpyProcInout().New(), func(lift coreio.Lift) error {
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

func TestWithLiftStartsAGlueProvidingNoRenderingOnce(t *testing.T) {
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
	err = tools.WithLift(csdfbmc.GlueCommand{Evaluator: counted}, cli.SpyProcInout().New(), func(lift coreio.Lift) error {
		for range 2 {
			_, err := lift(f, core.RolePost, python)
			errs = append(errs, err)
		}
		return nil
	})

	// Assert
	if err != nil {
		t.Fatalf("WithLift() error = %v", err)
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
	err := tools.WithSpelling(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(_ coreio.Lift, spell core.Spell) error {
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
