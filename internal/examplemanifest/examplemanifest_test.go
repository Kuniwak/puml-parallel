package examplemanifest_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/examplemanifest"
	"github.com/google/go-cmp/cmp"
)

func TestParseCommand(t *testing.T) {
	testCases := map[string]struct {
		Line    string
		Want    examplemanifest.Command
		WantErr bool
	}{
		"a command with arguments (representative value)": {
			Line: "csdfswitch -representation en a.puml > a.en.puml",
			Want: examplemanifest.Command{Tool: "csdfswitch", Args: []string{"-representation", "en", "a.puml"}, Output: "a.en.puml"},
		},
		"a command with no argument (lower boundary value)": {
			Line: "csdflint > out.tsv",
			Want: examplemanifest.Command{Tool: "csdflint", Args: []string{}, Output: "out.tsv"},
		},
		"a command expected to fail (representative value)": {
			Line: "! csdftracechk -expect absent a.puml t.tsv > t.md",
			Want: examplemanifest.Command{Fails: true, Tool: "csdftracechk", Args: []string{"-expect", "absent", "a.puml", "t.tsv"}, Output: "t.md"},
		},
		"a bang alone (representative value)": {
			Line:    "! > t.md",
			WantErr: true,
		},
		"no output (representative value)": {
			Line:    "csdfswitch a.puml",
			WantErr: true,
		},
		"a directory written by -o and no output (representative value)": {
			Line: "csdflivelockfree -target lean -o lean a.puml",
			Want: examplemanifest.Command{Tool: "csdflivelockfree", Args: []string{"-target", "lean", "-o", "lean", "a.puml"}},
		},
		"-o with no directory and no output (boundary value)": {
			Line:    "csdflivelockfree -target lean a.puml -o",
			WantErr: true,
		},
		"a quoted word (representative value)": {
			Line:    "csdflint -evaluator-module 'csdfbmc.nl_glue en' a.puml > out.tsv",
			WantErr: true,
		},
		"a pipe (representative value)": {
			Line:    "csdfswitch a.puml | csdflint > out.tsv",
			WantErr: true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := examplemanifest.ParseCommand(tc.Line)

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Fatalf("want an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestParse(t *testing.T) {
	testCases := map[string]struct {
		Manifest string
		Want     []examplemanifest.Command
		WantErr  string
	}{
		"blank lines and # lines are skipped (representative value)": {
			Manifest: "# a comment\n\ncsdfswitch a.puml > b.puml\n  \n",
			Want:     []examplemanifest.Command{{Tool: "csdfswitch", Args: []string{"a.puml"}, Output: "b.puml"}},
		},
		"an empty manifest (lower boundary value)": {
			Manifest: "",
			WantErr:  "no command",
		},
		"a manifest of comments alone (representative value)": {
			Manifest: "# only a comment\n",
			WantErr:  "no command",
		},
		"an error names its line (representative value)": {
			Manifest: "csdfswitch a.puml > b.puml\n\ncsdfswitch a.puml\n",
			WantErr:  "line 3:",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := examplemanifest.Parse(strings.NewReader(tc.Manifest))

			// Assert
			if tc.WantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
					t.Fatalf("want an error containing %q, got %v (%v)", tc.WantErr, err, got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestOutputDir(t *testing.T) {
	testCases := map[string]struct {
		Args []string
		Want string
	}{
		"an option -o (representative value)": {
			Args: []string{"-o", "t", "-depth", "3", "a.puml"},
			Want: "t",
		},
		"no option -o (representative value)": {
			Args: []string{"-expect", "absent", "a.puml"},
			Want: "",
		},
		"-o with no argument (upper boundary value)": {
			Args: []string{"a.puml", "-o"},
			Want: "",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := examplemanifest.OutputDir(tc.Args)

			// Assert
			if got != tc.Want {
				t.Errorf("want %q, got %q", tc.Want, got)
			}
		})
	}
}
