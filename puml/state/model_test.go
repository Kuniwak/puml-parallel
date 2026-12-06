package state

import "testing"

func TestNoteKindIsHowTheNoteIsWritten(t *testing.T) {
	src := "@startuml\n[*] --> a\nnote as n\n  x\nend note\nnote \"y\" as m\nnote bottom\n  z\nend note\nnote left of a : w\n@enduml\n"
	d, err := Parse("", []byte(src), NoIncluder)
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
