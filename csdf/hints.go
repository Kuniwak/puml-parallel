package csdf

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
)

// Hints are the hint lines bound to an edge (docs/NEXT_STATE_FUNCTIONS.md,
// unchanged and copies), each kind with the line it is written at, 0 when
// it is not.
type Hints struct {
	Unchanged     []Var  `json:"unchanged,omitempty"`
	UnchangedLine int    `json:"unchanged_line,omitempty"`
	Copies        []Copy `json:"copies,omitempty"`
	CopiesLine    int    `json:"copies_line,omitempty"`
	Reads         []Read `json:"reads,omitempty"`
	ReadsLine     int    `json:"reads_line,omitempty"`
}

// Copy is x ← y of a CSDF-HINT-COPIES line: every state the post returns
// holds as To the value From had before the step.
type Copy struct {
	To   Var `json:"to"`
	From Var `json:"from"`
}

// Read is k: $x … of a CSDF-HINT-READS line: the value at Key depends on
// the holes Holes and no other.
type Read struct {
	Key   string `json:"key"`
	Holes []Var  `json:"holes,omitempty"`
}

// IsEmpty says whether h holds no hint line.
func (h Hints) IsEmpty() bool {
	return h.UnchangedLine == 0 && h.CopiesLine == 0 && h.ReadsLine == 0
}

// Lines are the lines h is written at, in source order of the kinds.
func (h Hints) Lines() []int {
	var out []int
	for _, l := range []int{h.UnchangedLine, h.CopiesLine, h.ReadsLine} {
		if l != 0 {
			out = append(out, l)
		}
	}
	return out
}

// First is the marker and the line of the first hint line of h, "" and 0
// when h holds none.
func (h Hints) First() (marker string, line int) {
	for _, k := range []struct {
		marker string
		line   int
	}{{cst.UnchangedMarker, h.UnchangedLine}, {cst.CopiesMarker, h.CopiesLine}, {cst.ReadsMarker, h.ReadsLine}} {
		if k.line != 0 && (line == 0 || k.line < line) {
			marker, line = k.marker, k.line
		}
	}
	return marker, line
}

// EdgeHints are the hint lines of body bound to the edge, the start edge
// as any other, written right after their run (cst.AfterRun), by the line
// of the edge. Refused, naming the line: a body a hint line's grammar does
// not have; a run not followed by an edge, or followed by an end edge,
// which has no post; a second line of one kind before one edge; a
// variable named twice as unchanged or as a copy target, a variable both,
// a key named twice and a hole named twice for one key.
func EdgeHints(body []cst.Element) (map[int]Hints, error) {
	out := map[int]Hints{}
	for i, e := range body {
		d, ok := e.(cst.DirectiveElement)
		if !ok || !isHint(d) {
			continue
		}
		line := e.Position().Line
		var edge int
		switch after := cst.AfterRun(body, i).(type) {
		case *cst.EdgeSyntax:
			edge = after.Line
		case *cst.StartEdgeSyntax:
			edge = after.Line
		case *cst.EndEdgeSyntax:
			return nil, hintError(d, " is bound to the end edge at line %d, which has no post", after.Line)
		default:
			return nil, hintError(d, " is in a run of directive lines followed by no edge, and a hint applies to the edge right after its run")
		}
		h := out[edge]
		if err := h.add(d, line); err != nil {
			return nil, err
		}
		out[edge] = h
	}
	return out, nil
}

// isHint says whether d is a hint line.
func isHint(d cst.DirectiveElement) bool {
	switch d.(type) {
	case *cst.UnchangedSyntax, *cst.CopiesSyntax, *cst.ReadsSyntax:
		return true
	}
	return false
}

// hintError is a refusal of the hint line d, which format and args say
// after the line is named.
func hintError(d cst.DirectiveElement, format string, args ...any) error {
	pos := d.(cst.Element).Position()
	return NewParseError(pos.Line, pos.Col, fmt.Errorf("the %s line at line %d"+format, append([]any{d.Marker(), pos.Line}, args...)...))
}

