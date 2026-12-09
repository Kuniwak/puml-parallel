package toolinput

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/google/go-cmp/cmp"
)

func TestReadAlphabet(t *testing.T) {
	testCases := map[string]struct {
		Args    []string
		Stdin   string
		Want    tracesamp.AlphabetSource
		WantErr bool
	}{
		"the diagram's events with neither flag": {
			Want: tracesamp.FromDiagram(),
		},
		"the list, then the TSV from standard input": {
			Args: []string{"-alphabet", "a;b", "-alphabet-tsv", "-"}, Stdin: "event\nc\n",
			Want: tracesamp.Given([]tracesamp.Entry{{Text: "a"}, {Text: "b"}, {Text: "c"}}),
		},
		"an empty list given": {
			Args: []string{"-alphabet", ""}, WantErr: true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			var raw AlphabetRaw
			DeclareAlphabetOptions(flags, &raw, "")
			if err := flags.Parse(tc.Args); err != nil {
				t.Fatal(err)
			}
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(tc.Stdin)

			// Execute
			got, err := ReadAlphabet(flags, &raw, spy.New(t.Context()))

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Errorf("want an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
