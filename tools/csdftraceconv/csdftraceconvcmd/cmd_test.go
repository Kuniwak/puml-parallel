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
		stdin      string
		want       string
		wantStderr string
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
		"version 2, its guards dropped": {
			stdin: "csdf-trace\t2\nevent\tguard\na\t0=TF;2=- 1=T\n✓\t✓;3=F\n",
			want: `{
  "version": 3,
  "steps": [
    {"event":"a"},
    {"end":true}
  ]
}
`,
			wantStderr: "warning: the guard column is dropped: a trace JSON records events alone\n",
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
			if diff := cmp.Diff(tc.wantStderr, spy.Stderr.String()); diff != "" {
				t.Errorf("stderr (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewMainFuncRefusesATraceItCannotConvert(t *testing.T) {
	tests := map[string]struct {
		stdin string
		want  string
	}{
		"a TSV of another version": {stdin: "csdf-trace\t3\nevent\n", want: "csdf-trace"},
		"✓ before an event":        {stdin: "csdf-trace\t2\nevent\n✓\na\n", want: "nothing happens after"},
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