// add adds the hint line d, at line, to h.
func (h *Hints) add(d cst.DirectiveElement, line int) error {
	var err error
	switch d := d.(type) {
	case *cst.UnchangedSyntax:
		if h.UnchangedLine != 0 {
			return hintError(d, " is the second of its edge, after line %d", h.UnchangedLine)
		}
		h.UnchangedLine = line
		h.Unchanged, err = varsOf(d.Text)
	case *cst.CopiesSyntax:
		if h.CopiesLine != 0 {
			return hintError(d, " is the second of its edge, after line %d", h.CopiesLine)
		}
		h.CopiesLine = line
		h.Copies, err = copiesOf(d.Text)
	case *cst.ReadsSyntax:
		if h.ReadsLine != 0 {
			return hintError(d, " is the second of its edge, after line %d", h.ReadsLine)
		}
		h.ReadsLine = line
		h.Reads, err = readsOf(d.Text)
	}
	if err != nil {
		return hintError(d, ": %w", err)
	}
	return h.distinct(d)
}

// distinct refuses, as the line d's, a variable h names twice as
// unchanged or as a copy target, or both, a key named twice and a hole
// named twice for one key.
func (h Hints) distinct(d cst.DirectiveElement) error {
	if v, ok := twice(h.Unchanged); ok {
		return hintError(d, " names %s twice", v)
	}
	targets := make([]Var, len(h.Copies))
	for i, c := range h.Copies {
		targets[i] = c.To
	}
	if v, ok := twice(targets); ok {
		return hintError(d, " names %s twice as a copy target", v)
	}
	for _, t := range targets {
		for _, u := range h.Unchanged {
			if t == u {
				return hintError(d, " names %s both unchanged and a copy target", t)
			}
		}
	}
	keys := make([]Var, len(h.Reads))
	for i, r := range h.Reads {
		keys[i] = Var(r.Key)
		if v, ok := twice(r.Holes); ok {
			return hintError(d, " names the hole $%s twice for the key %s", v, r.Key)
		}
	}
	if k, ok := twice(keys); ok {
		return hintError(d, " names the key %s twice", k)
	}
	return nil
}

// twice is the first of vs named twice, ok false for none.
func twice(vs []Var) (Var, bool) {
	seen := map[Var]bool{}
	for _, v := range vs {
		if seen[v] {
			return v, true
		}
		seen[v] = true
	}
	return "", false
}

// items are the comma-separated items of text, each trimmed of tabs and
// spaces.
func items(text string) []string {
	parts := strings.Split(text, ",")
	for i, p := range parts {
		parts[i] = strings.Trim(p, " \t")
	}
	return parts
}

// varOf is the variable s names.
func varOf(s string) (Var, error) {
	if err := ident.Check(s); err != nil {
		return "", err
	}
	return Var(s), nil
}

// ParseHintVar is the state variable s names in a hint line: a name, or
// a field of an instance m.v as promotion names it, a path of names joined
// by "." (docs/SYNTAX.md, hint_var; docs/NEXT_STATE_FUNCTIONS.md, Hints
// under promotion).
func ParseHintVar(s string) (Var, error) {
	for _, part := range strings.Split(s, ".") {
		if _, err := varOf(part); err != nil {
			return "", err
		}
	}
	return Var(s), nil
}

