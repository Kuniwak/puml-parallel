package layout

import (
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
)

// Options are how to lay a diagram out.
type Options struct {
	// Direction is the way the ranks go, or "" for the way the diagram
	// says (top to bottom unless it says left to right direction).
	Direction state.Direction
}

const (
	labelSize  = 13.0
	nameSize   = 14.0
	descSize   = 12.0
	stereoSize = 11.0

	margin     = 12.0
	padX       = 10.0
	padY       = 6.0
	notePad    = 6.0
	noteFold   = 8.0
	clusterPad = 14.0
	cornerR    = 10.0
	minStateW  = 50.0
	minStateH  = 30.0
	startD     = 18.0
	endD       = 20.0
	// loopReach is how far a self-loop goes out of its state, loopSep how
	// far apart its labels are and loopSpacing how far apart its ends are.
	loopReach = 30.0
	// earReach is how far the control points of a self-loop's ear reach out
	// of its state; the ear itself reaches three quarters of it.
	earReach    = 24.0
	loopSep     = 8.0
	loopSpacing = 11.0
	noteGap     = 16.0
	arrowLen    = 9.0
	arrowHalf   = 3.5
)

// variable is a description of a state that declares a state variable,
// as CSDF writes one: its name, then its type after a ";".
var variable = regexp.MustCompile(`^([\p{L}\p{N}_]+)\s*;\s*(.+)$`)

// LayoutSource lays out the PlantUML text read by the name name ("" for
// standard input), its !include lines read by include, and has the drawing
// carry the source it is laid out from: text and what include read. The
// warnings are the lines read but not drawn. A text declaring the
// representations of a CSDF is refused (csdf.RefuseRepresentations): it is
// laid out one representation at a time, after csdfswitch.
func LayoutSource(name string, source io.Reader, include state.Includer, opts Options) (Doc, []state.Warning, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return Doc{}, nil, fmt.Errorf("layout.LayoutSource: %w", err)
	}
	text := string(raw)
	if err := csdf.RefuseRepresentations(strings.NewReader(text)); err != nil {
		return Doc{}, nil, fmt.Errorf("layout.LayoutSource: %w", err)
	}
	var included []Included
	d, err := state.Parse(name, strings.NewReader(text), RecordingIncluder(include, &included))
	if err != nil {
		return Doc{}, nil, fmt.Errorf("layout.LayoutSource: %w", err)
	}
	doc := Layout(d, opts)
	doc.Source = &Source{Name: name, Text: text, Includes: included}
	return doc, d.Warnings, nil
}

// RecordingIncluder is include, recording in into what it reads, as a
// Source holds it, in the order read.
func RecordingIncluder(include state.Includer, into *[]Included) state.Includer {
	return func(from, path string) (string, []byte, error) {
		name, text, err := include(from, path)
		if err != nil {
			return "", nil, err
		}
		*into = append(*into, Included{From: from, Path: path, Name: name, Text: string(text)})
		return name, text, nil
	}
}

// Layout lays d out.
func Layout(d *state.Diagram, opts Options) Doc {
	dir := d.Direction
	if opts.Direction != "" {
		dir = opts.Direction
	}
	b := newBuilder(d, frameOf(dir))
	body := b.scope(d.Root)
	doc := Doc{Kind: DocKind, Version: DocVersion, Direction: dir, Font: Font{Family: FontFamily, Mono: MonoFamily, Size: labelSize}}
	top := margin
	var title *Group
	width := body.w
	if d.Title != "" {
		tb := measureText(d.Title, nameSize, creole.Style{Bold: true})
		title = &Group{Class: svgclass.Title, ID: "title", Box: Rect{X: margin, Y: margin, W: tb.w, H: tb.h}}
		width = max(width, tb.w)
		title.Box.X = margin + (width-tb.w)/2
		title.Shapes = tb.place(title.Box.X, title.Box.Y, tb.w)
		top += tb.h + padY*2
	}
	for _, list := range [][]Group{body.clusters, body.entities, body.links, body.notes} {
		// IDs are given in the order the diagram writes things, the
		// composite states around a state before it.
		slices.SortStableFunc(list, func(a, b Group) int { return strings.Compare(a.ID, b.ID) })
		for _, g := range list {
			doc.Groups = append(doc.Groups, g.Translate(margin, top))
		}
	}
	if title != nil {
		doc.Groups = append(doc.Groups, *title)
	}
	doc.Width = width + 2*margin
	doc.Height = top + body.h + margin
	return roundDoc(doc)
}

