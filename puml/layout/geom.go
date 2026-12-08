package layout

import "math"

// Overlaps tells whether r and b share more than a border.
func (r Rect) Overlaps(b Rect) bool {
	const eps = 1e-6
	return r.X < b.X+b.W-eps && b.X < r.X+r.W-eps && r.Y < b.Y+b.H-eps && b.Y < r.Y+r.H-eps
}

// Inside tells whether r lies in b, borders shared.
func (r Rect) Inside(b Rect) bool {
	const eps = 1e-6
	return r.X >= b.X-eps && r.Y >= b.Y-eps && r.X+r.W <= b.X+b.W+eps && r.Y+r.H <= b.Y+b.H+eps
}

// DistanceTo is how far r is from p, 0 if p is in r.
func (r Rect) DistanceTo(p Point) float64 {
	dx := max(r.X-p.X, 0, p.X-r.X-r.W)
	dy := max(r.Y-p.Y, 0, p.Y-r.Y-r.H)
	return math.Hypot(dx, dy)
}

// DistanceToPath is how far r is from the nearest point of the path d,
// infinite if it draws nothing.
func (r Rect) DistanceToPath(d []Seg) float64 {
	out := math.Inf(1)
	for _, p := range Sample(d) {
		out = min(out, r.DistanceTo(p))
	}
	return out
}

// Sample are points along the path d, a few per segment.
func Sample(d []Seg) []Point {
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
