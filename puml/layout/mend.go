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
// the links of both whose labels differ (Relabelled). A note or the title
// is not compared.
type Mismatch struct {
	Missing    []Group
	Extra      []Group
	Relabelled []Relabelling
}

// Relabelling is a link of the drawing, Drawn, matched with the link of the
// source, Source, as laid out afresh, whose label it does not draw.
type Relabelling struct {
	Drawn, Source Group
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
		if isState(g) && !drawnStates[g.Name] {
			m.Missing = append(m.Missing, g)
		}
	}
	for _, g := range doc.Groups {
		if isState(g) && !freshStates[g.Name] {
			m.Extra = append(m.Extra, g)
		}
	}
	drawnLinks, freshLinks := linksByEnds(doc), linksByEnds(fresh)
	for _, e := range endsInOrder(fresh) {
		missing, extra, relabelled := matchLinks(drawnLinks[e], freshLinks[e])
		m.Missing = append(m.Missing, missing...)
		m.Extra = append(m.Extra, extra...)
		m.Relabelled = append(m.Relabelled, relabelled...)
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

func statesOf(doc Doc) map[string]bool {
	out := map[string]bool{}
	for _, g := range doc.Groups {
		if isState(g) {
			out[g.Name] = true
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
func matchLinks(drawn, fresh []Group) (missing, extra []Group, relabelled []Relabelling) {
	used := make([]bool, len(drawn))
	var leftFresh []Group
	for _, f := range fresh {
		found := false
		for i, d := range drawn {
			if !used[i] && d.Text() == f.Text() {
				used[i], found = true, true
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
		relabelled = append(relabelled, Relabelling{Drawn: leftDrawn[i], Source: leftFresh[i]})
	}
	return leftFresh[n:], leftDrawn[n:], relabelled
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
