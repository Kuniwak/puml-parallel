package pageopts

import (
	"flag"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDeclareTscOption(t *testing.T) {
	tests := map[string]struct {
		args []string
		want []string
	}{
		"tsc by default": {want: []string{"tsc"}},
		"split in words": {args: []string{"-tsc-cmd", "npx 'tsc'"}, want: []string{"npx", "tsc"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			tsc := DeclareTscOption(flags, "tsc")
			if err := flags.Parse(tt.args); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := tsc()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("tsc mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeclareTscOptionRefuses(t *testing.T) {
	for name, line := range map[string]string{
		"a line it cannot split": "npx '",
		"no words":               " ",
	} {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			tsc := DeclareTscOption(flags, "tsc")
			if err := flags.Parse([]string{"-tsc-cmd", line}); err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err := tsc()

			// Assert
			if err == nil {
				t.Errorf("%q: want an error, got nil", line)
			}
		})
	}
}
