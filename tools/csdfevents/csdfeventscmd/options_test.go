package csdfeventscmd

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/eventlist"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	type testCase struct {
		Args     []string
		Expected *Options
	}

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"single file (lower boundary value)": {
			Args:     []string{"a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), Format: eventlist.OutputText, Files: []string{"a.puml"}},
		},
		"fields in tsv (representative value)": {
			Args:     []string{"-fields", "-format", "tsv", "a.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), Fields: true, Format: eventlist.OutputTSV, Files: []string{"a.puml"}},
		},
		"only-common with two files (lower boundary value)": {
			Args:     []string{"-only-common", "a.puml", "b.puml"},
			Expected: &Options{Common: tools.NewCommonOptionsDefault(), OnlyCommon: true, Format: eventlist.OutputText, Files: []string{"a.puml", "b.puml"}},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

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
		"too few arguments (representative value)": {
			Args: []string{},
		},
		"only-common with one file (boundary value)": {
			Args: []string{"-only-common", "a.puml"},
		},
		"tsv without -fields (representative value)": {
			Args: []string{"-format", "tsv", "a.puml"},
		},
		"an unknown format (representative value)": {
			Args: []string{"-format", "json", "a.puml"},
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
