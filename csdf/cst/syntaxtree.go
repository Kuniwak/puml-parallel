// Package cst is the concrete syntax tree of a CSDF diagram (docs/SYNTAX.md,
// docs/PROMOTION.md): what csdf.Parse reads, every element of the source in
// the order it is written, each with the position it starts at, and nothing
// of its meaning. A plain diagram and a global one read alike; csdf.Plain is
// the plain diagram a tree says. Whitespace is not kept.
package cst

import (
	"encoding/json"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// SyntaxTreeKind and SyntaxTreeVersion name the JSON of a SyntaxTree,
// apart from core.DiagramDoc's. Version 5 added the name_pos and end_line
// of a state_var; version 6 the reads node of a CSDF-HINT-READS line.
const (
	SyntaxTreeKind    = "csdf-syntax-tree"
	SyntaxTreeVersion = 6
)

// Pos is a position in the source: its 1-based line, and its 1-based column
// counted in Unicode code points.
type Pos struct {
	Line int `json:"line"`
	Col  int `json:"col"`
}

// SyntaxTree is a diagram as written, from @startuml to @enduml.
type SyntaxTree struct {
	Pos
	// Path is the path of the file the source was read from, "" when it is
	// not known, such as for standard input.
	Path string
	// Name is the rest of the @startuml line, as written.
	Name string
	Body []Element
}

// Element is an element of the body of a diagram or of a state block, or a
// line of a note: one of the *...Syntax types of this file. It is a sealed
// sum type, a deliberate exception to preferring function types over
// one-method interfaces: no function type could tell the cases apart, and
// no package outside this one adds a case.
type Element interface{ Position() Pos }

// Position is where the element starts.
func (p Pos) Position() Pos { return p }

// CommentSyntax is a comment: a line comment "' text", or a block comment
// "/' text '/" (Block). A comment written inside a line comes after the
// element of that line, by its position.
type CommentSyntax struct {
	Pos
	Text  string
	Block bool
}

// PragmaSyntax is a line of PlantUML's preprocessor, "!name arg", such as
// !include, whose Arg is the path as written, or !define. csdf.Parse does not
// resolve it; an !include resolved (coreio.ResolveIncludes) holds in Tree
// the tree of the file it names, nil until then; no other pragma holds one.
type PragmaSyntax struct {
	Pos
	Name string
	Arg  string
	Tree *SyntaxTree
}

// IgnoreSyntax is a CSDF-IGNORE region: the lines between its markers, as
// written.
type IgnoreSyntax struct {
	Pos
	Lines []string
}

// ObserveSyntax is a CSDF-OBSERVE line: the view Name of States, or, when
// it is no View, the variable Name.
type ObserveSyntax struct {
	Pos
	Name   string
	View   bool
	States []string
}

// LintDisableSyntax is a CSDF-LINT-DISABLE line: the csdflint Rule it
// disables on the edge of the next line, and the Reason, the rest of the
// line as written; either is "" when not written
// (docs/NO_BUILTIN_SYNTAX.md, Lint suppression).
type LintDisableSyntax struct {
	Pos
	Rule   string
	Reason string
}

// Directive is what a directive of one representation (CSDF-POST-MODE,
// CSDF-LANGUAGE, CSDF-INPUTS, CSDF-HINT-UNCHANGED, CSDF-HINT-COPIES,
// CSDF-HINT-READS)
// holds besides its body: the Representation it names, "" when it names none
// (docs/REPRESENTATIONS.md), and BodyCol, the column its body starts at,
// after the representation.
type Directive struct {
	Representation string
	BodyCol        int
}

// DirectiveOf is d: a directive element answers it by embedding Directive.
func (d Directive) DirectiveOf() Directive { return d }

// DirectiveElement is a directive of one representation.
type DirectiveElement interface {
	Element
	DirectiveOf() Directive
	// Marker is the marker that opens the directive's line.
	Marker() string
}

func (*PostModeSyntax) Marker() string  { return PostModeMarker }
func (*LanguageSyntax) Marker() string  { return LanguageMarker }
func (*InputsSyntax) Marker() string    { return InputsMarker }
func (*UnchangedSyntax) Marker() string { return UnchangedMarker }
func (*CopiesSyntax) Marker() string    { return CopiesMarker }
func (*ReadsSyntax) Marker() string     { return ReadsMarker }

// UnchangedSyntax is a CSDF-HINT-UNCHANGED line: Text, its body as written,
// "<variable>, …" (docs/NEXT_STATE_FUNCTIONS.md).
type UnchangedSyntax struct {
	Pos
	Directive
	Text string
}

// CopiesSyntax is a CSDF-HINT-COPIES line: Text, its body as written,
// "<variable> ← <variable>, …" (docs/NEXT_STATE_FUNCTIONS.md).
type CopiesSyntax struct {
	Pos
	Directive
	Text string
}

// ReadsSyntax is a CSDF-HINT-READS line: Text, its body as written,
// "<key>: $<hole> …, …" (docs/NEXT_STATE_FUNCTIONS.md).
type ReadsSyntax struct {
	Pos
	Directive
	Text string
}

// InputsSyntax is a CSDF-INPUTS line: the input function Function of the
// received fields at Positions, from 1, of the edges on Channel.
type InputsSyntax struct {
	Pos
	Directive
	Channel   string
	Function  string
	Positions []int
}

// PostModeSyntax is a CSDF-POST-MODE line: the post mode Mode a tool
// recorded (docs/NEXT_STATE_FUNCTIONS.md, Two modes).
type PostModeSyntax struct {
	Pos
	Directive
	Mode string
}

// LanguageSyntax is a CSDF-LANGUAGE line: the language Name of the glue
// that rendered the diagram's markers, and the Version of its marker
// spellings (docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF).
type LanguageSyntax struct {
	Pos
	Directive
	Name    string
	Version string
}

// StateSyntax is state "Label" as ID, with its stereotype <<Stereotype>>
// if any, and its block { Body } when Composite.
type StateSyntax struct {
	Pos
	ID         string
	Label      string
	Stereotype string
	Composite  bool
	Body       []Element
}

// StateVarSyntax is "State : Name", or "State : Name ; Type".
type StateVarSyntax struct {
	Pos
	State string
	Name  string
	Type  string
	// NamePos is where Name is written, the label of the line beginning
	// there.
	NamePos Pos
	// EndLine is the line the declaration ends on: its own, unless a block
	// comment in it continues onto later lines.
	EndLine int
}

// ClauseSyntax is a clause as written: its text and its syntax tree.
type ClauseSyntax struct {
	Pos
	Text   string
	Syntax clause.Syntax
}

// EventSyntax is the event of an edge or of a constrain directive.
type EventSyntax struct {
	Pos
	Text    string
	Channel string
	Fields  []FieldSyntax
}

// FieldSyntax is a field of an event: ?Name, received, or !Name, sent.
type FieldSyntax struct {
	Dir  string `json:"dir"`
	Name string `json:"name"`
}

// SegmentSyntax is the clauses of an edge in one representation
// (docs/REPRESENTATIONS.md, Segments): a guard and a post, either nil when
// not written; a start edge's segment holds a post alone, an end edge's a
// guard alone. Pos is where the segment starts: the first segment of an
// edge's its ";", or the end of its event when it writes none; the first of
// a start or an end edge's its clause; a later one's its separator.
type SegmentSyntax struct {
	Pos
	Guard *ClauseSyntax
	Post  *ClauseSyntax
}

// firstGuard is the guard of the first of segments, nil when none.
func firstGuard(segments []SegmentSyntax) *ClauseSyntax {
	if len(segments) == 0 {
		return nil
	}
	return segments[0].Guard
}

// firstPost is the post of the first of segments, nil when none.
func firstPost(segments []SegmentSyntax) *ClauseSyntax {
	if len(segments) == 0 {
		return nil
	}
	return segments[0].Post
}

// Label is what holds segments: an edge of any kind, a sync, a constrain
// or an assume. Name names it, as "edge s --> t" or "constrain put"; Line
// and EndLine are the lines it is written on; HasEvent is whether it has an
// event its segments follow, which a start or an end edge and an assume
// have not. An assume's segments hold no clause.
type Label struct {
	Name     string
	Line     int
	EndLine  int
	Segments []SegmentSyntax
	HasEvent bool
}

// LabelOf is the label of e when e holds segments.
func LabelOf(e Element) (Label, bool) {
	switch e := e.(type) {
	case *StartEdgeSyntax:
		return Label{Name: "edge " + core.Pseudo + " --> " + e.Dst, Line: e.Line, EndLine: e.EndLine, Segments: e.Segments}, true
	case *EdgeSyntax:
		return Label{Name: "edge " + e.Src + " --> " + e.Dst, Line: e.Line, EndLine: e.EndLine, Segments: e.Segments, HasEvent: true}, true
	case *EndEdgeSyntax:
		return Label{Name: "edge " + e.Src + " --> " + core.Pseudo, Line: e.Line, EndLine: e.EndLine, Segments: e.Segments}, true
	case *SyncSyntax:
		return Label{Name: "sync " + e.Event, Line: e.Line, EndLine: e.EndLine, Segments: e.Segments, HasEvent: true}, true
	case *ConstrainSyntax:
		return Label{Name: "constrain " + e.Event.Text, Line: e.Line, EndLine: e.EndLine, Segments: e.Segments, HasEvent: true}, true
	case *AssumeSyntax:
		segments := make([]SegmentSyntax, 0, len(e.Segments))
		for _, t := range e.Segments {
			segments = append(segments, SegmentSyntax{Pos: t.Pos})
		}
		return Label{Name: "assume", Line: e.Line, EndLine: e.EndLine, Segments: segments}, true
	}
	return Label{}, false
}

// StartEdgeSyntax is "[*] --> Dst", and ": Post" if written, a segment per
// representation; Segments is empty when no post is written.
type StartEdgeSyntax struct {
	Pos
	Dst      string
	Segments []SegmentSyntax
	// EndLine is the line the edge ends on: its own, unless a block
	// comment in its label continues onto later lines.
	EndLine int
}

// Post is the post of the first segment, nil when none is written.
func (e *StartEdgeSyntax) Post() *ClauseSyntax { return firstPost(e.Segments) }

// WritesPostSeparator says whether the edge writes the ":" opening its
// post, the post itself written or left empty.
func (e *StartEdgeSyntax) WritesPostSeparator() bool { return e.Post() != nil }

// EdgeSyntax is "Src --> Dst : Event ; Guard ; Post", a segment per
// representation; Segments is empty when neither a guard nor a post is
// written.
type EdgeSyntax struct {
	Pos
	Src      string
	Dst      string
	Event    EventSyntax
	Segments []SegmentSyntax
	// EndLine is the line the edge ends on: its own, unless a block
	// comment in its label continues onto later lines.
	EndLine int
}

// Guard is the guard of the first segment, nil when none is written.
func (e *EdgeSyntax) Guard() *ClauseSyntax { return firstGuard(e.Segments) }

// Post is the post of the first segment, nil when none is written.
func (e *EdgeSyntax) Post() *ClauseSyntax { return firstPost(e.Segments) }

// WritesGuardSeparator says whether the edge writes the ";" opening its
// guard, the guard itself written or left empty.
func (e *EdgeSyntax) WritesGuardSeparator() bool { return e.Guard() != nil }

// WritesPostSeparator says whether the edge writes the second ";", opening
// its post, the post itself written or left empty.
func (e *EdgeSyntax) WritesPostSeparator() bool { return e.Post() != nil }

// EndEdgeSyntax is "Src --> [*]", and ": Guard" if written, a segment per
// representation; Segments is empty when no guard is written.
type EndEdgeSyntax struct {
	Pos
	Src      string
	Segments []SegmentSyntax
	// EndLine is the line the edge ends on: its own, unless a block
	// comment in its label continues onto later lines.
	EndLine int
}

// Guard is the guard of the first segment, nil when none is written.
func (e *EndEdgeSyntax) Guard() *ClauseSyntax { return firstGuard(e.Segments) }

// NoteSyntax is a note: floating, "note as ID", at a side of the diagram,
// "note Side" (Of empty), or anchored, "note Side of Of", and its lines up
// to "end note", blank ones left out, its line comments among them where
// they are written. When its first line but the comments opens a directive
// (assume, channel, sync, constrain), each line is read as a directive or
// prose; otherwise every line is prose.
type NoteSyntax struct {
	Pos
	ID    string
	Side  string
	Of    string
	Lines []Element
}

// NoteKind is how a note is written.
type NoteKind int

const (
	// NoteNamed is a note named by its ID: note as X.
	NoteNamed NoteKind = iota
	// NoteAtDiagramSide is a note at a side of the diagram: note bottom.
	NoteAtDiagramSide
	// NoteOfState is a note on a side of a state: note left of X.
	NoteOfState
)

// Kind is how n is written.
func (n *NoteSyntax) Kind() NoteKind {
	switch {
	case n.Of != "":
		return NoteOfState
	case n.Side != "":
		return NoteAtDiagramSide
	default:
		return NoteNamed
	}
}

// Content gives the lines of the note but its comments, in order: what the
// note says.
func (n *NoteSyntax) Content() []Element {
	var out []Element
	for _, l := range n.Lines {
		if _, ok := l.(*CommentSyntax); !ok {
			out = append(out, l)
		}
	}
	return out
}

// AssumeSyntax is "assume Text", a text per representation, in Segments,
// one at least.
type AssumeSyntax struct {
	Pos
	Segments []TextSegmentSyntax
	// EndLine is the line it ends on: its own, unless a block comment in
	// it continues onto later lines.
	EndLine int
}

// TextSegmentSyntax is the text of an assume in one representation; Pos is
// where it starts: the first's its text, a later one's its separator.
type TextSegmentSyntax struct {
	Pos
	Text string
}

// Text is the text of the first segment.
func (a *AssumeSyntax) Text() string { return a.Segments[0].Text }

// ChannelSyntax is "channel Text": "Name" or "Name : Fields[0].Fields[1]…",
// each field's type as written.
type ChannelSyntax struct {
	Pos
	Text   string
	Name   string
	Fields []string
}

// SyncSyntax is "sync Event : Targets ; Guard", a segment per
// representation, each a guard alone; Segments is empty when no ";" is
// written.
type SyncSyntax struct {
	Pos
	Event    string
	Targets  []SyncTargetSyntax
	Segments []SegmentSyntax
	// EndLine is the line it ends on: its own, unless a block comment in
	// it continues onto later lines.
	EndLine int
}

// Guard is the guard of the first segment, nil when none is written.
func (s *SyncSyntax) Guard() *ClauseSyntax { return firstGuard(s.Segments) }

// SyncTargetSyntax is "Map(ID)" or "Map(ID).Event".
type SyncTargetSyntax struct {
	Map   string `json:"map"`
	ID    string `json:"id"`
	Event string `json:"event,omitempty"`
}

// ConstrainSyntax is "constrain Event ; Guard", a segment per
// representation, each a guard alone; Segments is empty when no ";" is
// written.
type ConstrainSyntax struct {
	Pos
	Event    EventSyntax
	Segments []SegmentSyntax
	// EndLine is the line it ends on: its own, unless a block comment in
	// it continues onto later lines.
	EndLine int
}

// Guard is the guard of the first segment, nil when none is written.
func (c *ConstrainSyntax) Guard() *ClauseSyntax { return firstGuard(c.Segments) }

// ProseSyntax is a line of a note that is no directive.
type ProseSyntax struct {
	Pos
	Text string
}

// MarshalSyntaxTree is t as JSON (docs/SYNTAX.md, "The syntax tree as
// JSON").
func MarshalSyntaxTree(t *SyntaxTree) ([]byte, error) {
	return json.Marshal(struct {
		Kind    string    `json:"kind"`
		Version int       `json:"version"`
		Path    string    `json:"path,omitempty"`
		Name    string    `json:"name"`
		Line    int       `json:"line"`
		Col     int       `json:"col"`
		Body    []Element `json:"body"`
	}{SyntaxTreeKind, SyntaxTreeVersion, t.Path, t.Name, t.Line, t.Col, nonNil(t.Body)})
}

func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}

