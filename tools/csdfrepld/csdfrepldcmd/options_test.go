package csdfrepldcmd

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncTakesTheEnvironment(t *testing.T) {
	tests := map[string]struct {
		args    []string
		want    bmc.Checker
		wantErr bool
	}{
		"nothing given": {
			args: []string{"-checks", "c.py", "-evaluator", "python=g"},
			want: bmc.Checker{Checks: "c.py", Evaluators: protocol.Lines{"python": "g"}},
		},
		"a function, which csdfrepld does not take": {
			args:    []string{"-checks", "c.py", "-evaluator", "python=g", "-env", "f=true"},
			wantErr: true,
		},
		"a seed, which csdfrepld does not take": {
			args:    []string{"-checks", "c.py", "-evaluator", "python=g", "-seed", "3"},
			wantErr: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()

			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, spy.New(t.Context()))

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Error("want an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, opts.Checker); diff != "" {
				t.Errorf("Checker mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
