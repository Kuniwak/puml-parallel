package proofmodel

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Kind is what an obligation states of a model (docs/PROOF_MODEL.md,
// Obligations).
type Kind string

// The kinds of an obligation.
const (
	KindInvariant    Kind = "invariant"
	KindDeadlockFree Kind = "deadlock-free"
	KindLivelockFree Kind = "livelock-free"
	KindRefinement   Kind = "refinement"
)

// Mode is the semantic model a refinement is stated in, as csdfrefinement
// -m spells it.
type Mode string

// The modes of a refinement.
const (
	ModeTrace              Mode = "trace"
	ModeStableFailure      Mode = "stable-failure"
	ModeFailuresDivergence Mode = "failures-divergence"
)

// ObligationTheory is the name of the theory, or module, of the theorem
// of an obligation.
const ObligationTheory = "Csdf_Obligation"

// Theories are the model theories an obligation of kind is stated over,
// one for each diagram it takes, as Emit writes them: SpecTheory and
// ImplTheory of a refinement, ModelTheory of any other kind.
func Theories(kind Kind) []string {
	if kind == KindRefinement {
		return []string{SpecTheory, ImplTheory}
	}
	return []string{ModelTheory}
}

// Obligation is the theorems of kind, in mode for a refinement, over the
// models of ds, one for each of Theories(kind), with the checks data, in
// prover, by file name: the theory ObligationTheory, importing the model
// theories Emit writes of ds, and the file building it with them, the base
// library and DEFS, the theories of the files defs names. The theorems are
// left unproved. A shape Emit refuses is refused alike.
func Obligation(kind Kind, mode Mode, ds []*core.Diagram, data *checks.Data, prover Prover, defs []string) (map[string]string, error) {
	sp, ok := spellings[prover]
	if !ok {
		return nil, fmt.Errorf("proofmodel.Obligation: no proof glue of %q", prover)
	}
	theories := Theories(kind)
	if len(ds) != len(theories) {
		return nil, fmt.Errorf("an obligation of %s takes %d diagram(s), not %d", kind, len(theories), len(ds))
	}
	models := make([]stated, len(ds))
	for i, d := range ds {
		p, err := modelParts(d, data, prover, sp)
		if err != nil {
			return nil, err
		}
		models[i] = stated{theory: theories[i], parts: p}
	}
	thms, err := theorems(kind, mode, data, models, sp)
	if err != nil {
		return nil, err
	}
	build, buildText := sp.build(sortedImports(defs, sp.ext), theories)
	return map[string]string{
		ObligationTheory + sp.ext: sp.obligation(theories, models[0].env, thms),
		build:                     buildText,
	}, nil
}

// stated is a model an obligation reads: the theory it is in and its
// definitions.
type stated struct {
	theory string
	parts
}

// def is the reference of the definition name of m, of the text text,
// applied to the functions of the environment it reads.
func (m stated) def(sp spelling, name, text string) string {
	var env []string
	for k := range m.env {
		if reads(text, k) {
			env = append(env, envName(k))
		}
	}
	return sp.ref(m.theory, name, env)
}

// reads reports whether text, a definition of a model, calls the k-th
// function of the environment, as emit writes a call.
func reads(text string, k int) bool {
	return strings.Contains(text, "("+envName(k)+" ") || strings.Contains(text, "("+envName(k)+")")
}

func (m stated) init(sp spelling) string  { return m.def(sp, "csdf_init", m.parts.init) }
func (m stated) trans(sp spelling) string { return m.def(sp, "csdf_trans", m.parts.trans) }
func (m stated) ends(sp spelling) string  { return m.def(sp, "csdf_ends", m.parts.ends) }

// theorem is a theorem of an obligation: its name and the predicate of
// the base library it applies to its arguments.
type theorem struct {
	name, predicate string
	args            []string
}

// theorems are the theorems of kind, in mode for a refinement, over the
// models ms with the checks data.
func theorems(kind Kind, mode Mode, data *checks.Data, ms []stated, sp spelling) ([]theorem, error) {
	m := ms[0]
	switch kind {
	case KindInvariant:
		if len(data.Invariants) == 0 {
			return nil, errors.New("the checks data gives no invariant")
		}
		var out []theorem
		for i, inv := range data.Invariants {
			out = append(out, theorem{"invariant_" + strconv.Itoa(i), "csdf_invariant", []string{m.init(sp), m.trans(sp), inv.Holds}})
		}
		return out, nil
	case KindDeadlockFree:
		return []theorem{{"deadlock_free", "csdf_deadlock_free", []string{m.init(sp), m.trans(sp), m.ends(sp)}}}, nil
	case KindLivelockFree:
		return []theorem{livelockFree("livelock_free", m, sp)}, nil
	case KindRefinement:
		spec, impl := ms[0], ms[1]
		sides := []string{spec.init(sp), spec.trans(sp), spec.ends(sp), impl.init(sp), impl.trans(sp), impl.ends(sp)}
		switch mode {
		case ModeTrace:
			return []theorem{{"refines_t", "csdf_traces_refine", sides}}, nil
		case ModeStableFailure:
			return []theorem{{"refines_f", "csdf_failures_refine", sides}}, nil
		case ModeFailuresDivergence:
			return []theorem{{"refines_f", "csdf_failures_refine", sides}, livelockFree("spec_livelock_free", spec, sp), livelockFree("impl_livelock_free", impl, sp)}, nil
		}
		return nil, fmt.Errorf("no mode of refinement %q: give %s, %s or %s", mode, ModeTrace, ModeStableFailure, ModeFailuresDivergence)
	}
	return nil, fmt.Errorf("no kind of obligation %q", kind)
}

// livelockFree is the theorem named name that m is livelock free.
func livelockFree(name string, m stated, sp spelling) theorem {
	return theorem{name, "csdf_livelock_free", []string{m.init(sp), m.trans(sp)}}
}
