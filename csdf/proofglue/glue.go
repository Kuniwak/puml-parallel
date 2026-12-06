// Package proofglue is the proof glues csdfglue-isabelle and csdfglue-lean
// (docs/GLUE_COMMANDS.md, Proof definitions), speaking the evaluator
// protocol (docs/GLUE_CAPABILITIES.md) as csdfbmc/protocol.py serves it.
//
// A glue's language is its prover's, that of the atoms and of its DEFS,
// text of the prover's language written by the user with no theory header.
// It answers prelude with DEFS verbatim, the empty text without DEFS, for
// the tool to put after the skeleton's value type and builtins. It does
// not parse DEFS; the prover reads it where it reads the skeleton.
//
// It answers define: of an atom, the atom's text with each hole replaced
// by the name in params of the argument it reads; of a function, its call,
// the function applied to the names in params, so that the skeleton's
// constant is defined by the user's function of that name; of a type,
// null, which leaves it declared. It does not check that a text is a term
// of the prover's language; the prover does.
//
// It provides rendering too: it spells each construct as an application
// of the skeleton's csdf_* constant and lifts exactly those applications
// back (csdf/provermarkers), so that a CSDF written in the prover's
// language is read by the obligation tools as the constructs are.
package proofglue

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pyjson"
)

// Protocol is the version of the evaluator protocol the glue speaks.
const Protocol = 3

// Glue is the proof glue of a prover.
type Glue struct {
	language string
	prelude  string
	markers  *provermarkers.Glue
	greeted  bool
}

// New is the proof glue of prover, answering prelude with prelude; a
// prover of no proof glue is an error.
func New(prover, prelude string) (*Glue, error) {
	m, err := provermarkers.New(prover)
	if err != nil {
		return nil, err
	}
	return &Glue{language: prover, prelude: prelude, markers: m}, nil
}

