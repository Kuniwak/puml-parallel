package layout

import (
	"github.com/Kuniwak/puml-parallel/v11/puml/creole"
	"github.com/Kuniwak/puml-parallel/v11/puml/state"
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

func (f frame) segs(d []Seg) []Seg {
	out := make([]Seg, len(d))
	for i, s := range d {
		pts := make([]Point, len(s.Pts))
		for j, p := range s.Pts {
			pts[j] = f.point(p)
		}
		out[i] = Seg{Op: s.Op, Pts: pts}
	}
	return out
}

func translatePoint(p Point, dx, dy float64) Point { return Point{X: p.X + dx, Y: p.Y + dy} }

func translateRect(r Rect, dx, dy float64) Rect {
	return Rect{X: r.X + dx, Y: r.Y + dy, W: r.W, H: r.H}
}

func translateSegs(d []Seg, dx, dy float64) []Seg {
	out := make([]Seg, len(d))
	for i, s := range d {
		pts := make([]Point, len(s.Pts))
		for j, p := range s.Pts {
			pts[j] = translatePoint(p, dx, dy)
		}
		out[i] = Seg{Op: s.Op, Pts: pts}
	}
	return out
}

// translateShape is s moved by dx, dy.
func translateShape(s Shape, dx, dy float64) Shape {
	switch s.Kind {
	case "rect", "text":
		s.X, s.Y = s.X+dx, s.Y+dy
	case "ellipse":
		s.CX, s.CY = s.CX+dx, s.CY+dy
	case "line":
		s.X1, s.Y1, s.X2, s.Y2 = s.X1+dx, s.Y1+dy, s.X2+dx, s.Y2+dy
	case "path":
		s.D = translateSegs(s.D, dx, dy)
	case "polygon":
		pts := make([]Point, len(s.Points))
		for i, p := range s.Points {
			pts[i] = translatePoint(p, dx, dy)
		}
		s.Points = pts
	}
	return s
}

// translateGroup is g moved by dx, dy.
func translateGroup(g Group, dx, dy float64) Group {
	g.Box = translateRect(g.Box, dx, dy)
	if g.Label != nil {
		l := translateRect(*g.Label, dx, dy)
		g.Label = &l
	}
	shapes := make([]Shape, len(g.Shapes))
	for i, s := range g.Shapes {
		shapes[i] = translateShape(s, dx, dy)
	}
	g.Shapes = shapes
	return g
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
