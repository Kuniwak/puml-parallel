// Package ltsrefine compares finite labelled transition systems (csdf/lts)
// in the traces and the stable failures models of CSP
// (docs/CLAUSE_DESIGN.md).
package ltsrefine

import (
	"sort"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// key writes s canonically so that it can be a map key.
func key(s lts.Set) string {
	ids := make([]int, 0, len(s))
	for id := range s {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	var b strings.Builder
	for _, id := range ids {
		b.WriteString(strconv.Itoa(id))
		b.WriteByte(',')
	}
	return b.String()
}

func subset(a, b map[string]bool) bool {
	for x := range a {
		if !b[x] {
			return false
		}
	}
	return true
}

// coveredBy says every refusal of an acceptance in as is a refusal of one
// in bs: for each a in as some b in bs accepts no more than a does.
func coveredBy(as, bs []map[string]bool) bool {
	for _, a := range as {
		ok := false
		for _, b := range bs {
			if subset(b, a) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// StableFailuresEqual says a and b have the same traces and the same stable
// failures.
func StableFailuresEqual(a, b *lts.LTS) bool {
	type pair struct{ a, b lts.Set }
	start := pair{a.TauClosure(lts.Set{a.Init: true}), b.TauClosure(lts.Set{b.Init: true})}
	seen := map[string]bool{}
	queue := []pair{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		k := key(p.a) + "|" + key(p.b)
		if seen[k] {
			continue
		}
		seen[k] = true
		va, vb := a.Initials(p.a), b.Initials(p.b)
		if !subset(va, vb) || !subset(vb, va) {
			return false
		}
		aa, ab := a.Acceptances(p.a), b.Acceptances(p.b)
		if !coveredBy(aa, ab) || !coveredBy(ab, aa) {
			return false
		}
		for label := range va {
			queue = append(queue, pair{a.After(p.a, label), b.After(p.b, label)})
		}
	}
	return true
}

// TracesRefines says spec ⊑T impl: every trace of impl is a trace of spec.
func TracesRefines(spec, impl *lts.LTS) bool { return refines(spec, impl, false) }

// StableFailuresRefines says spec ⊑SF impl: every trace and every stable
// failure of impl is one of spec.
func StableFailuresRefines(spec, impl *lts.LTS) bool { return refines(spec, impl, true) }

// refines walks the traces of impl beside spec, as StableFailuresEqual
// walks both, checking inclusion one way only.
func refines(spec, impl *lts.LTS, failures bool) bool {
	type pair struct{ s, i lts.Set }
	queue := []pair{{spec.TauClosure(lts.Set{spec.Init: true}), impl.TauClosure(lts.Set{impl.Init: true})}}
	seen := map[string]bool{}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		k := key(p.s) + "|" + key(p.i)
		if seen[k] {
			continue
		}
		seen[k] = true
		vs, vi := spec.Initials(p.s), impl.Initials(p.i)
		if !subset(vi, vs) {
			return false
		}
		if failures && !coveredBy(impl.Acceptances(p.i), spec.Acceptances(p.s)) {
			return false
		}
		for label := range vi {
			queue = append(queue, pair{spec.After(p.s, label), impl.After(p.i, label)})
		}
	}
	return true
}
