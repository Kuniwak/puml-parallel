package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/google/go-cmp/cmp"
)

// goGlue gives the Go glue of every language.
var goGlue = rewrite.Only(markers.Glue{}, markers.Reads)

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
			got, err := rewrite.RewriteRepresentation(strings.NewReader(tt.source), tt.name, goGlue, core.PostModePredicate)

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
	got, err := rewrite.RewriteThrough(strings.NewReader(source), goGlue, nil)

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
	nextStateFunc := core.PostModeNextStateFunc
	tests := map[string]struct {
		source  string
		given   *core.PostMode
		want    string
		wantErr string
	}{
		"no representation recording a post mode, none given (representative value)": {
			source: head + "@enduml\n",
			want:   head + "' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
		},
		"no representation recording a post mode, given next-state-func for every one (boundary value)": {
			source: head + "@enduml\n",
			given:  &nextStateFunc,
			want:   head + "' CSDF-POST-MODE a next-state-func\n' CSDF-POST-MODE b next-state-func\n@enduml\n",
		},
		"one representation recording one, none given, the other given the same (boundary value)": {
			source: head + "' CSDF-POST-MODE a next-state-func\n@enduml\n",
			want:   head + "' CSDF-POST-MODE a next-state-func\n' CSDF-POST-MODE b next-state-func\n@enduml\n",
		},
		"two representations recording different modes, refused (boundary value)": {
			source:  head + "' CSDF-POST-MODE a next-state-func\n' CSDF-POST-MODE b predicate\n@enduml\n",
			wantErr: "the representation a records ' CSDF-POST-MODE next-state-func, but b records predicate; one diagram has one post mode",
		},
		"every representation recording one (boundary value)": {
			source: head + "' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
			want:   head + "' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
		},
		"a representation recording another mode than the one given, refused (boundary value)": {
			source:  head + "' CSDF-POST-MODE b predicate\n@enduml\n",
			given:   &nextStateFunc,
			wantErr: "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.RewriteThrough(strings.NewReader(tt.source), goGlue, tt.given)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want one saying %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(tt.want, got))
			}

			// Teardown: nothing to undo.
		})
	}
}
