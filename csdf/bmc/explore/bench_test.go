package explore_test

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
)

// sides gives, of the side process, the side each walk is given.
type sides func(side explore.Side) func() explore.Side

// asked gives each walk a cached side of its own, so that each walk asks
// the side process again, as a walk keeps the answers it was given for
// itself.
func asked(side explore.Side) func() explore.Side {
	return func() explore.Side { return explore.Cached(side) }
}

// kept gives every walk one cached side, so that after the first walk no
// atom is asked again and the walk itself is what is measured.
func kept(side explore.Side) func() explore.Side {
	c := explore.Cached(side)
	return func() explore.Side { return c }
}

// benchmarkRun walks each of the examples named, its side process started
// once, with the side sidesOf gives each walk, a sub-benchmark each.
func benchmarkRun(b *testing.B, sidesOf sides, names ...string) {
	for _, name := range names {
		b.Run(name, func(b *testing.B) {
			ex := examples[name]
			m, err := explore.Load(bytes.NewReader(diagramJSON(b, ex.diagram)))
			if err != nil {
				b.Fatal(err)
			}
			side := sideProcess(b, ex.checks)
			checks, err := side.Checks()
			if err != nil {
				b.Fatal(err)
			}
			sideOf := sidesOf(side)
			for b.Loop() {
				if _, err := explore.Run(m, checks, sideOf(), explore.Options{MaxStates: ex.bound()}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRun(b *testing.B) {
	benchmarkRun(b, asked, "printer", "printer_retry", "user", "user_vending_machine", "attempts", "fields", "members", "modes", "receipts")
}

func BenchmarkRunKept(b *testing.B) {
	benchmarkRun(b, kept, "printer_retry", "fields", "members", "modes", "receipts")
}
