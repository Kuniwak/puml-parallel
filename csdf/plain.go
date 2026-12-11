package csdf

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// Plain is the plain diagram tree says (docs/SYNTAX.md): its states, their
// variables, its edges, and what its notes assume and declare, each clause
// as written. A tree the plain grammar does not have, such as a global
// diagram's, is refused; a failure is a *ParseError at the element refused,
// and is a *PromotionHintError when that element is a promotion directive
// or holds one: a diagram holding directives is a global one, whose
// edges are not the whole of its behaviour.
func Plain(tree *cst.SyntaxTree) (*Diagram, error) {
	r := refuser{global: HoldsDirectives(tree.Body)}
	d := &Diagram{
		Name:        tree.Name,
		States:      map[StateID]State{},
		Edges:       []Edge{},
		Assumptions: []Assumption{},
	}
	mode, err := PostModeOf(tree.Body)
	if err != nil {
		return nil, fmt.Errorf("csdf.Plain: %w", err)
	}
	if mode != nil {
		d.PostMode, d.PostModeLine = mode.Mode, mode.Line
	}
	hints, err := EdgeHints(tree.Body)
	if err != nil {
		return nil, fmt.Errorf("csdf.Plain: %w", err)
	}
	// current is the state whose variables may come next, "" for none.
	current := StateID("")
	var ends []*cst.EndEdgeSyntax
	for _, e := range tree.Body {
		switch e := e.(type) {
		case *cst.CommentSyntax, *cst.IgnoreSyntax, *cst.UnchangedSyntax, *cst.CopiesSyntax, *cst.ReadsSyntax, *cst.LintDisableSyntax:
			continue
		case *cst.ObserveSyntax:
			d.Observes = append(d.Observes, observeOf(e))
			continue
		case *cst.PostModeSyntax:
			continue
		case *cst.LanguageSyntax:
			if d.Language != nil {
				return nil, r.refuse(e, e.Pos, "the CSDF-LANGUAGE at line %d: the diagram records its language at line %d already", e.Line, d.Language.Line)
			}
			d.Language = &Language{Name: e.Name, Version: e.Version, Line: e.Line}
			continue
		case *cst.InputsSyntax:
			if in, ok := d.Inputs[e.Channel]; ok {
				return nil, r.refuse(e, e.Pos, "the CSDF-INPUTS of %s at line %d: the channel %s has one at line %d already", e.Channel, e.Line, e.Channel, in.Line)
			}
			if d.Inputs == nil {
				d.Inputs = map[string]Inputs{}
			}
			d.Inputs[e.Channel] = Inputs{Channel: e.Channel, Function: e.Function, Positions: e.Positions, Line: e.Line}
			continue
		}
		next := StateID("")
		switch e := e.(type) {
		case *cst.StateSyntax:
			if e.Composite && e.Stereotype == "" {
				if err := plainHolder(d, e, r); err != nil {
					return nil, err
				}
				break
			}
			if e.Composite || e.Stereotype != "" {
				return nil, r.refuse(e, e.Pos, "the state %s at line %d, col %d has a stereotype or a block, which a plain diagram's state does not have", e.ID, e.Line, e.Col)
			}
			d.States[StateID(e.ID)] = State{Name: e.Label, Vars: []StateVar{}, Line: e.Line}
			next = StateID(e.ID)
		case *cst.StateVarSyntax:
			if StateID(e.State) != current || current == "" {
				return nil, r.refuse(e, e.Pos, "unexpected syntax at line %d, col %d", e.Line, e.Col)
			}
			s := d.States[current]
			s.Vars = append(s.Vars, StateVar{Name: Var(e.Name), Type: e.Type})
			d.States[current] = s
			next = current
		case *cst.StartEdgeSyntax:
			d.StartEdge = StartEdge{Dst: StateID(e.Dst), Post: e.Post(), Line: e.Line, Hints: hints[e.Line]}
		case *cst.EdgeSyntax:
			edge := PlainEdge(e)
			edge.Hints = hints[e.Line]
			d.Edges = append(d.Edges, edge)
		case *cst.EndEdgeSyntax:
			ends = append(ends, e)
			d.EndEdges = append(d.EndEdges, EndEdge{Src: StateID(e.Src), Line: e.Line})
		case *cst.NoteSyntax:
			if err := plainNote(d, e, r); err != nil {
				return nil, err
			}
		default:
			return nil, r.refuse(e, e.Position(), "unexpected syntax at line %d, col %d", e.Position().Line, e.Position().Col)
		}
		current = next
	}
	srcs := core.Sources(d.Edges, Edge.Source)
	for _, e := range ends {
		if len(e.Segments) > 0 {
			err := &core.EndGuardError{End: atLine(core.EndName(e.Src), e.Line), State: e.Src}
			return nil, r.refuse(e, e.Pos, "%w", err)
		}
		if err := endEdgeAlone(d, srcs, e, r); err != nil {
			return nil, err
		}
	}
	if err := observesWellFormed(d); err != nil {
		return nil, fmt.Errorf("csdf.Plain: %w", err)
	}
	if err := inputsWellFormed(d); err != nil {
		return nil, fmt.Errorf("csdf.Plain: %w", err)
	}
	return d, nil
}

