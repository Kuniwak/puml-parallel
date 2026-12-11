package csdftracesampcmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// TestSamplesAreWhatCsdftracechkFindsThem pins the contract between the two
// tools: every sample is a trace of the diagram as csdftracechk reads it, and
// every complement sample is absent from it whatever its clauses, so
// csdftracechk -expect absent exits 0.
func TestSamplesAreWhatCsdftracechkFindsThem(t *testing.T) {
	diagrams := map[string]string{
		"two edges of one shape lead apart": filepath.Join("testdata", "shapes.puml"),
		"the vending machine":               filepath.Join("..", "..", "..", "examples", "csdfparallel", "vending_machine.puml"),
	}
	modes := map[string]struct {
		Samp []string
		Chk  []string
	}{
		"samples are members":           {Samp: nil, Chk: nil},
		"complement samples are absent": {Samp: []string{"-complement"}, Chk: []string{"-expect", "absent"}},
		"complement samples of bare channels are absent": {
			Samp: []string{"-complement", "-alphabet", "c;q;choose;drop;insert;showAvailable;showPurchasable"},
			Chk:  []string{"-expect", "absent"},
		},
	}
	for dname, diagram := range diagrams {
		for mname, mode := range modes {
			t.Run(dname+": "+mname, func(t *testing.T) {
				// Setup
				args := append(append([]string{"-o", filepath.Join(t.TempDir(), "t"), "-depth", "4"}, mode.Samp...), diagram)
				exit, samp := cli.RunSpied(t.Context(), command(), glueEnv, "", args...)
				if exit != 0 {
					t.Fatalf("csdftracesamp: want exit 0, got %d (stderr: %s)", exit, samp.Stderr.String())
				}
				chk := gluetest.Spy(glueEnv)
				chk.Stdin = strings.NewReader(samp.Stdout.String())

				// Execute
				got := tools.NewCommandFunc(csdftracechkcmd.NewParseOptionsFunc(), csdftracechkcmd.NewMainFunc())(append(append(mode.Chk, "-traces", "-"), diagram), chk.New(t.Context()))

				// Assert
				if got != 0 {
					t.Errorf("csdftracechk: want exit 0, got %d\n%s%s", got, chk.Stdout.String(), chk.Stderr.String())
				}
			})
		}
	}
}
