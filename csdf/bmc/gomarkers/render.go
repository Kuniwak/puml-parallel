package gomarkers

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/markers"
)

// Render is the source spelling form, each hole as the name _N.
func Render(form any) (string, error) {
	name, args, err := onlyKey(form)
	if err != nil {
		return "", err
	}
	switch name {
	case "and":
		fs, err := list(args)
		if err != nil {
			return "", err
		}
		parts := make([]string, len(fs))
		for i, f := range fs {
			if parts[i], err = operand(f); err != nil {
				return "", err
			}
		}
		return strings.Join(parts, " && "), nil
	case "atom":
		return atomSource(args)
	}
	c, ok := ConstructByName(name)
	if ok && c.Term {
		return "", fmt.Errorf("gomarkers.Render: the construct %s is a TERM, which does not stand as a conjunct", name)
	}
	if !ok {
		var names []string
		for _, c := range Constructs {
			if !c.Term {
				names = append(names, c.Name)
			}
		}
		return "", fmt.Errorf("gomarkers.Render: no construct %q; the constructs are %s", name, strings.Join(names, ", "))
	}
	return call(c, args, form)
}

// call is the marker of c over args, the arguments of form.
func call(c Construct, args any, form any) (string, error) {
	name := c.Name
	as, err := markers.Arguments(c, args)
	if err != nil {
		return "", fmt.Errorf("gomarkers.Render: %w", err)
	}
	if fixed, ok := c.BindingsAt(); ok && len(as) == fixed+1 {
		if as, err = markers.FlatBindings(as, fixed); err != nil {
			return "", fmt.Errorf("gomarkers.Render: %w", err)
		}
	}
	shapes, ok := c.FlatShapes(len(as))
	if !ok {
		return "", fmt.Errorf("gomarkers.Render: the construct %s takes no %d arguments: %v", name, len(as), form)
	}
	written := make([]string, len(as))
	for i, a := range as {
		if written[i], err = renderArg(shapes[i], a); err != nil {
			return "", err
		}
	}
	return Package + "." + c.Spelling + "(" + strings.Join(written, ", ") + ")", nil
}

func renderArg(s Shape, a any) (string, error) {
	switch s {
	case ShapeTerm:
		return term(a)
	case ShapeString:
		str, ok := a.(string)
		if !ok {
			return "", fmt.Errorf("gomarkers.Render: %v is not a name, which a marker writes as a string", a)
		}
		return strconv.Quote(str), nil
	case ShapeHole:
		return holeOf(a)
	case ShapeHoles:
		return namesOf(a)
	case ShapePairs:
		ps, err := list(a)
		if err != nil {
			return "", err
		}
		written := make([]string, len(ps))
		for i, p := range ps {
			pair, err := list(p)
			if err != nil {
				return "", err
			}
			if len(pair) != 2 {
				return "", fmt.Errorf("gomarkers.Render: %v is not a pair", p)
			}
			if written[i], err = namesOf(p); err != nil {
				return "", err
			}
		}
		return Package + "." + pairsSpelling + "(" + strings.Join(written, ", ") + ")", nil
	case ShapeForm:
		return Render(a)
	}
	return "", fmt.Errorf("gomarkers.Render: no shape %q", s)
}

func namesOf(a any) (string, error) {
	hs, err := list(a)
	if err != nil {
		return "", err
	}
	written := make([]string, len(hs))
	for i, h := range hs {
		if written[i], err = holeOf(h); err != nil {
			return "", err
		}
	}
	return Package + "." + namesSpelling + "(" + strings.Join(written, ", ") + ")", nil
}

// operand is form as an operand of &&: in parentheses when it binds more
// loosely.
func operand(form any) (string, error) {
	source, err := Render(form)
	if err != nil {
		return "", err
	}
	name, _, _ := onlyKey(form)
	if name == "and" || name == "atom" && loose(source) {
		return "(" + source + ")", nil
	}
	return source, nil
}

// loose says whether source binds as loosely as && or more, or is no one
// expression.
func loose(source string) bool {
	e, err := parser.ParseExpr(source)
	if err != nil {
		return true
	}
	b, ok := e.(*ast.BinaryExpr)
	return ok && (b.Op == token.LAND || b.Op == token.LOR)
}

