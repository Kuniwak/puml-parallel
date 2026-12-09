package animation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Phrases are the words a clause is spelled in for people.
type Phrases struct {
	// Builtins spell each builtin, its terms in order as the phrase's
	// operands.
	Builtins map[clause.Op]string
	// ExistsHead spells the head of an ∃ of its name and its type, which
	// its body follows after a space; And joins conjuncts; Separator lists
	// the keys of @frame and the states of @at.
	ExistsHead, And, Separator string
}

// English and Japanese are the phrases of those languages.
var (
	English = Phrases{Builtins: map[clause.Op]string{
		clause.OpEq:     "%[1]s is %[2]s",
		clause.OpNe:     "%[1]s is not %[2]s",
		clause.OpIn:     "%[2]s has %[1]s",
		clause.OpNotIn:  "%[2]s has no %[1]s",
		clause.OpEmpty:  "%[1]s is empty",
		clause.OpUpdate: "%[1]s is %[2]s with %[3]s set to %[4]s",
		clause.OpFrame:  "%[1]s is %[2]s except at %[3]s",
		clause.OpAt:     "%[1]s is at %[2]s",
		clause.OpInputs: "%[3]s is among the values of %[1]s(%[2]s)",
	}, ExistsHead: "for some %[1]s of %[2]s,", And: " and ", Separator: ", "}
	Japanese = Phrases{Builtins: map[clause.Op]string{
		clause.OpEq:     "%[1]s は %[2]s",
		clause.OpNe:     "%[1]s は %[2]s でない",
		clause.OpIn:     "%[2]s に %[1]s がある",
		clause.OpNotIn:  "%[2]s に %[1]s がない",
		clause.OpEmpty:  "%[1]s は空",
		clause.OpUpdate: "%[1]s は %[2]s の %[3]s を %[4]s にしたもの",
		clause.OpFrame:  "%[1]s は %[3]s のほか %[2]s と同じ",
		clause.OpAt:     "%[1]s は %[2]s にある",
		clause.OpInputs: "%[3]s は %[1]s(%[2]s) の返す値のどれか",
	}, ExistsHead: "ある %[2]s の %[1]s について", And: " かつ ", Separator: "・"}
)

var byLanguage = map[string]Phrases{"en": English, "ja": Japanese}

// PhrasesOf are the phrases of the language lang names, and whether there
// are any.
func PhrasesOf(lang string) (Phrases, bool) {
	p, ok := byLanguage[lang]
	return p, ok
}

// Languages are the names of the languages there are phrases of, sorted.
func Languages() []string { return slices.Sorted(maps.Keys(byLanguage)) }

// Spelled is a clause spelled in some words: as one text (TextOf) and as
// its conjuncts, one to a line (SpellConjuncts).
type Spelled struct {
	Text  string     `json:"text"`
	Lines []Conjunct `json:"lines"`
}

// SpellClause is c spelled in w both as one text and as its conjuncts; a
// variable an ∃ binds is named apart from avoid.
func SpellClause(c clause.And, w Phrases, avoid map[string]bool) (Spelled, error) {
	conjuncts, err := SpellConjuncts(c, w, avoid)
	if err != nil {
		return Spelled{}, err
	}
	if conjuncts == nil {
		// No conjunct is no line, not none told.
		conjuncts = []Conjunct{}
	}
	return Spelled{Text: TextOf(c, conjuncts, w), Lines: conjuncts}, nil
}

// SpellText is c spelled in w as one text, its conjuncts joined by w's
// And, or "(none)", as ClauseText writes it, for a clause of no conjunct.
func SpellText(c clause.And, w Phrases, avoid map[string]bool) (string, error) {
	spelled, err := SpellClause(c, w, avoid)
	return spelled.Text, err
}

// TextOf is c, whose conjuncts SpellConjuncts spells in w as conjuncts, as
// one text: those joined by w's And, or "(none)", as ClauseText writes it,
// for a clause of no conjunct.
func TextOf(c clause.And, conjuncts []Conjunct, w Phrases) string {
	if len(conjuncts) == 0 {
		return ClauseText(c)
	}
	return joined(conjuncts, w)
}

