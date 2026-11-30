package golang

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/types"
)

// scope is what the clauses of one edge read: the state variables of its
// source, as fields of s, and the fields its event receives, as locals,
// recording which of those a translation used.
type scope struct {
	vars     map[string]bool
	received map[string]bool
	used     map[string]bool
}

func newScope(vars []string, received []string) *scope {
	sc := &scope{vars: map[string]bool{}, received: map[string]bool{}, used: map[string]bool{}}
	for _, v := range vars {
		sc.vars[v] = true
	}
	for _, f := range received {
		sc.received[f] = true
	}
	return sc
}

// term is t as a Go expression over the values before the step.
func (sc *scope) term(t clause.Term) (string, error) {
	switch t := t.(type) {
	case clause.Free:
		if t.Primed {
			return "", fmt.Errorf("%s' is read before the step is taken", t.Name)
		}
		if sc.received[t.Name] {
			sc.used[t.Name] = true
			return localName(t.Name), nil
		}
		if sc.vars[t.Name] {
			return "s." + memberName(t.Name), nil
		}
		return "", fmt.Errorf("%s is neither a state variable of the source nor a field received", t.Name)
	case clause.Lit:
		return literal(t)
	}
	return "", fmt.Errorf("the term %#v is not translated yet", t)
}

// literal is l as a Go constant: a number or a boolean as it is written,
// and a string quoted.
func literal(l clause.Lit) (string, error) {
	switch {
	case l.Text == "true" || l.Text == "false":
		return l.Text, nil
	case strings.HasPrefix(l.Text, `"`):
		var s string
		if err := json.Unmarshal([]byte(l.Text), &s); err != nil {
			return "", fmt.Errorf("the string %s: %w", l.Text, err)
		}
		return strconv.Quote(s), nil
	case strings.HasPrefix(l.Text, "[") || strings.HasPrefix(l.Text, "{"):
		return "", fmt.Errorf("the literal %s has no Go constant", l.Text)
	}
	return l.Text, nil
}

// guard is the conjunction g as a Go boolean expression, true for none.
func (sc *scope) guard(g clause.And) (string, error) {
	if len(g.Conjuncts) == 0 {
		return "true", nil
	}
	parts := make([]string, len(g.Conjuncts))
	for i, c := range g.Conjuncts {
		p, err := sc.condition(c)
		if err != nil {
			return "", err
		}
		parts[i] = p
	}
	return strings.Join(parts, " && "), nil
}

func (sc *scope) condition(f clause.Formula) (string, error) {
	b, ok := f.(clause.Builtin)
	if !ok {
		return "", fmt.Errorf("the conjunct %s is not translated yet", printed(f))
	}
	switch b.Op {
	case clause.OpEq, clause.OpNe:
		l, err := sc.term(b.Args[0])
		if err != nil {
			return "", err
		}
		r, err := sc.term(b.Args[1])
		if err != nil {
			return "", err
		}
		if b.Op == clause.OpNe {
			return fmt.Sprintf("!Equal(%s, %s)", l, r), nil
		}
		return fmt.Sprintf("Equal(%s, %s)", l, r), nil
	}
	return "", fmt.Errorf("the builtin %s is not translated yet", printed(f))
}

// assignments are the values post gives the state variables after the
// step, by name: each conjunct an equality of a primed variable and a term
// over the values before it.
func (sc *scope) assignments(post clause.And) (map[string]string, error) {
	out := map[string]string{}
	for _, c := range post.Conjuncts {
		b, ok := c.(clause.Builtin)
		if !ok || b.Op != clause.OpEq {
			return nil, fmt.Errorf("the conjunct %s is not translated yet", printed(c))
		}
		v, rhs, ok := assigned(b)
		if !ok {
			return nil, fmt.Errorf("the conjunct %s is not translated yet", printed(c))
		}
		if _, twice := out[v]; twice {
			return nil, fmt.Errorf("%s' is given twice", v)
		}
		e, err := sc.term(rhs)
		if err != nil {
			return nil, err
		}
		out[v] = e
	}
	return out, nil
}

// assigned is the variable an equality gives a value after the step, and
// the term it gives, when one side is a primed variable.
func assigned(b clause.Builtin) (string, clause.Term, bool) {
	for i, a := range b.Args {
		if f, ok := a.(clause.Free); ok && f.Primed {
			return f.Name, b.Args[1-i], true
		}
	}
	return "", nil, false
}

func printed(f clause.Formula) string {
	s, err := clause.Print(f)
	if err != nil {
		return fmt.Sprintf("%#v", f)
	}
	return s
}

// goType is t as a Go type: a named type by its name, which the program
// declares, any as any, and a map type as a Go map.
func goType(t types.Type) string {
	switch {
	case t.IsMap():
		return "map[" + goType(t.Key()) + "]" + goType(t.Val())
	case t.IsAny():
		return "any"
	}
	return t.Name()
}
