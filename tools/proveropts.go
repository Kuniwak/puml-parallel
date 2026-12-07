package tools

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// ProverOptions name the proof glue an obligation tool asks for the
// definitions of the environment (docs/GLUE_CAPABILITIES.md, Proving with
// atoms): -prover LANG=CMD the command line of the glue of the target's
// language, or -prover-module its Python module, run by -python.
type ProverOptions struct {
	GlueOptions
	// Provers are the command lines -prover gives, by language: only the
	// target's is used, so another is refused.
	Provers glue.Lines
	// Checks is the path of the checks data whose types define the type
	// predicates of the skeleton, if any.
	Checks string
}

// ProverUsage says what the options DeclareProverOptions declares do, for a
// tool's usage.
const ProverUsage = `Given -prover LANG=CMD, LANG the target's language, or -prover-module with
-target isabelle or lean, the tool asks that proof glue for the definition of each atom, function and type of the
environment with the define request, and writes the definition it gives in
place of the declaration's TODO(csdf) marker and declaration; one the glue
answers null for stays declared. It asks the glue for its prelude too, the
text it writes after the skeleton's value type and builtins, before its first
csdf_ declaration: csdfglue-isabelle and csdfglue-lean answer it with their
DEFS. prelude is required of a proof glue: one answering it with an error, or
not at all, exits 2 before anything is written. The glue has to provide proof and read the target's language. A glue providing rendering too, such as csdfglue-isabelle,
lifts the markers of a diagram written in the prover's language
(CSDF-LANGUAGE isabelle or lean), applications of the skeleton's csdf_*
constants, into the constructs the @ builtins give, so the obligation is that
of the same diagram written with them; a marker it cannot lift exits 2.

Given -checks FILE with -target isabelle or lean, the tool reads the checks
data (docs/GLUE_COMMANDS.md, Checks data and checks code) and defines the
predicate csdf_type_<name> of each type whose every value the data lists, by
those values, and asks the proof glue of no such type; a type of a sample, of
an on_demand_record or of values no literal writes stays declared, or is asked
of the proof glue. The tool reads nothing else of the data. A checks module,
not JSON, and malformed data exit 2.
`

// DeclareProverOptions declares -prover, -prover-module and -python on
// flags, filling in o.
func DeclareProverOptions(flags *flag.FlagSet, o *ProverOptions) {
	flags.Func("prover", "LANG=CMD: the command line of the proof glue of the target's language LANG, asked for the definitions of the atoms, functions and types (define); none by default", func(word string) error {
		return o.Provers.Give(word)
	})
	flags.StringVar(&o.Module, "prover-module", "", "the Python module (and its arguments) of a proof glue, such as \"csdfbmc.prover_glue isabelle defs.py\"")
	flags.StringVar(&o.Python, "python", "", "with -prover-module, the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)")
	flags.StringVar(&o.Checks, "checks", "", "the checks data (checks.json) whose types define the type predicates of the skeleton by their values")
}

// ValidateProverOptions refuses the prover options a tool writing to t
// could not run with: the glue has one form, -python runs a module, and
// only a prover's target has definitions.
func ValidateProverOptions(o ProverOptions, t target.Name) error {
	for lang := range o.Provers {
		if lang != string(t) {
			return fmt.Errorf("a proof glue of %s is given, but the target is %s: give -prover %s=CMD, or none", lang, t, t)
		}
	}
	o = o.chosen(t)
	switch {
	case o.Line != "" && o.Module != "":
		return errors.New("give -prover or -prover-module, not both")
	case o.Python != "" && o.Module == "":
		return errors.New("-python names the interpreter of -prover-module, which is not given")
	case o.named() && t != target.NameIsabelle && t != target.NameLean:
		return errors.New("-prover and -prover-module need -target isabelle or lean, whose skeletons a proof glue defines")
	case o.Checks != "" && t != target.NameIsabelle && t != target.NameLean:
		return errors.New("-checks needs -target isabelle or lean, whose skeletons its types define")
	}
	return nil
}

func (o ProverOptions) named() bool { return o.Line != "" || o.Module != "" }

