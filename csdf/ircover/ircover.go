// Package ircover names the coverage items of a diagram and judges which of
// them a trace covers, for csdfcoverselect to choose traces by.
package ircover

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// CriterionEdge is the criterion whose items are the edges of the diagram.
const CriterionEdge = "edge"

// CriterionRefusal is the criterion whose items are the events each stable
// state of the diagram refuses.
const CriterionRefusal = "refusal"

// CriterionStartEnd is the criterion whose items are the start edge and the
// end edges of the diagram.
const CriterionStartEnd = "start-end"

// EdgeItem names e as the tools name an edge: "src --> dst : label", and
// " (L<n>)" when a reader read it at line n, telling apart edges alike.
func EdgeItem(e core.Edge) string {
	return fmt.Sprintf("%s --> %s : %s%s", e.Src, e.Dst, e.Event.Label(), line(e.Line))
}

// startKey is the item of the start edge of d, named "[*] --> init" and
// its line as EdgeItem names an edge.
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
}

// New names the coverage items of d.
func New(d *core.Diagram) *Items {
	return &Items{d: d, universe: universeOf(d)}
}

// Universe is every coverage item of the diagram, by criterion, in the
// order the diagram lists what it names.
func (it *Items) Universe() []cover.Key { return it.universe }

// universeOf is every coverage item of d (Items.Universe).
func universeOf(d *core.Diagram) []cover.Key {
	keys := make([]cover.Key, 0, len(d.Edges))
	for _, e := range d.Edges {
		keys = append(keys, cover.Key{Criterion: CriterionEdge, Item: EdgeItem(e)})
	}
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
		for k := range itemsOf(it.d, run) {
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

// Rows are the rows of the items every run of trace covers (Judge), its
// name the candidate; partial are the items only some runs cover. ok is
// false when no run performs the trace, which then covers nothing.
func (it *Items) Rows(m tracechk.Match, trace tracechk.Trace) (rows []cover.Row, partial []cover.Key, ok bool) {
	runs := tracechk.Runs(m, it.d, trace.Events)
	if len(runs) == 0 {
		return nil, nil, false
	}
	all, partial := it.Judge(runs)
	for _, k := range all {
		rows = append(rows, cover.Row{Candidate: trace.Name, Criterion: k.Criterion, Item: k.Item})
	}
	return rows, partial, true
}

// itemsOf are the items run covers: its edges, the start edge, and the end
// edges of the state it ends in, which may end the run there.
func itemsOf(d *core.Diagram, run tracechk.Path) map[cover.Key]bool {
	items := map[cover.Key]bool{startKey(d): true}
	last := d.Init
	for _, e := range run {
		items[cover.Key{Criterion: CriterionEdge, Item: EdgeItem(e)}] = true
		last = e.Dst
	}
	if slices.ContainsFunc(d.Ends, func(e core.End) bool { return e.Src == last }) {
		items[endKey(last)] = true
	}
	return items
}

// refusalKeys are, for each stable state of d (one with no tau edge), the
// visible events of d it has no edge for, named "state refuses label".
// Events of one shape (core.Event.SameShape) are one event, named by the
// label of the first edge d lists for it.
func refusalKeys(d *core.Diagram) []cover.Key {
	var alphabet []core.Event
	for _, e := range d.Edges {
		if e.Event.Channel != core.Tau && !slices.ContainsFunc(alphabet, e.Event.SameShape) {
			alphabet = append(alphabet, e.Event)
		}
	}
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
		for _, ev := range alphabet {
			if !slices.ContainsFunc(out, func(e core.Edge) bool { return e.Event.SameShape(ev) }) {
				keys = append(keys, cover.Key{Criterion: CriterionRefusal, Item: s + " refuses " + ev.Label()})
			}
		}
	}
	return keys
}
