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
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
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
	return cover.Key{Criterion: CriterionEdge, Item: fmt.Sprintf("%s --> %s : %s%s", e.Src, e.Dst, e.Event.Label(), where(e.Line, i))}
}

// startKey is the item of the start edge of d, named "[*] --> init" (core.Pseudo) and
// its line as edgeKey names an edge; a diagram has one start edge.
func startKey(d *core.Diagram) cover.Key {
	item := core.Pseudo + " --> " + d.Init + line(d.InitLine)
	return cover.Key{Criterion: CriterionStartEnd, Item: item}
}

// endKey is the item of the end edge e, the i-th of its diagram, named as
// edgeKey names an edge: "src --> [*] (L<n>)", or "src --> [*] (#<i>)" for
// an end edge no reader read.
func endKey(e core.End, i int) cover.Key {
	return cover.Key{Criterion: CriterionStartEnd, Item: e.Src + " --> " + core.Pseudo + where(e.Line, i)}
}

// where is " (L<n>)", n the line a reader read an edge at, or " (#<i>)",
// i its index, for one no reader read, so that edges alike stay apart.
func where(n, i int) string {
	if n == 0 {
		return fmt.Sprintf(" (#%d)", i)
	}
	return line(n)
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
func New(d *core.Diagram) *Items {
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
	return &Items{d: d, universe: universeOf(d, uniqueKeys(edges)), edges: edges, same: same}
}

// NewWithGuards names the coverage items of d as New does, and those of the
// guard criterion: guards[i] the truth structures of the conjuncts of the
// guard of its i-th edge, in order, one per edge of d.
func NewWithGuards(d *core.Diagram, guards [][]guardtree.Tree) *Items {
	it := New(d)
	for i, trees := range guards {
		if it.IsFirst(i) {
			it.universe = append(it.universe, guardKeys(it.edges[i], trees)...)
		}
	}
	return it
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

// IsFirst says whether the i-th edge of the diagram is the first of its
// group of identical edges (sameEdge), the one that names their item.
func (it *Items) IsFirst(i int) bool { return slices.Index(it.edges, it.edges[i]) == i }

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
	for i, e := range d.Ends {
		keys = append(keys, endKey(e, i))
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
func (it *Items) Rows(trace tracechk.Trace) (rows []cover.Row, partial []cover.Key, ok bool, err error) {
	runs := tracechk.Runs(it.d, trace.Events)
	if len(runs) == 0 {
		return nil, nil, false, nil
	}
	all, partial := it.Judge(runs)
	refusedAll, refusedSome, err := it.judgeRefusals(trace)
	if err != nil {
		return nil, nil, false, fmt.Errorf("ircover.Items.Rows: %w", err)
	}
	all = it.inUniverseOrder(all, refusedAll)
	partial = it.inUniverseOrder(partial, refusedSome)
	for _, k := range all {
		rows = append(rows, cover.Row{Candidate: trace.Name, Criterion: k.Criterion, Item: k.Item})
	}
	return rows, partial, true, nil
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

// JudgeTrace is what trace covers, its events looked up by tracechk.Matches.
func (it *Items) JudgeTrace(trace tracechk.Trace) (Judged, error) {
	rows, partial, ok, err := it.Rows(trace)
	if err != nil {
		return Judged{}, fmt.Errorf("ircover.Items.JudgeTrace: %w", err)
	}
	if !ok {
		return Judged{Trace: trace, NoRun: true}, nil
	}
	unmade, err := it.UnmadeRefusals(trace)
	if err != nil {
		return Judged{}, fmt.Errorf("ircover.Items.JudgeTrace: %w", err)
	}
	return Judged{Trace: trace, Rows: rows, Partial: partial, Unmade: unmade}, nil
}

// Covered are the rows of the items each of traces covers (JudgeTrace),
// in the order of traces.
func (it *Items) Covered(traces []tracechk.Trace) ([]cover.Row, error) {
	var rows []cover.Row
	for _, t := range traces {
		j, err := it.JudgeTrace(t)
		if err != nil {
			return nil, fmt.Errorf("ircover.Items.Covered: %w", err)
		}
		rows = append(rows, j.Rows...)
	}
	return rows, nil
}

// Uncovered are the items of the universe none of traces covers
// (Covered), in the order of the universe.
func (it *Items) Uncovered(traces []tracechk.Trace) ([]cover.Key, error) {
	rows, err := it.Covered(traces)
	if err != nil {
		return nil, fmt.Errorf("ircover.Items.Uncovered: %w", err)
	}
	covered := map[cover.Key]bool{}
	for _, r := range rows {
		covered[cover.Key{Criterion: r.Criterion, Item: r.Item}] = true
	}
	var out []cover.Key
	for _, k := range it.universe {
		if !covered[k] {
			out = append(out, k)
		}
	}
	return out, nil
}

// judgeRefusals splits the refusal items the refusals of trace cover. A
// refusal covers "S refuses e" when e is one of its events and S, a stable
// state the diagram may be in after its prefix, refuses all of them: all
// when S is the only stable state there, so every run makes the refusal in
// S, and some otherwise, unless another refusal covers it in all. A prefix
// the diagram cannot perform is refused.
func (it *Items) judgeRefusals(trace tracechk.Trace) (all, some map[cover.Key]bool, err error) {
	all, some = map[cover.Key]bool{}, map[cover.Key]bool{}
	for _, r := range trace.Refusals {
		_, stable, refusing, err := tracechk.RefusingStates(it.d, trace.Events[:r.After], r.Events)
		if err != nil {
			return nil, nil, fmt.Errorf("ircover.Items.judgeRefusals: %w", err)
		}
		for _, s := range refusing {
			for _, k := range it.universe {
				if k.Criterion != CriterionRefusal || !it.refusalOf(k, s, r.Events) {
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
	return all, some, nil
}

// UnmadeRefusals are the refusals of trace no stable state the diagram may
// be in after its prefix makes, every guard true, in the order of the trace:
// they cover nothing. A prefix after which no state is stable, the diagram
// diverging, makes none. A prefix the diagram cannot perform is refused.
func (it *Items) UnmadeRefusals(trace tracechk.Trace) ([]tracechk.Refusal, error) {
	var unmade []tracechk.Refusal
	for _, r := range trace.Refusals {
		_, _, refusing, err := tracechk.RefusingStates(it.d, trace.Events[:r.After], r.Events)
		if err != nil {
			return nil, fmt.Errorf("ircover.Items.UnmadeRefusals: %w", err)
		}
		if len(refusing) == 0 {
			unmade = append(unmade, r)
		}
	}
	return unmade, nil
}

// refusalOf says whether k is the refusal item of s for an event of the
// diagram some of events is.
func (it *Items) refusalOf(k cover.Key, s string, events []string) bool {
	for _, ev := range refusable(it.d) {
		if k == refusalKey(s, ev) && slices.ContainsFunc(events, func(x string) bool { return tracechk.Matches(ev, x) }) {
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

// itemsOf are the items run covers: the start edge, its edges, and the end
// edge it takes when it ends in ✓ (tracechk.Graph).
func (it *Items) itemsOf(run tracechk.Path) map[cover.Key]bool {
	items := map[cover.Key]bool{startKey(it.d): true}
	for _, e := range run {
		if tracechk.Terminates(e) {
			items[it.endKeyOf(e)] = true
			continue
		}
		items[it.edgeKeyOf(e)] = true
	}
	return items
}

// endKeyOf is the key of the end edge of the diagram a run took as the ✓
// edge e, which has its source and line.
func (it *Items) endKeyOf(e core.Edge) cover.Key {
	i := slices.IndexFunc(it.d.Ends, func(end core.End) bool { return end.Src == e.Src && end.Line == e.Line })
	return endKey(it.d.Ends[i], i)
}

// edgeKeyOf is the key of the edge of the diagram a run took as e, the key
// of its group of identical edges.
func (it *Items) edgeKeyOf(e core.Edge) cover.Key {
	i := slices.IndexFunc(it.d.Edges, func(o core.Edge) bool { return reflect.DeepEqual(o, e) })
	return it.edges[i]
}

// refusalKeys are, for each stable state of d (one with no tau edge), the
// events of refusable(d) it has no edge for, named "state refuses event":
// a state with an end edge refuses every visible event, and every other
// stable state ✓ (tracechk.Graph).
func refusalKeys(d *core.Diagram) []cover.Key {
	g := tracechk.GraphOf(d)
	var keys []cover.Key
	for _, s := range d.States {
		if !g.Stable(s) {
			continue
		}
		for _, ev := range refusable(d) {
			if !slices.ContainsFunc(g[s], func(e core.Edge) bool { return e.Event.SameShape(ev) }) {
				keys = append(keys, refusalKey(s, ev))
			}
		}
	}
	return keys
}

// refusable are the events a state of d may refuse: its visible events, an
// event per shape, named and sorted as core.Diagram.Events names and sorts
// them, as csdftranstable and csdfevents name them, then ✓ (lts.Tick), as
// the default alphabet of csdfrefusals is.
func refusable(d *core.Diagram) []core.Event {
	return append(d.Events(), core.Event{Channel: lts.Tick})
}

// refusalKey is the item that the state s refuses ev, named "s refuses
// event", ev an event of core.Diagram.Events.
func refusalKey(s string, ev core.Event) cover.Key {
	return cover.Key{Criterion: CriterionRefusal, Item: s + " refuses " + ev.Label()}
}
