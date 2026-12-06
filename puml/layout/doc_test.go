package layout

import (
	"strings"
	"testing"
)

func TestReadDocReadsADocOfThisKindAndVersion(t *testing.T) {
	// Setup
	raw := []byte(`{"kind": "puml-layout", "version": 2, "width": 10, "groups": []}`)

	// Execute
	doc, err := ReadDoc(raw)

	// Assert
	if err != nil || doc.Kind != DocKind || doc.Version != DocVersion || doc.Width != 10 {
		t.Errorf("ReadDoc = %+v, %v; want the doc of width 10", doc, err)
	}
}

func TestReadDocRefuses(t *testing.T) {
	tests := map[string]struct {
		raw  string
		want string
	}{
		"no JSON":            {raw: "@startuml\n@enduml\n", want: "the input is no JSON pumllayout writes: invalid character '@' looking for beginning of value"},
		"another kind":       {raw: `{"kind": "csdf-syntax-tree", "version": 1}`, want: `the input is of the kind "csdf-syntax-tree", not "puml-layout"`},
		"a version to come":  {raw: `{"kind": "puml-layout", "version": 3}`, want: "the input is of version 3, and this package reads version 2"},
		"the version before": {raw: `{"kind": "puml-layout", "version": 1}`, want: "the input is of version 1, and this package reads version 2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadDoc([]byte(tt.raw))

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestSourceIncluderReadsWhatTheSourceRecordedAndRefusesTheRest(t *testing.T) {
	src := Source{Name: "d.puml", Includes: []Included{{From: "d.puml", Path: "a.puml", Name: "lib/a.puml", Text: "x"}}}
	tests := map[string]struct {
		from, path, wantName, wantErr string
	}{
		"an !include recorded":                  {from: "d.puml", path: "a.puml", wantName: "lib/a.puml"},
		"the same path in another file, not it": {from: "lib/a.puml", path: "a.puml", wantErr: `"a.puml" in "lib/a.puml"`},
		"an !include the source did not read":   {from: "d.puml", path: "b.puml", wantErr: `"b.puml"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, _, err := src.Includer()(tt.from, tt.path)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("want an error telling %s, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || got != tt.wantName {
				t.Errorf("got %q, %v, want %q", got, err, tt.wantName)
			}
		})
	}
}
