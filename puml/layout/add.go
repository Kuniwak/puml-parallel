package layout

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
)

// add draws into doc what m says the source has and doc lacks, fresh being
// the outline of the source and d the diagram it reads as. A state goes
// below what its composite state draws, or below the drawing, in a row
// with the others added there; its composite state grows, and so does
// whatever else crosses its bottom, and what is below it moves down, and
// likewise right when the row is wider than the composite state. A
// composite state added is laid out inside, and only there. A link added
// goes straight from one state to the other, a self-loop out of its
// state's right side; a line drawn through something is Check's to tell.
func add(doc *Doc, m Mismatch, fresh Doc, d *state.Diagram) {
	if len(m.Missing) == 0 {
		return
	}
	b := newBuilder(d, frameOf(state.TopToBottom))
	ids := newIDs(*doc)
	// drawnOf is the ID in doc of each state of the outline.
	drawnOf := map[string]string{}
	for _, p := range m.Matched {
		if p.Drawn.Class != "link" {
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
		var groups []Group
		groups = append(groups, placeRow(doc, parent, tops.nodes[parent])...)
		for _, g := range groups {
			added[g.ID] = true
		}
		for _, g := range groups {
			if g.Class != "link" {
				drawnOf[g.ID] = ids.next(g.ID)
			}
		}
		for _, g := range groups {
			if g.Class == "link" {
				g.From, g.To = drawnOf[g.From], drawnOf[g.To]
			}
			g.ID = ids.renamed(g.ID, drawnOf)
			doc.Groups = append(doc.Groups, g)
		}
	}
	for _, g := range m.Missing {
		if g.Class != "link" || added[g.ID] {
			continue
		}
		from, to := groupByID(*doc, drawnOf[g.From]), groupByID(*doc, drawnOf[g.To])
		l := straightLink(g, from.Box, to.Box, loopsRight(*doc, from.ID))
		l.ID, l.From, l.To = ids.next(g.ID), from.ID, to.ID
		doc.Groups = append(doc.Groups, l)
		grow(doc, l.Box)
	}
	slices.SortStableFunc(doc.Groups, func(a, b Group) int { return classRank(a.Class) - classRank(b.Class) })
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
func placeRow(doc *Doc, parent string, nodes []*node) []Group {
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
		x, y = margin, contentsBottom(*doc, nil)+rankSep
		doc.Height = max(doc.Height, y+rowH+margin)
		doc.Width = max(doc.Width, x+rowW+margin)
	} else {
		c := byQName(*doc, parent)
		x, y = c.Box.X+clusterPad, contentsBottom(*doc, &c)+nodeSep
		if dy := y + rowH + clusterPad - (c.Box.Y + c.Box.H); dy > 0 {
			stretch(doc, false, c.Box.Y+c.Box.H, dy)
		}
		if dx := x + rowW + clusterPad - (c.Box.X + c.Box.W); dx > 0 {
			stretch(doc, true, c.Box.X+c.Box.W, dx)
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
	return out
}

// contentsBottom is the bottom of what doc draws inside c, or of the whole
// drawing when c is nil; of c's own header when it draws nothing inside.
func contentsBottom(doc Doc, c *Group) float64 {
	bottom := 0.0
	if c != nil {
		bottom = c.Box.Y
		for _, s := range c.Shapes {
			switch s.Kind {
			case "line":
				bottom = max(bottom, s.Y1)
			case "text":
				bottom = max(bottom, s.Y+s.Size*(1-ascent))
			}
		}
	}
	for _, g := range doc.Groups {
		if c != nil && (g.ID == c.ID || !inside(g.Box, c.Box)) {
			continue
		}
		bottom = max(bottom, g.Box.Y+g.Box.H)
	}
	return bottom
}

// stretch makes room of d at cut across doc, along x when alongX: whatever
// is wholly at or past cut moves by d, and a box crossing cut grows by d.
func stretch(doc *Doc, alongX bool, cut, d float64) {
	at := func(x, y float64) float64 {
		if alongX {
			return x
		}
		return y
	}
	move := func(p Point) Point {
		if at(p.X, p.Y) >= cut {
			if alongX {
				p.X += d
			} else {
				p.Y += d
			}
		}
		return p
	}
	rect := func(r Rect) Rect {
		lo, size := at(r.X, r.Y), at(r.W, r.H)
		switch {
		case lo >= cut:
			r = translateRect(r, at(d, 0), at(0, d))
		case lo+size >= cut:
			if alongX {
				r.W += d
			} else {
				r.H += d
			}
		}
		return r
	}
	for i := range doc.Groups {
		g := &doc.Groups[i]
		g.Box = rect(g.Box)
		if g.Label != nil {
			l := rect(*g.Label)
			g.Label = &l
		}
		for j := range g.Shapes {
			s := &g.Shapes[j]
			switch s.Kind {
			case "rect":
				r := rect(Rect{X: s.X, Y: s.Y, W: s.W, H: s.H})
				s.X, s.Y, s.W, s.H = r.X, r.Y, r.W, r.H
			case "ellipse":
				c := move(Point{X: s.CX, Y: s.CY})
				s.CX, s.CY = c.X, c.Y
			case "line":
				p, q := move(Point{X: s.X1, Y: s.Y1}), move(Point{X: s.X2, Y: s.Y2})
				s.X1, s.Y1, s.X2, s.Y2 = p.X, p.Y, q.X, q.Y
			case "text":
				p := move(Point{X: s.X, Y: s.Y})
				s.X, s.Y = p.X, p.Y
			case "path":
				for k := range s.D {
					for l := range s.D[k].Pts {
						s.D[k].Pts[l] = move(s.D[k].Pts[l])
					}
				}
			case "polygon":
				for k := range s.Points {
					s.Points[k] = move(s.Points[k])
				}
			}
		}
	}
	if alongX {
		doc.Width += d
	} else {
		doc.Height += d
	}
}

// loopsRight is how far right the self-loops of the state id reach in doc,
// its own right side when it has none.
func loopsRight(doc Doc, id string) float64 {
	right := groupByID(doc, id).Box
	out := right.X + right.W
	for _, g := range doc.Groups {
		if g.Class == "link" && g.From == id && g.To == id {
			out = max(out, g.Box.X+g.Box.W)
		}
	}
	return out
}

// straightLink is the link g of the outline drawn straight from the box
// from to the box to, its label beside the middle of its line; when from
// is to, out of the right side of the box and back, around whatever
// reaches right to beyond, and its label right of that.
func straightLink(g Group, from, to Rect, beyond float64) Group {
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
	out := Group{Class: "link", File: g.File, Line: g.Line, Shapes: arrowed(d, tip, toward)}
	out.Box = bounds(out.Shapes[0].D)
	if g.Label != nil {
		dx, dy := mid.X+labelGap, mid.Y-g.Label.H/2
		for _, s := range g.Shapes {
			out.Shapes = append(out.Shapes, translateShape(s, dx, dy))
		}
		l := translateRect(*g.Label, dx, dy)
		out.Label = &l
		out.Box = union(out.Box, l)
	}
	return out
}

// grow makes doc large enough for r.
func grow(doc *Doc, r Rect) {
	doc.Width = max(doc.Width, r.X+r.W+margin)
	doc.Height = max(doc.Height, r.Y+r.H+margin)
}

func groupByID(doc Doc, id string) Group {
	for _, g := range doc.Groups {
		if g.ID == id {
			return g
		}
	}
	return Group{}
}

func byQName(doc Doc, name string) Group {
	for _, g := range doc.Groups {
		if isState(g) && g.Name == name {
			return g
		}
	}
	return Group{}
}

// classRank orders the groups as Layout does: the composite states first,
// then the states, the links, the notes and the title.
func classRank(class string) int {
	switch class {
	case "cluster":
		return 0
	case "entity", "start_entity", "end_entity":
		return 1
	case "link":
		return 2
	case "note":
		return 3
	}
	return 4
}

// ids gives the groups added IDs doc does not use, each of the prefix of
// the outline ID it is given for.
type ids struct{ last map[string]int }

func newIDs(doc Doc) *ids {
	out := &ids{last: map[string]int{}}
	for _, g := range doc.Groups {
		p, n := splitID(g.ID)
		out.last[p] = max(out.last[p], n)
	}
	return out
}

func splitID(id string) (string, int) {
	i := strings.IndexFunc(id, func(r rune) bool { return r >= '0' && r <= '9' })
	if i < 0 {
		return id, 0
	}
	n, _ := strconv.Atoi(id[i:])
	return id[:i], n
}

// next is a new ID of the prefix of id.
func (s *ids) next(id string) string {
	p, _ := splitID(id)
	s.last[p]++
	return fmt.Sprintf("%s%04d", p, s.last[p])
}

// renamed is the new ID of id: the one given to it in drawnOf, else a new
// one.
func (s *ids) renamed(id string, drawnOf map[string]string) string {
	if n, ok := drawnOf[id]; ok {
		return n
	}
	return s.next(id)
}
