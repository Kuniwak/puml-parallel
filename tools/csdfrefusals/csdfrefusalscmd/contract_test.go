package csdfrefusalscmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdffailurechk/csdffailurechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracesamp/csdftracesampcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// contractModes are the ways csdfrefusals is run, each with the options of
// csdffailurechk its files are to pass on the same diagram with exit 0.
var contractModes = map[string]struct {
	Refusals []string
	Chk      []string
}{
	"maximal refusals are failures":         {Refusals: nil, Chk: nil},
	"minimal non-refusals are non-failures": {Refusals: []string{"-complement"}, Chk: []string{"-expect", "absent"}},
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
				chk := gluetest.Spy(glueEnv)
				chk.Stdin = strings.NewReader(list)

				// Execute
				got := tools.NewCommandFunc(csdffailurechkcmd.NewParseOptionsFunc(), csdffailurechkcmd.NewMainFunc())(append(append(mode.Chk, "-traces", "-"), diagram), chk.New(t.Context()))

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
				d, err := step2test.Read("test.puml", bytes.NewReader(src))
				if err != nil {
					t.Fatal(err)
				}
				mode := tracechk.MustNewMode(tracechk.ReadingMay, e.Expect)
				traces, err := tracechk.ReadTraceFiles(strings.NewReader(refusalFiles(t, diagram, e.Refusals)))
				if err != nil {
					t.Fatal(err)
				}
				if len(traces) == 0 {
					t.Fatal("want some file")
				}

				// Execute
				settled := map[string]bool{}
				for _, tr := range traces {
					violated, err := tracechk.Run(mode, d, []tracechk.Trace{tr}, io.Discard, core.AsWritten)
					if err != nil {
						t.Fatal(err)
					}
					settled[tr.Name] = violated
				}

				// Assert
				for name, violated := range settled {
					if !violated {
						t.Errorf("%s: want it settled against -expect %v, got not", name, e.Expect)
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
	samp := gluetest.Spy(glueEnv)
	exit := tools.NewCommandFunc(csdftracesampcmd.NewParseOptionsFunc(), csdftracesampcmd.NewMainFunc(csdftracesampcmd.DrawSeed))([]string{"-o", filepath.Join(t.TempDir(), "t"), "-depth", "4", diagram}, samp.New(t.Context()))
	if exit != 0 {
		t.Fatalf("csdftracesamp: want exit 0, got %d (stderr: %s)", exit, samp.Stderr.String())
	}
	ref := gluetest.Spy(glueEnv)
	ref.Stdin = strings.NewReader(samp.Stdout.String())
	exit = tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(append(append([]string{"-o", filepath.Join(t.TempDir(), "f"), "-traces", "-"}, args...), diagram), ref.New(t.Context()))
	if exit != 0 {
		t.Fatalf("csdfrefusals: want exit 0, got %d (stderr: %s)", exit, ref.Stderr.String())
	}
	return ref.Stdout.String()
}
