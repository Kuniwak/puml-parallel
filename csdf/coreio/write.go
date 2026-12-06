package coreio

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
)

// Write writes d in the syntax Read reads, so that Read(Write(d)) is d up to
// α-equivalence of its clauses: Read keeps the states in the order Write
// writes them, which is d's. A state is named by its ID. A diagram in the
// post mode next-state-func is an error.
func Write(d *core.Diagram) (string, error) {
	return write(d, noGloss)
}

// write is Write, with the line comment gloss gives written above each
// edge it gives one for.
func write(d *core.Diagram, gloss func(i int, e core.Edge) (string, error)) (string, error) {
	var b strings.Builder
	if err := writeBody(&b, d, gloss, true); err != nil {
		return "", err
	}
	b.WriteString("@enduml\n")
	return b.String(), nil
}

// writeBody writes d as write does, but for the closing @enduml, so that a
// caller may add lines before it; it writes the start edge if start.
func writeBody(b *strings.Builder, d *core.Diagram, gloss func(i int, e core.Edge) (string, error), start bool) error {
	if d.PostMode == core.PostModeNextStateFunc {
		return fmt.Errorf("coreio.Write: the post mode next-state-func is not supported yet: the writer writes every post as a predicate")
	}
	b.WriteString("@startuml" + titled(d.Name) + "\n")
	if d.Language != nil {
		b.WriteString("' CSDF-LANGUAGE " + d.Language.Name + " " + d.Language.Version + "\n")
	}
	if holdsInputs(d) || d.PostMode == core.PostModePredicate {
		b.WriteString("' CSDF-POST-MODE " + csdf.PostModePredicate + "\n")
	}
	writeObserves(b, d.Observes)
	for _, s := range d.States {
		if err := writeState(b, d, s); err != nil {
			return fmt.Errorf("coreio.Write: %w", err)
		}
	}
	if start {
		if err := writeStart(b, d.Init, d.InitPost); err != nil {
			return fmt.Errorf("coreio.Write: %w", err)
		}
	}
	for i, e := range d.Edges {
		g, err := gloss(i, e)
		if err != nil {
			return fmt.Errorf("coreio.Write: %s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
		}
		if g != "" {
			b.WriteString("' " + g + "\n")
		}
		if err := writeEdge(b, e); err != nil {
			return fmt.Errorf("coreio.Write: %w", err)
		}
	}
	for _, e := range d.Ends {
		guard, err := clause.Print(e.Guard)
		if err != nil {
			return fmt.Errorf("coreio.Write: the end edge from %s: %w", e.Src, err)
		}
		b.WriteString(e.Src + " --> [*]" + labelled(guard) + "\n")
	}
	for _, a := range d.Assumes {
		fmt.Fprintf(b, "note as %s\n  %s\nend note\n", a.ID, noteLine("assume "+a.Text))
	}
	writeChannels(b, d.Channels)
	return nil
}

// holdsInputs says whether a guard of d holds @inputs, an internal form,
// which a CSDF carries only beside its post mode (docs/NEXT_STATE_FUNCTIONS.md).
func holdsInputs(d *core.Diagram) bool {
	for _, e := range d.Edges {
		if len(clause.InputFunctions(e.Guard)) > 0 {
			return true
		}
	}
	return false
}

// writeObserves writes the CSDF-OBSERVE lines of o, in the order it
// declares them; a view of no state, which a slice may leave, is written
// "<view> =".
func writeObserves(b *strings.Builder, o *core.Observation) {
	if o == nil {
		return
	}
	for _, d := range o.Observables {
		if d.IsView() {
			if len(d.States) == 0 {
				fmt.Fprintf(b, "' CSDF-OBSERVE %s =\n", d.Name)
				continue
			}
			fmt.Fprintf(b, "' CSDF-OBSERVE %s = %s\n", d.Name, strings.Join(d.States, ", "))
			continue
		}
		fmt.Fprintf(b, "' CSDF-OBSERVE %s\n", d.Name)
	}
}

// writeState writes the state s of d: its declaration, labelled with its
// label or its ID, and its variables with their types.
func writeState(b *strings.Builder, d *core.Diagram, s string) error {
	label, ok := d.Labels[s]
	if !ok {
		label = s
	}
	name, err := stateName(label)
	if err != nil {
		return fmt.Errorf("the label %q of the state %s %w", label, s, err)
	}
	fmt.Fprintf(b, "state %s as %s\n", name, s)
	writeVars(b, "", d, s)
	return nil
}

// stateName is label as a state name, quoted and written so that PlantUML
// draws it, and Read reads it, as label: a " and the marks of Creole
// escaped (creole.Escape). A state name holds no control character, which
// no escape writes (docs/SYNTAX.md).
func stateName(label string) (string, error) {
	if strings.ContainsFunc(label, unicode.IsControl) {
		return "", fmt.Errorf("holds a control character, which a state name cannot")
	}
	return `"` + creole.Escape(label, creole.StateName) + `"`, nil
}

// writeVars writes the variables of the state s of d with their types, each
// line after indent.
func writeVars(b *strings.Builder, indent string, d *core.Diagram, s string) {
	for _, v := range d.Vars[s] {
		if t, ok := d.Types[v]; ok {
			fmt.Fprintf(b, "%s%s : %s\n", indent, s, creole.Escape(fmt.Sprintf("%s ; %s", v, t), creole.StateLine))
		} else {
			fmt.Fprintf(b, "%s%s : %s\n", indent, s, creole.Escape(v, creole.StateLine))
		}
	}
}

// writeStart writes the start edge to init with post.
func writeStart(b *strings.Builder, init string, post clause.And) error {
	text, err := clause.Print(post)
	if err != nil {
		return fmt.Errorf("the start edge: %w", err)
	}
	b.WriteString("[*] --> " + init + labelled(text) + "\n")
	return nil
}

// writeEdge writes the edge e as src --> dst : event ; guard ; post.
func writeEdge(b *strings.Builder, e core.Edge) error {
	guard, err := clause.Print(e.Guard)
	if err != nil {
		return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
	}
	post, err := clause.Print(e.Post)
	if err != nil {
		return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
	}
	fmt.Fprintf(b, "%s --> %s : %s\n", e.Src, e.Dst, edgeLabel(event(e.Event), guard, post))
	return nil
}

// writeChannels writes the channel note that declares channels, if there
// is any, the channels sorted.
func writeChannels(b *strings.Builder, channels map[string][]types.Type) {
	if len(channels) == 0 {
		return
	}
	b.WriteString("note as channels\n")
	for _, c := range slices.Sorted(maps.Keys(channels)) {
		b.WriteString("  " + noteLine("channel "+core.ChannelDecl(c, channels[c])) + "\n")
	}
	b.WriteString("end note\n")
}

// titled is what follows @startuml for a diagram named name.
func titled(name string) string {
	if name == "" {
		return ""
	}
	return " " + name
}

// labelled is the label of an edge that carries only text, if it has any,
// escaped so that PlantUML draws it as written (creole.Escape).
func labelled(text string) string {
	if text == "" {
		return ""
	}
	return " : " + creole.Escape(text, creole.EdgeLabel)
}

// event writes e as channel{?field|!field}.
func event(e core.Event) string {
	s := e.Channel
	for _, f := range e.Fields {
		if f.Send {
			s += "!" + f.Name
		} else {
			s += "?" + f.Name
		}
	}
	return s
}

// noteLine is the line of a note text, escaped so that PlantUML draws it
// as written (creole.Escape).
func noteLine(text string) string { return creole.Escape(text, creole.NoteLine) }

// edgeLabel is event ; guard ; post, leaving out what is empty at the end,
// and writing an empty guard before a post as nothing between the two ;,
// escaped whole, as PlantUML draws it, so that PlantUML draws it as
// written (creole.Escape).
func edgeLabel(event, guard, post string) string {
	return creole.Escape(unescapedLabel(event, guard, post), creole.EdgeLabel)
}

// unescapedLabel is the label edgeLabel writes, before it is escaped.
func unescapedLabel(event, guard, post string) string {
	switch {
	case post != "" && guard == "":
		return event + " ; ; " + post
	case post != "":
		return event + " ; " + guard + " ; " + post
	case guard != "":
		return event + " ; " + guard
	}
	return event
}

// noGloss glosses no edge.
func noGloss(int, core.Edge) (string, error) { return "", nil }
