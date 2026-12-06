package tracechk

import (
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Accept says whether a tool takes a trace as read, and why not.
type Accept func(Trace) error

// TraceOnly takes a trace that states no refusal.
func TraceOnly(t Trace) error {
	if len(t.Refusals) > 0 {
		return fmt.Errorf("%s states refusals in its refuse column", t.Name)
	}
	return nil
}

// WithRefusals takes a trace that states a refusal: a failure needs one.
func WithRefusals(t Trace) error {
	if len(t.Refusals) == 0 {
		return fmt.Errorf("%s states no refusal in a refuse column", t.Name)
	}
	return nil
}

// Run checks every trace against d under m and mode, writes the report of
// each to w in order, and says whether the results go against mode
// (Mode.Violated).
func Run(m Match, mode Mode, d *core.Diagram, traces []Trace, w io.Writer) (violated bool, err error) {
	results := CheckAll(m, mode, d, traces)
	for _, result := range results {
		if err := WriteMarkdown(w, d, result, mode); err != nil {
			return false, fmt.Errorf("tracechk.Run: %w", err)
		}
	}
	violated, err = mode.Violated(d, results)
	if err != nil {
		return false, fmt.Errorf("tracechk.Run: %w", err)
	}
	return violated, nil
}
