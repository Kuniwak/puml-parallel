package rewrite_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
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
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n)\n' CSDF-POST-MODE predicate\n@enduml\n", name: "a",
			want: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a representation recording no language": {
			source: "@startuml\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n)\n' CSDF-POST-MODE predicate\n@enduml\n", name: "a",
			wantRendering: true,
		},
		"a diagram of no representation recording no language": {
			source: "@startuml\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.RewriteRepresentation(tt.source, tt.name, goGlue, core.PostModePredicate)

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
	want := "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n) \\n ; ; csdfbuiltin.Ne($n', $n)\n' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n"

	// Execute
	got, err := rewrite.RewriteThrough(source, goGlue, core.PostModePredicate)

	// Assert
	if err != nil || got != want {
		t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(want, got))
	}

	// Teardown: nothing to undo.
}

// Each representation recording no post mode is given the line recording
// predicate for it, before @enduml and outside csdf.Unswitch, which keeps
// the lines of a representation as they are; one recording a mode keeps it.
func TestRewriteThroughRecordsTheModeForEachRepresentationRecordingNone(t *testing.T) {
	const head = "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\n[*] --> s\n"
	tests := map[string]struct {
		source string
		mode   core.PostMode
		want   string
	}{
		"no representation recording a post mode (representative value)": {
			source: head + "@enduml\n",
			mode:   core.PostModePredicate,
			want:   head + "' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
		},
		"no representation recording a post mode, given next-state-func for every one (boundary value)": {
			source: head + "@enduml\n",
			mode:   core.PostModeNextStateFunc,
			want:   head + "' CSDF-POST-MODE a next-state-func\n' CSDF-POST-MODE b next-state-func\n@enduml\n",
		},
		"one representation recording one (boundary value)": {
			source: head + "' CSDF-POST-MODE a next-state-func\n@enduml\n",
			mode:   core.PostModePredicate,
			want:   head + "' CSDF-POST-MODE a next-state-func\n' CSDF-POST-MODE b predicate\n@enduml\n",
		},
		"every representation recording one (boundary value)": {
			source: head + "' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
			mode:   core.PostModeNextStateFunc,
			want:   head + "' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.RewriteThrough(tt.source, goGlue, tt.mode)

			// Assert
			if err != nil || got != tt.want {
				t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(tt.want, got))
			}

			// Teardown: nothing to undo.
		})
	}
}
