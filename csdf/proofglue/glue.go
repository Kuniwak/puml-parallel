// Package proofglue is the proof glues csdfglue-isabelle and csdfglue-lean
// (docs/GLUE_COMMANDS.md, Proof definitions), speaking the evaluator
// protocol (docs/GLUE_CAPABILITIES.md).
//
// A glue's language is its prover's, that of the atoms and of its DEFS, a
// theory, or a module, of the prover's language written by the user,
// header included. It answers defs with DEFS verbatim under its file
// name, {} without DEFS, which the obligation imports. It does not parse
// DEFS; the prover reads it as a theory of its own.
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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Protocol is the version of the evaluator protocol the glue speaks.
const Protocol = 3

// Glue is the proof glue of a prover.
type Glue struct {
	language string
	defs     map[string]string
	markers  *provermarkers.Glue
	greeted  bool
}

// New is the proof glue of prover, answering defs with defs, the texts of
// DEFS by their file names; a prover of no proof glue is an error.
func New(prover string, defs map[string]string) (*Glue, error) {
	m, err := provermarkers.New(prover)
	if err != nil {
		return nil, fmt.Errorf("proofglue.New: %w", err)
	}
	if defs == nil {
		defs = map[string]string{}
	}
	return &Glue{language: prover, defs: defs, markers: m}, nil
}

// Serve answers each request, one JSON object per line of in, by one line
// of out, in order, until in ends (glue.Serve).
func (g *Glue) Serve(in io.Reader, out io.Writer) error {
	if err := glue.Serve(in, out, g.Answer); err != nil {
		return fmt.Errorf("proofglue.Serve: %w", err)
	}
	return nil
}

// request is a request of the protocol, as far as the glue reads it.
type request struct {
	Op       string           `json:"op"`
	Protocol int              `json:"protocol"`
	Target   *string          `json:"target"`
	Params   *[]string        `json:"params"`
	Atom     *clause.AtomWire `json:"atom"`
	Function *string          `json:"function"`
	Type     *string          `json:"type"`
	Form     rendering.Form   `json:"form"`
	Role     core.Role        `json:"role"`
	Primed   *[]bool          `json:"primed"`
	Markers  string           `json:"markers"`
}

// Answer is the glue's answer to the request line, {"error": MESSAGE}
// when it cannot answer.
func (g *Glue) Answer(line []byte) []byte {
	answer, err := g.answer(line)
	if err != nil {
		answer = map[string]any{"error": err.Error()}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(answer); err != nil {
		return []byte(fmt.Sprintf(`{"error": %q}`, err.Error()))
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

func (g *Glue) answer(line []byte) (map[string]any, error) {
	// A literal of a form is a number as it is written, an integer or not.
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var r request
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}
	if r.Op == "hello" {
		if r.Protocol != Protocol {
			return nil, fmt.Errorf("this glue speaks protocol %d, not %d", Protocol, r.Protocol)
		}
		g.greeted = true
		return map[string]any{"language": g.language, "protocol": Protocol, "provides": []string{"proof", "rendering"},
			"markers": provermarkers.Markers, "reads": provermarkers.Reads, "supports": []string{"lift"}}, nil
	}
	if !g.greeted {
		return nil, errors.New("say hello first: the protocol is agreed on by hello")
	}
	switch r.Op {
	case "define":
		return g.define(r)
	case "defs":
		return map[string]any{"files": g.defs}, nil
	case "render":
		if r.Form == nil || r.Primed == nil {
			return nil, malformed(r.Op, "form and primed")
		}
		atom, err := g.markers.Render(r.Form, r.Role, *r.Primed)
		if err != nil {
			return nil, err
		}
		return map[string]any{"atom": atom}, nil
	case "lift":
		if r.Atom == nil {
			return nil, malformed(r.Op, "atom")
		}
		form, ok, err := g.markers.Lift(*r.Atom, r.Role, r.Markers)
		if err != nil {
			return nil, err
		}
		if !ok {
			return map[string]any{"lifted": nil}, nil
		}
		return map[string]any{"lifted": form}, nil
	}
	return nil, fmt.Errorf("this proof glue has no request %q", r.Op)
}

func malformed(op, fields string) error {
	return fmt.Errorf("malformed request: a request %q carries %s", op, fields)
}

func (g *Glue) define(r request) (map[string]any, error) {
	if r.Target != nil && *r.Target != g.language {
		return nil, fmt.Errorf("this glue reads %s, not %s", g.language, *r.Target)
	}
	if r.Params == nil {
		return nil, malformed(r.Op, "params")
	}
	params := *r.Params
	switch {
	case r.Atom != nil:
		a := *r.Atom
		if len(a.Text) != len(a.Holes)+1 {
			return nil, fmt.Errorf("an atom has one piece of text more than it has holes, not %d pieces for %d holes", len(a.Text), len(a.Holes))
		}
		var b strings.Builder
		b.WriteString(a.Text[0])
		for i, h := range a.Holes {
			if h < 0 || h >= len(params) {
				return nil, fmt.Errorf("the atom reads the argument %d, but the request names %d params", h, len(params))
			}
			b.WriteString(params[h] + a.Text[i+1])
		}
		return map[string]any{"definition": b.String()}, nil
	case r.Function != nil:
		return map[string]any{"definition": strings.Join(append([]string{*r.Function}, params...), " ")}, nil
	case r.Type != nil:
		return map[string]any{"definition": nil}, nil
	}
	return nil, malformed(r.Op, "an atom, a function or a type")
}
