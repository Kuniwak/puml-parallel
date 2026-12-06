package layout

import "testing"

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

// withPath is a drawing of one link whose second shape is a path of the
// segments d, as JSON.
func withPath(d string) string {
	return `{"kind": "puml-layout", "version": 2, "groups": [{"class": "link", "id": "lnk0001", "shapes": [` +
		`{"kind": "text", "part": ""}, {"kind": "path", "part": "line", "d": ` + d + `}]}]}`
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
		"a path of no segment": {
			raw:  withPath(`[]`),
			want: "groups[0] (lnk0001) shapes[1] d: a path of no segment",
		},
		"a path starting with no M": {
			raw:  withPath(`[{"op": "L", "pts": [{"x": 1, "y": 1}]}]`),
			want: `groups[0] (lnk0001) shapes[1] d[0]: a path starts with the segment "L", not "M"`,
		},
		"a segment of an op of no path": {
			raw:  withPath(`[{"op": "M", "pts": [{"x": 0, "y": 0}]}, {"op": "Z", "pts": []}]`),
			want: `groups[0] (lnk0001) shapes[1] d[1]: the segment "Z" is none of "M", "L" and "C"`,
		},
		"a segment short of points": {
			raw:  withPath(`[{"op": "M", "pts": [{"x": 0, "y": 0}]}, {"op": "C", "pts": [{"x": 1, "y": 1}]}]`),
			want: `groups[0] (lnk0001) shapes[1] d[1]: the segment "C" has 1 point(s), not 3`,
		},
		"a segment of points too many": {
			raw:  withPath(`[{"op": "M", "pts": [{"x": 0, "y": 0}, {"x": 1, "y": 1}]}]`),
			want: `groups[0] (lnk0001) shapes[1] d[0]: the segment "M" has 2 point(s), not 1`,
		},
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

// recorded is a source that recorded one !include, of a.puml in d.puml.
var recorded = Source{Name: "d.puml", Includes: []Included{{From: "d.puml", Path: "a.puml", Name: "lib/a.puml", Text: "x"}}}

func TestSourceIncluderReadsWhatTheSourceRecorded(t *testing.T) {
	// Setup
	include := recorded.Includer()

	// Execute
	name, text, err := include("d.puml", "a.puml")

	// Assert
	if err != nil || name != "lib/a.puml" || string(text) != "x" {
		t.Errorf("read %q, %q, %v, want %q, %q", name, text, err, "lib/a.puml", "x")
	}
}

func TestSourceIncluderRefuses(t *testing.T) {
	tests := map[string]struct {
		from, path, want string
	}{
		"the same path in another file, not it": {from: "lib/a.puml", path: "a.puml", want: `the source of the drawing holds no !include "a.puml" in "lib/a.puml"`},
		"an !include the source did not read":   {from: "d.puml", path: "b.puml", want: `the source of the drawing holds no !include "b.puml" in "d.puml"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			include := recorded.Includer()

			// Execute
			_, _, err := include(tt.from, tt.path)

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