// chosen is o with the -prover given for t as its command line.
func (o ProverOptions) chosen(t target.Name) ProverOptions {
	if line, ok := o.Provers[string(t)]; ok {
		o.Line = line
	}
	return o
}

// Prover is what an obligation tool reads and writes through the proof glue
// it is given: Define the definitions of the environment, and Lift how it
// reads the markers of a diagram's clauses.
type Prover struct {
	Define target.Definer
	Lift   coreio.Lift
}

// WithProver runs f with the proof glue o names, then stops the glue, the
// types of the checks data o.Checks names, if any, defined by their values
// (target.DefineTypes) and a checks file it cannot read refused with exit
// status 2 before f runs; with
// no glue named, the definer is target.NoDefinitions and no marker is
// lifted (coreio.NoLift). A glue providing rendering lifts the markers of
// a diagram written in the prover's language (docs/NO_BUILTIN_SYNTAX.md,
// Proof glues); one providing none lifts none. A glue that cannot start,
// that does not provide proof or that reads another prover than t is
// refused with exit status 2 before f runs, and so is one not answering
// prelude, which it is asked once before f runs; a marker it cannot lift is
// refused with exit status 2 too; and an error stopping the glue is f's too.
func WithProver(o ProverOptions, t target.Name, inout *cli.ProcInout, f func(Prover) error) error {
	o = o.chosen(t)
	if o.Checks != "" {
		d, err := ReadChecksData(o.Checks)
		if err != nil {
			return &ExitStatusError{Status: 2, Message: "-checks: " + err.Error()}
		}
		types := d.LiteralTypes()
		inner := f
		f = func(p Prover) error {
			p.Define = target.DefineTypes(types, p.Define)
			return inner(p)
		}
	}
	if !o.named() {
		return f(Prover{Define: target.NoDefinitions, Lift: coreio.NoLift})
	}
	g := o.GlueOptions
	g.LineFlag, g.ModuleFlag = "-prover", "-prover-module"
	c, err := StartGlue(g, inout)
	if err != nil {
		return &ExitStatusError{Status: 2, Message: err.Error()}
	}
	if err := c.RequireServices("proof"); err != nil {
		return &ExitStatusError{Status: 2, Message: errors.Join(fmt.Errorf("%w, the service of define", err), c.Close()).Error()}
	}
	if err := c.RequireLanguage(string(t)); err != nil {
		return &ExitStatusError{Status: 2, Message: errors.Join(fmt.Errorf("%w, the target", err), c.Close()).Error()}
	}
	prelude, err := c.Prelude()
	if err != nil {
		err = fmt.Errorf("prelude is a request every proof glue has to answer (docs/GLUE_COMMANDS.md, Proof definitions); the %s glue did not: %w", c.Language(), err)
		return &ExitStatusError{Status: 2, Message: errors.Join(err, c.Close()).Error()}
	}
	lift := coreio.NoLift
	if c.Provides("rendering") {
		r, err := c.Rendering()
		if err != nil {
			return &ExitStatusError{Status: 2, Message: errors.Join(err, c.Close()).Error()}
		}
		lift = rendering.LiftWith(r)
	}
	err = f(Prover{Define: target.Ask{Define: c.Define, AskPrelude: func() (string, error) { return prelude, nil }}, Lift: lift})
	if rerr := (*rendering.Error)(nil); errors.As(err, &rerr) {
		err = &ExitStatusError{Status: 2, Message: err.Error()}
	}
	return errors.Join(err, c.Close())
}

// LiftOr is how an obligation tool writing to t reads markers: those of a
// diagram recording t's language by p, every other by other (WithLift).
func (p Prover) LiftOr(t target.Name, other coreio.Lift) coreio.Lift {
	return func(f clause.And, role core.Role, l *core.Language) (clause.And, error) {
		// Dispatch, not a check: a diagram of another language is read
		// by other, which refuses one no glue given reads.
		if l != nil && l.Name == string(t) {
			return p.Lift(f, role, l)
		}
		return other(f, role, l)
	}
}
