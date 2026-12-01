package gocheck

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

func TestMainNextRefusesWhatItCannotRead(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"no diagram":                {args: []string{"next", "--initial"}, want: "csdfbmc next: give the diagram"},
		"neither question":          {args: []string{"next", "d.json"}, want: "give --initial, or both --state and --edge"},
		"both questions":            {args: []string{"next", "d.json", "--initial", "--edge", "0"}, want: "give --initial, or both --state and --edge"},
		"a state with no edge":      {args: []string{"next", "d.json", "--state", "{}"}, want: "give --initial, or both --state and --edge"},
		"a state that is no object": {args: []string{"next", "d.json", "--state", "[1]", "--edge", "0"}, want: "runtime state object"},
		"an option it lacks":        {args: []string{"next", "d.json", "--initial", "--max-states", "3"}, want: "-max-states"},
		"a diagram not there":       {args: []string{"next", "/no/such/diagram.json", "--initial"}, want: "/no/such/diagram.json"},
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

func TestWriteCandidatesPrintsThemAsCsdfbmcNextDoes(t *testing.T) {
	// Setup
	cs := []explore.Candidate{
		{Values: []*value.Value{value.Int(3)}},
		{Params: []explore.Param{{Name: "枚数", Value: value.Int(1)}}, Values: []*value.Value{value.Set(value.Int(2), value.Int(1)), value.Null}},
	}
	var out bytes.Buffer

	// Execute
	WriteCandidates(&out, cs)

	// Assert
	want := `{"candidates": [{"params": {}, "values": [3]}, {"params": {"枚数": 1}, "values": [[1, 2], null]}]}` + "\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