func (c *CommentSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Text  string `json:"text"`
		Block bool   `json:"block"`
	}{"comment", c.Pos, c.Text, c.Block})
}

func (p *PragmaSyntax) MarshalJSON() ([]byte, error) {
	var tree json.RawMessage
	if p.Tree != nil {
		bs, err := MarshalSyntaxTree(p.Tree)
		if err != nil {
			return nil, err
		}
		tree = bs
	}
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Name string          `json:"name"`
		Arg  string          `json:"arg"`
		Tree json.RawMessage `json:"tree,omitempty"`
	}{"pragma", p.Pos, p.Name, p.Arg, tree})
}

func (i *IgnoreSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Lines []string `json:"lines"`
	}{"ignore", i.Pos, nonNil(i.Lines)})
}

func (o *ObserveSyntax) MarshalJSON() ([]byte, error) {
	var states []string
	if o.View {
		states = nonNil(o.States)
	}
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Name   string   `json:"name"`
		View   bool     `json:"view"`
		States []string `json:"states,omitempty"`
	}{"observe", o.Pos, o.Name, o.View, states})
}

func (l *LintDisableSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Rule   string `json:"rule"`
		Reason string `json:"reason"`
	}{"lint_disable", l.Pos, l.Rule, l.Reason})
}

func (i *InputsSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Representation string `json:"representation"`
		BodyCol        int    `json:"body_col"`
		Channel        string `json:"channel"`
		Function       string `json:"function"`
		Positions      []int  `json:"positions"`
	}{"inputs", i.Pos, i.Representation, i.BodyCol, i.Channel, i.Function, nonNil(i.Positions)})
}