// Renamed is h with each state variable it names renamed by v, the holes
// of its reads kept, failing with the first refusal of v, naming its line.
func (h Hints) Renamed(v func(Var) (Var, error)) (Hints, error) {
	out := h
	out.Unchanged, out.Copies, out.Reads = nil, nil, nil
	at := func(marker string, line int, x Var) (Var, error) {
		y, err := v(x)
		if err != nil {
			return "", fmt.Errorf("the %s line at line %d: %w", marker, line, err)
		}
		return y, nil
	}
	for _, x := range h.Unchanged {
		y, err := at(cst.UnchangedMarker, h.UnchangedLine, x)
		if err != nil {
			return Hints{}, err
		}
		out.Unchanged = append(out.Unchanged, y)
	}
	for _, c := range h.Copies {
		to, err := at(cst.CopiesMarker, h.CopiesLine, c.To)
		if err != nil {
			return Hints{}, err
		}
		from, err := at(cst.CopiesMarker, h.CopiesLine, c.From)
		if err != nil {
			return Hints{}, err
		}
		out.Copies = append(out.Copies, Copy{To: to, From: from})
	}
	for _, r := range h.Reads {
		k, err := at(cst.ReadsMarker, h.ReadsLine, Var(r.Key))
		if err != nil {
			return Hints{}, err
		}
		out.Reads = append(out.Reads, Read{Key: string(k), Holes: r.Holes})
	}
	return out, nil
}

// varsOf are the variables of the body of a CSDF-HINT-UNCHANGED line.
func varsOf(text string) ([]Var, error) {
	var out []Var
	for _, item := range items(text) {
		v, err := ParseHintVar(item)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// copiesOf are the copies of the body of a CSDF-HINT-COPIES line.
func copiesOf(text string) ([]Copy, error) {
	var out []Copy
	for _, item := range items(text) {
		to, from, ok := strings.Cut(item, "←")
		if !ok {
			to, from, ok = strings.Cut(item, "<-")
		}
		if !ok {
			return nil, fmt.Errorf("%q is no copy x ← y", item)
		}
		x, err := ParseHintVar(strings.Trim(to, " \t"))
		if err != nil {
			return nil, err
		}
		y, err := ParseHintVar(strings.Trim(from, " \t"))
		if err != nil {
			return nil, err
		}
		out = append(out, Copy{To: x, From: y})
	}
	return out, nil
}

// readsOf are the reads of the body of a CSDF-HINT-READS line.
func readsOf(text string) ([]Read, error) {
	var out []Read
	for _, item := range items(text) {
		key, holes, ok := strings.Cut(item, ":")
		if !ok {
			return nil, fmt.Errorf("%q is no key k: $x …", item)
		}
		k, err := ParseHintVar(strings.Trim(key, " \t"))
		if err != nil {
			return nil, err
		}
		r := Read{Key: string(k)}
		for _, h := range strings.Fields(holes) {
			name, ok := strings.CutPrefix(h, "$")
			if !ok {
				return nil, fmt.Errorf("%q is no hole $x", h)
			}
			v, err := varOf(name)
			if err != nil {
				return nil, err
			}
			r.Holes = append(r.Holes, v)
		}
		out = append(out, r)
	}
	return out, nil
}

// Written are h as the hint lines written before its edge, each with no
// line break: a CSDF-HINT-UNCHANGED, a CSDF-HINT-COPIES and a
// CSDF-HINT-READS line, each when h has that kind (EdgeHints reads them
// back).
func (h Hints) Written() []string {
	var out []string
	if len(h.Unchanged) > 0 {
		vars := make([]string, len(h.Unchanged))
		for i, v := range h.Unchanged {
			vars[i] = string(v)
		}
		out = append(out, "' "+cst.UnchangedMarker+" "+strings.Join(vars, ", "))
	}
	if len(h.Copies) > 0 {
		copies := make([]string, len(h.Copies))
		for i, c := range h.Copies {
			copies[i] = string(c.To) + " ← " + string(c.From)
		}
		out = append(out, "' "+cst.CopiesMarker+" "+strings.Join(copies, ", "))
	}
	if len(h.Reads) > 0 {
		reads := make([]string, len(h.Reads))
		for i, r := range h.Reads {
			reads[i] = r.Key + ":"
			for _, v := range r.Holes {
				reads[i] += " $" + string(v)
			}
		}
		out = append(out, "' "+cst.ReadsMarker+" "+strings.Join(reads, ", "))
	}
	return out
}
