package provermarkers

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

// piece is a character of an atom's text, or a hole, the argument it reads.
type piece struct {
	r      rune
	hole   pyvalue.Int
	isHole bool
}

type seq []piece

func chars(s string) seq {
	var out seq
	for _, r := range s {
		out = append(out, piece{r: r})
	}
	return out
}

func holeOf(i pyvalue.Int) piece { return piece{hole: i, isHole: true} }

// Render is the atom spelling form, its arguments primed as primed says,
// as the proof glues answer render.
func (m *Markers) Render(form, primed any) (*pyvalue.Object, error) {
	s, err := m.top(form)
	if err != nil {
		return nil, err
	}
	text, holes := unflatten(s)
	return atomOf(text, holes, primed)
}

// atomOf is the ATOM of the pieces text and the holes between them, its
// arguments primed as primed says (csdfbmc.protocol.atom_of).
func atomOf(text pyvalue.List, holes pyvalue.List, primed any) (*pyvalue.Object, error) {
	for _, h := range holes {
		n, err := pyvalue.Length(primed)
		if err != nil {
			return nil, err
		}
		if h.(pyvalue.Int).N.Cmp(big.NewInt(int64(n))) >= 0 {
			return nil, pyvalue.ValueError("the form reads an argument beyond the %d primed says", n)
		}
	}
	ps, err := pyvalue.Items(primed)
	if err != nil {
		return nil, err
	}
	return pyvalue.Obj("text", text, "holes", holes, "primed", pyvalue.List(slices.Clone(ps))), nil
}

func (m *Markers) top(form any) (seq, error) {
	name, x, err := onlyKey(form)
	if err != nil {
		return nil, err
	}
	switch name {
	case "and":
		return m.conjunction(x)
	case "atom":
		return flatten(x)
	}
	if c, ok := m.byName[name]; ok && c.Term {
		return nil, pyvalue.ValueError("the construct %s is a TERM, which does not stand as a conjunct", name)
	}
	return m.construct(name, x)
}

func (m *Markers) conjunction(forms any) (seq, error) {
	fs, err := asList(forms)
	if err != nil {
		return nil, err
	}
	var out seq
	for i, f := range fs {
		if i > 0 {
			out = append(out, chars(" "+m.syntax.conjunction+" ")...)
		}
		name, _, err := onlyKey(f)
		if err != nil {
			return nil, err
		}
		s, err := m.top(f)
		if err != nil {
			return nil, err
		}
		if name == "and" || name == "atom" {
			s = slices.Concat(chars("("), s, chars(")"))
		}
		out = append(out, s...)
	}
	return out, nil
}

func (m *Markers) construct(name string, x any) (seq, error) {
	c, ok := m.byName[name]
	if !ok {
		return nil, pyvalue.ValueError("no construct %s; the constructs are %s", pyvalue.StrRepr(name), m.names)
	}
	var args []any
	if c.Fields == nil {
		xs, err := asList(x)
		if err != nil {
			return nil, err
		}
		args = xs
	} else {
		for _, f := range c.Fields {
			a, err := pyvalue.Item(x, f)
			if err != nil {
				return nil, err
			}
			args = append(args, a)
		}
	}
	n := len(c.Shapes)
	if len(args) < n || (c.Rest == "" && len(args) > n) || (c.Rest != "" && len(args)-n < c.Least) {
		return nil, pyvalue.ValueError("the construct %s takes no %d arguments", name, len(args))
	}
	out := chars(c.Spellings[string(m.prover)])
	for k, shape := range c.Shapes {
		s, err := m.arg(shape, args[k])
		if err != nil {
			return nil, err
		}
		out = append(append(out, chars(" ")...), s...)
	}
	if c.Rest != "" {
		var items []seq
		for _, a := range args[n:] {
			s, err := m.arg(c.Rest, a)
			if err != nil {
				return nil, err
			}
			items = append(items, s)
		}
		out = append(append(out, chars(" ")...), seqList(items)...)
	}
	return out, nil
}