// joined is the texts of conjuncts joined by w's And.
func joined(conjuncts []Conjunct, w Phrases) string {
	return strings.Join(texts(conjuncts), w.And)
}

// Spell is the conjuncts of c, those of nested ∧ in their place, each
// in w's words, as SpellConjuncts gives their texts.
func Spell(c clause.And, w Phrases, avoid map[string]bool) ([]string, error) {
	conjuncts, err := SpellConjuncts(c, w, avoid)
	if err != nil {
		return nil, err
	}
	return texts(conjuncts), nil
}

// texts are the texts of conjuncts.
func texts(conjuncts []Conjunct) []string {
	out := make([]string, len(conjuncts))
	for i, cj := range conjuncts {
		out[i] = cj.Text
	}
	return out
}

// Conjunct is a conjunct spelled in some words: its text, and for an ∃
// its head, which binds its variable, and the conjuncts of its body.
type Conjunct struct {
	Text   string     `json:"text"`
	Exists string     `json:"exists,omitempty"`
	Body   []Conjunct `json:"body,omitempty"`
}

// SpellConjuncts is the conjuncts of c, those of nested ∧ in their place,
// each in w's words; a variable an ∃ binds is named apart from avoid. A
// conjunct w has no phrase for, or one that cannot be printed, is an
// error: the words never fall back on the clause syntax.
func SpellConjuncts(c clause.And, w Phrases, avoid map[string]bool) ([]Conjunct, error) {
	return SpellConjunctsBy(c, w, avoid, Plain)
}

// Terms writes the terms of a spelled clause: Hole a hole's term, Arg a
// builtin's operand.
type Terms struct {
	Hole, Arg func(clause.Term) (string, error)
}

// Plain writes a hole $ and its term, without braces, and an operand as
// its term.
var Plain = Terms{
	Hole: func(t clause.Term) (string, error) {
		s, err := clause.PrintTerm(t)
		return "$" + s, err
	},
	Arg: clause.PrintTerm,
}

// SpellConjunctsBy is SpellConjuncts, the terms written by terms.
func SpellConjunctsBy(c clause.And, w Phrases, avoid map[string]bool, terms Terms) ([]Conjunct, error) {
	var out []Conjunct
	for _, f := range c.Conjuncts {
		if inner, ok := f.(clause.And); ok {
			parts, err := SpellConjunctsBy(inner, w, avoid, terms)
			if err != nil {
				return nil, err
			}
			out = append(out, parts...)
			continue
		}
		if e, ok := f.(clause.Exists); ok {
			cj, err := opened(e, w, avoid, terms)
			if err != nil {
				return nil, err
			}
			out = append(out, cj)
			continue
		}
		text, err := spellConjunct(f, w, terms)
		if err != nil {
			return nil, err
		}
		out = append(out, Conjunct{Text: text})
	}
	return out, nil
}

func spellConjunct(f clause.Formula, w Phrases, terms Terms) (string, error) {
	switch f := f.(type) {
	case clause.Builtin:
		if f.Op == clause.OpFrame && len(f.Args) == 2 {
			// A frame of no key keeps the whole map: m' = m.
			f.Op = clause.OpEq
		}
		phrase, ok := w.Builtins[f.Op]
		if !ok {
			return "", fmt.Errorf("no phrase for @%s", f.Op)
		}
		return phrased(phrase, f, w.Separator, terms.Arg)
	case clause.Atom:
		return spellAtom(f, terms.Hole)
	case clause.Apply:
		// A next-state function is spelled as its post is written.
		return spellAtom(f.Post, terms.Hole)
	}
	return "", fmt.Errorf("no spelling of the conjunct %T", f)
}

