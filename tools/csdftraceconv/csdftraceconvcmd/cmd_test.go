package csdftraceconvcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncWritesATraceTSVAsATraceJSON(t *testing.T) {
	tests := map[string]struct {
		stdin string
		want  string
	}{
		"version 1, of no version row, with refusals before and after an event": {
			stdin: "event\trefuse\n\tc\na\tc d\n✓\t\n",
			want: `{
  "version": 3,
  "refusals": [
    {"after":0,"events":["c"]},
    {"after":1,"events":["c","d"]}
  ],
  "steps": [
    {"event":"a"},
    {"end":true}
  ]
}
`,
		},
		"version 2, with guards": {
			stdin: "csdf-trace\t2\nevent\tguard\na\t0=TF;2=- 1=T\n✓\t✓;3=F\n",
			want: `{
  "version": 3,
  "steps": [
    {"event":"a","guard":{"tau":[{"taken":{"edge":0,"conjuncts":[[true,false]]},"untaken":[{"edge":2,"conjuncts":[]}]}],"taken":{"edge":1,"conjuncts":[[true]]}}},
    {"end":true,"guard":{"untaken":[{"edge":3,"conjuncts":[[false]]}]}}
  ]
}
`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tc.stdin))

			// Execute
			status := cmdFunc([]string{}, spy.New(t.Context()))

			// Verify
			if status != 0 {
				t.Fatalf("exit status %d: %s", status, spy.Stderr.String())
			}
			if diff := cmp.Diff(tc.want, spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefusesATraceItCannotConvert(t *testing.T) {
	tests := map[string]struct {
		stdin string
		want  string
	}{
		"a TSV of another version":  {stdin: "csdf-trace\t3\nevent\n", want: "csdf-trace"},
		"a ✓ taken before an event": {stdin: "csdf-trace\t2\nevent\tguard\na\t✓\n", want: "an event taking no edge"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tc.stdin))

			// Execute
			status := cmdFunc([]string{"-"}, spy.New(t.Context()))

			// Verify
			if status == 0 || !strings.Contains(spy.Stderr.String(), tc.want) {
				t.Errorf("want a failure saying %q, got %d and %q", tc.want, status, spy.Stderr.String())
			}
			if spy.Stdout.String() != "" {
				t.Errorf("want nothing on stdout, got %q", spy.Stdout.String())
			}
		})
	}
}
