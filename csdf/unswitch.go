package csdf

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// SwitchStep2 is source in the representation name alone, as Switch prints
// it, its clauses read in the grammar of step 2 (ParseStep2): what
// csdflint -rewrite rewrites of one representation.
func SwitchStep2(path string, r io.Reader, name string) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("csdf.SwitchStep2: %w", err)
	}
	source := string(raw)
	_, lines, rewrites, err := projectStep2(path, source, name)
	if err != nil {
		return "", err
	}
	return printRewrites(lines, rewrites), nil
}

// Unswitch is source, a diagram declaring representations, with the lines
// of the representation name taken from printed, SwitchStep2 of source in
// name with clauses and directives of name changed: a label's segment of
// name and a directive of name written as printed writes them. printed
// adding or removing a line, or changing a line other than those, such as
// an event, or a label continued on later lines, is refused.
func Unswitch(path string, r io.Reader, name string, rewritten io.Reader) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("csdf.Unswitch: %w", err)
	}
	printedRaw, err := io.ReadAll(rewritten)
	if err != nil {
		return "", fmt.Errorf("csdf.Unswitch: %w", err)
	}
	source, printed := string(raw), string(printedRaw)
	tree, lines, rewrites, err := projectStep2(path, source, name)
	if err != nil {
		return "", err
	}
	before := strings.Split(printRewrites(lines, rewrites), "\n")
	after := strings.Split(printed, "\n")
	if len(before) != len(after) {
		return "", fmt.Errorf("csdf.Unswitch: the representation %s as rewritten adds or removes lines", name)
	}
	index := slices.Index(cst.Representations(tree), name)
	at := map[int]cst.Element{}
	_ = cst.Walk(tree.Body, func(e cst.Element) error {
		if d, ok := e.(cst.DirectiveElement); ok && d.DirectiveOf().Representation == name {
			at[e.Position().Line] = e
		}
		if l, ok := cst.LabelOf(e); ok && index < len(l.Segments) && l.Line == l.EndLine {
			at[l.Line] = e
		}
		return nil
	})
	out := slices.Clone(lines)
	for i := range before {
		if before[i] == after[i] {
			continue
		}
		changed := fmt.Errorf("csdf.Unswitch: line %d of the representation %s changes where it holds none of its clauses or directives", i+1, name)
		e, ok := at[i+1]
		if !ok {
			return "", changed
		}
		var line string
		if d, isDirective := e.(cst.DirectiveElement); isDirective {
			line, ok = unswitchDirective(lines[i], before[i], after[i], d)
		} else {
			l, _ := cst.LabelOf(e)
			line, ok = unswitchLabel(lines[i], before[i], after[i], l, index)
		}
		if !ok {
			return "", changed
		}
		out[i] = line
	}
	return strings.Join(out, "\n"), nil
}

// ParseRepresentationsStep2 reads source as ParseRepresentations does, its
// clauses in the grammar of step 2 (ParseStep2).
func ParseRepresentationsStep2(path string, source io.Reader) (*cst.SyntaxTree, error) {
	tree, err := readSource(path, source, true, true)
	if err != nil {
		return nil, err
	}
	if err := checkRepresentations(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

// projectStep2 reads source by ParseRepresentationsStep2 and projects it
// on the representation name as Switch does.
func projectStep2(path, source, name string) (*cst.SyntaxTree, []string, []rewrite, error) {
	tree, err := ParseRepresentationsStep2(path, strings.NewReader(source))
	if err != nil {
		return nil, nil, nil, err
	}
	lines := strings.Split(source, "\n")
	rewrites, err := project(tree, lines, name)
	if err != nil {
		return nil, nil, nil, err
	}
	return tree, lines, rewrites, nil
}

// unswitchDirective is line, where the directive d of a representation is
// written, with the body after holds, as Switch printed it as before. It
// and unswitchLabel are Unswitch's own: a line means nothing to them but
// as Switch printed it, so they are tested through Unswitch, whose table
// holds a row of each refusal.
func unswitchDirective(line, before, after string, d cst.DirectiveElement) (string, bool) {
	at, err := ByteOffset(line, d.DirectiveOf().BodyCol)
	if err != nil {
		return "", false
	}
	prefix := len(before) - len(line[at:])
	if prefix < 0 || !strings.HasPrefix(after, before[:prefix]) {
		return "", false
	}
	return line[:at] + after[prefix:], true
}

// unswitchLabel is line, where the label l is written on one line, with
// its segment at index holding the body after holds, as Switch printed it
// as before.
func unswitchLabel(line, before, after string, l cst.Label, index int) (string, bool) {
	text, cr := strings.CutSuffix(line, "\r")
	col := func(i int) (int, bool) {
		at, err := ByteOffset(text, l.Segments[i].Col)
		return at, err == nil
	}
	start, ok := col(index)
	if !ok {
		return "", false
	}
	if index > 0 {
		start += len(segmentSeparator)
	}
	end := len(text)
	if index+1 < len(l.Segments) {
		if end, ok = col(index + 1); !ok {
			return "", false
		}
	}
	first, ok := col(0)
	if !ok {
		return "", false
	}
	head := strings.TrimRight(text[:first], " \t")
	before = strings.TrimSuffix(before, "\r")
	after = strings.TrimSuffix(after, "\r")
	if !strings.HasPrefix(before, head) || !strings.HasPrefix(after, head) {
		return "", false
	}
	old := strings.TrimSpace(text[start:end])
	if old == "" {
		return "", false
	}
	body := strings.TrimSpace(after[len(head):])
	k := start + strings.Index(text[start:end], old)
	out := text[:k] + body + text[k+len(old):]
	if cr {
		out += "\r"
	}
	return out, true
}
