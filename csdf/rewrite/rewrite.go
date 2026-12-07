// Package rewrite rewrites a diagram as written through a glue's rendering
// (docs/NO_BUILTIN_SYNTAX.md, Migration and versioning), the mode of
// csdflint -rewrite.
package rewrite

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
)

// Rewrite is source, a diagram as written, with every clause holding the
// tools' own syntax (step2Uses) spelled through g
// (rendering.RewriteClause): its builtins and ∃ as g's markers, a
// conjunction written with ` ∧ ` as g's and, its atoms as they read, every
// escape \@ written as @. A diagram
// recording g's language in a marker version among reads, which g lifts,
// has the clauses holding markers rendered again in the version g renders,
// lifted in the recorded version (rendering.Reader).
// The directive ' CSDF-LANGUAGE is added after @startuml, or its version
// raised, when the result holds a marker; ' CSDF-POST-MODE predicate is
// added before @enduml, as a tool writing a CSDF writes it, when the
// diagram records no post mode, which would read it as next-state
// functions (docs/NEXT_STATE_FUNCTIONS.md, Consequences). Everything else, lines and
// comments, stays as written, so the rewrite of a rewrite is itself.
//
// A diagram recording another language, or a version not among reads, is
// a *rendering.Error; so is a clause g cannot carry, and one whose text is
// not as written in source, such as one holding a block comment, which is
// to be rewritten by hand. A diagram recording no post mode is given the
// line recording the mode given, nil for none (RecordedPostMode).
func Rewrite(source string, g rendering.Glue, reads []string, given *core.PostMode) (string, error) {
	tree, err := csdf.ParseStep2("", source)
	if err != nil {
		return "", fmt.Errorf("rewrite.Rewrite: %w", err)
	}
	want := g.Language()
	recorded := languageOf(tree.Body)
	var lifted *core.Language
	if recorded != nil {
		if _, err := core.ResolveLanguage(&core.Language{Name: recorded.Name, Version: recorded.Version}, want.Name); err != nil {
			return "", &rendering.Error{Err: fmt.Errorf("line %d: %w", recorded.Line, err)}
		}
		if !slices.Contains(reads, recorded.Version) {
			return "", &rendering.Error{Err: fmt.Errorf("line %d: the diagram records the %s marker version %s, which the glue given no longer reads; it reads %s", recorded.Line, recorded.Name, recorded.Version, strings.Join(reads, ", "))}
		}
		lifted = &core.Language{Name: recorded.Name, Version: recorded.Version}
	}
	migrating := recorded != nil && recorded.Version != want.Version
	vars, err := variablesOf(tree)
	if err != nil {
		return "", &rendering.Error{Err: err}
	}
	edits, err := unwrittenPosts(source, g, tree.Body, vars)
	if err != nil {
		return "", &rendering.Error{Err: err}
	}
	marks := len(edits) > 0
	for _, w := range cst.WrittenClauses(tree.Body) {
		if !written(w.Clause) {
			continue // a post left empty is written by unwrittenPosts
		}
		for _, u := range clauseStep2Uses(w.Clause) {
			marks = marks || u.Construct != escapedToolPrefix
		}
		e, ok, err := clauseEdit(source, g, w, vars, lifted, migrating)
		if err != nil {
			return "", &rendering.Error{Err: fmt.Errorf("line %d: %w", w.Clause.Line, err)}
		}
		if ok {
			edits = append(edits, e)
			marks = marks || e.marks
		}
	}
	if !recordsPostMode(tree.Body) {
		e, err := lineBeforeEnd(source, "' CSDF-POST-MODE "+RecordedPostMode(given).String())
		if err != nil {
			return "", err
		}
		edits = append(edits, e)
	}
	switch {
	case migrating:
		// Only the version is replaced, so what follows it on the line,
		// such as a comment, stays.
		start, err := csdf.Offset(source, cst.Pos{Line: recorded.Line, Col: 1})
		if err != nil {
			return "", err
		}
		line := source[start:lineEnd(source, start)]
		name := strings.Index(line, recorded.Name) + len(recorded.Name)
		at := start + name + strings.Index(line[name:], recorded.Version)
		edits = append(edits, edit{start: at, end: at + len(recorded.Version), text: want.Version})
	case recorded == nil && marks:
		e, err := lineAfter(source, tree.Line, "' CSDF-LANGUAGE "+want.Name+" "+want.Version)
		if err != nil {
			return "", err
		}
		edits = append(edits, e)
	}
	slices.SortFunc(edits, func(a, b edit) int { return b.start - a.start })
	out := source
	for _, e := range edits {
		out = out[:e.start] + e.text + out[e.end:]
	}
	return out, nil
}

// recordsPostMode says whether body records a post mode.
func recordsPostMode(body []cst.Element) bool {
	return len(cst.ElementsOf[*cst.PostModeSyntax](body)) > 0
}

// endLine matches the @enduml line.
var endLine = regexp.MustCompile(`(?m)^[ \t]*@enduml`)

