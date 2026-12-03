package inprocess

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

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
