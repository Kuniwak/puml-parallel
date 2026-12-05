package csdfbmc

import "os/exec"

// BundledGlue is a glue written in Python that a release bundles as a
// command of its own (docs/GLUE_COMMANDS.md, Bundled glues): Name the
// command, Language the language of its hello, and Module and Args the
// module of the package it runs and the arguments put before its DEFS.
// Definitions says what its DEFS are, Option the option of a tool it is
// given by, and Example a command line giving it, for its usage.
type BundledGlue struct {
	Name, Language, Module string
	Args                   []string
	Definitions            string
	Option, Example        string
}

// The bundled glues written in Python.
var (
	GluePython = BundledGlue{Name: "csdfglue-python", Language: "python", Module: "csdfbmc.python_glue",
		Definitions: `DEFS are Python files of the pure subset, executed in order into the
namespace the atoms are evaluated in. An error in them is refused with
exit 2 before hello is answered.`,
		Option: "-evaluator", Example: "csdfhide -evaluator 'csdfglue-python' -channels 'sync' a.puml"}
	GlueIsabelle = proofGlue("isabelle", "theory text with no header", "defs.thy")
	GlueLean     = proofGlue("lean", "Lean text with no import", "defs.lean")
	GlueJa       = naturalLanguageGlue("ja")
	GlueEn       = naturalLanguageGlue("en")
)

func proofGlue(prover, text, file string) BundledGlue {
	return BundledGlue{Name: "csdfglue-" + prover, Language: prover, Module: "csdfbmc.prover_glue", Args: []string{prover},
		Definitions: `DEFS is at most one file, ` + text + `, such as ` + file + `,
written by the user. The glue answers prelude with it verbatim, the empty
text without it, which the tool puts after the skeleton's value type and
builtins; it does not parse it, the prover does. A name of the skeleton
begins csdf_, and val, Val and the other names of the value type and the
builtins are reserved: DEFS defines none of them. define answers an atom by
its text and a function by its call, the function of DEFS of that name
applied to the parameters; a type stays declared. DEFS that cannot be read
is refused with exit 2 before hello is answered.`,
		Option: "-prover", Example: "csdflivelockfree -target " + prover + " -prover 'csdfglue-" + prover + " " + file + "' a.puml"}
}

func naturalLanguageGlue(language string) BundledGlue {
	return BundledGlue{Name: "csdfglue-" + language, Language: language, Module: "csdfbmc.nl_glue", Args: []string{language},
		Definitions: `The glue provides rendering only, which reads no definitions, so any
DEFS is refused with exit 2.`,
		Option: "-evaluator", Example: "csdfhide -evaluator 'csdfglue-" + language + "' -channels 'sync' a.puml"}
}

// Command is the command running g with python and defs, the package
// unpacked under root (ModuleCommand).
func (g BundledGlue) Command(python, root string, defs []string) (*exec.Cmd, error) {
	return ModuleCommand(python, root, g.Module, append(append([]string{}, g.Args...), defs...)...)
}
