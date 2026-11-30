package layout

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCheck(t *testing.T) {
	entity := func(id, name string, r Rect) Group { return Group{Class: "entity", ID: id, Name: name, Box: r} }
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
				{Class: "cluster", ID: "c", Name: "c", Box: Rect{0, 0, 50, 50}},
				entity("in", "c.in", Rect{10, 10, 10, 10}),
				entity("out", "out", Rect{30, 30, 10, 10}),
			},
			want: []Problem{{Kind: Overlap, A: "c", B: "out"}},
		},
		"a label over a state": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 40, 10, 10}),
				{Class: "link", ID: "l", From: "a", To: "b", Label: &Rect{5, 5, 10, 10}},
			},
			want: []Problem{{Kind: Overlap, A: "a", B: "l"}},
		},
		"a line through a label of another link": {
			groups: []Group{
				entity("a", "a", Rect{0, 0, 10, 10}),
				entity("b", "b", Rect{0, 40, 10, 10}),
				{Class: "link", ID: "l1", From: "a", To: "b", Label: &Rect{20, 20, 10, 10}},
				{Class: "link", ID: "l2", From: "a", To: "b", Shapes: []Shape{{Kind: "path", D: []Seg{
					{Op: "M", Pts: []Point{{25, 10}}}, {Op: "L", Pts: []Point{{25, 40}}},
				}}}},
			},
			want: []Problem{{Kind: LineThrough, A: "l2", B: "l1"}},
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
