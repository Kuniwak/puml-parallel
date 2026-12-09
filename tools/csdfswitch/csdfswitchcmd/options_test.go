package csdfswitchcmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	testCases := map[string]struct {
		Stdin    string
		Args     []string
		Expected *Options
	}{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: &Options{Common: tools.CommonOptionsVersion},
		},
		"a representation and standard input (representative value)": {
			Stdin: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n",
			Args:  []string{"-representation", "ja"},
			Expected: &Options{
				Common:         tools.NewCommonOptionsDefault(),
				Bytes:          []byte("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"),
				Representation: "ja",
			},
		},
		"a representation and a file argument (representative value)": {
			Args: []string{"-representation", "ja", filepath.Join("testdata", "a.puml")},
			Expected: &Options{
				Common:         tools.NewCommonOptionsDefault(),
				Bytes:          []byte("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"),
				Path:           filepath.Join("testdata", "a.puml"),
				Representation: "ja",
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tc.Stdin))

			// Execute
			got, err := NewParseOptionsFunc()(tc.Args, spy.New(t.Context()))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Expected, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	testCases := map[string]struct {
		Args    []string
		WantErr string
	}{
		"no representation (representative value)": {
			Args:    []string{},
			WantErr: "-representation is required",
		},
		"too many arguments (representative value)": {
			Args:    []string{"-representation", "ja", "a.puml", "b.puml"},
			WantErr: "validate arguments failed",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"))

			// Execute
			_, err := NewParseOptionsFunc()(tc.Args, spy.New(t.Context()))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
				t.Errorf("got %v, want an error containing %q", err, tc.WantErr)
			}
		})
	}
}
