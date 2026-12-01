package gocheck

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/inprocess"
)

func TestMainRefusesWhatItCannotWalk(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"no diagram":           {args: nil, want: "csdfbmc: give the diagram"},
		"an option it lacks":   {args: []string{"d.json", "--por"}, want: "-por"},
		"a malformed --env":    {args: []string{"d.json", "--env", "x"}, want: "NAME=true|false"},
		"two diagrams":         {args: []string{"a.json", "b.json"}, want: "b.json"},
		"a diagram not there":  {args: []string{"/no/such/diagram.json"}, want: "/no/such/diagram.json"},
		"a bound not positive": {args: []string{"d.json", "--max-states", "x"}, want: "max-states"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var stdout, stderr bytes.Buffer

			// Execute
			status := Main(tc.args, &stdout, &stderr, inprocess.Atoms{}, checks.Module{})

			// Assert
			if status != 2 || !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("status %d, stderr %q; want 2 and %q", status, stderr.String(), tc.want)
			}
		})
	}
}
