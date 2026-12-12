// Package toolprover is the options naming the proof glue of an obligation tool
// (obligationirc, csdfrefinement, csdflivelockfree) and the running of it.
package toolprover

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/outdir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// ProverOptions name the proof glue an obligation tool asks for the
// definitions of the environment (docs/GLUE_CAPABILITIES.md, Proving with
// atoms): -prover LANG=CMD the command line of the glue of the target's
// language.
type ProverOptions struct {
	// Line is the command line of the proof glue of the target, the one
	// of Provers given for its language.
	Line string
	// Provers are the command lines -prover gives, by language: only the
	// target's is used, so another is refused.
	Provers protocol.Lines
	// Out is the directory -o names, which a prover's skeleton is written
	// under.
	Out string
	// Checks is the path of the checks data whose types define the type
	// predicates of the skeleton, if any.
	Checks string
}

// ProverUsage says what the options DeclareProverOptions declares do, for a
// tool's usage.
const ProverUsage = `With -target isabelle or lean the tool writes the skeleton under -o DIR, a
directory new or empty, refusing any other with exit 1, as three theories, or
modules (docs/GLUE_COMMANDS.md, Proof definitions):

  the base theory   Csdf_Value.thy (Lean CsdfValue.lean): the value type, what
                    a map is and the builtins every obligation defines, the
                    same for every diagram;
  DEFS              the files the proof glue answers defs with, verbatim;
  the obligation    importing the base theory and every DEFS, holding the
                    builtins the diagram reads, the declarations, the
                    definitions and the theorem;

and the file building them in DIR: a ROOT of the session Csdf_Obligation
(isabelle build -d DIR Csdf_Obligation, with -d of CSP-Prover for a
refinement), or a lakefile.toml of a package requiring Mathlib, and
lean-csp-prover for a refinement (lake build in DIR). A session or a package
DEFS imports beyond those is the user's to add. Nothing is built. Without -o
such a target exits 1; -target ir-json writes to standard output and takes no
-o.

Given -prover LANG=CMD, LANG the target's language, with -target isabelle or
lean, the tool asks that proof glue for the definition of each atom, function and type of the
environment with the define request, and writes the definition it gives in
place of the declaration's TODO(csdf) marker and declaration; one the glue
answers null for stays declared. It asks the glue for its DEFS too (defs), the
files of theories, or modules, it writes beside the base theory and the
obligation, which imports them: csdfglue-isabelle, csdfglue-lean and
csdfglue-PROVER-noprover answer it with their DEFS. defs is required of a proof glue: one answering it with an
error, or not at all, exits 2 before anything is written. The glue has to provide proof and read the target's language. A glue providing rendering too, such as csdfglue-isabelle,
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

// DeclareProverOptions declares -prover, -o and -checks on flags, filling
// in o.
func DeclareProverOptions(flags *flag.FlagSet, o *ProverOptions) {
	flags.Func("prover", "LANG=CMD: the command line of the proof glue of the target's language LANG, asked for the definitions of the atoms, functions and types (define); none by default", func(word string) error {
		return o.Provers.Give(word)
	})
	flags.StringVar(&o.Out, "o", "", "with -target isabelle or lean, the directory, new or empty, the skeleton is written under (required)")
	flags.StringVar(&o.Checks, "checks", "", "the checks data (checks.json) whose types define the type predicates of the skeleton by their values")
}

// ValidateProverOptions refuses the prover options a tool writing to t
// could not run with: only a prover's target has definitions.
func ValidateProverOptions(o ProverOptions, t target.Name) error {
	for lang := range o.Provers {
		if lang != string(t) {
			return fmt.Errorf("a proof glue of %s is given, but the target is %s: give -prover %s=CMD, or none", lang, t, t)
		}
	}
	o = o.chosen(t)
	switch {
	case o.Line != "" && t != target.NameIsabelle && t != target.NameLean:
		return errors.New("-prover needs -target isabelle or lean, whose skeletons a proof glue defines")
	case o.Checks != "" && t != target.NameIsabelle && t != target.NameLean:
		return errors.New("-checks needs -target isabelle or lean, whose skeletons its types define")
	case o.Out != "" && t != target.NameIsabelle && t != target.NameLean:
		return errors.New("-o needs -target isabelle or lean, whose skeletons are files; -target ir-json writes to standard output")
	case o.Out == "" && (t == target.NameIsabelle || t == target.NameLean):
		return fmt.Errorf("-target %s writes a skeleton of several files; give -o DIR, a directory new or empty", t)
	}
	return nil
}

// chosen is o with the -prover given for t as its command line.
func (o ProverOptions) chosen(t target.Name) ProverOptions {
	if line, ok := o.Provers[string(t)]; ok {
		o.Line = line
	}
	return o
}

// Prover is what an obligation tool reads and writes through the proof glue
// it is given: Define the definitions of the environment, Lift how it
// reads the markers of a diagram's clauses, and Out where it writes the
// obligation.
type Prover struct {
	Define target.Definer
	Lift   coreio.Lift
	Out    target.Out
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
// defs, which it is asked once before f runs; a marker it cannot lift is
// refused with exit status 2 too; and an error stopping the glue is f's too.
// f writes the obligation by its Out: ir-json to standard output, a
// prover's skeleton under o.Out, refused before anything runs unless it is
// new or empty.
func WithProver(o ProverOptions, t target.Name, inout *cli.ProcInout, f func(Prover) error) error {
	o = o.chosen(t)
	if o.Out != "" {
		if err := outdir.NewOrEmpty(o.Out); err != nil {
			return fmt.Errorf("-o %w", err)
		}
	}
	out := target.Out{Stdout: inout.Stdout, Write: func(files target.Files) error {
		return outdir.WriteFiles(o.Out, files)
	}}
	inner := f
	f = func(p Prover) error {
		p.Out = out
		return inner(p)
	}
	if o.Checks != "" {
		domains, err := toolinput.ReadProverTypes(o.Checks)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: "-checks: " + err.Error()}
		}
		types := checks.LiteralTypes(domains)
		withOut := f
		f = func(p Prover) error {
			p.Define = target.DefineTypes(types, p.Define)
			return withOut(p)
		}
	}
	if o.Line == "" {
		return f(Prover{Define: target.NoDefinitions, Lift: coreio.NoLift})
	}
	c, defs, lift, err := startProofGlue(o.Line, string(t), "the target", inout)
	if err != nil {
		return err
	}
	err = f(Prover{Define: target.Ask{Define: c.Define, AskDefs: func() (map[string]string, error) { return defs, nil }}, Lift: lift})
	if rerr := (*rendering.Error)(nil); errors.As(err, &rerr) {
		err = &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	return errors.Join(err, c.Close())
}

// startProofGlue starts the proof glue of the command line line, of the
// language lang, the language of what (in the errors), asking it for its
// DEFS and, when it provides rendering, how it lifts a marker. A glue that
// cannot start, that does not provide proof, that reads another language
// or that does not answer defs is refused with exit status 2, stopped.
func startProofGlue(line, lang, what string, inout *cli.ProcInout) (*protocol.Client, map[string]string, coreio.Lift, error) {
	c, err := toolglue.StartGlue(toolglue.GlueOptions{Line: line, LineFlag: "-prover"}, inout)
	if err != nil {
		return nil, nil, nil, &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	if err := c.RequireServices("proof"); err != nil {
		return nil, nil, nil, &tools.ExitStatusError{Status: 2, Message: errors.Join(fmt.Errorf("%w, the service of define", err), c.Close()).Error()}
	}
	if err := c.RequireLanguage(lang); err != nil {
		return nil, nil, nil, &tools.ExitStatusError{Status: 2, Message: errors.Join(fmt.Errorf("%w, %s", err, what), c.Close()).Error()}
	}
	defs, err := c.Defs()
	if err != nil {
		err = fmt.Errorf("defs is a request every proof glue has to answer (docs/GLUE_COMMANDS.md, Proof definitions); the %s glue did not: %w", c.Language(), err)
		return nil, nil, nil, &tools.ExitStatusError{Status: 2, Message: errors.Join(err, c.Close()).Error()}
	}
	lift := coreio.NoLift
	if c.Provides("rendering") {
		r, err := c.Rendering()
		if err != nil {
			return nil, nil, nil, &tools.ExitStatusError{Status: 2, Message: errors.Join(err, c.Close()).Error()}
		}
		lift = rendering.LiftWith(r)
	}
	return c, defs, lift, nil
}

// LiftOr is how an obligation tool writing to t reads markers: those of a
// diagram recording t's language by p, every other by other (WithLift).
func (p Prover) LiftOr(t target.Name, other coreio.Lift) coreio.Lift {
	return func(f clause.And, role core.Role, l *core.Language) (core.Lifted, error) {
		// Dispatch, not a check: a diagram of another language is read
		// by other, which refuses one no glue given reads.
		if l != nil && l.Name == string(t) {
			return p.Lift(f, role, l)
		}
		return other(f, role, l)
	}
}

// ValidateObligationOptions refuses the prover options an obligation over
// the proof model (Obligation) could not run with: it takes the one proof
// glue of the diagrams' language, the checks data and the directory it
// writes under.
func ValidateObligationOptions(o ProverOptions) error {
	switch {
	case len(o.Provers) != 1:
		return fmt.Errorf("give the one proof glue of the diagrams' language by -prover LANG=CMD, not %d", len(o.Provers))
	case o.Checks == "":
		return errors.New("give the checks data by -checks FILE (docs/GLUE_COMMANDS.md, Checks data and checks code)")
	case o.Out == "":
		return errors.New("give the directory the obligation is written under by -o DIR, a directory new or empty")
	}
	return nil
}

// Obligation writes under o.Out, a directory new or empty, the obligation
// of kind, in mode for a refinement, over the diagrams of inputs, one for
// each of proofmodel.Theories(kind) (docs/PROOF_MODEL.md, Tools), with the
// checks data o.Checks, as the one proof glue -prover gives answers it:
// its DEFS (defs), the model emit writes of each diagram in its theory,
// read through the glue's markers, and the theorems and the file building
// it all (obligation). Nothing is built. A glue that cannot start, that does not
// provide proof and emit or that refuses a request, checks data a BMC
// refuses and a directory not new or empty are refused with exit status 2.
func Obligation(o ProverOptions, kind proofmodel.Kind, mode proofmodel.Mode, inputs []toolinput.FileInput, inout *cli.ProcInout) error {
	if err := obligation(o, kind, mode, inputs, inout); err != nil {
		var exit *tools.ExitStatusError
		if errors.As(err, &exit) {
			return err
		}
		return &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	return nil
}

func obligation(o ProverOptions, kind proofmodel.Kind, mode proofmodel.Mode, inputs []toolinput.FileInput, inout *cli.ProcInout) error {
	data, err := os.ReadFile(o.Checks)
	if err != nil {
		return err
	}
	if _, err := checks.ReadData(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("-checks %s: %w", o.Checks, err)
	}
	if err := outdir.NewOrEmpty(o.Out); err != nil {
		return fmt.Errorf("-o %w", err)
	}
	var lang, line string
	for lang, line = range o.Provers {
	}
	c, defs, lift, err := startProofGlue(line, lang, "the language of -prover", inout)
	if err != nil {
		return err
	}
	files, err := obligationFiles(c, kind, mode, inputs, data, lift)
	if err = errors.Join(err, c.Close()); err != nil {
		return err
	}
	for name, text := range defs {
		files[name] = []byte(text)
	}
	return outdir.WriteFiles(o.Out, files)
}

// obligationFiles are the files c answers emit of each diagram of inputs,
// read by lift, in its theory, and the obligation of kind, in mode, over
// them, with the checks data.
func obligationFiles(c *protocol.Client, kind proofmodel.Kind, mode proofmodel.Mode, inputs []toolinput.FileInput, data []byte, lift coreio.Lift) (map[string][]byte, error) {
	if err := c.RequireServices("emit"); err != nil {
		return nil, err
	}
	theories := proofmodel.Theories(kind)
	if len(inputs) != len(theories) {
		return nil, fmt.Errorf("an obligation of %s takes %d diagram(s), not %d", kind, len(theories), len(inputs))
	}
	files := map[string][]byte{}
	diagrams := make([][]byte, len(inputs))
	for i, in := range inputs {
		d, err := coreio.ReadBytes(in.Name, bytes.NewReader(in.Bytes), lift)
		if err != nil {
			return nil, err
		}
		doc, err := core.DiagramDocOf(d)
		if err != nil {
			return nil, err
		}
		if diagrams[i], err = json.Marshal(doc); err != nil {
			return nil, err
		}
		emitted, err := c.Emit(diagrams[i], data, theories[i])
		if err != nil {
			return nil, err
		}
		maps.Copy(files, emitted)
	}
	theorem, err := c.Obligation(protocol.ObligationRequest{Kind: string(kind), Mode: string(mode), Diagrams: diagrams, Checks: data})
	if err != nil {
		return nil, err
	}
	maps.Copy(files, theorem)
	return files, nil
}
