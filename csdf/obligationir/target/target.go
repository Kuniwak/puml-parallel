// Package target dispatches the livelock-freedom obligation IR to a prover backend by
// target name, so every command exposes the same set of -target values and routes them
// the same way.
package target

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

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
	// Defs are the files of DEFS by their names, each a theory or a module
	// the obligation imports (docs/GLUE_COMMANDS.md, Proof definitions).
	Defs() (map[string]string, error)
}

// NoDefinitions is the definer that defines nothing: every constant stays
// declared, and there is no DEFS.
var NoDefinitions Definer = noDefinitions{}

type noDefinitions struct{}

func (noDefinitions) Definitions([]obligationir.Symbol, Name) (obligationir.Definitions, error) {
	return obligationir.Definitions{}, nil
}

func (noDefinitions) Defs() (map[string]string, error) { return map[string]string{}, nil }

// Files are the files of a skeleton by their paths under its directory.
type Files map[string][]byte

// Out is where an obligation is written: the IR of -target ir-json to
// Stdout, and the files of a prover's skeleton by Write, under one
// directory (docs/GLUE_COMMANDS.md, Proof definitions).
type Out struct {
	Stdout io.Writer
	Write  func(Files) error
}

// layout is how the skeleton of an obligation is laid out for a prover:
// its base theory or module, the extension of a theory, the name of the
// obligation's theory, and the path and text of the file building them
// given the imports of DEFS (an Isabelle ROOT, a Lean lakefile.toml).
type layout struct {
	base, baseText, ext, obligation string
	build                           func(imports []string) (string, string)
}

// isabelleLayout lays out the theory named theory, built in a session
// extending parent.
func isabelleLayout(theory, parent string) layout {
	return layout{base: isabelle.BaseTheory, baseText: isabelle.Base(), ext: ".thy", obligation: theory,
		build: func([]string) (string, string) {
			return "ROOT", isabelle.Root("Csdf_Obligation", parent, theory)
		}}
}

// leanLayout lays out the module named module, in a package requiring
// lean-csp-prover too when csp is set.
func leanLayout(module string, csp bool) layout {
	return layout{base: lean.BaseModule, baseText: lean.Base(), ext: ".lean", obligation: module,
		build: func(imports []string) (string, string) {
			roots := append(append([]string{lean.BaseModule}, imports...), module)
			return "lakefile.toml", lean.Lakefile(roots, csp)
		}}
}

