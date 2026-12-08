package layoutcheck

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func TestCheck(t *testing.T) {
	entity := func(id, name string, r layout.Rect) layout.Group {
		return layout.Group{Class: svgclass.Entity, ID: id, Name: name, Box: r}
	}
	tests := map[string]struct {
		groups []layout.Group
		want   []Problem
	}{
		"boxes apart are fine": {
			groups: []layout.Group{entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}), entity("b", "b", layout.Rect{X: 20, Y: 0, W: 10, H: 10})},
		},
		"two states one over the other": {
			groups: []layout.Group{entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}), entity("b", "b", layout.Rect{X: 5, Y: 5, W: 10, H: 10})},
			want:   []Problem{{Kind: Overlap, A: "a", B: "b"}},
		},
		"a state inside its composite state is fine, another one is not": {
			groups: []layout.Group{
				{Class: svgclass.Cluster, ID: "c", Name: "c", Box: layout.Rect{X: 0, Y: 0, W: 50, H: 50}},
				entity("in", "c.in", layout.Rect{X: 10, Y: 10, W: 10, H: 10}),
				entity("out", "out", layout.Rect{X: 30, Y: 30, W: 10, H: 10}),
			},
			want: []Problem{{Kind: Overlap, A: "c", B: "out"}},
		},
		"a label over a state": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 40, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 5, Y: 5, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 5, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 5, Y: 40}}},
				}}}},
			},
			want: []Problem{{Kind: Overlap, A: "a", B: "l"}},
		},
		"a line through a label of another link": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 40, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &layout.Rect{X: 20, Y: 20, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 20, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 20, Y: 40}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 25, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 25, Y: 40}}},
				}}}},
			},
			want: []Problem{{Kind: LineThrough, A: "l2", B: "l1"}},
		},
		"a label beside its own line is fine": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 10, Y: 30, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 5, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 5, Y: 60}}},
				}}}},
			},
		},
		"a label far from its own line": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 40, Y: 30, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 5, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 5, Y: 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l"}},
		},
		"a label nearer another line than its own": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &layout.Rect{X: 12, Y: 30, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 5, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 5, Y: 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 25, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 25, Y: 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l1", B: "l2"}},
		},
		"a label nearer two other lines than its own, the nearest of them": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &layout.Rect{X: 12, Y: 30, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 5, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 5, Y: 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 27, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 27, Y: 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l3", From: "a", To: "b", Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 24, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 24, Y: 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l1", B: "l3"}},
		},
		"a label as near two other lines, the first of them by ID": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l1", From: "a", To: "b", Label: &layout.Rect{X: 12, Y: 30, W: 10, H: 10}, Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 5, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 5, Y: 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l3", From: "a", To: "b", Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 25, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 25, Y: 60}}},
				}}}},
				{Class: svgclass.Link, ID: "l2", From: "a", To: "b", Shapes: []layout.Shape{{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 25, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 25, Y: 60}}},
				}}}},
			},
			want: []Problem{{Kind: LabelAway, A: "l1", B: "l2"}},
		},
		"a short line of a label on the left of its line, far from it": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 20, Y: 20, W: 40, H: 20}, Shapes: []layout.Shape{
					{Kind: "path", D: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 65, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 65, Y: 60}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
			want: []Problem{{Kind: LabelAway, A: "l"}},
		},
		"a label right of its line, its lines starting at it, is fine": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 20, Y: 20, W: 40, H: 20}, Shapes: []layout.Shape{
					{Kind: "path", D: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 15, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 15, Y: 60}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
		},
		"a label above its line, its lines stacked, is fine": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 80, Y: 0, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 20, Y: 20, W: 40, H: 20}, Shapes: []layout.Shape{
					{Kind: "path", D: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 10, Y: 45}}}, {Op: "L", Pts: []layout.Point{{X: 80, Y: 45}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
		},
		"a label below its line, nearest it at its corner, is fine": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 80, Y: 80, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 20, Y: 20, W: 40, H: 20}, Shapes: []layout.Shape{
					{Kind: "path", D: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 80, Y: 15}}}, {Op: "L", Pts: []layout.Point{{X: 20, Y: 15}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 20, Y: 40, W: 10},
				}},
			},
		},
		"a centred line of a label is fine": {
			groups: []layout.Group{
				entity("a", "a", layout.Rect{X: 0, Y: 0, W: 10, H: 10}),
				entity("b", "b", layout.Rect{X: 0, Y: 60, W: 10, H: 10}),
				{Class: svgclass.Link, ID: "l", From: "a", To: "b", Label: &layout.Rect{X: 20, Y: 20, W: 40, H: 20}, Shapes: []layout.Shape{
					{Kind: "path", D: []layout.Seg{{Op: "M", Pts: []layout.Point{{X: 65, Y: 10}}}, {Op: "L", Pts: []layout.Point{{X: 65, Y: 60}}}}},
					{Kind: "text", X: 20, Y: 30, W: 40},
					{Kind: "text", X: 35, Y: 40, W: 10},
				}},
			},
		},
		"a thing outside the drawing": {
			groups: []layout.Group{entity("a", "a", layout.Rect{X: 95, Y: 0, W: 10, H: 10})},
			want:   []Problem{{Kind: OutOfBounds, A: "a"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := Check(layout.Doc{Width: 100, Height: 100, Groups: tt.groups})
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Check() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