func (m *PostModeSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Representation string `json:"representation"`
		BodyCol        int    `json:"body_col"`
		Mode           string `json:"mode"`
	}{"post_mode", m.Pos, m.Representation, m.BodyCol, m.Mode})
}

func (l *LanguageSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Representation string `json:"representation"`
		BodyCol        int    `json:"body_col"`
		Name           string `json:"name"`
		Version        string `json:"version"`
	}{"language", l.Pos, l.Representation, l.BodyCol, l.Name, l.Version})
}

func (u *UnchangedSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Representation string `json:"representation"`
		BodyCol        int    `json:"body_col"`
		Text           string `json:"text"`
	}{"unchanged", u.Pos, u.Representation, u.BodyCol, u.Text})
}

func (c *CopiesSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Representation string `json:"representation"`
		BodyCol        int    `json:"body_col"`
		Text           string `json:"text"`
	}{"copies", c.Pos, c.Representation, c.BodyCol, c.Text})
}

func (r *ReadsSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Representation string `json:"representation"`
		BodyCol        int    `json:"body_col"`
		Text           string `json:"text"`
	}{"reads", r.Pos, r.Representation, r.BodyCol, r.Text})
}

func (r *RepresentationsSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Names []string `json:"names"`
	}{"representations", r.Pos, nonNil(r.Names)})
}