// builder lays out the scopes of one diagram.
type builder struct {
	f        frame
	ids      map[*state.State]string
	starts   map[*state.Scope]string
	ends     map[*state.Scope]string
	edgesOf  map[*state.Scope][]*state.Edge
	linkIDs  map[*state.Edge]string
	notesOf  map[*state.Scope][]*state.Note
	noteIDs  map[*state.Note]string
	entities int
	// scopes are the scopes of the diagram, each before those it holds,
	// and states its states in the order of their IDs, a composite state
	// before what it holds.
	scopes []*state.Scope
	states []*state.State
}

func newBuilder(d *state.Diagram, f frame) *builder {
	b := &builder{
		f: f, ids: map[*state.State]string{}, starts: map[*state.Scope]string{}, ends: map[*state.Scope]string{},
		edgesOf: map[*state.Scope][]*state.Edge{}, linkIDs: map[*state.Edge]string{},
		notesOf: map[*state.Scope][]*state.Note{}, noteIDs: map[*state.Note]string{},
	}
	var walk func(s *state.Scope)
	walk = func(s *state.Scope) {
		b.scopes = append(b.scopes, s)
		for _, st := range s.States {
			b.ids[st] = b.entityID()
			b.states = append(b.states, st)
			if st.Inner != nil {
				walk(st.Inner)
			}
		}
	}
	walk(d.Root)
	links, notes := 0, 0
	for _, s := range b.scopes {
		for _, e := range s.Edges {
			links++
			b.linkIDs[e] = fmt.Sprintf("lnk%04d", links)
			lca := commonOf(endScope(e, e.Src), endScope(e, e.Dst))
			b.edgesOf[lca] = append(b.edgesOf[lca], e)
			if e.Src.Pseudo() && b.starts[e.Scope] == "" {
				b.starts[e.Scope] = b.entityID()
			}
			if e.Dst.Pseudo() && b.ends[e.Scope] == "" {
				b.ends[e.Scope] = b.entityID()
			}
		}
		for _, n := range s.Notes {
			notes++
			b.noteIDs[n] = fmt.Sprintf("note%04d", notes)
			at := n.Scope
			if n.Kind() == state.NoteOfState {
				at = n.Of.Scope
			}
			b.notesOf[at] = append(b.notesOf[at], n)
		}
	}
	return b
}

func (b *builder) entityID() string {
	b.entities++
	return fmt.Sprintf("ent%04d", b.entities)
}

// endScope is the scope the end of e is in: its state's, or, for [*], the
// scope e is written in.
func endScope(e *state.Edge, end state.End) *state.Scope {
	if end.Pseudo() {
		return e.Scope
	}
	return end.State.Scope
}

// chain is s and the scopes around it, innermost first.
func chain(s *state.Scope) []*state.Scope {
	var out []*state.Scope
	for ; s != nil; s = parentScope(s) {
		out = append(out, s)
	}
	return out
}

func parentScope(s *state.Scope) *state.Scope {
	if s.Owner == nil {
		return nil
	}
	return s.Owner.Scope
}

// commonOf is the innermost scope holding a and b.
func commonOf(a, b *state.Scope) *state.Scope {
	inB := map[*state.Scope]bool{}
	for _, s := range chain(b) {
		inB[s] = true
	}
	for _, s := range chain(a) {
		if inB[s] {
			return s
		}
	}
	return nil
}

func scopeName(s *state.Scope) string {
	if s.Owner == nil {
		return ""
	}
	return s.Owner.QName()
}

func pseudoName(s *state.Scope, kind string) string {
	if s.Owner == nil {
		return "." + kind + "."
	}
	return s.Owner.QName() + ".." + kind + "." + s.Owner.ID
}

// placed is a part of a drawing laid out, its groups relative to its top
// left.
type placed struct {
	w, h                             float64
	clusters, entities, links, notes []Group
}

// growLeadingBy makes room of dx on the left of p and dy above it, moving
// what p draws right and down. dx and dy are not negative.
func (p *placed) growLeadingBy(dx, dy float64) {
	var q placed
	q.add(*p, dx, dy)
	q.w, q.h = p.w+dx, p.h+dy
	*p = q
}

func (p *placed) add(q placed, dx, dy float64) {
	for _, pair := range []struct {
		into *[]Group
		from []Group
	}{{&p.clusters, q.clusters}, {&p.entities, q.entities}, {&p.links, q.links}, {&p.notes, q.notes}} {
		for _, g := range pair.from {
			*pair.into = append(*pair.into, g.Translate(dx, dy))
		}
	}
}

// node is a thing a scope lays out: a state or a pseudo-state, the size of
// its box, how to draw it in its box, and what is drawn beside it.
type node struct {
	w, h  float64
	draw  func(box Rect) placed
	loops []*state.Edge
	// before and after are the notes on the sides of the node along its
	// rank, rankBefore and rankAfter those above and below it across the
	// ranks.
	before, after, rankBefore, rankAfter []*state.Note
}

