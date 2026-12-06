package provermarkers

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/pyjson"
)

// Render is the ATOM spelling form, its arguments primed as primed says.
func (g *Glue) Render(form, primed pyjson.Value) (pyjson.Value, error) {
	seq, err := g.top(form)
	if err != nil {
		return nil, err
	}
	text, holes := unflatten(seq)
	return atomOf(text, holes, primed)
}

// atomOf is the ATOM of the pieces text, the holes between them reading
// the arguments holes says, the arguments primed as primed says.
func atomOf(text, holes pyjson.List, primed pyjson.Value) (pyjson.Value, error) {
	if len(holes) > 0 {
		n, err := pyjson.Len(primed)
		if err != nil {
			return nil, err
		}
		for _, h := range holes {
			if h.(*big.Int).Cmp(big.NewInt(int64(n))) >= 0 {
				return nil, pyjson.Errorf("ValueError", "the form reads an argument beyond the %d primed says", n)
			}
		}
	}
	ps, err := pyjson.Iter(primed)
	if err != nil {
		return nil, err
	}
	return pyjson.NewObject("text", text, "holes", holes, "primed", pyjson.List(append([]pyjson.Value{}, ps...))), nil
}

func (g *Glue) top(form pyjson.Value) ([]item, error) {
	name, err := onlyKey(form)
	if err != nil {
		return nil, err
	}
	switch name {
	case "and":
		return g.conjunction(get(form, "and"))
	case "atom":
		return flatten(get(form, "atom"))
	}
	if c, ok := g.byName[name]; ok && c.term {
		return nil, pyjson.Errorf("ValueError", "the construct %s is a TERM, which does not stand as a conjunct", name)
	}
	return g.construct(name, get(form, name))
}

func (g *Glue) conjunction(forms pyjson.Value) ([]item, error) {
	fs, err := list(forms)
	if err != nil {
		return nil, err
	}
	out := []item{}
	for i, f := range fs {
		if i > 0 {
			out = append(out, chars(" "+g.s.conjunction+" ")...)
		}
		name, err := onlyKey(f)
		if err != nil {
			return nil, err
		}
		inner, err := g.top(f)
		if err != nil {
			return nil, err
		}
		if name == "and" || name == "atom" {
			out = append(out, item{ch: "("})
			out = append(out, inner...)
			out = append(out, item{ch: ")"})
		} else {
			out = append(out, inner...)
		}
	}
	return out, nil
}

func (g *Glue) construct(name string, raw pyjson.Value) ([]item, error) {
	c, ok := g.byName[name]
	if !ok {
		return nil, pyjson.Errorf("ValueError", "no construct %s; the constructs are %s", pyjson.StrRepr(name), strings.Join(g.names, ", "))
	}
	var args []pyjson.Value
	if c.fields == nil {
		l, err := list(raw)
		if err != nil {
			return nil, err
		}
		args = l
	} else {
		for _, f := range c.fields {
			v, err := pyjson.GetItem(raw, f)
			if err != nil {
				return nil, err
			}
			args = append(args, v)
		}
	}
	n := len(c.shapes)
	fixed, rest := args, []pyjson.Value{}
	if len(args) > n {
		fixed, rest = args[:n], args[n:]
	}
	if len(fixed) < n || (!c.hasRest && len(rest) > 0) || (c.hasRest && len(rest) < c.least) {
		return nil, pyjson.Errorf("ValueError", "the construct %s takes no %d arguments", name, len(args))
	}
	out := chars(c.spellings[g.prover])
	for i, shape := range c.shapes {
		a, err := g.arg(shape, fixed[i])
		if err != nil {
			return nil, err
		}
		out = append(append(out, item{ch: " "}), a...)
	}
	if c.hasRest {
		var items [][]item
		for _, a := range rest {
			x, err := g.arg(c.rest, a)
			if err != nil {
				return nil, err
			}
			items = append(items, x)
		}
		out = append(append(out, item{ch: " "}), seqList(items)...)
	}
	return out, nil
}

