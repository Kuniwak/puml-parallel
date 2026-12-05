package obligationir

import "strings"

// Definition is the definition of a constant of the environment a back end
// writes in place of its declaration: the constant of Params, as many as
// its arity, each of the type of values, is Text, spelled in the prover's
// language (docs/GLUE_CAPABILITIES.md, Proving with atoms).
type Definition struct {
	Params []string
	Text   string
}

// Prelude is the block the text prelude a proof glue gives is written as
// after the value type and the builtins (docs/GLUE_COMMANDS.md, Proof
// definitions): the text, unread, ending in a line break and followed by an
// empty line, or nothing when it is empty.
func Prelude(text string) string {
	if text == "" {
		return ""
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + "\n"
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
