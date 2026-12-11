package coreio

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
)

// Write writes d in the syntax Read reads, so that Read(Write(d)) is d up to
// α-equivalence of its clauses: Read keeps the states in the order Write
// writes them, which is d's. A state is named by its ID. The post mode is
// written always, before @enduml, and a next-state function as its atom.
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
	if err := writeEnd(&b, d.PostMode); err != nil {
		return "", err
	}
	return b.String(), nil
}

// writeEnd writes the post mode mode, as the last line, so that no line of
// the diagram moves for it, and @enduml; a value naming no post mode is
// refused.
func writeEnd(b *strings.Builder, mode core.PostMode) error {
	if err := mode.Named(); err != nil {
		return err
	}
	b.WriteString(cst.PostModeLine("", mode.String()) + "\n")
	b.WriteString("@enduml\n")
	return nil
}

// writeLanguage writes the CSDF-LANGUAGE line recording l, none for nil.
func writeLanguage(b *strings.Builder, l *core.Language) {
	if l != nil {
		b.WriteString("' CSDF-LANGUAGE " + l.Name + " " + l.Version + "\n")
	}
}

// writeBody writes d as write does, but for the closing @enduml, so that a
// caller may add lines before it; it writes the start edge if start.
func writeBody(b *strings.Builder, d *core.Diagram, gloss func(i int, e core.Edge) (string, error), start bool) error {
	b.WriteString("@startuml" + titled(d.Name) + "\n")
	writeLanguage(b, d.Language)
	writeObserves(b, d.Observes)
	d, err := withBlocks(d)
	if err != nil {
		return fmt.Errorf("coreio.Write: %w", err)
	}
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
		b.WriteString(e.Src + " --> " + core.Pseudo + "\n")
	}
	for _, a := range d.Assumes {
		fmt.Fprintf(b, "note as %s\n  %s\nend note\n", a.ID, noteLine("assume "+a.Text))
	}
	writeChannels(b, d.Channels)
	return nil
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
// label or its ID, and its variables with their types; a state holding a
// block of a family (core.FamilyStates.Blocks) is written with its
// variables and its <<family>> blocks in braces, as a mode of the global
// diagram holds its <<promote>> blocks.
func writeState(b *strings.Builder, d *core.Diagram, s string) error {
	label, ok := d.Labels[s]
	if !ok {
		label = s
	}
	name, err := stateName(label)
	if err != nil {
		return fmt.Errorf("the label %q of the state %s %w", label, s, err)
	}
	var held []core.FamilyStates
	for _, f := range d.Families {
		if _, ok := f.Blocks[s]; ok {
			held = append(held, f)
		}
	}
	if len(held) == 0 {
		fmt.Fprintf(b, "state %s as %s\n", name, s)
		writeVars(b, "", d, s)
		return nil
	}
	fmt.Fprintf(b, "state %s as %s {\n", name, s)
	writeVars(b, "  ", d, s)
	for _, f := range held {
		if err := writeFamily(b, d, f, s); err != nil {
			return err
		}
	}
	b.WriteString("}\n")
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

// writeFamily writes the <<family>> block of f in the state s, titled as
// its <<promote>> block is: in the first state of d holding a block of f,
// with the local states of f, their variables, its start edge to the
// state that is absence and its observation; bodyless in another.
func writeFamily(b *strings.Builder, d *core.Diagram, f core.FamilyStates, s string) error {
	title, err := stateName(fmt.Sprintf("%s : (%s : %s) ⇸ %s", f.Map, f.Key, f.KeyType, d.Types[f.Map].Val()))
	if err != nil {
		return fmt.Errorf("the family %s %w", f.Map, err)
	}
	first := slices.IndexFunc(d.States, func(m string) bool { _, ok := f.Blocks[m]; return ok })
	if d.States[first] != s {
		fmt.Fprintf(b, "  state %s as %s <<family>>\n", title, f.Blocks[s])
		return nil
	}
	fmt.Fprintf(b, "  state %s as %s <<family>> {\n", title, f.Blocks[s])
	var observes strings.Builder
	writeObserves(&observes, f.Observes)
	for _, line := range strings.SplitAfter(observes.String(), "\n") {
		if line != "" {
			b.WriteString("    " + line)
		}
	}
	local := &core.Diagram{Labels: f.Labels, Vars: f.Vars, Types: f.Types}
	for _, ls := range f.States {
		label, ok := f.Labels[ls]
		if !ok {
			label = ls
		}
		name, err := stateName(label)
		if err != nil {
			return fmt.Errorf("the label %q of the state %s %w", label, ls, err)
		}
		fmt.Fprintf(b, "    state %s as %s\n", name, ls)
		writeVars(b, "    ", local, ls)
	}
	fmt.Fprintf(b, "    %s --> %s\n  }\n", core.Pseudo, f.Init)
	return nil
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
	if err := writeHints(b, post); err != nil {
		return fmt.Errorf("the start edge: %w", err)
	}
	b.WriteString(core.Pseudo + " --> " + init + labelled(text) + "\n")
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
	if err := writeHints(b, e.Post); err != nil {
		return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
	}
	fmt.Fprintf(b, "%s --> %s : %s\n", e.Src, e.Dst, edgeLabel(event(e.Event), guard, post))
	return nil
}

// writeHints writes the hints of the apply post holds, at its top or in
// the body of a next-state term, as the directive lines of its edge
// (docs/NEXT_STATE_FUNCTIONS.md, Its internal form). Two applies holding
// hints in one post, which a composition gives, are not written yet.
func writeHints(b *strings.Builder, post clause.And) error {
	var hinted []clause.Apply
	for _, c := range clause.Flat(post) {
		applies := clause.Applies(clause.AndOf(c))
		if t, ok := c.(clause.Promote); ok {
			applies = clause.Applies(t.Body)
		}
		for _, a := range applies {
			if len(a.Unchanged) > 0 || len(a.Copies) > 0 || len(a.Reads) > 0 {
				hinted = append(hinted, a)
			}
		}
	}
	switch len(hinted) {
	case 0:
		return nil
	case 1:
		return writeHintLines(b, hinted[0])
	}
	return fmt.Errorf("the hints of %d next-state functions on one edge are not written yet", len(hinted))
}

// writeHintLines writes the hints of a as a CSDF-HINT-UNCHANGED, a
// CSDF-HINT-COPIES and a CSDF-HINT-READS line, each when it has any.
func writeHintLines(b *strings.Builder, a clause.Apply) error {
	if len(a.Unchanged) > 0 {
		vars, err := printTerms(a.Unchanged, "")
		if err != nil {
			return err
		}
		b.WriteString("' " + cst.UnchangedMarker + " " + strings.Join(vars, ", ") + "\n")
	}
	if len(a.Copies) > 0 {
		copies := make([]string, len(a.Copies))
		for i, c := range a.Copies {
			pair, err := printTerms([]clause.Term{c.To, c.From}, "")
			if err != nil {
				return err
			}
			copies[i] = pair[0] + " ← " + pair[1]
		}
		b.WriteString("' " + cst.CopiesMarker + " " + strings.Join(copies, ", ") + "\n")
	}
	if len(a.Reads) > 0 {
		reads := make([]string, len(a.Reads))
		for i, r := range a.Reads {
			holes, err := printTerms(r.Holes, "$")
			if err != nil {
				return err
			}
			reads[i] = strings.TrimRight(r.Key+": "+strings.Join(holes, " "), " ")
		}
		b.WriteString("' " + cst.ReadsMarker + " " + strings.Join(reads, ", ") + "\n")
	}
	return nil
}

// printTerms are ts as a hint line names them, each after prefix.
func printTerms(ts []clause.Term, prefix string) ([]string, error) {
	out := make([]string, len(ts))
	for i, t := range ts {
		s, err := clause.PrintTerm(t)
		if err != nil {
			return nil, fmt.Errorf("a hint: %w", err)
		}
		out[i] = prefix + s
	}
	return out, nil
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

// withBlocks is d with a block in its start state of every family that no
// state of d has a block of, as one read from the diagram JSON, which
// writes no blocks: so that every family is written. A start state that is
// none of the states of d, where such a family has no state to be written
// in, is an error.
func withBlocks(d *core.Diagram) (*core.Diagram, error) {
	out := *d
	out.Families = slices.Clone(d.Families)
	for i, f := range out.Families {
		if slices.ContainsFunc(d.States, func(s string) bool { _, ok := f.Blocks[s]; return ok }) {
			continue
		}
		if !slices.Contains(d.States, d.Init) {
			return nil, fmt.Errorf("no state has a block of the family %s, and the start state %q is none of the states to write one in", f.Map, d.Init)
		}
		out.Families[i].Blocks = map[string]string{d.Init: core.BlockAlias(d.Init, f.Map)}
	}
	return &out, nil
}
