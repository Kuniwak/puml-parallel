// Package proverglue is the proof glue of a prover that needs no prover,
// csdfglue-prover (docs/GLUE_COMMANDS.md, Proof definitions): it provides
// proof and rendering, as the glues csdfglue-isabelle and csdfglue-lean do,
// but reads nothing in the prover's language. It is the reference those
// glues are tested against: it writes the conformance answers
// (csdf/bmc/isabelleglue, csdf/bmc/leanglue, testdata), every request
// answered as a Python glue answers it, the words of its errors included.
//
// It answers define: of an atom, the atom's text with each hole replaced by
// the name in params of the argument it reads; of a function, its call, the
// function applied to the names in params, so that the skeleton's constant
// is defined by the user's function of that name; of a type, null, which
// leaves it declared. It does not check that a text is a term of the
// prover's language; the prover does.
//
// DEFS is a theory of its own written by the user, header included: an
// Isabelle theory file (CsdfDefs.thy) or a Lean module (CsdfDefs.lean),
// importing the base theory Csdf_Value (CsdfValue) when it uses the value
// type or the builtins. The glue reads it whole when it starts and answers
// defs with it verbatim under its base name, no file without DEFS, for the
// tool to write beside the skeleton, which imports it. It does not parse
// DEFS; the prover reads it as a theory of its own.
//
// It renders each construct as an application of the skeleton's csdf_*
// constant and lifts exactly those applications back (csdf/bmc/provermarkers),
// so that a CSDF written in the prover's language is read by the obligation
// tools as the @ constructs are.
package proverglue

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

// nouns are what a DEFS of each prover is, a theory or a module.
var nouns = map[target.Name]string{target.NameIsabelle: "theory", target.NameLean: "module"}

// Convention is the name of the file of the convention of the glue of
// prover (docs/GLUE_COMMANDS.md, Definitions): a theory of its own,
// CsdfDefs, in a file of the prover. A prover of no proof glue is an
// error.
func Convention(prover target.Name) (string, error) {
	n, err := defsNameOf(prover)
	if err != nil {
		return "", fmt.Errorf("proverglue.Convention: %w", err)
	}
	return "CsdfDefs" + n.Ext, nil
}

// defsNameOf is how a DEFS of prover is named, an error for a prover of no
// proof glue.
func defsNameOf(prover target.Name) (target.DefsName, error) {
	n, ok := target.DefsNameOf(prover)
	if _, known := nouns[prover]; !ok || !known {
		return target.DefsName{}, fmt.Errorf("no proof glue of %q; the provers are %s", prover, provermarkers.ProverList())
	}
	return n, nil
}

// DefsError is a DEFS the glue does not start with: not named after a
// theory of its own.
type DefsError struct{ Msg string }

func (e *DefsError) Error() string { return e.Msg }

// Glue is the proof glue of a prover, answering one session.
type Glue struct {
	prover  target.Name
	files   map[string]string
	markers *provermarkers.Markers
	session *pyprotocol.Session
}

// Open is the glue of prover, one of provermarkers.Provers, answering defs
// with the DEFS defs names, at most one, read whole now, or with no file
// when none. A DEFS whose base name no theory of prover has, or the base
// theory's, is a *DefsError; one that cannot be read an error of
// os.ReadFile; a prover of no proof glue, or more than one DEFS, an error.
func Open(prover target.Name, defs ...string) (*Glue, error) {
	n, err := defsNameOf(prover)
	if err != nil {
		return nil, fmt.Errorf("proverglue.Open: %w", err)
	}
	if len(defs) > 1 {
		return nil, fmt.Errorf("proverglue.Open: the proof glue takes at most one DEFS, not %d", len(defs))
	}
	files := map[string]string{}
	if len(defs) == 1 {
		if files, err = readDefs(prover, n, defs[0]); err != nil {
			return nil, err
		}
	}
	markers, err := provermarkers.New(prover)
	if err != nil {
		return nil, fmt.Errorf("proverglue.Open: %w", err)
	}
	g := &Glue{prover: prover, files: files, markers: markers}
	reads := pyvalue.List{}
	for _, r := range provermarkers.Reads {
		reads = append(reads, r)
	}
	g.session = &pyprotocol.Session{
		Language: string(prover),
		Hello:    pyvalue.Obj("provides", pyvalue.List{"proof", "rendering"}, "markers", provermarkers.Version, "reads", reads, "supports", pyvalue.List{"lift"}),
		Requests: map[string]pyprotocol.Handler{"define": g.define, "defs": g.defs, "render": g.render, "lift": g.lift},
		Unknown: func(r *pyvalue.Object) (*pyvalue.Object, error) {
			op, _ := r.Get("op")
			return pyvalue.Obj("error", "this proof glue has no request "+pyvalue.Repr(op)), nil
		},
	}
	return g, nil
}