func (s *StateSyntax) MarshalJSON() ([]byte, error) {
	var body *[]Element
	if s.Composite {
		b := nonNil(s.Body)
		body = &b
	}
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		ID         string     `json:"id"`
		Label      string     `json:"label"`
		Stereotype string     `json:"stereotype,omitempty"`
		Body       *[]Element `json:"body,omitempty"`
	}{"state", s.Pos, s.ID, s.Label, s.Stereotype, body})
}

func (v *StateVarSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		EndLine int    `json:"end_line"`
		State   string `json:"state"`
		Name    string `json:"name"`
		NamePos Pos    `json:"name_pos"`
		Type    string `json:"type,omitempty"`
	}{"state_var", v.Pos, v.EndLine, v.State, v.Name, v.NamePos, v.Type})
}

func (c *ClauseSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Pos
		Text      string               `json:"text"`
		Conjuncts []clause.SynConjunct `json:"conjuncts"`
	}{c.Pos, c.Text, nonNil(c.Syntax.Conjuncts)})
}

func (e EventSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Pos
		Text    string        `json:"text"`
		Channel string        `json:"channel"`
		Fields  []FieldSyntax `json:"fields"`
	}{e.Pos, e.Text, e.Channel, nonNil(e.Fields)})
}

func (e *StartEdgeSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		EndLine  int             `json:"end_line"`
		Dst      string          `json:"dst"`
		Segments []*ClauseSyntax `json:"segments"`
	}{"start_edge", e.Pos, e.EndLine, e.Dst, clausesOf(e.Segments, func(s SegmentSyntax) *ClauseSyntax { return s.Post })})
}

