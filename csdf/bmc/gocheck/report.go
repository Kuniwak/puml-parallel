// Package gocheck is csdfbmc's CLI over a walk whose side is compiled in
// (docs/GO_GLUE.md, The executable): it reads csdfbmc's arguments, walks
// with csdf/bmc/explore and reports what it found as csdfbmc does, in
// text or in JSON.
package gocheck

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// Report is how a result is reported: the names of the ghosts in order,
// the bound on the states, whether every finding is listed instead of
// one per shape, and the reductions the walk took, by csdfbmc's names
// ("cone", "por") in its order.
type Report struct {
	Ghosts     []string
	Bound      int
	All        bool
	Reductions []string
}

// WriteText writes r as csdfbmc prints it (csdfbmc/__main__.py, report):
// the states, the reductions and the variables the cone of influence left
// out, then the findings, one per shape with a count, or each when
// rep.All.
func WriteText(w io.Writer, r *explore.Result, rep Report) {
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

func writeEvery(w io.Writer, r *explore.Result, rep Report) {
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
	example                  explore.Finding
}

// groups are the findings of r folded by shape, as csdfbmc's
// Result.groups folds them: deadlocks and the states the bound was reached
// at by control state and the event that led there, broken invariants by
// invariant and control state; in the order the first of each was met.
func groups(r *explore.Result) []*group {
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
func lastEvent(f explore.Finding) string {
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

// describe is the state of f as csdfbmc's Result.describe writes it: its
// control state, its values as JSON would carry them, and its ghosts.
func describe(f explore.Finding, rep Report) string {
	text := f.State + " " + value.PythonStr(value.Tuple(f.Values...))
	if len(rep.Ghosts) > 0 {
		parts := make([]string, len(rep.Ghosts))
		for i, n := range rep.Ghosts {
			parts[i] = value.PythonQuote(n) + ": " + value.PythonRepr(f.Ghosts[i])
		}
		text += " {" + strings.Join(parts, ", ") + "}"
	}
	return text
}

// WriteJSON writes r as csdfbmc --json prints what it says of the
// findings the walk makes: the states, whether the bound truncated them,
// the bound, the deadlocks, the states the bound was reached at, the
// broken invariants, each with its state and trace, the variables the
// cone of influence left out and the reductions.
func WriteJSON(w io.Writer, r *explore.Result, rep Report) {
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
		b.WriteString(`{"witness": ` + jsonString(x.Witness) + ", ")
		writeAt(&b, x.Finding, rep)
		b.WriteString("}")
	}
	b.WriteString(`], "violations": [`)
	for i, v := range r.Violations {
		sep(&b, i)
		b.WriteString(`{"invariant": ` + jsonString(v.Invariant) + ", ")
		writeAt(&b, v.Finding, rep)
		b.WriteString("}")
	}
	b.WriteString(`], "left_out": `)
	writeStrings(&b, r.LeftOut)
	b.WriteString(`, "reductions": `)
	writeStrings(&b, rep.Reductions)
	b.WriteString("}\n")
	io.WriteString(w, b.String())
}

// writeStrings writes ss as a JSON array.
func writeStrings(b *strings.Builder, ss []string) {
	b.WriteString("[")
	for i, s := range ss {
		sep(b, i)
		b.WriteString(jsonString(s))
	}
	b.WriteString("]")
}

func sep(b *strings.Builder, i int) {
	if i > 0 {
		b.WriteString(", ")
	}
}

// writeAt writes the "at" and "trace" of f.
func writeAt(b *strings.Builder, f explore.Finding, rep Report) {
	b.WriteString(`"at": {"state": ` + jsonString(f.State) + `, "values": [`)
	for i, v := range f.Values {
		sep(b, i)
		writeValue(b, v)
	}
	b.WriteString("]")
	if len(rep.Ghosts) > 0 {
		b.WriteString(`, "ghosts": {`)
		for i, n := range rep.Ghosts {
			sep(b, i)
			b.WriteString(jsonString(n) + ": ")
			writeValue(b, f.Ghosts[i])
		}
		b.WriteString("}")
	}
	b.WriteString(`}, "trace": [`)
	for i, e := range f.Trace {
		sep(b, i)
		b.WriteString(jsonString(e))
	}
	b.WriteString("]")
}

// writeValue writes v as csdfbmc.values.encode carries it in JSON: a map
// as an object keyed by Python's str of each key, in the order it was
// built; a tuple and a set as an array; a rec as {"at", "fields"}; a
// value left out as {"left_out": true}.
func writeValue(b *strings.Builder, v *value.Value) {
	switch v.Kind() {
	case value.KindNull:
		b.WriteString("null")
	case value.KindLeftOut:
		b.WriteString(`{"left_out": true}`)
	case value.KindBool:
		b.WriteString(strconv.FormatBool(v.Truth()))
	case value.KindInt:
		b.WriteString(v.String())
	case value.KindFloat:
		b.WriteString(value.PythonFloat(v.Float64()))
	case value.KindString:
		b.WriteString(jsonString(v.Str()))
	case value.KindTuple, value.KindSet:
		b.WriteString("[")
		i := 0
		for e := range v.Elems() {
			sep(b, i)
			writeValue(b, e)
			i++
		}
		b.WriteString("]")
	case value.KindRec:
		b.WriteString(`{"at": ` + jsonString(v.State()) + `, "fields": `)
		writeValue(b, v.Fields())
		b.WriteString("}")
	case value.KindMap:
		b.WriteString("{")
		i := 0
		for k, x := range v.InOrder() {
			sep(b, i)
			b.WriteString(jsonString(value.PythonStr(k)) + ": ")
			writeValue(b, x)
			i++
		}
		b.WriteString("}")
	default:
		b.WriteString(jsonString(v.String()))
	}
}

// jsonString is s as Python's json.dumps writes it with ensure_ascii
// false.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
