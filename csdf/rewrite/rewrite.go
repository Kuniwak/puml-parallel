// Package rewrite rewrites a diagram as written through a glue's rendering
// (docs/NO_BUILTIN_SYNTAX.md, Migration and versioning), the mode of
// csdflint -rewrite.
package rewrite

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Rewrite is source, a diagram as written, with every clause holding the
// tools' own syntax (step2Uses) spelled through g
// (rendering.RewriteClause): its builtins and ∃ as g's markers, its atoms
// as they read, every escape \@ written as @. A diagram
// recording g's language in a marker version among reads, which g lifts,
// has the clauses holding markers rendered again in the version g renders,
// lifted in the recorded version (rendering.Reader).
// The directive ' CSDF-LANGUAGE is added after @startuml, or its version
// raised, when the result holds a marker. Everything else, lines and
// comments, stays as written, so the rewrite of a rewrite is itself.
//
// A diagram recording another language, or a version not among reads, is
// a *rendering.Error; so is a clause g cannot carry, and one whose text is
// not as written in source, such as one holding a block comment, which is
// to be rewritten by hand.
func Rewrite(source string, g rendering.Glue, reads []string) (string, error) {
	tree, err := csdf.ParseStep2("", source)
	if err != nil {
		return "", fmt.Errorf("rewrite.Rewrite: %w", err)
	}
	want := g.Language()
	recorded := languageOf(tree.Body)
	var lifted *core.Language
	read := g
	if recorded != nil {
		switch {
		case recorded.Name != want.Name:
			return "", &rendering.Error{Err: fmt.Errorf("the diagram records the language %s %s at line %d, but the %s glue reads %s", recorded.Name, recorded.Version, recorded.Line, want.Name, want.Name)}
		case !slices.Contains(reads, recorded.Version):
			return "", &rendering.Error{Err: fmt.Errorf("the diagram records the %s marker version %s at line %d, which the glue no longer reads; it reads %s", recorded.Name, recorded.Version, recorded.Line, strings.Join(reads, ", "))}
		}
		// A glue that is no Reader lifts every version it reads alike.
		lifted = &want
		if r, ok := g.(rendering.Reader); ok && recorded.Version != want.Version {
			read = r.Reading(recorded.Version)
			l := read.Language()
			lifted = &l
		}
	}
	migrating := recorded != nil && recorded.Version != want.Version
	var edits []edit
	marks := false
	for _, w := range clauses(tree.Body) {
		for _, u := range clauseStep2Uses(w.Clause) {
			marks = marks || u.Construct != escapedToolPrefix
		}
		e, ok, err := clauseEdit(source, g, read, w, lifted, migrating)
		if err != nil {
			return "", &rendering.Error{Err: fmt.Errorf("line %d: %w", w.Clause.Line, err)}
		}
		if ok {
			edits = append(edits, e)
		}
	}
	switch {
	case migrating:
		// Only the version is replaced, so what follows it on the line,
		// such as a comment, stays.
		start := offsetOf(source, recorded.Line, 1)
		line := source[start:lineEnd(source, start)]
		name := strings.Index(line, recorded.Name) + len(recorded.Name)
		at := start + name + strings.Index(line[name:], recorded.Version)
		edits = append(edits, edit{start: at, end: at + len(recorded.Version), text: want.Version})
	case recorded == nil && marks:
		end := lineEnd(source, offsetOf(source, tree.Line, 1))
		newline := "\n"
		if end > 0 && source[end-1] == '\r' {
			end, newline = end-1, "\r\n"
		}
		edits = append(edits, edit{start: end, end: end, text: newline + "' CSDF-LANGUAGE " + want.Name + " " + want.Version})
	}
	slices.SortFunc(edits, func(a, b edit) int { return b.start - a.start })
	out := source
	for _, e := range edits {
		out = out[:e.start] + e.text + out[e.end:]
	}
	return out, nil
}

// edit replaces source[start:end] with text.
type edit struct {
	start, end int
	text       string
}

// clauseEdit is the edit spelling the clause w through g, its markers
// lifted by read, ok false when RewriteClause leaves it as it is.
func clauseEdit(source string, g, read rendering.Glue, w writtenClause, recorded *core.Language, migrating bool) (edit, bool, error) {
	role := core.RoleGuard
	if w.Post {
		role = core.RolePost
	}
	f, err := clause.FormulaOf(w.Clause.Syntax)
	if err != nil {
		return edit{}, false, err
	}
	text, ok, err := rendering.RewriteClause(g, read, f, role, recorded, len(clauseStep2Uses(w.Clause)) > 0, migrating)
	if err != nil || !ok {
		return edit{}, false, err
	}
	// A directive's clause is placed at the directive, so it is looked for
	// on the rest of its line.
	from := offsetOf(source, w.Clause.Line, w.Clause.Col)
	line := source[from:lineEnd(source, from)]
	at := strings.Index(line, w.Clause.Text)
	if at < 0 || strings.Contains(line[at+1:], w.Clause.Text) {
		return edit{}, false, fmt.Errorf("the clause %q is not written as it reads, such as with a comment in it: rewrite it by hand", w.Clause.Text)
	}
	start := from + at
	return edit{start: start, end: start + len(w.Clause.Text), text: text}, true, nil
}

// languageOf is the CSDF-LANGUAGE directive of body, nil when it has none.
func languageOf(body []csdf.Element) *csdf.LanguageSyntax {
	for _, e := range body {
		if l, ok := e.(*csdf.LanguageSyntax); ok {
			return l
		}
	}
	return nil
}

// lineEnd is the offset of the end of the line in source holding off.
func lineEnd(source string, off int) int {
	if i := strings.IndexByte(source[off:], '\n'); i >= 0 {
		return off + i
	}
	return len(source)
}

// offsetOf is the byte offset in source of line and col, both from 1, col
// counting code points.
func offsetOf(source string, line, col int) int {
	off := 0
	for l := 1; l < line; l++ {
		i := strings.IndexByte(source[off:], '\n')
		if i < 0 {
			return len(source)
		}
		off += i + 1
	}
	for c := 1; c < col && off < len(source); c++ {
		_, size := utf8.DecodeRuneInString(source[off:])
		off += size
	}
	return off
}
