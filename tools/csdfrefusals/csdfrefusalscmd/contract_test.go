package csdfrefusalscmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdffailurechk/csdffailurechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracesamp/csdftracesampcmd"
)

// contractModes are the ways csdfrefusals is run, each with the options of
// csdffailurechk its files are to pass on the same diagram with exit 0.
var contractModes = map[string]struct {
	Refusals []string
	Chk      []string
}{
	"maximal refusals are failures":         {Refusals: nil, Chk: nil},
	"minimal non-refusals are non-failures": {Refusals: []string{"-complement"}, Chk: []string{"-expect", "absent"}},
	"under -match prefix, maximal refusals of channels are failures": {
		Refusals: []string{"-match", "prefix", "-alphabet", "a;b;c;q;choose;drop;insert;showAvailable;showPurchasable"},
		Chk:      []string{"-match", "prefix"},
	},
	"under -match prefix, minimal non-refusals of channels are non-failures": {
		Refusals: []string{"-complement", "-match", "prefix", "-alphabet", "a;b;c;q;choose;drop;insert;showAvailable;showPurchasable"},
		Chk:      []string{"-expect", "absent", "-match", "prefix"},
	},
}

// TestFilesAreWhatCsdffailurechkFindsThem pins the contract between the two
// tools on the samples of csdftracesamp: every maximal refusal is a failure
// of the diagram as csdffailurechk reads it, and every minimal non-refusal
// is absent from it unless a clause makes it one, so csdffailurechk, and
// csdffailurechk -expect absent, exit 0.
func TestFilesAreWhatCsdffailurechkFindsThem(t *testing.T) {
	diagrams := map[string]string{
		"an internal choice by tau":                    filepath.Join("testdata", "choice.puml"),
		"fields of differing names on one channel":     filepath.Join("testdata", "shapes.puml"),
		"the vending machine, its edges bearing posts": filepath.Join("..", "..", "..", "examples", "csdfparallel", "vending_machine.puml"),
	}
	for dname, diagram := range diagrams {
		for mname, mode := range contractModes {
			t.Run(dname+": "+mname, func(t *testing.T) {
				// Setup
				list := refusalFiles(t, diagram, mode.Refusals)
				chk := cli.SpyProcInout()
				chk.Stdin = strings.NewReader(list)

				// Execute
				got := tools.NewCommandFunc(csdffailurechkcmd.NewParseOptionsFunc(), csdffailurechkcmd.NewMainFunc())(append(append(mode.Chk, "-traces", "-"), diagram), chk.New())

				// Assert
				if got != 0 {
					t.Errorf("csdffailurechk: want exit 0, got %d\n%s%s", got, chk.Stdout.String(), chk.Stderr.String())
				}
			})
		}
	}
}

// TestFilesOfAClauseFreeDiagramAreSettledStructurally pins the contract on
// a diagram with no clause, where structure settles everything: each
// maximal refusal is present whatever the clauses, so csdffailurechk
// -expect absent fails on it, and each minimal non-refusal is rejected, so
// csdffailurechk fails on it.
func TestFilesOfAClauseFreeDiagramAreSettledStructurally(t *testing.T) {
	diagrams := map[string]string{
		"an internal choice by tau":                filepath.Join("testdata", "choice.puml"),
		"fields of differing names on one channel": filepath.Join("testdata", "shapes.puml"),
	}
	expectations := map[string]struct {
		Refusals []string
		Expect   tracechk.Expect
	}{
		"a maximal refusal is present whatever the clauses":    {Refusals: nil, Expect: tracechk.ExpectAbsent},
		"a minimal non-refusal is absent whatever the clauses": {Refusals: []string{"-complement"}, Expect: tracechk.ExpectPresent},
	}
	for dname, diagram := range diagrams {
		for ename, e := range expectations {
			t.Run(dname+": "+ename, func(t *testing.T) {
				// Setup
				src, err := os.ReadFile(diagram)
				if err != nil {
					t.Fatal(err)
				}
				d, err := step2test.Read(string(src))
				if err != nil {
					t.Fatal(err)
				}
				mode, err := tracechk.NewMode(tracechk.ReadingMay, e.Expect)
				if err != nil {
					t.Fatal(err)
				}
				paths, err := tracechk.ReadTraceListTSV(strings.NewReader(refusalFiles(t, diagram, e.Refusals)))
				if err != nil {
					t.Fatal(err)
				}
				if len(paths) == 0 {
					t.Fatal("want some file")
				}
				for _, path := range paths {
					bs, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					tr, err := tracechk.ReadTrace(path, strings.NewReader(string(bs)))
					if err != nil {
						t.Fatal(err)
					}

					// Execute
					violated, err := tracechk.Run(tracechk.MatchExact, mode, d, []tracechk.Trace{tr}, io.Discard)

					// Assert
					if err != nil {
						t.Fatal(err)
					}
					if !violated {
						t.Errorf("%s: want it settled against -expect %v, got not\n%s", path, e.Expect, bs)
					}
				}
			})
		}
	}
}

// refusalFiles is the trace list csdfrefusals writes with args on the
// samples csdftracesamp writes of diagram up to 4 events.
func refusalFiles(t *testing.T, diagram string, args []string) string {
	t.Helper()
	samp := cli.SpyProcInout()
	exit := tools.NewCommandFunc(csdftracesampcmd.NewParseOptionsFunc(), csdftracesampcmd.NewMainFunc(csdftracesampcmd.DrawSeed))([]string{"-o", filepath.Join(t.TempDir(), "t"), "-depth", "4", diagram}, samp.New())
	if exit != 0 {
		t.Fatalf("csdftracesamp: want exit 0, got %d (stderr: %s)", exit, samp.Stderr.String())
	}
	ref := cli.SpyProcInout()
	ref.Stdin = strings.NewReader(samp.Stdout.String())
	exit = tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(append(append([]string{"-o", filepath.Join(t.TempDir(), "f"), "-traces", "-"}, args...), diagram), ref.New())
	if exit != 0 {
		t.Fatalf("csdfrefusals: want exit 0, got %d (stderr: %s)", exit, ref.Stderr.String())
	}
	return ref.Stdout.String()
}
