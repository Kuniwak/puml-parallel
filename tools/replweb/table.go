package replweb

import (
	"github.com/Kuniwak/puml-parallel/v13/csdf/core"
	"github.com/Kuniwak/puml-parallel/v13/csdf/transtable"
)

// Table is the state transition table of a diagram, as csdftranstable
// -conditions enabling spells it in words, which the page shows beside the
// drawing: the header of each column past the state, and a row per
// reachable state. Error, when set, says why the diagram has no table,
// and Rows is nil.
type Table struct {
	Columns []string   `json:"columns"`
	Rows    []TableRow `json:"rows"`
	Error   string     `json:"error,omitempty"`
}

// TableRow is a row of the table: its state, the state's name, and a cell
// per column, each its outcomes.
type TableRow struct {
	State string           `json:"state"`
	Name  string           `json:"name"`
	Cells [][]TableOutcome `json:"cells"`
}

// TableOutcome is an outcome of a cell as the table spells it (Text):
// whether it refuses the event, and the state it goes to, if any.
type TableOutcome struct {
	Text   string `json:"text"`
	Refuse bool   `json:"refuse,omitempty"`
	Goto   string `json:"goto,omitempty"`
}

// TableOf is the table of d, or, when d has none, such as when a tau cycle
// is reachable, a Table saying why.
func TableOf(d *core.Diagram) *Table {
	t, err := transtable.Build(d, transtable.ConditionsEnabling)
	if err != nil {
		return &Table{Error: err.Error()}
	}
	notation, err := transtable.ParseNotation(transtable.NotationNatural)
	if err != nil {
		return &Table{Error: err.Error()}
	}
	format := transtable.Format{Notation: notation}
	out := &Table{Columns: []string{}, Rows: []TableRow{}}
	for _, c := range t.Columns {
		out.Columns = append(out.Columns, c.Header())
	}
	for _, r := range t.Rows {
		row := TableRow{State: r.State, Name: r.Name, Cells: [][]TableOutcome{}}
		for _, cell := range r.Cells {
			outcomes := []TableOutcome{}
			written := map[string]bool{}
			for _, o := range cell {
				text := format.Line(o)
				if written[text] {
					continue
				}
				written[text] = true
				outcome := TableOutcome{Text: text, Refuse: !o.Result.Accepted()}
				if g, ok := o.Result.(transtable.Goto); ok {
					outcome.Goto = g.State
				}
				outcomes = append(outcomes, outcome)
			}
			row.Cells = append(row.Cells, outcomes)
		}
		out.Rows = append(out.Rows, row)
	}
	return out
}
