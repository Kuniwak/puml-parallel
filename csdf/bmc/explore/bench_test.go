package explore_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/explore"
)

// benchmarkRun walks the example, its side process started once; each walk
// asks it again, as a walk keeps the answers it was given for itself.
func benchmarkRun(b *testing.B, name string) {
	ex := examples[name]
	m, err := explore.Load(diagramJSON(b, ex.diagram))
	if err != nil {
		b.Fatal(err)
	}
	side := sideProcess(b, ex.checks)
	checks, err := side.Checks()
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := explore.Run(m, checks, explore.Cached(side), explore.Options{MaxStates: ex.bound()}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunPrinter(b *testing.B)      { benchmarkRun(b, "printer") }
func BenchmarkRunPrinterRetry(b *testing.B) { benchmarkRun(b, "printer_retry") }
func BenchmarkRunUser(b *testing.B)         { benchmarkRun(b, "user") }
func BenchmarkRunUserVendingMachine(b *testing.B) {
	benchmarkRun(b, "user_vending_machine")
}
func BenchmarkRunAttempts(b *testing.B) { benchmarkRun(b, "attempts") }
func BenchmarkRunFields(b *testing.B)   { benchmarkRun(b, "fields") }
func BenchmarkRunMembers(b *testing.B)  { benchmarkRun(b, "members") }
func BenchmarkRunModes(b *testing.B)    { benchmarkRun(b, "modes") }
func BenchmarkRunReceipts(b *testing.B) { benchmarkRun(b, "receipts") }

// benchmarkRunKept walks the example with the answers of its side kept
// across the walks, so that after the first walk no atom is asked again
// and the walk itself is what is measured.
func benchmarkRunKept(b *testing.B, name string) {
	ex := examples[name]
	m, err := explore.Load(diagramJSON(b, ex.diagram))
	if err != nil {
		b.Fatal(err)
	}
	side := sideProcess(b, ex.checks)
	checks, err := side.Checks()
	if err != nil {
		b.Fatal(err)
	}
	kept := explore.Cached(side)
	for b.Loop() {
		if _, err := explore.Run(m, checks, kept, explore.Options{MaxStates: ex.bound()}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunKeptPrinterRetry(b *testing.B) { benchmarkRunKept(b, "printer_retry") }
func BenchmarkRunKeptFields(b *testing.B)       { benchmarkRunKept(b, "fields") }
func BenchmarkRunKeptMembers(b *testing.B)      { benchmarkRunKept(b, "members") }
func BenchmarkRunKeptModes(b *testing.B)        { benchmarkRunKept(b, "modes") }
func BenchmarkRunKeptReceipts(b *testing.B)     { benchmarkRunKept(b, "receipts") }
