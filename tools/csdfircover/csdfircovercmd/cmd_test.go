package csdfircovercmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestCommand(t *testing.T) {
	cases := map[string]struct {
		args       []string
		stdin      string
		wantExit   int
		wantStdout string
		wantStderr string
		// wantUsage, when set, asks for stderr to start with it instead.
		wantUsage string
	}{
		"universe lists every edge of the diagram, then its start and end edges, then its refusals": {
			args: []string{"universe", "testdata/forked.json"},
			wantStdout: `{"criterion":"edge","item":"A --> B : p (forked.puml:L6)"}
{"criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
{"criterion":"refusal","item":"A refuses ✓"}
{"criterion":"refusal","item":"B refuses p"}
{"criterion":"refusal","item":"B refuses ✓"}
`,
		},
		"universe with a glue lists each leaf of each guard conjunct true and false": {
			args: []string{"universe", "-evaluator-module", "csdfbmc.python_glue ../../../examples/csdfirbmc/printer_formal_defs.py", "../../../examples/csdfirbmc/printer_formal.json"},
			wantStdout: `{"criterion":"edge","item":"idle --> printing : 印刷?枚数 (../examples/csdfirbmc/printer_formal.puml:L14)"}
{"criterion":"edge","item":"printing --> idle : 排紙 (../examples/csdfirbmc/printer_formal.puml:L15)"}
{"criterion":"edge","item":"idle --> idle : 補充?補充数 (../examples/csdfirbmc/printer_formal.puml:L17)"}
{"criterion":"start-end","item":"[*] --> idle (../examples/csdfirbmc/printer_formal.puml:L12)"}
{"criterion":"refusal","item":"idle refuses 排紙"}
{"criterion":"refusal","item":"idle refuses ✓"}
{"criterion":"refusal","item":"printing refuses 印刷?枚数"}
{"criterion":"refusal","item":"printing refuses 補充?補充数"}
{"criterion":"refusal","item":"printing refuses ✓"}
{"criterion":"guard","item":"idle --> printing : 印刷?枚数 (../examples/csdfirbmc/printer_formal.puml:L14) / conjunct 0 / leaf : true"}
{"criterion":"guard","item":"idle --> printing : 印刷?枚数 (../examples/csdfirbmc/printer_formal.puml:L14) / conjunct 0 / leaf : false"}
{"criterion":"guard","item":"idle --> printing : 印刷?枚数 (../examples/csdfirbmc/printer_formal.puml:L14) / conjunct 1 / leaf : true"}
{"criterion":"guard","item":"idle --> printing : 印刷?枚数 (../examples/csdfirbmc/printer_formal.puml:L14) / conjunct 1 / leaf : false"}
{"criterion":"guard","item":"printing --> idle : 排紙 (../examples/csdfirbmc/printer_formal.puml:L15) / conjunct 0 / leaf : true"}
{"criterion":"guard","item":"printing --> idle : 排紙 (../examples/csdfirbmc/printer_formal.puml:L15) / conjunct 0 / leaf : false"}
{"criterion":"guard","item":"idle --> idle : 補充?補充数 (../examples/csdfirbmc/printer_formal.puml:L17) / conjunct 0 / leaf : true"}
{"criterion":"guard","item":"idle --> idle : 補充?補充数 (../examples/csdfirbmc/printer_formal.puml:L17) / conjunct 0 / leaf : false"}
`,
		},
		"universe refuses a glue that does not answer boundaries": {
			args:       []string{"universe", "-evaluator-module", "csdfbmc.nl_glue en", "../../../examples/csdfirbmc/printer_formal.json"},
			wantExit:   2,
			wantStderr: "Error: no glue given reports the language python, and csdfglue-python is not on the PATH\n",
		},
		"traces lists the edges every run of each trace takes, and warns of the rest": {
			args: []string{"traces", "testdata/forked.json", "testdata/p.tsv", "testdata/pp.tsv", "testdata/q.tsv"},
			wantStdout: `{"candidate":"testdata/p.tsv","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
{"candidate":"testdata/pp.tsv","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.tsv","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.tsv","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: `warning: testdata/p.tsv: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/p.tsv: some runs of the trace cover edge "A --> C : p (forked.puml:L7)", not every one
warning: testdata/pp.tsv: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/q.tsv: no run of the diagram performs the trace
`,
		},
		"traces judges the refusals of a trace, and warns of one only some runs make": {
			args: []string{"traces", "testdata/forked.json", "testdata/refused.tsv"},
			wantStdout: `{"candidate":"testdata/refused.tsv","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: `warning: testdata/refused.tsv: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/refused.tsv: some runs of the trace cover edge "A --> C : p (forked.puml:L7)", not every one
warning: testdata/refused.tsv: some runs of the trace cover refusal "B refuses p", not every one
`,
		},
		"traces warns of a refusal no stable state makes, which covers nothing": {
			args: []string{"traces", "testdata/forked.json", "testdata/unmade.tsv"},
			wantStdout: `{"candidate":"testdata/unmade.tsv","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: "warning: testdata/unmade.tsv: with every guard true, no stable state the diagram may be in after 0 events refuses `p`, so the refusal covers nothing\n",
		},
		"traces looks up an event written with a value": {
			args: []string{"traces", "testdata/insert.json", "testdata/insert3.tsv"},
			wantStdout: `{"candidate":"testdata/insert3.tsv","criterion":"edge","item":"a --> b : insert?coin (insert.puml:L5)"}
{"candidate":"testdata/insert3.tsv","criterion":"start-end","item":"[*] --> a (insert.puml:L4)"}
`,
		},
		"-traces lists traces in addition to the arguments": {
			args: []string{"traces", "-traces", "testdata/traces.tsv", "testdata/forked.json"},
			wantStdout: `{"candidate":"testdata/pp.tsv","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.tsv","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.tsv","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: "warning: testdata/pp.tsv: some runs of the trace cover edge \"A --> B : p (forked.puml:L6)\", not every one\n",
		},
		"-traces from standard input": {
			args:  []string{"traces", "-traces", "-", "testdata/forked.json"},
			stdin: "path\ntestdata/pp.tsv\n",
			wantStdout: `{"candidate":"testdata/pp.tsv","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.tsv","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.tsv","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: "warning: testdata/pp.tsv: some runs of the trace cover edge \"A --> B : p (forked.puml:L6)\", not every one\n",
		},
		"universe warns once of edges identical but for their lines, counted as one item": {
			args: []string{"universe", "testdata/twice.json"},
			wantStdout: `{"criterion":"edge","item":"A --> B : p (twice.puml:L5)"}
{"criterion":"start-end","item":"[*] --> A (twice.puml:L4)"}
{"criterion":"refusal","item":"A refuses ✓"}
{"criterion":"refusal","item":"B refuses p"}
{"criterion":"refusal","item":"B refuses ✓"}
`,
			wantStderr: "warning: edges \"A --> B : p (twice.puml:L5)\" and \"A --> B : p (twice.puml:L6)\" are the same edge; counted as one item\n",
		},
		"traces counts identical edges as one item silently": {
			args: []string{"traces", "testdata/twice.json", "testdata/p.tsv"},
			wantStdout: `{"candidate":"testdata/p.tsv","criterion":"edge","item":"A --> B : p (twice.puml:L5)"}
{"candidate":"testdata/p.tsv","criterion":"start-end","item":"[*] --> A (twice.puml:L4)"}
`,
		},
		"-match is refused as an unknown flag": {
			args:      []string{"traces", "-match", "exact", "testdata/forked.json", "testdata/p.tsv"},
			wantExit:  1,
			wantUsage: "flag provided but not defined: -match\n",
		},
		"traces wants a trace": {
			args:       []string{"traces", "testdata/forked.json"},
			wantExit:   1,
			wantStderr: "Error: want at least one trace TSV\n",
		},
		"a diagram that is not JSON is refused": {
			args:       []string{"universe", "testdata/bad.json"},
			wantExit:   1,
			wantStderr: "Error: unexpected EOF\n",
		},
		"universe -h prints its usage": {
			args:      []string{"universe", "-h"},
			wantUsage: "Usage: csdfircover universe",
		},
		"traces -h prints its usage": {
			args:      []string{"traces", "-h"},
			wantUsage: "Usage: csdfircover traces",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewSubcommandFunc("csdfircover", Description, Subcommands())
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
			if c.wantUsage != "" {
				if !strings.HasPrefix(spy.Stderr.String(), c.wantUsage) {
					t.Errorf("stderr: want a usage starting with %q, got %q", c.wantUsage, spy.Stderr.String())
				}
				return
			}
			if diff := cmp.Diff(c.wantStderr, spy.Stderr.String()); diff != "" {
				t.Errorf("stderr (-want +got):\n%s", diff)
			}
		})
	}
}
