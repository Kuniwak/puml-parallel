package layout

import (
	"bytes"
	"strings"
	"testing"
)

func TestReadDocReadsADocOfThisKindAndVersion(t *testing.T) {
	// Setup
	raw := []byte(`{"kind": "puml-layout", "version": 2, "width": 10, "groups": []}`)

	// Execute
	doc, err := ReadDoc(bytes.NewReader(raw))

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
		"no JSON":            {raw: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n", want: "the input is no JSON pumllayout writes: invalid character '@' looking for beginning of value"},
		"another kind":       {raw: `{"kind": "csdf-syntax-tree", "version": 1}`, want: `the input is of the kind "csdf-syntax-tree", not "puml-layout"`},
		"a version to come":  {raw: `{"kind": "puml-layout", "version": 3}`, want: "the input is of version 3, and this package reads version 2"},
		"the version before": {raw: `{"kind": "puml-layout", "version": 1}`, want: "the input is of version 1, and this package reads version 2"},
		"a path not as Seg says, named where it is": {
			raw:  withPath(`[{"op": "M", "pts": [{"x": 0, "y": 0}]}, {"op": "C", "pts": [{"x": 1, "y": 1}]}]`),
			want: `groups[0] (lnk0001) shapes[1] d[1]: the segment "C" has 1 point(s), not 3`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadDoc(strings.NewReader(tt.raw))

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

func TestCheckPathAcceptsAPathAsSegSays(t *testing.T) {
	// Setup
	at := Point{X: 1, Y: 1}
	d := []Seg{{Op: "M", Pts: []Point{at}}, {Op: "L", Pts: []Point{at}}, {Op: "C", Pts: []Point{at, at, at}}}

	// Execute
	err := CheckPath(d)

	// Assert
	if err != nil {
		t.Errorf("CheckPath() = %v, want nil", err)
	}
}

func TestCheckPathRefuses(t *testing.T) {
	at := Point{X: 1, Y: 1}
	tests := map[string]struct {
		d    []Seg
		want string
	}{
		"no segment":                    {d: nil, want: "d: a path of no segment"},
		"a start with no M":             {d: []Seg{{Op: "L", Pts: []Point{at}}}, want: `d[0]: a path starts with the segment "L", not "M"`},
		"a start of no op":              {d: []Seg{{Pts: []Point{at}}}, want: `d[0]: a path starts with the segment "", not "M"`},
		"a segment of an op of no path": {d: []Seg{{Op: "M", Pts: []Point{at}}, {Op: "Z"}}, want: `d[1]: the segment "Z" is none of "M", "L" and "C"`},
		"a segment short of points":     {d: []Seg{{Op: "M", Pts: []Point{at}}, {Op: "C", Pts: []Point{at}}}, want: `d[1]: the segment "C" has 1 point(s), not 3`},
		"a segment of no points":        {d: []Seg{{Op: "M"}}, want: `d[0]: the segment "M" has 0 point(s), not 1`},
		"a segment of points too many":  {d: []Seg{{Op: "M", Pts: []Point{at, at}}}, want: `d[0]: the segment "M" has 2 point(s), not 1`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := CheckPath(tt.d)

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestCheckPaths(t *testing.T) {
	at := Point{X: 1, Y: 1}
	line := func(d ...Seg) Shape { return Shape{Kind: "path", Part: PartLine, D: d} }
	tests := map[string]struct {
		groups []Group
		want   string
	}{
		"no group": {groups: nil, want: ""},
		"paths as Seg says, and shapes of other kinds": {
			groups: []Group{{ID: "a", Shapes: []Shape{{Kind: "rect"}, line(Seg{Op: "M", Pts: []Point{at}})}}},
			want:   "",
		},
		"the first path not as Seg says, named where it is": {
			groups: []Group{
				{ID: "a", Shapes: []Shape{line(Seg{Op: "M", Pts: []Point{at}})}},
				{ID: "b", Shapes: []Shape{{Kind: "text"}, line(), line(Seg{Op: "L"})}},
			},
			want: "groups[1] (b) shapes[1] d: a path of no segment",
		},
		"a group of no ID": {
			groups: []Group{{Shapes: []Shape{line()}}},
			want:   "groups[0] () shapes[0] d: a path of no segment",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := CheckPaths(tt.groups)

			// Assert
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("CheckPaths() = %q, want %q", got, tt.want)
			}
		})
	}
}
