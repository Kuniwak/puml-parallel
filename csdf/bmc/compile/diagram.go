package compile

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// AtomsOf are the atoms of the diagram data, as csdfpromote -format json
// prints it and explore.Load reads it, its markers lifted
// (gomarkers.Diagram), in the order of its clauses: the
// start edge's, then each edge's guard and post. file is where the
// diagram is written; each atom is at the line of the first position its
// edge was drawn at (firstLine).
func AtomsOf(data []byte, file string) ([]Atom, error) {
	d, err := gomarkers.Diagram(data)
	if err != nil {
		return nil, fmt.Errorf("compile.AtomsOf: %w", err)
	}
	var out []Atom
	add := func(f clause.And, line int) error {
		return eachAtom(f, func(a clause.Atom) error {
			w, _, err := clause.Wire(a)
			if err != nil {
				return fmt.Errorf("compile.AtomsOf: %s:%d: %w", file, line, err)
			}
			fn, err := clause.FunctionOf(a)
			if err != nil {
				return fmt.Errorf("compile.AtomsOf: %s:%d: %w", file, line, err)
			}
			out = append(out, Atom{Wire: w, Function: fn.Name, File: file, Line: line})
			return nil
		})
	}
	if err := add(d.InitPost, firstLine(d.InitDrawn)); err != nil {
		return nil, err
	}
	for _, e := range d.Edges {
		if err := add(e.Guard, firstLine(e.Drawn)); err != nil {
			return nil, err
		}
		if err := add(e.Post, firstLine(e.Drawn)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Check refuses what the compiler refuses of the diagram data, written in
// file, before it builds: an atom AtomsOf cannot read, an input function
// InputsOf refuses.
func Check(data []byte, file string) error {
	if _, err := AtomsOf(data, file); err != nil {
		return err
	}
	_, err := InputsOf(data, file)
	return err
}

// firstLine is the line of the first of drawn, the positions an edge was
// drawn at: a //line directive names one; 0, which is no line, for none.
func firstLine(drawn []core.Position) int {
	if len(drawn) == 0 {
		return 0
	}
	return drawn[0].Line
}

// Input is an input function of a diagram as the compiler reads it: its
// name, how many inputs it is given, and where the first edge it is on is
// written, the file and the line.
type Input struct {
	Function string
	Inputs   int
	File     string
	Line     int
}

// where is the source position of in.
func (in Input) where() string { return fmt.Sprintf("%s:%d", in.File, in.Line) }

// InputsOf are the input functions of the diagram data, each once, in the
// order of the edges whose guards hold them, its markers lifted
// (gomarkers.Diagram) as AtomsOf reads it; file is where the diagram is
// written. An input function given two numbers of inputs, on edges from
// states of two numbers of variables, is refused: a Go function takes one
// number of arguments.
func InputsOf(data []byte, file string) ([]Input, error) {
	d, err := gomarkers.Diagram(data)
	if err != nil {
		return nil, fmt.Errorf("compile.InputsOf: %w", err)
	}
	var out []Input
	for _, e := range d.Edges {
		for _, b := range clause.InputFunctions(e.Guard) {
			i := slices.IndexFunc(out, func(in Input) bool { return in.Function == b.Function })
			if i < 0 {
				out = append(out, Input{Function: b.Function, Inputs: b.Inputs, File: file, Line: firstLine(e.Drawn)})
				continue
			}
			if out[i].Inputs != b.Inputs {
				return nil, fmt.Errorf("compile.InputsOf: %s:%d: the input function %s is given %d inputs, and %d at %s; a Go function takes one number of arguments",
					file, firstLine(e.Drawn), b.Function, b.Inputs, out[i].Inputs, out[i].where())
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
