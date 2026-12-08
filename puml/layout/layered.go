package layout

import (
	"cmp"
	"math"
	"slices"
)

// The layered layout places the boxes of a graph in ranks going down, and
// routes each edge from rank to rank (Sugiyama's method). It works in the
// coordinates of a drawing going top to bottom: x along a rank, y across
// the ranks. A drawing going left to right is laid out so and transposed.
//
// A label is a box in the rank between the ends of its edge, beside the
// line of the edge, so a label keeps clear of every box and every other
// label as the boxes of a rank keep clear of each other. A line runs
// straight down through a rank and bends only between ranks, where nothing
// is drawn but lines.

const (
	// rankSep is the gap between two ranks, where the lines bend.
	rankSep = 36.0
	// nodeSep is the gap between two things of a rank, lineSep between
	// two lines.
	nodeSep = 18.0
	lineSep = 8.0
	// labelSep is the gap after a label, wider than nodeSep, so that a
	// label stands nearer its own line than the next one.
	labelSep = 28.0
	// maxBend is the deepest a gap between ranks gets for a line to bend
	// gently in it.
	maxBend = 100.0
	// portSep is how far apart the ends of two lines on one side of a box
	// keep, portMargin how far from its corners.
	portSep    = 10.0
	portMargin = 8.0
	// labelGap is the gap between a line and its label.
	labelGap = 5.0
)

// MaxLabelDistance is the furthest a label stands from its own line, which
// the layout keeps to and layoutcheck finds a label beyond.
const MaxLabelDistance = 2 * labelGap

// lNode is a box to lay out: its size, and its core, the part of it edges
// run to, relative to its top left.
type lNode struct {
	w, h float64
	core Rect
}

// labelSide is the side of its line a label asks to stand on.
type labelSide int

const (
	eitherSide labelSide = iota
	leftSide
	rightSide
)

// lEdge is an edge to lay out: its ends, the size of its label, the side
// of its line its label asks to stand on, and
// whether it is hidden, there only to keep its ends a rank apart.
type lEdge struct {
	from, to int
	label    *Point
	side     labelSide
	hidden   bool
}

// lResult is a graph laid out: the top left of each node, the route of
// each edge (none for a hidden one), and the size of it all.
type lResult struct {
	nodes  []Point
	routes []lRoute
	w, h   float64
}

// lRoute is the way an edge runs: its path from the core of its source to
// the core of its target, the tip of its arrow and the point the arrow
// points from, and the box of its label.
type lRoute struct {
	d     []Seg
	tip   Point
	from  Point
	label Rect
}

// vertex is a thing in a rank: a node, or a point an edge runs through
// (a dummy), its label's when it carries one.
type vertex struct {
	rank int
	w, h float64
	// anchor is where along the rank, from the left of the vertex, lines
	// run: the middle of a node's core, a dummy's line.
	anchor float64
	node   int // the node, or -1 for a dummy
	label  bool
	// left tells whether a label stands on the left of its line, which
	// then runs down its right side; side is the side its edge asks for.
	left bool
	side labelSide
	// x and y are the top left of the vertex once placed.
	x, y float64
}

// segment joins two vertices of adjacent ranks, upper above lower.
type segment struct {
	upper, lower int
}

type layeredGraph struct {
	nodes    []lNode
	edges    []lEdge
	reversed []bool
	minLen   []int
	vs       []vertex
	// chains are the vertices each edge runs through, from its upper end
	// down to its lower one.
	chains [][]int
	segs   []segment
	layers [][]int
	// bandTop and bandDepth are where each rank starts and how deep it is.
	bandTop, bandDepth []float64
}

func layered(nodes []lNode, edges []lEdge) lResult {
	g := &layeredGraph{nodes: nodes, edges: edges}
	g.breakCycles()
	ranks := g.rank()
	g.makeVertices(ranks)
	g.order()
	g.sides()
	g.placeAlong()
	g.placeAcross()
	return g.result()
}

