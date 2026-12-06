package layout

import (
	"slices"
	"strings"
	"testing"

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

func TestStraightLinkGoesFromTheBorderOfOneBoxToTheOther(t *testing.T) {
	// Setup
	from, to := Rect{X: 0, Y: 0, W: 10, H: 10}, Rect{X: 0, Y: 50, W: 10, H: 10}

	// Execute
	got := StraightLink(Group{Class: svgclass.Link, Line: 3}, from, to, 0)

	// Assert
	if first := got.Shapes[0].D[0].Pts[0]; !onBorder(first, from) {
		t.Errorf("the line starts at %v, want on the border of %v", first, from)
	}
	head := got.Shapes[slices.IndexFunc(got.Shapes, func(s Shape) bool { return s.Part == PartHead })]
	if !slices.ContainsFunc(head.Points, func(p Point) bool { return onBorder(p, to) }) {
		t.Errorf("the head %v does not reach the border of %v", head.Points, to)
	}
	if got.Line != 3 {
		t.Errorf("Line = %d, want the outline's 3", got.Line)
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

func TestRelabelDrawsTheLabelWhereTheOldOneWas(t *testing.T) {
	// Setup
	doc := drawnFrom(t, drawnSource)
	links := doc.LinksByEnds()[Ends{From: "a", To: "b"}]
	drawn, outlined := links[0], links[1]

	// Execute
	got, err := drawn.Relabel(outlined)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got.Text() != "y" || got.Label.X != drawn.Label.X || got.Label.Y != drawn.Label.Y {
		t.Errorf("Relabel() reads %q at %v, want %q at %v", got.Text(), got.Label, "y", drawn.Label)
	}
}