func (g *Glue) arg(shape string, a pyjson.Value) ([]item, error) {
	switch shape {
	case argTerm:
		kind, err := onlyKey(a)
		if err != nil {
			return nil, err
		}
		switch kind {
		case "arg":
			n, err := index(get(a, "arg"))
			if err != nil {
				return nil, err
			}
			return []item{holeItem(n)}, nil
		case "value":
			lit, err := g.literal(get(a, "value"))
			if err != nil {
				return nil, err
			}
			return chars("(" + lit + ")"), nil
		case "index", "field":
			inner, err := g.construct(kind, get(a, kind))
			if err != nil {
				return nil, err
			}
			return parenthesized(inner), nil
		case "term":
			inner, err := flatten(get(a, "term"))
			if err != nil {
				return nil, err
			}
			return parenthesized(inner), nil
		}
		return nil, pyjson.Errorf("ValueError", "a term is an arg, a value, an index, a field or a term, not %s", pyjson.Repr(a))
	case argString:
		s, ok := a.(string)
		if !ok {
			return nil, pyjson.Errorf("ValueError", "%s is not a name, which a marker writes as a string", pyjson.Repr(a))
		}
		return chars(g.str(s)), nil
	case argHole:
		n, err := index(a)
		if err != nil {
			return nil, err
		}
		return []item{holeItem(n)}, nil
	case argHoles:
		hs, err := list(a)
		if err != nil {
			return nil, err
		}
		var items [][]item
		for _, h := range hs {
			n, err := index(h)
			if err != nil {
				return nil, err
			}
			items = append(items, []item{holeItem(n)})
		}
		return seqList(items), nil
	case argPairs:
		ps, err := list(a)
		if err != nil {
			return nil, err
		}
		var items [][]item
		for _, p := range ps {
			var pair [2]*big.Int
			for k := range pair {
				x, err := pyjson.GetItem(p, big.NewInt(int64(k)))
				if err != nil {
					return nil, err
				}
				if pair[k], err = index(x); err != nil {
					return nil, err
				}
			}
			items = append(items, []item{{ch: "("}, holeItem(pair[0]), {ch: ","}, {ch: " "}, holeItem(pair[1]), {ch: ")"}})
		}
		return seqList(items), nil
	case argBindings:
		bs, err := list(a)
		if err != nil {
			return nil, err
		}
		var items [][]item
		for _, b := range bs {
			h, err := pyjson.GetItem(b, "hole")
			if err != nil {
				return nil, err
			}
			n, err := index(h)
			if err != nil {
				return nil, err
			}
			t, err := pyjson.GetItem(b, "term")
			if err != nil {
				return nil, err
			}
			term, err := g.arg(argTerm, t)
			if err != nil {
				return nil, err
			}
			x := append([]item{{ch: "("}, holeItem(n), {ch: ","}, {ch: " "}}, term...)
			items = append(items, append(x, item{ch: ")"}))
		}
		return seqList(items), nil
	case argForm:
		inner, err := g.top(a)
		if err != nil {
			return nil, err
		}
		return parenthesized(inner), nil
	}
	return nil, pyjson.Errorf("ValueError", "no shape %s", pyjson.StrRepr(shape))
}

func parenthesized(inner []item) []item {
	out := append([]item{{ch: "("}}, inner...)
	return append(out, item{ch: ")"})
}

func seqList(items [][]item) []item {
	out := []item{{ch: "["}}
	for i, x := range items {
		if i > 0 {
			out = append(out, item{ch: ","}, item{ch: " "})
		}
		out = append(out, x...)
	}
	return append(out, item{ch: "]"})
}

func (g *Glue) literal(v pyjson.Value) (string, error) {
	val := g.s.val
	switch x := v.(type) {
	case bool:
		return val + "ValBool " + g.truth(x), nil
	case *big.Int:
		return val + "ValInt " + signed(x), nil
	case float64:
		neg, sig, exp, err := floatParts(x)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%sValFloat %s %s %s", val, g.truth(neg), sig.String(), signed(big.NewInt(int64(exp)))), nil
	case string:
		return val + "ValString " + g.str(x), nil
	case pyjson.Tuple:
		parts := make([]string, len(x))
		for i, e := range x {
			s, err := g.literal(e)
			if err != nil {
				return "", err
			}
			parts[i] = s
		}
		return val + "ValArray [" + strings.Join(parts, ", ") + "]", nil
	case *pyjson.Map:
		return g.dict(v, x.Entries)
	case *pyjson.Instance:
		return g.dict(v, x.Entries)
	}
	return "", noLiteral(v)
}

func noLiteral(v pyjson.Value) error {
	return pyjson.Errorf("ValueError", "%s has no literal in the markers: a literal is an integer, a float, a string, a truth value, or an array or an object of literals", pyjson.Repr(v))
}

func (g *Glue) dict(v pyjson.Value, entries []pyjson.Entry) (string, error) {
	sorted := append([]pyjson.Entry{}, entries...)
	for _, e := range sorted {
		if _, ok := e.Key.(string); !ok {
			return "", noLiteral(v)
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Key.(string) < sorted[j].Key.(string) })
	parts := make([]string, len(sorted))
	for i, e := range sorted {
		s, err := g.literal(e.Value)
		if err != nil {
			return "", err
		}
		parts[i] = "(" + g.str(e.Key.(string)) + ", " + s + ")"
	}
	return g.s.val + "ValDict [" + strings.Join(parts, ", ") + "]", nil
}

func (g *Glue) truth(b bool) string {
	if b {
		return g.s.true_
	}
	return g.s.false_
}

func (g *Glue) str(s string) string {
	if g.prover == "isabelle" {
		if isabelleQuotable(s) {
			return "''" + s + "''"
		}
		parts := []string{}
		for _, b := range []byte(s) {
			parts = append(parts, fmt.Sprintf("CHR 0x%02X", b))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case escaped(r):
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// floatParts is f as (-1)^neg · sig · 2^exp in its canonical form
// (clause.FloatParts).
func floatParts(f float64) (bool, *big.Int, int, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return false, nil, 0, pyjson.Errorf("ValueError", "%s has no literal in the markers", pyjson.FloatRepr(f))
	}
	if f == 0 {
		return false, new(big.Int), 0, nil
	}
	frac, exp := math.Frexp(math.Abs(f))
	m := uint64(math.Ldexp(frac, 64))
	exp -= 64
	for m%2 == 0 {
		m /= 2
		exp++
	}
	return f < 0, new(big.Int).SetUint64(m), exp, nil
}

func signed(n *big.Int) string {
	if n.Sign() < 0 {
		return "(" + n.String() + ")"
	}
	return n.String()
}
