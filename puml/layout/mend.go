package layout

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
)

// ErrNoSource is the error of comparing a drawing that carries no source.
var ErrNoSource = errors.New("the drawing carries no source")

// Mismatch is how a drawing, edited, differs from the source it carries:
// the states and links the source has and the drawing lacks (Missing, as
// outlined), those the drawing has and the source lacks (Extra), and
// those of both, matched (Matched). A note or the title is not compared.
// Warnings are the lines of the source read but not drawn.
type Mismatch struct {
	Missing  []Item
	Extra    []Item
	Matched  []Match
	Warnings []state.Warning
}

// Item is a group of the drawing or of the outline of the source, and, of
// a link, the qualified names of its ends.
type Item struct {
	Group
	Ends Ends
}

// Match is a group of the drawing, Drawn, matched with the group of the
// source, Source, as outlined, and, of a link, the qualified names of its
// ends.
type Match struct {
	Drawn, Source Group
	Ends          Ends
}

// Ends are the qualified names of the ends of a link.
type Ends struct{ From, To string }

// EndsOf are the ends of link, by names, the qualified names of the groups
// of its drawing by ID (Doc.Names); an end names does not hold, of a link
// at a group the drawing does not draw, is "" (Compare refuses such a
// drawing).
func EndsOf(names map[string]string, link Group) Ends {
	return Ends{From: names[link.From], To: names[link.To]}
}

// String is e told as "from -> to".
func (e Ends) String() string { return e.From + " -> " + e.To }

// Relabelled are the matched links whose labels differ.
func (m Mismatch) Relabelled() []Match {
	var out []Match
	for _, p := range m.Matched {
		if p.Drawn.Class == svgclass.Link && p.Drawn.Text() != p.Source.Text() {
			out = append(out, p)
		}
	}
	return out
}

// Compare is how doc differs from its source, the groups of Missing and of
// Matched's Source those of the outline of the source: the source is read,
// not laid out, so that comparing is quick however large the drawing. A
// state is matched by its qualified name; a link by the names of its ends,
// first with a link of the same label, then, of those left, in the order
// written.
func Compare(doc Doc) (Mismatch, error) {
	m, _, err := compared(doc)
	return m, err
}

// compared is Compare's, with the diagram the source reads as.
func compared(doc Doc) (Mismatch, *state.Diagram, error) {
	if doc.Source == nil {
		return Mismatch{}, nil, ErrNoSource
	}
	d, err := state.Parse(doc.Source.Name, strings.NewReader(doc.Source.Text), doc.Source.Includer())
	if err != nil {
		return Mismatch{}, nil, fmt.Errorf("layout.Compare: the source of the drawing: %w", err)
	}
	if err := matchable(doc); err != nil {
		return Mismatch{}, nil, fmt.Errorf("layout.Compare: %w", err)
	}
	fresh := Outline(d)
	m := Mismatch{Warnings: d.Warnings}
	drawnStates, err := doc.StatesByName()
	if err != nil {
		return Mismatch{}, nil, fmt.Errorf("layout.Compare: %w", err)
	}
	freshStates, err := fresh.StatesByName()
	if err != nil {
		return Mismatch{}, nil, fmt.Errorf("layout.Compare: the source: %w", err)
	}
	for _, g := range fresh.Groups {
		if !g.IsState() {
			continue
		}
		if d, ok := drawnStates[g.Name]; ok {
			m.Matched = append(m.Matched, Match{Drawn: d, Source: g})
		} else {
			m.Missing = append(m.Missing, Item{Group: g})
		}
	}
	for _, g := range doc.Groups {
		if _, ok := freshStates[g.Name]; g.IsState() && !ok {
			m.Extra = append(m.Extra, Item{Group: g})
		}
	}
	drawnLinks, freshLinks := doc.LinksByEnds(), fresh.LinksByEnds()
	for _, e := range endsInOrder(fresh) {
		missing, extra, matched := matchLinks(drawnLinks[e], freshLinks[e])
		m.Missing = append(m.Missing, items(missing, e)...)
		m.Extra = append(m.Extra, items(extra, e)...)
		for _, p := range matched {
			p.Ends = e
			m.Matched = append(m.Matched, p)
		}
	}
	for _, e := range endsInOrder(doc) {
		if _, ok := freshLinks[e]; !ok {
			m.Extra = append(m.Extra, items(drawnLinks[e], e)...)
		}
	}
	return m, d, nil
}

// matchable refuses doc unless its ranks go a way a drawing's go, each of
// its groups is of a class a drawing has and each of its links goes
// between states it draws, so that every group can be matched with the
// source, or told apart from it, and what is added goes the drawing's way.
func matchable(doc Doc) error {
	if doc.Direction != state.TopToBottom && doc.Direction != state.LeftToRight {
		return fmt.Errorf("the drawing's ranks go %q, which is neither %q nor %q", doc.Direction, state.TopToBottom, state.LeftToRight)
	}
	drawn := map[string]bool{}
	for _, g := range doc.Groups {
		switch {
		case g.IsState():
			drawn[g.ID] = true
		case g.Class == svgclass.Link, g.Class == svgclass.Note, g.Class == svgclass.Title:
		default:
			return fmt.Errorf("the drawing has the group %s of the class %q, which no drawing has", g.ID, g.Class)
		}
	}
	for _, g := range doc.Groups {
		if g.Class != svgclass.Link {
			continue
		}
		for _, end := range []string{g.From, g.To} {
			if !drawn[end] {
				return fmt.Errorf("the drawing has the link %s at %q, which it draws no state as", g.ID, end)
			}
		}
	}
	return nil
}

