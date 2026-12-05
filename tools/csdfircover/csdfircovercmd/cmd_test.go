package csdfircovercmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestCommand(t *testing.T) {
	cases := map[string]struct {
		args       []string
		wantExit   int
		wantStdout string
		wantStderr string
	}{
		"universe lists every edge of the diagram, then its start and end edges, then its refusals": {
			args: []string{"universe", "testdata/forked.json"},
			wantStdout: `{"criterion":"edge","item":"A --> B : p (L6)"}
{"criterion":"edge","item":"A --> C : p (L7)"}
{"criterion":"edge","item":"C --> A : tau (L8)"}
{"criterion":"start-end","item":"[*] --> A (L5)"}
{"criterion":"refusal","item":"B refuses p"}
`,
		},
		"traces lists the edges every run of each trace takes, and warns of the rest": {
			args: []string{"traces", "testdata/forked.json", "testdata/p.tsv", "testdata/pp.tsv", "testdata/q.tsv"},
			wantStdout: `{"candidate":"testdata/p.tsv","criterion":"start-end","item":"[*] --> A (L5)"}
{"candidate":"testdata/pp.tsv","criterion":"edge","item":"A --> C : p (L7)"}
{"candidate":"testdata/pp.tsv","criterion":"edge","item":"C --> A : tau (L8)"}
{"candidate":"testdata/pp.tsv","criterion":"start-end","item":"[*] --> A (L5)"}
`,
			wantStderr: `warning: testdata/p.tsv: some runs of the trace cover edge "A --> B : p (L6)", not every one
warning: testdata/p.tsv: some runs of the trace cover edge "A --> C : p (L7)", not every one
warning: testdata/pp.tsv: some runs of the trace cover edge "A --> B : p (L6)", not every one
warning: testdata/q.tsv: no run of the diagram performs the trace
`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewSubcommandFunc("csdfircover", Description, Subcommands())
			spy := cli.SpyProcInout()

			// Execute
			exitStatus := cmdFunc(c.args, spy.New())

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
