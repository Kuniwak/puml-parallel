package tracechkcli_test

import (
	"flag"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// parseOptions parses the options a tool reading traces under the may
// reading has: those tracechkcli declares and no other.
func parseOptions(args []string, inout *cli.ProcInout) (*tracechkcli.Options, error) {
	flags := flag.NewFlagSet("tracechktest", flag.ContinueOnError)
	flags.SetOutput(inout.Stderr)
	raw := tracechkcli.Declare(flags)
	return tracechkcli.Parse(flags, raw, args, inout, func(e tracechk.Expect) (tracechk.Mode, error) {
		return tracechk.NewMode(tracechk.ReadingMay, e)
	})
}

// command is a tool taking traces with no refusal, whose violation names the
// expectation it goes against.
func command() cli.CommandFunc {
	return tools.NewCommandFunc(parseOptions, tracechkcli.NewMainFunc(tracechk.TraceOnly, "the advice", func(m tracechk.Mode) string {
		if m.Expect() == tracechk.ExpectAbsent {
			return "the violation of absent"
		}
		return "the violation of present"
	}))
}

func TestParseOK(t *testing.T) {
	type testCase struct {
		Stdin    string
		Args     []string
		Expected *tracechkcli.Options
	}

	diagram := "@startuml\nstate \"a\" as a\nstate \"b\" as b\nb : coins ; coins\n[*] --> a\na --> b : insert?coin ; ; $coins' holds only $coin\nb --> a : reset\nnote as channels\n  channel insert : coin\nend note\n@enduml\n"
	okTrace := tools.FileInput{Name: filepath.Join("testdata", "ok.tsv"), Bytes: []byte("event\ninsert?coin\nreset\n")}
	ngTrace := tools.FileInput{Name: filepath.Join("testdata", "ng.tsv"), Bytes: []byte("event\nreset\n")}
	present := newMode(t, tracechk.ReadingMay, tracechk.ExpectPresent)

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &tracechkcli.Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &tracechkcli.Options{Common: tools.CommonOptionsVersion},
		},
		"diagram file and one trace": {
			Args: []string{filepath.Join("testdata", "a.puml"), okTrace.Name},
			Expected: &tracechkcli.Options{
				Common: tools.NewCommonOptionsDefault(), Match: tracechk.MatchNameExact, Mode: present,
				Diagram: []byte(diagram), Traces: []tools.FileInput{okTrace},
			},
		},
		"diagram from stdin and two traces": {
			Stdin: diagram,
			Args:  []string{"-", okTrace.Name, ngTrace.Name},
			Expected: &tracechkcli.Options{
				Common: tools.NewCommonOptionsDefault(), Match: tracechk.MatchNameExact, Mode: present,
				Diagram: []byte(diagram), Traces: []tools.FileInput{okTrace, ngTrace},
			},
		},
		"-traces file": {
			Args: []string{"-traces", filepath.Join("testdata", "traces.tsv"), filepath.Join("testdata", "a.puml")},
			Expected: &tracechkcli.Options{
				Common: tools.NewCommonOptionsDefault(), Match: tracechk.MatchNameExact, Mode: present,
				Diagram: []byte(diagram), Traces: []tools.FileInput{okTrace, ngTrace},
			},
		},
		"-traces from stdin, added to a trace argument": {
			Stdin: "path\n" + filepath.Join("testdata", "ng.tsv") + "\n",
			Args:  []string{"-traces", "-", filepath.Join("testdata", "a.puml"), okTrace.Name},
			Expected: &tracechkcli.Options{
				Common: tools.NewCommonOptionsDefault(), Match: tracechk.MatchNameExact, Mode: present,
				Diagram: []byte(diagram), Traces: []tools.FileInput{okTrace, ngTrace},
			},
		},
		"-match prefix": {
			Args: []string{"-match", "prefix", filepath.Join("testdata", "a.puml"), okTrace.Name},
			Expected: &tracechkcli.Options{
				Common: tools.NewCommonOptionsDefault(), Match: tracechk.MatchNamePrefix, Mode: present,
				Diagram: []byte(diagram), Traces: []tools.FileInput{okTrace},
			},
		},
		"-expect absent": {
			Args: []string{"-expect", "absent", filepath.Join("testdata", "a.puml"), okTrace.Name},
			Expected: &tracechkcli.Options{
				Common: tools.NewCommonOptionsDefault(), Match: tracechk.MatchNameExact,
				Mode:    newMode(t, tracechk.ReadingMay, tracechk.ExpectAbsent),
				Diagram: []byte(diagram), Traces: []tools.FileInput{okTrace},
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Act
			opts, err := parseOptions(testCase.Args, spy.New())
			if err != nil {
				t.Log(spy.Stderr.String())
				t.Fatalf("want nil, got %#v", err)
			}

			// Assert
			if !reflect.DeepEqual(testCase.Expected, opts) {
				t.Error(cmp.Diff(testCase.Expected, opts))
			}
		})
	}
}

