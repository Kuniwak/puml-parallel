package csdftracechkcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncMode(t *testing.T) {
	testCases := map[string]struct {
		Flags []string
		Want  tracechk.Mode
	}{
		"the may reading by default": {
			Want: newMode(t, tracechk.ReadingMay, tracechk.ExpectPresent),
		},
		"-require no-internal-refusal, the must reading": {
			Flags: []string{"-require", "no-internal-refusal", "-expect", "present"},
			Want:  newMode(t, tracechk.ReadingMust, tracechk.ExpectPresent),
		},
		"-expect absent": {
			Flags: []string{"-expect", "absent"},
			Want:  newMode(t, tracechk.ReadingMay, tracechk.ExpectAbsent),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()

			// Act
			opts, err := NewParseOptionsFunc()(append(tc.Flags, shared("a.puml"), shared("ok.tsv")), spy.New())

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %#v (stderr: %s)", err, spy.Stderr.String())
			}
			if diff := cmp.Diff(tc.Want, opts.Mode); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	puml, ok := shared("a.puml"), shared("ok.tsv")
	testCases := map[string][]string{
		"-reading, which is no option":                     {"-reading", "may", puml, ok},
		"-assume, which is no option":                      {"-assume", "no-internal-refusal", puml, ok},
		"unknown requirement":                              {"-require", "bogus", puml, ok},
		"-expect absent with -require no-internal-refusal": {"-require", "no-internal-refusal", "-expect", "absent", puml, ok},
	}

	for name, args := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()

			// Act
			opts, err := NewParseOptionsFunc()(args, spy.New())

			// Assert
			if err == nil {
				t.Errorf("want an error, got %#v", opts)
			}
		})
	}
}

func newMode(t *testing.T, r tracechk.Reading, e tracechk.Expect) tracechk.Mode {
	t.Helper()
	m, err := tracechk.NewMode(r, e)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