func (e *EdgeSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Src      string          `json:"src"`
		Dst      string          `json:"dst"`
		Event    EventSyntax     `json:"event"`
		Segments []SegmentSyntax `json:"segments"`
		EndLine  int             `json:"end_line"`
	}{"edge", e.Pos, e.Src, e.Dst, e.Event, nonNil(e.Segments), e.EndLine})
}

func (e *EndEdgeSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		EndLine  int             `json:"end_line"`
		Src      string          `json:"src"`
		Segments []*ClauseSyntax `json:"segments"`
	}{"end_edge", e.Pos, e.EndLine, e.Src, clausesOf(e.Segments, func(s SegmentSyntax) *ClauseSyntax { return s.Guard })})
}

func (s SegmentSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Pos
		Guard *ClauseSyntax `json:"guard"`
		Post  *ClauseSyntax `json:"post"`
	}{s.Pos, s.Guard, s.Post})
}

// clausesOf is the clause of each of segments, by clause.
func clausesOf(segments []SegmentSyntax, clause func(SegmentSyntax) *ClauseSyntax) []*ClauseSyntax {
	out := make([]*ClauseSyntax, 0, len(segments))
	for _, s := range segments {
		out = append(out, clause(s))
	}
	return out
}

// textsOf is the text of each of segments.
func textsOf(segments []TextSegmentSyntax) []string {
	out := make([]string, 0, len(segments))
	for _, s := range segments {
		out = append(out, s.Text)
	}
	return out
}

