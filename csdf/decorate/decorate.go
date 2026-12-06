// Package decorate writes a diagram's edge labels in PlantUML's Creole for
// people: a line each for the event, the condition, the change and the
// variables kept, one conjunct to a line, the variables and event fields
// in the variables' colour, each followed by where it comes from (before
// or after the step, or the event) when its notation tells, as the web
// animator shows the clauses. It writes the variables a state declares in
// the variables' colour too, each followed by its type.
package decorate

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Words are the words a decorated label is written with.
type Words struct {
	Event, Condition, Change, Kept, Emptied string
	Before, After, Field                    string
	// Phrases spell the clauses, and list the variables kept or emptied
	// with their Separator.
	animation.Phrases
}

// English and Japanese are the words of those languages.
var (
	English  = Words{Event: "Event", Condition: "Condition", Change: "Change", Kept: "Kept", Emptied: "Emptied", Before: "before", After: "after", Field: "event", Phrases: animation.English}
	Japanese = Words{Event: "イベント", Condition: "条件", Change: "変化", Kept: "維持", Emptied: "空にする", Before: "前状態", After: "次状態", Field: "イベント", Phrases: animation.Japanese}
)

// WordsOf are the words of the language lang names (en, ja), and whether
// there are any.
func WordsOf(lang string) (Words, bool) {
	w, ok := byLanguage[lang]
	return w, ok
}

// Languages are the names of the languages there are words of, sorted.
func Languages() []string { return slices.Sorted(maps.Keys(byLanguage)) }

var byLanguage = map[string]Words{"en": English, "ja": Japanese}

const (
	varColour    = "#0b57d0"
	headColour   = "#888"
	originColour = "#555"
	// typeColour is the colour of the type of a variable a state declares.
	typeColour = originColour
	indent     = "    "
)

