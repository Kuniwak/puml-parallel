package cliflag

import (
	"flag"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
)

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