// guardsOf is the guard of each of segments.
func guardsOf(segments []SegmentSyntax) []*ClauseSyntax {
	return clausesOf(segments, func(s SegmentSyntax) *ClauseSyntax { return s.Guard })
}

func (n *NoteSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		ID    string    `json:"id,omitempty"`
		Side  string    `json:"side,omitempty"`
		Of    string    `json:"of,omitempty"`
		Lines []Element `json:"lines"`
	}{"note", n.Pos, n.ID, n.Side, n.Of, nonNil(n.Lines)})
}

func (a *AssumeSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		EndLine  int      `json:"end_line"`
		Segments []string `json:"segments"`
	}{"assume", a.Pos, a.EndLine, textsOf(a.Segments)})
}

func (c *ChannelSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Name   string   `json:"name"`
		Fields []string `json:"fields"`
	}{"channel", c.Pos, c.Name, nonNil(c.Fields)})
}

func (s *SyncSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Event    string             `json:"event"`
		Targets  []SyncTargetSyntax `json:"targets"`
		Segments []*ClauseSyntax    `json:"segments"`
		EndLine  int                `json:"end_line"`
	}{"sync", s.Pos, s.Event, nonNil(s.Targets), guardsOf(s.Segments), s.EndLine})
}

func (c *ConstrainSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Event    EventSyntax     `json:"event"`
		Segments []*ClauseSyntax `json:"segments"`
		EndLine  int             `json:"end_line"`
	}{"constrain", c.Pos, c.Event, guardsOf(c.Segments), c.EndLine})
}

func (p *ProseSyntax) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"kind"`
		Pos
		Text string `json:"text"`
	}{"text", p.Pos, p.Text})
}