// attached is where the things beside a node go, relative to the top left
// of its extended box, in the coordinates of the layered layout.
type attached struct {
	core   Rect
	loops  []lRoute
	before []Rect
	after  []Rect
}

func (b *builder) scope(s *state.Scope) placed {
	// The start comes first, so that the cycles are broken from it and the
	// state it leads to is laid out first.
	var nodes []*node
	start, end := -1, -1
	if id := b.starts[s]; id != "" {
		start = len(nodes)
		nodes = append(nodes, b.pseudoNode(s, "start", id))
	}
	index := map[*state.State]int{}
	for _, st := range s.States {
		index[st] = len(nodes)
		nodes = append(nodes, b.stateNode(st))
	}
	if id := b.ends[s]; id != "" {
		end = len(nodes)
		nodes = append(nodes, b.pseudoNode(s, "end", id))
	}
	lift := func(e *state.Edge, at state.End, pseudo int) int {
		var st *state.State
		if at.Pseudo() {
			if e.Scope == s {
				return pseudo
			}
			st = e.Scope.Owner
		} else {
			st = at.State
		}
		for st.Scope != s {
			st = st.Scope.Owner
		}
		return index[st]
	}
	var edges []*state.Edge
	var lEdges []lEdge
	for _, e := range b.edgesOf[s] {
		u, v := lift(e, e.Src, start), lift(e, e.Dst, end)
		if u == v {
			nodes[u].loops = append(nodes[u].loops, e)
			continue
		}
		le := lEdge{from: u, to: v}
		if e.Label != "" {
			lb := measureText(e.Label, labelSize, creole.Style{})
			w, h := b.f.size(lb.w, lb.h)
			le.label = &Point{X: w, Y: h}
			le.side = b.f.sideOfLabel(lb)
		}
		edges = append(edges, e)
		lEdges = append(lEdges, le)
	}
	var floating, sided []*state.Note
	for _, n := range b.notesOf[s] {
		switch n.Kind() {
		case state.NoteAtDiagramSide:
			sided = append(sided, n)
			continue
		case state.NoteNamed:
			floating = append(floating, n)
			continue
		}
		nd := nodes[index[n.Of]]
		switch b.sideOf(n.Side) {
		case "before":
			nd.before = append(nd.before, n)
		case "after":
			nd.after = append(nd.after, n)
		case "rankBefore":
			nd.rankBefore = append(nd.rankBefore, n)
		default:
			nd.rankAfter = append(nd.rankAfter, n)
		}
	}

	var lNodes []lNode
	var atts []attached
	for _, nd := range nodes {
		ln, att := b.extend(nd)
		lNodes = append(lNodes, ln)
		atts = append(atts, att)
	}
	type rankNote struct {
		note *state.Note
		of   int
	}
	var rankNotes []rankNote
	for i, nd := range nodes {
		for _, n := range nd.rankBefore {
			rankNotes = append(rankNotes, rankNote{n, i})
			lEdges = append(lEdges, lEdge{from: len(lNodes), to: i, hidden: true})
			lNodes = append(lNodes, b.noteNode(n))
		}
		for _, n := range nd.rankAfter {
			rankNotes = append(rankNotes, rankNote{n, i})
			lEdges = append(lEdges, lEdge{from: i, to: len(lNodes), hidden: true})
			lNodes = append(lNodes, b.noteNode(n))
		}
	}

	res := layered(lNodes, lEdges)

	var out placed
	cores := make([]Rect, len(nodes))
	for i, nd := range nodes {
		p := res.nodes[i]
		att := atts[i]
		cores[i] = b.f.rect(translateRect(att.core, p.X, p.Y))
		out.add(nd.draw(cores[i]), 0, 0)
		for j, e := range nd.loops {
			r := att.loops[j]
			out.links = append(out.links, b.link(e, lRoute{
				d: translateSegs(r.d, p.X, p.Y), tip: translatePoint(r.tip, p.X, p.Y),
				from: translatePoint(r.from, p.X, p.Y), label: translateRect(r.label, p.X, p.Y),
			}))
		}
		for j, n := range nd.before {
			out.notes = append(out.notes, b.note(n, b.f.rect(translateRect(att.before[j], p.X, p.Y)), &cores[i]))
		}
		for j, n := range nd.after {
			out.notes = append(out.notes, b.note(n, b.f.rect(translateRect(att.after[j], p.X, p.Y)), &cores[i]))
		}
	}
	for j, e := range edges {
		out.links = append(out.links, b.link(e, res.routes[j]))
	}
	for j, rn := range rankNotes {
		ln := lNodes[len(nodes)+j]
		p := res.nodes[len(nodes)+j]
		box := b.f.rect(Rect{X: p.X, Y: p.Y, W: ln.w, H: ln.h})
		out.notes = append(out.notes, b.note(rn.note, box, &cores[rn.of]))
	}
	out.w, out.h = res.w, res.h
	if b.f.lr {
		out.w, out.h = res.h, res.w
	}
	b.placeFloating(&out, floating)
	for _, n := range sided {
		b.placeAtSide(&out, n)
	}
	return out
}