// readDefs is what defs answers of the DEFS at path, of prover, named as
// n says: its text by its base name.
func readDefs(prover target.Name, n target.DefsName, path string) (map[string]string, error) {
	noun := nouns[prover]
	file := filepath.Base(path)
	name, ok := strings.CutSuffix(file, n.Ext)
	if !ok || !n.Theory.MatchString(name) {
		return nil, &DefsError{fmt.Sprintf("the DEFS %s is not named after a %s of %s: a DEFS is a file NAME%s, NAME the name of its %s", path, noun, prover, n.Ext, noun)}
	}
	if name == n.Base {
		return nil, &DefsError{fmt.Sprintf("the DEFS %s is named after the base %s %s; rename it", path, noun, n.Base)}
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return map[string]string{file: string(text)}, nil
}

// Serve answers each request, one JSON object per line of in, by one line
// of out, until in ends.
func (g *Glue) Serve(in io.Reader, out io.Writer) error { return g.session.Serve(in, out) }

func (g *Glue) defs(*pyvalue.Object) (*pyvalue.Object, error) {
	files := &pyvalue.Object{}
	for name, text := range g.files {
		files.Set(name, text)
	}
	return pyvalue.Obj("files", files), nil
}

func (g *Glue) render(r *pyvalue.Object) (*pyvalue.Object, error) {
	form, err := pyprotocol.Field(r, "form")
	if err != nil {
		return nil, err
	}
	primed, err := pyprotocol.Field(r, "primed")
	if err != nil {
		return nil, err
	}
	atom, err := g.markers.Render(form, primed)
	if err != nil {
		return nil, err
	}
	return pyvalue.Obj("atom", atom), nil
}

func (g *Glue) lift(r *pyvalue.Object) (*pyvalue.Object, error) {
	atom, err := pyprotocol.Field(r, "atom")
	if err != nil {
		return nil, err
	}
	lifted, err := g.markers.Lift(atom)
	var me *provermarkers.MarkerError
	if errors.As(err, &me) {
		return pyvalue.Obj("error", me.Msg), nil
	}
	if err != nil {
		return nil, err
	}
	return pyvalue.Obj("lifted", lifted), nil
}

func (g *Glue) define(r *pyvalue.Object) (*pyvalue.Object, error) {
	if want, ok := r.Get("target"); ok && want != nil && !pyvalue.Equal(want, string(g.prover)) {
		return pyvalue.Obj("error", fmt.Sprintf("this glue reads %s, not %s", g.prover, pyvalue.Str(want))), nil
	}
	params, err := pyprotocol.Field(r, "params")
	if err != nil {
		return nil, err
	}
	if atom, ok := r.Get("atom"); ok {
		return defineAtom(atom, params)
	}
	if function, ok := r.Get("function"); ok {
		ps, err := pyvalue.Items(params)
		if err != nil {
			return nil, err
		}
		words := append([]any{function}, ps...)
		parts := make([]string, len(words))
		for k, w := range words {
			s, ok := w.(string)
			if !ok {
				return nil, pyvalue.TypeError("sequence item %d: expected str instance, %s found", k, pyvalue.TypeName(w))
			}
			parts[k] = s
		}
		return pyvalue.Obj("definition", strings.Join(parts, " ")), nil
	}
	if _, err := pyprotocol.Field(r, "type"); err != nil {
		return nil, err
	}
	return pyvalue.Obj("definition", nil), nil
}

// defineAtom is the definition of atom: its text, each hole the name in
// params of the argument it reads, as Python adds them.
func defineAtom(atom, params any) (*pyvalue.Object, error) {
	text, err := pyvalue.Item(atom, "text")
	if err != nil {
		return nil, err
	}
	out, err := pyIndex(text, pyvalue.IntOf(0))
	if err != nil {
		return nil, err
	}
	holes, err := pyvalue.Item(atom, "holes")
	if err != nil {
		return nil, err
	}
	hs, err := pyvalue.Items(holes)
	if err != nil {
		return nil, err
	}
	pieces, err := tail(text)
	if err != nil {
		return nil, err
	}
	for k := 0; k < len(hs) && k < len(pieces); k++ {
		name, err := pySubscript(params, hs[k])
		if err != nil {
			return nil, err
		}
		piece, err := add(name, pieces[k], "+")
		if err != nil {
			return nil, err
		}
		if out, err = add(out, piece, "+="); err != nil {
			return nil, err
		}
	}
	return pyvalue.Obj("definition", out), nil
}

// add is x + y of two values, as far as define adds them.
func add(x, y any, op string) (any, error) {
	switch a := x.(type) {
	case string:
		if b, ok := y.(string); ok {
			return a + b, nil
		}
		return nil, pyvalue.TypeError(`can only concatenate str (not "%s") to str`, pyvalue.TypeName(y))
	case pyvalue.List:
		if b, ok := y.(pyvalue.List); ok {
			return append(append(pyvalue.List{}, a...), b...), nil
		}
		return nil, pyvalue.TypeError(`can only concatenate list (not "%s") to list`, pyvalue.TypeName(y))
	}
	return nil, pyvalue.TypeError("unsupported operand type(s) for %s: '%s' and '%s'", op, pyvalue.TypeName(x), pyvalue.TypeName(y))
}

// tail is v[1:] of a list or a string.
func tail(v any) ([]any, error) {
	switch x := v.(type) {
	case pyvalue.List:
		if len(x) == 0 {
			return nil, nil
		}
		return x[1:], nil
	case string:
		xs, _ := pyvalue.Items(x)
		if len(xs) == 0 {
			return nil, nil
		}
		return xs[1:], nil
	}
	return nil, pyvalue.TypeError("'%s' object is not subscriptable", pyvalue.TypeName(v))
}

// pyIndex is v[i] of an integer index, negative from the end.
func pyIndex(v any, i pyvalue.Int) (any, error) {
	var xs []any
	var what string
	switch x := v.(type) {
	case pyvalue.List:
		xs, what = x, "list"
	case string:
		xs, _ = pyvalue.Items(x)
		what = "string"
	case *pyvalue.Object:
		return nil, &pyvalue.Error{Class: "KeyError", Msg: pyvalue.Repr(i)}
	default:
		return nil, pyvalue.TypeError("'%s' object is not subscriptable", pyvalue.TypeName(v))
	}
	k, ok := i.Small()
	if ok && k < 0 {
		k += len(xs)
	}
	if !ok || k < 0 || k >= len(xs) {
		return nil, &pyvalue.Error{Class: "IndexError", Msg: what + " index out of range"}
	}
	return xs[k], nil
}

// pySubscript is params[hole].
func pySubscript(params, hole any) (any, error) {
	switch params.(type) {
	case pyvalue.List:
		switch h := hole.(type) {
		case pyvalue.Int:
			return pyIndex(params, h)
		case bool:
			if h {
				return pyIndex(params, pyvalue.IntOf(1))
			}
			return pyIndex(params, pyvalue.IntOf(0))
		}
		return nil, pyvalue.TypeError("list indices must be integers or slices, not %s", pyvalue.TypeName(hole))
	case *pyvalue.Object:
		if k, ok := hole.(string); ok {
			return pyvalue.Item(params, k)
		}
		return nil, &pyvalue.Error{Class: "KeyError", Msg: pyvalue.Repr(hole)}
	case string:
		if h, ok := hole.(pyvalue.Int); ok {
			return pyIndex(params, h)
		}
	}
	return nil, pyvalue.TypeError("'%s' object is not subscriptable", pyvalue.TypeName(params))
}
