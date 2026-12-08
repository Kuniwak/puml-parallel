// Package layoutcheck finds the faults of a drawing a reader would trip
// over: a thing drawn over another, a line through a thing, a thing out of
// the drawing, or a label away from its line.
package layoutcheck

import (
	"fmt"
	"math"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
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
	// layout.MaxLabelDistance from its own line, a line of its text, aligned to a
	// side, ending further than that from its own line running beside it,
	// or nearer another line than its own, the nearest of them (the least
	// ID of those as near) then B. A label of a link with no line is
	// always away.
	LabelAway = "label away"
)

// item is a box Check looks at: the group, what of it the box is, and the
// qualified name of the scope it is drawn in.
type item struct {
	id    string
	box   layout.Rect
	scope string
	// cluster tells whether the box is that of a composite state, which the
	// things inside it are drawn over.
	cluster bool
	name    string
}

// Check finds the problems of doc.
func Check(doc layout.Doc) []Problem {
	names := doc.Names()
	var items []item
	for _, g := range doc.Groups {
		switch g.Class {
		case svgclass.Entity, svgclass.Start, svgclass.End, svgclass.Cluster:
			items = append(items, item{id: g.ID, box: g.Box, scope: parentOf(g.Name), cluster: g.Class == svgclass.Cluster, name: g.Name})
		case svgclass.Note, svgclass.Title:
			items = append(items, item{id: g.ID, box: g.Box, scope: g.Name})
		case svgclass.Link:
			if g.Label != nil {
				items = append(items, item{id: g.ID, box: *g.Label, scope: commonScope(names[g.From], names[g.To])})
			}
		}
	}
	var out []Problem
	bounds := layout.Rect{W: doc.Width, H: doc.Height}
	for i, a := range items {
		if !a.box.Inside(bounds) {
			out = append(out, Problem{Kind: OutOfBounds, A: a.id})
		}
		for _, b := range items[:i] {
			if a.id == b.id || within(a, b) || within(b, a) {
				continue
			}
			if a.box.Overlaps(b.box) {
				out = append(out, Problem{Kind: Overlap, A: b.id, B: a.id})
			}
		}
	}
	for _, g := range doc.Groups {
		if g.Class != svgclass.Link {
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
func labelsAway(doc layout.Doc) []Problem {
	var links []layout.Group
	for _, g := range doc.Groups {
		if g.Class == svgclass.Link {
			links = append(links, g)
		}
	}
	var out []Problem
	for _, g := range links {
		if g.Label == nil {
			continue
		}
		own := distanceTo(*g.Label, g)
		if own > layout.MaxLabelDistance || raggedFrom(g) {
			out = append(out, Problem{Kind: LabelAway, A: g.ID})
			continue
		}
		if h, ok := nearestOther(*g.Label, g.ID, links, own); ok {
			out = append(out, Problem{Kind: LabelAway, A: g.ID, B: h})
		}
	}
	return out
}

// nearestOther is the ID of the line of links, other than that of the link
// id, nearest r and nearer it than within, the least ID of those as near.
func nearestOther(r layout.Rect, id string, links []layout.Group, within float64) (string, bool) {
	best, d := "", within
	for _, h := range links {
		if h.ID == id {
			continue
		}
		if dh := distanceTo(r, h); dh < d || dh == d && best != "" && h.ID < best {
			best, d = h.ID, dh
		}
	}
	return best, best != ""
}

// raggedFrom tells whether a line of the text of the label of g, aligned
// to a side of the label, ends further than layout.MaxLabelDistance from the line
// of g running down beside the label. A centred line is let be, and so is
// a line of a label above or below its line, as the lines of a text stack.
func raggedFrom(g layout.Group) bool {
	r := *g.Label
	at, ok := nearestBeside(r, g)
	if !ok {
		return false
	}
	const eps = 0.5
	for _, s := range g.Shapes {
		if s.Kind != "text" {
			continue
		}
		before, after := s.X-r.X, r.X+r.W-(s.X+s.W)
		if math.Abs(before-after) < eps && after > eps {
			continue
		}
		gap := s.X - at.X
		if at.X >= r.X+r.W {
			gap = at.X - (s.X + s.W)
		}
		if gap > layout.MaxLabelDistance {
			return true
		}
	}
	return false
}

// nearestBeside is the point of a line of the link g nearest r of those
// level with r and left or right of it, if there is one within
// layout.MaxLabelDistance.
func nearestBeside(r layout.Rect, g layout.Group) (layout.Point, bool) {
	best, ok, d := layout.Point{}, false, layout.MaxLabelDistance
	for _, s := range g.Shapes {
		if s.Kind != "path" {
			continue
		}
		for _, p := range layout.Sample(s.D) {
			if p.Y <= r.Y || p.Y >= r.Y+r.H || (p.X > r.X && p.X < r.X+r.W) {
				continue
			}
			if dp := r.DistanceTo(p); dp <= d {
				best, ok, d = p, true, dp
			}
		}
	}
	return best, ok
}

// distanceTo is how far r is from the nearest point of a line of the link
// g, infinite if it has none.
func distanceTo(r layout.Rect, g layout.Group) float64 {
	d := math.Inf(1)
	for _, s := range g.Shapes {
		if s.Kind == "path" {
			d = min(d, r.DistanceToPath(s.D))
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

// crosses tells whether a line of the link g runs through r, its ends
// aside: a line leaves and meets a box at its border, and its arrow head
// lies on that border.
func crosses(g layout.Group, r layout.Rect) bool {
	shrunk := layout.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
	for _, s := range g.Shapes {
		if s.Kind != "path" {
			continue
		}
		for _, p := range layout.Sample(s.D) {
			if p.X > shrunk.X && p.X < shrunk.X+shrunk.W && p.Y > shrunk.Y && p.Y < shrunk.Y+shrunk.H {
				return true
			}
		}
	}
	return false
}
