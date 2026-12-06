package layout

import (
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
)

// frame turns the coordinates the layered layout works in, x along a rank
// and y across the ranks, into those of the drawing: the same for a drawing
// going top to bottom, transposed for one going left to right.
type frame struct{ lr bool }

func frameOf(d state.Direction) frame { return frame{lr: d == state.LeftToRight} }

// size is the size along a rank and across the ranks of a box w by h.
func (f frame) size(w, h float64) (float64, float64) {
	if f.lr {
		return h, w
	}
	return w, h
}

func (f frame) point(p Point) Point {
	if f.lr {
		return Point{X: p.Y, Y: p.X}
	}
	return p
}

func (f frame) rect(r Rect) Rect {
	if f.lr {
		return Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
	}
	return r
}

func (f frame) segs(d []Seg) []Seg { return mapSegs(d, f.point) }

func translatePoint(p Point, dx, dy float64) Point { return Point{X: p.X + dx, Y: p.Y + dy} }

func translateRect(r Rect, dx, dy float64) Rect {
	return Rect{X: r.X + dx, Y: r.Y + dy, W: r.W, H: r.H}
}

func translateSegs(d []Seg, dx, dy float64) []Seg { return mapSegs(d, shift(dx, dy)) }

// mapSegs are the segments d with each of their points p moved to f(p).
func mapSegs(d []Seg, f func(Point) Point) []Seg {
	out := make([]Seg, len(d))
	for i, s := range d {
		out[i] = Seg{Op: s.Op, Pts: mapPoints(s.Pts, f)}
	}
	return out
}

// translateShape is s moved by dx, dy: a rect keeps its size to the bit,
// which mapShape, moving its corners, would not.
func translateShape(s Shape, dx, dy float64) Shape {
	if s.Kind == "rect" {
		s.X, s.Y = s.X+dx, s.Y+dy
		return s
	}
	return mapShape(s, shift(dx, dy))
}

// mapShape is s with each of its points p moved to f(p): a rect by its
// top left and bottom right corners, so that it grows when f moves one
// and not the other.
func mapShape(s Shape, f func(Point) Point) Shape {
	switch s.Kind {
	case "rect":
		r := mapRect(Rect{X: s.X, Y: s.Y, W: s.W, H: s.H}, f)
		s.X, s.Y, s.W, s.H = r.X, r.Y, r.W, r.H
	case "text":
		p := f(Point{X: s.X, Y: s.Y})
		s.X, s.Y = p.X, p.Y
	case "ellipse":
		c := f(Point{X: s.CX, Y: s.CY})
		s.CX, s.CY = c.X, c.Y
	case "line":
		p, q := f(Point{X: s.X1, Y: s.Y1}), f(Point{X: s.X2, Y: s.Y2})
		s.X1, s.Y1, s.X2, s.Y2 = p.X, p.Y, q.X, q.Y
	case "path":
		s.D = mapSegs(s.D, f)
	case "polygon":
		s.Points = mapPoints(s.Points, f)
	}
	return s
}

func mapPoints(pts []Point, f func(Point) Point) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[i] = f(p)
	}
	return out
}

// mapRect is r with its top left and bottom right corners moved by f.
func mapRect(r Rect, f func(Point) Point) Rect {
	a, b := f(Point{X: r.X, Y: r.Y}), f(Point{X: r.X + r.W, Y: r.Y + r.H})
	return Rect{X: a.X, Y: a.Y, W: b.X - a.X, H: b.Y - a.Y}
}

// Map is g with each of its points moved by f: a rect by its top left and
// bottom right corners, so that it grows when f moves one and not the
// other.
func (g Group) Map(f func(Point) Point) Group {
	return remadeGroup(g, func(r Rect) Rect { return mapRect(r, f) }, func(s Shape) Shape { return mapShape(s, f) })
}

// Translate is g moved by dx, dy, its rects keeping their sizes to the bit.
func (g Group) Translate(dx, dy float64) Group {
	return remadeGroup(g, func(r Rect) Rect { return translateRect(r, dx, dy) }, func(s Shape) Shape { return translateShape(s, dx, dy) })
}

// remadeGroup is g with its box and label remade by rect and its shapes by
// shape, sharing nothing with g that they change.
func remadeGroup(g Group, rect func(Rect) Rect, shape func(Shape) Shape) Group {
	g.Box = rect(g.Box)
	if g.Label != nil {
		l := rect(*g.Label)
		g.Label = &l
	}
	shapes := make([]Shape, len(g.Shapes))
	for i, s := range g.Shapes {
		shapes[i] = shape(s)
	}
	g.Shapes = shapes
	return g
}

// shift moves a point by dx, dy.
func shift(dx, dy float64) func(Point) Point {
	return func(p Point) Point { return translatePoint(p, dx, dy) }
}

// sideOfLabel is the side of its line the label b asks to stand on in the
// layered layout: when the ranks go down, the side its ragged lines are
// aligned to, right for those aligned left and left for those aligned
// right, so that each of them starts next to the line; else, and when they
// are aligned both ways, either.
func (f frame) sideOfLabel(b block) labelSide {
	if f.lr {
		return eitherSide
	}
	side := eitherSide
	for _, l := range b.lines {
		if l.w >= b.w {
			continue
		}
		var asks labelSide
		switch l.align {
		case creole.Left:
			asks = rightSide
		case creole.Right:
			asks = leftSide
		default:
			continue
		}
		if side != eitherSide && side != asks {
			return eitherSide
		}
		side = asks
	}
	return side
}