// endEdgeAlone refuses the end edge e unless it leaves a state with no
// other edge out (core.EdgeOutOf), by the error core refuses it with
// (core.EndBesideError), wrapped. srcs are the sources of the edges of d,
// which are all read.
func endEdgeAlone(d *Diagram, srcs []string, e *cst.EndEdgeSyntax, r refuser) error {
	i, ok := core.EdgeOutOf(e.Src, srcs)
	if !ok {
		return nil
	}
	o := d.Edges[i]
	err := &core.EndBesideError{End: atLine(core.EndName(e.Src), e.Line), Edge: atLine(o.Name(), o.Line)}
	return r.refuse(e, e.Pos, "%w", err)
}

// atLine is the element name written on line, as csdf.Plain's refusals
// name it.
func atLine(name string, line int) string { return fmt.Sprintf("%s at line %d", name, line) }

// refuser refuses an element of a diagram, global when the diagram holds
// promotion directives.
type refuser struct{ global bool }

// refuse is a refusal at pos of the element of, hinted (PromotionHintError)
// when of is a promotion directive or holds one, or when the diagram is
// global and of is what a global diagram has and a plain one does not: a
// preprocessor line, a state with a stereotype or a block, a note.
func (r refuser) refuse(of cst.Element, pos cst.Pos, format string, args ...any) error {
	var err error = &ParseError{Line: pos.Line, Col: pos.Col, err: fmt.Errorf("csdf.Plain: "+format, args...)}
	if HoldsDirectives([]cst.Element{of}) || r.global && isGlobalSyntax(of) {
		err = &PromotionHintError{err: err}
	}
	return err
}

// isGlobalSyntax reports whether e is what a global diagram has and a
// plain one does not. Keep it in step with the global diagram grammar
// (docs/SYNTAX.md, "Global Diagram Format") and the plain one.
func isGlobalSyntax(e cst.Element) bool {
	switch e.(type) {
	case *cst.PragmaSyntax, *cst.StateSyntax, *cst.NoteSyntax:
		return true
	}
	return false
}

// PlainEdge is the edge e says, its clauses still syntax trees.
func PlainEdge(e *cst.EdgeSyntax) Edge {
	fields := make([]Field, 0, len(e.Event.Fields))
	for _, f := range e.Event.Fields {
		fields = append(fields, Field{Dir: Direction(f.Dir), Name: f.Name})
	}
	return Edge{
		Src:   StateID(e.Src),
		Dst:   StateID(e.Dst),
		Event: NewEvent(e.Event.Channel, fields...),
		Guard: e.Guard(),
		Post:  e.Post(),
		Line:  e.Line,
	}
}

func observeOf(o *cst.ObserveSyntax) Observe {
	out := Observe{Name: o.Name, Line: o.Line}
	if o.View {
		out.States = []StateID{}
		for _, s := range o.States {
			out.States = append(out.States, StateID(s))
		}
	}
	return out
}

