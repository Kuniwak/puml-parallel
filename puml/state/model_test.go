package state

import (
	"strings"
	"testing"
)

func TestNoteKindIsHowTheNoteIsWritten(t *testing.T) {
	src := "@startuml\n[*] --> a\nnote as n\n  x\nend note\nnote \"y\" as m\nnote bottom\n  z\nend note\nnote left of a : w\n' CSDF-POST-MODE predicate\n@enduml\n"
	d, err := Parse("", strings.NewReader(src), NoIncluder)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := []NoteKind{NoteNamed, NoteNamed, NoteAtDiagramSide, NoteOfState}
	if len(d.Root.Notes) != len(want) {
		t.Fatalf("got %d notes, want %d", len(d.Root.Notes), len(want))
	}
	for i, n := range d.Root.Notes {
		if got := n.Kind(); got != want[i] {
			t.Errorf("note %d: Kind() = %v, want %v", i, got, want[i])
		}
	}
}

func TestWarningStringTellsWhereTheWarningIs(t *testing.T) {
	tests := map[string]struct {
		warning Warning
		want    string
	}{
		"a line of the diagram":        {warning: Warning{Line: 2, Text: "skinparam is not drawn"}, want: "line 2: skinparam is not drawn"},
		"a line of a file it includes": {warning: Warning{File: "lib/a.puml", Line: 3, Text: "hide is not drawn"}, want: "lib/a.puml: line 3: hide is not drawn"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.warning.String()

			// Assert
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
