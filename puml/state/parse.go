package state

import (
	"io"
	"regexp"
	"strings"
)

const id = `[\p{L}\p{N}_.]+`

// quoted is the text between the quotes of a state name or a note: no \",
// which PlantUML refuses there.
const quoted = `(?:[^"\\]|\\[^"])*`

var (
	stateLine = regexp.MustCompile(`^state\s+(?:"(` + quoted + `)"\s+as\s+(` + id + `)|(` + id + `))` +
		`(?:\s*<<\s*([^>]*?)\s*>>)?(?:\s*#\S+)?\s*(\{)?\s*(?::\s*(.*))?$`)
	edgeLine = regexp.MustCompile(`^(\[\*\]|` + id + `)\s*` +
		`-+(?:\[[^\]]*\])?(?:left|right|up|down|le|ri|do|l|r|u|d)?-*>` +
		`\s*(\[\*\]|` + id + `)\s*(?::\s*(.+))?$`)
	descriptionLine = regexp.MustCompile(`^(` + id + `)\s*:\s*(.*)$`)
	anchoredNote    = regexp.MustCompile(`^note\s+(left|right|top|bottom)\s+of\s+(` + id + `)\s*(?::\s*(.*))?$`)
	sideNote        = regexp.MustCompile(`^note\s+(left|right|top|bottom)$`)
	floatingNote    = regexp.MustCompile(`^note\s+as\s+(` + id + `)$`)
	quotedNote      = regexp.MustCompile(`^note\s+"(` + quoted + `)"\s+as\s+(` + id + `)$`)
	endNote         = regexp.MustCompile(`^end\s*note$`)
	titleLine       = regexp.MustCompile(`^title\s+(.*)$`)
	leftToRight     = regexp.MustCompile(`^left\s+to\s+right\s+direction$`)
	topToBottom     = regexp.MustCompile(`^top\s+to\s+bottom\s+direction$`)
	notDrawn        = regexp.MustCompile(`^(skinparam|hide|show|scale|header|footer|caption|legend|allowmixing|set)\b`)
)

// parser reads the lines of a diagram after the preprocessor.
type parser struct {
	d      *Diagram
	lines  []srcLine
	i      int
	scopes []*Scope
	byID   map[string]*State
}

// Parse reads the diagram src, written in the file name ("" for standard
// input), reading the files its !include lines name by include: by
// NoIncluder for a diagram read where no file is.
func Parse(name string, source io.Reader, include Includer) (*Diagram, error) {
	src, err := io.ReadAll(source)
	if err != nil {
		return nil, err
	}
	pre := &preprocessor{include: include, defines: map[string]bool{}}
	if err := pre.file(name, src, 0); err != nil {
		return nil, err
	}
	root := &Scope{}
	p := &parser{
		d:      &Diagram{Direction: TopToBottom, Root: root, Warnings: pre.warnings},
		lines:  pre.out,
		scopes: []*Scope{root},
		byID:   map[string]*State{},
	}
	for p.i < len(p.lines) {
		if err := p.statement(); err != nil {
			return nil, err
		}
	}
	if len(p.scopes) > 1 {
		return nil, errorAt(p.scopes[len(p.scopes)-1].Owner.Pos, "the composite state %s is not closed by }", p.scopes[len(p.scopes)-1].Owner.ID)
	}
	return p.d, nil
}

func (p *parser) scope() *Scope { return p.scopes[len(p.scopes)-1] }

// stateOf is the state id, made in the current scope when it is not met
// yet.
func (p *parser) stateOf(id string, pos Pos) *State {
	if s, ok := p.byID[id]; ok {
		return s
	}
	s := &State{ID: id, Label: id, Scope: p.scope(), Pos: pos}
	p.byID[id] = s
	p.scope().States = append(p.scope().States, s)
	return s
}

func (p *parser) end(text string, pos Pos) End {
	if text == "[*]" {
		return End{}
	}
	return End{State: p.stateOf(text, pos)}
}

