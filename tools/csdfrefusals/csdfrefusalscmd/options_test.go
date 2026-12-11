package csdfrefusalscmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	choice := filepath.Join("testdata", "choice.puml")
	empty := filepath.Join("testdata", "empty.json")
	testCases := map[string]struct {
		Stdin string
		Args  []string
		Check func(t *testing.T, opts *Options)
	}{
		"-h": {
			Args:  []string{"-h"},
			Check: func(t *testing.T, opts *Options) { cmpOpt(t, tools.CommonOptionsHelp, opts.Common) },
		},
		"the defaults": {
			Args: []string{"-o", "out", choice, empty},
			Check: func(t *testing.T, opts *Options) {
				cmpOpt(t, []any{"out", refusals.Maximal, tracesamp.FromDiagram(), refusals.Unbounded(), 1}, []any{opts.Out, opts.Kind, opts.Alphabet, opts.Count, len(opts.Traces)})
			},
		},
		"-count bounding the files a trace": {
			Args:  []string{"-o", "out", "-count", "3", choice, empty},
			Check: func(t *testing.T, opts *Options) { cmpOpt(t, refusals.AtMost(3), opts.Count) },
		},
		"the alphabet joined from -alphabet and -alphabet-tsv": {
			Stdin: "event\nc\n",
			Args:  []string{"-o", "out", "-alphabet", "a;b", "-alphabet-tsv", "-", choice, empty},
			Check: func(t *testing.T, opts *Options) {
				cmpOpt(t, tracesamp.Given([]tracesamp.Entry{{Text: "a"}, {Text: "b"}, {Text: "c"}}), opts.Alphabet)
			},
		},
		"an element with a space, which a trace JSON lists as it is": {
			Args: []string{"-o", "out", "-alphabet", "c?big coin", choice, empty},
			Check: func(t *testing.T, opts *Options) {
				cmpOpt(t, tracesamp.Given([]tracesamp.Entry{{Text: "c?big coin"}}), opts.Alphabet)
			},
		},
		"the traces listed by -traces": {
			Stdin: "path\n" + empty + "\n" + empty + "\n",
			Args:  []string{"-o", "out", "-traces", "-", choice},
			Check: func(t *testing.T, opts *Options) { cmpOpt(t, 2, len(opts.Traces)) },
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(tc.Stdin)

			// Execute
			opts, err := NewParseOptionsFunc()(tc.Args, spy.New(t.Context()))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			tc.Check(t, opts)
		})
	}
}

func cmpOpt(t *testing.T, want, got any) {
	t.Helper()
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(refusals.Bound{})); diff != "" {
		t.Error(diff)
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	choice := filepath.Join("testdata", "choice.puml")
	empty := filepath.Join("testdata", "empty.json")
	testCases := map[string]struct {
		Args []string
		Says string
	}{
		"no -o":             {Args: []string{choice, empty}, Says: "want -o DIR"},
		"a negative -count": {Args: []string{"-o", "out", "-count", "-1", choice, empty}, Says: "want 0 or more"},
		"no diagram":        {Args: []string{"-o", "out"}, Says: "want a diagram"},
		"no trace":          {Args: []string{"-o", "out", choice}, Says: "want at least one trace JSON"},
		"-match":            {Args: []string{"-o", "out", "-match", "exact", choice, empty}, Says: "not defined: -match"},
		"the alphabet and the diagram both from standard input": {
			Args: []string{"-o", "out", "-alphabet-tsv", "-", "-", empty},
			Says: "-alphabet-tsv cannot be read from standard input",
		},
		"the alphabet and the trace list both from standard input": {
			Args: []string{"-o", "out", "-alphabet-tsv", "-", "-traces", "-", choice},
			Says: "-alphabet-tsv cannot be read from standard input",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			inout := cli.SpyProcInout().New(t.Context())

			// Execute
			_, err := NewParseOptionsFunc()(tc.Args, inout)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.Says) {
				t.Errorf("want an error saying %q, got %v", tc.Says, err)
			}
		})
	}
}
