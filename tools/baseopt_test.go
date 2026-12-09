package tools

import (
	"flag"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

func TestBaseOption(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string
	}{
		"no -base is the directory of the tree": {args: nil, want: "tree"},
		"-base is the directory given":          {args: []string{"-base", "dir"}, want: "dir"},
		"an empty -base is the empty directory": {args: []string{"-base", ""}, want: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree := &cst.SyntaxTree{Path: "tree/G.puml"}
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			base := flags.String("base", "", "")
			if err := flags.Parse(c.args); err != nil {
				t.Fatal(err)
			}

			// Execute
			got := BaseOption(flags, *base)(tree)

			// Assert
			if got != c.want {
				t.Errorf("BaseOption()(tree) = %q, want %q", got, c.want)
			}
		})
	}
}