// opened is e in w's words, its variable named apart from the names free
// in it and from avoid: its text, its body in parentheses when it has more
// than one conjunct, its head and its body's conjuncts.
func opened(e clause.Exists, w Phrases, avoid map[string]bool, terms Terms) (Conjunct, error) {
	taken := map[string]bool{}
	maps.Copy(taken, avoid)
	for _, v := range clause.FreeVars(e) {
		taken[v.Name] = true
	}
	name := clause.Fresh(taken, e.Hint)
	taken[name] = true
	body, err := clause.Open(e, clause.Free{Name: name})
	if err != nil {
		return Conjunct{}, err
	}
	conjuncts, err := SpellConjunctsBy(body, w, taken, terms)
	if err != nil {
		return Conjunct{}, err
	}
	text := joined(conjuncts, w)
	if len(conjuncts) > 1 {
		// The body in parentheses, so that a conjunct after the ∃ is not
		// read as a part of it.
		text = "(" + text + ")"
	}
	head := fmt.Sprintf(w.ExistsHead, name, e.Type)
	return Conjunct{Text: head + " " + text, Exists: head, Body: conjuncts}, nil
}

// spellAtom is a with each hole's term as hole writes it, a space after a
// hole that text could otherwise continue as a name.
func spellAtom(a clause.Atom, hole func(clause.Term) (string, error)) (string, error) {
	var sb strings.Builder
	afterHole := false
	for _, p := range a.Parts {
		switch p := p.(type) {
		case clause.Text:
			if afterHole && continuesHole(string(p)) {
				sb.WriteString(" ")
			}
			sb.WriteString(string(p))
			afterHole = false
		case clause.Hole:
			s, err := hole(p.Term)
			if err != nil {
				return "", err
			}
			sb.WriteString(s)
			afterHole = true
		}
	}
	return sb.String(), nil
}

// continuesHole says whether text, after a hole, would read as part of it:
// a name going on, or a prime. A $name hole ends where its name ends
// (docs/SYNTAX.md), so a ., [ or ( after it is the atom's language.
func continuesHole(text string) bool {
	r, _ := utf8.DecodeRuneInString(text)
	return r == '_' || r == '\'' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// phrased is b in phrase: its terms are the operands in order, but that the terms of a variadic
// builtin past those it always takes, and the states of @at, are one
// operand, listed with sep.
func phrased(phrase string, b clause.Builtin, sep string, arg func(clause.Term) (string, error)) (string, error) {
	printed, err := printedArgs(b, arg)
	if err != nil {
		return "", err
	}
	if b.Op == clause.OpInputs {
		return phrasedInputs(phrase, b, printed)
	}
	spec, ok := b.Op.Spec()
	if !ok {
		return "", fmt.Errorf("no builtin @%s", b.Op)
	}
	var operands []any
	for _, s := range printed[:min(spec.Terms, len(printed))] {
		operands = append(operands, s)
	}
	if spec.Variadic {
		operands = append(operands, strings.Join(printed[min(spec.Terms, len(printed)):], sep))
	}
	if spec.State {
		operands = append(operands, strings.Join(b.States, sep))
	}
	return fmt.Sprintf(phrase, operands...), nil
}

// printedArgs are the terms of b, each written by arg.
func printedArgs(b clause.Builtin, arg func(clause.Term) (string, error)) ([]string, error) {
	printed := make([]string, len(b.Args))
	for i, t := range b.Args {
		s, err := arg(t)
		if err != nil {
			return nil, err
		}
		printed[i] = s
	}
	return printed, nil
}

// phrasedInputs is the @inputs b, its terms printed, in phrase, whose
// operands are its input function, its inputs as its arguments, and the
// fields it gives, a tuple in parentheses when they are more than one, since
// they take one of its values together.
func phrasedInputs(phrase string, b clause.Builtin, printed []string) (string, error) {
	inputs, _, err := b.InputsAndFields()
	if err != nil {
		return "", err
	}
	fields := strings.Join(printed[len(inputs):], ", ")
	if len(printed)-len(inputs) > 1 {
		fields = "(" + fields + ")"
	}
	return fmt.Sprintf(phrase, b.Function, strings.Join(printed[:len(inputs)], ", "), fields), nil
}
