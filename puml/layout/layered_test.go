package layout

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

func onBorder(p Point, r Rect) bool {
	const eps = 1e-6
	inX := p.X >= r.X-eps && p.X <= r.X+r.W+eps
	inY := p.Y >= r.Y-eps && p.Y <= r.Y+r.H+eps
	onX := math.Abs(p.X-r.X) < eps || math.Abs(p.X-r.X-r.W) < eps
	onY := math.Abs(p.Y-r.Y) < eps || math.Abs(p.Y-r.Y-r.H) < eps
	return inX && inY && (onX || onY)
}

func boxes(nodes []lNode, res lResult) (ext, core []Rect) {
	for i, n := range nodes {
		p := res.nodes[i]
		ext = append(ext, Rect{X: p.X, Y: p.Y, W: n.w, H: n.h})
		core = append(core, Rect{X: p.X + n.core.X, Y: p.Y + n.core.Y, W: n.core.W, H: n.core.H})
	}
	return ext, core
}

func TestLayeredPutsALabelBetweenTheEndsOfItsEdge(t *testing.T) {
	nodes := []lNode{box(60, 30), box(60, 30)}
	edges := []lEdge{{from: 0, to: 1, label: &Point{X: 40, Y: 20}}}
	res := layered(nodes, edges)
	ext, _ := boxes(nodes, res)
	label := res.routes[0].label
	if !(ext[0].Y+ext[0].H <= label.Y && label.Y+label.H <= ext[1].Y) {
		t.Errorf("label %v is not between %v and %v", label, ext[0], ext[1])
	}
}

func TestLayeredRoutesABackEdgeUpwards(t *testing.T) {
	nodes := []lNode{box(60, 30), box(60, 30)}
	edges := []lEdge{{from: 0, to: 1}, {from: 1, to: 0}}
	res := layered(nodes, edges)
	back := res.routes[1]
	if back.tip.Y >= back.d[0].Pts[0].Y {
		t.Errorf("the back edge goes from %v down to %v", back.d[0].Pts[0], back.tip)
	}
}

func box(w, h float64) lNode {
	return lNode{w: w, h: h, core: Rect{W: w, H: h}}
}

// TestLayeredKeepsBoxesAndLabelsApart is the promise a drawing's reader
// relies on: no box or label of a laid-out graph covers another, every
// label stands beside its own line, and every edge runs from the box of its
// source to the box of its target.
func TestLayeredKeepsBoxesAndLabelsApart(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 7).Draw(t, "n")
		var nodes []lNode
		for i := range n {
			w := rapid.Float64Range(10, 120).Draw(t, fmt.Sprintf("w%d", i))
			h := rapid.Float64Range(10, 80).Draw(t, fmt.Sprintf("h%d", i))
			// The core is a part of the box, as a state with self-loops
			// beside it is.
			cw := rapid.Float64Range(5, w).Draw(t, fmt.Sprintf("cw%d", i))
			nodes = append(nodes, lNode{w: w, h: h, core: Rect{X: 0, Y: 0, W: cw, H: h}})
		}
		m := rapid.IntRange(0, 10).Draw(t, "m")
		var edges []lEdge
		for i := range m {
			from := rapid.IntRange(0, n-1).Draw(t, fmt.Sprintf("from%d", i))
			to := rapid.IntRange(0, n-1).Draw(t, fmt.Sprintf("to%d", i))
			if from == to {
				continue
			}
			e := lEdge{from: from, to: to, hidden: rapid.Bool().Draw(t, fmt.Sprintf("hidden%d", i))}
			if !e.hidden && rapid.Bool().Draw(t, fmt.Sprintf("labelled%d", i)) {
				e.label = &Point{X: rapid.Float64Range(5, 150).Draw(t, fmt.Sprintf("lw%d", i)), Y: rapid.Float64Range(5, 60).Draw(t, fmt.Sprintf("lh%d", i))}
			}
			edges = append(edges, e)
		}

		res := layered(nodes, edges)

		ext, core := boxes(nodes, res)
		things := append([]Rect{}, ext...)
		for i, e := range edges {
			r := res.routes[i]
			if e.hidden {
				continue
			}
			if e.label != nil {
				things = append(things, r.label)
				if d := r.label.DistanceToPath(r.d); d > maxLabelDistance {
					t.Fatalf("edge %d has its label %v %v away from its line", i, r.label, d)
				}
			}
			if start := r.d[0].Pts[0]; !onBorder(start, core[e.from]) {
				t.Fatalf("edge %d starts at %v, off the box %v", i, start, core[e.from])
			}
			if !onBorder(r.tip, core[e.to]) {
				t.Fatalf("edge %d ends at %v, off the box %v", i, r.tip, core[e.to])
			}
		}
		for i := range things {
			for j := range i {
				if overlaps(things[i], things[j]) {
					t.Fatalf("%v and %v overlap", things[j], things[i])
				}
			}
		}
		for _, r := range things {
			if r.X < -1e-6 || r.Y < -1e-6 || r.X+r.W > res.w+1e-6 || r.Y+r.H > res.h+1e-6 {
				t.Fatalf("%v is outside the drawing %vx%v", r, res.w, res.h)
			}
		}
	})
}

