package cliflag

import (
	"flag"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseBindingReadsTheNameBeforeTheLastEqualsSignAsCsdfirbmcDoes(t *testing.T) {
	tests := map[string]struct {
		word      string
		wantName  string
		wantValue bool
		wantErr   string
	}{
		"true":                       {word: "f=true", wantName: "f", wantValue: true},
		"false":                      {word: "f=false", wantName: "f"},
		"a name holding =":           {word: "a == b=true", wantName: "a == b", wantValue: true},
		"no name":                    {word: "=true", wantErr: "-env expects NAME=true or NAME=false, not '=true'"},
		"no =":                       {word: "f", wantErr: "-env expects NAME=true or NAME=false, not 'f'"},
		"a value neither true/false": {word: "f=yes", wantErr: "-env expects NAME=true or NAME=false, not 'f=yes'"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			gotName, gotValue, err := ParseBinding("-env", tc.word)

			// Verify
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("ParseBinding(%q) = %v, want %q", tc.word, err, tc.wantErr)
				}
				return
			}
			if err != nil || gotName != tc.wantName || gotValue != tc.wantValue {
				t.Errorf("ParseBinding(%q) = %q, %t, %v; want %q, %t", tc.word, gotName, gotValue, err, tc.wantName, tc.wantValue)
			}
		})
	}
}

func TestEnvSetGivesEachNameTheLastValueGivenAsCsdfirbmcDoes(t *testing.T) {
	tests := map[string]struct {
		words   []string
		want    Env
		wantErr string
	}{
		"one":                         {words: []string{"f=true"}, want: Env{"f": true}},
		"two names":                   {words: []string{"f=true", "g=false"}, want: Env{"f": true, "g": false}},
		"a name twice, the last wins": {words: []string{"f=true", "f=false"}, want: Env{"f": false}},
		"not NAME=true|false":         {words: []string{"f"}, want: Env{}, wantErr: "--env expects NAME=true or NAME=false, not 'f'"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			got := Env{}

			// Execute
			var err error
			for _, w := range tc.words {
				if err = got.Set(w); err != nil {
					break
				}
			}

			// Verify
			if (err == nil) != (tc.wantErr == "") || (err != nil && err.Error() != tc.wantErr) {
				t.Errorf("Set = %v, want %q", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Env (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseInterspersedTakesTheFlagsAroundThePositionalArgumentsInOrder(t *testing.T) {
	tests := map[string]struct {
		args           []string
		wantPositional []string
		wantN          int
		wantErr        string
	}{
		"none":                       {args: []string{}, wantPositional: nil},
		"flags before":               {args: []string{"-n", "1", "a"}, wantPositional: []string{"a"}, wantN: 1},
		"flags between and after":    {args: []string{"a", "-n", "1", "b", "-n=2"}, wantPositional: []string{"a", "b"}, wantN: 2},
		"after the end of the flags": {args: []string{"a", "--", "-n"}, wantPositional: []string{"a", "-n"}},
		"a flag not declared":        {args: []string{"a", "-m"}, wantErr: "flag provided but not defined: -m"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			fs := flag.NewFlagSet("t", flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			n := fs.Int("n", 0, "")

			// Execute
			got, err := ParseInterspersed(fs, tc.args)

			// Verify
			if (err == nil) != (tc.wantErr == "") || (err != nil && err.Error() != tc.wantErr) {
				t.Fatalf("ParseInterspersed(%q) = %v, want %q", tc.args, err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantPositional, got); diff != "" {
				t.Errorf("positional (-want +got):\n%s", diff)
			}
			if err == nil && *n != tc.wantN {
				t.Errorf("-n = %d, want %d", *n, tc.wantN)
			}
		})
	}
}
