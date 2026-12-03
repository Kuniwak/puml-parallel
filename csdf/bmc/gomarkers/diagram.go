package gomarkers

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Glue is the Go glue's rendering, its static table in-process: what a
// composing tool and the walk read and spell markers of the Go glue by.
type Glue struct{}

var _ rendering.Glue = Glue{}

// Language is the Go glue's language and the marker version it renders.
func (Glue) Language() core.Language { return core.Language{Name: Language, Version: Markers} }

// Render is the atom of the source Render spells form as.
func (Glue) Render(form rendering.Form, _ core.Role, primed []bool) (clause.AtomWire, error) {
	source, err := Render(form)
	if err != nil {
		return clause.AtomWire{}, err
	}
	text, holes := Split(source)
	return clause.AtomWire{Text: text, Holes: holes, Primed: primed}, nil
}

// Lift is the form Lift reads of the source of atom.
func (Glue) Lift(atom clause.AtomWire, _ core.Role) (rendering.Form, bool, error) {
	return Lift(Source(atom.Text, atom.Holes), atom.Primed)
}

// Lifted is diagram, as csdfpromote -format json prints it, with every atom
// holding a marker of the Go glue read as the conjuncts the builtins of
// the same constructs give (rendering.Lifted), so that the walk and every
// analysis read the tree they read of the builtins.
//
// A diagram recording a language other than the Go glue's, or another
// version of its markers, is an error, saying what reads it.
func Lifted(diagram []byte) ([]byte, error) {
	doc, err := core.ReadDiagramDoc(diagram)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	if l := doc.Language; l != nil && (l.Name != Language || l.Version != Markers) {
		return nil, fmt.Errorf("gomarkers.Lifted: the diagram records the language %s %s, but the Go glue reads %s, marker version %s; %s",
			l.Name, l.Version, Language, Markers, readWith(*l))
	}
	out, err := rendering.Lifted(diagram, Glue{})
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	return out, nil
}

// readWith says what reads a diagram recording the language l, which the
// Go glue does not read.
func readWith(l core.Language) string {
	switch l.Name {
	case Language:
		return fmt.Sprintf("the Go glue reads marker versions %s, not %s", strings.Join(Reads, ", "), l.Version)
	case "python":
		return "walk it with csdfbmc and the Python glue: csdfbmc <diagram.json> <checks.py> --evaluator-module 'csdfbmc.python_glue <defs.py>'"
	}
	return fmt.Sprintf("walk it with csdfbmc and a glue of the language %s", l.Name)
}

// Diagram is the diagram of data, as csdfpromote -format json prints it,
// its markers lifted (Lifted): the one way the Go glue's walk reads a
// diagram.
func Diagram(data []byte) (*core.Diagram, error) {
	lifted, err := Lifted(data)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Diagram: %w", err)
	}
	d, err := core.UnmarshalDiagram(lifted)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Diagram: %w", err)
	}
	return d, nil
}

// Marked is diagram, as csdfpromote -format json prints it, with every
// builtin and ∃ of its clauses spelled as a marker atom of the Go glue,
// recording the Go glue's language: what Lifted reads back as diagram.
func Marked(diagram []byte) ([]byte, error) {
	out, err := rendering.Marked(diagram, Glue{})
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Marked: %w", err)
	}
	return out, nil
}

// LiftRecorded reads the markers of a clause f of role in a diagram
// recording the language recorded: the Go glue's by its table, in-process,
// any other language's by other. A diagram recording no language holds no
// marker and is read as written.
func LiftRecorded(other func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error)) func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
	goLift := rendering.LiftWith(Glue{})
	return func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		switch {
		case recorded == nil:
			return f, nil
		case recorded.Name == Glue{}.Language().Name:
			return goLift(f, role, recorded)
		}
		return other(f, role, recorded)
	}
}
