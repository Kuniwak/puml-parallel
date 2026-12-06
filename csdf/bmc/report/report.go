// Package report is what a walk of csdfirbmc finds and how csdfirbmc
// reports it, in text or in JSON: what the in-process walk
// (csdf/bmc/explore), csdfirbmc go (csdf/bmc/gocheck) and the Go driver of
// emitted models (csdf/bmc/godriver) share.
package report

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Report is how a result is reported: the names of the ghosts in order,
// the bound on the states, whether every finding is listed instead of
// one per shape, and the reductions the walk took, by csdfirbmc's names
// ("cone", "por") in its order.
type Report struct {
	Ghosts     []string
	Bound      int
	All        bool
	Reductions []string
}

// WriteText writes r as csdfirbmc prints it (csdfbmc/__main__.py, report):
// the states, the reductions and the variables the cone of influence left
// out, then the findings, one per shape with a count, or each when
// rep.All, then what each edge took, when the walk counted it.
func WriteText(w io.Writer, r *Result, rep Report) {
	writeFindings(w, r, rep)
	writeStats(w, r.Stats)
}

// writeStats writes what each edge took as csdfirbmc --stats prints it
// (csdfbmc/__main__.py, print_stats); nothing when stats is nil.
func writeStats(w io.Writer, stats []EdgeStats) {
	if stats == nil {
		return
	}
	fmt.Fprintln(w, "stats per edge, most valuations checked first:")
	for _, s := range stats {
		ranged := ""
		if len(s.Ranged) > 0 {
			ranged = "; ranged over their types: " + strings.Join(s.Ranged, ", ")
		}
		fmt.Fprintf(w, "  [%d] %s: tried %d, pruned %d%s, guard evaluated %d, guard held %d, valuations checked %d, successors %d%s\n",
			s.Index, s.Edge, s.Tried, s.Pruned, prunedByText(s.PrunedBy), s.GuardEvaluated, s.GuardHeld, s.Checked, s.Successors, ranged)
	}
}