func (m *Markers) arg(shape string, a any) (seq, error) {
	switch shape {
	case shapeTerm:
		kind, x, err := onlyKey(a)
		if err != nil {
			return nil, err
		}
		switch kind {
		case "arg":
			i, err := index(x)
			if err != nil {
				return nil, err
			}
			return seq{holeOf(i)}, nil
		case "value":
			l, err := m.literal(x)
			if err != nil {
				return nil, err
			}
			return chars("(" + l + ")"), nil
		case "index", "field":
			s, err := m.construct(kind, x)
			if err != nil {
				return nil, err
			}
			return slices.Concat(chars("("), s, chars(")")), nil
		case "term":
			s, err := flatten(x)
			if err != nil {
				return nil, err
			}
			return slices.Concat(chars("("), s, chars(")")), nil
		}
		return nil, pyvalue.ValueError("a term is an arg, a value, an index, a field or a term, not %s", pyvalue.Repr(a))
	case shapeString:
		s, ok := a.(string)
		if !ok {
			return nil, pyvalue.ValueError("%s is not a name, which a marker writes as a string", pyvalue.Repr(a))
		}
		return chars(m.string(s)), nil
	case shapeHole:
		i, err := index(a)
		if err != nil {
			return nil, err
		}
		return seq{holeOf(i)}, nil
	case shapeHoles:
		xs, err := asList(a)
		if err != nil {
			return nil, err
		}
		var items []seq
		for _, h := range xs {
			i, err := index(h)
			if err != nil {
				return nil, err
			}
			items = append(items, seq{holeOf(i)})
		}
		return seqList(items), nil
	case shapePairs:
		xs, err := asList(a)
		if err != nil {
			return nil, err
		}
		var items []seq
		for _, p := range xs {
			var pair [2]pyvalue.Int
			for k := range pair {
				h, err := subscript(p, k)
				if err != nil {
					return nil, err
				}
				if pair[k], err = index(h); err != nil {
					return nil, err
				}
			}
			items = append(items, slices.Concat(chars("("), seq{holeOf(pair[0])}, chars(", "), seq{holeOf(pair[1])}, chars(")")))
		}
		return seqList(items), nil
	case shapeBindings:
		xs, err := asList(a)
		if err != nil {
			return nil, err
		}
		var items []seq
		for _, b := range xs {
			h, err := pyvalue.Item(b, "hole")
			if err != nil {
				return nil, err
			}
			i, err := index(h)
			if err != nil {
				return nil, err
			}
			t, err := pyvalue.Item(b, "term")
			if err != nil {
				return nil, err
			}
			s, err := m.arg(shapeTerm, t)
			if err != nil {
				return nil, err
			}
			items = append(items, slices.Concat(chars("("), seq{holeOf(i)}, chars(", "), s, chars(")")))
		}
		return seqList(items), nil
	case shapeForm:
		s, err := m.top(a)
		if err != nil {
			return nil, err
		}
		return slices.Concat(chars("("), s, chars(")")), nil
	}
	return nil, pyvalue.ValueError("no shape %s", pyvalue.StrRepr(shape))
}

func seqList(items []seq) seq {
	out := chars("[")
	for k, item := range items {
		if k > 0 {
			out = append(out, chars(", ")...)
		}
		out = append(out, item...)
	}
	return append(out, chars("]")...)
}

// literal is the value v as the skeleton's val constructors spell it.
func (m *Markers) literal(v any) (string, error) {
	val := m.syntax.val
	switch x := v.(type) {
	case bool:
		return fmt.Sprintf("%sValBool %s", val, m.truth(x)), nil
	case pyvalue.Int:
		return fmt.Sprintf("%sValInt %s", val, signed(x.N)), nil
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return "", pyvalue.ValueError("%s has no literal in the markers", pyvalue.Repr(x))
		}
		neg, sig, exp := floatParts(x)
		return fmt.Sprintf("%sValFloat %s %d %s", val, m.truth(neg), sig, signed(big.NewInt(int64(exp)))), nil
	case string:
		return fmt.Sprintf("%sValString %s", val, m.string(x)), nil
	case pyvalue.List, pyvalue.Tuple:
		var xs []any
		if l, ok := x.(pyvalue.List); ok {
			xs = l
		} else {
			xs = x.(pyvalue.Tuple)
		}
		parts := make([]string, len(xs))
		for k, e := range xs {
			l, err := m.literal(e)
			if err != nil {
				return "", err
			}
			parts[k] = l
		}
		return fmt.Sprintf("%sValArray [%s]", val, strings.Join(parts, ", ")), nil
	case pyvalue.Mapping, pyvalue.Instance:
		mapping, ok := x.(pyvalue.Mapping)
		if !ok {
			mapping = x.(pyvalue.Instance).Fields()
		}
		keys := make([]string, len(mapping.Keys))
		byKey := map[string]any{}
		for k, key := range mapping.Keys {
			s, ok := key.(string)
			if !ok {
				return "", m.noLiteral(v)
			}
			keys[k] = s
			byKey[s] = mapping.Vals[k]
		}
		slices.Sort(keys)
		entries := make([]string, len(keys))
		for k, key := range keys {
			l, err := m.literal(byKey[key])
			if err != nil {
				return "", err
			}
			entries[k] = fmt.Sprintf("(%s, %s)", m.string(key), l)
		}
		return fmt.Sprintf("%sValDict [%s]", val, strings.Join(entries, ", ")), nil
	}
	return "", m.noLiteral(v)
}

func (m *Markers) noLiteral(v any) error {
	return pyvalue.ValueError("%s has no literal in the markers: a literal is an integer, a float, a string, a truth value, or an array or an object of literals", pyvalue.Repr(v))
}

func (m *Markers) truth(b bool) string {
	if b {
		return m.syntax.true
	}
	return m.syntax.false
}

