package csdfcoverselectcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

const rows = `{"candidate":"a","criterion":"edge","item":"e1"}
{"candidate":"b","criterion":"edge","item":"e1"}
{"candidate":"b","criterion":"edge","item":"e2"}
{"candidate":"c","criterion":"guard","item":"g1"}
`

func TestNewMainFunc(t *testing.T) {
	cases := map[string]struct {
		args       []string
		stdin      string
		wantExit   int
		wantStdout string
		wantStderr string
	}{
		"the candidates are printed in the order chosen, with the weight each added": {
			stdin:      rows,
			wantStdout: "rank\tcandidate\tgain\n1\tb\t2\n2\tc\t1\n",
			wantStderr: "edge: 2/2\nguard: 1/1\n",
		},
		"-budget stops the choice": {
			args:       []string{"-budget", "1"},
			stdin:      rows,
			wantStdout: "rank\tcandidate\tgain\n1\tb\t2\n",
			wantStderr: "edge: 2/2\nguard: 0/1\n",
		},
		"-weights weighs the items of a criterion": {
			args:       []string{"-weights", "testdata/weights.json"},
			stdin:      rows,
			wantStdout: "rank\tcandidate\tgain\n1\tc\t3\n2\tb\t2\n",
			wantStderr: "edge: 2/2\nguard: 1/1\n",
		},
		"-universe gives the denominators": {
			args:       []string{"-universe", "testdata/universe.jsonl"},
			stdin:      rows,
			wantStdout: "rank\tcandidate\tgain\n1\tb\t2\n2\tc\t1\n",
			wantStderr: "edge: 2/3\nguard: 1/1\n",
		},
		"a criterion -weights names but no row has is warned of": {
			args:       []string{"-weights", "testdata/unused-weights.json"},
			stdin:      rows,
			wantStdout: "rank\tcandidate\tgain\n1\tb\t2\n2\tc\t1\n",
			wantStderr: "warning: -weights names \"refusal\", which no row has\nedge: 2/2\nguard: 1/1\n",
		},
		"-json prints each choice with the items it covered first": {
			args:  []string{"-json"},
			stdin: rows,
			wantStdout: `{"rank":1,"candidate":"b","gain":2,"new":[{"criterion":"edge","item":"e1"},{"criterion":"edge","item":"e2"}]}
{"rank":2,"candidate":"c","gain":1,"new":[{"criterion":"guard","item":"g1"}]}
`,
			wantStderr: "edge: 2/2\nguard: 1/1\n",
		},
		"a malformed row is refused by its line": {
			stdin:      `{"candidate":"a","item":"e1"}` + "\n",
			wantExit:   1,
			wantStderr: "Error: line 1: no \"criterion\"\n",
		},
		"an unknown field is refused by its line": {
			stdin:      `{"candidate":"a","criterion":"edge","item":"e1","wieght":2}` + "\n",
			wantExit:   1,
			wantStderr: "Error: line 1: json: unknown field \"wieght\"\n",
		},
		"a weight -weights gives that is not positive is refused": {
			args:       []string{"-weights", "testdata/zero-weights.json"},
			stdin:      rows,
			wantExit:   1,
			wantStderr: "Error: criterion \"guard\" weighs 0, which is not positive\n",
		},
		"a negative budget is refused": {
			args:       []string{"-budget", "-1"},
			stdin:      rows,
			wantExit:   1,
			wantStderr: "Error: csdfcoverselectcmd.NewParseOptionsFunc: -budget -1 is negative\n",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(c.stdin))

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus != c.wantExit {
				t.Fatalf("want %d, got %d: %s", c.wantExit, exitStatus, spy.Stderr.String())
			}
			if diff := cmp.Diff(c.wantStdout, spy.Stdout.String()); diff != "" {
				t.Errorf("stdout (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(c.wantStderr, spy.Stderr.String()); diff != "" {
				t.Errorf("stderr (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewMainFuncVersion(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exitStatus := cmdFunc([]string{"-v"}, spy.New(t.Context()))

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want 0, got %d", exitStatus)
	}
	if diff := cmp.Diff(version.Version+"\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}