func (p *parser) statement() error {
	l := p.lines[p.i]
	p.i++
	text, pos := l.text, l.pos
	if m := stateLine.FindStringSubmatch(text); m != nil {
		return p.state(m, pos)
	}
	if text == "}" {
		if len(p.scopes) == 1 {
			return errorAt(pos, "} closes no composite state")
		}
		p.scopes = p.scopes[:len(p.scopes)-1]
		return nil
	}
	if m := edgeLine.FindStringSubmatch(text); m != nil {
		e := &Edge{Src: p.end(m[1], pos), Dst: p.end(m[2], pos), Label: m[3], Scope: p.scope(), Pos: pos}
		p.scope().Edges = append(p.scope().Edges, e)
		return nil
	}
	if m := anchoredNote.FindStringSubmatch(text); m != nil {
		of, ok := p.byID[m[2]]
		if !ok {
			return errorAt(pos, "the note is anchored to %s, which no line before it writes", m[2])
		}
		n := &Note{Side: Side(m[1]), Of: of, Scope: p.scope(), Pos: pos}
		if strings.Contains(text, ":") && m[3] != "" {
			n.Lines = strings.Split(m[3], `\n`)
		} else if err := p.noteBody(n); err != nil {
			return err
		}
		p.scope().Notes = append(p.scope().Notes, n)
		return nil
	}
	if m := sideNote.FindStringSubmatch(text); m != nil {
		n := &Note{Side: Side(m[1]), Scope: p.scope(), Pos: pos}
		if err := p.noteBody(n); err != nil {
			return err
		}
		p.scope().Notes = append(p.scope().Notes, n)
		return nil
	}
	if m := floatingNote.FindStringSubmatch(text); m != nil {
		n := &Note{ID: m[1], Scope: p.scope(), Pos: pos}
		if err := p.noteBody(n); err != nil {
			return err
		}
		p.scope().Notes = append(p.scope().Notes, n)
		return nil
	}
	if m := quotedNote.FindStringSubmatch(text); m != nil {
		n := &Note{ID: m[2], Lines: strings.Split(unescape(m[1]), `\n`), Scope: p.scope(), Pos: pos}
		p.scope().Notes = append(p.scope().Notes, n)
		return nil
	}
	if m := titleLine.FindStringSubmatch(text); m != nil {
		p.d.Title = m[1]
		return nil
	}
	if leftToRight.MatchString(text) {
		p.d.Direction = LeftToRight
		return nil
	}
	if topToBottom.MatchString(text) {
		p.d.Direction = TopToBottom
		return nil
	}
	if m := descriptionLine.FindStringSubmatch(text); m != nil {
		s := p.stateOf(m[1], pos)
		s.Descriptions = append(s.Descriptions, m[2])
		return nil
	}
	if notDrawn.MatchString(text) {
		p.d.Warnings = append(p.d.Warnings, Warning{File: pos.File, Line: pos.Line, Text: "not drawn: " + text})
		if strings.HasSuffix(text, "{") {
			return p.skipBlock(pos)
		}
		return nil
	}
	return errorAt(pos, "cannot read %q", text)
}

func (p *parser) state(m []string, pos Pos) error {
	label, sid := unescape(m[1]), m[2]
	if sid == "" {
		sid = m[3]
		label = ""
	}
	_, known := p.byID[sid]
	s := p.stateOf(sid, pos)
	if !known {
		s.Pos = pos
	}
	if label != "" {
		s.Label = label
	}
	if m[4] != "" {
		s.Stereotype = m[4]
	}
	if m[6] != "" {
		s.Descriptions = append(s.Descriptions, m[6])
	}
	if m[5] != "" {
		if s.Inner == nil {
			s.Inner = &Scope{Owner: s}
		}
		p.scopes = append(p.scopes, s.Inner)
	}
	return nil
}

// noteBody reads the lines of n up to end note.
func (p *parser) noteBody(n *Note) error {
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		p.i++
		if endNote.MatchString(l.text) {
			return nil
		}
		n.Lines = append(n.Lines, l.text)
	}
	return errorAt(n.Pos, "the note is not closed by end note")
}

// skipBlock skips the lines of a block opened at pos up to its }.
func (p *parser) skipBlock(pos Pos) error {
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		p.i++
		if l.text == "}" {
			return nil
		}
	}
	return errorAt(pos, "the block is not closed by }")
}

// unescape is a quoted text with each \\ written as a backslash Creole
// draws as itself, a character reference, so that it starts no break
// (\n, \l, \r) with what follows, as PlantUML draws it; any other
// backslash is left for Creole to read.
func unescape(s string) string {
	return strings.ReplaceAll(s, `\\`, "&#92;")
}
