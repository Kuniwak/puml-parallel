package layout

import (
	"fmt"
	"math"
	"strings"
)

// Problem is a fault of a drawing that a reader would trip over: two
// things drawn one over the other, or a line drawn through a thing.
type Problem struct {
	Kind string
	// A and B are the IDs of the groups at fault.
	A, B string
}

func (p Problem) String() string { return fmt.Sprintf("%s: %s, %s", p.Kind, p.A, p.B) }

const (
	// Overlap is two boxes, of states, labels, notes or the title, one
	// over the other, but a state inside the composite state it is in.
	Overlap = "overlap"
	// LineThrough is a line drawn through a label or a state other than
	// those at its ends.
	LineThrough = "line through"
	// OutOfBounds is a thing drawn outside the drawing.
	OutOfBounds = "out of bounds"
	// LabelAway is a label a reader cannot tell the line of: further than
	// maxLabelDistance from its own line, or no nearer it than another
	// line, which is then B.
	LabelAway = "label away"
)

// maxLabelDistance is the furthest a label stands from its own line.
const maxLabelDistance = 2 * labelGap

// item is a box Check looks at: the group, what of it the box is, and the
// qualified name of the scope it is drawn in.
type item struct {
	id    string
	box   Rect
	scope string
	// cluster tells whether the box is that of a composite state, which the
	// things inside it are drawn over.
	cluster bool
	name    string
}

// Check finds the problems of doc.
func Check(doc Doc) []Problem {
	names := map[string]string{}
	for _, g := range doc.Groups {
		if g.Name != "" {
			names[g.ID] = g.Name
		}
	}
	var items []item
	for _, g := range doc.Groups {
		switch g.Class {
		case "entity", "start_entity", "end_entity", "cluster":
			items = append(items, item{id: g.ID, box: g.Box, scope: parentOf(g.Name), cluster: g.Class == "cluster", name: g.Name})
		case "note", "title":
			items = append(items, item{id: g.ID, box: g.Box, scope: g.Name})
		case "link":
			if g.Label != nil {
				items = append(items, item{id: g.ID, box: *g.Label, scope: commonScope(names[g.From], names[g.To])})
			}
		}
	}
	var out []Problem
	bounds := Rect{W: doc.Width, H: doc.Height}
	for i, a := range items {
		if !inside(a.box, bounds) {
			out = append(out, Problem{Kind: OutOfBounds, A: a.id})
		}
		for _, b := range items[:i] {
			if a.id == b.id || within(a, b) || within(b, a) {
				continue
			}
			if overlaps(a.box, b.box) {
				out = append(out, Problem{Kind: Overlap, A: b.id, B: a.id})
			}
		}
	}
	for _, g := range doc.Groups {
		if g.Class != "link" {
			continue
		}
		for _, it := range items {
			if it.cluster || it.id == g.ID || it.id == g.From || it.id == g.To {
				continue
			}
			if isAncestor(it.name, names[g.From]) || isAncestor(it.name, names[g.To]) {
				continue
			}
			if crosses(g, it.box) {
				out = append(out, Problem{Kind: LineThrough, A: g.ID, B: it.id})
			}
		}
	}
	return append(out, labelsAway(doc)...)
}

// labelsAway finds the labels of doc a reader cannot tell the line of.
func labelsAway(doc Doc) []Problem {
	var links []Group
	for _, g := range doc.Groups {
		if g.Class == "link" {
			links = append(links, g)
		}
	}
	var out []Problem
	for _, g := range links {
		if g.Label == nil {
			continue
		}
		own := distanceTo(*g.Label, g)
		if own > maxLabelDistance {
			out = append(out, Problem{Kind: LabelAway, A: g.ID})
			continue
		}
		for _, h := range links {
			if h.ID != g.ID && distanceTo(*g.Label, h) < own {
				out = append(out, Problem{Kind: LabelAway, A: g.ID, B: h.ID})
				break
			}
		}
	}
	return out
}

