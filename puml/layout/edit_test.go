package layout

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func TestFitMakesTheDrawingLargeEnoughForABoxAndItsMargin(t *testing.T) {
	tests := map[string]struct {
		r            Rect
		wantW, wantH float64
	}{
		"a box inside, nothing grows": {r: Rect{X: 1, Y: 1, W: 1, H: 1}, wantW: 100, wantH: 100},
		"a box past the right":        {r: Rect{X: 90, Y: 1, W: 20, H: 1}, wantW: 110 + margin, wantH: 100},
		"a box past the bottom":       {r: Rect{X: 1, Y: 95, W: 1, H: 10}, wantW: 100, wantH: 105 + margin},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := Doc{Width: 100, Height: 100}

			// Execute
			got := doc.Fit(tt.r)

			// Assert
			if got.Width != tt.wantW || got.Height != tt.wantH {
				t.Errorf("Fit() = %v x %v, want %v x %v", got.Width, got.Height, tt.wantW, tt.wantH)
			}
		})
	}
}

func TestStatesByNameRefusesADrawingOfAStateDrawnTwice(t *testing.T) {
	// Setup
	doc := Doc{Groups: []Group{{Class: svgclass.Entity, ID: "ent0001", Name: "a"}, {Class: svgclass.Entity, ID: "ent0002", Name: "a"}}}

	// Execute
	_, err := doc.StatesByName()

	// Assert
	if want := `the state "a" twice`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one telling %s", err, want)
	}
}

