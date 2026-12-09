package csdfcstincludecmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	testCases := map[string]struct {
		Stdin    string
		Args     []string
		Expected *Options
		BaseDir  string
	}{
		"-h": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"no args means stdin": {
			Stdin:    "{}",
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), Bytes: []byte("{}")},
			BaseDir:  "tree",
		},
		"dash means stdin": {
			Stdin:    "{}",
			Args:     []string{"-"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), Bytes: []byte("{}")},
			BaseDir:  "tree",
		},
		"-base is kept as given": {
			Stdin:    "{}",
			Args:     []string{"-base", "elsewhere"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), Bytes: []byte("{}")},
			BaseDir:  "elsewhere",
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %v: %s", err, spy.Stderr.String())
			}
			var baseDir string
			if opts.Base != nil {
				baseDir = opts.Base(&cst.SyntaxTree{Path: "tree/G.puml"})
			}
			if baseDir != testCase.BaseDir {
				t.Errorf("want the base %q, got %q", testCase.BaseDir, baseDir)
			}
			if diff := cmp.Diff(testCase.Expected, opts, cmpopts.IgnoreFields(Options{}, "Base")); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	testCases := map[string]struct {
		Stdin string
		Args  []string
	}{
		"too many arguments": {Args: []string{"a.json", "b.json"}},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Execute
			_, err := parseOptions(testCase.Args, spy.New(t.Context()))

			// Assert
			if err == nil {
				t.Error("want an error, got nil")
			}
		})
	}
}
