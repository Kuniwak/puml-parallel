package cspm

import (
	"encoding/json"
	"fmt"
)

// SyntaxTreeKind and SyntaxTreeVersion name the JSON of a Script, apart
// from csdf's syntax tree.
const (
	SyntaxTreeKind    = "cspm-syntax-tree"
	SyntaxTreeVersion = 1
)

// MarshalSyntaxTree writes s as JSON: every declaration in the order
// written, each expression a tagged union by its "kind", each with the
// position it starts at (docs/CSPM.md, The syntax tree as JSON).
func MarshalSyntaxTree(s *Script) ([]byte, error) {
	body := make([]json.RawMessage, 0, len(s.Decls))
	for _, d := range s.Decls {
		raw, err := marshalDecl(d)
		if err != nil {
			return nil, fmt.Errorf("cspm.MarshalSyntaxTree: %w", err)
		}
		body = append(body, raw)
	}
	return json.Marshal(struct {
		Kind    string            `json:"kind"`
		Version int               `json:"version"`
		Path    string            `json:"path,omitempty"`
		Body    []json.RawMessage `json:"body"`
	}{SyntaxTreeKind, SyntaxTreeVersion, s.Path, body})
}

func marshalDecl(d Decl) (json.RawMessage, error) {
	switch d := d.(type) {
	case *ChannelDecl:
		return json.Marshal(struct {
			Kind string `json:"kind"`
			Pos
			Names []Ident `json:"names"`
		}{"channel", d.Pos, d.Names})
	case *Definition:
		body, err := marshalExpr(d.Body)
		if err != nil {
			return nil, err
		}
		return json.Marshal(struct {
			Kind string `json:"kind"`
			Pos
			Name Ident           `json:"name"`
			Body json.RawMessage `json:"body"`
		}{"definition", d.Pos, d.Name, body})
	case *Assert:
		spec, err := marshalExpr(d.Spec)
		if err != nil {
			return nil, err
		}
		impl, err := marshalExpr(d.Impl)
		if err != nil {
			return nil, err
		}
		return json.Marshal(struct {
			Kind string `json:"kind"`
			Pos
			Model Model           `json:"model"`
			Spec  json.RawMessage `json:"spec"`
			Impl  json.RawMessage `json:"impl"`
		}{"assert", d.Pos, d.Model, spec, impl})
	}
	return nil, fmt.Errorf("a declaration of the type %T", d)
}

// binaryKinds are the kinds the JSON writes each Op as.
var binaryKinds = map[Op]string{
	OpExternalChoice: "external_choice",
	OpInternalChoice: "internal_choice",
	OpSequential:     "sequential",
	OpInterleave:     "interleave",
}

// marshalExpr writes e as an object of its kind, position and fields, the
// expressions among them written in turn.
func marshalExpr(e Expr) (json.RawMessage, error) {
	kind, fields, err := exprFields(e)
	if err != nil {
		return nil, err
	}
	obj := map[string]any{"kind": kind, "line": e.Position().Line, "col": e.Position().Col}
	for k, v := range fields {
		if sub, ok := v.(subExpr); ok {
			if v, err = marshalExpr(sub.e); err != nil {
				return nil, err
			}
		}
		obj[k] = v
	}
	return json.Marshal(obj)
}

// subExpr marks a field of an expression that is an expression, which
// marshalExpr writes in turn.
type subExpr struct{ e Expr }

// exprFields is the kind of e and its fields but its position.
func exprFields(e Expr) (string, map[string]any, error) {
	switch e := e.(type) {
	case *Stop:
		return "stop", nil, nil
	case *Skip:
		return "skip", nil, nil
	case *Name:
		return "name", map[string]any{"name": e.Name}, nil
	case *Paren:
		return "paren", map[string]any{"expr": subExpr{e.Expr}}, nil
	case *Prefix:
		return "prefix", map[string]any{"event": e.Event, "proc": subExpr{e.Proc}}, nil
	case *Binary:
		return binaryKinds[e.Op], map[string]any{"left": subExpr{e.L}, "right": subExpr{e.R}}, nil
	case *GenParallel:
		return "gen_parallel", map[string]any{"left": subExpr{e.L}, "sync": subExpr{e.Sync}, "right": subExpr{e.R}}, nil
	case *AlphaParallel:
		return "alpha_parallel", map[string]any{"left": subExpr{e.L}, "alpha_left": subExpr{e.A}, "alpha_right": subExpr{e.B}, "right": subExpr{e.R}}, nil
	case *Hide:
		return "hide", map[string]any{"proc": subExpr{e.Proc}, "set": subExpr{e.Set}}, nil
	case *Rename:
		return "rename", map[string]any{"proc": subExpr{e.Proc}, "pairs": nonNil(e.Pairs)}, nil
	case *Set:
		return "set", map[string]any{"closure": e.Closure, "events": nonNil(e.Events)}, nil
	}
	return "", nil, fmt.Errorf("an expression of the type %T", e)
}

func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}
