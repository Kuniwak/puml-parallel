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
		"universe lists every edge of the diagram": {
			args: []string{"universe", "testdata/forked.json"},
			wantStdout: `{"criterion":"edge","item":"A --> B : p (L6)"}
{"criterion":"edge","item":"A --> C : p (L7)"}
{"criterion":"edge","item":"C --> A : tau (L8)"}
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
