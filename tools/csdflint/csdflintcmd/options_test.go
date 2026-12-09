package csdflintcmd

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	type testCase struct {
		Stdin    string
		Args     []string
		Expected *Options
	}

	source := "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"no args means stdin (lower boundary value)": {
			Stdin: source,
			Args:  []string{},
			Expected: &Options{
				Common: tools.NewCommonOptionsDefault(),
				Inputs: []toolinput.FileInput{{Name: "-", Bytes: []byte(source)}},
			},
		},
		"two file arguments (representative value)": {
			Args: []string{filepath.Join("testdata", "clean.puml"), filepath.Join("testdata", "selfloop.puml")},
			Expected: &Options{
				Common: tools.NewCommonOptionsDefault(),
				Inputs: []toolinput.FileInput{
					{Name: filepath.Join("testdata", "clean.puml"), Bytes: mustRead(t, "clean.puml")},
					{Name: filepath.Join("testdata", "selfloop.puml"), Bytes: mustRead(t, "selfloop.puml")},
				},
			},
		},
		// The catalog is about the tool and not about any input, so asking for
		// it must not block on a terminal that will never be typed into.
		"-list-rules reads no input (representative value)": {
			Args:     []string{"-list-rules"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), ListRules: true},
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
			if err != nil {
				t.Log(spy.Stderr.String())
				t.Fatalf("want nil, got %#v", err)
			}

			// Assert
			if !reflect.DeepEqual(testCase.Expected, opts) {
				t.Error(cmp.Diff(testCase.Expected, opts))
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	type testCase struct {
		Args []string
		// Said, when given, is what the error is to say.
		Said string
	}

	testCases := map[string]testCase{
		"an unknown flag (representative value)": {
			Args: []string{"-nope"},
		},
		"a file that does not exist (representative value)": {
			Args: []string{filepath.Join("testdata", "missing.puml")},
		},
		`two "-" arguments (representative value)`: {
			Args: []string{"-", "-"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"))

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))

			// Assert
			if err == nil {
				t.Fatalf("want an error, got %#v", opts)
			}
			if !strings.Contains(err.Error(), testCase.Said) {
				t.Errorf("want %q said, got %q", testCase.Said, err.Error())
			}
		})
	}
}

func mustRead(t *testing.T, name string) []byte {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("want nil, got %#v", err)
	}
	return bs
}
