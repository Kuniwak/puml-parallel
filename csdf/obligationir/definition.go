package obligationir

import (
	"fmt"
	"io"
	"strings"
)

// Definition is the definition of a constant of the environment a back end
// writes in place of its declaration: the constant of Params, as many as
// its arity, each of the type of values, is Text, spelled in the prover's
// language (docs/glues/capabilities.md, Proving with atoms).
type Definition struct {
	Params []string
	Text   string
}

// Supplied is what a proof glue supplies a skeleton (docs/GLUE_PROTOCOL.md,
// Proof definitions): Imports, the names of the theories, or modules, of
// its DEFS, which the obligation imports after the base theory, in order;
// and Definitions, written in place of the declarations of the constants
// they define.
type Supplied struct {
	Imports     []string
	Definitions Definitions
}

// WriteDeclarations writes what an obligation declares before its
// processes, after its header importing the base theory and DEFS, in the
// order every back end shares: the builtins ds read beyond the base
// theory's, as writeBuiltins writes them, the declarations of the skeleton
// declare writes and the lemmas on the builtins writeLemmas writes.
func WriteDeclarations(w io.Writer, ds []Declaration, writeBuiltins func(io.Writer, Builtins) error, declare func(io.Writer), writeLemmas func(io.Writer, Builtins) error) error {
	builtins := BuiltinsOf(ds)
	if err := writeBuiltins(w, builtins); err != nil {
		return err
	}
	declare(w)
	return writeLemmas(w, builtins)
}

// Definitions are definitions by the name of the constant they define.
type Definitions map[string]Definition

// TypeDefinitions are the bodies of type predicates by name, each over v,
// as definitions.
func TypeDefinitions(types map[string]string) Definitions {
	defs := make(Definitions, len(types))
	for name, body := range types {
		defs[name] = Definition{Params: []string{"v"}, Text: body}
	}
	return defs
}

// TypeBody is the body of a type predicate over param that holds of
// exactly the values of literals, each the canonical text of a literal
// (docs/CLAUSE_DESIGN.md, Literals), spelled in n: false for none.
func (n Notation) TypeBody(param string, literals []string) (string, error) {
	if len(literals) == 0 {
		return n.False, nil
	}
	parts := make([]string, len(literals))
	for i, text := range literals {
		lit, err := n.Literal.spellLiteral(text)
		if err != nil {
			return "", fmt.Errorf("obligationir.Notation.TypeBody: %w", err)
		}
		parts[i] = "(" + param + " = " + lit + ")"
	}
	return strings.Join(parts, n.Or), nil
}

// With are the definitions of d and of o, o's where both define a constant.
func (d Definitions) With(o Definitions) Definitions {
	defs := make(Definitions, len(d)+len(o))
	for name, def := range d {
		defs[name] = def
	}
	for name, def := range o {
		defs[name] = def
	}
	return defs
}