// plainNote adds to d what the note n assumes or declares. A plain diagram's
// note floats and holds one assume directive, or channel declarations; a
// note for the picture goes in a CSDF-IGNORE region, as every other
// PlantUML-only line does.
func plainNote(d *Diagram, n *cst.NoteSyntax, r refuser) error {
	const hint = "a note holds one assume directive (\"note as <id>\", \"assume <text>\", \"end note\") or channel declarations (\"channel <name> : <type>.<type>\"); a note for the picture, floating, at a side of the diagram (\"note bottom\") or of a state (\"note left of <state>\"), goes in a CSDF-IGNORE region"
	switch n.Kind() {
	case cst.NoteOfState:
		return r.refuse(n, n.Pos, "the note at line %d is anchored to %s, not floating: %s", n.Line, n.Of, hint)
	case cst.NoteAtDiagramSide:
		return r.refuse(n, n.Pos, "the note at line %d is at a side of the diagram, not floating: %s", n.Line, hint)
	}
	lines := n.Content()
	if len(lines) == 0 {
		return r.refuse(n, n.Pos, "the note at line %d holds no assume directive and no channel declaration: %s", n.Line, hint)
	}
	var assumption *Assumption
	var channels []ChannelDecl
	for _, l := range lines {
		switch l := l.(type) {
		case *cst.AssumeSyntax:
			if assumption != nil {
				return r.refuse(n, l.Pos, "the note at line %d holds a second assume directive at line %d; write one note per assumption", n.Line, l.Line)
			}
			if channels != nil {
				return r.refuse(n, l.Pos, "the note at line %d declares channels and holds an assume directive at line %d; write the assume directive in a note of its own", n.Line, l.Line)
			}
			if strings.TrimSpace(l.Text()) == "" {
				return r.refuse(n, l.Pos, "the assume directive at line %d has no text", l.Line)
			}
			assumption = &Assumption{ID: n.ID, Text: Predicate(l.Text()), Line: l.Line}
		case *cst.ChannelSyntax:
			if assumption != nil {
				return r.refuse(n, l.Pos, "the note at line %d holds an assume directive and declares a channel at line %d; write the assume directive in a note of its own", n.Line, l.Line)
			}
			decl, err := ParseChannelDecl(l.Text, l.Line)
			if err != nil {
				return &ParseError{Line: l.Line, Col: l.Col, err: fmt.Errorf("csdf.Plain: %w", err)}
			}
			channels = append(channels, decl)
		default:
			return r.refuse(n, l.Position(), "unexpected line %d in the note at line %d: %s", l.Position().Line, n.Line, hint)
		}
	}
	if assumption != nil {
		d.Assumptions = append(d.Assumptions, *assumption)
	}
	d.Channels = append(d.Channels, channels...)
	return nil
}

// HoldsDirectives reports whether body holds a promotion directive (a
// global diagram's, docs/PROMOTION.md): a
// <<promote>> block, an !include, or a note holding a sync or constrain
// directive.
func HoldsDirectives(body []cst.Element) bool {
	for _, e := range body {
		switch e := e.(type) {
		case *cst.StateSyntax:
			if e.Stereotype == "promote" || HoldsDirectives(e.Body) {
				return true
			}
		case *cst.PragmaSyntax:
			if e.Name == "include" {
				return true
			}
		case *cst.NoteSyntax:
			for _, l := range e.Content() {
				switch l.(type) {
				case *cst.SyncSyntax, *cst.ConstrainSyntax:
					return true
				}
			}
		}
	}
	return false
}

// inputsWellFormed refuses an input function of d that
// docs/NEXT_STATE_FUNCTIONS.md refuses: one listing a position twice, one
// on a channel no edge carries, and one at a position that is not a
// received field of every edge on its channel; channels in order.
func inputsWellFormed(d *Diagram) error {
	for _, c := range slices.Sorted(maps.Keys(d.Inputs)) {
		in := d.Inputs[c]
		var edges []core.InputEdge
		for _, e := range d.Edges {
			if e.Event.Channel() != in.Channel {
				continue
			}
			var received []bool
			for _, f := range e.Event.Fields() {
				received = append(received, f.Dir == Received)
			}
			edges = append(edges, core.InputEdge{Name: fmt.Sprintf("%s --> %s at line %d", e.Src, e.Dst, e.Line), Received: received})
		}
		if err := core.InputPositionsWellFormed("the diagram", in.Channel, in.Line, in.Positions, edges); err != nil {
			return err
		}
	}
	return nil
}

