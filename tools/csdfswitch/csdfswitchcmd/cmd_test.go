package csdfswitchcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/cli"
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFunc(t *testing.T) {
	const declared = "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n"
	testCases := map[string]struct {
		Args       []string
		Stdin      string
		WantStatus int
		WantStdout string
		WantStderr string
	}{
		"a diagram in one representation (representative value)": {
			Args:       []string{"-representation", "python"},
			Stdin:      declared + "[*] --> s : n は 0 \\n n == 0\n@enduml\n",
			WantStdout: "@startuml\n\nstate \"S\" as s\n[*] --> s : n == 0\n@enduml\n",
		},
		"an edge missing the representation (representative value)": {
			Args:       []string{"-representation", "python"},
			Stdin:      declared + "[*] --> s : n は 0\n@enduml\n",
			WantStatus: 1,
			WantStderr: "the edge [*] --> s at line 4 writes no clause in the representation python",
		},
		"a representation not declared (representative value)": {
			Args:       []string{"-representation", "lean"},
			Stdin:      declared + "[*] --> s\n@enduml\n",
			WantStatus: 1,
			WantStderr: "the diagram declares no representation lean (ja, python)",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tc.Stdin))

			// Execute
			exitStatus := cmdFunc(tc.Args, spy.New())

			// Assert
			if (exitStatus == 0) != (tc.WantStatus == 0) {
				t.Fatalf("want status %d, got %d: %s", tc.WantStatus, exitStatus, spy.Stderr.String())
			}
			if tc.WantStatus == 0 {
				if diff := cmp.Diff(tc.WantStdout, spy.Stdout.String()); diff != "" {
					t.Error(diff)
				}
				return
			}
			if !strings.Contains(spy.Stderr.String(), tc.WantStderr) {
				t.Errorf("want stderr containing %q, got %s", tc.WantStderr, spy.Stderr.String())
			}
		})
	}
}