// Decorate is source, the text tree is the syntax tree of and d the
// diagram read from, with the label of each edge, the start edge and each
// end edge decorated, and each variable a state declares coloured, every
// line in its place; an error when a clause cannot be spelled in w, or when
// d has an edge on a line where tree writes none. A label is written again
// where the parser read it begin, up to the end of the line its element
// ends on, the lines a block comment in it ran on to left blank; an element
// that writes no label, and a line the parser does not read, in a
// CSDF-IGNORE region, are left as they are. d is read with its markers
// lifted (docs/NO_BUILTIN_SYNTAX.md): an edge's variables emptied and kept
// are read from its post, and every other conjunct of its clauses is drawn
// on a line of its own as spell writes it back, as the diagram spells it
// (Display).
func Decorate(source string, tree *csdf.SyntaxTree, d *core.Diagram, w Words, spell core.Spell) (string, error) {
	lines := strings.Split(source, "\n")
	labels := labelsOf(tree.Body)
	relabel := func(line int, label string, err error) error {
		if err != nil {
			return fmt.Errorf("decorate.Decorate: line %d: %w", line, err)
		}
		if line == 0 {
			// An edge the diagram makes rather than writes.
			return nil
		}
		at, ok := labels[line]
		if !ok {
			return fmt.Errorf("decorate.Decorate: line %d writes no edge", line)
		}
		return relabelled(lines, at, label)
	}
	back := func(c clause.And, role core.Role) (clause.And, error) { return spell(c, role, d.Language) }
	label, err := block(w, nil, d.Init, "", d.Vars, clause.And{}, d.InitPost, back)
	if err := relabel(d.InitLine, label, err); err != nil {
		return "", err
	}
	for _, e := range d.Edges {
		label, err := block(w, &e.Event, e.Src, e.Dst, d.Vars, e.Guard, e.Post, back)
		if err := relabel(e.Line, label, err); err != nil {
			return "", err
		}
	}
	err = csdf.Walk(tree.Body, func(el csdf.Element) error {
		switch el := el.(type) {
		case *csdf.StateVarSyntax:
			return relabel(el.Line, declared(el.Name, el.Type), nil)
		case *csdf.EndEdgeSyntax:
			if end := endFrom(d, el.Src); end != nil {
				label, err := block(w, nil, el.Src, "", d.Vars, end.Guard, clause.And{}, back)
				return relabel(el.Line, label, err)
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return strings.Join(lines, "\n"), nil
}

// labelAt is where the label of an element begins, as the parser read it,
// and the line the element ends on; a zero At when it writes no label.
type labelAt struct {
	At      csdf.Pos
	EndLine int
}

// labelsOf are where the labels of the edges and the declarations of body
// begin, by the line each element begins on, those in state blocks too.
func labelsOf(body []csdf.Element) map[int]labelAt {
	out := map[int]labelAt{}
	_ = csdf.Walk(body, func(el csdf.Element) error {
		switch el := el.(type) {
		case *csdf.StartEdgeSyntax:
			out[el.Line] = labelAt{At: firstSegment(el.Segments), EndLine: el.EndLine}
		case *csdf.EdgeSyntax:
			out[el.Line] = labelAt{At: el.Event.Pos, EndLine: el.EndLine}
		case *csdf.EndEdgeSyntax:
			out[el.Line] = labelAt{At: firstSegment(el.Segments), EndLine: el.EndLine}
		case *csdf.StateVarSyntax:
			out[el.Line] = labelAt{At: el.NamePos, EndLine: el.EndLine}
		}
		return nil
	})
	return out
}

// firstSegment is where the first of segments begins, the zero Pos when
// none is written.
func firstSegment(segments []csdf.SegmentSyntax) csdf.Pos {
	if len(segments) == 0 {
		return csdf.Pos{}
	}
	return segments[0].Pos
}

// relabelled writes label in lines where at says the label begins, in place
// of the rest of its line, and blanks the lines after it up to at's
// EndLine, each keeping the CR of a CRLF; lines are left as they are when
// at writes no label. An error is a place lines do not hold.
func relabelled(lines []string, at labelAt, label string) error {
	if at.At.Line == 0 {
		return nil
	}
	if at.At.Line > len(lines) || at.EndLine > len(lines) || at.EndLine < at.At.Line {
		return fmt.Errorf("decorate.Decorate: the label at line %d, to line %d, is past the %d lines of the source", at.At.Line, at.EndLine, len(lines))
	}
	line := []rune(lines[at.At.Line-1])
	if at.At.Col < 1 || at.At.Col > len(line)+1 {
		return fmt.Errorf("decorate.Decorate: line %d has no column %d", at.At.Line, at.At.Col)
	}
	lines[at.At.Line-1] = string(line[:at.At.Col-1]) + label + crOf(lines[at.At.Line-1])
	for i := at.At.Line; i < at.EndLine; i++ {
		lines[i] = crOf(lines[i])
	}
	return nil
}

// crOf is the CR line ends with when it is written with CRLF, else "".
func crOf(line string) string {
	if strings.HasSuffix(line, "\r") {
		return "\r"
	}
	return ""
}

// declared is the label of a line declaring the variable name of the type
// typ, both as the parser reads them, as PlantUML draws them: the variable
// drawn as it is in a label, its type after it in the type's colour.
func declared(name, typ string) string {
	return coloured(name) + fmt.Sprintf("<color:%s> : %s</color>", typeColour, escape(typ))
}

func endFrom(d *core.Diagram, src string) *core.End {
	for i := range d.Ends {
		if d.Ends[i].Src == src {
			return &d.Ends[i]
		}
	}
	return nil
}

// block is the decorated label of an edge from src to dst on ev (none for
// the start and the end edges), with guard and post, whose conjuncts back
// writes as the diagram spells them.
func block(w Words, ev *core.Event, src, dst string, vars map[string][]string, guard, post clause.And, back func(clause.And, core.Role) (clause.And, error)) (string, error) {
	n := names{vars: map[string]bool{}, fields: map[string]bool{}}
	for _, st := range []string{src, dst} {
		for _, v := range vars[st] {
			n.vars[v] = true
		}
	}
	var sb strings.Builder
	if ev != nil {
		for _, f := range ev.Fields {
			n.fields[f.Name] = true
		}
		sb.WriteString(head(w.Event) + "<b>" + escape(ev.Channel))
		for _, f := range ev.Fields {
			sb.WriteString(f.Dir() + coloured(f.Name))
		}
		sb.WriteString("</b>")
	}
	emptied, unchanged, rest := animation.SplitFrame(post)
	guard, err := back(guard, core.RoleGuard)
	if err != nil {
		return "", err
	}
	if rest, err = back(rest, core.RolePost); err != nil {
		return "", err
	}
	avoid := map[string]bool{}
	for nm := range n.vars {
		avoid[nm] = true
	}
	for nm := range n.fields {
		avoid[nm] = true
	}
	conditions, err := spelled(guard, w, n, avoid)
	if err != nil {
		return "", err
	}
	changes, err := spelled(rest, w, n, avoid)
	if err != nil {
		return "", err
	}
	section(&sb, w.Condition, conditions)
	section(&sb, w.Change, changes)
	listed(&sb, w.Emptied, emptied, w)
	listed(&sb, w.Kept, unchanged, w)
	return sb.String(), nil
}

// names are the state variables and the event fields a label may mention.
type names struct{ vars, fields map[string]bool }

// spelled is each conjunct of c, those of nested ∧ in their place, in w's
// words for drawing: the text of an atom and the words of a builtin or an ∃
// escaped as written, and each variable and field a term of a hole or of a
// builtin names coloured and followed by its origin. Only a term names a
// variable: a name the text of an atom writes is drawn as written
// (docs/NO_BUILTIN_SYNTAX.md).
func spelled(c clause.And, w Words, n names, avoid map[string]bool) ([]string, error) {
	var marks []string
	mark := func(s string) string {
		marks = append(marks, s)
		return fmt.Sprintf("\x00%d\x00", len(marks)-1)
	}
	term := func(t clause.Term) (string, error) {
		return clause.PrintTermWith(t, func(v clause.Free) string { return mark(variable(v, w, n)) })
	}
	conjuncts, err := animation.SpellConjunctsBy(c, w.Phrases, avoid, animation.Terms{Hole: term, Arg: term})
	if err != nil {
		return nil, err
	}
	out := make([]string, len(conjuncts))
	for i, cj := range conjuncts {
		out[i] = marked.ReplaceAllStringFunc(escape(cj.Text), func(m string) string {
			k, _ := strconv.Atoi(strings.Trim(m, "\x00"))
			return marks[k]
		})
	}
	return out, nil
}

// marked finds the marks spelled puts in place of the variables it colours.
var marked = regexp.MustCompile("\x00[0-9]+\x00")

// variable is v drawn: coloured and followed by its origin when it is a
// state variable or a field of the event, as written otherwise, as a name
// an ∃ binds is.
func variable(v clause.Free, w Words, n names) string {
	written := v.Name
	if v.Primed {
		written += "'"
	}
	if !n.vars[v.Name] && !n.fields[v.Name] {
		return escape(written)
	}
	s := coloured(v.Name)
	if o := origin(v.Name, v.Primed, w, n); o != "" {
		s += fmt.Sprintf("<size:9><color:%s>%s</color></size>", originColour, o)
	}
	return s
}

func head(word string) string {
	return fmt.Sprintf("<color:%s>%s:</color> ", headColour, word)
}

func coloured(name string) string {
	return fmt.Sprintf("<color:%s>%s</color>", varColour, escape(name))
}

// section writes a line headed word for the first of parts and an
// indented line for each of the rest; nothing when there are none.
func section(sb *strings.Builder, word string, parts []string) {
	for i, p := range parts {
		lead := indent
		if i == 0 {
			lead = head(word)
		}
		lineBreak(sb)
		sb.WriteString(lead + p)
	}
	if len(parts) > 0 && !strings.HasSuffix(sb.String(), `\l`) {
		sb.WriteString(`\l`)
	}
}

// lineBreak ends the line sb is on, unless it is empty or ended.
func lineBreak(sb *strings.Builder) {
	if sb.Len() > 0 && !strings.HasSuffix(sb.String(), `\l`) {
		sb.WriteString(`\l`)
	}
}

func listed(sb *strings.Builder, word string, vars []string, w Words) {
	if len(vars) == 0 {
		return
	}
	lineBreak(sb)
	parts := make([]string, len(vars))
	for i, v := range vars {
		parts[i] = coloured(v)
	}
	sb.WriteString(head(word) + strings.Join(parts, escape(w.Separator)) + `\l`)
}

// origin is where the variable nm comes from: after the step when primed,
// the event's when the event carries it, before the step otherwise; "" when
// w has no word for it.
func origin(nm string, primed bool, w Words, n names) string {
	switch {
	case primed:
		return w.After
	case n.fields[nm]:
		return w.Field
	}
	return w.Before
}

// creole are the marks Creole reads in a label, each escaped by a ~, the
// opening of a link ([[) among them. == and ^^ are not among them:
// PlantUML draws them in a label as written, and a ~ before them as a ~
// too.
var creole = []string{"**", "//", `""`, "--", "__", "##", "[["}

// references are the characters written as decimal character references:
// a ~, which written as itself would escape what follows it, a mark or the
// markup of a coloured name; a <, which ~< does not keep from opening a code
// point or a stereotype; and a backslash before n, l, r, t, ~ or a
// backslash, which would break the line, be a tab, escape the ~ or be read
// with the backslash as one.
var references = map[byte]string{'~': "&#126;", '<': "&#60;", '\\': "&#92;"}

// escape is text with every Creole mark in it escaped, so that it shows as
// written.
func escape(text string) string {
	var sb strings.Builder
	for i := 0; i < len(text); {
		if ref, ok := references[text[i]]; ok && (text[i] != '\\' || i+1 < len(text) && strings.IndexByte(`nlrt~\`, text[i+1]) >= 0) {
			sb.WriteString(ref)
			i++
			continue
		}
		j := slices.IndexFunc(creole, func(m string) bool { return strings.HasPrefix(text[i:], m) })
		if j < 0 {
			sb.WriteByte(text[i])
			i++
			continue
		}
		sb.WriteString("~" + creole[j])
		i += len(creole[j])
	}
	return sb.String()
}
