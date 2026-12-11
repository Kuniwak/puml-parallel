package clause

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
)

// ErrGlueSpelled is the failure of Print on a construct that has no
// spelling of its own, such as an any_value or a next-state term, which
// only a glue writes.
var ErrGlueSpelled = errors.New("the clause holds a construct of no spelling of its own, an any_value or a next-state term; a glue writes it")

// Print writes f in the surface syntax (docs/SYNTAX.md, "Clauses"), its
// builtins and ∃ in the spelling of the grammar of step 2 of
// docs/NO_BUILTIN_SYNTAX.md, which only ParseStep2 reads. It prints the
// normal form of f, and Parse(Print(f)) is α-equivalent to f when f holds no
// builtin and no ∃. A
// bound variable is printed with its hint unless that would capture a free
// variable or an enclosing binder's name; then with a fresh name. A formula
// that is not well formed is an error. An apply is written as its atom:
// its hints are the lines of its edge, which the writer of a diagram writes.
func Print(f Formula) (string, error) {
	return printed(f, false)
}

// Key is f printed as Print prints it, but a construct only a glue spells,
// an any_value or a next-state term, in the tools' notation
// (docs/NEXT_STATE_FUNCTIONS.md, Next-state terms), which no parser reads:
// a text of every formula, by which a tool orders clauses.
func Key(f Formula) (string, error) {
	return printed(f, true)
}

func printed(f Formula, keyed bool) (string, error) {
	if err := shaped(f); err != nil {
		return "", fmt.Errorf("clause.Print: %w", err)
	}
	n := Normalize(f)
	if err := WellFormed(n); err != nil {
		return "", fmt.Errorf("clause.Print: %w", err)
	}
	pr := &printer{avoid: map[string]bool{}, free: FreeName, keyed: keyed}
	for _, v := range FreeVars(n) {
		pr.avoid[v.Name] = true
	}
	return pr.and(n, 0)
}

// NeedsStep2 says whether f holds a builtin, an ∃ or a hole Print writes
// as ${…}, which only the
// grammar of step 2 of docs/NO_BUILTIN_SYNTAX.md writes: Parse reads Print(f)
// back when it does not. An any_value is written by no grammar, but by a
// glue, so neither answer is true of a formula holding one: that is an error
// wrapping ErrGlueSpelled.
func NeedsStep2(f Formula) (bool, error) {
	switch f := f.(type) {
	case And:
		needs := false
		for _, c := range f.Conjuncts {
			n, err := NeedsStep2(c)
			if err != nil {
				return false, err
			}
			needs = needs || n
		}
		return needs, nil
	case Atom:
		for i, p := range f.Parts {
			h, ok := p.(Hole)
			if !ok {
				continue
			}
			v, isVar := h.Term.(Free)
			next := rune(0)
			if i+1 < len(f.Parts) {
				if t, ok := f.Parts[i+1].(Text); ok {
					next = firstRune(string(t))
				}
			}
			if WrittenAsTermHole(v.Name, v.Primed, isVar, next) {
				return true, nil
			}
		}
		return false, nil
	case Apply:
		return false, nil
	case Builtin, Exists:
		return true, nil
	case AnyValue, Promote:
		return false, fmt.Errorf("clause.NeedsStep2: %w", ErrGlueSpelled)
	}
	return false, fmt.Errorf("clause.NeedsStep2: %T is no formula it knows", f)
}

// PrintTerm writes the term t as a hole's content writes it, ${t}: t
// stands under no binder, so an index in it is an error.
func PrintTerm(t Term) (string, error) {
	return PrintTermWith(t, FreeName)
}

// PrintTermWith writes t as PrintTerm does, but each free variable as free
// writes it.
func PrintTermWith(t Term, free func(Free) string) (string, error) {
	return (&printer{avoid: map[string]bool{}, free: free}).term(t)
}

// FreeName writes the free variable v as Print does: its name, and its
// prime when it is primed.
func FreeName(v Free) string {
	if v.Primed {
		return v.Name + "'"
	}
	return v.Name
}

type printer struct {
	avoid map[string]bool   // the free names, which no bound name may take
	scope []string          // the names printed for the enclosing binders, innermost last
	body  int               // how many ∃ bodies the printer is in
	free  func(Free) string // writes a free variable
	// keyed prints a construct only a glue spells in the tools' notation,
	// as Key does, rather than refusing it.
	keyed bool
}

// and prints the conjuncts of f; after is the rune that follows f, 0 at the
// end and ')' at the end of an ∃ body.
func (pr *printer) and(f And, after rune) (string, error) {
	out := make([]string, len(f.Conjuncts))
	for i, c := range f.Conjuncts {
		next := after
		if i < len(f.Conjuncts)-1 {
			next = ' ' // of " ∧ "
		}
		s, err := pr.conjunct(c, next)
		if err != nil {
			return "", err
		}
		out[i] = s
	}
	return strings.Join(out, conjSep), nil
}

