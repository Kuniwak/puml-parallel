package tracesamp

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Distinct says which visited traces give a sample.
type Distinct int

const (
	// ByTrace gives a sample of every distinct trace.
	ByTrace Distinct = iota
	// ByStateSet gives a sample of the first trace visited of every distinct
	// state set, and leaves out the traces beginning with a later trace of a
	// state set already visited no deeper.
	ByStateSet
)

// Select is a visit for a walk of s that hands emit the samples of the nodes
// it visits, as distinct says, and stops the walk when emit returns false.
func (s *Sampler) Select(distinct Distinct, emit func(trace []string) bool) func(Node) Verdict {
	return s.selectBy(distinct, func(n Node) bool { return emit(n.Trace) })
}

// selectBy is Select with sample handing the node of a sample on.
func (s *Sampler) selectBy(distinct Distinct, sample func(Node) bool) func(Node) Verdict {
	seenTraces := map[string]bool{}
	seenSets := map[string]int{}
	return func(n Node) Verdict {
		switch distinct {
		case ByStateSet:
			k := setKey(n)
			if depth, ok := seenSets[k]; ok {
				if depth <= len(n.Trace) {
					return Skip
				}
				seenSets[k] = len(n.Trace)
				return Go
			}
			seenSets[k] = len(n.Trace)
		default:
			k := strings.Join(n.Trace, "\x00")
			if seenTraces[k] {
				return Go
			}
			seenTraces[k] = true
		}
		if !sample(n) {
			return Stop
		}
		return Go
	}
}

// setKey writes the state set of n canonically.
func setKey(n Node) string {
	var b strings.Builder
	for _, id := range slices.Sorted(maps.Keys(n.States)) {
		b.WriteString(strconv.Itoa(id))
		b.WriteByte(',')
	}
	return b.String()
}
