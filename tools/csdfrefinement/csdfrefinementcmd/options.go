package csdfrefinementcmd

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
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
	Mode obligationir.IRRefinementMode
	// Target is the target -target selects, "" for the obligation over
	// the proof model, -prover given and -target not.
	Target target.Name
	// Prover names the proof glue asked for definitions, if any.
	Prover toolprover.ProverOptions
	Spec   toolinput.FileInput
	Impl   toolinput.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// abbreviations are the short spellings of the models -m takes.
var abbreviations = map[string]obligationir.IRRefinementMode{
	"t":  obligationir.IRRefinementModeTrace,
	"f":  obligationir.IRRefinementModeStableFailure,
	"fd": obligationir.IRRefinementModeFailuresDivergence,
}

// ParseMode maps a -m spelling to the model the obligation is stated in. Both the
// short and the long name are accepted; there is no default, because which model
// a refinement holds in is a different claim in each case.
func ParseMode(s string) (obligationir.IRRefinementMode, error) {
	if s == "" {
		return "", errors.New("-m is required (want t|trace, f|stable-failure, or fd|failures-divergence)")
	}
	if m, ok := abbreviations[s]; ok {
		return m, nil
	}
	m, err := obligationir.ParseIRRefinementMode(s)
	if err != nil {
		return "", fmt.Errorf("unknown -m %q (want t|trace, f|stable-failure, or fd|failures-divergence)", s)
	}
	return m, nil
}

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfrefinement", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			io.WriteString(w, `Usage: csdfrefinement -m <model> [options] abs.puml detail.puml

Given -prover LANG=CMD and no -target, writes the obligation over the proof
model (docs/PROOF_MODEL.md) that the Impl, the second diagram, refines the
Spec, the first, both written in the proof glue's language, in the model of
-m, as the proof glue answers it, under -o DIR, a directory new or empty,
with the checks data of -checks FILE (csdf-checks 2): the glue's DEFS
(defs), the models emit writes, in Csdf_Spec and Csdf_Impl, and the theorems
in Csdf_Obligation with the file building them (obligation), left unproved:
refines_t, the traces of the Impl are the Spec's (t); refines_f, so are its
traces and stable failures (f); and for fd refines_f, spec_livelock_free and
impl_livelock_free. Nothing is built.

Otherwise compiles a refinement proof obligation for two Composable State
Diagrams to the target selected by -target and exits 0. The first diagram is the Spec (the
abstract side) and the second is the Impl (the concrete side); the obligation
states that every behaviour of the Impl is allowed by the Spec, which is the
direction FDR checks.

Models selected by -m, which is mandatory:

  t  | trace                the traces of the Impl are traces of the Spec
  f  | stable-failure       likewise for stable failures, which subsumes traces
  fd | failures-divergence  likewise for failures and divergences

Targets selected by -target:

  ir-json   a prover-agnostic JSON obligation IR (default)
  isabelle  an Isabelle/HOL skeleton importing CSP-Prover
  lean      a Lean 4 skeleton importing lean-csp-prover

The diagrams are read as formulas (docs/SYNTAX.md) and their clauses spelled in
the target as csdflivelockfree spells them: only the environment - each atom
(csdf_atom_<text>), function (csdf_fn_<name>) and type (csdf_type_<name>) - is declared
uninterpreted, under a TODO(csdf) marker, once for both diagrams. Whether the
refinement holds depends on it, so the exit status never encodes the verdict;
treat an artifact that still carries a marker as undischarged. Nothing is ever
defined as True on the diagram's behalf, because that is not a placeholder but a
different diagram, in which every guard holds.

An event carries the value of each of its fields, in order: an event of a
channel is the channel applied to them, so inc?k with k = 1 and with k = 2 are
two events. Each edge of a state is an external choice of the events it can
perform - its received fields of their types, for which some values after it
pass its guard and post - followed by an internal choice of those values after
it; an end edge is SKIP. A channel with one number of
fields in one place and another elsewhere is refused. The builtins are defined
and what they mean proved, as for csdflivelockfree. The refinement is stated
under no hypothesis, and so is
initialisable_S/_I, stated in every model: of the Impl it is what keeps the
refinement from holding vacuously, since an Impl that cannot start is DIV, and it
must not rest on what the Impl assumes; of the Spec it is a sanity check, which
may fail to prove when the Spec can start only under its assumptions, as
expected. The
assume notes of a diagram (see docs/SYNTAX.md), as assume_<id>_S or
assume_<id>_I, are hypotheses only of that side's livelock freedom under -m fd,
so the FD conclusion is conditional on the Impl's assumptions. An assumption of
the Impl could make the refinement hold vacuously, and one of the Spec, of
liveness, is no claim traces or stable failures can state.

CSP-Prover has no failures-divergences model, so -m fd emits the standard
reduction instead: a divergence-freedom obligation per side - the csdflivelockfree
obligation inlined, beside the initialisability obligation, since DIV diverges
on the empty trace - plus the
stable-failures refinement. Note that the Spec-side obligations are stronger than
FD refinement needs: DIV is the bottom of the FD model, so Spec ⊑FD Impl holds
even for a diverging Spec. Reducing to <=F cannot see that, so -m fd cannot
decide a refinement whose Spec side diverges.

Checking the emitted theory needs the corresponding library: CSP-Prover for
isabelle (the Isabelle2025 fork at github.com/Kuniwak/CSP-Prover; build its
CSP_F session; the ROOT under -o extends it), and lean-csp-prover for lean
(github.com/Kuniwak/lean-csp-prover, which the lakefile.toml under -o
requires). The two skeletons mirror each other declaration for declaration,
so they can be read side by side. The obligation is Refinement_Obligation.thy
or Refinement_Obligation.lean under -o DIR, beside the base theory it imports;
the session of the ROOT extends CSP_F (CSP_T for -m t):

`+isabelle.Root("Csdf_Obligation", "CSP_F", isabelle.RefinementTheory)+`
At most one argument may be "-", which reads that diagram from standard input.

`+toolprover.ProverUsage+`
`+toolglue.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfrefinement -m t abs.puml detail.puml
  $ csdfrefinement -m fd -target isabelle -o obligation abs.puml detail.puml
  $ csdfrefinement -m f -prover 'isabelle=csdfglue-isabelle CsdfDefs.thy' -checks checks.json -o obligation abs.puml detail.puml
  $ csdfparallel a.puml b.puml | csdfrefinement -m f abs.puml -
`)
		}

		var mode string
		flags.StringVar(&mode, "m", "", "model: t|trace, f|stable-failure, or fd|failures-divergence (required)")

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
			return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		m, err := ParseMode(mode)
		if err != nil {
			return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: %w", err)
		}

		if !tools.FlagGiven(flags, "target") && len(prover.Provers) > 0 {
			// The obligation over the proof model (docs/PROOF_MODEL.md, Tools).
			tgt = ""
			if err := toolobligation.ValidateObligationOptions(prover); err != nil {
				return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: %w", err)
			}
		} else {
			if err := target.ValidateRefinement(target.Name(tgt)); err != nil {
				return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: %w", err)
			}
			if err := toolprover.ValidateProverOptions(prover, target.Name(tgt)); err != nil {
				return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: %w", err)
			}
		}

		bss, err := toolinput.ValidateArgsAsTwoFilePaths(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfrefinementcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}

		return &Options{
			Glue:   glue,
			Common: commonOpts,
			Mode:   m,
			Target: target.Name(tgt),
			Prover: prover,
			Spec:   bss[0],
			Impl:   bss[1],
		}, nil
	}
}