// TestLayeredFindsAnOrderWithoutCrossingsForAForkWithBackEdges lays out the
// request of the tutorial: idle, sending, two outcomes, each back to idle.
// It can be drawn without a crossing, each back edge on its own side.
func TestLayeredFindsAnOrderWithoutCrossingsForAForkWithBackEdges(t *testing.T) {
	label := &Point{X: 40, Y: 16}
	nodes := []lNode{box(18, 18), box(60, 30), box(60, 30), box(60, 30), box(60, 30)}
	edges := []lEdge{
		{from: 0, to: 1},
		{from: 1, to: 2, label: label},
		{from: 2, to: 3, label: label},
		{from: 2, to: 4, label: label},
		{from: 3, to: 1, label: label},
		{from: 4, to: 1, label: label},
	}
	g := &layeredGraph{nodes: nodes, edges: edges}
	g.breakCycles()
	g.makeVertices(g.rank())
	g.order()
	pos := make([]int, len(g.vs))
	for _, layer := range g.layers {
		for i, v := range layer {
			pos[v] = i
		}
	}
	if c := g.crossings(pos); c != 0 {
		t.Errorf("want no crossing, got %d: %v", c, g.layers)
	}
}

// TestLayeredRunsAnEdgeStraightDownToABoxBelowIt leaves a box where the
// line to the box below runs straight, not from a slot of its own.
func TestLayeredRunsAnEdgeStraightDownToABoxBelowIt(t *testing.T) {
	// a is wide; b sits under its left part, c under its right part.
	nodes := []lNode{box(300, 30), box(40, 30), box(40, 30)}
	edges := []lEdge{{from: 0, to: 1}, {from: 0, to: 2}}
	res := layered(nodes, edges)
	for i, r := range res.routes {
		for _, s := range r.d {
			for _, p := range s.Pts {
				if math.Abs(p.X-r.tip.X) > 1e-6 {
					t.Errorf("edge %d bends: %v", i, r.d)
				}
			}
		}
	}
}

// TestLayeredWidensTheGapAnEdgeBendsFarIn lets a line that goes far along
// the rank bend gently, in a gap as deep as half the way it goes.
func TestLayeredWidensTheGapAnEdgeBendsFarIn(t *testing.T) {
	// a leads to a narrow b and to a wide c, so b is pushed far from a.
	nodes := []lNode{box(40, 30), box(40, 30), box(400, 30)}
	edges := []lEdge{{from: 0, to: 1}, {from: 0, to: 2}}
	res := layered(nodes, edges)
	a, b := res.nodes[0], res.nodes[1]
	dx := math.Abs((b.X + 20) - (a.X + 20))
	gap := b.Y - (a.Y + 30)
	if dx > 2*rankSep && gap < dx/2-1e-6 {
		t.Errorf("the line goes %v along in a gap of %v", dx, gap)
	}
}

