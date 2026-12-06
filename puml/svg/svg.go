// Package svg writes a laid-out drawing (layout.Doc) as SVG.
//
// It writes each group and shape as it is, so that it is short, and so that
// render.ts, which writes a drawing in a web page, writes the same SVG to
// the byte: a change to one is a change to the other, and the tests of
// render.ts compare the two.
//
// An entity and a link carry what PlantUML marks its own with
// (data-qualified-name, data-entity-1, data-entity-2 and data-source-line,
// 0-based), so a page that reads PlantUML's SVG reads this too.
package svg

import (
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
)

// Render is doc written as SVG.
func Render(doc layout.Doc) string {
	var sb strings.Builder
	w, h := num(doc.Width), num(doc.Height)
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="` + w + `" height="` + h + `" viewBox="0 0 ` + w + " " + h +
		`" font-family="` + esc(doc.Font.Family) + `" font-size="` + num(doc.Font.Size) + `">` + "\n")
	for _, g := range doc.Groups {
		sb.WriteString(`<g class="` + esc(g.Class) + `" id="` + esc(g.ID) + `"`)
		if g.Name != "" {
			sb.WriteString(` data-qualified-name="` + esc(g.Name) + `"`)
		}
		if g.From != "" || g.To != "" {
			sb.WriteString(` data-entity-1="` + esc(g.From) + `" data-entity-2="` + esc(g.To) + `"`)
		}
		if g.Line > 0 {
			sb.WriteString(` data-source-line="` + strconv.Itoa(g.Line-1) + `"`)
		}
		sb.WriteString(">\n")
		for _, s := range g.Shapes {
			sb.WriteString(shape(s, doc.Font))
			sb.WriteString("\n")
		}
		sb.WriteString("</g>\n")
	}
	sb.WriteString("</svg>\n")
	return sb.String()
}

func shape(s layout.Shape, font layout.Font) string {
	switch s.Kind {
	case "rect":
		r := ""
		if s.R > 0 {
			r = ` rx="` + num(s.R) + `" ry="` + num(s.R) + `"`
		}
		return `<rect x="` + num(s.X) + `" y="` + num(s.Y) + `" width="` + num(s.W) + `" height="` + num(s.H) + `"` + r + paint(s) + "/>"
	case "ellipse":
		return `<ellipse cx="` + num(s.CX) + `" cy="` + num(s.CY) + `" rx="` + num(s.RX) + `" ry="` + num(s.RY) + `"` + paint(s) + "/>"
	case "line":
		return `<line x1="` + num(s.X1) + `" y1="` + num(s.Y1) + `" x2="` + num(s.X2) + `" y2="` + num(s.Y2) + `"` + paint(s) + "/>"
	case "path":
		var d strings.Builder
		for _, seg := range s.D {
			d.WriteString(seg.Op)
			for i, p := range seg.Pts {
				if i > 0 {
					d.WriteString(" ")
				}
				d.WriteString(num(p.X) + " " + num(p.Y))
			}
		}
		return `<path d="` + d.String() + `"` + paint(s) + "/>"
	case "polygon":
		pts := make([]string, len(s.Points))
		for i, p := range s.Points {
			pts[i] = num(p.X) + "," + num(p.Y)
		}
		return `<polygon points="` + strings.Join(pts, " ") + `"` + paint(s) + "/>"
	case "text":
		return text(s, font)
	}
	return ""
}

// paint is how s is filled and stroked: a path or a line is filled with
// nothing unless it says otherwise.
func paint(s layout.Shape) string {
	var sb strings.Builder
	switch {
	case s.Fill != "":
		sb.WriteString(` fill="` + esc(s.Fill) + `"`)
	case s.Kind == "path" || s.Kind == "line":
		sb.WriteString(` fill="none"`)
	}
	if s.Stroke != "" {
		sb.WriteString(` stroke="` + esc(s.Stroke) + `" stroke-width="` + num(s.StrokeWidth) + `"`)
	}
	if s.Dash != "" {
		sb.WriteString(` stroke-dasharray="` + esc(s.Dash) + `"`)
	}
	return sb.String()
}

// text writes a line of text fitted into its width, so that it keeps to
// the box the layout measured for it in whatever font it is drawn.
func text(s layout.Shape, font layout.Font) string {
	var sb strings.Builder
	sb.WriteString(`<text x="` + num(s.X) + `" y="` + num(s.Y) + `" font-size="` + num(s.Size) + `"`)
	if s.W > 0 {
		sb.WriteString(` textLength="` + num(s.W) + `" lengthAdjust="spacing"`)
	}
	sb.WriteString(` xml:space="preserve">`)
	for _, sp := range s.Spans {
		sb.WriteString("<tspan")
		if sp.Bold {
			sb.WriteString(` font-weight="bold"`)
		}
		if sp.Italic {
			sb.WriteString(` font-style="italic"`)
		}
		if sp.Mono {
			sb.WriteString(` font-family="` + esc(font.Mono) + `"`)
		}
		var deco []string
		switch {
		case sp.Wave:
			deco = append(deco, "wavy underline")
		case sp.Underline:
			deco = append(deco, "underline")
		}
		if sp.Strike {
			deco = append(deco, "line-through")
		}
		if len(deco) > 0 {
			sb.WriteString(` text-decoration="` + strings.Join(deco, " ") + `"`)
		}
		if sp.Color != "" {
			sb.WriteString(` fill="` + esc(sp.Color) + `"`)
		}
		if sp.Size > 0 {
			sb.WriteString(` font-size="` + num(sp.Size) + `"`)
		}
		sb.WriteString(">" + esc(sp.Text) + "</tspan>")
	}
	sb.WriteString("</text>")
	return sb.String()
}

// num is v as JavaScript's String writes it, for the numbers of a layout:
// rounded to hundredths, never -0 and never in an exponent.
func num(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")

func esc(s string) string { return escaper.Replace(s) }
