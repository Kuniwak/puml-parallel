// Package state reads the subset of PlantUML's state diagrams that the
// diagrams of this repository are written in, and what is drawn of them
// alone: CSDF's own lines, the Creole of a label (left as text, for the
// drawing to read), notes, composite states, a title and a direction, and
// the preprocessor lines !include, !define, !ifdef, !ifndef, !else and
// !endif. It reads a line in a CSDF-IGNORE region as any other, since the
// region is there for PlantUML to draw.
//
// It knows nothing of what a diagram means: a state variable is a
// description of its state, and an event, a guard and a post are the label
// of their edge, so that a diagram csdfdecorate writes reads as one written
// by hand.
package state

import "fmt"

// Direction is the way the ranks of a drawing go.
type Direction string

const (
	TopToBottom Direction = "TB"
	LeftToRight Direction = "LR"
)

// Side is a side of a state or of the diagram a note is on.
type Side string

const (
	SideLeft   Side = "left"
	SideRight  Side = "right"
	SideTop    Side = "top"
	SideBottom Side = "bottom"
)

// Diagram is a state diagram as written.
type Diagram struct {
	Title     string
	Direction Direction
	Root      *Scope
	// Warnings are the lines read but not drawn, such as skinparam.
	Warnings []Warning
}

// Warning is a line read but not drawn.
type Warning struct {
	File string
	Line int
	Text string
}

// String is w told where it is: "line 2: ...", or "x.puml: line 2: ..." in
// a file !include reads.
func (w Warning) String() string {
	if w.File != "" {
		return fmt.Sprintf("%s: line %d: %s", w.File, w.Line, w.Text)
	}
	return fmt.Sprintf("line %d: %s", w.Line, w.Text)
}

// Scope is what a diagram or a composite state holds.
type Scope struct {
	// Owner is the composite state the scope is the inside of, or nil for
	// the diagram.
	Owner  *State
	States []*State
	Edges  []*Edge
	Notes  []*Note
}

// State is a state: its ID, its label (Creole), its stereotype, its
// descriptions (Creole), and its inside when it is a composite state.
type State struct {
	ID           string
	Label        string
	Stereotype   string
	Descriptions []string
	Inner        *Scope
	Scope        *Scope
	Pos          Pos
}

// QName is the ID of s after the IDs of the composite states around it,
// joined by dots, as PlantUML qualifies the name of an entity.
func (s *State) QName() string {
	if s.Scope.Owner == nil {
		return s.ID
	}
	return s.Scope.Owner.QName() + "." + s.ID
}

// Pos is where an element is written: the file, "" for the diagram
// itself, and the 1-based line.
type Pos struct {
	File string
	Line int
}

// End is an end of an edge: a state, or the pseudo-state [*] of the scope
// the edge is written in, the start when it is the source and the end when
// it is the target.
type End struct {
	State *State
}

// Pseudo tells whether e is [*].
func (e End) Pseudo() bool { return e.State == nil }

func (e End) String() string {
	if e.State == nil {
		return "[*]"
	}
	return e.State.ID
}

// Edge is an edge: its ends and its label (Creole).
type Edge struct {
	Src, Dst End
	Label    string
	Scope    *Scope
	Pos      Pos
}

// Note is a note: floating, named by ID, at the Side of the diagram, or
// anchored to the Side of a state. Its lines are Creole.
type Note struct {
	ID    string
	Side  Side
	Of    *State
	Lines []string
	Scope *Scope
	Pos   Pos
}

// NoteKind is how a note is written.
type NoteKind int

const (
	// NoteNamed is a note named by its ID: note as X, or note "…" as X.
	NoteNamed NoteKind = iota
	// NoteAtDiagramSide is a note at a side of the diagram: note bottom.
	NoteAtDiagramSide
	// NoteOfState is a note on a side of a state: note left of X.
	NoteOfState
)

// Kind is how n is written.
func (n *Note) Kind() NoteKind {
	switch {
	case n.Of != nil:
		return NoteOfState
	case n.Side != "":
		return NoteAtDiagramSide
	default:
		return NoteNamed
	}
}
