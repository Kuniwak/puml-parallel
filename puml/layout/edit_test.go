package layout_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func TestFitMakesTheDrawingLargeEnoughForABoxAndItsMargin(t *testing.T) {
	tests := map[string]struct {
		r            layout.Rect
		wantW, wantH float64
	}{
		"a box inside, nothing grows": {r: layout.Rect{X: 1, Y: 1, W: 1, H: 1}, wantW: 100, wantH: 100},
		"a box past the right":        {r: layout.Rect{X: 90, Y: 1, W: 20, H: 1}, wantW: 110 + layout.Margin, wantH: 100},
		"a box past the bottom":       {r: layout.Rect{X: 1, Y: 95, W: 1, H: 10}, wantW: 100, wantH: 105 + layout.Margin},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := layout.Doc{Width: 100, Height: 100}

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
	doc := layout.Doc{Groups: []layout.Group{{Class: svgclass.Entity, ID: "ent0001", Name: "a"}, {Class: svgclass.Entity, ID: "ent0002", Name: "a"}}}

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
		d    []layout.Seg
		want layout.Point
	}{
		"a line":            {d: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []layout.Point{{X: 0, Y: 10}}}}, want: layout.Point{X: 0, Y: 5}},
		"a line that bends": {d: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []layout.Point{{X: 0, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 30, Y: 10}}}}, want: layout.Point{X: 10, Y: 10}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := layout.MiddleOf(tt.d)

			// Assert
			if math.Abs(got.X-tt.want.X) > 0.5 || math.Abs(got.Y-tt.want.Y) > 0.5 {
				t.Errorf("MiddleOf() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStraightLinkDrawsALinkFromTheBorderOfOneBoxToTheOther(t *testing.T) {
	box := layout.Rect{X: 0, Y: 0, W: 40, H: 40}
	tests := map[string]struct {
		to     layout.Rect
		beyond float64
		// reaches tells whether the link drawn reaches where it should.
		reaches func(got layout.Group) bool
	}{
		"to another box, its head on that box's border": {
			to: layout.Rect{X: 0, Y: 80, W: 40, H: 40},
			reaches: func(got layout.Group) bool {
				head := got.Shapes[slices.IndexFunc(got.Shapes, func(s layout.Shape) bool { return s.Part == layout.PartHead })]
				return slices.ContainsFunc(head.Points, func(p layout.Point) bool { return layout.OnBorder(p, layout.Rect{X: 0, Y: 80, W: 40, H: 40}) })
			},
		},
		"to its own box, a loop around what reaches right to beyond": {
			to: box, beyond: 70,
			reaches: func(got layout.Group) bool { return got.Box.X+got.Box.W > 70 },
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := layout.StraightLink(layout.Group{Class: svgclass.Link, Line: 3}, box, tt.to, tt.beyond)

			// Assert
			if first := got.Shapes[0].D[0].Pts[0]; !layout.OnBorder(first, box) {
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
		want func(doc layout.Doc, a layout.Group) float64
	}{
		"a state with no self-loop, its own right side": {
			src:  drawnSource,
			want: func(_ layout.Doc, a layout.Group) float64 { return a.Box.X + a.Box.W },
		},
		"a state with a self-loop, the loop's right side": {
			src: "@startuml\na --> a : again\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: func(doc layout.Doc, _ layout.Group) float64 {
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
		doc  layout.Doc
		want float64
	}{
		"nothing drawn":       {doc: layout.Doc{}, want: 0},
		"the lowest of boxes": {doc: layout.Doc{Groups: []layout.Group{{Box: layout.Rect{Y: 5, H: 10}}, {Box: layout.Rect{Y: 20, H: 3}}, {Box: layout.Rect{Y: 0, H: 8}}}}, want: 23},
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
	doc := drawnFrom(t, "@startuml\nstate c {\n  x --> y\n}\nc --> z\n' CSDF-POST-MODE predicate\n@enduml\n")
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
		links     func(t *testing.T) (drawn, outlined layout.Group)
		want      string
		wantLabel func(drawn, outlined layout.Group) layout.Rect
	}{
		"where the old label was": {
			links: func(t *testing.T) (layout.Group, layout.Group) {
				ab := drawnFrom(t, drawnSource).LinksByEnds()[layout.Ends{From: "a", To: "b"}]
				return ab[0], ab[1]
			},
			want: "y",
			wantLabel: func(drawn, outlined layout.Group) layout.Rect {
				return layout.Rect{X: drawn.Label.X, Y: drawn.Label.Y, W: outlined.Label.W, H: outlined.Label.H}
			},
		},
		"of a link that had none, beside the middle of its line": {
			links: func(t *testing.T) (layout.Group, layout.Group) {
				e := layout.Ends{From: ".start.", To: "a"}
				return drawnFrom(t, drawnSource).LinksByEnds()[e][0], layout.Outline(parse(t, "@startuml\n[*] --> a : init\n' CSDF-POST-MODE predicate\n@enduml\n", state.NoIncluder)).LinksByEnds()[e][0]
			},
			want: "init",
			wantLabel: func(drawn, outlined layout.Group) layout.Rect {
				return layout.LabelBeside(layout.MiddleOf(drawn.Shapes[0].D), *outlined.Label)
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
		groups []layout.Group
		want   []string
	}{
		"a state appended after the links, before them": {
			groups: []layout.Group{{ID: "ent1", Class: svgclass.Entity}, {ID: "lnk1", Class: svgclass.Link}, {ID: "ent2", Class: svgclass.Entity}},
			want:   []string{"ent1", "ent2", "lnk1"},
		},
		"every class, each in the order it was": {
			groups: []layout.Group{{ID: "title", Class: svgclass.Title}, {ID: "note", Class: svgclass.Note}, {ID: "lnk", Class: svgclass.Link}, {ID: "end", Class: svgclass.End}, {ID: "ent", Class: svgclass.Entity}, {ID: "clu", Class: svgclass.Cluster}},
			want:   []string{"clu", "end", "ent", "lnk", "note", "title"},
		},
		"a group of a class no drawing has, after the title": {
			groups: []layout.Group{{ID: "odd", Class: "odd"}, {ID: "title", Class: svgclass.Title}, {ID: "ent", Class: svgclass.Entity}},
			want:   []string{"ent", "title", "odd"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := layout.Doc{Groups: tt.groups}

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
	before, crossing, past := layout.Rect{X: 0, Y: 0, W: 10, H: 10}, layout.Rect{X: 0, Y: 0, W: 50, H: 50}, layout.Rect{X: 30, Y: 30, W: 10, H: 10}
	tests := map[string]struct {
		alongX                bool
		want                  []layout.Rect
		wantWidth, wantHeight float64
	}{
		"down": {
			want:      []layout.Rect{before, {X: 0, Y: 0, W: 50, H: 55}, {X: 30, Y: 35, W: 10, H: 10}},
			wantWidth: 100, wantHeight: 105,
		},
		"right": {
			alongX:    true,
			want:      []layout.Rect{before, {X: 0, Y: 0, W: 55, H: 50}, {X: 35, Y: 30, W: 10, H: 10}},
			wantWidth: 105, wantHeight: 100,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := layout.Doc{Width: 100, Height: 100, Groups: []layout.Group{{Box: before}, {Box: crossing}, {Box: past}}}

			// Execute
			got := doc.Stretch(tt.alongX, 20, 5)

			// Assert
			var boxes []layout.Rect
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
	label := layout.Rect{X: 1, Y: 1, W: 2, H: 2}
	g := layout.Group{Box: layout.Rect{X: 0, Y: 0, W: 10, H: 10}, Label: &label, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []layout.Point{{X: 10, Y: 10}}}}}}}
	tests := map[string]struct {
		move               func(layout.Group) layout.Group
		wantBox, wantLabel layout.Rect
		wantEnd            layout.Point
	}{
		"Translate, the sizes kept": {
			move:    func(g layout.Group) layout.Group { return g.Translate(5, 7) },
			wantBox: layout.Rect{X: 5, Y: 7, W: 10, H: 10}, wantLabel: layout.Rect{X: 6, Y: 8, W: 2, H: 2}, wantEnd: layout.Point{X: 15, Y: 17},
		},
		"Map, a rect by its corners": {
			move: func(g layout.Group) layout.Group {
				return g.Map(func(p layout.Point) layout.Point { return layout.Point{X: p.X * 2, Y: p.Y} })
			},
			wantBox: layout.Rect{X: 0, Y: 0, W: 20, H: 10}, wantLabel: layout.Rect{X: 2, Y: 1, W: 4, H: 2}, wantEnd: layout.Point{X: 20, Y: 10},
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
			if *g.Label != label || g.Shapes[0].D[1].Pts[0] != (layout.Point{X: 10, Y: 10}) {
				t.Errorf("moving changed the group it was given")
			}
		})
	}
}

func TestWithLabelOfMovesTheLabelOfAGroupOntoAnother(t *testing.T) {
	label := layout.Rect{X: 0, Y: 0, W: 4, H: 2}
	text := layout.Shape{Kind: "text", X: 0, Y: 1, Spans: []layout.TextSpan{{Text: "go"}}}
	link := layout.Group{Box: layout.Rect{X: 10, Y: 10, W: 5, H: 5}, Shapes: []layout.Shape{{Kind: "path", Part: layout.PartLine}}}
	tests := map[string]struct {
		s         layout.Group
		wantLabel *layout.Rect
		wantBox   layout.Rect
		wantText  string
	}{
		"a label, moved to the point": {
			s:         layout.Group{Label: &label, Shapes: []layout.Shape{text}},
			wantLabel: &layout.Rect{X: 20, Y: 30, W: 4, H: 2}, wantBox: layout.Rect{X: 10, Y: 10, W: 14, H: 22}, wantText: "go",
		},
		"no label, the group as it is": {
			s:       layout.Group{},
			wantBox: link.Box,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := link.WithLabelOf(tt.s, layout.Point{X: 20, Y: 30})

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
	d := []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 0, Y: 0}}}, {Op: "L", Pts: []layout.Point{{X: 0, Y: 100}}}}

	// Execute
	got := layout.Arrowed(d, layout.Point{X: 0, Y: 100}, layout.Point{X: 0, Y: 0})

	// Assert
	line, head := got[0], got[1]
	if line.Part != layout.PartLine || head.Part != layout.PartHead || head.Points[0] != (layout.Point{X: 0, Y: 100}) {
		t.Errorf("Arrowed() = %v, want a line and a head whose tip is at the end", got)
	}
	if end := line.D[1].Pts[0]; end.Y >= 100 {
		t.Errorf("the line ends at %v, want it moved back to the base of the head", end)
	}
	if d[1].Pts[0] != (layout.Point{X: 0, Y: 100}) {
		t.Errorf("Arrowed() changed the line it was given: %v", d)
	}
}
