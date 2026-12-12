// Package target dispatches the livelock-freedom obligation IR to a prover backend by
// target name, so every command exposes the same set of -target values and routes them
// the same way.
package target

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irjson"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

type Name string

// Output targets selectable via -target.
const (
	NameIRJSON   Name = "ir-json"
	NameIsabelle Name = "isabelle"
	NameLean     Name = "lean"
)

// titles are the provers' names as prose writes them.
var titles = map[Name]string{NameIsabelle: "Isabelle", NameLean: "Lean"}

// Title is the prover name as prose writes it, such as Isabelle; a target
// of no prover is an error.
func Title(name Name) (string, error) {
	t, ok := titles[name]
	if !ok {
		return "", fmt.Errorf("target.Title: %q is no prover", name)
	}
	return t, nil
}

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

// DefsOnly is the definer that defines nothing, every constant staying
// declared, and whose DEFS are files, by their names.
func DefsOnly(files map[string]string) Definer { return defsOnly(files) }

type defsOnly map[string]string

func (defsOnly) Definitions([]obligationir.Symbol, Name) (obligationir.Definitions, error) {
	return obligationir.Definitions{}, nil
}

func (d defsOnly) Defs() (map[string]string, error) { return d, nil }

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
	base, baseText, ext, obligation, noun string
	name                                  *regexp.Regexp
	build                                 func(imports []string) (string, string)
}

// The names a theory of Isabelle, or a module of Lean, a DEFS may have, as
// the proof glues read them (csdf/glue/noprover).
var (
	isabelleTheoryName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_']*$`)
	leanModuleName     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// isabelleLayout lays out the theory named theory, built in a session
// extending parent.
func isabelleLayout(theory, parent string) layout {
	return layout{base: isabelle.BaseTheory, baseText: isabelle.Base(), ext: ".thy", obligation: theory, noun: "theory", name: isabelleTheoryName,
		build: func([]string) (string, string) {
			return "ROOT", isabelle.Root("Csdf_Obligation", parent, theory)
		}}
}

// leanLayout lays out the module named module, in a package requiring
// lean-csp-prover too when csp is set.
func leanLayout(module string, csp bool) layout {
	return layout{base: lean.BaseModule, baseText: lean.Base(), ext: ".lean", obligation: module, noun: "module", name: leanModuleName,
		build: func(imports []string) (string, string) {
			roots := append(append([]string{lean.BaseModule}, imports...), module)
			return "lakefile.toml", proofmodel.Lakefile(roots, csp)
		}}
}

// layoutOf is the layout of the obligation named obligation for the
// prover name, an error for a target with no skeleton.
func layoutOf(name Name, obligation string) (layout, error) {
	switch name {
	case NameIsabelle:
		return isabelleLayout(obligation, "HOL"), nil
	case NameLean:
		return leanLayout(obligation, false), nil
	}
	return layout{}, fmt.Errorf("the target %q writes no skeleton", name)
}

// DefsName is how a DEFS of a prover is named (docs/GLUE_COMMANDS.md,
// Proof definitions): the extension of its file, the name of the base
// theory (Lean: module), which it may not have, and the names of a theory
// it may have, as the proof glues read them, and what the prover calls one,
// a theory or a module.
type DefsName struct {
	Ext, Base, Noun string
	Theory          *regexp.Regexp
}

// DefsNameOf is how a DEFS of the prover name is named; a target with no
// skeleton is an error.
func DefsNameOf(name Name) (DefsName, error) {
	l, err := layoutOf(name, "")
	if err != nil {
		return DefsName{}, fmt.Errorf("target.DefsNameOf: %w", err)
	}
	return DefsName{Ext: l.ext, Base: l.base, Noun: l.noun, Theory: l.name}, nil
}

// ObligationFile is the path, in the directory of a skeleton of the
// prover name, of the file of the obligation named obligation
// (isabelle.LivelockTheory, isabelle.RefinementTheory, ...).
func ObligationFile(name Name, obligation string) (string, error) {
	l, err := layoutOf(name, obligation)
	if err != nil {
		return "", fmt.Errorf("target.ObligationFile: %w", err)
	}
	return obligation + l.ext, nil
}

// ValidateDefsFile refuses the file name of a DEFS of the prover name
// beside the obligation named obligation (docs/GLUE_COMMANDS.md, Proof
// definitions) unless it is a file of a theory, or module, of its own in
// the directory of the skeleton: of the prover's extension, its base name
// a name of a theory (module) as the proof glues read it, and named after
// neither the base theory nor the obligation.
func ValidateDefsFile(name Name, obligation, file string) error {
	l, err := layoutOf(name, obligation)
	if err != nil {
		return fmt.Errorf("target.ValidateDefsFile: %w", err)
	}
	_, err = l.theoryOf(file)
	return err
}

// theoryOf is the name of the theory of the DEFS file, an error when
// ValidateDefsFile refuses it.
func (l layout) theoryOf(file string) (string, error) {
	theory, ok := strings.CutSuffix(file, l.ext)
	if !ok || !l.name.MatchString(theory) {
		return "", fmt.Errorf("a DEFS is a file named after its theory, of the extension %s, not %q", l.ext, file)
	}
	if theory == l.base || theory == l.obligation {
		return "", fmt.Errorf("the DEFS %s is named after a theory of the skeleton, %s; rename it", file, theory)
	}
	return theory, nil
}

// defsFiles are the files of the DEFS texts by their names and the names
// of their theories, sorted, the imports of the obligation; a name
// ValidateDefsFile refuses is an error.
func defsFiles(l layout, texts map[string]string) (Files, []string, error) {
	files := Files{}
	var imports []string
	for file, text := range texts {
		theory, err := l.theoryOf(file)
		if err != nil {
			return nil, nil, err
		}
		imports = append(imports, theory)
		files[file] = []byte(text)
	}
	sort.Strings(imports)
	return files, imports, nil
}

// skeleton is the files of the skeleton laid out by l for the prover name:
// the base theory, DEFS and the obligation, which write writes with what
// define supplies reading syms, and the file building them.
func skeleton(l layout, name Name, syms []obligationir.Symbol, define Definer, write func(io.Writer, obligationir.Supplied) error) (Files, error) {
	defs, err := define.Definitions(syms, name)
	if err != nil {
		return nil, err
	}
	texts, err := define.Defs()
	if err != nil {
		return nil, err
	}
	files, imports, err := defsFiles(l, texts)
	if err != nil {
		return nil, err
	}
	var text strings.Builder
	if err := write(&text, obligationir.Supplied{Imports: imports, Definitions: defs}); err != nil {
		return nil, err
	}
	files[l.base+l.ext] = []byte(l.baseText)
	files[l.obligation+l.ext] = []byte(text.String())
	path, build := l.build(imports)
	files[path] = []byte(build)
	return files, nil
}

// RefinementSkeleton is the files of the skeleton of ir for the prover
// name, isabelle or lean, asking define for the definitions of the
// constants of the environment and for DEFS (docs/GLUE_COMMANDS.md, Proof
// definitions).
func RefinementSkeleton(ir obligationir.Refinement, name Name, define Definer) (Files, error) {
	if err := ir.Validate(); err != nil {
		return nil, fmt.Errorf("target.RefinementSkeleton: %w", err)
	}
	syms, err := ir.Symbols()
	if err != nil {
		return nil, fmt.Errorf("target.RefinementSkeleton: %w", err)
	}
	var files Files
	switch name {
	case NameIsabelle:
		files, err = skeleton(isabelleLayout(isabelle.RefinementTheory, isabelle.RefinementSession(ir.Mode)), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
			return isabelle.WriteRefinementEdited(w, ir, isabelle.Edits{Supplied: s})
		})
	case NameLean:
		files, err = skeleton(leanLayout(lean.Namespace, true), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
			return lean.WriteRefinementEdited(w, ir, lean.Edits{Supplied: s})
		})
	default:
		err = fmt.Errorf("the target %q writes no skeleton", name)
	}
	if err != nil {
		return nil, fmt.Errorf("target.RefinementSkeleton: %w", err)
	}
	return files, nil
}

