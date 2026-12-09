package tools

import (
	"flag"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestPostModeFlag(t *testing.T) {
	predicate, nextStateFunc := core.PostModePredicate, core.PostModeNextStateFunc
	cases := map[string]struct {
		args    []string
		want    *core.PostMode
		wantErr bool
	}{
		"no -post-mode gives none":       {args: nil, want: nil},
		"-post-mode predicate":           {args: []string{"-post-mode", "predicate"}, want: &predicate},
		"-post-mode next-state-func":     {args: []string{"-post-mode", "next-state-func"}, want: &nextStateFunc},
		"-post-mode naming no post mode": {args: []string{"-post-mode", "guess"}, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			var mode PostModeFlag
			flags.Var(&mode, "post-mode", "")

			// Execute
			err := flags.Parse(c.args)

			// Assert
			if c.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) = nil, want an error", c.args)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if (mode.Mode == nil) != (c.want == nil) || (c.want != nil && *mode.Mode != *c.want) {
				t.Errorf("Mode = %v, want %v", mode.Mode, c.want)
			}
		})
	}
}
