package tools

import (
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/obligationir/target"
)

// ProverOptions name the proof glue an obligation tool asks for the
// definitions of the environment (docs/GLUE_CAPABILITIES.md, Proving with
// atoms): -prover its command line, or -prover-module its Python module,
// run by -python.
type ProverOptions struct {
	GlueOptions
}

// ProverUsage says what the options DeclareProverOptions declares do, for a
// tool's usage.
const ProverUsage = `Given -prover or -prover-module with -target isabelle or lean, the tool asks
that proof glue for the definition of each atom, function and type of the
environment with the define request, and writes the definition it gives in
place of the declaration's TODO(csdf) marker and declaration; one the glue
answers null for, and every one when the glue does not support define, stays
declared.
`

// DeclareProverOptions declares -prover, -prover-module and -python on
// flags, filling in o.
func DeclareProverOptions(flags *flag.FlagSet, o *ProverOptions) {
	flags.StringVar(&o.Line, "prover", "", "the command line of a proof glue asked for the definitions of the atoms, functions and types (define)")
	flags.StringVar(&o.Module, "prover-module", "", "the Python module (and its arguments) of a proof glue, such as \"csdfbmc.prover_glue isabelle defs.py\"")
	flags.StringVar(&o.Python, "python", "", "with -prover-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")
}

// ValidateProverOptions refuses the prover options a tool writing to t
// could not run with: the glue has one form, -python runs a module, and
// only a prover's target has definitions.
func ValidateProverOptions(o ProverOptions, t target.Name) error {
	switch {
	case o.Line != "" && o.Module != "":
		return errors.New("give -prover or -prover-module, not both")
	case o.Python != "" && o.Module == "":
		return errors.New("-python names the interpreter of -prover-module, which is not given")
	case o.named() && t != target.NameIsabelle && t != target.NameLean:
		return errors.New("-prover and -prover-module need -target isabelle or lean, whose skeletons a proof glue defines")
	}
	return nil
}

func (o ProverOptions) named() bool { return o.Line != "" || o.Module != "" }

// StartProver starts the proof glue o names and returns the definer that
// asks it, with the function that stops it. With no glue named, the
// definer is target.NoDefinitions.
func StartProver(o ProverOptions, inout *cli.ProcInout) (target.Definer, func() error, error) {
	if !o.named() {
		return target.NoDefinitions, func() error { return nil }, nil
	}
	g := o.GlueOptions
	g.LineFlag, g.ModuleFlag = "-prover", "-prover-module"
	c, err := StartGlue(g, inout)
	if err != nil {
		return nil, nil, err
	}
	if !c.Supports("define") {
		return target.NoDefinitions, c.Close, nil
	}
	return c.Define, c.Close, nil
}