// breakCycles reverses the edges a depth-first search from the nodes in
// order meets as back edges, which leaves the graph acyclic.
func (g *layeredGraph) breakCycles() {
	g.reversed = make([]bool, len(g.edges))
	out := make([][]int, len(g.nodes))
	for i, e := range g.edges {
		out[e.from] = append(out[e.from], i)
	}
	state := make([]int, len(g.nodes)) // 0 unseen, 1 on the stack, 2 done
	var visit func(int)
	visit = func(u int) {
		state[u] = 1
		for _, i := range out[u] {
			v := g.edges[i].to
			switch state[v] {
			case 0:
				visit(v)
			case 1:
				g.reversed[i] = true
			}
		}
		state[u] = 2
	}
	for u := range g.nodes {
		if state[u] == 0 {
			visit(u)
		}
	}
	g.minLen = make([]int, len(g.edges))
	for i, e := range g.edges {
		g.minLen[i] = 1
		if e.label != nil {
			g.minLen[i] = 2
		}
	}
}

// ends are the upper and the lower end of edge i once the cycles are
// broken.
func (g *layeredGraph) ends(i int) (int, int) {
	e := g.edges[i]
	if g.reversed[i] {
		return e.to, e.from
	}
	return e.from, e.to
}

// rank ranks each node by the longest path to it, then pulls each source
// down to just above the nearest of the nodes it leads to.
func (g *layeredGraph) rank() []int {
	n := len(g.nodes)
	in := make([]int, n)
	out := make([][]int, n)
	for i := range g.edges {
		u, v := g.ends(i)
		in[v]++
		out[u] = append(out[u], i)
	}
	ranks := make([]int, n)
	var topo []int
	queue := []int{}
	for u := range n {
		if in[u] == 0 {
			queue = append(queue, u)
		}
	}
	left := slices.Clone(in)
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		topo = append(topo, u)
		for _, i := range out[u] {
			_, v := g.ends(i)
			ranks[v] = max(ranks[v], ranks[u]+g.minLen[i])
			left[v]--
			if left[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	for j := len(topo) - 1; j >= 0; j-- {
		u := topo[j]
		if in[u] > 0 || len(out[u]) == 0 {
			continue
		}
		lowest := -1
		for _, i := range out[u] {
			_, v := g.ends(i)
			if r := ranks[v] - g.minLen[i]; lowest < 0 || r < lowest {
				lowest = r
			}
		}
		ranks[u] = lowest
	}
	return ranks
}

// makeVertices makes a vertex of each node and of each rank an edge
// crosses, the label of an edge on the middle one.
func (g *layeredGraph) makeVertices(ranks []int) {
	for u, nd := range g.nodes {
		g.vs = append(g.vs, vertex{rank: ranks[u], w: nd.w, h: nd.h, anchor: nd.core.X + nd.core.W/2, node: u})
	}
	g.chains = make([][]int, len(g.edges))
	for i, e := range g.edges {
		u, v := g.ends(i)
		chain := []int{u}
		span := ranks[v] - ranks[u]
		labelAt := (span - 2) / 2
		for k := 0; k < span-1; k++ {
			d := vertex{rank: ranks[u] + 1 + k, node: -1}
			if e.label != nil && k == labelAt {
				d.label, d.side = true, e.side
				d.w, d.h = labelGap+e.label.X, e.label.Y
			}
			g.vs = append(g.vs, d)
			chain = append(chain, len(g.vs)-1)
		}
		chain = append(chain, v)
		g.chains[i] = chain
		for k := 0; k+1 < len(chain); k++ {
			g.segs = append(g.segs, segment{upper: chain[k], lower: chain[k+1]})
		}
	}
	top := 0
	for _, v := range g.vs {
		top = max(top, v.rank)
	}
	g.layers = make([][]int, top+1)
	for i, v := range g.vs {
		g.layers[v.rank] = append(g.layers[v.rank], i)
	}
}

// neighbours are the vertices next to each vertex in the rank above and in
// the rank below.
func (g *layeredGraph) neighbours() (up, down [][]int) {
	up = make([][]int, len(g.vs))
	down = make([][]int, len(g.vs))
	for _, s := range g.segs {
		down[s.upper] = append(down[s.upper], s.lower)
		up[s.lower] = append(up[s.lower], s.upper)
	}
	return up, down
}

// order orders the vertices of each rank to cross few segments: from each
// of a few first orders, by the median of their neighbours, sweeping down
// and up, then by swapping neighbours, keeping the best order met. The
// first orders are the order the vertices are made in, the order a
// depth-first walk down from the nodes meets them, and each mirrored.
func (g *layeredGraph) order() {
	up, down := g.neighbours()
	pos := make([]int, len(g.vs))
	setPos := func() {
		for _, layer := range g.layers {
			for i, v := range layer {
				pos[v] = i
			}
		}
	}
	made := cloneLayers(g.layers)
	walked := g.walkOrder(down)
	var best [][]int
	bestCross := -1
	for _, first := range [][][]int{made, walked, mirrored(made), mirrored(walked)} {
		g.layers = cloneLayers(first)
		setPos()
		for iter := range 24 {
			if c := g.crossings(pos); bestCross < 0 || c < bestCross {
				bestCross = c
				best = cloneLayers(g.layers)
			}
			if bestCross == 0 {
				break
			}
			if iter%2 == 0 {
				for r := 1; r < len(g.layers); r++ {
					g.sortByMedian(r, up, pos)
					setPos()
				}
			} else {
				for r := len(g.layers) - 2; r >= 0; r-- {
					g.sortByMedian(r, down, pos)
					setPos()
				}
			}
			g.transpose(pos, setPos)
		}
		if bestCross == 0 {
			break
		}
	}
	g.layers = best
	setPos()
	g.siftChains(pos, setPos)
}

// siftChains moves the dummies of an edge, all of them at once, to the
// left or the right end of their ranks while that crosses fewer segments:
// a back edge then goes round the others, which no move of one vertex at a
// time finds.
func (g *layeredGraph) siftChains(pos []int, setPos func()) {
	current := g.crossings(pos)
	for improved := true; improved && current > 0; {
		improved = false
		for _, chain := range g.chains {
			dummies := chain[1 : len(chain)-1]
			if len(dummies) == 0 {
				continue
			}
			for _, left := range []bool{true, false} {
				saved := cloneLayers(g.layers)
				for _, d := range dummies {
					r := g.vs[d].rank
					rest := slices.DeleteFunc(slices.Clone(g.layers[r]), func(v int) bool { return v == d })
					if left {
						g.layers[r] = append([]int{d}, rest...)
					} else {
						g.layers[r] = append(rest, d)
					}
				}
				setPos()
				if c := g.crossings(pos); c < current {
					current = c
					improved = true
					continue
				}
				g.layers = saved
				setPos()
			}
		}
	}
}

// walkOrder is each rank in the order a depth-first walk down the segments
// meets its vertices, starting from the nodes in order.
func (g *layeredGraph) walkOrder(down [][]int) [][]int {
	layers := make([][]int, len(g.layers))
	seen := make([]bool, len(g.vs))
	var visit func(v int)
	visit = func(v int) {
		if seen[v] {
			return
		}
		seen[v] = true
		layers[g.vs[v].rank] = append(layers[g.vs[v].rank], v)
		for _, w := range down[v] {
			visit(w)
		}
	}
	for _, layer := range g.layers {
		for _, v := range layer {
			if g.vs[v].node >= 0 {
				visit(v)
			}
		}
	}
	for _, layer := range g.layers {
		for _, v := range layer {
			visit(v)
		}
	}
	return layers
}

func mirrored(layers [][]int) [][]int {
	out := cloneLayers(layers)
	for _, l := range out {
		slices.Reverse(l)
	}
	return out
}

func cloneLayers(layers [][]int) [][]int {
	out := make([][]int, len(layers))
	for i, l := range layers {
		out[i] = slices.Clone(l)
	}
	return out
}

// sortByMedian orders rank r by the median place of each vertex's
// neighbours in by; a vertex with none keeps its place.
func (g *layeredGraph) sortByMedian(r int, by [][]int, pos []int) {
	layer := g.layers[r]
	key := map[int]float64{}
	for _, v := range layer {
		ps := []float64{}
		for _, w := range by[v] {
			ps = append(ps, float64(pos[w]))
		}
		key[v] = float64(pos[v])
		if len(ps) > 0 {
			slices.Sort(ps)
			m := len(ps) / 2
			key[v] = ps[m]
			if len(ps)%2 == 0 {
				key[v] = (ps[m-1] + ps[m]) / 2
			}
		}
	}
	slices.SortStableFunc(layer, func(a, b int) int { return cmp.Compare(key[a], key[b]) })
}

// transpose swaps two neighbours of a rank while that crosses fewer
// segments.
func (g *layeredGraph) transpose(pos []int, setPos func()) {
	for improved := true; improved; {
		improved = false
		for _, layer := range g.layers {
			for i := 0; i+1 < len(layer); i++ {
				before := g.crossings(pos)
				layer[i], layer[i+1] = layer[i+1], layer[i]
				setPos()
				if g.crossings(pos) < before {
					improved = true
					continue
				}
				layer[i], layer[i+1] = layer[i+1], layer[i]
				setPos()
			}
		}
	}
}

// crossings counts the pairs of segments that cross.
func (g *layeredGraph) crossings(pos []int) int {
	byRank := map[int][]segment{}
	for _, s := range g.segs {
		r := g.vs[s.upper].rank
		byRank[r] = append(byRank[r], s)
	}
	n := 0
	for _, segs := range byRank {
		for i := range segs {
			for j := range i {
				a, b := segs[i], segs[j]
				du := pos[a.upper] - pos[b.upper]
				dl := pos[a.lower] - pos[b.lower]
				if du*dl < 0 {
					n++
				}
			}
		}
	}
	return n
}

// gap is how far apart two neighbours of a rank keep: lines closer than
// boxes.
func (g *layeredGraph) gap(a, b int) float64 {
	va, vb := g.vs[a], g.vs[b]
	switch {
	case va.node < 0 && vb.node < 0 && !va.label && !vb.label:
		return va.w + lineSep
	case va.label && !va.left, vb.label && vb.left:
		return va.w + labelSep
	}
	return va.w + nodeSep
}

// sides puts each label on the side of its line its edge asks for, and
// else, in the left half of its rank on the left of its line and the others
// on the right, so that a line going round the others has its label on the
// outside, and runs straight past the labels inside.
func (g *layeredGraph) sides() {
	for _, layer := range g.layers {
		for i, v := range layer {
			vx := g.vs[v]
			if vx.label && (vx.side == leftSide || vx.side == eitherSide && 2*i+1 < len(layer)) {
				g.vs[v].left = true
				g.vs[v].anchor = g.vs[v].w
			}
		}
	}
}

// placeAlong places the vertices along their ranks: each, in turn, as near
// the lines of its neighbours as the others of its rank let it, a line
// straighter than an edge between two nodes.
func (g *layeredGraph) placeAlong() {
	up, down := g.neighbours()
	for _, layer := range g.layers {
		x := 0.0
		for i, v := range layer {
			g.vs[v].x = x
			if i+1 < len(layer) {
				x += g.gap(v, layer[i+1])
			}
		}
	}
	weight := func(a, b int) float64 {
		da, db := g.vs[a].node < 0, g.vs[b].node < 0
		switch {
		case da && db:
			return 100
		case da || db:
			return 2
		}
		return 1
	}
	sweep := func(r int, by ...[][]int) {
		layer := g.layers[r]
		want := make([]float64, len(layer))
		weights := make([]float64, len(layer))
		gaps := make([]float64, max(0, len(layer)-1))
		for i, v := range layer {
			sum, total := 0.0, 0.0
			for _, nb := range by {
				for _, w := range nb[v] {
					wt := weight(v, w)
					sum += wt * (g.vs[w].x + g.vs[w].anchor)
					total += wt
				}
			}
			if total == 0 {
				want[i], weights[i] = g.vs[v].x, 0.01
				continue
			}
			want[i], weights[i] = sum/total-g.vs[v].anchor, total
		}
		for i := range gaps {
			gaps[i] = g.gap(layer[i], layer[i+1])
		}
		for i, x := range placeInOrder(want, weights, gaps) {
			g.vs[layer[i]].x = x
		}
	}
	for iter := range 40 {
		switch iter % 3 {
		case 0:
			for r := 1; r < len(g.layers); r++ {
				sweep(r, up)
			}
		case 1:
			for r := len(g.layers) - 2; r >= 0; r-- {
				sweep(r, down)
			}
		default:
			for r := range g.layers {
				sweep(r, up, down)
			}
		}
	}
	// The sweeps one way pull every line toward one of its ends; the last
	// sweeps, both ways, let it settle between them.
	for range 40 {
		for r := range g.layers {
			sweep(r, up, down)
		}
	}
	g.straighten()
	minX := 0.0
	for i, v := range g.vs {
		if i == 0 || v.x < minX {
			minX = v.x
		}
	}
	for i := range g.vs {
		g.vs[i].x -= minX
	}
}

// straighten runs the line of each edge through its dummies at one place
// along the ranks, the nearest to their mean that keeps every rank in order
// and its gaps, if there is one: the sweeps leave a long line nearly
// straight, a little drawn toward its ends, and a reader sees each small
// step as a bend.
func (g *layeredGraph) straighten() {
	at := make([]int, len(g.vs))
	for _, layer := range g.layers {
		for i, v := range layer {
			at[v] = i
		}
	}
	for _, chain := range g.chains {
		inner := chain[1 : len(chain)-1]
		if len(inner) < 2 {
			continue
		}
		mean := 0.0
		lo, hi := math.Inf(-1), math.Inf(1)
		for _, v := range inner {
			vx := g.vs[v]
			mean += vx.x + vx.anchor
			layer, i := g.layers[vx.rank], at[v]
			if i > 0 {
				lo = max(lo, g.vs[layer[i-1]].x+g.gap(layer[i-1], v)+vx.anchor)
			}
			if i+1 < len(layer) {
				hi = min(hi, g.vs[layer[i+1]].x-g.gap(v, layer[i+1])+vx.anchor)
			}
		}
		if lo > hi+1e-9 {
			continue
		}
		line := min(max(mean/float64(len(inner)), lo), hi)
		for _, v := range inner {
			g.vs[v].x = line - g.vs[v].anchor
		}
	}
}

// placeAcross gives each rank its depth, the deepest of its vertices, and
// centres each vertex in its rank. The gap below a rank is as deep as half
// the furthest way a line goes along the ranks in it, up to maxBend, so
// that a line bends gently.
func (g *layeredGraph) placeAcross() {
	g.bandTop = make([]float64, len(g.layers))
	g.bandDepth = make([]float64, len(g.layers))
	along := make([]float64, len(g.layers))
	for _, s := range g.segs {
		u, l := g.vs[s.upper], g.vs[s.lower]
		along[u.rank] = max(along[u.rank], math.Abs((u.x+u.anchor)-(l.x+l.anchor)))
	}
	y := 0.0
	for r, layer := range g.layers {
		for _, v := range layer {
			g.bandDepth[r] = max(g.bandDepth[r], g.vs[v].h)
		}
		g.bandTop[r] = y
		for _, v := range layer {
			g.vs[v].y = y + (g.bandDepth[r]-g.vs[v].h)/2
		}
		y += g.bandDepth[r] + max(rankSep, min(along[r]/2, maxBend))
	}
}

// ports are where along the bottom (down) and the top (up) of the core of
// each node the segments leave it, spread in the order of the vertices
// they lead to.
func (g *layeredGraph) ports() (down, up map[segment]float64) {
	down, up = map[segment]float64{}, map[segment]float64{}
	byUpper, byLower := map[int][]segment{}, map[int][]segment{}
	for _, s := range g.segs {
		byUpper[s.upper] = append(byUpper[s.upper], s)
		byLower[s.lower] = append(byLower[s.lower], s)
	}
	// spread places the ends of segs on v, each toward where the other end
	// of its segment is: its port in other, else its anchor.
	spread := func(v int, segs []segment, end func(segment) int, other map[segment]float64, into map[segment]float64) {
		vx := g.vs[v]
		if vx.node < 0 {
			for _, s := range segs {
				into[s] = vx.x + vx.anchor
			}
			return
		}
		toward := func(s segment) float64 {
			if x, ok := other[s]; ok {
				return x
			}
			o := g.vs[end(s)]
			return o.x + o.anchor
		}
		sorted := slices.Clone(segs)
		slices.SortStableFunc(sorted, func(a, b segment) int { return cmp.Compare(toward(a), toward(b)) })
		core := g.nodes[vx.node].core
		for i, x := range portsAlong(vx.x+core.X, core.W, sorted, toward) {
			into[sorted[i]] = x
		}
	}
	// The ends are placed toward the anchors, then each side toward the
	// other's ends, so that a line between two boxes one above the other
	// runs straight when both have room for it.
	for range 2 {
		for v, segs := range byUpper {
			spread(v, segs, func(s segment) int { return s.lower }, up, down)
		}
		for v, segs := range byLower {
			spread(v, segs, func(s segment) int { return s.upper }, down, up)
		}
	}
	return down, up
}

// portsAlong places the ends of segs, in order, on the side of a box from
// left to left+width: each as near where the line to the other end runs
// straight as the others let it, portSep apart, and inside the side. The
// i-th end of n keeps room for the i ends before it and the n-1-i after, so
// that however far the lines pull them apart, all of them fit.
func portsAlong(left, width float64, segs []segment, toward func(segment) float64) []float64 {
	margin := min(portMargin, width/2)
	lo, hi := left+margin, left+width-margin
	n := len(segs)
	sep := portSep
	if n > 1 {
		sep = min(portSep, (hi-lo)/float64(n-1))
	}
	want := make([]float64, n)
	weights := make([]float64, n)
	gaps := make([]float64, max(0, n-1))
	for i, s := range segs {
		want[i] = min(max(toward(s), lo+float64(i)*sep), hi-float64(n-1-i)*sep)
		weights[i] = 1
	}
	for i := range gaps {
		gaps[i] = sep
	}
	return placeInOrder(want, weights, gaps)
}

func (g *layeredGraph) result() lResult {
	res := lResult{routes: make([]lRoute, len(g.edges))}
	for u := range g.nodes {
		v := g.vs[u]
		res.nodes = append(res.nodes, Point{X: v.x, Y: v.y})
	}
	for _, v := range g.vs {
		res.w = max(res.w, v.x+v.w)
		res.h = max(res.h, v.y+v.h)
	}
	down, up := g.ports()
	for i, e := range g.edges {
		if e.hidden {
			continue
		}
		chain := g.chains[i]
		var pts []Point
		var route lRoute
		for k, vi := range chain {
			v := g.vs[vi]
			bandBottom := g.bandTop[v.rank] + g.bandDepth[v.rank]
			switch {
			case k == 0:
				x := down[segment{upper: vi, lower: chain[1]}]
				core := g.nodes[v.node].core
				pts = append(pts, Point{X: x, Y: v.y + core.Y + core.H}, Point{X: x, Y: bandBottom})
			case k == len(chain)-1:
				x := up[segment{upper: chain[k-1], lower: vi}]
				core := g.nodes[v.node].core
				pts = append(pts, Point{X: x, Y: g.bandTop[v.rank]}, Point{X: x, Y: v.y + core.Y})
			default:
				x := v.x + v.anchor
				pts = append(pts, Point{X: x, Y: g.bandTop[v.rank]}, Point{X: x, Y: bandBottom})
				if v.label {
					route.label = Rect{X: v.x + labelGap, Y: v.y, W: v.w - labelGap, H: v.h}
					if v.left {
						route.label.X = v.x
					}
				}
			}
		}
		pts = dedupe(pts)
		if g.reversed[i] {
			slices.Reverse(pts)
		}
		route.d, route.from = vertical(pts)
		route.tip = pts[len(pts)-1]
		res.routes[i] = route
	}
	return res
}

func dedupe(pts []Point) []Point {
	out := pts[:1]
	for _, p := range pts[1:] {
		if p != out[len(out)-1] {
			out = append(out, p)
		}
	}
	return out
}

// vertical is the path through pts that leaves and meets each of them
// going straight along y, and the point the arrow at its end points from.
func vertical(pts []Point) ([]Seg, Point) {
	d := []Seg{{Op: "M", Pts: []Point{pts[0]}}}
	from := pts[0]
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		if a.X == b.X {
			d = append(d, Seg{Op: "L", Pts: []Point{b}})
			from = a
			continue
		}
		mid := (a.Y + b.Y) / 2
		c2 := Point{X: b.X, Y: mid}
		d = append(d, Seg{Op: "C", Pts: []Point{{X: a.X, Y: mid}, c2, b}})
		from = c2
	}
	return d, from
}
