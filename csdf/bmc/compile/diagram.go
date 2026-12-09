package compile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// AtomsOf are the atoms of the diagram data, as csdfpromote -format json
// prints it and explore.Load reads it, its markers lifted
// (gomarkers.Diagram), in the order of its clauses: the
// start edge's, then each edge's guard and post, each at the position its
// edge was first drawn at (core.First), which a //line directive names.
func AtomsOf(data []byte) ([]Atom, error) {
	d, err := gomarkers.Diagram(data)
	if err != nil {
		return nil, fmt.Errorf("compile.AtomsOf: %w", err)
	}
	var out []Atom
	add := func(f clause.And, at core.Position) error {
		return eachAtom(f, func(a clause.Atom) error {
			w, _, err := clause.Wire(a)
			if err != nil {
				return fmt.Errorf("compile.AtomsOf: %s%w", At(at.File, at.Line), err)
			}
			fn, err := clause.FunctionOf(a)
			if err != nil {
				return fmt.Errorf("compile.AtomsOf: %s%w", At(at.File, at.Line), err)
			}
			out = append(out, Atom{Wire: w, Function: fn.Name, File: at.File, Line: at.Line})
			return nil
		})
	}
	if err := add(d.InitPost, core.First(d.InitDrawn)); err != nil {
		return nil, err
	}
	for _, e := range d.Edges {
		if err := add(e.Guard, core.First(e.Drawn)); err != nil {
			return nil, err
		}
		if err := add(e.Post, core.First(e.Drawn)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Check refuses what the compiler refuses of the diagram data before it
// builds: an atom AtomsOf cannot read, an input function
// InputsOf refuses.
func Check(data []byte) error {
	if _, err := AtomsOf(data); err != nil {
		return err
	}
	_, err := InputsOf(data)
	return err
}

// Input is an input function of a diagram as the compiler reads it: its
// name, how many inputs it is given, and where the first edge it is on was
// first drawn (core.First), the file and the line.
type Input struct {
	Function string
	Inputs   int
	File     string
	Line     int
}

// at is what a message of in says first: where it is written (At).
func (in Input) at() string { return At(in.File, in.Line) }

// InputsOf are the input functions of the diagram data, each once, in the
// order of the edges whose guards hold them, its markers lifted
// (gomarkers.Diagram) as AtomsOf reads it. An input function given two numbers of inputs, on edges from
// states of two numbers of variables, is refused: a Go function takes one
// number of arguments.
func InputsOf(data []byte) ([]Input, error) {
	d, err := gomarkers.Diagram(data)
	if err != nil {
		return nil, fmt.Errorf("compile.InputsOf: %w", err)
	}
	var out []Input
	for _, e := range d.Edges {
		for _, b := range clause.InputFunctions(e.Guard) {
			i := slices.IndexFunc(out, func(in Input) bool { return in.Function == b.Function })
			if i < 0 {
				at := core.First(e.Drawn)
				out = append(out, Input{Function: b.Function, Inputs: b.Inputs, File: at.File, Line: at.Line})
				continue
			}
			if out[i].Inputs != b.Inputs {
				at, before := core.First(e.Drawn), ""
				if p := strings.TrimSuffix(out[i].at(), ": "); p != "" {
					before = " at " + p
				}
				return nil, fmt.Errorf("compile.InputsOf: %sthe input function %s is given %d inputs, and %d%s; a Go function takes one number of arguments",
					At(at.File, at.Line), b.Function, b.Inputs, out[i].Inputs, before)
			}
		}
	}
	return out, nil
}

// eachAtom gives yield each atom of f, under an ∃ too, in order.
func eachAtom(f clause.And, yield func(clause.Atom) error) error {
	for _, c := range f.Conjuncts {
		var err error
		switch c := c.(type) {
		case clause.Atom:
			err = yield(c)
		case clause.Exists:
			err = eachAtom(c.Body, yield)
		case clause.And:
			err = eachAtom(c, yield)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
