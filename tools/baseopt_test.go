package tools

import (
	"flag"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

func TestBaseOption(t *testing.T) {
	cases := map[string]struct {
		args []string
		want coreio.Base
	}{
		"no -base is the directory of the tree": {args: nil, want: coreio.BaseOfTree()},
		"-base is the directory given":          {args: []string{"-base", "dir"}, want: coreio.BaseDir("dir")},
		"an empty -base is the empty directory": {args: []string{"-base", ""}, want: coreio.BaseDir("")},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			base := flags.String("base", "", "")
			if err := flags.Parse(c.args); err != nil {
				t.Fatal(err)
			}

			// Execute
			got := BaseOption(flags, *base)

			// Assert
			if got != c.want {
				t.Errorf("BaseOption() = %+v, want %+v", got, c.want)
			}
		})
	}
}