// sideOf is where along or across the ranks a note on side of its state
// goes.
func (b *builder) sideOf(side state.Side) string {
	if b.f.lr {
		return map[state.Side]string{state.SideTop: "before", state.SideBottom: "after", state.SideLeft: "rankBefore", state.SideRight: "rankAfter"}[side]
	}
	return map[state.Side]string{state.SideLeft: "before", state.SideRight: "after", state.SideTop: "rankBefore", state.SideBottom: "rankAfter"}[side]
}

// placeFloating puts the floating notes beside what out draws: to its
// right when the ranks go down, below it when they go right.
func (b *builder) placeFloating(out *placed, notes []*state.Note) {
	if len(notes) == 0 {
		return
	}
	x, y := 0.0, 0.0
	if b.f.lr {
		if out.h > 0 {
			y = out.h + noteGap
		}
	} else if out.w > 0 {
		x = out.w + noteGap
	}
	for _, n := range notes {
		tb := noteText(n)
		box := Rect{X: x, Y: y, W: tb.w + 2*notePad + noteFold, H: tb.h + 2*notePad}
		out.notes = append(out.notes, b.note(n, box, nil))
		out.w, out.h = max(out.w, box.X+box.W), max(out.h, box.Y+box.H)
		if b.f.lr {
			x += box.W + noteGap
		} else {
			y += box.H + noteGap
		}
	}
}

// placeAtSide puts n on its side of what out draws, centred along that
// side, moving what out draws to make room on the left or the top.
func (b *builder) placeAtSide(out *placed, n *state.Note) {
	w, h := notePhysicalSize(n)
	box := Rect{X: max(0, (out.w-w)/2), Y: max(0, (out.h-h)/2), W: w, H: h}
	switch n.Side {
	case state.SideLeft:
		out.growLeadingBy(w+noteGap, 0)
		box.X = 0
	case state.SideRight:
		box.X = out.w + noteGap
	case state.SideTop:
		out.growLeadingBy(0, h+noteGap)
		box.Y = 0
	case state.SideBottom:
		box.Y = out.h + noteGap
	default:
		panic(fmt.Sprintf("a note on no side: %q", n.Side))
	}
	out.notes = append(out.notes, b.note(n, box, nil))
	out.w, out.h = max(out.w, box.X+box.W), max(out.h, box.Y+box.H)
}

// extend is the box the layered layout places for nd, its core and the
// things beside it, and where they go in it. They are placed in the
// coordinates of the drawing, around the core, and turned into those of
// the layered layout.
func (b *builder) extend(nd *node) (lNode, attached) {
	var labels []Point
	for _, e := range nd.loops {
		lb := measureText(e.Label, labelSize, creole.Style{})
		labels = append(labels, Point{X: lb.w, Y: lb.h})
	}
	if k := len(labels); k > 0 {
		// When the ranks go right, the ends of the loops are loopSpacing
		// apart along the bottom; when they go down, the state is as tall
		// as the labels of its loops, each loop beside its own.
		if b.f.lr {
			nd.w = max(nd.w, float64(2*k+1)*loopSpacing)
		} else {
			nd.h = max(nd.h, stackHeight(labels))
		}
	}
	core := Rect{W: nd.w, H: nd.h}
	var loops []lRoute
	if b.f.lr {
		loops = loopsBelow(core, labels)
	} else {
		loops = loopsBeside(core, labels)
	}
	ext := core
	for _, l := range loops {
		ext = union(union(ext, bounds(l.d)), l.label)
	}
	c := centre(core)
	var before, after []Rect
	for _, n := range nd.before {
		w, h := notePhysicalSize(n)
		r := Rect{X: ext.X - noteGap - w, Y: c.Y - h/2, W: w, H: h}
		if b.f.lr {
			r = Rect{X: c.X - w/2, Y: ext.Y - noteGap - h, W: w, H: h}
		}
		before = append(before, r)
		ext = union(ext, r)
	}
	for _, n := range nd.after {
		w, h := notePhysicalSize(n)
		r := Rect{X: ext.X + ext.W + noteGap, Y: c.Y - h/2, W: w, H: h}
		if b.f.lr {
			r = Rect{X: c.X - w/2, Y: ext.Y + ext.H + noteGap, W: w, H: h}
		}
		after = append(after, r)
		ext = union(ext, r)
	}
	dx, dy := -ext.X, -ext.Y
	att := attached{core: b.f.rect(translateRect(core, dx, dy))}
	for _, l := range loops {
		att.loops = append(att.loops, lRoute{
			d:     b.f.segs(translateSegs(l.d, dx, dy)),
			tip:   b.f.point(translatePoint(l.tip, dx, dy)),
			from:  b.f.point(translatePoint(l.from, dx, dy)),
			label: b.f.rect(translateRect(l.label, dx, dy)),
		})
	}
	for _, r := range before {
		att.before = append(att.before, b.f.rect(translateRect(r, dx, dy)))
	}
	for _, r := range after {
		att.after = append(att.after, b.f.rect(translateRect(r, dx, dy)))
	}
	w, h := b.f.size(ext.W, ext.H)
	return lNode{w: w, h: h, core: att.core}, att
}