// defsFiles are the files of the DEFS texts by their names and the names
// of their theories, sorted, the imports of the obligation; a name that
// is no file name of a theory of l, or names a theory of l's own, is an
// error.
func defsFiles(l layout, texts map[string]string) (Files, []string, error) {
	files := Files{}
	var imports []string
	for file, text := range texts {
		theory, ok := strings.CutSuffix(file, l.ext)
		if !ok || theory == "" || strings.ContainsAny(file, `/\`) || theory != filepath.Base(theory) {
			return nil, nil, fmt.Errorf("a DEFS is a file named after its theory, of the extension %s, not %q", l.ext, file)
		}
		if theory == l.base || theory == l.obligation {
			return nil, nil, fmt.Errorf("the DEFS %s is named after a theory of the skeleton, %s; rename it", file, theory)
		}
		imports = append(imports, theory)
		files[file] = []byte(text)
	}
	sort.Strings(imports)
	return files, imports, nil
}

// writeSkeleton writes by o the files of the skeleton laid out by l for
// the prover name: the base theory, DEFS and the obligation, which write
// writes with what define supplies reading syms, and the file building
// them. Nothing is written when any of them fails.
func writeSkeleton(o Out, l layout, name Name, syms []obligationir.Symbol, define Definer, write func(io.Writer, obligationir.Supplied) error) error {
	defs, err := define.Definitions(syms, name)
	if err != nil {
		return err
	}
	texts, err := define.Defs()
	if err != nil {
		return err
	}
	files, imports, err := defsFiles(l, texts)
	if err != nil {
		return err
	}
	var text strings.Builder
	if err := write(&text, obligationir.Supplied{Imports: imports, Definitions: defs}); err != nil {
		return err
	}
	files[l.base+l.ext] = []byte(l.baseText)
	files[l.obligation+l.ext] = []byte(text.String())
	path, build := l.build(imports)
	files[path] = []byte(build)
	return o.Write(files)
}

// CompileRefinement writes ir by o in the format named by name, asking
// define for the definitions of the constants of the environment and for
// DEFS.
func CompileRefinement(o Out, ir obligationir.Refinement, name Name, define Definer) error {
	if err := ir.Validate(); err != nil {
		return fmt.Errorf("target.CompileRefinement: %w", err)
	}
	var err error
	switch name {
	case NameIsabelle, NameLean:
		var syms []obligationir.Symbol
		if syms, err = ir.Symbols(); err != nil {
			break
		}
		if name == NameIsabelle {
			err = writeSkeleton(o, isabelleLayout(isabelle.RefinementTheory, isabelle.RefinementSession(ir.Mode)), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
				return isabelle.WriteRefinementEdited(w, ir, isabelle.Edits{Supplied: s})
			})
		} else {
			err = writeSkeleton(o, leanLayout(lean.Namespace, true), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
				return lean.WriteRefinementEdited(w, ir, lean.Edits{Supplied: s})
			})
		}
	case NameIRJSON:
		return irjson.WriteRefinement(o.Stdout, ir)
	default:
		err = fmt.Errorf("unknown target %q", name)
	}
	if err != nil {
		return fmt.Errorf("target.CompileRefinement: %w", err)
	}
	return nil
}

// Compile writes ir by o in the format named by name, asking define for
// the definitions of the constants of the environment and for DEFS.
func Compile(o Out, ir obligationir.LivelockFree, name Name, define Definer) error {
	if err := ir.Validate(); err != nil {
		return fmt.Errorf("target.Compile: %w", err)
	}
	var err error
	switch name {
	case NameIsabelle, NameLean:
		var syms []obligationir.Symbol
		if !ir.Structurally {
			if syms, err = ir.Symbols(); err != nil {
				break
			}
		}
		if name == NameIsabelle {
			err = writeSkeleton(o, isabelleLayout(isabelle.LivelockTheory, "HOL"), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
				return isabelle.WriteLivelockFreeDefined(w, ir, s)
			})
		} else {
			err = writeSkeleton(o, leanLayout(lean.LivelockModule, false), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
				return lean.WriteLivelockFreeDefined(w, ir, s)
			})
		}
	case NameIRJSON:
		return irjson.WriteLivelockFree(o.Stdout, ir)
	default:
		err = fmt.Errorf("unknown target %q", name)
	}
	if err != nil {
		return fmt.Errorf("target.Compile: %w", err)
	}
	return nil
}

// CompileDiagram states the livelock-freedom obligation of d and writes it
// by o in the format named by name, asking define as Compile does.
func CompileDiagram(o Out, d *core.Diagram, name Name, define Definer) error {
	ir, err := obligationir.BuildLivelockFree(d)
	if err != nil {
		return fmt.Errorf("target.CompileDiagram: %w", err)
	}
	if err := Compile(o, ir, name, define); err != nil {
		return fmt.Errorf("target.CompileDiagram: %w", err)
	}
	return nil
}

// CompileDiagrams states spec ⊑ impl in mode and writes it by o in the
// format named by name, asking define as Compile does.
func CompileDiagrams(o Out, mode obligationir.IRRefinementMode, spec, impl *core.Diagram, name Name, define Definer) error {
	ir, err := obligationir.BuildRefinement(mode, spec, impl)
	if err != nil {
		return fmt.Errorf("target.CompileDiagrams: %w", err)
	}
	if err := CompileRefinement(o, ir, name, define); err != nil {
		return fmt.Errorf("target.CompileDiagrams: %w", err)
	}
	return nil
}
