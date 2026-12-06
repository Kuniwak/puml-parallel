// Package ircover names the coverage items of a diagram and judges which of
// them a trace covers, for csdfcoverselect to choose traces by.
package ircover

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// CriterionEdge is the criterion whose items are the edges of the diagram.
const CriterionEdge = "edge"

// CriterionRefusal is the criterion whose items are the events each stable
// state of the diagram refuses.
const CriterionRefusal = "refusal"

// CriterionGuard is the criterion whose items are each leaf of the truth
// structure of each conjunct of each guard, true and false, determining
// the guard (masking MC/DC).
const CriterionGuard = "guard"

// CriterionStartEnd is the criterion whose items are the start edge and the
// end edges of the diagram.
const CriterionStartEnd = "start-end"

// edgeKey names the edge e, the i-th of its diagram, as the tools name an
// edge: "src --> dst : label (L<n>)", n the line a reader read it at. An
// edge no reader read, as a composition may make, records no line and is
// named by its index instead, "src --> dst : label (#<i>)", so that edges
// alike stay apart.
func edgeKey(e core.Edge, i int) cover.Key {
	where := line(e.Line)
	if e.Line == 0 {
		where = fmt.Sprintf(" (#%d)", i)
	}
	return cover.Key{Criterion: CriterionEdge, Item: fmt.Sprintf("%s --> %s : %s%s", e.Src, e.Dst, e.Event.Label(), where)}
}

// startKey is the item of the start edge of d, named "[*] --> init" and
// its line as edgeKey names an edge; a diagram has one start edge.
func startKey(d *core.Diagram) cover.Key {
	item := "[*] --> " + d.Init + line(d.InitLine)
	return cover.Key{Criterion: CriterionStartEnd, Item: item}
}

// endKey is the item of the end edges from src, named "src --> [*]": an
// end edge records no line, so the end edges of a state are one item.
func endKey(src string) cover.Key {
	return cover.Key{Criterion: CriterionStartEnd, Item: src + " --> [*]"}
}

// line is " (L<n>)", where a reader read an edge, or nothing for one no
// reader read.
func line(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" (L%d)", n)
}

// Items are the coverage items of a diagram, named once.
type Items struct {
	d        *core.Diagram
	universe []cover.Key
	// edges are the keys of the edges of d, in its order: the key of the
	// first edge identical to it (sameEdge).
	edges []cover.Key
	// same are the names of each group of identical edges, of more than one.
	same [][]string
}

// New names the coverage items of d, of no guard criterion.
func New(d *core.Diagram) *Items { return NewWithGuards(d, nil) }

// NewWithGuards names the coverage items of d, guards[i] the truth
// structures of the conjuncts of the guard of its i-th edge, in order, for
// the guard criterion; none when guards is nil.
func NewWithGuards(d *core.Diagram, guards [][]Tree) *Items {
	edges := make([]cover.Key, 0, len(d.Edges))
	var same [][]string
	group := map[int]int{} // the index of a group's first edge -> its index in same
	for i, e := range d.Edges {
		first := slices.IndexFunc(d.Edges[:i+1], func(o core.Edge) bool { return sameEdge(o, e) })
		edges = append(edges, edgeKey(d.Edges[first], first))
		if first == i {
			continue
		}
		g, ok := group[first]
		if !ok {
			g = len(same)
			group[first] = g
			same = append(same, []string{edges[first].Item})
		}
		same[g] = append(same[g], edgeKey(e, i).Item)
	}
	universe := universeOf(d, uniqueKeys(edges))
	for i, trees := range guards {
		if slices.Index(edges, edges[i]) == i {
			universe = append(universe, guardKeys(edges[i], trees)...)
		}
	}
	return &Items{d: d, universe: universe, edges: edges, same: same}
}

// sameEdge says whether e and o are one edge written twice: alike in all
// but where they were written, their origins included. External choice is idempotent, so the
// diagram means the same with either left out.
func sameEdge(e, o core.Edge) bool {
	e.Line, o.Line = 0, 0
	e.Origins, o.Origins = nil, nil
	if !clause.AlphaEqual(e.Guard, o.Guard) || !clause.AlphaEqual(e.Post, o.Post) {
		return false
	}
	e.Guard, o.Guard, e.Post, o.Post = clause.And{}, clause.And{}, clause.And{}, clause.And{}
	return reflect.DeepEqual(e, o)
}