// firstLine is the height of the first line of a label, which the bracket
// of a self-loop spans, so that the brackets of a state's loops stand apart
// by the rest of their labels.
const firstLine = labelSize * lineSpacing

// stackHeight is how tall labels of the sizes given are, stacked loopSep
// apart.
func stackHeight(labels []Point) float64 {
	h := 0.0
	for i, l := range labels {
		h += l.Y
		if i > 0 {
			h += loopSep
		}
	}
	return h
}

// loopsBeside routes the self-loops of the box core when the ranks go down:
// their labels, of the sizes given, stacked down its right side, which is
// as tall as them, and each loop a small ear out of the side and back,
// level with the first line of its own label, the label right of it. The
// ears of two labels are apart as their first lines are, so no two touch.
func loopsBeside(core Rect, labels []Point) []lRoute {
	const half, swell = 4.0, 7.0
	right := core.X + core.W
	apex := right + earReach*0.75
	var out []lRoute
	t := core.Y + (core.H-stackHeight(labels))/2
	for _, l := range labels {
		c := t + min(l.Y, firstLine)/2
		p0 := Point{X: right, Y: c - half}
		p3 := Point{X: right, Y: c + half}
		c2 := Point{X: right + earReach, Y: c + half + swell}
		out = append(out, lRoute{
			d: []Seg{
				{Op: "M", Pts: []Point{p0}},
				{Op: "C", Pts: []Point{{X: right + earReach, Y: c - half - swell}, c2, p3}},
			},
			tip:   p3,
			from:  c2,
			label: Rect{X: apex + labelGap, Y: t, W: l.X, H: l.Y},
		})
		t += l.Y + loopSep
	}
	return out
}

// loopsBelow routes the self-loops of the box core when the ranks go
// right: their labels, of the sizes given, stacked down below it, right of
// its right side. Each loop leaves the bottom of the box, turns right to a
// bracket by the first line of its label and comes back, the loop of a
// lower label outside that of a higher one, so no two loops cross.
func loopsBelow(core Rect, labels []Point) []lRoute {
	const r = 3.0
	k := len(labels)
	bottom := core.Y + core.H
	bracket := core.X + core.W + loopReach
	var out []lRoute
	t := bottom + loopReach
	for i, l := range labels {
		in1 := core.X + core.W*float64(2*(k-1-i)+1)/float64(2*k+1)
		out1 := core.X + core.W*float64(2*(k-1-i)+2)/float64(2*k+1)
		yb := t + 3
		ya := t + min(l.Y, firstLine) - 3
		corner := func(at, to Point) Seg { return Seg{Op: "C", Pts: []Point{at, at, to}} }
		out = append(out, lRoute{
			d: []Seg{
				{Op: "M", Pts: []Point{{X: out1, Y: bottom}}},
				{Op: "L", Pts: []Point{{X: out1, Y: yb - r}}},
				corner(Point{X: out1, Y: yb}, Point{X: out1 + r, Y: yb}),
				{Op: "L", Pts: []Point{{X: bracket - r, Y: yb}}},
				corner(Point{X: bracket, Y: yb}, Point{X: bracket, Y: yb + r}),
				{Op: "L", Pts: []Point{{X: bracket, Y: ya - r}}},
				corner(Point{X: bracket, Y: ya}, Point{X: bracket - r, Y: ya}),
				{Op: "L", Pts: []Point{{X: in1 + r, Y: ya}}},
				corner(Point{X: in1, Y: ya}, Point{X: in1, Y: ya - r}),
				{Op: "L", Pts: []Point{{X: in1, Y: bottom}}},
			},
			tip:   Point{X: in1, Y: bottom},
			from:  Point{X: in1, Y: ya - r},
			label: Rect{X: bracket + labelGap, Y: t, W: l.X, H: l.Y},
		})
		t += l.Y + loopSep
	}
	return out
}

