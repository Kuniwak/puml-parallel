package layout

import (
	"math"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/puml/creole"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestTextWidth(t *testing.T) {
	tests := map[string]struct {
		text       string
		size       float64
		bold, mono bool
		want       float64
	}{
		"ASCII by Helvetica's widths":                       {text: "Wi", size: 10, want: 9.44 + 2.22},
		"a wide character is an em":                         {text: "あ字", size: 10, want: 20},
		"bold is wider":                                     {text: "a", size: 10, bold: true, want: 5.56 * boldFactor},
		"monospace is 0.6 em a character, a wide one an em": {text: "ab字", size: 10, mono: true, want: 6 + 6 + 10},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := textWidth(tt.text, tt.size, tt.bold, tt.mono); !near(got, tt.want) {
				t.Errorf("textWidth(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestMeasureBlock(t *testing.T) {
	lines := creole.Parse(`<size:20>A</size>\lab\l`)
	b := measure(lines, 10, creole.Style{})
	if len(b.lines) != 2 {
		t.Fatalf("want 2 lines, got %d", len(b.lines))
	}
	if !near(b.lines[0].h, 20*lineSpacing) || !near(b.lines[1].h, 10*lineSpacing) {
		t.Errorf("a line is as high as its largest span: %v, %v", b.lines[0].h, b.lines[1].h)
	}
	if !near(b.h, 30*lineSpacing) {
		t.Errorf("the block is as high as its lines: %v", b.h)
	}
	if !near(b.w, 13.34) {
		t.Errorf("the block is as wide as its widest line: %v", b.w)
	}
}

func TestPlaceBlockAlignsItsLines(t *testing.T) {
	b := measure(creole.Parse(`ab\lab\rab`), 10, creole.Style{})
	shapes := b.place(100, 0, 40)
	var xs []float64
	for _, s := range shapes {
		xs = append(xs, s.X)
		if s.Size != 10 {
			t.Errorf("a line is drawn at the size of its block, got %v", s.Size)
		}
	}
	want := []float64{100, 100 + 40 - 11.12, 100 + (40-11.12)/2}
	for i := range want {
		if !near(xs[i], want[i]) {
			t.Errorf("line %d at %v, want %v", i, xs[i], want[i])
		}
	}
}
