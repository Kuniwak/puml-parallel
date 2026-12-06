package tracesamp

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// ReadWeights reads the weights of channels, as csdfirbmc's --weight-tsv
// reads them: a line per channel, its name and a finite weight of 0 or more,
// separated by a tab, with no header. It is read as CSV with a tab
// delimiter, so a name may be quoted, and blank lines are skipped.
func ReadWeights(r io.Reader) (map[string]float64, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	cr.FieldsPerRecord = -1
	weights := map[string]float64{}
	for {
		cols, err := cr.Read()
		if err == io.EOF {
			return weights, nil
		}
		if err != nil {
			return nil, fmt.Errorf("tracesamp.ReadWeights: %w", err)
		}
		line, _ := cr.FieldPos(0)
		var w float64
		if len(cols) == 2 {
			w, err = strconv.ParseFloat(cols[1], 64)
		}
		if len(cols) != 2 || err != nil || math.IsNaN(w) || math.IsInf(w, 0) || w < 0 {
			return nil, fmt.Errorf("tracesamp.ReadWeights: line %d: a weight line is a channel and a finite weight of 0 or more, separated by a tab, not the columns %q", line, cols)
		}
		weights[cols[0]] = w
	}
}

// WeightByChannel is the weight of an event of s's diagram by its channel:
// as weights gives it, else 1. A channel no edge is on is refused, as a name
// mistyped would be.
func (s *Sampler) WeightByChannel(weights map[string]float64) (func(event string) float64, error) {
	channels := map[string]bool{}
	for _, e := range s.shapes {
		channels[e.Channel] = true
	}
	for c := range weights {
		if !channels[c] {
			return nil, fmt.Errorf("tracesamp.WeightByChannel: no edge of the diagram is on the channel %q a weight is for", c)
		}
	}
	return func(event string) float64 {
		if w, ok := weights[channelOf(event)]; ok {
			return w
		}
		return 1
	}, nil
}

// channelOf is the channel of an event as Sampler.Events spells it.
func channelOf(event string) string {
	e, err := core.ParseEvent(event)
	if err != nil {
		panic(fmt.Sprintf("tracesamp: the event %q of a diagram does not parse: %v", event, err))
	}
	return e.Channel
}