// notePhysicalSize is the width and the height of the box of n.
func notePhysicalSize(n *state.Note) (float64, float64) {
	tb := noteText(n)
	return tb.w + 2*notePad + noteFold, tb.h + 2*notePad
}

func noteText(n *state.Note) block {
	var lines []creole.Line
	for _, l := range n.Lines {
		for _, cl := range creole.Parse(l) {
			if cl.Align == creole.Center {
				cl.Align = creole.Left
			}
			lines = append(lines, cl)
		}
	}
	return measure(lines, labelSize, creole.Style{})
}

// noteSize is the size of the box of n along and across the ranks.
func (b *builder) noteSize(n *state.Note) (float64, float64) {
	return b.f.size(notePhysicalSize(n))
}

func (b *builder) noteNode(n *state.Note) lNode {
	w, h := b.noteSize(n)
	return lNode{w: w, h: h, core: Rect{W: w, H: h}}
}

// note draws n in box, joined to the box of its state by a dashed line
// when it is anchored.
func (b *builder) note(n *state.Note, box Rect, of *Rect) Group {
	tb := noteText(n)
	x, y, w, h := box.X, box.Y, box.W, box.H
	g := Group{Class: svgclass.Note, ID: b.noteIDs[n], Name: scopeName(n.Scope), File: n.Pos.File, Line: n.Pos.Line, Box: box}
	if n.Of != nil {
		g.Name = scopeName(n.Of.Scope)
	}
	g.Shapes = append(g.Shapes,
		Shape{Kind: "polygon", Points: []Point{{x, y}, {x + w - noteFold, y}, {x + w, y + noteFold}, {x + w, y + h}, {x, y + h}},
			Part: PartBody},
		Shape{Kind: "path", D: []Seg{
			{Op: "M", Pts: []Point{{x + w - noteFold, y}}}, {Op: "L", Pts: []Point{{x + w - noteFold, y + noteFold}}},
			{Op: "L", Pts: []Point{{x + w, y + noteFold}}},
		}, Part: PartFold},
	)
	g.Shapes = append(g.Shapes, tb.place(x+notePad, y+notePad, tb.w)...)
	if of != nil {
		a, c := centre(box), centre(*of)
		p, q := clip(box, a, c), clip(*of, c, a)
		g.Shapes = append(g.Shapes, Shape{Kind: "line", X1: p.X, Y1: p.Y, X2: q.X, Y2: q.Y, Part: PartConnector})
	}
	return g
}

