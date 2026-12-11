// Package csdfirbmcshrinkcmd is the command csdfirbmcshrink: it reads a
// diagram's JSON on its standard input and writes it shrunk for bounded
// model checking by the reductions its flags choose, each decided by what
// the checks data reads: the state variables outside the cone of
// influence removed (explore.Coned), the maps whose instances move
// independently annotated for --por (explore.Independence), and what
// --symmetry renames annotated as SYMMETRIC declares
// (explore.SymmetryAnnotated). Only bounded model checking reads what it
// writes, so no pass over CSDF-IR depends on the checks data.
package csdfirbmcshrinkcmd

import (
	"encoding/json"
	"errors"
	"flag"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/checkspass"
)

// Name is the command's name.
const Name = "csdfirbmcshrink"

// Summary is the line csdfhelp says the command in.
const Summary = "Shrinks a diagram's JSON for bounded model checking by the cone of influence, partial-order reduction and symmetry of the checks data."

// Options are the command's: those of a checks pass, and the reductions
// chosen, at least one.
type Options struct {
	*checkspass.Options
	Cone, POR, Symmetry bool
}

var usage = checkspass.Usage{Head: `Usage: %[1]s [options] CHECKS < DIAGRAM.json > SHRUNK.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, and writes it to the standard output shrunk for bounded model
checking by the reductions given, in this order, each decided by what the
checks data CHECKS reads:

-cone       removes the state variables outside the cone of influence:
            those whose values decide, along no path, whether a step can
            be taken, what it leads to in the others, or what an
            invariant or a ghost update reads. Each is removed from the
            states holding it, with the conjuncts of the posts giving it
            one value (an equality to a term, a frame, an update), and
            the diagram is annotated with them ("annotations":
            {"csdfirbmcshrink": {"removed": [...]}}), which a driver's report
            names, so that its reader tells a variable not in the model
            from one absent. The states and the traces a walk finds are
            those of csdfirbmc --cone.
-por        annotates, for a driver's --por, the maps whose instances
            move independently in each control state ("annotations":
            {"csdfirbmcshrink": {"independent": {STATE: {MAP: {EDGE:
            FIELD}}}}}). A map is independent in a control state when
            every edge out of it is a self-loop and none is tau, every
            edge writing the map moves the instance at its received field
            alone and updates no ghost, and no other edge, no invariant
            and no ghost update reads the map.
-symmetry   annotates, for a driver's --symmetry, what it renames a state
            by, as CHECKS declares SYMMETRIC ("annotations": {"csdfirbmcshrink":
            {"symmetry": {"groups": [[ID, ...], ...], "names": [...],
            "fields": [...], "maps": [...]}}}). The declaration is the
            user's assertion, which is not judged here: run csdflint
            -checks CHECKS on the diagram before relying on --symmetry. A
            declaration that says no groups is refused.

What a function the checks data names reads, and the values of its types,
are told by the glue of the language the diagram records: the one
-evaluator gives for it, else csdfglue-LANG on the PATH; a diagram
recording no language takes the one glue given. Refused, with exit 2 and
why: no reduction given, checks data naming an update of a ghost or an
invariant with no such glue, a glue given of another language only, a
property reading any name, and a post giving a removed variable otherwise
than by one value.

Options:
`, Examples: `Examples:
  $ %[1]s -cone -por -evaluator 'go=csdfglue-go defs.go' checks.json < printer.json > shrunk.json
  $ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model shrunk.json checks.json
`}

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		o := &Options{}
		pass, err := checkspass.ParseOptions(Name, usage, args, inout, func(flags *flag.FlagSet) {
			flags.BoolVar(&o.Cone, "cone", false, "remove the state variables outside the cone of influence of CHECKS")
			flags.BoolVar(&o.POR, "por", false, "annotate the maps whose instances move independently, for --por")
			flags.BoolVar(&o.Symmetry, "symmetry", false, "annotate what --symmetry renames, as CHECKS declares SYMMETRIC")
		})
		if err != nil {
			return nil, err
		}
		o.Options = pass
		return o, nil
	}
}

// NewMainFunc writes the shrunk diagram.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(o *Options, inout *cli.ProcInout) error {
		return checkspass.NewMainFunc(shrink(o))(o.Options, inout)
	}
}

// errNoReduction is the refusal of a command line giving no reduction.
var errNoReduction = errors.New("give -cone, -por or -symmetry: the reductions to shrink the diagram by")

// shrink is the pass of the reductions o chooses, in order: the cone
// first, so the others see the diagram without what it removes.
func shrink(o *Options) checkspass.Pass {
	return func(in checkspass.Input, g *gluelaunch.Lazy) ([]byte, error) {
		if !o.Cone && !o.POR && !o.Symmetry {
			return nil, errNoReduction
		}
		steps := []struct {
			chosen bool
			pass   checkspass.Pass
		}{
			{o.Cone, checkspass.OfReads(explore.Coned)},
			{o.POR, checkspass.OfReads(explore.Independence)},
			{o.Symmetry, symmetric},
		}
		for _, s := range steps {
			if !s.chosen {
				continue
			}
			raw, err := s.pass(in, g)
			if err != nil {
				return nil, err
			}
			if in, err = withRaw(in, raw); err != nil {
				return nil, err
			}
		}
		return in.Raw, nil
	}
}

// withRaw is in with the diagram raw, which a reduction wrote, in place
// of its own.
func withRaw(in checkspass.Input, raw []byte) (checkspass.Input, error) {
	var doc core.DiagramDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return in, err
	}
	d, err := doc.Diagram()
	if err != nil {
		return in, err
	}
	in.Raw, in.Diagram = raw, d
	return in, nil
}

// symmetric is the diagram of in annotated with its symmetry, the values
// of its types those g's DEFS give.
func symmetric(in checkspass.Input, g *gluelaunch.Lazy) ([]byte, error) {
	types, err := in.Data.TypesGiven(g.Types)
	if err != nil {
		return nil, err
	}
	c, err := in.Data.Glue(types)
	if err != nil {
		return nil, err
	}
	return explore.SymmetryAnnotated(in.Raw, in.Diagram, c)
}
