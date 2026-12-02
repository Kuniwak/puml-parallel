package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rewrite"
	"github.com/google/go-cmp/cmp"
)

func TestRewriteRaisesAMarkerVersionTheGlueStillReads(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"an older version with a marker and a builtin (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\na --> a : e ; ; @eq(n', n)\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\na --> a : e ; ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"the version the glue renders is left as it is (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"a guard of a directive, placed at the directive (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : m ; K ⇸ T\n[*] --> a\nnote as constraints\n  constrain E?k ; @in(k, m)\nend note\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : m ; K ⇸ T\n[*] --> a\nnote as constraints\n  constrain E?k ; csdfbuiltin.In($k, $m)\nend note\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(tt.source, gomarkers.Glue{}, []string{"0", "1"})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRewriteRefusesAMarkerInADiagramRecordingNoLanguage(t *testing.T) {
	// Execute
	_, err := rewrite.Rewrite("@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) ∧ @eq(n', n')\n@enduml\n", gomarkers.Glue{}, []string{"1"})

	// Assert
	var r *rendering.Error
	if !errors.As(err, &r) || !strings.Contains(err.Error(), "records no language") {
		t.Errorf("want a *rendering.Error saying the diagram records no language, got %v", err)
	}
}
