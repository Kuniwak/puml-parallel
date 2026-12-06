package layout

import (
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
)

// The text is measured by the widths of Helvetica (Arial has the same),
// which a page draws it in, and a wide character, which it falls back to a
// CJK font for, as an em. A renderer fits each line into the width measured
// here, so a line that is drawn a little wider or narrower still keeps to
// its box.
const (
	// FontFamily and MonoFamily are the families a renderer draws the text
	// in.
	FontFamily = "Helvetica, Arial, 'Hiragino Sans', 'Noto Sans CJK JP', sans-serif"
	MonoFamily = "Menlo, Consolas, 'Courier New', monospace"
	// boldFactor is how much wider bold text is.
	boldFactor = 1.1
	// lineSpacing is the height of a line, in ems of its largest span.
	lineSpacing = 1.3
	// ascent is how far below the top of a line its baseline is, in ems of
	// its largest span.
	ascent = 1.0
)

// helvetica is the advance of each printable ASCII character, from the
// space, in thousandths of an em.
var helvetica = [...]int{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, // space to /
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, // 0 to ?
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, // @ to O
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, // P to _
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, // ` to o
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584, // p to ~
}

// wide tells whether r is drawn an em wide: East Asian wide and fullwidth
// characters.
func wide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F, r >= 0x2E80 && r <= 0xA4CF, r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF, r >= 0xFE30 && r <= 0xFE4F, r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6, r >= 0x20000 && r <= 0x3FFFD:
		return true
	}
	return false
}

// advance is the width of r in ems.
func advance(r rune, mono bool) float64 {
	switch {
	case wide(r):
		return 1
	case mono:
		return 0.6
	case r >= 0x20 && r <= 0x7E:
		return float64(helvetica[r-0x20]) / 1000
	case r >= 0x2000 && r <= 0x2BFF:
		// Arrows, mathematical operators and the like, drawn from a
		// symbol font.
		return 0.8
	}
	return 0.556
}

// textWidth is the width of s drawn at size.
func textWidth(s string, size float64, bold, mono bool) float64 {
	w := 0.0
	for _, r := range s {
		w += advance(r, mono)
	}
	w *= size
	if bold && !mono {
		w *= boldFactor
	}
	return w
}

// block is a text measured: its width and height, and its lines.
type block struct {
	w, h, size float64
	lines      []blockLine
}

type blockLine struct {
	align creole.Align
	w, h  float64
	// size is the size of the largest span of the line.
	size  float64
	spans []TextSpan
}

// measure measures lines drawn at size, each span in base and its own
// style.
func measure(lines []creole.Line, size float64, base creole.Style) block {
	b := block{size: size}
	for _, l := range lines {
		bl := blockLine{align: l.Align, size: size}
		for _, sp := range l.Spans {
			st := merge(base, sp.Style)
			spanSize := size
			if st.Size > 0 {
				spanSize = st.Size
			}
			bl.size = max(bl.size, spanSize)
			bl.w += textWidth(sp.Text, spanSize, st.Bold, st.Mono)
			bl.spans = append(bl.spans, TextSpan{
				Text: sp.Text, Bold: st.Bold, Italic: st.Italic, Underline: st.Underline,
				Strike: st.Strike, Wave: st.Wave, Mono: st.Mono, Color: st.Color, Size: st.Size,
			})
		}
		bl.h = bl.size * lineSpacing
		b.w = max(b.w, bl.w)
		b.h += bl.h
		b.lines = append(b.lines, bl)
	}
	return b
}

// measureText measures the Creole text s drawn at size in base.
func measureText(s string, size float64, base creole.Style) block {
	return measure(creole.Parse(s), size, base)
}

// merge is s over base.
func merge(base, s creole.Style) creole.Style {
	out := base
	out.Bold = base.Bold || s.Bold
	out.Italic = base.Italic || s.Italic
	out.Underline = base.Underline || s.Underline
	out.Strike = base.Strike || s.Strike
	out.Wave = base.Wave || s.Wave
	out.Mono = base.Mono || s.Mono
	if s.Color != "" {
		out.Color = s.Color
	}
	if s.Back != "" {
		out.Back = s.Back
	}
	if s.Size > 0 {
		out.Size = s.Size
	}
	return out
}

// place is the text shapes of b drawn in the box of width w whose top left
// is x, y, each line aligned in it. An empty line draws nothing.
func (b block) place(x, y, w float64) []Shape {
	var out []Shape
	top := y
	for _, l := range b.lines {
		if len(l.spans) > 0 {
			lx := x
			switch l.align {
			case creole.Right:
				lx = x + w - l.w
			case creole.Center:
				lx = x + (w-l.w)/2
			}
			out = append(out, Shape{Kind: "text", X: lx, Y: top + l.size*ascent, W: l.w, Size: b.size, Spans: l.spans})
		}
		top += l.h
	}
	return out
}
