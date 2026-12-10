package gocheck

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
)

func TestMainRefusesWhatItCannotWalk(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"no diagram":                {args: nil, want: "csdfirbmc: give the diagram"},
		"an option it lacks":        {args: []string{"d.json", "--avoid", "e"}, want: "-avoid"},
		"--env, which is no option": {args: []string{"d.json", "--env", "x=true"}, want: "flag provided but not defined: -env"},
		"two diagrams":              {args: []string{"a.json", "b.json"}, want: "b.json"},
		"a diagram not there":       {args: []string{"/no/such/diagram.json"}, want: "/no/such/diagram.json"},
		"a bound not positive":      {args: []string{"d.json", "--max-states", "x"}, want: "max-states"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var stdout, stderr bytes.Buffer

			// Execute
			status := Main(tc.args, &stdout, &stderr, inprocess.Atoms{}, inprocess.Module{})

			// Assert
			if status != 2 || !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("status %d, stderr %q; want 2 and %q", status, stderr.String(), tc.want)
			}
		})
	}
}

func TestParseTakesTheReductionsInAnyPlace(t *testing.T) {
	tests := map[string]struct {
		args []string
		want reductions
	}{
		"none":                   {args: []string{"d.json"}, want: reductions{}},
		"the cone":               {args: []string{"d.json", "--cone"}, want: reductions{cone: true}},
		"por":                    {args: []string{"d.json", "--por"}, want: reductions{por: true}},
		"both, either way round": {args: []string{"--por", "d.json", "--cone"}, want: reductions{cone: true, por: true}},
		"all three":              {args: []string{"--symmetry", "--por", "d.json", "--cone"}, want: reductions{cone: true, por: true, symmetry: true}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			o, err := parse(tc.args, &bytes.Buffer{})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got := (reductions{cone: o.cone, por: o.por, symmetry: o.symmetry}); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// reductions are the reductions options ask for.
type reductions struct{ cone, por, symmetry bool }