func TestLinksByEndsAreTheLinksByTheNamesOfTheirEndsInTheOrderWritten(t *testing.T) {
	// Setup
	doc := drawnFrom(t, drawnSource)

	// Execute
	got := map[string][]string{}
	for e, links := range doc.LinksByEnds() {
		for _, g := range links {
			got[e.String()] = append(got[e.String()], g.Text())
		}
	}

	// Assert
	want := map[string][]string{".start. -> a": {""}, "a -> b": {"x", "y"}, "b -> a": {"back"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("LinksByEnds() mismatch (-want +got):\n%s", diff)
	}
}

func TestMiddleOfIsThePointHalfwayAlongAPath(t *testing.T) {
	tests := map[string]struct {
		d    []Seg
		want Point
	}{
		"a line":            {d: []Seg{{Op: "M", Pts: []Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []Point{{X: 0, Y: 10}}}}, want: Point{X: 0, Y: 5}},
		"a line that bends": {d: []Seg{{Op: "M", Pts: []Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []Point{{X: 0, Y: 10}}}, {Op: "L", Pts: []Point{{X: 30, Y: 10}}}}, want: Point{X: 10, Y: 10}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := MiddleOf(tt.d)

			// Assert
			if math.Abs(got.X-tt.want.X) > 0.5 || math.Abs(got.Y-tt.want.Y) > 0.5 {
				t.Errorf("MiddleOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStraightLinkDrawsALinkFromTheBorderOfOneBoxToTheOther(t *testing.T) {
	box := Rect{X: 0, Y: 0, W: 40, H: 40}
	tests := map[string]struct {
		to     Rect
		beyond float64
		// reaches tells whether the link drawn reaches where it should.
		reaches func(got Group) bool
	}{
		"to another box, its head on that box's border": {
			to: Rect{X: 0, Y: 80, W: 40, H: 40},
			reaches: func(got Group) bool {
				head := got.Shapes[slices.IndexFunc(got.Shapes, func(s Shape) bool { return s.Part == PartHead })]
				return slices.ContainsFunc(head.Points, func(p Point) bool { return onBorder(p, Rect{X: 0, Y: 80, W: 40, H: 40}) })
			},
		},
		"to its own box, a loop around what reaches right to beyond": {
			to: box, beyond: 70,
			reaches: func(got Group) bool { return got.Box.X+got.Box.W > 70 },
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := StraightLink(Group{Class: svgclass.Link, Line: 3}, box, tt.to, tt.beyond)

			// Assert
			if first := got.Shapes[0].D[0].Pts[0]; !onBorder(first, box) {
				t.Errorf("the line starts at %v, want on the border of %v", first, box)
			}
			if !tt.reaches(got) {
				t.Errorf("the link %v does not reach where it should", got.Shapes)
			}
			if got.Line != 3 {
				t.Errorf("Line = %d, want the outline's 3", got.Line)
			}
		})
	}
}

func TestLoopsRightIsHowFarRightTheSelfLoopsOfAStateReach(t *testing.T) {
	tests := map[string]struct {
		src string
		// want is how far right they reach in doc, of the state a.
		want func(doc Doc, a Group) float64
	}{
		"a state with no self-loop, its own right side": {
			src:  drawnSource,
			want: func(_ Doc, a Group) float64 { return a.Box.X + a.Box.W },
		},
		"a state with a self-loop, the loop's right side": {
			src: "@startuml\na --> a : again\n@enduml\n",
			want: func(doc Doc, _ Group) float64 {
				loop := doc.GroupsOf(svgclass.Link)[0]
				return loop.Box.X + loop.Box.W
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := drawnFrom(t, tt.src)
			a := stateNamed(t, doc, "a")

			// Execute
			got := doc.LoopsRight(a)

			// Assert
			if want := tt.want(doc, a); got != want {
				t.Errorf("LoopsRight() = %v, want %v", got, want)
			}
		})
	}
}

func TestBottomIsTheBottomOfWhatADrawingDraws(t *testing.T) {
	tests := map[string]struct {
		doc  Doc
		want float64
	}{
		"nothing drawn":       {doc: Doc{}, want: 0},
		"the lowest of boxes": {doc: Doc{Groups: []Group{{Box: Rect{Y: 5, H: 10}}, {Box: Rect{Y: 20, H: 3}}, {Box: Rect{Y: 0, H: 8}}}}, want: 23},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.doc.Bottom()

			// Assert
			if got != tt.want {
				t.Errorf("Bottom() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContentsBottomIsTheBottomOfWhatACompositeStateDrawsInside(t *testing.T) {
	// Setup
	doc := drawnFrom(t, "@startuml\nstate c {\n  x --> y\n}\nc --> z\n@enduml\n")
	c := doc.GroupsOf(svgclass.Cluster)[0]

	// Execute
	got := doc.ContentsBottom(c)

	// Assert
	want := 0.0
	for _, n := range []string{"c.x", "c.y"} {
		g := stateNamed(t, doc, n)
		want = max(want, g.Box.Y+g.Box.H)
	}
	if got != want {
		t.Errorf("ContentsBottom() = %v, want %v, the bottom of c.x and c.y", got, want)
	}
}

func TestRelabelPlacesTheLabelOfTheOutlinedLink(t *testing.T) {
	tests := map[string]struct {
		// links are the link drawn and the link outlined, reading want.
		links     func(t *testing.T) (drawn, outlined Group)
		want      string
		wantLabel func(drawn, outlined Group) Rect
	}{
		"where the old label was": {
			links: func(t *testing.T) (Group, Group) {
				ab := drawnFrom(t, drawnSource).LinksByEnds()[Ends{From: "a", To: "b"}]
				return ab[0], ab[1]
			},
			want: "y",
			wantLabel: func(drawn, outlined Group) Rect {
				return Rect{X: drawn.Label.X, Y: drawn.Label.Y, W: outlined.Label.W, H: outlined.Label.H}
			},
		},
		"of a link that had none, beside the middle of its line": {
			links: func(t *testing.T) (Group, Group) {
				e := Ends{From: ".start.", To: "a"}
				return drawnFrom(t, drawnSource).LinksByEnds()[e][0], Outline(parse(t, "@startuml\n[*] --> a : init\n@enduml\n", state.NoIncluder)).LinksByEnds()[e][0]
			},
			want: "init",
			wantLabel: func(drawn, outlined Group) Rect {
				return LabelBeside(MiddleOf(drawn.Shapes[0].D), *outlined.Label)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			drawn, outlined := tt.links(t)

			// Execute
			got, err := drawn.Relabel(outlined)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got.Text() != tt.want {
				t.Errorf("Text() = %q, want %q", got.Text(), tt.want)
			}
			if diff := cmp.Diff(tt.wantLabel(drawn, outlined), *got.Label); diff != "" {
				t.Errorf("label mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSortedPutsTheGroupsInTheOrderOfTheirClassesKeepingTheirOrderInEach(t *testing.T) {
	tests := map[string]struct {
		groups []Group
		want   []string
	}{
		"a state appended after the links, before them": {
			groups: []Group{{ID: "ent1", Class: svgclass.Entity}, {ID: "lnk1", Class: svgclass.Link}, {ID: "ent2", Class: svgclass.Entity}},
			want:   []string{"ent1", "ent2", "lnk1"},
		},
		"every class, each in the order it was": {
			groups: []Group{{ID: "title", Class: svgclass.Title}, {ID: "note", Class: svgclass.Note}, {ID: "lnk", Class: svgclass.Link}, {ID: "end", Class: svgclass.End}, {ID: "ent", Class: svgclass.Entity}, {ID: "clu", Class: svgclass.Cluster}},
			want:   []string{"clu", "end", "ent", "lnk", "note", "title"},
		},
		"a group of a class no drawing has, after the title": {
			groups: []Group{{ID: "odd", Class: "odd"}, {ID: "title", Class: svgclass.Title}, {ID: "ent", Class: svgclass.Entity}},
			want:   []string{"ent", "title", "odd"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := Doc{Groups: tt.groups}

			// Execute
			got := doc.Sorted()

			// Assert
			var ids []string
			for _, g := range got.Groups {
				ids = append(ids, g.ID)
			}
			if diff := cmp.Diff(tt.want, ids); diff != "" {
				t.Errorf("Sorted() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestStretchMakesRoomAtACutMovingWhatIsPastItAndGrowingWhatCrossesIt(t *testing.T) {
	before, crossing, past := Rect{X: 0, Y: 0, W: 10, H: 10}, Rect{X: 0, Y: 0, W: 50, H: 50}, Rect{X: 30, Y: 30, W: 10, H: 10}
	tests := map[string]struct {
		alongX                bool
		want                  []Rect
		wantWidth, wantHeight float64
	}{
		"down": {
			want:      []Rect{before, {X: 0, Y: 0, W: 50, H: 55}, {X: 30, Y: 35, W: 10, H: 10}},
			wantWidth: 100, wantHeight: 105,
		},
		"right": {
			alongX:    true,
			want:      []Rect{before, {X: 0, Y: 0, W: 55, H: 50}, {X: 35, Y: 30, W: 10, H: 10}},
			wantWidth: 105, wantHeight: 100,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := Doc{Width: 100, Height: 100, Groups: []Group{{Box: before}, {Box: crossing}, {Box: past}}}

			// Execute
			got := doc.Stretch(tt.alongX, 20, 5)

			// Assert
			var boxes []Rect
			for _, g := range got.Groups {
				boxes = append(boxes, g.Box)
			}
			if diff := cmp.Diff(tt.want, boxes); diff != "" {
				t.Errorf("Stretch() boxes mismatch (-want +got):\n%s", diff)
			}
			if got.Width != tt.wantWidth || got.Height != tt.wantHeight {
				t.Errorf("Stretch() = %v x %v, want %v x %v", got.Width, got.Height, tt.wantWidth, tt.wantHeight)
			}
			if doc.Groups[2].Box != past {
				t.Errorf("Stretch() changed the drawing it was given: %v", doc.Groups[2].Box)
			}
		})
	}
}

func TestMapAndTranslateMoveEveryPointOfAGroup(t *testing.T) {
	label := Rect{X: 1, Y: 1, W: 2, H: 2}
	g := Group{Box: Rect{X: 0, Y: 0, W: 10, H: 10}, Label: &label, Shapes: []Shape{{Kind: "path", D: []Seg{{Op: "M", Pts: []Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []Point{{X: 10, Y: 10}}}}}}}
	tests := map[string]struct {
		move               func(Group) Group
		wantBox, wantLabel Rect
		wantEnd            Point
	}{
		"Translate, the sizes kept": {
			move:    func(g Group) Group { return g.Translate(5, 7) },
			wantBox: Rect{X: 5, Y: 7, W: 10, H: 10}, wantLabel: Rect{X: 6, Y: 8, W: 2, H: 2}, wantEnd: Point{X: 15, Y: 17},
		},
		"Map, a rect by its corners": {
			move: func(g Group) Group {
				return g.Map(func(p Point) Point { return Point{X: p.X * 2, Y: p.Y} })
			},
			wantBox: Rect{X: 0, Y: 0, W: 20, H: 10}, wantLabel: Rect{X: 2, Y: 1, W: 4, H: 2}, wantEnd: Point{X: 20, Y: 10},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.move(g)

			// Assert
			if got.Box != tt.wantBox || *got.Label != tt.wantLabel || got.Shapes[0].D[1].Pts[0] != tt.wantEnd {
				t.Errorf("moved to box %v, label %v, end %v, want %v, %v, %v", got.Box, *got.Label, got.Shapes[0].D[1].Pts[0], tt.wantBox, tt.wantLabel, tt.wantEnd)
			}
			if *g.Label != label || g.Shapes[0].D[1].Pts[0] != (Point{X: 10, Y: 10}) {
				t.Errorf("moving changed the group it was given")
			}
		})
	}
}

func TestWithLabelOfMovesTheLabelOfAGroupOntoAnother(t *testing.T) {
	label := Rect{X: 0, Y: 0, W: 4, H: 2}
	text := Shape{Kind: "text", X: 0, Y: 1, Spans: []TextSpan{{Text: "go"}}}
	link := Group{Box: Rect{X: 10, Y: 10, W: 5, H: 5}, Shapes: []Shape{{Kind: "path", Part: PartLine}}}
	tests := map[string]struct {
		s         Group
		wantLabel *Rect
		wantBox   Rect
		wantText  string
	}{
		"a label, moved to the point": {
			s:         Group{Label: &label, Shapes: []Shape{text}},
			wantLabel: &Rect{X: 20, Y: 30, W: 4, H: 2}, wantBox: Rect{X: 10, Y: 10, W: 14, H: 22}, wantText: "go",
		},
		"no label, the group as it is": {
			s:       Group{},
			wantBox: link.Box,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := link.WithLabelOf(tt.s, Point{X: 20, Y: 30})

			// Assert
			if diff := cmp.Diff(tt.wantLabel, got.Label); diff != "" {
				t.Errorf("Label mismatch (-want +got):\n%s", diff)
			}
			if got.Box != tt.wantBox || got.Text() != tt.wantText {
				t.Errorf("WithLabelOf() = box %v reading %q, want %v reading %q", got.Box, got.Text(), tt.wantBox, tt.wantText)
			}
			if len(link.Shapes) != 1 {
				t.Errorf("WithLabelOf() changed the group it was given: %v", link.Shapes)
			}
		})
	}
}

func TestArrowedDrawsALineAndAHeadWhoseTipIsTheEndOfTheLine(t *testing.T) {
	// Setup
	d := []Seg{{Op: "M", Pts: []Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []Point{{X: 0, Y: 100}}}}

	// Execute
	got := Arrowed(d, Point{X: 0, Y: 100}, Point{X: 0, Y: 0})

	// Assert
	line, head := got[0], got[1]
	if line.Part != PartLine || head.Part != PartHead || head.Points[0] != (Point{X: 0, Y: 100}) {
		t.Errorf("Arrowed() = %v, want a line and a head whose tip is at the end", got)
	}
	if end := line.D[1].Pts[0]; end.Y >= 100 {
		t.Errorf("the line ends at %v, want it moved back to the base of the head", end)
	}
	if d[1].Pts[0] != (Point{X: 0, Y: 100}) {
		t.Errorf("Arrowed() changed the line it was given: %v", d)
	}
}