// uniqueKeys are keys without repeats, in the order of their first.
func uniqueKeys(keys []cover.Key) []cover.Key {
	var out []cover.Key
	for _, k := range keys {
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// EdgeKey is the item of the i-th edge of the diagram: that of the first
// edge identical to it (sameEdge).
func (it *Items) EdgeKey(i int) cover.Key { return it.edges[i] }

// Same are the names, as edgeKey names each, of every group of more than
// one identical edge (sameEdge), which are one item named by the first.
func (it *Items) Same() [][]string { return it.same }

// Universe is every coverage item of the diagram, by criterion, in the
// order the diagram lists what it names.
func (it *Items) Universe() []cover.Key { return it.universe }

// universeOf is every coverage item of d (Items.Universe), edges the keys
// of its edges.
func universeOf(d *core.Diagram, edges []cover.Key) []cover.Key {
	keys := slices.Clone(edges)
	keys = append(keys, startKey(d))
	for _, e := range d.Ends {
		if k := endKey(e.Src); !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return append(keys, refusalKeys(d)...)
}

// Judge splits the items the runs of a trace cover: all are covered by every
// run, so whichever run the diagram takes for the trace covers them; some
// are covered by some run but not every one. Both are in the order of
// Universe; a trace with no run covers nothing.
func (it *Items) Judge(runs []tracechk.Path) (all, some []cover.Key) {
	if len(runs) == 0 {
		return nil, nil
	}
	count := map[cover.Key]int{}
	for _, run := range runs {
		for k := range it.itemsOf(run) {
			count[k]++
		}
	}
	for _, k := range it.universe {
		switch count[k] {
		case 0:
		case len(runs):
			all = append(all, k)
		default:
			some = append(some, k)
		}
	}
	return all, some
}

// Rows are the rows of the items trace covers, its name the candidate:
// those every run of it covers (Judge), and those of the refusals it states
// every run makes (judgeRefusals); partial are the items only some runs
// cover or make. Both are in the order of Universe. ok is false when no run
// performs the trace, which then covers nothing.
func (it *Items) Rows(m tracechk.Match, trace tracechk.Trace) (rows []cover.Row, partial []cover.Key, ok bool) {
	runs := tracechk.Runs(m, it.d, trace.Events)
	if len(runs) == 0 {
		return nil, nil, false
	}
	all, partial := it.Judge(runs)
	refusedAll, refusedSome := it.judgeRefusals(m, trace)
	all = it.inUniverseOrder(all, refusedAll)
	partial = it.inUniverseOrder(partial, refusedSome)
	for _, k := range all {
		rows = append(rows, cover.Row{Candidate: trace.Name, Criterion: k.Criterion, Item: k.Item})
	}
	return rows, partial, true
}

// Judged is what a trace covers, as csdfircover traces judges it: the
// rows of the items it covers (Rows), the items only some of its runs
// cover, and its refusals no stable state makes (UnmadeRefusals); NoRun
// says no run of the diagram performs it, and then it covers nothing.
type Judged struct {
	Trace   tracechk.Trace
	Rows    []cover.Row
	Partial []cover.Key
	Unmade  []tracechk.Refusal
	NoRun   bool
}

// JudgeTrace is what trace covers, its events looked up by m.
func (it *Items) JudgeTrace(m tracechk.Match, trace tracechk.Trace) Judged {
	rows, partial, ok := it.Rows(m, trace)
	if !ok {
		return Judged{Trace: trace, NoRun: true}
	}
	return Judged{Trace: trace, Rows: rows, Partial: partial, Unmade: it.UnmadeRefusals(m, trace)}
}

// Covered are the rows of the items each of traces covers (JudgeTrace),
// in the order of traces.
func (it *Items) Covered(m tracechk.Match, traces []tracechk.Trace) []cover.Row {
	var rows []cover.Row
	for _, t := range traces {
		rows = append(rows, it.JudgeTrace(m, t).Rows...)
	}
	return rows
}

// judgeRefusals splits the refusal items the refusals of trace cover. A
// refusal covers "S refuses e" when e is one of its events and S, a stable
// state the diagram may be in after its prefix, refuses all of them: all
// when S is the only stable state there, so every run makes the refusal in
// S, and some otherwise, unless another refusal covers it in all.
func (it *Items) judgeRefusals(m tracechk.Match, trace tracechk.Trace) (all, some map[cover.Key]bool) {
	all, some = map[cover.Key]bool{}, map[cover.Key]bool{}
	for _, r := range trace.Refusals {
		_, stable, refusing := tracechk.RefusingStates(m, it.d, trace.Events[:r.After], r.Events)
		for _, s := range refusing {
			for _, k := range it.universe {
				if k.Criterion != CriterionRefusal || !it.refusalOf(m, k, s, r.Events) {
					continue
				}
				if len(stable) == 1 {
					all[k] = true
				} else {
					some[k] = true
				}
			}
		}
	}
	for k := range all {
		delete(some, k)
	}
	return all, some
}

// UnmadeRefusals are the refusals of trace no stable state the diagram may
// be in after its prefix makes, every guard true, in the order of the trace:
// they cover nothing. A prefix after which no state is stable, the diagram
// diverging, makes none.
func (it *Items) UnmadeRefusals(m tracechk.Match, trace tracechk.Trace) []tracechk.Refusal {
	var unmade []tracechk.Refusal
	for _, r := range trace.Refusals {
		if _, _, refusing := tracechk.RefusingStates(m, it.d, trace.Events[:r.After], r.Events); len(refusing) == 0 {
			unmade = append(unmade, r)
		}
	}
	return unmade
}

// refusalOf says whether k is the refusal item of s for an event of the
// diagram some of events is.
func (it *Items) refusalOf(m tracechk.Match, k cover.Key, s string, events []string) bool {
	for _, ev := range alphabet(it.d) {
		if k == refusalKey(s, ev) && slices.ContainsFunc(events, func(x string) bool { return m(ev, x) }) {
			return true
		}
	}
	return false
}

// inUniverseOrder are keys and the keys of extra not among them, in the
// order of Universe.
func (it *Items) inUniverseOrder(keys []cover.Key, extra map[cover.Key]bool) []cover.Key {
	var out []cover.Key
	for _, k := range it.universe {
		if slices.Contains(keys, k) || extra[k] {
			out = append(out, k)
		}
	}
	return out
}

// itemsOf are the items run covers: its edges, the start edge, and the end
// edges of the state it ends in, which may end the run there.
func (it *Items) itemsOf(run tracechk.Path) map[cover.Key]bool {
	items := map[cover.Key]bool{startKey(it.d): true}
	last := it.d.Init
	for _, e := range run {
		items[it.edgeKeyOf(e)] = true
		last = e.Dst
	}
	if slices.ContainsFunc(it.d.Ends, func(e core.End) bool { return e.Src == last }) {
		items[endKey(last)] = true
	}
	return items
}

// edgeKeyOf is the key of the edge of the diagram a run took as e, the key
// of its group of identical edges.
func (it *Items) edgeKeyOf(e core.Edge) cover.Key {
	i := slices.IndexFunc(it.d.Edges, func(o core.Edge) bool { return reflect.DeepEqual(o, e) })
	return it.edges[i]
}

// refusalKeys are, for each stable state of d (one with no tau edge), the
// visible events of d it has no edge for, named "state refuses label".
// Events of one shape (core.Event.SameShape) are one event, named by the
// label of the first edge d lists for it.
func refusalKeys(d *core.Diagram) []cover.Key {
	var keys []cover.Key
	for _, s := range d.States {
		var out []core.Edge
		for _, e := range d.Edges {
			if e.Src == s {
				out = append(out, e)
			}
		}
		if slices.ContainsFunc(out, func(e core.Edge) bool { return e.Event.Channel == core.Tau }) {
			continue
		}
		for _, ev := range alphabet(d) {
			if !slices.ContainsFunc(out, func(e core.Edge) bool { return e.Event.SameShape(ev) }) {
				keys = append(keys, refusalKey(s, ev))
			}
		}
	}
	return keys
}

// alphabet are the visible events of d, one per shape
// (core.Event.SameShape): the event of the first edge d lists for it.
func alphabet(d *core.Diagram) []core.Event {
	var events []core.Event
	for _, e := range d.Edges {
		if e.Event.Channel != core.Tau && !slices.ContainsFunc(events, e.Event.SameShape) {
			events = append(events, e.Event)
		}
	}
	return events
}

// refusalKey is the item that the state s refuses ev, named "s refuses
// label", ev an event of alphabet.
func refusalKey(s string, ev core.Event) cover.Key {
	return cover.Key{Criterion: CriterionRefusal, Item: s + " refuses " + ev.Label()}
}
