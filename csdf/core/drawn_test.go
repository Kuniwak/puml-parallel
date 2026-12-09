package core_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

var twoFiles = []core.Position{{File: "a.puml", Line: 3}, {File: "local/B.puml", Line: 7}}

func TestWhereNamesEachPositionInOrder(t *testing.T) {
	tests := map[string]struct {
		drawn     []core.Position
		where     string
		drawnNote string
	}{
		"none":     {drawn: nil, where: "", drawnNote: ""},
		"one":      {drawn: twoFiles[:1], where: "a.puml:L3", drawnNote: " (a.puml:L3)"},
		"two":      {drawn: twoFiles, where: "a.puml:L3, local/B.puml:L7", drawnNote: " (a.puml:L3, local/B.puml:L7)"},
		"standard": {drawn: []core.Position{{File: "-", Line: 1}}, where: "-:L1", drawnNote: " (-:L1)"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			where, note := core.Where(tt.drawn), core.DrawnNote(tt.drawn)

			// Assert
			if where != tt.where || note != tt.drawnNote {
				t.Errorf("got Where %q DrawnNote %q, want %q %q", where, note, tt.where, tt.drawnNote)
			}
		})
	}
}

func TestLineInIsTheLineOfTheFirstPositionInTheFile(t *testing.T) {
	tests := map[string]struct {
		drawn []core.Position
		file  string
		want  int
	}{
		"none":                {drawn: nil, file: "a.puml", want: 0},
		"the first file":      {drawn: twoFiles, file: "a.puml", want: 3},
		"the second file":     {drawn: twoFiles, file: "local/B.puml", want: 7},
		"another file":        {drawn: twoFiles, file: "c.puml", want: 0},
		"twice in one file":   {drawn: []core.Position{{File: "a.puml", Line: 9}, {File: "a.puml", Line: 2}}, file: "a.puml", want: 9},
		"a name not the same": {drawn: twoFiles, file: "B.puml", want: 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.LineIn(tt.drawn, tt.file)

			// Assert
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDrawnAtIsNoneForNoLine(t *testing.T) {
	tests := map[string]struct {
		line int
		want []core.Position
	}{
		"no line": {line: 0, want: nil},
		"a line":  {line: 4, want: []core.Position{{File: "a.puml", Line: 4}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.DrawnAt("a.puml", tt.line)

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestPositionsOfReadsWhatPositionDocsOfWrites(t *testing.T) {
	tests := map[string]struct {
		drawn []core.Position
		docs  []core.PositionDoc
	}{
		"none": {drawn: nil, docs: []core.PositionDoc{}},
		"two":  {drawn: twoFiles, docs: []core.PositionDoc{{File: "a.puml", Line: 3}, {File: "local/B.puml", Line: 7}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			docs := core.PositionDocsOf(tt.drawn)
			back := core.PositionsOf(docs)

			// Assert
			if diff := cmp.Diff(tt.docs, docs); diff != "" {
				t.Errorf("PositionDocsOf (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.drawn, back); diff != "" {
				t.Errorf("PositionsOf (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOwnFileIsWhereTheStartEdgeWasDrawn(t *testing.T) {
	tests := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"drawn":         {d: &core.Diagram{InitDrawn: twoFiles[:1]}, want: "a.puml"},
		"drawn nowhere": {d: &core.Diagram{}, want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.d.OwnFile()

			// Assert
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