// lineBeforeEnd is the edit adding text as a line before the last @enduml
// of source, ending it as that line ends, so that no line moves for it.
// A source with no @enduml is refused, there being no line to add it
// before.
func lineBeforeEnd(source string, text string) (edit, error) {
	ms := endLine.FindAllStringIndex(source, -1)
	if len(ms) == 0 {
		return edit{}, errors.New("rewrite.Rewrite: the diagram has no @enduml to record its post mode before")
	}
	at := ms[len(ms)-1][0]
	newline := "\n"
	if end := lineEnd(source, at); end > 0 && source[end-1] == '\r' {
		newline = "\r\n"
	}
	return edit{start: at, end: at, text: text + newline}, nil
}

// RecordedPostMode is the post mode a rewrite records in a diagram
// recording none: given, or predicate when no option gives one, since a
// diagram written before the post mode is in predicate posts
// (docs/DIRECTIVES.md).
func RecordedPostMode(given *core.PostMode) core.PostMode {
	if given != nil {
		return *given
	}
	return core.PostModePredicate
}

// lineAfter is the edit adding text as a line after the line line of
// source, ending it as that line ends.
func lineAfter(source string, line int, text string) (edit, error) {
	start, err := csdf.Offset(source, cst.Pos{Line: line, Col: 1})
	if err != nil {
		return edit{}, err
	}
	end := lineEnd(source, start)
	newline := "\n"
	if end > 0 && source[end-1] == '\r' {
		end, newline = end-1, "\r\n"
	}
	return edit{start: end, end: end, text: newline + text}, nil
}

// edit replaces source[start:end] with text; marks says whether text
// holds what only the glue's language reads: a construct, or a
// conjunction.
type edit struct {
	start, end int
	text       string
	marks      bool
}

// clauseEdit is the edit spelling the clause w through g, its markers
// lifted in the version recorded records, ok false when RewriteClause
// leaves it as it is.
func clauseEdit(source string, g rendering.Glue, w cst.WrittenClause, vars variables, recorded *core.Language, migrating bool) (edit, bool, error) {
	role := core.RoleGuard
	if w.Post {
		role = core.RolePost
	}
	f, err := clause.FormulaOf(w.Clause.Syntax)
	if err != nil {
		return edit{}, false, err
	}
	marks := conjoined(w.Clause)
	if w.Post {
		free, err := vars.anyValues(w.Dst, f)
		if err != nil {
			return edit{}, false, err
		}
		f.Conjuncts = append(f.Conjuncts, free...)
		marks = marks || len(free) > 0
	}
	deprecated := len(clauseStep2Uses(w.Clause)) > 0 || marks
	text, ok, err := rendering.RewriteClause(g, versionOf(g, recorded), f, role, recorded, deprecated, migrating)
	if err != nil || !ok {
		return edit{}, false, err
	}
	// A directive's clause is placed at the directive, so it is looked for
	// on the rest of its line.
	from, err := csdf.Offset(source, cst.Pos{Line: w.Clause.Line, Col: w.Clause.Col})
	if err != nil {
		return edit{}, false, err
	}
	line := source[from:lineEnd(source, from)]
	// The clause is written as it reads, or escaped as the tools write it.
	written := w.Clause.Text
	at := strings.Index(line, written)
	if at < 0 {
		written = creole.Escape(w.Clause.Text, w.Where)
		at = strings.Index(line, written)
	}
	if at < 0 || strings.Contains(line[at+1:], written) {
		return edit{}, false, fmt.Errorf("the clause %q is not written as it reads, such as with a comment in it: rewrite it by hand", w.Clause.Text)
	}
	start := from + at
	return edit{start: start, end: start + len(written), text: creole.Escape(text, w.Where), marks: marks}, true, nil
}

// conjoined says whether the clause c is a conjunction written with ` ∧ `,
// which the glue writes as its and.
func conjoined(c *cst.ClauseSyntax) bool {
	return len(c.Syntax.Conjuncts) > 1
}

// versionOf is the marker version the clauses of a diagram recording
// recorded are lifted in: the one it records, or the one g renders for
// none.
func versionOf(g rendering.Glue, recorded *core.Language) string {
	if recorded == nil {
		return g.Language().Version
	}
	return recorded.Version
}

// languageOf is the CSDF-LANGUAGE directive of body, nil when it has none.
func languageOf(body []cst.Element) *cst.LanguageSyntax {
	for _, e := range body {
		if l, ok := e.(*cst.LanguageSyntax); ok {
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

// RecordedLanguage is the name of the language source records by its
// CSDF-LANGUAGE, "" when it records none.
func RecordedLanguage(source string) (string, error) {
	tree, err := csdf.ParseStep2("", source)
	if err != nil {
		return "", fmt.Errorf("rewrite.RecordedLanguage: %w", err)
	}
	if l := languageOf(tree.Body); l != nil {
		return l.Name, nil
	}
	return "", nil
}
