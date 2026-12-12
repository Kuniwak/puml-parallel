package csdfircovercmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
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
			args: []string{"universe", "-evaluator", gluetest.Evaluator(glueEnv, "python", "../../../examples/csdfirbmc/printer_formal_defs.py"), "../../../examples/csdfirbmc/printer_formal.json"},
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
			args:       []string{"universe", "-evaluator", gluetest.Evaluator(glueEnv, "en"), "../../../examples/csdfirbmc/printer_formal.json"},
			wantExit:   2,
			wantStderr: "Error: no glue given reports the language python, and csdfglue-python is not on the PATH\n",
		},
		"traces lists the edges every run of each trace takes, and warns of the rest": {
			args: []string{"traces", "testdata/forked.json", "testdata/p.json", "testdata/pp.json", "testdata/q.json"},
			wantStdout: `{"candidate":"testdata/p.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
{"candidate":"testdata/pp.json","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.json","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: `warning: testdata/p.json: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/p.json: some runs of the trace cover edge "A --> C : p (forked.puml:L7)", not every one
warning: testdata/pp.json: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/q.json: no run of the diagram performs the trace
`,
		},
		"traces judges the refusals of a trace, and warns of one only some runs make": {
			args: []string{"traces", "testdata/forked.json", "testdata/refused.json"},
			wantStdout: `{"candidate":"testdata/refused.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: `warning: testdata/refused.json: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/refused.json: some runs of the trace cover edge "A --> C : p (forked.puml:L7)", not every one
warning: testdata/refused.json: some runs of the trace cover refusal "B refuses p", not every one
`,
		},
		"traces warns of a refusal no stable state makes, which covers nothing": {
			args: []string{"traces", "testdata/forked.json", "testdata/unmade.json"},
			wantStdout: `{"candidate":"testdata/unmade.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: "warning: testdata/unmade.json: with every guard true, no stable state the diagram may be in after 0 events refuses `p`, so the refusal covers nothing\n",
		},
		"traces looks up an event written with a value": {
			args: []string{"traces", "testdata/insert.json", "testdata/insert3.json"},
			wantStdout: `{"candidate":"testdata/insert3.json","criterion":"edge","item":"a --> b : insert?coin (insert.puml:L5)"}
{"candidate":"testdata/insert3.json","criterion":"start-end","item":"[*] --> a (insert.puml:L4)"}
`,
		},
		"-traces lists traces in addition to the arguments": {
			args: []string{"traces", "-traces", "testdata/traces.tsv", "testdata/forked.json"},
			wantStdout: `{"candidate":"testdata/pp.json","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.json","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: "warning: testdata/pp.json: some runs of the trace cover edge \"A --> B : p (forked.puml:L6)\", not every one\n",
		},
		"-traces from standard input": {
			args:  []string{"traces", "-traces", "-", "testdata/forked.json"},
			stdin: "path\ntestdata/pp.json\n",
			wantStdout: `{"candidate":"testdata/pp.json","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.json","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
`,
			wantStderr: "warning: testdata/pp.json: some runs of the trace cover edge \"A --> B : p (forked.puml:L6)\", not every one\n",
		},
		"-match is refused as an unknown flag": {
			args:      []string{"traces", "-match", "exact", "testdata/forked.json", "testdata/p.json"},
			wantExit:  1,
			wantUsage: "flag provided but not defined: -match\n",
		},
		"traces -model judges the guard items each trace covers by the model's guard judge, and warns of those some runs cover": {
			args: []string{"traces", "-model", "sh testdata/guardmodel.sh", "-max-runs", "7", "testdata/forked.json", "testdata/pp.json"},
			wantStdout: `{"candidate":"testdata/pp.json","criterion":"edge","item":"A --> C : p (forked.puml:L7)"}
{"candidate":"testdata/pp.json","criterion":"edge","item":"C --> A : tau (forked.puml:L8)"}
{"candidate":"testdata/pp.json","criterion":"start-end","item":"[*] --> A (forked.puml:L5)"}
{"candidate":"testdata/pp.json","criterion":"guard","item":"A --> C : p (forked.puml:L7) / conjunct 0 / leaf : true"}
`,
			wantStderr: `warning: testdata/pp.json: some runs of the trace cover edge "A --> B : p (forked.puml:L6)", not every one
warning: testdata/pp.json: some runs of the trace cover guard "A --> B : p (forked.puml:L6) / conjunct 0 / leaf : false", not every one
`,
		},
		"traces -model refuses a trace of more runs than -max-runs, judging none in part": {
			args:       []string{"traces", "-model", "sh testdata/manyruns.sh", "-max-runs", "3", "testdata/forked.json", "testdata/pp.json"},
			wantExit:   2,
			wantStderr: "Error: the guard judge of -model sh testdata/manyruns.sh failed: testdata/pp.json: guard.Replay: event 1: too many runs: more than 3; raise --max-runs\n",
		},
		"traces -model relays the model's refusal of -max-runs not positive": {
			args:       []string{"traces", "-model", "sh testdata/guardmodel.sh", "-max-runs", "0", "testdata/forked.json", "testdata/pp.json"},
			wantExit:   2,
			wantStderr: "Error: the guard judge of -model sh testdata/guardmodel.sh failed: --max-runs 0 is not positive\n",
		},
		"traces refuses -max-runs without -model": {
			args:       []string{"traces", "-max-runs", "3", "testdata/forked.json", "testdata/pp.json"},
			wantExit:   1,
			wantStderr: "Error: -max-runs: given without -model, which it bounds\n",
		},
		"traces wants a trace": {
			args:       []string{"traces", "testdata/forked.json"},
			wantExit:   1,
			wantStderr: "Error: want at least one trace JSON\n",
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
