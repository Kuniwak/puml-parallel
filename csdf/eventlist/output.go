// Package eventlist writes a list of the channels or the events of diagrams,
// as csdfevents prints it.
package eventlist

import (
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// Output says what a list is written as. The zero Output names nothing.
type Output int

const (
	// OutputText writes an entry per line.
	OutputText Output = iota + 1
	// OutputTSV writes the column "event" of an event list TSV and an entry per
	// row, as CSV with a tab delimiter.
	OutputTSV
)

// The names of the Outputs.
const (
	OutputNameText = "text"
	OutputNameTSV  = "tsv"
)

var outputNamed = map[string]Output{
	OutputNameText: OutputText,
	OutputNameTSV:  OutputTSV,
}

// ParseOutput returns the Output named name.
func ParseOutput(name string) (Output, error) {
	o, ok := outputNamed[name]
	if !ok {
		return 0, fmt.Errorf("unknown output %q (want %s or %s)", name, OutputNameText, OutputNameTSV)
	}
	return o, nil
}

// Write writes entries as o says.
func Write(w io.Writer, entries []string, o Output) error {
	switch o {
	case OutputText:
		for _, entry := range entries {
			if _, err := fmt.Fprintln(w, entry); err != nil {
				return fmt.Errorf("eventlist.Write: %w", err)
			}
		}
		return nil
	case OutputTSV:
		if err := tracechk.WriteSingleColumnTSV(w, tracechk.TSVHeader, entries); err != nil {
			return fmt.Errorf("eventlist.Write: %w", err)
		}
		return nil
	}
	return fmt.Errorf("eventlist.Write: %w", fmt.Errorf("unknown output %d; take one from ParseOutput", o))
}