func TestParseNG(t *testing.T) {
	type testCase struct {
		Stdin string
		Args  []string
	}

	puml := filepath.Join("testdata", "a.puml")
	ok := filepath.Join("testdata", "ok.tsv")
	testCases := map[string]testCase{
		"no arguments":                            {Args: []string{}},
		"diagram without trace":                   {Args: []string{puml}},
		"unknown match rule":                      {Args: []string{"-match", "bogus", puml, ok}},
		"-expect member, which is no expectation": {Args: []string{"-expect", "member", puml, ok}},
		"unknown expectation":                     {Args: []string{"-expect", "bogus", puml, ok}},
		"missing trace file":                      {Args: []string{puml, filepath.Join("testdata", "missing.tsv")}},
		"trace from stdin":                        {Args: []string{puml, "-"}},
		"diagram and -traces both from stdin": {
			Stdin: "path\n" + ok + "\n",
			Args:  []string{"-traces", "-", "-"},
		},
		"-traces listing nothing": {
			Stdin: "path\n",
			Args:  []string{"-traces", "-", puml},
		},
		"-traces listing a missing file": {
			Stdin: "path\n" + filepath.Join("testdata", "missing.tsv") + "\n",
			Args:  []string{"-traces", "-", puml},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Act
			opts, err := parseOptions(testCase.Args, spy.New())

			// Assert
			if err == nil {
				t.Errorf("want an error, got %#v", opts)
			}
		})
	}
}

func TestNewMainFunc(t *testing.T) {
	type testCase struct {
		Args       []string
		WantExit   int
		WantStdout []string // substrings
		WantStderr []string // substrings
	}

	diagram := filepath.Join("testdata", "a.puml")
	forked := filepath.Join("testdata", "forked.puml")
	guarded := filepath.Join("testdata", "guarded.puml")
	ok := filepath.Join("testdata", "ok.tsv")
	ng := filepath.Join("testdata", "ng.tsv")
	stripped := filepath.Join("testdata", "stripped.tsv")
	refused := filepath.Join("testdata", "refused.tsv")

	testCases := map[string]testCase{
		"-v prints the version": {
			Args:       []string{"-v"},
			WantExit:   0,
			WantStdout: []string{version.Version + "\n"},
		},
		"an accepted trace exits 0 with the obligations": {
			Args:     []string{diagram, ok},
			WantExit: 0,
			WantStdout: []string{
				"# " + ok + ": ACCEPTED",
				"$coins' holds only $coin",
				`Obligation: ∃ coins@1 coin#1. "$_0 holds only $_1"(coins@1, coin#1)`,
				"## Prompt",
			},
		},
		"a rejected trace exits 1, says where and states the violation of the mode": {
			Args:     []string{diagram, ng},
			WantExit: 1,
			WantStdout: []string{
				": REJECTED",
				"After the empty prefix (0 of 1 events) the diagram may be in a.",
				"None of them has an edge for `reset`, so no run of the diagram performs the trace",
				"visible events enabled at these states: `insert?coin`",
			},
			WantStderr: []string{"the violation of present"},
		},
		"every trace is reported and any rejection fails the run": {
			Args:       []string{diagram, ok, ng},
			WantExit:   1,
			WantStdout: []string{": ACCEPTED", ": REJECTED"},
		},
		"a trace the tool does not take is refused with the reason and the advice": {
			Args:       []string{diagram, ok, refused},
			WantExit:   1,
			WantStderr: []string{refused, "refuse column", "the advice"},
		},
		"-match prefix accepts a trace stripped of its parameters": {
			Args:     []string{"-match", "prefix", diagram, stripped},
			WantExit: 0,
		},
		"-match exact rejects a trace stripped of its parameters": {
			Args:     []string{diagram, stripped},
			WantExit: 1,
		},
		"-expect absent exits 0 when no run performs the trace": {
			Args:       []string{"-expect", "absent", diagram, ng},
			WantExit:   0,
			WantStdout: []string{": ABSENT"},
		},
		"-expect absent exits 1 when some trace is present whatever the clauses, stating the violation of the mode": {
			Args:       []string{"-expect", "absent", forked, ng, filepath.Join("testdata", "p.tsv")},
			WantExit:   1,
			WantStdout: []string{": ABSENT", ": PRESENT\n", "every obligation above holds whatever the clauses"},
			WantStderr: []string{"the violation of absent"},
		},
		"-expect absent exits 0 when a trace is present only if its clauses hold": {
			Args:       []string{"-expect", "absent", guarded, filepath.Join("testdata", "go.tsv")},
			WantExit:   0,
			WantStdout: []string{": PRESENT when every guard is true", "Absent iff: "},
		},
		"a malformed trace is an error naming the file": {
			Args:       []string{diagram, diagram},
			WantExit:   1,
			WantStderr: []string{"a.puml"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()

			// Act
			exitStatus := command()(testCase.Args, spy.New())

			// Assert
			if exitStatus != testCase.WantExit {
				t.Fatalf("want exit %d, got %d (stdout: %s; stderr: %s)", testCase.WantExit, exitStatus, spy.Stdout.String(), spy.Stderr.String())
			}
			for _, want := range testCase.WantStdout {
				if !strings.Contains(spy.Stdout.String(), want) {
					t.Errorf("stdout missing %q\n%s", want, spy.Stdout.String())
				}
			}
			for _, want := range testCase.WantStderr {
				if !strings.Contains(spy.Stderr.String(), want) {
					t.Errorf("stderr missing %q\n%s", want, spy.Stderr.String())
				}
			}
		})
	}
}

func newMode(t *testing.T, r tracechk.Reading, e tracechk.Expect) tracechk.Mode {
	t.Helper()
	m, err := tracechk.NewMode(r, e)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
