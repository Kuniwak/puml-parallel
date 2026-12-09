package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/google/go-cmp/cmp"
)

// goGlue gives the Go glue of every language.
var goGlue = rewrite.Only(gomarkers.Glue{}, gomarkers.Reads)

func TestRewriteRepresentation(t *testing.T) {
	tests := map[string]struct {
		source, name, want string
		wantRendering      bool
	}{
		"a representation recording its language": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n)\n@enduml\n", name: "a",
			want: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"a representation recording no language": {
			source: "@startuml\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n)\n@enduml\n", name: "a",
			wantRendering: true,
		},
		"a diagram of no representation recording no language": {
			source: "@startuml\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n)\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.RewriteRepresentation(strings.NewReader(tt.source), tt.name, goGlue)

			// Assert
			var r *rendering.Error
			if got != tt.want || errors.As(err, &r) != tt.wantRendering {
				t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(tt.want, got))
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestRewriteThroughRewritesEachRepresentation(t *testing.T) {
	// Setup
	source := "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n) \\n ; ; @ne(n', n)\n@enduml\n"
	want := "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n) \\n ; ; csdfbuiltin.Ne($n', $n)\n@enduml\n"

	// Execute
	got, err := rewrite.RewriteThrough(strings.NewReader(source), goGlue)

	// Assert
	if err != nil || got != want {
		t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(want, got))
	}

	// Teardown: nothing to undo.
}
