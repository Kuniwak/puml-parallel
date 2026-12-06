// Package layoutsync tells how a drawing differs from the source it
// carries as the rows of a lint report, by the rules Catalog lists.
package layoutsync

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
)

// The rules a row is of, each an ERROR.
const (
	StateNotDrawn     = "state-not-drawn"
	StateNotInSource  = "state-not-in-source"
	EdgeNotDrawn      = "edge-not-drawn"
	EdgeNotInSource   = "edge-not-in-source"
	EdgeLabelOutdated = "edge-label-outdated"
)

// Catalog summarises every rule.
func Catalog() []lintreport.RuleSummary {
	return []lintreport.RuleSummary{
		{ID: StateNotDrawn, Description: "the source has a state the drawing does not draw"},
		{ID: StateNotInSource, Description: "the drawing draws a state the source does not have"},
		{ID: EdgeNotDrawn, Description: "the source has an edge the drawing does not draw"},
		{ID: EdgeNotInSource, Description: "the drawing draws an edge the source does not have"},
		{ID: EdgeLabelOutdated, Description: "the drawing draws an edge of the source with another label"},
	}
}

// Check is how doc differs from its source, as rows by the rules of
// Catalog: a group the source has at its line in the source, one the
// source lacks at the line the drawing says it is at; and the lines of the
// source read but not drawn. An error is a drawing layout.Compare refuses.
func Check(doc layout.Doc) ([]lintreport.Row, []state.Warning, error) {
	m, err := layout.Compare(doc)
	if err != nil {
		return nil, nil, err
	}
	return findings(doc, m), m.Warnings, nil
}

// findings are the rows telling m, how doc differs from its source.
func findings(doc layout.Doc, m layout.Mismatch) []lintreport.Row {
	var rows []lintreport.Row
	row := func(g layout.Group, rule, message string) {
		file := g.File
		if file == "" && doc.Source != nil {
			file = doc.Source.Name
		}
		rows = append(rows, lintreport.Row{File: file, StartLine: g.Line, EndLine: g.Line, RuleID: rule, Severity: lintreport.SeverityError, Message: message})
	}
	for _, g := range m.Missing {
		if g.Class == svgclass.Link {
			row(g.Group, EdgeNotDrawn, fmt.Sprintf("the source has the edge %s, which the drawing does not draw: add it by -rewrite, or draw it", g.Ends))
		} else {
			row(g.Group, StateNotDrawn, fmt.Sprintf("the source has the state %s, which the drawing does not draw: add it by -rewrite, or draw it", g.Name))
		}
	}
	for _, g := range m.Extra {
		if g.Class == svgclass.Link {
			row(g.Group, EdgeNotInSource, fmt.Sprintf("the drawing draws the edge %s, which the source does not have: remove it by -rewrite, or write it in the source", g.Ends))
		} else {
			row(g.Group, StateNotInSource, fmt.Sprintf("the drawing draws the state %s, which the source does not have: remove it by -rewrite, or write it in the source", g.Name))
		}
	}
	for _, r := range m.Relabelled() {
		row(r.Source, EdgeLabelOutdated, fmt.Sprintf("the drawing labels the edge %s %q, and the source %q: relabel it by -rewrite", r.Ends, label(r.Drawn), label(r.Source)))
	}
	return rows
}

// label is the label of a link, its lines joined by a space.
func label(g layout.Group) string { return strings.ReplaceAll(g.Text(), "\n", " ") }
