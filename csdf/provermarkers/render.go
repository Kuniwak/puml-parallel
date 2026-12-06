package provermarkers

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Render is the atom spelling form, its arguments primed as primed says.
// A literal of form is a value of the tagged encoding of the protocol
// (csdfbmc/protocol.py): an integer, a float, a string, a truth value,
// {"tuple": [...]} or {"map": [[KEY, VALUE], ...]} of literals, the keys
// strings.
func (g *Glue) Render(form rendering.Form, _ core.Role, primed []bool) (clause.AtomWire, error) {
	seq, err := g.top(form)
	if err != nil {
		return clause.AtomWire{}, fmt.Errorf("provermarkers.Render: %w", err)
	}
	text, holes := unflatten(seq)
	for _, h := range holes {
		if h >= len(primed) {
			return clause.AtomWire{}, fmt.Errorf("provermarkers.Render: the form reads an argument beyond the %d primed says", len(primed))
		}
	}
	return clause.AtomWire{Text: text, Holes: holes, Primed: append([]bool{}, primed...)}, nil
}

func (g *Glue) top(form any) ([]item, error) {
	name, args, err := markers.OnlyKey(form)
	if err != nil {
		return nil, err
	}
	switch name {
	case "and":
		return g.conjunction(args)
	case "atom":
		return flatten(args)
	}
	c, ok := markers.ByName(g.constructs, name)
	if !ok {
		names := make([]string, len(g.constructs))
		for i, c := range g.constructs {
			names[i] = c.Name
		}
		return nil, fmt.Errorf("no construct %q; the constructs are %s", name, strings.Join(names, ", "))
	}
	if c.Term {
		return nil, fmt.Errorf("the construct %s is a TERM, which does not stand as a conjunct", name)
	}
	return g.construct(c, args)
}

func (g *Glue) conjunction(args any) ([]item, error) {
	fs, err := markers.List(args)
	if err != nil {
		return nil, err
	}
	out := []item{}
	for i, f := range fs {
		if i > 0 {
			out = append(out, chars(" "+g.s.conjunction+" ")...)
		}
		inner, err := g.top(f)
		if err != nil {
			return nil, err
		}
		if name, _, _ := markers.OnlyKey(f); name == "and" || name == "atom" {
			inner = parenthesized(inner)
		}
		out = append(out, inner...)
	}
	return out, nil
}

// construct is the application of c's constant to args, its arguments in
// a FORM: the BINDINGS a list of the pairs of a hole and a TERM, the rest
// a list.
func (g *Glue) construct(c markers.Construct, args any) ([]item, error) {
	as, err := markers.Arguments(c, args)
	if err != nil {
		return nil, err
	}
	n := len(as)
	fixed, bindings := c.BindingsAt()
	if bindings && len(as) == fixed+1 {
		if as, err = markers.FlatBindings(as, fixed); err != nil {
			return nil, err
		}
	}
	shapes, ok := c.FlatShapes(len(as))
	if !ok || bindings && n != fixed+1 {
		return nil, fmt.Errorf("the construct %s takes no %d arguments", c.Name, n)
	}
	written := make([][]item, len(as))
	for i, a := range as {
		if written[i], err = g.arg(shapes[i], a); err != nil {
			return nil, err
		}
	}
	out := chars(c.Spelling)
	switch {
	case bindings:
		for _, w := range written[:fixed] {
			out = append(append(out, item{ch: " "}), w...)
		}
		var pairs [][]item
		for i := fixed; i+1 < len(written); i += 2 {
			pair := append(append([]item{{ch: "("}}, written[i]...), item{ch: ","}, item{ch: " "})
			pairs = append(pairs, append(append(pair, written[i+1]...), item{ch: ")"}))
		}
		out = append(append(out, item{ch: " "}), seqList(pairs)...)
	case c.Rest != "":
		for _, w := range written[:len(c.Shapes)] {
			out = append(append(out, item{ch: " "}), w...)
		}
		out = append(append(out, item{ch: " "}), seqList(written[len(c.Shapes):])...)
	default:
		for _, w := range written {
			out = append(append(out, item{ch: " "}), w...)
		}
	}
	return out, nil
}

func (g *Glue) arg(shape markers.Shape, a any) ([]item, error) {
	switch shape {
	case markers.ShapeTerm:
		return g.term(a)
	case markers.ShapeString:
		s, ok := a.(string)
		if !ok {
			return nil, fmt.Errorf("%v is not a name, which a marker writes as a string", a)
		}
		return chars(g.str(s)), nil
	case markers.ShapeHole:
		n, err := markers.Index(a)
		if err != nil {
			return nil, err
		}
		return []item{holeItem(n)}, nil
	case markers.ShapeHoles:
		return g.holes(a)
	case markers.ShapePairs:
		ps, err := markers.List(a)
		if err != nil {
			return nil, err
		}
		var items [][]item
		for _, p := range ps {
			pair, err := markers.List(p)
			if err != nil {
				return nil, err
			}
			if len(pair) != 2 {
				return nil, fmt.Errorf("%v is not a pair", p)
			}
			var hs [2]int
			for k := range hs {
				if hs[k], err = markers.Index(pair[k]); err != nil {
					return nil, err
				}
			}
			items = append(items, []item{{ch: "("}, holeItem(hs[0]), {ch: ","}, {ch: " "}, holeItem(hs[1]), {ch: ")"}})
		}
		return seqList(items), nil
	case markers.ShapeForm:
		inner, err := g.top(a)
		if err != nil {
			return nil, err
		}
		return parenthesized(inner), nil
	}
	return nil, fmt.Errorf("no shape %q", shape)
}

