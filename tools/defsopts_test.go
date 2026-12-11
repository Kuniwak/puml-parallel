package tools

import (
	"bytes"
	"flag"
	"io"
	"reflect"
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
		asked      bool
		wantDone   bool
		wantStdout string
	}{
		"--convention":                  {convention: "csdf-defs.py", asked: true, wantDone: true, wantStdout: "csdf-defs.py\n"},
		"--convention of no convention": {asked: true, wantDone: true},
		"serving":                       {convention: "csdf-defs.py"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var stdout bytes.Buffer

			// Execute
			done := tc.convention.Print(tc.asked, &stdout)

			// Assert
			if done != tc.wantDone || stdout.String() != tc.wantStdout {
				t.Errorf("done %v, stdout %q; want %v, %q", done, stdout.String(), tc.wantDone, tc.wantStdout)
			}

			// Teardown: nothing to undo.
		})
	}
}

// ParseDefsCommandOptions names the command a glue runs by its option, its
// default unless given, and refuses an empty one.
func TestParseDefsCommandOptions(t *testing.T) {
	option := CommandOption{Name: "python", Default: "python3", Usage: "u"}
	tests := map[string]struct {
		args    []string
		want    string
		wantErr bool
	}{
		"the default":         {args: []string{"d.py"}, want: "python3"},
		"one given":           {args: []string{"--python", "python3.12", "d.py"}, want: "python3.12"},
		"an empty one":        {args: []string{"--python", "", "d.py"}, wantErr: true},
		"help, whatever else": {args: []string{"--python", "", "-h"}, want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("glue", flag.ContinueOnError)
			flags.SetOutput(io.Discard)

			// Execute
			opts, err := ParseDefsCommandOptions(flags, tt.args, option)

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Errorf("want an error, got %+v", opts)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if opts.Command != tt.want {
				t.Errorf("Command = %q, want %q", opts.Command, tt.want)
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestCommandOptionFlag(t *testing.T) {
	// Setup
	c := CommandOption{Name: "go"}

	// Execute
	got := c.Flag()

	// Assert
	if got != "--go" {
		t.Errorf("Flag() = %q, want %q", got, "--go")
	}

	// Teardown: nothing to undo.
}
