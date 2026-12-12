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
)

// ObligationTheory is the name of the theory, or module, of the theorem
// of an obligation.
const ObligationTheory = "Csdf_Obligation"

// Obligation is the theorem of kind over the model of the one diagram of
// ds with the checks data, in prover, by file name: the theory
// ObligationTheory, importing the model theory Emit writes of it, and the file building it with them, the base
// library and DEFS, the theories of the files defs names. The theorem is
// left unproved. A shape Emit refuses is refused alike.
func Obligation(kind Kind, ds []*core.Diagram, data *checks.Data, prover Prover, defs []string) (map[string]string, error) {
	sp, ok := spellings[prover]
	if !ok {
		return nil, fmt.Errorf("proofmodel.Obligation: no proof glue of %q", prover)
	}
	theories := []string{ModelTheory}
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
	thms, err := theorems(kind, data, models[0], sp)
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

func theorems(kind Kind, data *checks.Data, m stated, sp spelling) ([]theorem, error) {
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
		return []theorem{{"livelock_free", "csdf_livelock_free", []string{m.init(sp), m.trans(sp)}}}, nil
	}
	return nil, fmt.Errorf("no kind of obligation %q", kind)
}
