package layout

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
)

// Mismatch is how a drawing, edited, differs from the source it carries:
// the states and links the source has and the drawing lacks (Missing, as
// laid out afresh), those the drawing has and the source lacks (Extra), and
// those of both, matched (Matched). A note or the title is not compared.
type Mismatch struct {
	Missing []Group
	Extra   []Group
	Matched []Match
}

// Match is a group of the drawing, Drawn, matched with the group of the
// source, Source, as laid out afresh.
type Match struct {
	Drawn, Source Group
}

// Relabelled are the matched links whose labels differ.
func (m Mismatch) Relabelled() []Match {
	var out []Match
	for _, p := range m.Matched {
		if p.Drawn.Class == "link" && p.Drawn.Text() != p.Source.Text() {
			out = append(out, p)
		}
	}
	return out
}

// Compare is how doc differs from its source, and the source laid out
// afresh, which the groups of Missing and Relabelled are of. A state is
// matched by its qualified name; a link by the names of its ends, first
// with a link of the same label, then, of those left, in the order written.
func Compare(doc Doc) (Mismatch, Doc, error) {
	if doc.Source == nil {
		return Mismatch{}, Doc{}, errors.New("the drawing carries no source: lay it out again with pumllayout")
	}
	d, err := state.Parse(doc.Source.Name, []byte(doc.Source.Text), doc.Source.Includer())
	if err != nil {
		return Mismatch{}, Doc{}, fmt.Errorf("layout.Compare: the source of the drawing: %w", err)
	}
	fresh := Layout(d, Options{})
	var m Mismatch
	drawnStates, freshStates := statesOf(doc), statesOf(fresh)
	for _, g := range fresh.Groups {
		if !isState(g) {
			continue
		}
		if d, ok := drawnStates[g.Name]; ok {
			m.Matched = append(m.Matched, Match{Drawn: d, Source: g})
		} else {
			m.Missing = append(m.Missing, g)
		}
	}
	for _, g := range doc.Groups {
		if _, ok := freshStates[g.Name]; isState(g) && !ok {
			m.Extra = append(m.Extra, g)
		}
	}
	drawnLinks, freshLinks := linksByEnds(doc), linksByEnds(fresh)
	for _, e := range endsInOrder(fresh) {
		missing, extra, matched := matchLinks(drawnLinks[e], freshLinks[e])
		m.Missing = append(m.Missing, missing...)
		m.Extra = append(m.Extra, extra...)
		m.Matched = append(m.Matched, matched...)
	}
	for _, e := range endsInOrder(doc) {
		if _, ok := freshLinks[e]; !ok {
			m.Extra = append(m.Extra, drawnLinks[e]...)
		}
	}
	return m, fresh, nil
}

// isState says whether g draws a state: a state, a composite state or a
// pseudo-state.
func isState(g Group) bool {
	switch g.Class {
	case "entity", "cluster", "start_entity", "end_entity":
		return true
	}
	return false
}

func statesOf(doc Doc) map[string]Group {
	out := map[string]Group{}
	for _, g := range doc.Groups {
		if isState(g) {
			out[g.Name] = g
		}
	}
	return out
}

// ends are the qualified names of the ends of a link.
type ends struct{ from, to string }

// linksByEnds are the links of doc by their ends, each list in the order
// the links are written.
func linksByEnds(doc Doc) map[ends][]Group {
	names := map[string]string{}
	for _, g := range doc.Groups {
		names[g.ID] = g.Name
	}
	out := map[ends][]Group{}
	for _, g := range doc.Groups {
		if g.Class == "link" {
			e := ends{names[g.From], names[g.To]}
			out[e] = append(out[e], g)
		}
	}
	return out
}

// endsInOrder are the ends of the links of doc, each once, in the order
// doc draws their first links.
func endsInOrder(doc Doc) []ends {
	names := map[string]string{}
	for _, g := range doc.Groups {
		names[g.ID] = g.Name
	}
	var out []ends
	seen := map[ends]bool{}
	for _, g := range doc.Groups {
		if e := (ends{names[g.From], names[g.To]}); g.Class == "link" && !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	return out
}

// matchLinks matches the drawn links of one pair of ends with the fresh
// ones: first those of the same label, then, of those left, in order.
func matchLinks(drawn, fresh []Group) (missing, extra []Group, matched []Match) {
	used := make([]bool, len(drawn))
	var leftFresh []Group
	for _, f := range fresh {
		found := false
		for i, d := range drawn {
			if !used[i] && d.Text() == f.Text() {
				used[i], found = true, true
				matched = append(matched, Match{Drawn: d, Source: f})
				break
			}
		}
		if !found {
			leftFresh = append(leftFresh, f)
		}
	}
	var leftDrawn []Group
	for i, d := range drawn {
		if !used[i] {
			leftDrawn = append(leftDrawn, d)
		}
	}
	n := min(len(leftDrawn), len(leftFresh))
	for i := range n {
		matched = append(matched, Match{Drawn: leftDrawn[i], Source: leftFresh[i]})
	}
	return leftFresh[n:], leftDrawn[n:], matched
}

// Text is the text g writes, a line to each of its texts: the label of a
// link.
func (g Group) Text() string {
	var lines []string
	for _, s := range g.Shapes {
		if s.Kind != "text" {
			continue
		}
		var sb strings.Builder
		for _, sp := range s.Spans {
			sb.WriteString(sp.Text)
		}
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
}

// Mend is doc made to agree with its source, as Compare matches them: what
// the source lacks removed, moving nothing else; each link matched drawn
// with the label of the source where its label was; and each group matched
// told where the source now writes it.
func Mend(doc Doc) (Doc, error) {
	m, _, err := Compare(doc)
	if err != nil {
		return Doc{}, err
	}
	extra := map[string]bool{}
	for _, g := range m.Extra {
		extra[g.ID] = true
	}
	source := map[string]Group{}
	for _, p := range m.Matched {
		source[p.Drawn.ID] = p.Source
	}
	out := doc
	out.Groups = nil
	for _, g := range doc.Groups {
		if extra[g.ID] {
			continue
		}
		if s, ok := source[g.ID]; ok {
			g.File, g.Line = s.File, s.Line
			if g.Class == "link" && g.Text() != s.Text() {
				g = relabelled(g, s)
			}
		}
		out.Groups = append(out.Groups, g)
	}
	return roundDoc(out), nil
}

// relabelled is the link g drawn with the label of s, the same link laid
// out afresh: where g's label was, else at the middle of g's line.
func relabelled(g, s Group) Group {
	var line []Shape
	for _, sh := range g.Shapes {
		if sh.Kind != "text" {
			line = append(line, sh)
		}
	}
	g.Shapes = line
	g.Box = bounds(line[0].D)
	if s.Label == nil {
		g.Label = nil
		return g
	}
	at := Point{X: g.Box.X + g.Box.W/2, Y: g.Box.Y + g.Box.H/2}
	if g.Label != nil {
		at = Point{X: g.Label.X, Y: g.Label.Y}
	}
	dx, dy := at.X-s.Label.X, at.Y-s.Label.Y
	for _, sh := range s.Shapes {
		if sh.Kind == "text" {
			g.Shapes = append(g.Shapes, translateShape(sh, dx, dy))
		}
	}
	label := translateRect(*s.Label, dx, dy)
	g.Label = &label
	g.Box = union(g.Box, label)
	return g
}
