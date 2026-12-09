package layout

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
)

// Doc is a drawing laid out: what it draws, each thing in a group with the
// shapes that draw it, at the place the layout gives it. A renderer writes
// the shapes where they are, painting each by the class of its group and
// its part, so that laying out, which is slow, is done once and drawing,
// which is not, wherever the drawing is shown.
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
	// Direction is the way the ranks go, TB or LR, so that what is added
	// to the drawing, edited, goes the same way.
	Direction state.Direction `json:"direction"`
	Font      Font            `json:"font"`
	Groups    []Group         `json:"groups"`
	// Source is the PlantUML the drawing is laid out from, so that the
	// drawing, edited, can be checked against it; nil when it is not told.
	Source *Source `json:"source,omitempty"`
}

// Source is a PlantUML text, the Name it was read by ("" for standard
// input), and what its !include lines read.
type Source struct {
	Name     string     `json:"name,omitempty"`
	Text     string     `json:"text"`
	Includes []Included `json:"includes,omitempty"`
}

// Included is the text an !include read: the Path the !include writes,
// From the Name of the Source or the Included that holds the !include, and
// Name the name the text was read by, in the order read. The includes are
// a list by From and Path, not a map by path as a web page's are, since
// the same path written in two files names two files when it is relative.
type Included struct {
	From string `json:"from"`
	Path string `json:"path"`
	Name string `json:"name"`
	Text string `json:"text"`
}

// Includer reads each !include of the source as it was read when the
// drawing was laid out, so that the source reads again without the files.
func (s Source) Includer() state.Includer {
	return func(from, path string) (string, []byte, error) {
		for _, in := range s.Includes {
			if in.From == from && in.Path == path {
				return in.Name, []byte(in.Text), nil
			}
		}
		return "", nil, fmt.Errorf("the source of the drawing holds no !include %q in %q", path, from)
	}
}

const (
	// DocKind is the Kind of a Doc.
	DocKind = "puml-layout"
	// DocVersion is the Version of the Doc this package writes.
	DocVersion = 2
)

// ReadDoc is the Doc raw holds, as pumllayout writes it; JSON of another
// kind or another version is refused, and so is a path of no segment, or
// one a segment of which is not as Seg says, so that what reads the Doc
// need not check its paths again.
func ReadDoc(source io.Reader) (*Doc, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("layout.ReadDoc: %w", err)
	}
	var doc Doc
	if err := json.Unmarshal(raw, &doc); err != nil {
		// Not wrapped: a tool shows the deepest error of a chain, and this
		// sentence is the one to show.
		return nil, fmt.Errorf("the input is no JSON pumllayout writes: %v", err)
	}
	if doc.Kind != DocKind {
		return nil, fmt.Errorf("the input is of the kind %q, not %q", doc.Kind, DocKind)
	}
	if doc.Version != DocVersion {
		return nil, fmt.Errorf("the input is of version %d, and this package reads version %d", doc.Version, DocVersion)
	}
	if err := CheckPaths(doc.Groups); err != nil {
		return nil, err
	}
	return &doc, nil
}

// CheckPaths is an error naming the first path of groups not as Seg says
// (CheckPath), and where it is: the index and ID of its group and its index
// among the group's shapes.
func CheckPaths(groups []Group) error {
	for i, g := range groups {
		for j, sh := range g.Shapes {
			if sh.Kind != "path" {
				continue
			}
			if err := CheckPath(sh.D); err != nil {
				return fmt.Errorf("groups[%d] (%s) shapes[%d] %v", i, g.ID, j, err)
			}
		}
	}
	return nil
}

// segPoints are the number of points of a segment of each op (Seg).
var segPoints = map[string]int{"M": 1, "L": 1, "C": 3}

