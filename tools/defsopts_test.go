package tools

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseDefsOptions(t *testing.T) {
	testCases := map[string]struct {
		Args []string
		Want *DefsOptions
	}{
		"DEFS":    {Args: []string{"a.py", "b.py"}, Want: &DefsOptions{Common: NewCommonOptionsDefault(), DEFS: []string{"a.py", "b.py"}}},
		"no DEFS": {Args: nil, Want: &DefsOptions{Common: NewCommonOptionsDefault(), DEFS: nil}},
		"-h":      {Args: []string{"-h"}, Want: &DefsOptions{Common: CommonOptionsHelp}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("glue", flag.ContinueOnError)
			flags.SetOutput(io.Discard)

			// Execute
			got, err := ParseDefsOptions(flags, tc.Args)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestParseDefsOptionsRefusesAnOptionItDoesNotDeclare(t *testing.T) {
	// Setup
	flags := flag.NewFlagSet("glue", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	// Execute
	_, err := ParseDefsOptions(flags, []string{"-x"})

	// Assert
	if err == nil || !strings.HasPrefix(err.Error(), "parse failed: ") {
		t.Errorf("err = %v, want parse failed", err)
	}
}