// TestLayeredRunsALongEdgeStraightBetweenItsEnds lays out the request of
// the tutorial, with labels as wide as its own: each line bends at most as
// it leaves its source and as it meets its target.
func TestLayeredRunsALongEdgeStraightBetweenItsEnds(t *testing.T) {
	label := &Point{X: 130, Y: 16}
	nodes := []lNode{box(18, 18), box(60, 30), box(80, 30), box(100, 30), box(90, 30), box(60, 30)}
	edges := []lEdge{
		{from: 0, to: 1},
		{from: 1, to: 2, label: label},
		{from: 2, to: 3, label: label},
		{from: 3, to: 4, label: label},
		{from: 3, to: 5, label: label},
		{from: 4, to: 1, label: label},
		{from: 5, to: 1, label: label},
	}
	res := layered(nodes, edges)
	for i, r := range res.routes {
		bends := 0
		for _, s := range r.d {
			if s.Op == "C" {
				bends++
			}
		}
		if bends > 2 {
			t.Errorf("edge %d bends %d times: %v", i, bends, r.d)
		}
	}
}

// TestPortsAlongKeepsEveryEndOnTheSide places the ends of lines on the side
// of a box, in the order of where their other ends are, as ports does:
// every one is on the side, in order, however far the others pull them.
func TestPortsAlongKeepsEveryEndOnTheSide(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		left := rapid.Float64Range(-100, 100).Draw(t, "left")
		width := rapid.Float64Range(1, 120).Draw(t, "width")
		n := rapid.IntRange(1, 8).Draw(t, "n")
		ats := make([]float64, n)
		for i := range ats {
			ats[i] = rapid.Float64Range(-300, 300).Draw(t, fmt.Sprintf("toward%d", i))
		}
		slices.Sort(ats)
		segs := make([]segment, n)
		toward := map[segment]float64{}
		for i := range segs {
			segs[i] = segment{upper: i, lower: i}
			toward[segs[i]] = ats[i]
		}
		xs := portsAlong(left, width, segs, func(s segment) float64 { return toward[s] })
		for i, x := range xs {
			if x < left-1e-6 || x > left+width+1e-6 {
				t.Fatalf("end %d at %v, off the side from %v to %v: %v", i, x, left, left+width, xs)
			}
			if i > 0 && x < xs[i-1]-1e-6 {
				t.Fatalf("ends out of order: %v", xs)
			}
		}
	})
}

// TestLayeredPutsALabelOnTheSideItAsksFor puts the label of an edge on the
// side of its line the edge asks for, wherever in its rank the line runs.
func TestLayeredPutsALabelOnTheSideItAsksFor(t *testing.T) {
	tests := map[string]struct {
		side  labelSide
		right bool
	}{
		"left":  {side: leftSide, right: false},
		"right": {side: rightSide, right: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			label := &Point{X: 80, Y: 16}
			nodes := []lNode{box(60, 30), box(60, 30), box(60, 30)}
			edges := []lEdge{{from: 0, to: 1, label: label, side: tt.side}, {from: 0, to: 2, label: label, side: tt.side}}

			res := layered(nodes, edges)

			for i, r := range res.routes {
				line := lineBeside(r)
				if right := r.label.X >= line-1e-6; right != tt.right {
					t.Errorf("edge %d has its label %v, its line at %v", i, r.label, line)
				}
			}
		})
	}
}

// lineBeside is where along the rank the line of r runs level with its
// label, NaN if it does not.
func lineBeside(r lRoute) float64 {
	line := math.NaN()
	for _, p := range sample(r.d) {
		if p.Y >= r.label.Y && p.Y <= r.label.Y+r.label.H {
			line = p.X
		}
	}
	return line
}
