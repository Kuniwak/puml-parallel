package compile

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
)

// AtomsOf are the atoms of the diagram data, as csdfpromote -format json
// prints it and explore.Load reads it, its markers lifted
// (gomarkers.Lifted), in the order of its clauses: the
// start edge's, each edge's guard and post, each end edge's. file is
// where the diagram is written; each atom is at the line of its edge, 0
// for an end edge, whose line the diagram does not keep.
func AtomsOf(data []byte, file string) ([]Atom, error) {
	data, err := gomarkers.Lifted(data)
	if err != nil {
		return nil, fmt.Errorf("compile.AtomsOf: %w", err)
	}
	d, err := core.UnmarshalDiagram(data)
	if err != nil {
		return nil, fmt.Errorf("compile.AtomsOf: %w", err)
	}
	if err := core.NoGoInputFunctions(d); err != nil {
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
	if err := add(d.InitPost, d.InitLine); err != nil {
		return nil, err
	}
	for _, e := range d.Edges {
		if err := add(e.Guard, e.Line); err != nil {
			return nil, err
		}
		if err := add(e.Post, e.Line); err != nil {
			return nil, err
		}
	}
	for _, e := range d.Ends {
		if err := add(e.Guard, 0); err != nil {
			return nil, err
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
