package gluelaunch

import (
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/constructs"
)

// BundledGlue is a glue written in Python that a release bundles as a
// command of its own (docs/GLUE_COMMANDS.md, Bundled glues): Name the
// command, Language the language of its hello, and Module and Args the
// module of the package it runs and the arguments put before its DEFS,
// and Convention the name of the file of its convention
// (docs/GLUE_COMMANDS.md, Definitions). Summary is the line csdfhelp says
// it in, Definitions says what its DEFS are, Option the option of a tool
// it is given by, and Example a command line giving it, for its usage.
type BundledGlue struct {
	Name, Language, Module string
	Convention             string
	Args                   []string
	Summary, Definitions   string
	Option, Example        string
}

// BundledGlues are the bundled glues written in Python, in the order
// csdfhelp lists them.
var BundledGlues = []BundledGlue{GluePython}

// GluePython is the glue of atoms written in Python.
var GluePython = BundledGlue{Name: "csdfglue-python", Language: "python", Module: "csdfbmc.python_glue", Convention: "csdf-defs.py",
	Summary: "Runs the glue of atoms written in Python, its DEFS executed into their namespace, speaking the evaluator protocol (Python, carried by the binary).",
	Definitions: `DEFS are Python files of the pure subset, executed in order into the
namespace the atoms are evaluated in. An error in them is refused with
exit 2 before hello is answered.`,
	Option: "-evaluator", Example: "csdfhide -evaluator 'python=csdfglue-python' -channels 'sync' a.puml"}

// Command is the command running g with python and defs, the package
// unpacked under root (ModuleCommand).
func (g BundledGlue) Command(python, root string, defs []string) (*exec.Cmd, error) {
	return ModuleCommand(python, root, g.Module, append(append([]string{}, g.Args...), defs...)...)
}

// BundledGlueOf is the GlueOf of the glues the binary carries: the Python
// glue for a diagram recording python, the glue of a natural language
// (csdfbmc.nl_glue) for one recording a language and marker version
// constructs.Languages gives the punctuation of, and none for another,
// whose glue is csdfglue-LANG on the PATH, such as csdfglue-go.
func BundledGlueOf(l *core.Language) GlueCommand {
	if l.Name == GluePython.Language {
		return GlueCommand{EvaluatorModule: GluePython.Module}
	}
	if _, ok := constructs.Languages()[l.Version][l.Name]; ok {
		return GlueCommand{EvaluatorModule: "csdfbmc.nl_glue " + l.Name}
	}
	return GlueCommand{}
}