func term(t any) (string, error) {
	kind, v, err := onlyKey(t)
	if err != nil {
		return "", err
	}
	switch kind {
	case "arg":
		return holeOf(v)
	case "value":
		return literalSource(v)
	case "index", "field":
		c, _ := ConstructByName(kind)
		return call(c, v, t)
	case "term":
		source, err := atomSource(v)
		if err != nil {
			return "", err
		}
		if _, err := parser.ParseExpr(source); err != nil {
			return "(" + source + ")", nil
		}
		return source, nil
	}
	return "", fmt.Errorf("gomarkers.Render: a term is an arg, a value, an index, a field or a term, not %v", t)
}

func literalSource(v any) (string, error) {
	switch v := v.(type) {
	case bool:
		return Package + ".Bool(" + strconv.FormatBool(v) + ")", nil
	case json.Number:
		if clause.IsFloatText(string(v)) {
			f, err := v.Float64()
			if err != nil {
				return "", fmt.Errorf("gomarkers.Render: %w", err)
			}
			return Package + ".Float(" + clause.CanonicalFloat(f) + ")", nil
		}
		if _, err := v.Int64(); err != nil {
			return "", fmt.Errorf("gomarkers.Render: %s has no literal in the markers: an integer is of 64 bits", v)
		}
		return Package + ".Int(" + string(v) + ")", nil
	case int:
		return Package + ".Int(" + strconv.Itoa(v) + ")", nil
	case int64:
		return Package + ".Int(" + strconv.FormatInt(v, 10) + ")", nil
	case float64:
		return Package + ".Float(" + clause.CanonicalFloat(v) + ")", nil
	case string:
		return Package + ".Str(" + strconv.Quote(v) + ")", nil
	case []any:
		written := make([]string, len(v))
		for i, e := range v {
			var err error
			if written[i], err = literalSource(e); err != nil {
				return "", err
			}
		}
		return Package + ".Tup(" + strings.Join(written, ", ") + ")", nil
	case map[string]any:
		keys := slices.Sorted(func(yield func(string) bool) {
			for k := range v {
				if !yield(k) {
					return
				}
			}
		})
		written := make([]string, 0, 2*len(v))
		for _, k := range keys {
			value, err := literalSource(v[k])
			if err != nil {
				return "", err
			}
			written = append(written, Package+".Str("+strconv.Quote(k)+")", value)
		}
		return Package + ".Dict(" + strings.Join(written, ", ") + ")", nil
	}
	return "", fmt.Errorf("gomarkers.Render: %v has no literal in the markers: a literal is an integer, a float, a string, a truth value, or a tuple or a map of literals", v)
}

func holeOf(i any) (string, error) {
	n, err := Index(i)
	if err != nil {
		return "", err
	}
	return "_" + strconv.Itoa(n), nil
}

// Index is the index of an argument i is, an int or a number as
// encoding/json decodes it.
func Index(i any) (int, error) {
	n, err := markers.Index(i)
	if err != nil {
		return 0, fmt.Errorf("gomarkers: %w", err)
	}
	return n, nil
}

func atomSource(a any) (string, error) {
	obj, ok := a.(map[string]any)
	if !ok {
		return "", fmt.Errorf("gomarkers.Render: an atom is an object of text and holes, not %v", a)
	}
	text, err := texts(obj["text"])
	if err != nil {
		return "", err
	}
	hs, err := list(obj["holes"])
	if err != nil {
		return "", err
	}
	if len(text) != len(hs)+1 {
		return "", fmt.Errorf("gomarkers.Render: an atom has one piece of text more than holes: %v", a)
	}
	holes := make([]int, len(hs))
	for i, h := range hs {
		if holes[i], err = Index(h); err != nil {
			return "", err
		}
	}
	return Source(text, holes), nil
}

func texts(x any) ([]string, error) {
	switch x := x.(type) {
	case []string:
		return x, nil
	case []any:
		out := make([]string, len(x))
		for i, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("gomarkers.Render: the text of an atom is strings, not %v", x)
			}
			out[i] = s
		}
		return out, nil
	}
	return nil, fmt.Errorf("gomarkers.Render: the text of an atom is strings, not %v", x)
}

func onlyKey(form any) (string, any, error) {
	k, v, err := markers.OnlyKey(form)
	if err != nil {
		return "", nil, fmt.Errorf("gomarkers.Render: %w", err)
	}
	return k, v, nil
}

// list is x, a list of a form, as a []any.
func list(x any) ([]any, error) {
	out, err := markers.List(x)
	if err != nil {
		return nil, fmt.Errorf("gomarkers.Render: %w", err)
	}
	return out, nil
}
