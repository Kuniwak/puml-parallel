// Package target dispatches the livelock-freedom obligation IR to a prover backend by
// target name, so every command exposes the same set of -target values and routes them
// the same way.
package target

import (
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irjson"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
)

type Name string

// Output targets selectable via -target.
const (
	NameIRJSON   Name = "ir-json"
	NameIsabelle Name = "isabelle"
	NameLean     Name = "lean"
)

// Validate reports whether name is a known target.
func Validate(name Name) error {
	switch name {
	case NameIRJSON, NameIsabelle, NameLean:
		return nil
	default:
		return fmt.Errorf("unknown -target %q (want ir-json, isabelle, or lean)", name)
	}
}

// ValidateRefinement reports whether name is a target the refinement obligation
// can be emitted to.
func ValidateRefinement(name Name) error {
	return Validate(name)
}

// Definer gives the definitions of the constants of the environment among
// the symbols of an obligation, for the prover name.
type Definer interface {
	Definitions(syms []obligationir.Symbol, name Name) (obligationir.Definitions, error)
	// Prelude is the text written after the value type and the builtins,
	// before the first declaration (docs/GLUE_COMMANDS.md, Proof
	// definitions).
	Prelude() (string, error)
}

// NoDefinitions is the definer that defines nothing: every constant stays
// declared.
var NoDefinitions Definer = noDefinitions{}

type noDefinitions struct{}

func (noDefinitions) Definitions([]obligationir.Symbol, Name) (obligationir.Definitions, error) {
	return obligationir.Definitions{}, nil
}

func (noDefinitions) Prelude() (string, error) { return "", nil }

// supplied is what define supplies the skeleton reading syms, for the
// prover name: its definitions and its prelude.
func supplied(define Definer, syms []obligationir.Symbol, name Name) (obligationir.Supplied, error) {
	defs, err := define.Definitions(syms, name)
	if err != nil {
		return obligationir.Supplied{}, err
	}
	prelude, err := define.Prelude()
	if err != nil {
		return obligationir.Supplied{}, err
	}
	return obligationir.Supplied{Prelude: prelude, Definitions: defs}, nil
}

// CompileRefinement writes ir to w in the format named by name, asking
// define for the definitions of the constants of the
// environment.
func CompileRefinement(w io.Writer, ir obligationir.Refinement, name Name, define Definer) error {
	if err := ir.Validate(); err != nil {
		return fmt.Errorf("target.CompileRefinement: %w", err)
	}
	switch name {
	case NameIsabelle, NameLean:
		syms, err := ir.Symbols()
		if err != nil {
			return fmt.Errorf("target.CompileRefinement: %w", err)
		}
		s, err := supplied(define, syms, name)
		if err != nil {
			return fmt.Errorf("target.CompileRefinement: %w", err)
		}
		if name == NameIsabelle {
			return isabelle.WriteRefinementEdited(w, ir, isabelle.Edits{Supplied: s})
		}
		return lean.WriteRefinementEdited(w, ir, lean.Edits{Supplied: s})
	case NameIRJSON:
		return irjson.WriteRefinement(w, ir)
	default:
		return fmt.Errorf("target.CompileRefinement: unknown target %q", name)
	}
}

// Compile writes ir to w in the format named by name, asking define for the definitions of the constants of the environment.
func Compile(w io.Writer, ir obligationir.LivelockFree, name Name, define Definer) error {
	if err := ir.Validate(); err != nil {
		return fmt.Errorf("target.Compile: %w", err)
	}
	switch name {
	case NameIsabelle, NameLean:
		var syms []obligationir.Symbol
		if !ir.Structurally {
			var err error
			if syms, err = ir.Symbols(); err != nil {
				return fmt.Errorf("target.Compile: %w", err)
			}
		}
		s, err := supplied(define, syms, name)
		if err != nil {
			return fmt.Errorf("target.Compile: %w", err)
		}
		if name == NameIsabelle {
			return isabelle.WriteLivelockFreeDefined(w, ir, s)
		}
		return lean.WriteLivelockFreeDefined(w, ir, s)
	case NameIRJSON:
		return irjson.WriteLivelockFree(w, ir)
	default:
		return fmt.Errorf("target.Compile: unknown target %q", name)
	}
}

// CompileDiagram states the livelock-freedom obligation of d and writes it
// to w in the format named by name, asking define as Compile does.
func CompileDiagram(w io.Writer, d *core.Diagram, name Name, define Definer) error {
	ir, err := obligationir.BuildLivelockFree(d)
	if err != nil {
		return fmt.Errorf("target.CompileDiagram: %w", err)
	}
	if err := Compile(w, ir, name, define); err != nil {
		return fmt.Errorf("target.CompileDiagram: %w", err)
	}
	return nil
}

// CompileDiagrams states spec ⊑ impl in mode and writes it to w in the
// format named by name, asking define as Compile does.
func CompileDiagrams(w io.Writer, mode obligationir.IRRefinementMode, spec, impl *core.Diagram, name Name, define Definer) error {
	ir, err := obligationir.BuildRefinement(mode, spec, impl)
	if err != nil {
		return fmt.Errorf("target.CompileDiagrams: %w", err)
	}
	if err := CompileRefinement(w, ir, name, define); err != nil {
		return fmt.Errorf("target.CompileDiagrams: %w", err)
	}
	return nil
}
