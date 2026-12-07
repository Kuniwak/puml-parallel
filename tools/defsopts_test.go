package tools

import (
	"reflect"

	"flag"
	"github.com/Kuniwak/puml-parallel/v14/cli"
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

func TestParseDefsOptionsConvention(t *testing.T) {
	// Setup
	flags := flag.NewFlagSet("glue", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	want := &DefsOptions{Common: NewCommonOptionsDefault(), DEFS: []string{}, Convention: true}

	// Execute
	got, err := ParseDefsOptions(flags, []string{"--convention"})

	// Assert
	if err != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}

	// Teardown: nothing to undo.
}

func TestConventionPrintsItsFile(t *testing.T) {
	testCases := map[string]struct {
		convention Convention
		opts       DefsOptions
		wantDone   bool
		wantStdout string
	}{
		"--convention":                  {convention: "csdf-defs.py", opts: DefsOptions{Convention: true}, wantDone: true, wantStdout: "csdf-defs.py\n"},
		"--convention of no convention": {opts: DefsOptions{Convention: true}, wantDone: true},
		"serving":                       {convention: "csdf-defs.py", opts: DefsOptions{DEFS: []string{"a.py"}}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()

			// Execute
			done := tc.convention.Print(tc.opts.Convention, spy.Stdout)

			// Assert
			if done != tc.wantDone || spy.Stdout.String() != tc.wantStdout {
				t.Errorf("done %v, stdout %q; want %v, %q", done, spy.Stdout.String(), tc.wantDone, tc.wantStdout)
			}

			// Teardown: nothing to undo.
		})
	}
}
