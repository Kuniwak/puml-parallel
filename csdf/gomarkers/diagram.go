package gomarkers

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Glue is the Go glue's rendering, its static table in-process: what a
// composing tool and the walk read and spell markers of the Go glue by.
type Glue struct{}

var _ rendering.Glue = Glue{}

// Language is the Go glue's language and the marker version it renders.
func (Glue) Language() core.Language { return core.Language{Name: Language, Version: Markers} }

// Render is the atom of the source Render spells form as.
func (Glue) Render(form forms.Form, _ core.Role, primed []bool) (clause.AtomWire, error) {
	source, err := Render(form)
	if err != nil {
		return clause.AtomWire{}, err
	}
	text, holes := Split(source)
	return clause.AtomWire{Text: text, Holes: holes, Primed: primed}, nil
}

// Lift is the form Lift reads of the source of atom, with its conjuncts
// as the Go glue writes them (rendering.ConjunctAtoms): the Go glue's
// markers are spelled alike in every version it reads.
func (g Glue) Lift(atom clause.AtomWire, role core.Role, _ string) (rendering.LiftAnswer, bool, error) {
	form, ok, err := Lift(Source(atom.Text, atom.Holes), atom.Primed)
	if err != nil || !ok {
		return rendering.LiftAnswer{}, ok, err
	}
	conjuncts, err := rendering.ConjunctAtoms(g.Render, form, role, atom.Primed)
	if err != nil {
		return rendering.LiftAnswer{}, false, err
	}
	return rendering.LiftAnswer{Form: form, Conjuncts: conjuncts}, true, nil
}

// Lifted is diagram, as csdfpromote -format json prints it, with every atom
// holding a marker of the Go glue read as the conjuncts the builtins of
// the same constructs give (rendering.Lifted), so that the walk and every
// analysis read the tree they read of the builtins.
//
// A diagram recording a language other than the Go glue's, or another
// version of its markers, is an error, saying what reads it.
func Lifted(source io.Reader) ([]byte, error) {
	diagram, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	doc, err := core.ReadDiagramDoc(bytes.NewReader(diagram))
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Lifted: %w", err)
	}
	if l := doc.Language; l != nil && (l.Name != Language || l.Version != Markers) {
		return nil, fmt.Errorf("gomarkers.Lifted: the diagram records the language %s %s, but the Go glue reads %s, marker version %s; %s",
			l.Name, l.Version, Language, Markers, readWith(*l))
	}
	out, err := rendering.Lifted(bytes.NewReader(diagram), Glue{})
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
		return "walk it with csdfirbmc and the Python glue: csdfirbmc <diagram.json> <checks.py> --evaluator-module 'csdfbmc.python_glue <defs.py>'"
	}
	return fmt.Sprintf("walk it with csdfirbmc and a glue of the language %s", l.Name)
}

// Diagram is the diagram of data, as csdfpromote -format json prints it,
// its markers lifted (Lifted): the one way the Go glue's walk reads a
// diagram.
func Diagram(source io.Reader) (*core.Diagram, error) {
	data, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Diagram: %w", err)
	}
	lifted, err := Lifted(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Diagram: %w", err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(lifted))
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Diagram: %w", err)
	}
	return d, nil
}

// LiftRecorded reads the markers of a clause f of role in a diagram
// recording the language recorded (rendering.LiftRecorded): the Go glue's
// by its table, in-process, any other language's by other.
func LiftRecorded(other core.Lift) core.Lift {
	goLift := rendering.LiftWith(Glue{})
	return rendering.LiftRecorded(func(f clause.And, role core.Role, recorded *core.Language) (core.Lifted, error) {
		if isGo(recorded) {
			return goLift(f, role, recorded)
		}
		return other(f, role, recorded)
	})
}

// SpellRecorded writes a clause f of role, lifted from a diagram recording
// the language recorded, back as LiftRecorded read it
// (rendering.SpellRecorded): the Go glue's by its table, in-process, any
// other language's by other.
func SpellRecorded(other core.Spell) core.Spell {
	goSpell := rendering.SpellWith(Glue{})
	return rendering.SpellRecorded(func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		if isGo(recorded) {
			return goSpell(f, role, recorded)
		}
		return other(f, role, recorded)
	})
}

// isGo says whether a diagram recording recorded, a language, is of the Go
// glue.
func isGo(recorded *core.Language) bool {
	return recorded.Name == Glue{}.Language().Name
}
