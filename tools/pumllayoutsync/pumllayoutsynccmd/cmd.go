package pumllayoutsynccmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		doc, err := layout.Read(opts.Bytes)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		if opts.Rewrite {
			return rewrite(doc, inout)
		}
		m, fresh, err := layout.Compare(doc)
		if err != nil {
			return refusal(err)
		}
		warn(m, inout)
		rows := findings(doc, fresh, m)
		if err := lintreport.WriteTSV(inout.Stdout, rows); err != nil {
			return fmt.Errorf("pumllayoutsynccmd.NewMainFunc: %w", err)
		}
		if len(rows) > 0 {
			return errors.New("pumllayoutsynccmd.NewMainFunc: the drawing differs from its source")
		}
		return nil
	}
}

// refusal is the error of a drawing that cannot be compared with its
// source, telling how to give it one when it carries none.
func refusal(err error) error {
	msg := err.Error()
	if errors.Is(err, layout.ErrNoSource) {
		msg += ": lay it out again with pumllayout"
	}
	return &tools.ExitStatusError{Status: 2, Message: msg}
}

// warn writes the warnings of the source as pumllayout does.
func warn(m layout.Mismatch, inout *cli.ProcInout) {
	for _, w := range m.Warnings {
		fmt.Fprintf(inout.Stderr, "Warning: %s\n", w)
	}
}

// rewrite writes doc mended, as JSON.
func rewrite(doc layout.Doc, inout *cli.ProcInout) error {
	mended, m, err := layout.Mend(doc)
	if err != nil {
		return refusal(err)
	}
	warn(m, inout)
	raw, err := json.Marshal(mended)
	if err != nil {
		return fmt.Errorf("pumllayoutsynccmd.rewrite: %w", err)
	}
	fmt.Fprintln(inout.Stdout, string(raw))
	return nil
}

// findings are the rows telling m: a group the source has at its line in
// the source, one the source lacks at the line the drawing says it is at.
func findings(doc, fresh layout.Doc, m layout.Mismatch) []lintreport.Row {
	var rows []lintreport.Row
	row := func(src *layout.Source, g layout.Group, rule, message string) {
		file := g.File
		if file == "" && src != nil {
			file = src.Name
		}
		rows = append(rows, lintreport.Row{File: file, StartLine: g.Line, EndLine: g.Line, RuleID: rule, Severity: lintreport.SeverityError, Message: message})
	}
	for _, g := range m.Missing {
		if g.Class == "link" {
			row(doc.Source, g, "edge-not-drawn", fmt.Sprintf("the source has the edge %s, which the drawing does not draw: add it by -rewrite, or draw it", told(fresh, g)))
		} else {
			row(doc.Source, g, "state-not-drawn", fmt.Sprintf("the source has the state %s, which the drawing does not draw: add it by -rewrite, or draw it", g.Name))
		}
	}
	for _, g := range m.Extra {
		if g.Class == "link" {
			row(doc.Source, g, "edge-not-in-source", fmt.Sprintf("the drawing draws the edge %s, which the source does not have: remove it by -rewrite, or write it in the source", told(doc, g)))
		} else {
			row(doc.Source, g, "state-not-in-source", fmt.Sprintf("the drawing draws the state %s, which the source does not have: remove it by -rewrite, or write it in the source", g.Name))
		}
	}
	for _, r := range m.Relabelled() {
		row(doc.Source, r.Source, "edge-label-outdated", fmt.Sprintf("the drawing labels the edge %s %q, and the source %q: relabel it by -rewrite", told(fresh, r.Source), label(r.Drawn), label(r.Source)))
	}
	return rows
}

// told is a link of doc told by the names of its ends.
func told(doc layout.Doc, g layout.Group) string {
	names := map[string]string{}
	for _, h := range doc.Groups {
		names[h.ID] = h.Name
	}
	return names[g.From] + " -> " + names[g.To]
}

// label is the label of a link, its lines joined by a space.
func label(g layout.Group) string { return strings.ReplaceAll(g.Text(), "\n", " ") }
