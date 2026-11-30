package value

import (
	"fmt"
	"testing"
)

// nestedStates are n states, each a map of k1..k8 to recs whose fields
// hold an integer, a set and a tuple, every state differing from the next
// in one field: states as a walk meets them, sharing most of their parts.
func nestedStates(n int) []State {
	states := make([]State, n)
	for i := range states {
		entries := make([]Entry, 8)
		for j := range entries {
			fields := Map(
				Entry{String("n"), Int(int64((i >> j) & 3))},
				Entry{String("s"), Set(String("a"), Int(int64(j)))},
				Entry{String("t"), Tuple(Bool(j%2 == 0), Float(0.5))},
			)
			entries[j] = Entry{String(fmt.Sprintf("k%d", j+1)), Rec(fmt.Sprintf("s%d", (i>>j)&1), fields)}
		}
		states[i] = State{Map(entries...), Int(int64(i % 7))}
	}
	return states
}

func BenchmarkInternNestedMaps(b *testing.B) {
	states := nestedStates(1024)
	b.ResetTimer()
	for b.Loop() {
		in := NewInterner()
		for _, s := range states {
			in.Intern(s[0])
		}
	}
}

func BenchmarkVisitedAddNestedMaps(b *testing.B) {
	states := nestedStates(1024)
	b.ResetTimer()
	for b.Loop() {
		v := NewVisited(NewInterner())
		for _, s := range states {
			v.Add(s)
		}
		for _, s := range states {
			v.Add(s)
		}
	}
}