// prunedByText is what each kind of pruning step dropped, as csdfirbmc
// --stats prints it after the count pruned: " (kind n, …)" in the order of
// the kinds, nothing when none dropped any.
func prunedByText(by map[string]int) string {
	if len(by) == 0 {
		return ""
	}
	parts := make([]string, 0, len(by))
	for _, k := range slices.Sorted(maps.Keys(by)) {
		parts = append(parts, fmt.Sprintf("%s %d", k, by[k]))
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

func writeFindings(w io.Writer, r *Result, rep Report) {
	head := fmt.Sprintf("states: %d", r.States)
	if r.Truncated {
		head += " (truncated at the bound)"
	}
	fmt.Fprintln(w, head)
	if len(rep.Reductions) > 0 {
		used := make([]string, len(rep.Reductions))
		for i, n := range rep.Reductions {
			used[i] = "--" + n
		}
		fmt.Fprintf(w, "reduced by %s: the findings are those of the full walk; the counts and --all list the states of the reduced one\n", strings.Join(used, ", "))
	}
	if len(r.LeftOut) > 0 {
		fmt.Fprintf(w, "cone of influence leaves out: %s\n", strings.Join(r.LeftOut, ", "))
	}
	for _, pass := range slices.Sorted(maps.Keys(r.Removed)) {
		removed := strings.Join(r.Removed[pass], ", ")
		if removed == "" {
			removed = "nothing"
		}
		fmt.Fprintf(w, "removed by %s, not in the model: %s\n", pass, removed)
	}
	if rep.All {
		writeEvery(w, r, rep)
		return
	}
	for _, g := range groups(r) {
		n := ""
		first := " after " + traceText(g.example.Trace)
		if g.count > 1 {
			n = fmt.Sprintf(" ×%d", g.count)
			first = "; first after " + traceText(g.example.Trace)
		}
		switch g.kind {
		case "deadlock":
			if g.count == 1 {
				fmt.Fprintf(w, "deadlock at %s after %s\n", describe(g.example, rep), traceText(g.example.Trace))
			} else {
				fmt.Fprintf(w, "deadlock%s at %s after %s%s\n", n, g.example.State, lastEvent(g.example), first)
			}
		case "bound_reached":
			if g.count == 1 {
				fmt.Fprintf(w, "bound reached at %s after %s%s\n", describe(g.example, rep), traceText(g.example.Trace), beyond(g.witness))
			} else {
				fmt.Fprintf(w, "bound reached%s at %s after %s%s%s\n", n, g.example.State, lastEvent(g.example), first, beyond(g.witness))
			}
		case "violation":
			if g.count == 1 {
				fmt.Fprintf(w, "invariant %s broken at %s after %s\n", value.PythonQuote(g.invariant), describe(g.example, rep), traceText(g.example.Trace))
			} else {
				fmt.Fprintf(w, "invariant %s broken%s at %s%s\n", value.PythonQuote(g.invariant), n, g.example.State, first)
			}
		}
	}
}

func writeEvery(w io.Writer, r *Result, rep Report) {
	for _, f := range r.Deadlocks {
		fmt.Fprintf(w, "deadlock at %s after %s\n", describe(f, rep), traceText(f.Trace))
	}
	for _, b := range r.BoundReached {
		fmt.Fprintf(w, "bound reached at %s after %s%s\n", describe(b.Finding, rep), traceText(b.Trace), beyond(b.Witness))
	}
	for _, v := range r.Violations {
		fmt.Fprintf(w, "invariant %s broken at %s after %s\n", value.PythonQuote(v.Invariant), describe(v.Finding, rep), traceText(v.Trace))
	}
}

// beyond is why a state the bound was reached at is no deadlock.
func beyond(witness string) string {
	return fmt.Sprintf(" (%s is enabled by a value beyond a sample)", witness)
}

// group is the findings of one shape: their kind, how many, the first.
type group struct {
	kind, invariant, witness string
	count                    int
	example                  Finding
}

// groups are the findings of r folded by shape, as csdfirbmc's
// Result.groups folds them: deadlocks and the states the bound was reached
// at by control state and the event that led there, broken invariants by
// invariant and control state; in the order the first of each was met.
func groups(r *Result) []*group {
	var out []*group
	byKey := map[[3]string]*group{}
	add := func(key [3]string, make func() *group) {
		g, ok := byKey[key]
		if !ok {
			g = make()
			byKey[key] = g
			out = append(out, g)
		}
		g.count++
	}
	for _, f := range r.Deadlocks {
		add([3]string{"deadlock", f.State, lastEvent(f)}, func() *group { return &group{kind: "deadlock", example: f} })
	}
	for _, b := range r.BoundReached {
		add([3]string{"bound_reached", b.State, lastEvent(b.Finding)}, func() *group {
			return &group{kind: "bound_reached", witness: b.Witness, example: b.Finding}
		})
	}
	for _, v := range r.Violations {
		add([3]string{"violation", v.Invariant, v.State}, func() *group {
			return &group{kind: "violation", invariant: v.Invariant, example: v.Finding}
		})
	}
	return out
}

// lastEvent is the name of the event that led to f, its channel, or ""
// at a start state.
func lastEvent(f Finding) string {
	if len(f.Trace) == 0 {
		return ""
	}
	name, _, _ := strings.Cut(f.Trace[len(f.Trace)-1], "(")
	return name
}

// traceText is the trace as Python writes a list of strings.
func traceText(trace []string) string {
	parts := make([]string, len(trace))
	for i, e := range trace {
		parts[i] = value.PythonQuote(e)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// describe is the state of f as csdfirbmc's Result.describe writes it: its
// control state, its values as JSON would carry them, and its ghosts.
func describe(f Finding, rep Report) string {
	text := f.State + " " + value.PythonList(f.Values)
	if len(rep.Ghosts) > 0 {
		parts := make([]string, len(rep.Ghosts))
		for i, n := range rep.Ghosts {
			parts[i] = value.PythonQuote(n) + ": " + value.PythonRepr(f.Ghosts[i])
		}
		text += " {" + strings.Join(parts, ", ") + "}"
	}
	return text
}

// WriteJSON writes r as csdfirbmc --json prints what it says of the
// findings the walk makes: the states, whether the bound truncated them,
// the bound, the deadlocks, the states the bound was reached at, the
// broken invariants, each with its state and trace, the variables the
// cone of influence left out, the reductions and what each edge took,
// when the walk counted it.
func WriteJSON(w io.Writer, r *Result, rep Report) {
	var b strings.Builder
	fmt.Fprintf(&b, `{"states": %d, "truncated": %t, "bound": %d, "deadlocks": [`, r.States, r.Truncated, rep.Bound)
	for i, f := range r.Deadlocks {
		sep(&b, i)
		b.WriteString("{")
		writeAt(&b, f, rep)
		b.WriteString("}")
	}
	b.WriteString(`], "bound_reached": [`)
	for i, x := range r.BoundReached {
		sep(&b, i)
		b.WriteString(`{"witness": ` + value.QuoteJSON(x.Witness) + ", ")
		writeAt(&b, x.Finding, rep)
		b.WriteString("}")
	}
	b.WriteString(`], "violations": [`)
	for i, v := range r.Violations {
		sep(&b, i)
		b.WriteString(`{"invariant": ` + value.QuoteJSON(v.Invariant) + ", ")
		writeAt(&b, v.Finding, rep)
		b.WriteString("}")
	}
	b.WriteString(`], "left_out": `)
	writeStrings(&b, r.LeftOut)
	if r.Removed != nil {
		b.WriteString(`, "removed": {`)
		for i, pass := range slices.Sorted(maps.Keys(r.Removed)) {
			sep(&b, i)
			b.WriteString(value.QuoteJSON(pass) + ": ")
			writeStrings(&b, r.Removed[pass])
		}
		b.WriteString("}")
	}
	b.WriteString(`, "reductions": `)
	writeStrings(&b, rep.Reductions)
	if r.Stats != nil {
		b.WriteString(`, "stats": [`)
		for i, s := range r.Stats {
			sep(&b, i)
			fmt.Fprintf(&b, `{"edge": %s, "index": %d, "tried": %d, "pruned": %d, "pruned_by": {`, value.QuoteJSON(s.Edge), s.Index, s.Tried, s.Pruned)
			for i, k := range slices.Sorted(maps.Keys(s.PrunedBy)) {
				sep(&b, i)
				fmt.Fprintf(&b, "%s: %d", value.QuoteJSON(k), s.PrunedBy[k])
			}
			fmt.Fprintf(&b, `}, "guard_evaluated": %d, "guard_held": %d, "checked": %d, "successors": %d, "ranged": `,
				s.GuardEvaluated, s.GuardHeld, s.Checked, s.Successors)
			writeStrings(&b, s.Ranged)
			b.WriteString("}")
		}
		b.WriteString("]")
	}
	b.WriteString("}\n")
	io.WriteString(w, b.String())
}

// writeStrings writes ss as a JSON array.
func writeStrings(b *strings.Builder, ss []string) {
	b.WriteString("[")
	for i, s := range ss {
		sep(b, i)
		b.WriteString(value.QuoteJSON(s))
	}
	b.WriteString("]")
}

func sep(b *strings.Builder, i int) {
	if i > 0 {
		b.WriteString(", ")
	}
}

// writeAt writes the "at" and "trace" of f.
func writeAt(b *strings.Builder, f Finding, rep Report) {
	b.WriteString(`"at": {"state": ` + value.QuoteJSON(f.State) + `, "values": [`)
	for i, v := range f.Values {
		sep(b, i)
		value.WriteJSON(b, v)
	}
	b.WriteString("]")
	if len(rep.Ghosts) > 0 {
		b.WriteString(`, "ghosts": {`)
		for i, n := range rep.Ghosts {
			sep(b, i)
			b.WriteString(value.QuoteJSON(n) + ": ")
			value.WriteJSON(b, f.Ghosts[i])
		}
		b.WriteString("}")
	}
	b.WriteString(`}, "trace": [`)
	for i, e := range f.Trace {
		sep(b, i)
		b.WriteString(value.QuoteJSON(e))
	}
	b.WriteString("]")
}
