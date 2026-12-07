package clause

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
)

// boundSigil starts a bound hole ?name (docs/NO_BUILTIN_SYNTAX.md, Holes).
const boundSigil = '?'

// BoundHole is the variable a candidate bound hole ?name stands for while
// a glue lifts the atom holding it: a name no variable of a clause has,
// since no identifier starts with ?.
func BoundHole(name string) Free { return Free{Name: string(boundSigil) + name} }

// BoundHoleName is the name of the candidate bound hole t, ok false when t
// is none.
func BoundHoleName(t Term) (string, bool) {
	name, primed, ok := BoundHoleOf(t)
	if !ok || primed {
		return "", false
	}
	return name, true
}

// CutBoundHoles is the atom w, whose arguments are terms, with every ?name
// of its text cut as a candidate bound hole: one argument per name, after
// those of w, reading BoundHole(name), marked in Bound. ?name is read by
// the rule of $name: ? before a character that may start a name, the
// longest run of identifier characters after it, and a prime after that,
// ?name' a candidate of its own, primed. Only the names cut says are cut,
// EveryName for every name.
func CutBoundHoles(w AtomWire, terms []Term, cut func(name string) bool) (AtomWire, []Term) {
	out := AtomWire{Text: []string{""}, Holes: []int{}, Primed: append([]bool{}, w.Primed...), Bound: make([]bool, len(terms))}
	terms = slices.Clone(terms)
	for i, piece := range w.Text {
		if i > 0 {
			out.Holes = append(out.Holes, w.Holes[i-1])
			out.Text = append(out.Text, "")
		}
		rs := []rune(piece)
		for j := 0; j < len(rs); j++ {
			if rs[j] != boundSigil || j+1 >= len(rs) || !startsHoleName(rs[j+1]) {
				out.Text[len(out.Text)-1] += string(rs[j])
				continue
			}
			k := j + 1
			for k < len(rs) && ident.IsRune(rs[k]) {
				k++
			}
			if !cut(string(rs[j+1 : k])) {
				if k < len(rs) && rs[k] == '\'' {
					k++
				}
				out.Text[len(out.Text)-1] += string(rs[j:k])
				j = k - 1
				continue
			}
			t := BoundHole(string(rs[j+1 : k]))
			if k < len(rs) && rs[k] == '\'' {
				t.Primed = true
				k++
			}
			n := indexOf(terms, t)
			if n < 0 {
				n = len(terms)
				terms = append(terms, t)
				out.Primed = append(out.Primed, t.Primed)
				out.Bound = append(out.Bound, true)
			}
			out.Holes = append(out.Holes, n)
			out.Text = append(out.Text, "")
			j = k - 1
		}
	}
	return out, terms
}

// EveryName says to cut every name, as CutBoundHoles is asked to.
func EveryName(string) bool { return true }

// UncutBoundHoles is f with every candidate bound hole no ∃ bound written
// back as its text ?name or ?name'. A candidate a builtin reads is an
// error, and so is a primed one of a name an enclosing ∃ binds: a bound
// variable has no value after the step.
func UncutBoundHoles(f And) (And, error) {
	return uncut(f, nil)
}

func uncut(f And, binding []string) (And, error) {
	out := And{}
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case Atom:
			var parts []Part
			for _, p := range c.Parts {
				h, ok := p.(Hole)
				if !ok {
					parts = append(parts, p)
					continue
				}
				name, primed, ok := BoundHoleOf(h.Term)
				if !ok {
					parts = append(parts, p)
					continue
				}
				if primed && slices.Contains(binding, name) {
					return And{}, fmt.Errorf("%c%s' is bound by an exists, which has no value after the step", boundSigil, name)
				}
				text := string(boundSigil) + name
				if primed {
					text += "'"
				}
				parts = append(parts, Text(text))
			}
			out.Conjuncts = append(out.Conjuncts, normalAtom(Atom{Parts: parts}))
		case Exists:
			body, err := uncut(c.Body, append(slices.Clone(binding), c.Hint))
			if err != nil {
				return And{}, err
			}
			out.Conjuncts = append(out.Conjuncts, Exists{Hint: c.Hint, Type: c.Type, Body: body})
		case Builtin:
			for _, a := range c.Args {
				if name, primed, ok := BoundHoleOf(Root(a)); ok {
					if primed && slices.Contains(binding, name) {
						return And{}, fmt.Errorf("%c%s' is bound by an exists, which has no value after the step", boundSigil, name)
					}
					return And{}, fmt.Errorf("%c%s is bound by no exists", boundSigil, name)
				}
			}
			out.Conjuncts = append(out.Conjuncts, c)
		default:
			out.Conjuncts = append(out.Conjuncts, c)
		}
	}
	return out, nil
}

// BoundHoleOf is the name of the candidate bound hole t, ?name or ?name',
// and whether it is primed, ok false when t is none.
func BoundHoleOf(t Term) (name string, primed bool, ok bool) {
	f, isFree := t.(Free)
	if !isFree {
		return "", false, false
	}
	name, ok = strings.CutPrefix(f.Name, string(boundSigil))
	return name, f.Primed, ok
}

// FirstBoundHole is the name of the first bound hole ?name a's text writes, ok
// false when it writes none.
func FirstBoundHole(a Atom) (string, bool, error) {
	w, terms, err := Wire(a)
	if err != nil {
		return "", false, err
	}
	_, cut := CutBoundHoles(w, terms, EveryName)
	for _, t := range cut[len(terms):] {
		if name, _, ok := BoundHoleOf(t); ok {
			return name, true, nil
		}
	}
	return "", false, nil
}