func (pr *printer) conjunct(f Formula, after rune) (string, error) {
	switch f := f.(type) {
	case Exists:
		return pr.exists(f)
	case Builtin:
		return pr.builtin(f)
	case Atom:
		return pr.atom(f, after)
	case Apply:
		return pr.atom(f.Post, after)
	case AnyValue:
		if pr.keyed {
			return pr.builtin(Builtin{Op: "any_value", Args: []Term{f.Var}, States: []string{f.Type}})
		}
		return "", fmt.Errorf("clause.Print: %w", ErrGlueSpelled)
	case Promote:
		if pr.keyed {
			return pr.promote(f)
		}
		return "", fmt.Errorf("clause.Print: %w", ErrGlueSpelled)
	}
	return "", fmt.Errorf("clause.Print: unknown conjunct %#v", f)
}

// unhinted is the name an ∃ with no hint prints its variable with, the
// first of v, v2, v3, … its scope leaves free (Fresh).
const unhinted = "v"

func (pr *printer) exists(e Exists) (string, error) {
	taken := map[string]bool{}
	for n := range pr.avoid {
		taken[n] = true
	}
	for _, n := range pr.scope {
		taken[n] = true
	}
	hint := e.Hint
	if hint == "" {
		hint = unhinted
	}
	name := Fresh(taken, hint)
	pr.scope = append(pr.scope, name)
	pr.body++
	body, err := pr.and(e.Body, ')')
	pr.scope, pr.body = pr.scope[:len(pr.scope)-1], pr.body-1
	if err != nil {
		return "", err
	}
	return existsWord + name + existsType + e.Type + ") (" + body + ")", nil
}

func (pr *printer) builtin(b Builtin) (string, error) {
	if b.Op == OpInputs {
		return pr.inputs(b)
	}
	args := make([]string, 0, len(b.Args)+1)
	for _, t := range b.Args {
		s, err := pr.term(t)
		if err != nil {
			return "", err
		}
		args = append(args, s)
	}
	args = append(args, b.States...)
	return string(toolPrefix) + string(b.Op) + "(" + strings.Join(args, ", ") + ")", nil
}

// inputs prints @inputs(F | a, … | f, …).
func (pr *printer) inputs(b Builtin) (string, error) {
	inputs, fields, err := b.InputsAndFields()
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, 2)
	for _, ts := range [][]Term{inputs, fields} {
		printed := make([]string, 0, len(ts))
		for _, t := range ts {
			s, err := pr.term(t)
			if err != nil {
				return "", err
			}
			printed = append(printed, s)
		}
		parts = append(parts, strings.Join(printed, ", "))
	}
	ins := ""
	if parts[0] != "" {
		ins = " " + parts[0]
	}
	return string(toolPrefix) + string(b.Op) + "(" + b.Function + inputsSep + ins + inputsSep + " " + parts[1] + ")", nil
}

// atom prints the parts of a from the last to the first, since how a part
// is written depends on what follows it; after is the rune after the atom.
func (pr *printer) atom(a Atom, after rune) (string, error) {
	pieces := make([]string, len(a.Parts))
	unmatched := map[int]map[int]bool{}
	if pr.body > 0 {
		unmatched = UnmatchedParens(a)
	}
	next := string(after)
	if after == 0 {
		next = ""
	}
	for i := len(a.Parts) - 1; i >= 0; i-- {
		var s string
		switch p := a.Parts[i].(type) {
		case Text:
			s = EscapeText(string(p), firstRune(next), i == 0, unmatched[i])
		case Hole:
			var err error
			if s, err = pr.hole(p.Term, next); err != nil {
				return "", err
			}
		}
		pieces[i] = s
		next = s + next
	}
	return strings.Join(pieces, ""), nil
}

// WrittenAsTermHole says whether Print writes a hole as ${…}, not $name:
// when it holds no variable (isVar false), a name that does not start as a
// hole's name does, or an unprimed name before a ', which $name would
// read as its prime; next is the rune written after the hole, 0 for none.
func WrittenAsTermHole(name string, primed, isVar bool, next rune) bool {
	return !isVar || !startsHoleName(firstRune(name)) || (next == '\'' && !primed)
}

