package layout

import (
	"fmt"
	"math"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
)

// add draws into doc what m says the source has and doc lacks, fresh being
// the outline of the source and d the diagram it reads as. A state goes
// below what its composite state draws, or below the drawing, in a row
// with the others added there; its composite state grows, and so does
// whatever else crosses its bottom, and what is below it moves down, and
// likewise right when the row is wider than the composite state. A
// composite state added is laid out inside, and only there, the way the
// drawing's ranks go. A link added
// goes straight from one state to the other, a self-loop out of its
// state's right side; a line drawn through something is Check's to tell.
func add(doc *Doc, m Mismatch, fresh Doc, d *state.Diagram) error {
	if len(m.Missing) == 0 {
		return nil
	}
	b := newBuilder(d, frameOf(doc.Direction))
	ids := doc.IDs()
	// drawnOf is the ID in doc of each state of the outline.
	drawnOf := map[string]string{}
	for _, p := range m.Matched {
		if p.Drawn.Class != svgclass.Link {
			drawnOf[p.Source.ID] = p.Drawn.ID
		}
	}
	missing := map[string]bool{}
	for _, g := range m.Missing {
		missing[g.Name] = true
	}
	tops := topsByParent(d, b, missing)
	added := map[string]bool{}
	for _, parent := range tops.order {
		groups, err := placeRow(doc, parent, tops.nodes[parent])
		if err != nil {
			return err
		}
		for _, g := range groups {
			added[g.ID] = true
		}
		for _, g := range groups {
			if g.Class != svgclass.Link {
				drawnOf[g.ID] = ids.Next(g.ID)
			}
		}
		for _, g := range groups {
			if g.Class == svgclass.Link {
				g.From, g.To = drawnOf[g.From], drawnOf[g.To]
			}
			g.ID = renamed(ids, g.ID, drawnOf)
			doc.Groups = append(doc.Groups, g)
		}
	}
	for _, g := range m.Missing {
		if g.Class != svgclass.Link || added[g.ID] {
			continue
		}
		from, ok := doc.GroupByID(drawnOf[g.From])
		if !ok {
			return fmt.Errorf("the edge %s: no group of the ID %q is drawn to draw it from or to", g.Ends, drawnOf[g.From])
		}
		to, ok := doc.GroupByID(drawnOf[g.To])
		if !ok {
			return fmt.Errorf("the edge %s: no group of the ID %q is drawn to draw it from or to", g.Ends, drawnOf[g.To])
		}
		l := StraightLink(g.Group, from.Box, to.Box, doc.LoopsRight(from))
		l.ID, l.From, l.To = ids.Next(g.ID), from.ID, to.ID
		doc.Groups = append(doc.Groups, l)
		*doc = doc.Fit(l.Box)
	}
	slices.SortStableFunc(doc.Groups, func(a, b Group) int { return classRank(a.Class) - classRank(b.Class) })
	return nil
}

// tops are the states to add whose composite state is drawn, each list
// under the qualified name of its composite state, "" for the diagram, in
// the order the source writes them.
type tops struct {
	order []string
	nodes map[string][]*node
}

func topsByParent(d *state.Diagram, b *builder, missing map[string]bool) tops {
	out := tops{nodes: map[string][]*node{}}
	put := func(parent string, n *node) {
		if _, ok := out.nodes[parent]; !ok {
			out.order = append(out.order, parent)
		}
		out.nodes[parent] = append(out.nodes[parent], n)
	}
	var walk func(s *state.Scope)
	walk = func(s *state.Scope) {
		parent := scopeName(s)
		if parent != "" && missing[parent] {
			return
		}
		for _, kind := range []string{"start", "end"} {
			id := b.starts[s]
			if kind == "end" {
				id = b.ends[s]
			}
			if id != "" && missing[pseudoName(s, kind)] {
				put(parent, b.pseudoNode(s, kind, id))
			}
		}
		for _, st := range s.States {
			if missing[st.QName()] {
				put(parent, b.stateNode(st))
				continue
			}
			if st.Inner != nil {
				walk(st.Inner)
			}
		}
	}
	walk(d.Root)
	return out
}

// placeRow draws nodes in a row below what the composite state named
// parent draws in doc, "" for the whole drawing, making room for them.
func placeRow(doc *Doc, parent string, nodes []*node) ([]Group, error) {
	rowW, rowH := 0.0, 0.0
	for i, n := range nodes {
		if i > 0 {
			rowW += nodeSep
		}
		rowW += n.w
		rowH = max(rowH, n.h)
	}
	var x, y float64
	if parent == "" {
		x, y = margin, doc.Bottom()+rankSep
		doc.Height = max(doc.Height, y+rowH+margin)
		doc.Width = max(doc.Width, x+rowW+margin)
	} else {
		c, ok := doc.StateByName(parent)
		if !ok {
			return nil, fmt.Errorf("no state %q is drawn to draw into", parent)
		}
		x, y = c.Box.X+clusterPad, doc.ContentsBottom(c)+nodeSep
		if dy := y + rowH + clusterPad - (c.Box.Y + c.Box.H); dy > 0 {
			*doc = doc.Stretch(false, c.Box.Y+c.Box.H, dy)
		}
		if dx := x + rowW + clusterPad - (c.Box.X + c.Box.W); dx > 0 {
			*doc = doc.Stretch(true, c.Box.X+c.Box.W, dx)
		}
	}
	var out []Group
	for _, n := range nodes {
		p := n.draw(Rect{X: x, Y: y, W: n.w, H: n.h})
		for _, gs := range [][]Group{p.clusters, p.entities, p.links, p.notes} {
			out = append(out, gs...)
		}
		x += n.w + nodeSep
	}
	return out, nil
}