// Serve answers each request, one JSON object per line of in, by one line
// of out, in order, until in ends; a blank line is not answered. The error
// it gives is of reading in or writing out.
func (g *Glue) Serve(in io.Reader, out io.Writer) error {
	r := bufio.NewReader(in)
	w := bufio.NewWriter(out)
	for {
		line, err := r.ReadString('\n')
		if line != "" {
			if answer, ok := g.Answer(line); ok {
				if _, werr := w.WriteString(answer + "\n"); werr != nil {
					return fmt.Errorf("proofglue.Serve: %w", werr)
				}
				if werr := w.Flush(); werr != nil {
					return fmt.Errorf("proofglue.Serve: %w", werr)
				}
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("proofglue.Serve: %w", err)
		}
	}
}

// Answer is the glue's answer to the request line, one line of JSON
// without its newline; ok is false for a blank line, which is not
// answered.
func (g *Glue) Answer(line string) (answer string, ok bool) {
	if strings.TrimFunc(line, pyjson.IsSpace) == "" {
		return "", false
	}
	a, err := g.answer(line)
	if err != nil {
		a = pyjson.NewObject("error", err.Error())
	}
	return pyjson.Dumps(a), true
}

func (g *Glue) answer(line string) (pyjson.Value, error) {
	raw, err := pyjson.Decode([]byte(line))
	if err != nil {
		return nil, err
	}
	request, ok := raw.(*pyjson.Object)
	if !ok {
		return nil, pyjson.Errorf("ValueError", "a request is a JSON object, not %s", pyjson.Repr(raw))
	}
	r, err := fromWire(request)
	if err != nil {
		return nil, err
	}
	a := g.handle(r)
	op, _ := request.Get("op")
	if s, ok := op.(string); ok && s == "lift" {
		if _, isError := a.Get("error"); !isError {
			if lifted, ok := a.Get("lifted"); ok && lifted != nil {
				wire, err := pyjson.FormValues(lifted, pyjson.ToWire)
				if err != nil {
					return nil, err
				}
				a = pyjson.NewObject("lifted", wire)
			}
		}
	}
	return a, nil
}

// fromWire is request with its values decoded from the tagged encoding
// (csdfbmc.protocol.request_from_wire).
func fromWire(request *pyjson.Object) (*pyjson.Object, error) {
	out := pyjson.NewObject()
	for _, k := range request.Keys() {
		v, _ := request.Get(k)
		out.Set(k, v)
	}
	if values, ok := request.Get("values"); ok {
		vss, err := pyjson.Iter(values)
		if err != nil {
			return nil, err
		}
		decoded := pyjson.List{}
		for _, vs := range vss {
			xs, err := pyjson.Iter(vs)
			if err != nil {
				return nil, err
			}
			l := pyjson.List{}
			for _, x := range xs {
				v, err := pyjson.FromWire(x)
				if err != nil {
					return nil, err
				}
				l = append(l, v)
			}
			decoded = append(decoded, l)
		}
		out.Set("values", decoded)
	}
	if form, ok := request.Get("form"); ok {
		v, err := pyjson.FormValues(form, pyjson.FromWire)
		if err != nil {
			return nil, err
		}
		out.Set("form", v)
	}
	if envs, ok := request.Get("envs"); ok {
		es, err := pyjson.Iter(envs)
		if err != nil {
			return nil, err
		}
		decoded := pyjson.List{}
		for _, env := range es {
			o, ok := env.(*pyjson.Object)
			if !ok {
				return nil, pyjson.Errorf("AttributeError", "'%s' object has no attribute 'items'", pyjson.TypeName(env))
			}
			d := pyjson.NewObject()
			for _, n := range o.Keys() {
				x, _ := o.Get(n)
				v, err := pyjson.FromWire(x)
				if err != nil {
					return nil, err
				}
				d.Set(n, v)
			}
			decoded = append(decoded, d)
		}
		out.Set("envs", decoded)
	}
	return out, nil
}

// malformed is a request lacking a field it needs.
type malformed struct{ msg string }

func (m *malformed) Error() string { return m.msg }

func field(request *pyjson.Object, name string) (pyjson.Value, error) {
	v, ok := request.Get(name)
	if !ok {
		op, _ := request.Get("op")
		return nil, &malformed{fmt.Sprintf("a request %s carries %s", pyjson.Repr(op), pyjson.StrRepr(name))}
	}
	return v, nil
}

func (g *Glue) handle(request *pyjson.Object) *pyjson.Object {
	a, err := g.dispatch(request)
	if err != nil {
		if m, ok := err.(*malformed); ok {
			return pyjson.NewObject("error", "malformed request: "+m.msg)
		}
		return pyjson.NewObject("error", err.Error())
	}
	return a
}

func (g *Glue) dispatch(request *pyjson.Object) (*pyjson.Object, error) {
	op, _ := request.Get("op")
	if s, ok := op.(string); ok && s == "hello" {
		protocol, ok := request.Get("protocol")
		if !pyjson.Equal(protocol, big.NewInt(Protocol)) {
			if !ok {
				protocol = big.NewInt(1)
			}
			return pyjson.NewObject("error", fmt.Sprintf("this glue speaks protocol %d, not %s", Protocol, pyjson.Repr(protocol))), nil
		}
		g.greeted = true
		return pyjson.NewObject("language", g.language, "protocol", big.NewInt(Protocol),
			"provides", pyjson.List{"proof", "rendering"}, "markers", provermarkers.Markers,
			"reads", strings_(provermarkers.Reads), "supports", pyjson.List{"lift"}), nil
	}
	if !g.greeted {
		return pyjson.NewObject("error", "say hello first: the protocol is agreed on by hello"), nil
	}
	if err := hashable(op); err != nil {
		return nil, err
	}
	switch op {
	case "define":
		return g.define(request)
	case "prelude":
		return pyjson.NewObject("text", g.prelude), nil
	case "render":
		form, err := field(request, "form")
		if err != nil {
			return nil, err
		}
		primed, err := field(request, "primed")
		if err != nil {
			return nil, err
		}
		atom, err := g.markers.Render(form, primed)
		if err != nil {
			return nil, err
		}
		return pyjson.NewObject("atom", atom), nil
	case "lift":
		atom, err := field(request, "atom")
		if err != nil {
			return nil, err
		}
		lifted, err := g.markers.Lift(atom)
		if err != nil {
			if provermarkers.IsMarkerError(err) {
				return pyjson.NewObject("error", err.(*pyjson.Error).Msg), nil
			}
			return nil, err
		}
		return pyjson.NewObject("lifted", lifted), nil
	}
	return pyjson.NewObject("error", "this proof glue has no request "+pyjson.Repr(op)), nil
}

// hashable refuses an op that cannot key a dict, as looking it up does.
func hashable(op pyjson.Value) error {
	switch op.(type) {
	case pyjson.List, *pyjson.Object:
		return pyjson.Errorf("TypeError", "cannot use '%s' as a dict key (unhashable type: '%s')", pyjson.TypeName(op), pyjson.TypeName(op))
	}
	return nil
}

func strings_(xs []string) pyjson.List {
	out := pyjson.List{}
	for _, x := range xs {
		out = append(out, x)
	}
	return out
}

func (g *Glue) define(request *pyjson.Object) (*pyjson.Object, error) {
	if target, ok := request.Get("target"); ok && target != nil {
		if s, isStr := target.(string); !isStr || s != g.language {
			return pyjson.NewObject("error", fmt.Sprintf("this glue reads %s, not %s", g.language, pyjson.Str(target))), nil
		}
	}
	params, err := field(request, "params")
	if err != nil {
		return nil, err
	}
	if atom, ok := request.Get("atom"); ok {
		text, err := atomText(atom, params)
		if err != nil {
			return nil, err
		}
		return pyjson.NewObject("definition", text), nil
	}
	if function, ok := request.Get("function"); ok {
		ps, err := pyjson.Iter(params)
		if err != nil {
			return nil, err
		}
		words := []string{}
		for i, w := range append([]pyjson.Value{function}, ps...) {
			s, ok := w.(string)
			if !ok {
				return nil, pyjson.Errorf("TypeError", "sequence item %d: expected str instance, %s found", i, pyjson.TypeName(w))
			}
			words = append(words, s)
		}
		return pyjson.NewObject("definition", strings.Join(words, " ")), nil
	}
	if _, err := field(request, "type"); err != nil {
		return nil, err
	}
	return pyjson.NewObject("definition", nil), nil
}

func atomText(atom, params pyjson.Value) (string, error) {
	texts, err := pyjson.GetItem(atom, "text")
	if err != nil {
		return "", err
	}
	first, err := pyjson.GetItem(texts, big.NewInt(0))
	if err != nil {
		return "", err
	}
	text, ok := first.(string)
	if !ok {
		return "", pyjson.Errorf("TypeError", "text is %s, not a string", pyjson.TypeName(first))
	}
	holes, err := pyjson.GetItem(atom, "holes")
	if err != nil {
		return "", err
	}
	hs, err := pyjson.Iter(holes)
	if err != nil {
		return "", err
	}
	pieces, err := pyjson.Iter(texts)
	if err != nil {
		return "", err
	}
	for k, h := range hs {
		if k+1 >= len(pieces) {
			break
		}
		name, err := pyjson.GetItem(params, h)
		if err != nil {
			return "", err
		}
		n, ok := name.(string)
		if !ok {
			return "", pyjson.Errorf("TypeError", "unsupported operand type(s) for +: '%s' and '%s'", pyjson.TypeName(name), pyjson.TypeName(pieces[k+1]))
		}
		p, ok := pieces[k+1].(string)
		if !ok {
			return "", pyjson.Errorf("TypeError", "can only concatenate str (not \"%s\") to str", pyjson.TypeName(pieces[k+1]))
		}
		text += n + p
	}
	return text, nil
}
