package rendering_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestRewriteClauseSpellsOnlyAClauseToRewrite(t *testing.T) {
	tests := map[string]struct {
		text                  string
		deprecated, migrating bool
		want                  string
		wantOK                bool
	}{
		"a builtin is spelled as a marker (representative value)": {
			text: "@eq(n', n) ∧ $n > 0", deprecated: true, want: "csdfbuiltin.Eq($n', $n) && $n > 0", wantOK: true,
		},
		"a marker is rendered again when migrating (representative value)": {
			text: "csdfbuiltin.Eq($n', $n)", migrating: true, want: "csdfbuiltin.Eq($n', $n)", wantOK: true,
		},
		"an access is spelled as index and field": {
			text: "@at(m'[k], A) ∧ @eq(n', m[r.k].f)", deprecated: true,
			want: `csdfbuiltin.At(csdfbuiltin.Index($m', $k), "A") && csdfbuiltin.Eq($n', csdfbuiltin.Field(csdfbuiltin.Index($m, csdfbuiltin.Field($r, "k")), "f"))`, wantOK: true,
		},
		"a clause with neither is left as it is (lower boundary value)": {
			text: "csdfbuiltin.Eq($n', $n)",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := step2test.Clause(tt.text)
			if err != nil {
				t.Fatal(err)
			}
			l := gomarkers.Glue{}.Language()

			// Execute
			got, ok, err := rendering.RewriteClause(gomarkers.Glue{}, gomarkers.Markers, f, core.RolePost, &l, tt.deprecated, tt.migrating)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("want %q, %v, got %q, %v", tt.want, tt.wantOK, got, ok)
			}
		})
	}
}

func TestRewriteClauseRefusesADiagramRecordingAnotherLanguage(t *testing.T) {
	// Setup
	f, err := step2test.Clause("csdfbuiltin.eq($n', 0)")
	if err != nil {
		t.Fatal(err)
	}
	python := core.Language{Name: "python", Version: "1"}

	// Execute
	_, _, err = rendering.RewriteClause(gomarkers.Glue{}, python.Version, f, core.RolePost, &python, false, true)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the diagram records the language python, but the glue given reads go") {
		t.Errorf("want both languages named, got %v", err)
	}
}