// observesWellFormed refuses an observation of d that docs/SYNTAX.md
// refuses: a view named like a state or a variable, one listing a state
// d lacks, its start state or a state twice, a variable no state holds,
// and a view or variable declared twice.
func observesWellFormed(d *Diagram) error {
	vars := map[string]bool{}
	for _, s := range d.States {
		for _, v := range s.Vars {
			vars[string(v.Name)] = true
		}
	}
	declared := map[string]bool{}
	for _, o := range d.Observes {
		if declared[o.Name] {
			return fmt.Errorf("the CSDF-OBSERVE %s at line %d is declared twice", o.Name, o.Line)
		}
		declared[o.Name] = true
		if !o.IsView() {
			if !vars[o.Name] {
				return fmt.Errorf("the CSDF-OBSERVE variable %s at line %d is held by no state", o.Name, o.Line)
			}
			continue
		}
		if _, ok := d.States[StateID(o.Name)]; ok {
			return fmt.Errorf("the view %s at line %d is named like a state", o.Name, o.Line)
		}
		if vars[o.Name] {
			return fmt.Errorf("the view %s at line %d is named like a state variable", o.Name, o.Line)
		}
		listed := map[StateID]bool{}
		for _, s := range o.States {
			if _, ok := d.States[s]; !ok {
				return fmt.Errorf("the view %s at line %d lists %s, which is no state", o.Name, o.Line, s)
			}
			if s == d.StartEdge.Dst {
				return fmt.Errorf("the view %s at line %d lists %s, the start state, which is absence; @notin reads it", o.Name, o.Line, s)
			}
			if listed[s] {
				return fmt.Errorf("the view %s at line %d lists %s twice", o.Name, o.Line, s)
			}
			listed[s] = true
		}
	}
	return nil
}

// plainHolder reads the state s, whose block holds its variables and the
// <<family>> blocks written in it, into d.
func plainHolder(d *Diagram, s *cst.StateSyntax, r refuser) error {
	state := State{Name: s.Label, Vars: []StateVar{}, Line: s.Line}
	for _, e := range s.Body {
		switch e := e.(type) {
		case *cst.CommentSyntax:
		case *cst.StateVarSyntax:
			if e.State != s.ID {
				return r.refuse(e, e.Pos, "the variable %s at line %d is of %s, not of %s, whose block it is in", e.Name, e.Line, e.State, s.ID)
			}
			state.Vars = append(state.Vars, StateVar{Name: Var(e.Name), Type: e.Type})
		case *cst.StateSyntax:
			if e.Stereotype != "family" {
				return r.refuse(e, e.Pos, "the state %s at line %d, col %d is in the block of %s, which holds its variables and <<family>> blocks only", e.ID, e.Line, e.Col, s.ID)
			}
			f := Family{Title: e.Label, Alias: e.ID, State: StateID(s.ID), Line: e.Line}
			if e.Composite {
				local, err := Plain(&cst.SyntaxTree{Pos: e.Pos, Body: e.Body})
				if err != nil {
					return fmt.Errorf("the <<family>> block %s: %w", e.ID, err)
				}
				if len(local.Edges) > 0 || len(local.EndEdges) > 0 || len(local.Channels) > 0 || len(local.Assumptions) > 0 {
					return r.refuse(e, e.Pos, "the <<family>> block %s at line %d holds its local states, their variables, its start edge and its observation only", e.ID, e.Line)
				}
				f.Local = local
			}
			d.Families = append(d.Families, f)
		default:
			return r.refuse(e, e.Position(), "unexpected syntax at line %d, col %d in the block of %s", e.Position().Line, e.Position().Col, s.ID)
		}
	}
	d.States[StateID(s.ID)] = state
	return nil
}

// Includes are the !include lines of body, in the states it holds too.
func Includes(body []cst.Element) []*cst.PragmaSyntax {
	var found []*cst.PragmaSyntax
	for _, e := range body {
		switch e := e.(type) {
		case *cst.PragmaSyntax:
			if e.Name == "include" {
				found = append(found, e)
			}
		case *cst.StateSyntax:
			found = append(found, Includes(e.Body)...)
		}
	}
	return found
}

// StartLine is the line of the start edge among body, or 0.
func StartLine(body []cst.Element) int {
	for _, e := range body {
		if s, ok := e.(*cst.StartEdgeSyntax); ok {
			return s.Line
		}
	}
	return 0
}

// PostModeOf is the CSDF-POST-MODE line of body, the post mode the diagram
// records, nil for none; a second line is refused at its position, naming
// both, in a plain diagram and a global one alike.
func PostModeOf(body []cst.Element) (*cst.PostModeSyntax, error) {
	var first *cst.PostModeSyntax
	for _, m := range cst.ElementsOf[*cst.PostModeSyntax](body) {
		if first != nil {
			return nil, &ParseError{Line: m.Pos.Line, Col: m.Pos.Col, err: fmt.Errorf("the CSDF-POST-MODE at line %d: the diagram records its post mode at line %d already", m.Line, first.Line)}
		}
		first = m
	}
	return first, nil
}
