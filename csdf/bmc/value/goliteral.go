package value

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// GoLiteral is v as the Go glue spells a literal of it
// (docs/glues/go.md, Literals and constructors): an integer, a float, a
// string and a truth value as Go writes their literals, a float always
// with a point or an exponent; null None; a tuple, a set and a map by the
// constructors Tup, SetOf and Dict of csdf/bmc/spec, a set and a map in
// the order v was built. A value of no such literal, a rec, an instance
// or a value left out, is an error.
func GoLiteral(v *Value) (string, error) {
	switch v.Kind() {
	case KindNull:
		return "None", nil
	case KindBool:
		return strconv.FormatBool(v.Truth()), nil
	case KindInt:
		return v.BigInt().String(), nil
	case KindFloat:
		s := strconv.FormatFloat(v.Float64(), 'g', -1, 64)
		if !strings.ContainsAny(s, ".e") {
			s += ".0"
		}
		return s, nil
	case KindString:
		return strconv.Quote(v.Str()), nil
	case KindTuple:
		return goCall("Tup", v.elems)
	case KindSet:
		return goCall("SetOf", slices.Collect(v.Members()))
	case KindMap:
		var kvs []*Value
		for k, x := range v.InOrder() {
			kvs = append(kvs, k, x)
		}
		return goCall("Dict", kvs)
	}
	return "", fmt.Errorf("value.GoLiteral: the Go glue has no literal of a %v", v.Kind())
}

// goCall is the call of the constructor name of the literals of args.
func goCall(name string, args []*Value) (string, error) {
	texts := make([]string, len(args))
	for i, a := range args {
		t, err := GoLiteral(a)
		if err != nil {
			return "", err
		}
		texts[i] = t
	}
	return name + "(" + strings.Join(texts, ", ") + ")", nil
}

// ParseGoLiteral reads text as GoLiteral writes a value, as Go parses an
// expression: a literal gives its value; an identifier that is no literal,
// neither true, false nor None, gives name true, a field's name standing
// for any value as a trace writes it (docs/SYNTAX.md); anything else is an
// error.
func ParseGoLiteral(text string) (v *Value, name bool, err error) {
	x, err := parser.ParseExpr(text)
	if err != nil {
		return nil, false, fmt.Errorf("value.ParseGoLiteral: %q: %w", text, err)
	}
	if id, ok := x.(*ast.Ident); ok && !isLiteralIdent(id.Name) {
		return nil, true, nil
	}
	v, err = goLiteralOf(x)
	if err != nil {
		return nil, false, fmt.Errorf("value.ParseGoLiteral: %q: %w", text, err)
	}
	return v, false, nil
}

// isLiteralIdent says the identifier s is a literal GoLiteral writes.
func isLiteralIdent(s string) bool { return s == "true" || s == "false" || s == "None" }

// errNoLiteral is the error of an expression GoLiteral writes none of.
var errNoLiteral = errors.New("no literal of the Go glue: a number, a string, true, false, None, or Tup, SetOf or Dict of literals")

func goLiteralOf(x ast.Expr) (*Value, error) {
	switch x := x.(type) {
	case *ast.ParenExpr:
		return goLiteralOf(x.X)
	case *ast.Ident:
		switch x.Name {
		case "true", "false":
			return Bool(x.Name == "true"), nil
		case "None":
			return Null, nil
		}
	case *ast.BasicLit:
		return basicLiteralOf(x, false)
	case *ast.UnaryExpr:
		if b, ok := x.X.(*ast.BasicLit); ok && x.Op == token.SUB {
			return basicLiteralOf(b, true)
		}
	case *ast.CallExpr:
		return constructed(x)
	}
	return nil, errNoLiteral
}

// basicLiteralOf is the number or the string b, negated by minus.
func basicLiteralOf(b *ast.BasicLit, minus bool) (*Value, error) {
	sign := ""
	if minus {
		sign = "-"
	}
	switch b.Kind {
	case token.INT:
		i, ok := new(big.Int).SetString(sign+b.Value, 0)
		if !ok {
			return nil, fmt.Errorf("%s is no integer", b.Value)
		}
		return BigInt(i), nil
	case token.FLOAT:
		f, err := strconv.ParseFloat(sign+b.Value, 64)
		if err != nil {
			return nil, err
		}
		return Float(f)
	case token.STRING:
		if minus {
			break
		}
		s, err := strconv.Unquote(b.Value)
		if err != nil {
			return nil, err
		}
		return String(s), nil
	}
	return nil, errNoLiteral
}

// constructed is the value of the call x of Tup, SetOf or Dict of
// literals.
func constructed(x *ast.CallExpr) (*Value, error) {
	f, ok := x.Fun.(*ast.Ident)
	if !ok || x.Ellipsis.IsValid() {
		return nil, errNoLiteral
	}
	args := make([]*Value, len(x.Args))
	for i, a := range x.Args {
		v, err := goLiteralOf(a)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	switch f.Name {
	case "Tup":
		return Tuple(args...), nil
	case "SetOf":
		return Set(args...), nil
	case "Dict":
		if len(args)%2 != 0 {
			return nil, fmt.Errorf("Dict is given %d values, not keys and values in pairs", len(args))
		}
		entries := make([]Entry, 0, len(args)/2)
		for i := 0; i < len(args); i += 2 {
			entries = append(entries, Entry{Key: args[i], Val: args[i+1]})
		}
		return Map(entries...), nil
	}
	return nil, errNoLiteral
}