// distanceTo is how far r is from the nearest point of a line of the link
// g, infinite if it has none.
func distanceTo(r Rect, g Group) float64 {
	d := math.Inf(1)
	for _, s := range g.Shapes {
		if s.Kind != "path" {
			continue
		}
		for _, p := range sample(s.D) {
			dx := max(r.X-p.X, 0, p.X-r.X-r.W)
			dy := max(r.Y-p.Y, 0, p.Y-r.Y-r.H)
			d = min(d, math.Hypot(dx, dy))
		}
	}
	return d
}

// within tells whether a is drawn inside the composite state b.
func within(a, b item) bool {
	return b.cluster && (a.scope == b.name || strings.HasPrefix(a.scope, b.name+"."))
}

// isAncestor tells whether the composite state named a holds the entity
// named n.
func isAncestor(a, n string) bool {
	return a != "" && strings.HasPrefix(n, a+".")
}

// parentOf is the qualified name of the scope the entity named name is in.
func parentOf(name string) string {
	if i := strings.Index(name, ".."); i >= 0 {
		// A pseudo-state, "scope..start.id", or ".start." at the top.
		return name[:i]
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[:i]
	}
	return ""
}

// commonScope is the innermost scope holding both the entities named a and
// b.
func commonScope(a, b string) string {
	pa, pb := strings.Split(parentOf(a), "."), strings.Split(parentOf(b), ".")
	var out []string
	for i := 0; i < len(pa) && i < len(pb) && pa[i] == pb[i] && pa[i] != ""; i++ {
		out = append(out, pa[i])
	}
	return strings.Join(out, ".")
}

// overlaps tells whether a and b share more than a border.
func overlaps(a, b Rect) bool {
	const eps = 1e-6
	return a.X < b.X+b.W-eps && b.X < a.X+a.W-eps && a.Y < b.Y+b.H-eps && b.Y < a.Y+a.H-eps
}

func inside(a, b Rect) bool {
	const eps = 1e-6
	return a.X >= b.X-eps && a.Y >= b.Y-eps && a.X+a.W <= b.X+b.W+eps && a.Y+a.H <= b.Y+b.H+eps
}

// crosses tells whether a line of the link g runs through r, its ends
// aside: a line leaves and meets a box at its border, and its arrow head
// lies on that border.
func crosses(g Group, r Rect) bool {
	shrunk := Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
	for _, s := range g.Shapes {
		if s.Kind != "path" {
			continue
		}
		for _, p := range sample(s.D) {
			if p.X > shrunk.X && p.X < shrunk.X+shrunk.W && p.Y > shrunk.Y && p.Y < shrunk.Y+shrunk.H {
				return true
			}
		}
	}
	return false
}

// sample are points along the path d, a few per segment.
func sample(d []Seg) []Point {
	var out []Point
	var at Point
	for _, s := range d {
		switch s.Op {
		case "M":
			at = s.Pts[0]
		case "L":
			b := s.Pts[0]
			n := int(math.Max(2, math.Hypot(b.X-at.X, b.Y-at.Y)/2))
			for i := 1; i <= n; i++ {
				t := float64(i) / float64(n)
				out = append(out, Point{X: at.X + (b.X-at.X)*t, Y: at.Y + (b.Y-at.Y)*t})
			}
			at = b
		case "C":
			c1, c2, b := s.Pts[0], s.Pts[1], s.Pts[2]
			for i := 1; i <= 32; i++ {
				t := float64(i) / 32
				u := 1 - t
				out = append(out, Point{
					X: u*u*u*at.X + 3*u*u*t*c1.X + 3*u*t*t*c2.X + t*t*t*b.X,
					Y: u*u*u*at.Y + 3*u*u*t*c1.Y + 3*u*t*t*c2.Y + t*t*t*b.Y,
				})
			}
			at = b
		}
	}
	return out
}
