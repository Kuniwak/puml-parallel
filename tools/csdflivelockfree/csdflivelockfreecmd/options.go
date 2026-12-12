package csdflivelockfreecmd

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolobligation"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
)

type Options struct {
	Common *tools.CommonOptions
	// Glue names the glues lifting the markers of a diagram's language.
	Glue gluelaunch.GivenGlues
	// Target is the target -target selects, "" for the obligation over
	// the proof model, -prover given and -target not.
	Target target.Name
	// Prover names the proof glue asked for definitions, if any.
	Prover toolprover.ProverOptions
	Input  toolinput.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdflivelockfree", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			io.WriteString(w, `Usage: csdflivelockfree [options] [file.puml|file.png]

Given -prover LANG=CMD and no -target, writes the obligation over the proof
model (docs/PROOF_MODEL.md): the diagram, written in the proof glue's
language, is livelock free, wf_on (Collect reach) tau^-1, as the proof glue
answers it, under -o DIR, a directory new or empty, with the checks data of
-checks FILE (csdf-checks 2): the glue's DEFS (defs), the model emit writes,
and the theorem Csdf_Obligation with the file building them (obligation).
Nothing is built.

Otherwise compiles a livelock-freedom proof obligation for a Composable State
Diagram to the target selected by -target and exits 0:

  ir-json   a prover-agnostic JSON obligation IR (default)
  isabelle  an Isabelle/HOL proof-obligation skeleton
  lean      a Lean 4 proof-obligation skeleton

The clauses are read as formulas (docs/SYNTAX.md) and spelled in the target,
not left opaque: a builtin is an equality or a csdf_* predicate, an ∃ a
quantifier relativized to its type, an entry of a map csdf_index and a field
csdf_field_<name>. What stays uninterpreted is the environment: each atom becomes a
predicate csdf_atom_<text> applied to its holes, each function csdf_fn_<name> and each
type csdf_type_<name>, declared - "opaque" in Lean, "consts" in Isabelle - under a
TODO(csdf) marker and a comment carrying the text it was named by. A state
variable and a received field are of the type the diagram declares of them,
and one of the type any is quantified without restriction. Nothing is ever defined as True on the
diagram's behalf, because that is not a placeholder but a different diagram.
The builtins are defined, a map being a ValMap of the value type, and what the
csdf_* predicates mean is proved from the definitions as csdf_lemma_<i>, so the
theorem rests on no axiom. The theorem states well-foundedness of the tau relation restricted to
the states reachable from init via the step relation, so that valuations the
diagram can never enter cannot falsify it. Formalising the environment and
discharging the theorem is left to a human or LLM; treat an artifact that still
carries a TODO(csdf) marker as undischarged. CSDF names are not prover
identifiers, so every name is encoded behind a prefix of its kind. The IR sets
structurally=true when no reachable "tau" cycle exists, in which case no
obligation is emitted at all.

An assume note of the diagram ("note as <id>" holding "assume <text>", see
docs/SYNTAX.md) is what the diagram assumes of its runs as a whole, such as a
fairness assumption no guard can state. The IR lists them under "assumptions";
for isabelle and lean each becomes an uninterpreted proposition named
assume_<id>, declared like an atom under a TODO(csdf) marker, and the
theorem is stated under those hypotheses. A file argument, a "-" argument,
and standard input are all equivalent.

For isabelle and lean the obligation is Livelock_Obligation.thy or
Livelock_Obligation.lean under -o DIR, beside the base theory it imports and
the file building them; the session of the ROOT extends HOL:

`+isabelle.Root("Csdf_Obligation", "HOL", isabelle.LivelockTheory)+`
`+toolprover.ProverUsage+`
`+toolglue.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree path/to/file.puml
  $ csdflivelockfree < path/to/file.puml
  $ csdfparallel a.puml b.puml | csdflivelockfree -
  $ csdflivelockfree -target isabelle -o obligation path/to/file.puml
  $ csdflivelockfree -prover 'isabelle=csdfglue-isabelle CsdfDefs.thy' -checks checks.json -o obligation file.puml

See examples/csdflivelockfree/ for a diagram, the commands run on it and what they print.
`)
		}

		var tgt string
		flags.StringVar(&tgt, "target", string(target.NameIRJSON), "output target: ir-json|isabelle|lean")
		var prover toolprover.ProverOptions
		toolprover.DeclareProverOptions(flags, &prover)

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		var glue gluelaunch.GivenGlues
		toolglue.DeclareLiftOptions(flags, &glue)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdflivelockfreecmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdflivelockfreecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		if !tools.FlagGiven(flags, "target") && len(prover.Provers) > 0 {
			// The obligation over the proof model (docs/PROOF_MODEL.md, Tools).
			tgt = ""
			if err := toolobligation.ValidateObligationOptions(prover); err != nil {
				return nil, fmt.Errorf("csdflivelockfreecmd.NewParseOptionsFunc: %w", err)
			}
		} else {
			if err := target.Validate(target.Name(tgt)); err != nil {
				return nil, fmt.Errorf("csdflivelockfreecmd.NewParseOptionsFunc: %w", err)
			}
			if err := toolprover.ValidateProverOptions(prover, target.Name(tgt)); err != nil {
				return nil, fmt.Errorf("csdflivelockfreecmd.NewParseOptionsFunc: %w", err)
			}
		}

		in, err := toolinput.ValidateArgsAsInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdflivelockfreecmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return &Options{Glue: glue, Common: commonOpts, Target: target.Name(tgt), Prover: prover, Input: in}, nil
	}
}
