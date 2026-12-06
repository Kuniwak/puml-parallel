package rendering_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestConjuncts(t *testing.T) {
	goLanguage := core.Language{Name: "go", Version: "2"}
	tests := map[string]struct {
		text     string
		recorded core.Language
		want     int
		wantErr  string
	}{
		"a conjunction of the glue's (representative value)": {text: "$a > 0 && $b > 0", recorded: goLanguage, want: 2},
		"one atom (lower boundary value)":                    {text: "$a > 0", recorded: goLanguage, want: 1},
		"a conjunction in parentheses is one":                {text: "($a > 0 && $b > 0) || $c", recorded: goLanguage, want: 1},
		"a marker is one":                                    {text: "csdfbuiltin.Eq($n', $n) && $a > 0 && $b > 0", recorded: goLanguage, want: 3},
		"text the glue does not parse is one":                {text: "$a は 0 ∧ $b は 0", recorded: goLanguage, want: 1},
		"another language":                                   {text: "$a > 0", recorded: core.Language{Name: "python", Version: "2"}, wantErr: "the diagram records the language python, but the glue given reads go"},
		"the tools' own syntax":                              {text: "@eq(n', n)", recorded: goLanguage, wantErr: "csdflint -rewrite"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := step2test.Clause(tt.text)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := rendering.Conjuncts(gomarkers.Glue{}, f, core.RoleGuard, tt.recorded)

			// Verify
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("got %v; want an error holding %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("got %d, %v; want %d", got, err, tt.want)
			}
		})
	}
}
