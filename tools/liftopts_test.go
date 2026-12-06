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

func TestWithLift(t *testing.T) {
	tests := map[string]struct {
		post     string
		recorded *core.Language
		// want is the post lifted, written with the @ builtins.
		want string
	}{
		"the Go glue's markers, read in-process": {
			post:     "csdfbuiltin.Eq($n', csdfbuiltin.Int(0))",
			recorded: &core.Language{Name: "go", Version: "2"},
			want:     "@eq(n', 0)",
		},
		"a diagram recording no language, read as written": {
			post: "$n' == 0",
			want: "$n' == 0",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tt.post)
			if err != nil {
				t.Fatal(err)
			}
			want, err := step2test.Clause(tt.want)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := lifted(t, f, tt.recorded)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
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
		t.Errorf("want an error naming python 2 and the options, got %v", err)
	}
}

// plain is a glue of the protocol providing no rendering.
const plain = `sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`

func TestWithLiftAsksTheGlueForRenderingOnlyWhenAForeignDiagramIsMet(t *testing.T) {
	tests := map[string]struct {
		recorded *core.Language
		// wantErr is what the error says; "" for none.
		wantErr string
	}{
		"a diagram of the Go glue":     {recorded: &core.Language{Name: "go", Version: "2"}},
		"a diagram of no language":     {recorded: nil},
		"a diagram of the Python glue": {recorded: &core.Language{Name: "python", Version: "2"}, wantErr: "rendering"},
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
			if (err != nil) != (tt.wantErr != "") || err != nil && !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("want an error saying %q, got %v", tt.wantErr, err)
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