// hole writes $name when Parse would read it back as the same hole, and
// ${term} otherwise; next is what is printed after it. Either form takes in
// one space after it before a character that could continue a name or
// another space, so a space is written there when the text starts with such
// a character, and one more when it starts with a space before one.
func (pr *printer) hole(t Term, next string) (string, error) {
	s, err := pr.term(t)
	if err != nil {
		return "", err
	}
	n0, n1 := firstRune(next), firstRune(strings.TrimPrefix(next, string(firstRune(next))))
	space := ""
	if ident.IsRune(n0) || (n0 == ' ' && (ident.IsRune(n1) || n1 == ' ')) {
		space = " "
	}
	name, primed, ok := pr.nameOf(t)
	if !WrittenAsTermHole(name, primed, ok, n0) {
		return "$" + s + space, nil
	}
	return "${" + s + "}" + space, nil
}

// nameOf is the name a variable is printed with, and whether it is primed;
// ok is false for any other term.
func (pr *printer) nameOf(t Term) (name string, primed, ok bool) {
	switch t := t.(type) {
	case Free:
		return t.Name, t.Primed, true
	case Bound:
		if t.Index < len(pr.scope) {
			return pr.scope[len(pr.scope)-1-t.Index], false, true
		}
	}
	return "", false, false
}

func (pr *printer) term(t Term) (string, error) {
	switch t := t.(type) {
	case Free:
		return pr.free(t), nil
	case Bound:
		name, _, ok := pr.nameOf(t)
		if !ok {
			return "", fmt.Errorf("clause.Print: the index %d is under %d binders", t.Index, len(pr.scope))
		}
		return name, nil
	case Index:
		m, err := pr.term(t.Map)
		if err != nil {
			return "", err
		}
		k, err := pr.term(t.Key)
		if err != nil {
			return "", err
		}
		return m + "[" + k + "]", nil
	case Field:
		o, err := pr.term(t.Of)
		if err != nil {
			return "", err
		}
		return o + "." + t.Name, nil
	case Lit:
		return t.Text, nil
	case App:
		args := make([]string, len(t.Args))
		for i, a := range t.Args {
			s, err := pr.term(a)
			if err != nil {
				return "", err
			}
			args[i] = s
		}
		return t.Fn + "(" + strings.Join(args, ", ") + ")", nil
	}
	return "", fmt.Errorf("clause.Print: unknown term %#v", t)
}

func firstRune(s string) rune {
	if s == "" {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

// UnmatchedParens marks, for each text part of a by its index in a.Parts,
// the runes that are parentheses with no partner in the atom. Inside an ∃
// body Parse nests parentheses in text, so only these need escaping there.
func UnmatchedParens(a Atom) map[int]map[int]bool {
	marks := map[int]map[int]bool{}
	type pos struct{ part, r int }
	var open []pos
	for i, p := range a.Parts {
		t, ok := p.(Text)
		if !ok {
			continue
		}
		marks[i] = map[int]bool{}
		for j, r := range []rune(string(t)) {
			switch r {
			case '(':
				open = append(open, pos{i, j})
			case ')':
				if len(open) == 0 {
					marks[i][j] = true
				} else {
					open = open[:len(open)-1]
				}
			}
		}
	}
	for _, o := range open {
		marks[o.part][o.r] = true
	}
	return marks
}

// EscapeText escapes, in the text s of an atom, what Parse would otherwise
// read as syntax: a backslash before a character it escapes, a $ that would
// start a hole, ∧ and ;, the ( after a tool word that starts a conjunct
// (startsConjunct) after @, which Parse would refuse as the tools' own
// syntax, and the runes unmatched marks. after is the rune printed after s,
// 0 at the end.
func EscapeText(s string, after rune, startsConjunct bool, unmatched map[int]bool) string {
	rs := []rune(s)
	refused := -1
	if startsConjunct && len(rs) > 0 && rs[0] == toolPrefix {
		if word := toolWordAt(rs[1:]); word != "" {
			refused = 1 + len([]rune(word))
		}
	}
	var b strings.Builder
	for i, r := range rs {
		next := after
		if i+1 < len(rs) {
			next = rs[i+1]
		}
		var esc bool
		switch r {
		case escape:
			esc = next != 0 && strings.ContainsRune(escapable, next)
		case holeSigil:
			esc = startsHoleName(next) || next == '{'
		case '∧', ';':
			esc = true
		case '(', ')':
			esc = unmatched[i] || i == refused
		}
		if esc {
			b.WriteRune(escape)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// promote prints the next-state term p as @op(T | m, k, states…).
func (pr *printer) promote(p Promote) (string, error) {
	body, err := pr.and(p.Body, ' ')
	if err != nil {
		return "", err
	}
	args := []string{}
	for _, t := range []Term{p.Map, p.Key} {
		s, err := pr.term(t)
		if err != nil {
			return "", err
		}
		args = append(args, s)
	}
	for _, s := range []string{p.Source, p.Target} {
		if s != "" {
			args = append(args, s)
		}
	}
	return string(toolPrefix) + string(p.Op) + "(" + body + " | " + strings.Join(args, ", ") + ")", nil
}