func (g *Glue) holes(a any) ([]item, error) {
	hs, err := markers.List(a)
	if err != nil {
		return nil, err
	}
	var items [][]item
	for _, h := range hs {
		n, err := markers.Index(h)
		if err != nil {
			return nil, err
		}
		items = append(items, []item{holeItem(n)})
	}
	return seqList(items), nil
}

func (g *Glue) term(t any) ([]item, error) {
	kind, v, err := markers.OnlyKey(t)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "arg":
		n, err := markers.Index(v)
		if err != nil {
			return nil, err
		}
		return []item{holeItem(n)}, nil
	case "value":
		lit, err := g.literal(v)
		if err != nil {
			return nil, err
		}
		return chars("(" + lit + ")"), nil
	case "index", "field":
		c, _ := markers.ByName(g.constructs, kind)
		inner, err := g.construct(c, v)
		if err != nil {
			return nil, err
		}
		return parenthesized(inner), nil
	case "term":
		inner, err := flatten(v)
		if err != nil {
			return nil, err
		}
		return parenthesized(inner), nil
	}
	return nil, fmt.Errorf("a term is an arg, a value, an index, a field or a term, not %v", t)
}

func parenthesized(inner []item) []item {
	return append(append([]item{{ch: "("}}, inner...), item{ch: ")"})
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

func noLiteral(v any) error {
	return fmt.Errorf("%v has no literal in the markers: a literal is an integer, a float, a string, a truth value, or {\"tuple\": [...]} or {\"map\": [[KEY, VALUE], ...]} of literals", v)
}

// literal is the val constructor spelling the literal v of the tagged
// encoding.
func (g *Glue) literal(v any) (string, error) {
	val := g.s.val
	switch x := v.(type) {
	case bool:
		return val + "ValBool " + g.truth(x), nil
	case string:
		return val + "ValString " + g.str(x), nil
	case int:
		return val + "ValInt " + signed(big.NewInt(int64(x))), nil
	case float64:
		return g.float(x)
	case json.Number:
		if clause.IsFloatText(string(x)) {
			f, err := strconv.ParseFloat(string(x), 64)
			if err != nil {
				return "", noLiteral(v)
			}
			return g.float(f)
		}
		n, ok := new(big.Int).SetString(string(x), 10)
		if !ok {
			return "", noLiteral(v)
		}
		return val + "ValInt " + signed(n), nil
	case map[string]any:
		if items, ok := x["tuple"].([]any); ok && len(x) == 1 {
			parts := make([]string, len(items))
			for i, e := range items {
				s, err := g.literal(e)
				if err != nil {
					return "", err
				}
				parts[i] = s
			}
			return val + "ValArray [" + strings.Join(parts, ", ") + "]", nil
		}
		if entries, ok := x["map"].([]any); ok && len(x) == 1 {
			return g.dict(v, entries)
		}
	}
	return "", noLiteral(v)
}

func (g *Glue) dict(v any, entries []any) (string, error) {
	values := map[string]any{}
	for _, e := range entries {
		kv, ok := e.([]any)
		if !ok || len(kv) != 2 {
			return "", noLiteral(v)
		}
		k, ok := kv[0].(string)
		if !ok {
			return "", noLiteral(v)
		}
		values[k] = kv[1]
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		s, err := g.literal(values[k])
		if err != nil {
			return "", err
		}
		parts[i] = "(" + g.str(k) + ", " + s + ")"
	}
	return g.s.val + "ValDict [" + strings.Join(parts, ", ") + "]", nil
}

func (g *Glue) float(f float64) (string, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", fmt.Errorf("%v has no literal in the markers", f)
	}
	neg, sig, exp := floatParts(f)
	return fmt.Sprintf("%sValFloat %s %d %s", g.s.val, g.truth(neg), sig, signed(big.NewInt(int64(exp)))), nil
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

// floatParts is f, finite, as (-1)^neg · sig · 2^exp in its canonical
// form (clause.FloatParts): sig odd, or sig and exp 0 of zero.
func floatParts(f float64) (bool, uint64, int) {
	if f == 0 {
		return false, 0, 0
	}
	frac, exp := math.Frexp(math.Abs(f))
	m := uint64(math.Ldexp(frac, 64))
	exp -= 64
	for m%2 == 0 {
		m /= 2
		exp++
	}
	return f < 0, m, exp
}

func signed(n *big.Int) string {
	if n.Sign() < 0 {
		return "(" + n.String() + ")"
	}
	return n.String()
}