// CheckPath is an error naming the first segment of d that is not as Seg
// says, or d itself when it has no segment or does not start by moving to
// a point.
func CheckPath(d []Seg) error {
	if len(d) == 0 {
		return errors.New("d: a path of no segment")
	}
	if d[0].Op != "M" {
		return fmt.Errorf("d[0]: a path starts with the segment %q, not \"M\"", d[0].Op)
	}
	for k, s := range d {
		n, ok := segPoints[s.Op]
		if !ok {
			return fmt.Errorf("d[%d]: the segment %q is none of \"M\", \"L\" and \"C\"", k, s.Op)
		}
		if len(s.Pts) != n {
			return fmt.Errorf("d[%d]: the segment %q has %d point(s), not %d", k, s.Op, len(s.Pts), n)
		}
	}
	return nil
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
	// File and Line are where the thing is written: the name the file was
	// read by, the Name of the Source for the diagram itself, and the
	// 1-based line.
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
// Part is what of its group a shape other than text draws, by which a
// renderer paints it:
//
//   - entity, cluster: the body, and the rule under the name;
//   - start_entity: the dot; end_entity: the ring and the dot;
//   - link: the line and its head;
//   - note: the body, its fold and the connector to what it is of.
type Shape struct {
	Kind   string     `json:"kind"`
	X      float64    `json:"x,omitempty"`
	Y      float64    `json:"y,omitempty"`
	W      float64    `json:"w,omitempty"`
	H      float64    `json:"h,omitempty"`
	R      float64    `json:"r,omitempty"`
	CX     float64    `json:"cx,omitempty"`
	CY     float64    `json:"cy,omitempty"`
	RX     float64    `json:"rx,omitempty"`
	RY     float64    `json:"ry,omitempty"`
	X1     float64    `json:"x1,omitempty"`
	Y1     float64    `json:"y1,omitempty"`
	X2     float64    `json:"x2,omitempty"`
	Y2     float64    `json:"y2,omitempty"`
	D      []Seg      `json:"d,omitempty"`
	Points []Point    `json:"points,omitempty"`
	Size   float64    `json:"size,omitempty"`
	Spans  []TextSpan `json:"spans,omitempty"`
	Part   string     `json:"part,omitempty"`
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

// IsState says whether g draws a state: a state, a composite state or a
// pseudo-state.
func (g Group) IsState() bool {
	switch g.Class {
	case svgclass.Entity, svgclass.Cluster, svgclass.Start, svgclass.End:
		return true
	}
	return false
}

// GroupByID is the group of d of the ID id; false when d has none.
func (d Doc) GroupByID(id string) (Group, bool) {
	for _, g := range d.Groups {
		if g.ID == id {
			return g, true
		}
	}
	return Group{}, false
}

// StateByName is the state, composite state or pseudo-state of d of the
// qualified name name; false when d draws none.
func (d Doc) StateByName(name string) (Group, bool) {
	for _, g := range d.Groups {
		if g.IsState() && g.Name == name {
			return g, true
		}
	}
	return Group{}, false
}

// GroupsOf are the groups of d of the class class, in the order drawn.
func (d Doc) GroupsOf(class string) []Group {
	var out []Group
	for _, g := range d.Groups {
		if g.Class == class {
			out = append(out, g)
		}
	}
	return out
}

// Names are the qualified names of the groups of d that have one, by ID.
func (d Doc) Names() map[string]string {
	out := map[string]string{}
	for _, g := range d.Groups {
		if g.Name != "" {
			out[g.ID] = g.Name
		}
	}
	return out
}

// Text is the text g writes, a line to each of its texts: the label of a
// link.
func (g Group) Text() string {
	var lines []string
	for _, s := range g.Shapes {
		if s.Kind != "text" {
			continue
		}
		var sb strings.Builder
		for _, sp := range s.Spans {
			sb.WriteString(sp.Text)
		}
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
}

// Sorted is d with its groups in the order Layout writes them, each class
// in the order the groups were: the composite states first, then the
// states, the links, the notes, the title, and last a group of a class no
// drawing has.
func (d Doc) Sorted() Doc {
	groups := slices.Clone(d.Groups)
	slices.SortStableFunc(groups, func(a, b Group) int { return classRank(a.Class) - classRank(b.Class) })
	d.Groups = groups
	return d
}

// classRank is the place of the groups of class in a drawing (Sorted).
func classRank(class string) int {
	switch class {
	case svgclass.Cluster:
		return 0
	case svgclass.Entity, svgclass.Start, svgclass.End:
		return 1
	case svgclass.Link:
		return 2
	case svgclass.Note:
		return 3
	case svgclass.Title:
		return 4
	}
	return 5
}

// The parts of a shape a renderer paints by, with the class of its group
// (render.ts PAINTS and its type Part name the same).
const (
	// PartBody is the box of a state, a composite state or a note.
	PartBody = "body"
	// PartRule is the line under the name of a state.
	PartRule = "rule"
	// PartDot is the dot of a pseudo-state.
	PartDot = "dot"
	// PartRing is the ring around the dot of an end.
	PartRing = "ring"
	// PartLine is the line of a link.
	PartLine = "line"
	// PartHead is the arrowhead of a link.
	PartHead = "head"
	// PartFold is the folded corner of a note.
	PartFold = "fold"
	// PartConnector is the dashed line from a note to what it is on.
	PartConnector = "connector"
)
