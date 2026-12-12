package csdftranstablecmd

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/transtable"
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

	diagram := "@startuml\n' CSDF-LANGUAGE en 2\nstate \"a\" as a\nstate \"b\" as b\nb : coins ; coins\n[*] --> a\na --> b : insert?coin ; ; $coins' holds only $coin\nb --> a : reset\nnote as channels\n  channel insert : coin\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"a file argument, with the defaults": {
			Args: []string{filepath.Join("testdata", "a.puml")},
			Expected: &Options{
				Common:     tools.NewCommonOptionsDefault(),
				Notation:   notation(transtable.NotationNatural),
				Conditions: transtable.ConditionsFull,
				Output:     transtable.OutputTSV,
				Input:      toolinput.FileInput{Name: filepath.Join("testdata", "a.puml"), Bytes: []byte(diagram)},
			},
		},
		"standard input (equivalent to a file argument)": {
			Stdin: diagram,
			Args:  []string{},
			Expected: &Options{
				Common:     tools.NewCommonOptionsDefault(),
				Notation:   notation(transtable.NotationNatural),
				Conditions: transtable.ConditionsFull,
				Output:     transtable.OutputTSV,
				Input:      toolinput.FileInput{Name: "-", Bytes: []byte(diagram)},
			},
		},
		"-expr-mode logical": {
			Args: []string{"-expr-mode", "logical", filepath.Join("testdata", "a.puml")},
			Expected: &Options{
				Common:     tools.NewCommonOptionsDefault(),
				Notation:   notation(transtable.NotationLogical),
				Conditions: transtable.ConditionsFull,
				Output:     transtable.OutputTSV,
				Input:      toolinput.FileInput{Name: filepath.Join("testdata", "a.puml"), Bytes: []byte(diagram)},
			},
		},
		"-conditions enabling": {
			Args: []string{"-conditions", "enabling", filepath.Join("testdata", "a.puml")},
			Expected: &Options{
				Common:     tools.NewCommonOptionsDefault(),
				Notation:   notation(transtable.NotationNatural),
				Conditions: transtable.ConditionsEnabling,
				Output:     transtable.OutputTSV,
				Input:      toolinput.FileInput{Name: filepath.Join("testdata", "a.puml"), Bytes: []byte(diagram)},
			},
		},
		"-format json": {
			Args: []string{"-format", "json", filepath.Join("testdata", "a.puml")},
			Expected: &Options{
				Common:     tools.NewCommonOptionsDefault(),
				Notation:   notation(transtable.NotationNatural),
				Conditions: transtable.ConditionsFull,
				Output:     transtable.OutputJSON,
				Input:      toolinput.FileInput{Name: filepath.Join("testdata", "a.puml"), Bytes: []byte(diagram)},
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
		Args        []string
		WantInError string
	}

	testCases := map[string]testCase{
		"unknown expression mode": {
			Args:        []string{"-expr-mode", "bogus", filepath.Join("testdata", "a.puml")},
			WantInError: `unknown notation "bogus"`,
		},
		"unknown conditions": {
			Args:        []string{"-conditions", "guards", filepath.Join("testdata", "a.puml")},
			WantInError: `unknown conditions "guards"`,
		},
		"unknown format": {
			Args:        []string{"-format", "csv", filepath.Join("testdata", "a.puml")},
			WantInError: `unknown output "csv"`,
		},
		// JSON has no notation: a condition is a syntax tree there.
		"-expr-mode with -format json": {
			Args:        []string{"-format", "json", "-expr-mode", "logical", filepath.Join("testdata", "a.puml")},
			WantInError: "-expr-mode has no effect with -format json",
		},
		"-post, which is gone": {
			Args:        []string{"-post", filepath.Join("testdata", "a.puml")},
			WantInError: "flag provided but not defined: -post",
		},
		"too many arguments": {
			Args:        []string{filepath.Join("testdata", "a.puml"), filepath.Join("testdata", "a.puml")},
			WantInError: "too many arguments",
		},
		"missing file": {
			Args:        []string{filepath.Join("testdata", "missing.puml")},
			WantInError: "cannot read file",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(""))

			// Act
			opts, err := parseOptions(testCase.Args, spy.New(t.Context()))

			// Assert
			if err == nil {
				t.Fatalf("want an error, got %#v", opts)
			}
			if !strings.Contains(err.Error(), testCase.WantInError) {
				t.Errorf("want %q in the error, got %q", testCase.WantInError, err.Error())
			}
		})
	}
}

// notation is the notation named name.
func notation(name string) logic.Notation {
	n, err := transtable.ParseNotation(name)
	if err != nil {
		panic(err)
	}
	return n
}