// Skeleton is the files of the skeleton of the livelock-freedom
// obligation ir for the prover name, isabelle or lean, asking define as
// RefinementSkeleton does.
func Skeleton(ir obligationir.LivelockFree, name Name, define Definer) (Files, error) {
	if err := ir.Validate(); err != nil {
		return nil, fmt.Errorf("target.Skeleton: %w", err)
	}
	var syms []obligationir.Symbol
	if !ir.Structurally {
		var err error
		if syms, err = ir.Symbols(); err != nil {
			return nil, fmt.Errorf("target.Skeleton: %w", err)
		}
	}
	var files Files
	var err error
	switch name {
	case NameIsabelle:
		files, err = skeleton(isabelleLayout(isabelle.LivelockTheory, "HOL"), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
			return isabelle.WriteLivelockFreeDefined(w, ir, s)
		})
	case NameLean:
		files, err = skeleton(leanLayout(lean.LivelockModule, false), name, syms, define, func(w io.Writer, s obligationir.Supplied) error {
			return lean.WriteLivelockFreeDefined(w, ir, s)
		})
	default:
		err = fmt.Errorf("the target %q writes no skeleton", name)
	}
	if err != nil {
		return nil, fmt.Errorf("target.Skeleton: %w", err)
	}
	return files, nil
}

// CompileRefinement writes ir by o in the format named by name: the IR to
// o.Stdout, a prover's skeleton (RefinementSkeleton) by o.Write, nothing
// when it fails.
func CompileRefinement(o Out, ir obligationir.Refinement, name Name, define Definer) error {
	switch name {
	case NameIRJSON:
		if err := ir.Validate(); err != nil {
			return fmt.Errorf("target.CompileRefinement: %w", err)
		}
		return irjson.WriteRefinement(o.Stdout, ir)
	case NameIsabelle, NameLean:
		files, err := RefinementSkeleton(ir, name, define)
		if err != nil {
			return fmt.Errorf("target.CompileRefinement: %w", err)
		}
		return o.Write(files)
	}
	return fmt.Errorf("target.CompileRefinement: unknown target %q", name)
}

// Compile writes ir by o in the format named by name, as
// CompileRefinement does, a prover's skeleton being Skeleton's.
func Compile(o Out, ir obligationir.LivelockFree, name Name, define Definer) error {
	switch name {
	case NameIRJSON:
		if err := ir.Validate(); err != nil {
			return fmt.Errorf("target.Compile: %w", err)
		}
		return irjson.WriteLivelockFree(o.Stdout, ir)
	case NameIsabelle, NameLean:
		files, err := Skeleton(ir, name, define)
		if err != nil {
			return fmt.Errorf("target.Compile: %w", err)
		}
		return o.Write(files)
	}
	return fmt.Errorf("target.Compile: unknown target %q", name)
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
