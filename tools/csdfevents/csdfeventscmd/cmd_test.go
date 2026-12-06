package csdfeventscmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncOK(t *testing.T) {
	type testCase struct {
		Args []string
		Want string
	}

	testCases := map[string]testCase{
		"only the channels common to two example diagrams": {
			Args: []string{"-only-common", "../../../examples/csdfparallel/user.puml", "../../../examples/csdfparallel/vending_machine.puml"},
			Want: "choose\ndrop\ninsert\nshowAvailable\nshowPurchasable\n",
		},
		"all channels of a diagram whose clauses use the builtins": {
			Args: []string{filepath.Join("testdata", "builtins.puml")},
			Want: "add\nclose\nopen\n",
		},
		"all channels of two diagrams": {
			Args: []string{filepath.Join("testdata", "builtins.puml"), filepath.Join("testdata", "door.puml")},
			Want: "add\nclose\nopen\ntau\n",
		},
		"only the channels common to two diagrams": {
			Args: []string{"-only-common", filepath.Join("testdata", "builtins.puml"), filepath.Join("testdata", "door.puml")},
			Want: "close\nopen\n",
		},
		"all events of two diagrams with their fields": {
			Args: []string{"-fields", filepath.Join("testdata", "builtins.puml"), filepath.Join("testdata", "door.puml")},
			Want: "add?k\nclose\nopen?k\n",
		},
		"only the events common to two diagrams with their fields": {
			Args: []string{"-fields", "-only-common", filepath.Join("testdata", "builtins.puml"), filepath.Join("testdata", "door.puml")},
			Want: "close\nopen?k\n",
		},
		"events of one channel with other directions are other events": {
			Args: []string{"-fields", "../../../examples/csdfparallel/user.puml", "../../../examples/csdfparallel/vending_machine.puml"},
			Want: "choose!product2\nchoose?product\ndrop?product2\ninsert?coin\nshowAvailable!availableProducts2\nshowAvailable?products\nshowPurchasable?products\n",
		},
		"the channels of a diagram as TSV": {
			Args: []string{"-format", "tsv", filepath.Join("testdata", "builtins.puml")},
			Want: "event\nadd\nclose\nopen\n",
		},
		"the events of two diagrams with their fields as TSV": {
			Args: []string{"-fields", "-format", "tsv", filepath.Join("testdata", "builtins.puml"), filepath.Join("testdata", "door.puml")},
			Want: "event\nadd?k\nclose\nopen?k\n",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()

			// Execute
			exitStatus := cmdFunc(testCase.Args, spy.New())

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Errorf("want 0, got %d", exitStatus)
			}
			if diff := cmp.Diff(testCase.Want, spy.Stdout.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	type testCase struct {
		Args       []string
		WantStderr string
	}

	testCases := map[string]testCase{
		"a construct of the tools' own syntax": {
			Args:       []string{filepath.Join("testdata", "builtin_syntax.puml")},
			WantStderr: "csdflint -rewrite",
		},
		"a file that is missing": {
			Args:       []string{filepath.Join("testdata", "missing.puml")},
			WantStderr: "no such file or directory",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()

			// Execute
			exitStatus := cmdFunc(testCase.Args, spy.New())

			// Assert
			if exitStatus != 1 {
				t.Errorf("want 1, got %d", exitStatus)
			}
			if !strings.Contains(spy.Stderr.String(), testCase.WantStderr) {
				t.Errorf("want %q on stderr, got %q", testCase.WantStderr, spy.Stderr.String())
			}
			if spy.Stdout.String() != "" {
				t.Errorf("want nothing on stdout, got %q", spy.Stdout.String())
			}
		})
	}
}

func TestNewMainFuncVersion(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exitStatus := cmdFunc([]string{"-v"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	want := version.Version + "\n"
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}
