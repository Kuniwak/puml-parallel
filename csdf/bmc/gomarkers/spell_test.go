package gomarkers_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// otherSpell spells every clause as one atom "OTHER", as a glue of
// another language would.
func otherSpell(clause.And, core.Role, *core.Language) (clause.And, error) {
	return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text("OTHER")}}}}, nil
}

func TestSpellRecordedWritesBackByTheLanguageRecorded(t *testing.T) {
	tests := map[string]struct {
		recorded *core.Language
		want     string
	}{
		"go, by the Go glue's table": {recorded: &core.Language{Name: "go", Version: gomarkers.Markers}, want: "$n < 2\ncsdfbuiltin.Eq($m', $m)"},
		"another language, by other": {recorded: &core.Language{Name: "python", Version: "2"}, want: "OTHER"},
		"no language, as it is":      {recorded: nil, want: "$n < 2\n@eq(m', m)"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := step2test.Clause("$n < 2 ∧ @eq(m', m)")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := gomarkers.SpellRecorded(otherSpell)(f, core.RolePost, tt.recorded)

			// Assert
			if err != nil {
				t.Fatalf("SpellRecorded() error = %v", err)
			}
			var texts []string
			for _, c := range got.Conjuncts {
				text, err := clause.Print(clause.And{Conjuncts: []clause.Formula{c}})
				if err != nil {
					t.Fatal(err)
				}
				texts = append(texts, text)
			}
			if d := cmp.Diff(tt.want, strings.Join(texts, "\n")); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
