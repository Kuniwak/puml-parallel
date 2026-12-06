package layout

import (
	"encoding/json"
	"fmt"
)

// Doc is a drawing laid out: what it draws, each thing in a group with the
// shapes that draw it, at the place the layout gives it. A renderer writes
// the shapes as they are, so that laying out, which is slow, is done once
// and drawing, which is not, wherever the drawing is shown.
//
// The groups are what a reader of the drawing points at: an entity is a
// state, a cluster a composite state, a start_entity or an end_entity the
// pseudo-state [*], a link an edge, a note a note and a title the title.
// An entity and a link carry what PlantUML marks its own with, so that a
// page that reads PlantUML's SVG reads this too.
type Doc struct {
	Kind    string  `json:"kind"`
	Version int     `json:"version"`
	Width   float64 `json:"width"`
	Height  float64 `json:"height"`
	Font    Font    `json:"font"`
	Groups  []Group `json:"groups"`
}

const (
	// DocKind is the Kind of a Doc.
	DocKind = "puml-layout"
	// DocVersion is the Version of the Doc this package writes.
	DocVersion = 1
)

// ReadDoc is the Doc raw holds, as pumllayout writes it; JSON of another
// kind or another version is refused, as pumllayoutsvg refuses it.
func ReadDoc(raw []byte) (*Doc, error) {
	var doc Doc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("the input is no JSON pumllayout writes: %v", err)
	}
	if doc.Kind != DocKind {
		return nil, fmt.Errorf("the input is of the kind %q, not %q", doc.Kind, DocKind)
	}
	if doc.Version != DocVersion {
		return nil, fmt.Errorf("the input is of version %d, and this pumllayoutsvg reads version %d", doc.Version, DocVersion)
	}
	return &doc, nil
}

// Font is the font the layout measured the text by: the family of the
// text, the family of its monospaced spans, and the size of a span of no
// size.
type Font struct {
	Family string  `json:"family"`
	Mono   string  `json:"mono"`
	Size   float64 `json:"size"`
}

// Group is a thing drawn: its class, its ID, unique in the drawing, what it
// is of the diagram, its box and its shapes in the order drawn.
type Group struct {
	Class string `json:"class"`
	ID    string `json:"id"`
	// Name is the qualified name of an entity or a cluster.
	Name string `json:"name,omitempty"`
	// From and To are the IDs of the groups at the ends of a link.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// File and Line are where the thing is written: the file, "" for the
	// diagram itself, and the 1-based line.
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
	Box  Rect   `json:"box"`
	// Label is the box of the label of a link, if it has one.
	Label  *Rect   `json:"label,omitempty"`
	Shapes []Shape `json:"shapes"`
}

// Rect is a box.
type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// Shape is a shape drawn, one of:
//
//   - rect: X, Y, W, H, rounded by R;
//   - ellipse: centred at CX, CY, of the radii RX, RY;
//   - line: from X1, Y1 to X2, Y2;
//   - path: the segments D;
//   - polygon: the Points;
//   - text: a line of Spans whose baseline starts at X, Y, fitted into the
//     width W, of the size Size unless a span says otherwise.
//
// Fill, Stroke, StrokeWidth and Dash are how it is painted: "" fills or
// strokes nothing, and Dash is an SVG dash array.
type Shape struct {
	Kind        string     `json:"kind"`
	X           float64    `json:"x,omitempty"`
	Y           float64    `json:"y,omitempty"`
	W           float64    `json:"w,omitempty"`
	H           float64    `json:"h,omitempty"`
	R           float64    `json:"r,omitempty"`
	CX          float64    `json:"cx,omitempty"`
	CY          float64    `json:"cy,omitempty"`
	RX          float64    `json:"rx,omitempty"`
	RY          float64    `json:"ry,omitempty"`
	X1          float64    `json:"x1,omitempty"`
	Y1          float64    `json:"y1,omitempty"`
	X2          float64    `json:"x2,omitempty"`
	Y2          float64    `json:"y2,omitempty"`
	D           []Seg      `json:"d,omitempty"`
	Points      []Point    `json:"points,omitempty"`
	Size        float64    `json:"size,omitempty"`
	Spans       []TextSpan `json:"spans,omitempty"`
	Fill        string     `json:"fill,omitempty"`
	Stroke      string     `json:"stroke,omitempty"`
	StrokeWidth float64    `json:"strokeWidth,omitempty"`
	Dash        string     `json:"dash,omitempty"`
}

// Point is a point.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Seg is a segment of a path: M moves to its one point, L draws a line to
// it, and C draws a cubic Bézier curve through its two control points to
// its third.
type Seg struct {
	Op  string  `json:"op"`
	Pts []Point `json:"pts"`
}

// TextSpan is a run of text in one style: bold, italic, underlined, struck
// through, monospaced, in Color ("" for the colour of the text) and of Size
// (0 for the size of its text).
type TextSpan struct {
	Text      string  `json:"text"`
	Bold      bool    `json:"bold,omitempty"`
	Italic    bool    `json:"italic,omitempty"`
	Underline bool    `json:"underline,omitempty"`
	Strike    bool    `json:"strike,omitempty"`
	Wave      bool    `json:"wave,omitempty"`
	Mono      bool    `json:"mono,omitempty"`
	Color     string  `json:"color,omitempty"`
	Size      float64 `json:"size,omitempty"`
}
