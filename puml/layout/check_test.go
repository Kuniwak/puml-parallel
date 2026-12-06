package layout

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func TestCheck(t *testing.T) {
	entity := func(id, name string, r Rect) Group { return Group{Class: svgclass.Entity, ID: id, Name: name, Box: r} }
	tests := map[string]struct {
		groups []Group
		want   []Problem
	}{
		"boxes apart are fine": {
			groups: []Group{entity("a", "a", Rect{0, 0, 10, 10}), entity("b", "b", Rect{20, 0, 10, 10})},
		},
		"two states one over the other": {
			groups: []Group{entity("a", "a", Rect{0, 0, 10, 10}), entity("b", "b", Rect{5, 5, 10, 10})},
			want:   []Problem{{Kind: Overlap, A: "a", B: "b"}},
		},
		"a state inside its composite state is fine, another one is not": {
			groups: []Group{
				{Class: svgclass.Cluster, ID: "c", Name: "c", Box: Rect{0, 0, 50, 50}},
				entity("in", "c.in", Rect{10, 10, 10, 10}),
				entity("out", "out", Rect{30, 30, 10, 10}),
			},
			want: []Problem{{Kind: Overlap, A: "c", B: "out"}},
		},
		"a label over a state": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 40, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{5, 5, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{5, 10}}}, {Op: "L", Pts: []Point{{5, 40}}},
				}}}},
			},
			want: []Problem{{Kind: Overlap, A: "a", B: "l"}},
		},
		"a line through a label of another link": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 40, 10, 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &Rect{20, 20, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{20, 10}}}, {Op: "L", Pts: []Point{{20, 40}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{25, 10}}}, {Op: "L", Pts: []Point{{25, 40}}},
				}}}},
			},
			want: []Problem{{Kind: LineThrough, A: "l2", B: "l1"}},
		},
		"a label beside its own line is fine": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{10, 30, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{5, 10}}}, {Op: "L", Pts: []Point{{5, 60}}},
				}}}},
			},
		},
		"a label far from its own line": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{40, 30, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{5, 10}}}, {Op: "L", Pts: []Point{{5, 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l"}},
		},
		"a label nearer another line than its own": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &Rect{12, 30, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{5, 10}}}, {Op: "L", Pts: []Point{{5, 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{25, 10}}}, {Op: "L", Pts: []Point{{25, 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l1", B: "l2"}},
		},
		"a label nearer two other lines than its own, the nearest of them": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &Rect{12, 30, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{5, 10}}}, {Op: "L", Pts: []Point{{5, 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{27, 10}}}, {Op: "L", Pts: []Point{{27, 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l3", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{24, 10}}}, {Op: "L", Pts: []Point{{24, 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l1", B: "l3"}},
		},
		"a label as near two other lines, the first of them by ID": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &Rect{12, 30, 10, 10}, Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{5, 10}}}, {Op: "L", Pts: []Point{{5, 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l3", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{25, 10}}}, {Op: "L", Pts: []Point{{25, 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{25, 10}}}, {Op: "L", Pts: []Point{{25, 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l1", B: "l2"}},
		},
		"a short line of a label on the left of its line, far from it": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{20, 20, 40, 20}, Shapes: []Shape{
					{Kind: "path", D: []Seg{{Op: "M", Pts: []Point{{65, 10}}}, {Op: "L", Pts: []Point{{65, 60}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
			want: []Problem{{Kind: LabelAway, A: "l"}},
		},
		"a label right of its line, its lines starting at it, is fine": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{20, 20, 40, 20}, Shapes: []Shape{
					{Kind: "path", D: []Seg{{Op: "M", Pts: []Point{{15, 10}}}, {Op: "L", Pts: []Point{{15, 60}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
		},
		"a label above its line, its lines stacked, is fine": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{80, 0, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{20, 20, 40, 20}, Shapes: []Shape{
					{Kind: "path", D: []Seg{{Op: "M", Pts: []Point{{10, 45}}}, {Op: "L", Pts: []Point{{80, 45}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
		},
		"a label below its line, nearest it at its corner, is fine": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{80, 80, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{20, 20, 40, 20}, Shapes: []Shape{
					{Kind: "path", D: []Seg{{Op: "M", Pts: []Point{{80, 15}}}, {Op: "L", Pts: []Point{{20, 15}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
		},
		"a centred line of a label is fine": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 60, 10, 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &Rect{20, 20, 40, 20}, Shapes: []Shape{
					{Kind: "path", D: []Seg{{Op: "M", Pts: []Point{{65, 10}}}, {Op: "L", Pts: []Point{{65, 60}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 35, Y: 40, W: 10},
				}},
			},
		},
		"a thing outside the drawing": {
			groups: []Group{entity("a", "a", Rect{95, 0, 10, 10})},
			want:   []Problem{{Kind: OutOfBounds, A: "a"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := Check(Doc{Width: 100, Height: 100, Groups: tt.groups})
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Check() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