// Bottom is the bottom of what d draws, 0 when it draws nothing.
func (d Doc) Bottom() float64 {
	bottom := 0.0
	for _, g := range d.Groups {
		bottom = max(bottom, g.Box.Y+g.Box.H)
	}
	return bottom
}

// ContentsBottom is the bottom of what d draws inside the composite state
// c; of c's own header when it draws nothing inside.
func (d Doc) ContentsBottom(c Group) float64 {
	bottom := c.Box.Y
	for _, s := range c.Shapes {
		switch s.Kind {
		case "line":
			bottom = max(bottom, s.Y1)
		case "text":
			bottom = max(bottom, s.Y+s.Size*(1-ascent))
		}
	}
	for _, g := range d.Groups {
		if g.ID != c.ID && inside(g.Box, c.Box) {
			bottom = max(bottom, g.Box.Y+g.Box.H)
		}
	}
	return bottom
}

// Stretch is d with room of by at cut across it, along x when alongX:
// whatever is wholly at or past cut moved by by, and a box crossing cut
// grown by it.
func (d Doc) Stretch(alongX bool, cut, by float64) Doc {
	move := func(p Point) Point {
		switch {
		case alongX && p.X >= cut:
			p.X += by
		case !alongX && p.Y >= cut:
			p.Y += by
		}
		return p
	}
	groups := make([]Group, len(d.Groups))
	for i, g := range d.Groups {
		groups[i] = g.Map(move)
	}
	d.Groups = groups
	if alongX {
		d.Width += by
	} else {
		d.Height += by
	}
	return d
}

// LoopsRight is how far right the self-loops of the state st reach in d,
// its own right side when it has none: the beyond of a self-loop added to
// st (StraightLink).
func (d Doc) LoopsRight(st Group) float64 {
	out := st.Box.X + st.Box.W
	for _, g := range d.Groups {
		if g.Class == svgclass.Link && g.From == st.ID && g.To == st.ID {
			out = max(out, g.Box.X+g.Box.W)
		}
	}
	return out
}

// StraightLink is the link g of an outline (Outline) drawn straight from
// the box from to the box to, its label beside the middle of its line
// (LabelBeside); when from is to, out of the right side of the box and
// back, around whatever reaches right to beyond, and its label right of
// that.
func StraightLink(g Group, from, to Rect, beyond float64) Group {
	var d []Seg
	var tip, toward, mid Point
	if from == to {
		right, cy := from.X+from.W, from.Y+from.H/2
		// The ear of a loop reaches three quarters of its control points.
		reach := max(earReach, (beyond-right+loopSep)/0.75)
		p, q := Point{X: right, Y: cy - loopSpacing/2}, Point{X: right, Y: cy + loopSpacing/2}
		c1, c2 := Point{X: right + reach, Y: cy - reach}, Point{X: right + reach, Y: cy + reach}
		d = []Seg{{Op: "M", Pts: []Point{p}}, {Op: "C", Pts: []Point{c1, c2, q}}}
		tip, toward, mid = q, c2, Point{X: right + reach*0.75, Y: cy}
	} else {
		a, c := centre(from), centre(to)
		p, q := clip(from, a, c), clip(to, c, a)
		d = []Seg{{Op: "M", Pts: []Point{p}}, {Op: "L", Pts: []Point{q}}}
		tip, toward, mid = q, p, Point{X: (p.X + q.X) / 2, Y: (p.Y + q.Y) / 2}
	}
	out := Group{Class: svgclass.Link, File: g.File, Line: g.Line, Shapes: arrowed(d, tip, toward)}
	out.Box = bounds(out.Shapes[0].D)
	if g.Label != nil {
		l := LabelBeside(mid, *g.Label)
		dx, dy := l.X-g.Label.X, l.Y-g.Label.Y
		for _, s := range g.Shapes {
			out.Shapes = append(out.Shapes, translateShape(s, dx, dy))
		}
		out.Label = &l
		out.Box = union(out.Box, l)
	}
	return out
}

// LabelBeside is the box label moved to the right of the point mid of a
// line, a gap from it, centred on it top to bottom.
func LabelBeside(mid Point, label Rect) Rect {
	return Rect{X: mid.X + labelGap, Y: mid.Y - label.H/2, W: label.W, H: label.H}
}

// MiddleOf is the point halfway along the path d, as far along it from its
// start as from its end, a curve measured by sampling; d starts with a
// point.
func MiddleOf(d []Seg) Point {
	pts := append([]Point{d[0].Pts[0]}, sample(d)...)
	total := 0.0
	for i := 1; i < len(pts); i++ {
		total += math.Hypot(pts[i].X-pts[i-1].X, pts[i].Y-pts[i-1].Y)
	}
	left := total / 2
	for i := 1; i < len(pts); i++ {
		step := math.Hypot(pts[i].X-pts[i-1].X, pts[i].Y-pts[i-1].Y)
		if step >= left && step > 0 {
			t := left / step
			return Point{X: pts[i-1].X + (pts[i].X-pts[i-1].X)*t, Y: pts[i-1].Y + (pts[i].Y-pts[i-1].Y)*t}
		}
		left -= step
	}
	return pts[len(pts)-1]
}

// Fit is d made large enough for r and the margin around it.
func (d Doc) Fit(r Rect) Doc {
	d.Width = max(d.Width, r.X+r.W+margin)
	d.Height = max(d.Height, r.Y+r.H+margin)
	return d
}

// renamed is the new ID of id: the one given to it in drawnOf, else a new
// one of ids.
func renamed(ids *IDs, id string, drawnOf map[string]string) string {
	if n, ok := drawnOf[id]; ok {
		return n
	}
	return ids.Next(id)
}