func centre(r Rect) Point { return Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// clip is where the line from c, the centre of r, to p leaves r.
func clip(r Rect, c, p Point) Point {
	dx, dy := p.X-c.X, p.Y-c.Y
	if dx == 0 && dy == 0 {
		return c
	}
	t := math.Inf(1)
	if dx != 0 {
		t = min(t, r.W/2/math.Abs(dx))
	}
	if dy != 0 {
		t = min(t, r.H/2/math.Abs(dy))
	}
	return Point{X: c.X + dx*t, Y: c.Y + dy*t}
}

// link draws the edge e along route.
func (b *builder) link(e *state.Edge, route lRoute) Group {
	g := b.linkOf(e)
	g.Shapes = Arrowed(b.f.segs(route.d), b.f.point(route.tip), b.f.point(route.from))
	g.Box = bounds(g.Shapes[0].D)
	if e.Label != "" {
		lr := b.f.rect(route.label)
		lb := measureText(e.Label, labelSize, creole.Style{})
		g.Shapes = append(g.Shapes, lb.place(lr.X, lr.Y, lr.W)...)
		g.Label = &lr
		g.Box = union(g.Box, lr)
	}
	return g
}

// linkOf is the group of the link of e, its ends and where it is written,
// with nothing drawn.
func (b *builder) linkOf(e *state.Edge) Group {
	return Group{
		Class: svgclass.Link, ID: b.linkIDs[e], From: b.endID(e, e.Src, b.starts), To: b.endID(e, e.Dst, b.ends),
		File: e.Pos.File, Line: e.Pos.Line,
	}
}

// stateOf is the group of the state st, of the class class, with nothing
// drawn.
func (b *builder) stateOf(st *state.State, class string) Group {
	return Group{Class: class, ID: b.ids[st], Name: st.QName(), File: st.Pos.File, Line: st.Pos.Line}
}

// Arrowed is the line d drawn to tip with a head, the head pointing the
// way from from to tip: d's last point is moved back to the base of the
// head; d itself is left as it was.
func Arrowed(d []Seg, tip, from Point) []Shape {
	d = translateSegs(d, 0, 0)
	dx, dy := tip.X-from.X, tip.Y-from.Y
	l := math.Hypot(dx, dy)
	if l == 0 {
		dx, dy, l = 0, 1, 1
	}
	ux, uy := dx/l, dy/l
	base := Point{X: tip.X - ux*arrowLen, Y: tip.Y - uy*arrowLen}
	last := &d[len(d)-1]
	last.Pts[len(last.Pts)-1] = base
	return []Shape{
		{Kind: "path", D: d, Part: PartLine},
		{Kind: "polygon", Points: []Point{tip, {base.X - uy*arrowHalf, base.Y + ux*arrowHalf}, {base.X + uy*arrowHalf, base.Y - ux*arrowHalf}}, Part: PartHead},
	}
}

func (b *builder) endID(e *state.Edge, end state.End, pseudo map[*state.Scope]string) string {
	if end.Pseudo() {
		return pseudo[e.Scope]
	}
	return b.ids[end.State]
}

func bounds(d []Seg) Rect {
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, s := range d {
		for _, p := range s.Pts {
			minX, minY, maxX, maxY = min(minX, p.X), min(minY, p.Y), max(maxX, p.X), max(maxY, p.Y)
		}
	}
	return Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

func union(a, b Rect) Rect {
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	return Rect{X: x, Y: y, W: max(a.X+a.W, b.X+b.W) - x, H: max(a.Y+a.H, b.Y+b.H) - y}
}

// pseudoNode is the pseudo-state [*] of s, its start or its end.
func (b *builder) pseudoNode(s *state.Scope, kind, id string) *node {
	d := startD
	class := svgclass.Start
	if kind == "end" {
		d, class = endD, svgclass.End
	}
	return &node{w: d, h: d, draw: func(box Rect) placed {
		c := centre(box)
		g := Group{Class: class, ID: id, Name: pseudoName(s, kind), Box: box}
		if kind == "end" {
			g.Shapes = []Shape{
				{Kind: "ellipse", CX: c.X, CY: c.Y, RX: d / 2, RY: d / 2, Part: PartRing},
				{Kind: "ellipse", CX: c.X, CY: c.Y, RX: d/2 - 4, RY: d/2 - 4, Part: PartDot},
			}
		} else {
			g.Shapes = []Shape{{Kind: "ellipse", CX: c.X, CY: c.Y, RX: d / 2, RY: d / 2, Part: PartDot}}
		}
		return placed{entities: []Group{g}}
	}}
}

// header is what a state writes at its top: its stereotype, its name, and
// its descriptions, a state variable as one.
type header struct {
	stereo, name block
	descs        []descItem
	descW, descH float64
}

// descItem is a description: a state variable, its name and type, or text.
type descItem struct {
	name, typ string
	text      block
	h         float64
}

func (h header) width() float64 {
	return max(h.stereo.w, h.name.w, h.descW) + 2*padX
}

func (h header) height() float64 {
	out := padY + h.stereo.h + h.name.h + padY
	if len(h.descs) > 0 {
		out += padY + h.descH + padY
	}
	return out
}

func headerOf(st *state.State) header {
	var h header
	if st.Stereotype != "" {
		h.stereo = measureText("«"+st.Stereotype+"»", stereoSize, creole.Style{Italic: true})
	}
	h.name = measureText(st.Label, nameSize, creole.Style{})
	nameCol := 0.0
	for _, desc := range st.Descriptions {
		if m := variable.FindStringSubmatch(desc); m != nil {
			nameCol = max(nameCol, textWidth(m[1], descSize, false, false))
		}
	}
	for _, desc := range st.Descriptions {
		var it descItem
		if m := variable.FindStringSubmatch(desc); m != nil {
			it.name, it.typ = m[1], m[2]
			it.h = descSize * lineSpacing
			h.descW = max(h.descW, nameCol+textWidth(" : "+it.typ, descSize, false, false))
		} else {
			lines := creole.Parse(desc)
			for i := range lines {
				if lines[i].Align == creole.Center {
					lines[i].Align = creole.Left
				}
			}
			it.text = measure(lines, descSize, creole.Style{})
			it.h = it.text.h
			h.descW = max(h.descW, it.text.w)
		}
		h.descH += it.h
		h.descs = append(h.descs, it)
	}
	return h
}

// draw draws h at the top of box, and answers how deep it goes.
func (h header) draw(box Rect) ([]Shape, float64) {
	var out []Shape
	y := box.Y + padY
	if h.stereo.h > 0 {
		out = append(out, h.stereo.place(box.X, y, box.W)...)
		y += h.stereo.h
	}
	out = append(out, h.name.place(box.X, y, box.W)...)
	y += h.name.h + padY
	if len(h.descs) == 0 {
		return out, y
	}
	out = append(out, Shape{Kind: "line", X1: box.X, Y1: y, X2: box.X + box.W, Y2: y, Part: PartRule})
	y += padY
	nameCol := 0.0
	for _, it := range h.descs {
		if it.name != "" {
			nameCol = max(nameCol, textWidth(it.name, descSize, false, false))
		}
	}
	x := box.X + padX
	for _, it := range h.descs {
		if it.name != "" {
			base := y + descSize*ascent
			nw := textWidth(it.name, descSize, false, false)
			tw := textWidth(" : "+it.typ, descSize, false, false)
			out = append(out,
				Shape{Kind: "text", X: x, Y: base, W: nw, Size: descSize, Spans: []TextSpan{{Text: it.name}}},
				Shape{Kind: "text", X: x + nameCol, Y: base, W: tw, Size: descSize, Spans: []TextSpan{{Text: " : " + it.typ}}},
			)
		} else {
			out = append(out, it.text.place(x, y, it.text.w)...)
		}
		y += it.h
	}
	return out, y + padY
}

// stateNode is the node of st: a box of its header, around the scope it
// holds when it is a composite state.
func (b *builder) stateNode(st *state.State) *node {
	h := headerOf(st)
	if st.Inner == nil {
		w, ht := max(minStateW, h.width()), max(minStateH, h.height())
		return &node{w: w, h: ht, draw: func(box Rect) placed {
			g := b.stateOf(st, svgclass.Entity)
			g.Box = box
			g.Shapes = append(g.Shapes, Shape{Kind: "rect", X: box.X, Y: box.Y, W: box.W, H: box.H, R: cornerR, Part: PartBody})
			texts, _ := h.draw(box)
			g.Shapes = append(g.Shapes, texts...)
			return placed{entities: []Group{g}}
		}}
	}
	inner := b.scope(st.Inner)
	headH := h.height()
	w := max(minStateW, h.width(), inner.w+2*clusterPad)
	ht := headH + inner.h + 2*clusterPad
	return &node{w: w, h: ht, draw: func(box Rect) placed {
		g := b.stateOf(st, svgclass.Cluster)
		g.Box = box
		g.Shapes = append(g.Shapes, Shape{Kind: "rect", X: box.X, Y: box.Y, W: box.W, H: box.H, R: cornerR, Part: PartBody})
		texts, y := h.draw(box)
		g.Shapes = append(g.Shapes, texts...)
		if len(h.descs) == 0 {
			g.Shapes = append(g.Shapes, Shape{Kind: "line", X1: box.X, Y1: y, X2: box.X + box.W, Y2: y, Part: PartRule})
		}
		out := placed{clusters: []Group{g}}
		top := box.Y + headH + clusterPad + (box.H-ht)/2
		out.add(inner, box.X+(box.W-inner.w)/2, top)
		return out
	}}
}

// roundDoc is doc with every number rounded to a hundredth, so that every
// renderer writes the same numbers.
func roundDoc(doc Doc) Doc {
	r := func(v float64) float64 {
		out := math.Round(v*100) / 100
		if out == 0 {
			return 0
		}
		return out
	}
	rp := func(p Point) Point { return Point{X: r(p.X), Y: r(p.Y)} }
	rr := func(x Rect) Rect { return Rect{X: r(x.X), Y: r(x.Y), W: r(x.W), H: r(x.H)} }
	doc.Width, doc.Height = r(doc.Width), r(doc.Height)
	for i := range doc.Groups {
		g := &doc.Groups[i]
		g.Box = rr(g.Box)
		if g.Label != nil {
			l := rr(*g.Label)
			g.Label = &l
		}
		for j := range g.Shapes {
			s := &g.Shapes[j]
			s.X, s.Y, s.W, s.H, s.R = r(s.X), r(s.Y), r(s.W), r(s.H), r(s.R)
			s.CX, s.CY, s.RX, s.RY = r(s.CX), r(s.CY), r(s.RX), r(s.RY)
			s.X1, s.Y1, s.X2, s.Y2 = r(s.X1), r(s.Y1), r(s.X2), r(s.Y2)
			for k := range s.D {
				for m := range s.D[k].Pts {
					s.D[k].Pts[m] = rp(s.D[k].Pts[m])
				}
			}
			for k := range s.Points {
				s.Points[k] = rp(s.Points[k])
			}
		}
	}
	return doc
}
