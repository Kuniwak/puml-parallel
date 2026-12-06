package svg

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func TestRenderByWritesEachShape(t *testing.T) {
	// Setup
	doc := layout.Doc{
		Kind: layout.DocKind, Version: layout.DocVersion, Width: 120.5, Height: 80,
		Font: layout.Font{Family: "Helvetica, 'A&B'", Mono: "Menlo", Size: 13},
		Groups: []layout.Group{
			{Class: svgclass.Entity, ID: "ent0001", Name: "a<b", Line: 3, Box: layout.Rect{X: 1, Y: 2, W: 30, H: 20}, Shapes: []layout.Shape{
				{Kind: "rect", X: 1, Y: 2, W: 30, H: 20, R: 10, Part: layout.PartBody},
				{Kind: "text", X: 5, Y: 15, W: 20.25, Size: 14, Spans: []layout.TextSpan{
					{Text: "x & y"},
					{Text: "  b", Bold: true, Italic: true, Color: "#888"},
					{Text: "m", Mono: true, Underline: true, Strike: true, Size: 9},
				}},
			}},
			{Class: svgclass.Start, ID: "ent0002", Name: ".start.", Shapes: []layout.Shape{
				{Kind: "ellipse", CX: 9, CY: 9, RX: 9, RY: 9, Part: layout.PartDot},
			}},
			{Class: svgclass.Link, ID: "lnk0001", From: "ent0002", To: "ent0001", Line: 5, Shapes: []layout.Shape{
				{Kind: "path", D: []layout.Seg{
					{Op: "M", Pts: []layout.Point{{X: 0, Y: -1.5}}},
					{Op: "C", Pts: []layout.Point{{X: 1, Y: 2}, {X: 3, Y: 4}, {X: 5, Y: 6}}},
					{Op: "L", Pts: []layout.Point{{X: 7, Y: 8}}},
				}, Part: layout.PartLine},
				{Kind: "polygon", Points: []layout.Point{{X: 1, Y: 2}, {X: 3, Y: 4}, {X: 5, Y: 6}}, Part: layout.PartHead},
			}},
			{Class: svgclass.Note, ID: "not0001", Shapes: []layout.Shape{
				{Kind: "line", X1: 1, Y1: 2, X2: 3, Y2: 4, Part: layout.PartConnector},
			}},
		},
	}
	want := `<svg xmlns="http://www.w3.org/2000/svg" width="120.5" height="80" viewBox="0 0 120.5 80" font-family="Helvetica, &apos;A&amp;B&apos;" font-size="13">
<g class="entity" id="ent0001" data-qualified-name="a&lt;b" data-source-line="2">
<rect x="1" y="2" width="30" height="20" rx="10" ry="10" fill="#F1F1F1" stroke="#181818" stroke-width="0.5"/>
<text x="5" y="15" font-size="14" textLength="20.25" lengthAdjust="spacing" xml:space="preserve"><tspan>x &amp; y</tspan><tspan font-weight="bold" font-style="italic" fill="#888">  b</tspan><tspan font-family="Menlo" text-decoration="underline line-through" font-size="9">m</tspan></text>
</g>
<g class="start_entity" id="ent0002" data-qualified-name=".start.">
<ellipse cx="9" cy="9" rx="9" ry="9" fill="#181818"/>
</g>
<g class="link" id="lnk0001" data-entity-1="ent0002" data-entity-2="ent0001" data-source-line="4">
<path d="M0 -1.5C1 2 3 4 5 6L7 8" fill="none" stroke="#181818" stroke-width="1"/>
<polygon points="1,2 3,4 5,6" fill="#181818" stroke="#181818" stroke-width="1"/>
</g>
<g class="note" id="not0001">
<line x1="1" y1="2" x2="3" y2="4" fill="none" stroke="#181818" stroke-width="0.5" stroke-dasharray="4 3"/>
</g>
</svg>
`

	// Execute
	got := renderByNode(t, doc)

	// Assert
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("render.ts mismatch (-want +got):\n%s", diff)
	}
}