// string is s as the prover writes it in the markers.
func (m *Markers) string(s string) string {
	if m.prover == target.NameIsabelle {
		if isabelleQuotable(s) {
			return "''" + s + "''"
		}
		var bytes []string
		for _, b := range []byte(s) {
			bytes = append(bytes, fmt.Sprintf("CHR 0x%02X", b))
		}
		return "[" + strings.Join(bytes, ", ") + "]"
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteRune('\\')
			b.WriteRune(r)
		case escaped(r):
			fmt.Fprintf(&b, "\\x%02x", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// isabelleQuotable says whether s is written as ”s” in Isabelle:
// printable ASCII but quotes and backslashes.
func isabelleQuotable(s string) bool {
	for _, r := range s {
		if r < ' ' || r > '~' || r == '\'' || r == '\\' {
			return false
		}
	}
	return true
}

// escaped says whether a Lean string writes r as \xhh: a control character.
func escaped(r rune) bool { return r < 0x20 || r == 0x7f }

// floatParts is the finite f as (-1)^neg · sig · 2^exp, sig odd or f zero.
func floatParts(f float64) (bool, uint64, int) {
	if f == 0 {
		return false, 0, 0
	}
	frac, exp := math.Frexp(math.Abs(f))
	sig := uint64(math.Ldexp(frac, 53))
	exp -= 53
	for sig%2 == 0 {
		sig /= 2
		exp++
	}
	return f < 0, sig, exp
}

func signed(n *big.Int) string {
	if n.Sign() < 0 {
		return "(" + n.String() + ")"
	}
	return n.String()
}

// flatten is the text of atom as its characters, each hole the argument
// it reads.
func flatten(atom any) (seq, error) {
	text, err := pyvalue.Item(atom, "text")
	if err != nil {
		return nil, err
	}
	holes, err := pyvalue.Item(atom, "holes")
	if err != nil {
		return nil, err
	}
	nt, err := pyvalue.Length(text)
	if err != nil {
		return nil, err
	}
	nh, err := pyvalue.Length(holes)
	if err != nil {
		return nil, err
	}
	if nt != nh+1 {
		return nil, pyvalue.ValueError("an atom has one piece of text more than it has holes, not %d pieces for %d holes", nt, nh)
	}
	first, err := subscript(text, 0)
	if err != nil {
		return nil, err
	}
	out, err := textChars(first)
	if err != nil {
		return nil, err
	}
	hs, err := pyvalue.Items(holes)
	if err != nil {
		return nil, err
	}
	ts, err := pyvalue.Items(text)
	if err != nil {
		return nil, err
	}
	for k, h := range hs {
		if k+1 >= len(ts) {
			break
		}
		i, err := index(h)
		if err != nil {
			return nil, err
		}
		s, err := textChars(ts[k+1])
		if err != nil {
			return nil, err
		}
		out = append(append(out, holeOf(i)), s...)
	}
	return out, nil
}

// textChars is the piece of text x as its characters.
func textChars(x any) (seq, error) {
	s, ok := x.(string)
	if !ok {
		return nil, pyvalue.TypeError("a piece of an atom's text is a string")
	}
	return chars(s), nil
}

// unflatten is the pieces of text of s and the holes between them.
func unflatten(s seq) (pyvalue.List, pyvalue.List) {
	text, holes := pyvalue.List{}, pyvalue.List{}
	var b strings.Builder
	for _, p := range s {
		if p.isHole {
			text = append(text, b.String())
			holes = append(holes, p.hole)
			b.Reset()
			continue
		}
		b.WriteRune(p.r)
	}
	return append(text, b.String()), holes
}

// shown is the text of s with its holes as $0, $1, ….
func shown(s seq) string {
	var b strings.Builder
	for _, p := range s {
		if p.isHole {
			b.WriteString("$" + p.hole.N.String())
			continue
		}
		b.WriteRune(p.r)
	}
	return b.String()
}

// index is i as the index of an argument.
func index(i any) (pyvalue.Int, error) {
	if n, ok := i.(pyvalue.Int); ok && n.N.Sign() >= 0 {
		return n, nil
	}
	return pyvalue.Int{}, pyvalue.ValueError("%s is not the index of an argument", pyvalue.Repr(i))
}

// subscript is v[i] of an integer index.
func subscript(v any, i int) (any, error) {
	switch x := v.(type) {
	case pyvalue.List:
		if i < len(x) {
			return x[i], nil
		}
		return nil, &pyvalue.Error{Class: "IndexError", Msg: "list index out of range"}
	case string:
		rs := []rune(x)
		if i < len(rs) {
			return string(rs[i]), nil
		}
		return nil, &pyvalue.Error{Class: "IndexError", Msg: "string index out of range"}
	case *pyvalue.Object:
		return nil, &pyvalue.Error{Class: "KeyError", Msg: fmt.Sprint(i)}
	}
	return nil, pyvalue.TypeError("'%s' object is not subscriptable", pyvalue.TypeName(v))
}

func onlyKey(form any) (string, any, error) {
	if o, ok := form.(*pyvalue.Object); ok && len(o.Keys) == 1 {
		return o.Keys[0], o.Vals[0], nil
	}
	return "", nil, pyvalue.ValueError("a form or a term is an object of one key, not %s", pyvalue.Repr(form))
}

func asList(args any) ([]any, error) {
	if xs, ok := args.(pyvalue.List); ok {
		return xs, nil
	}
	return nil, pyvalue.ValueError("the arguments of a construct are a list, not %s", pyvalue.Repr(args))
}
