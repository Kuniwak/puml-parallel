package csdftracesampcmd

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// fixedSeed is the seed drawn when -seed is absent.
func fixedSeed() int64 { return 42 }

func run(args ...string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc(fixedSeed))(args, spy.New())
	return exit, spy
}

// written are the trace TSVs stdout lists, by name, read back.
func written(t *testing.T, stdout string) []string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if lines[0] != "path" {
		t.Fatalf("want the header path, got %q", stdout)
	}
	got := []string{}
	for _, path := range lines[1:] {
		bs, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, filepath.Base(path)+": "+strings.ReplaceAll(strings.TrimSuffix(string(bs), "\n"), "\n", " "))
	}
	return got
}

func TestNewMainFuncWritesASampleATraceTSV(t *testing.T) {
	puml := filepath.Join("testdata", "a.puml")
	testCases := map[string]struct {
		Args []string
		Want []string
	}{
		"every trace up to the depth, the empty one first": {
			Args: []string{"-depth", "2", puml},
			Want: []string{"t000001.tsv: event", "t000002.tsv: event insert?coin", "t000003.tsv: event insert?coin reset"},
		},
		"at most -count samples": {
			Args: []string{"-depth", "2", "-count", "2", puml},
			Want: []string{"t000001.tsv: event", "t000002.tsv: event insert?coin"},
		},
		"a random walk's trace once however often it is walked": {
			Args: []string{"-strategy", "random", "-depth", "3", "-count", "5", "-seed", "1", puml},
			Want: []string{"t000001.tsv: event insert?coin reset insert?coin"},
		},
		"the minimal non-traces after the samples": {
			Args: []string{"-depth", "2", "-complement", "-alphabet", "reset", puml},
			Want: []string{"t000001.tsv: event reset", "t000002.tsv: event insert?coin reset reset"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			out := filepath.Join(t.TempDir(), "new", "out")

			// Act
			exit, spy := run(append([]string{"-o", out}, tc.Args...)...)

			// Assert
			if exit != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
			}
			if diff := cmp.Diff(tc.Want, written(t, spy.Stdout.String())); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefusesADirectoryNotEmpty(t *testing.T) {
	// Arrange
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	// Act
	exit, spy := run("-o", out, filepath.Join("testdata", "a.puml"))

	// Assert
	if exit != 1 || !strings.Contains(spy.Stderr.String(), "not empty") {
		t.Errorf("want exit 1 saying the directory is not empty, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
}

func TestNewMainFuncSaysTheSeedItDraws(t *testing.T) {
	// Act
	exit, spy := run("-o", t.TempDir(), "-strategy", "random", filepath.Join("testdata", "a.puml"))

	// Assert
	if exit != 0 || spy.Stderr.String() != "seed: 42\n" {
		t.Errorf("want exit 0 saying the seed, got %d (stderr: %q)", exit, spy.Stderr.String())
	}
}

// closedAfter is a stdout whose reader goes away after n writes.
type closedAfter struct{ n int }

func (w *closedAfter) Write(p []byte) (int, error) {
	if w.n == 0 {
		return 0, syscall.EPIPE
	}
	w.n--
	return len(p), nil
}

func TestNewMainFuncStopsQuietlyWhenStdoutIsClosed(t *testing.T) {
	// Arrange
	out := t.TempDir()
	spy := cli.SpyProcInout()
	inout := spy.New()
	inout.Stdout = cli.StubStdout(&closedAfter{n: 2})

	// Act
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc(fixedSeed))([]string{"-o", out, filepath.Join("testdata", "a.puml")}, inout)

	// Assert
	if exit != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
	if entries, _ := os.ReadDir(out); len(entries) != 2 {
		t.Errorf("want the walk stopped at the sample it could not list, got %d files", len(entries))
	}
}

func TestNewMainFuncWritesWhatCsdftracechkReads(t *testing.T) {
	// Arrange
	puml := filepath.Join("testdata", "a.puml")
	_, samp := run("-o", filepath.Join(t.TempDir(), "t"), "-depth", "4", puml)
	chk := cli.SpyProcInout()
	chk.Stdin = strings.NewReader(samp.Stdout.String())

	// Act
	exit := tools.NewCommandFunc(csdftracechkcmd.NewParseOptionsFunc(), csdftracechkcmd.NewMainFunc())([]string{"-traces", "-", puml}, chk.New())

	// Assert
	if exit != 0 {
		t.Errorf("want every sample accepted, got exit %d\n%s%s", exit, chk.Stdout.String(), chk.Stderr.String())
	}
}

func TestWalkOfPanicsOnAStrategyOfNoName(t *testing.T) {
	// Setup
	defer func() {
		// Assert
		if recover() == nil {
			t.Error("want a panic")
		}
	}()

	// Execute
	_, _ = walkOf(&Options{Strategy: "bogus"}, nil, fixedSeed, nil)
}

func TestNewMainFuncVersion(t *testing.T) {
	// Act
	exit, spy := run("-v")

	// Assert
	if exit != 0 {
		t.Errorf("want 0, got %d", exit)
	}
	if diff := cmp.Diff(version.Version+"\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}