// StatesByName are the states d draws by their qualified names, refused
// when it draws one twice, which no state can be matched with.
func (d Doc) StatesByName() (map[string]Group, error) {
	out := map[string]Group{}
	for _, g := range d.Groups {
		if !g.IsState() {
			continue
		}
		if was, ok := out[g.Name]; ok {
			return nil, fmt.Errorf("the drawing draws the state %q twice, as %s and %s", g.Name, was.ID, g.ID)
		}
		out[g.Name] = g
	}
	return out, nil
}

// items are the links gs, of the ends e.
func items(gs []Group, e Ends) []Item {
	out := make([]Item, len(gs))
	for i, g := range gs {
		out[i] = Item{Group: g, Ends: e}
	}
	return out
}

// LinksByEnds are the links of d by their ends (EndsOf), each list in the
// order the links are written.
func (d Doc) LinksByEnds() map[Ends][]Group {
	names := d.Names()
	out := map[Ends][]Group{}
	for _, g := range d.Groups {
		if g.Class == svgclass.Link {
			e := EndsOf(names, g)
			out[e] = append(out[e], g)
		}
	}
	return out
}

// endsInOrder are the ends of the links of doc, each once, in the order
// doc draws their first links.
func endsInOrder(doc Doc) []Ends {
	names := doc.Names()
	var out []Ends
	seen := map[Ends]bool{}
	for _, g := range doc.Groups {
		if e := EndsOf(names, g); g.Class == svgclass.Link && !seen[e] {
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

// Mend is doc made to agree with its source, as Compare matches them: what
// the source lacks removed, moving nothing else; each link matched drawn
// with the label of the source where its label was; each group matched
// told where the source now writes it; and what the source has and doc
// lacks added (add). The Mismatch is what was mended.
func Mend(doc Doc) (Doc, Mismatch, error) {
	m, d, err := compared(doc)
	if err != nil {
		return Doc{}, Mismatch{}, err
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
			if g.Class == svgclass.Link && g.Text() != s.Text() {
				var err error
				if g, err = g.Relabel(s); err != nil {
					return Doc{}, Mismatch{}, fmt.Errorf("layout.Mend: %w", err)
				}
			}
		}
		out.Groups = append(out.Groups, g)
	}
	if err := add(&out, m, d); err != nil {
		return Doc{}, Mismatch{}, fmt.Errorf("layout.Mend: %w", err)
	}
	return roundDoc(out), m, nil
}

// Relabel is the link g drawn with the label of s, the same link outlined
// (Outline): where g's label was, else beside the middle of g's line
// (LabelBeside, MiddleOf); an error when g draws no line, or a line not as
// Seg says (CheckPath).
func (g Group) Relabel(s Group) (Group, error) {
	drawn := slices.DeleteFunc(slices.Clone(g.Shapes), func(sh Shape) bool { return sh.Kind == "text" })
	line := slices.IndexFunc(drawn, func(sh Shape) bool { return sh.Part == PartLine && sh.Kind == "path" })
	if line < 0 {
		return Group{}, fmt.Errorf("the link %s draws no line to put its label on", g.ID)
	}
	if err := CheckPath(drawn[line].D); err != nil {
		return Group{}, fmt.Errorf("the link %s draws its line as no path: %v", g.ID, err)
	}
	g.Shapes = drawn
	g.Box = bounds(drawn[line].D)
	if s.Label == nil {
		g.Label = nil
		return g, nil
	}
	at := LabelBeside(MiddleOf(drawn[line].D), *s.Label)
	if g.Label != nil {
		at = *g.Label
	}
	g.Label = nil
	return g.WithLabelOf(s, Point{X: at.X, Y: at.Y}), nil
}

// WithLabelOf is g with the label of s, its text and Label, moved so that
// the top left of Label is at, and g's Box grown to hold it; g as it is
// when s has no label.
func (g Group) WithLabelOf(s Group, at Point) Group {
	if s.Label == nil {
		return g
	}
	dx, dy := at.X-s.Label.X, at.Y-s.Label.Y
	shapes := slices.Clone(g.Shapes)
	for _, sh := range s.Shapes {
		if sh.Kind == "text" {
			shapes = append(shapes, translateShape(sh, dx, dy))
		}
	}
	g.Shapes = shapes
	label := translateRect(*s.Label, dx, dy)
	g.Label = &label
	g.Box = union(g.Box, label)
	return g
}

// Outline is what d draws, with the IDs and names Layout gives it, but not
// laid out: each state, composite state and pseudo-state with no box and
// no shape, and each link with its label measured at the origin, Label its
// box there, and no line.
func Outline(d *state.Diagram) Doc {
	b := newBuilder(d, frameOf(d.Direction))
	doc := Doc{Kind: DocKind, Version: DocVersion}
	for _, st := range b.states {
		class := svgclass.Entity
		if st.Inner != nil {
			class = svgclass.Cluster
		}
		doc.Groups = append(doc.Groups, b.stateOf(st, class))
	}
	for _, s := range b.scopes {
		if id := b.starts[s]; id != "" {
			doc.Groups = append(doc.Groups, Group{Class: svgclass.Start, ID: id, Name: pseudoName(s, "start")})
		}
		if id := b.ends[s]; id != "" {
			doc.Groups = append(doc.Groups, Group{Class: svgclass.End, ID: id, Name: pseudoName(s, "end")})
		}
	}
	for _, s := range b.scopes {
		for _, e := range s.Edges {
			g := b.linkOf(e)
			if e.Label != "" {
				lb := measureText(e.Label, labelSize, creole.Style{})
				g.Shapes = lb.place(0, 0, lb.w)
				g.Label = &Rect{W: lb.w, H: lb.h}
			}
			doc.Groups = append(doc.Groups, g)
		}
	}
	return roundDoc(doc)
}
