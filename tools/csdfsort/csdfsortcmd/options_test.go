package csdfsortcmd

import (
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

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"--help (representative value)": {
			Args:     []string{"--help"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"--version (representative value)": {
			Args:     []string{"--version"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"no args means stdin (representative value)": {
			Stdin: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n",
			Args:  []string{},
			Expected: &Options{
				Common: tools.NewCommonOptionsDefault(),
				Input:  toolinput.FileInput{Name: "-", Bytes: []byte("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n")},
			},
		},
		"dash means stdin (representative value)": {
			Stdin: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n",
			Args:  []string{"-"},
			Expected: &Options{
				Common: tools.NewCommonOptionsDefault(),
				Input:  toolinput.FileInput{Name: "-", Bytes: []byte("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n")},
			},
		},
		"file argument (representative value)": {
			Args: []string{filepath.Join("testdata", "a.puml")},
			Expected: &Options{
				Common: tools.NewCommonOptionsDefault(),
				Input:  toolinput.FileInput{Name: filepath.Join("testdata", "a.puml"), Bytes: []byte("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n")},
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Act
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))
			if err != nil {
				t.Log(spy.Stderr.String())
				t.Errorf("want nil, got %#v", err)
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
	}

	testCases := map[string]testCase{
		"too many arguments (representative value)": {
			Args: []string{"a.puml", "b.puml"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Act
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))

			// Assert
			if err == nil {
				t.Log(opts)
				t.Error("want not nil, got nil")
			}
		})
	}
}
