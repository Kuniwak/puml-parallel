package tracechk_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

func TestMatches(t *testing.T) {
	insert := core.Event{Channel: "insert", Fields: []core.Field{{Name: "coin"}}}
	swap := core.Event{Channel: "swap", Fields: []core.Field{{Name: "item"}, {Send: true, Name: "back"}}}
	tick := core.Event{Channel: "tick"}
	testCases := map[string]struct {
		Event core.Event
		Trace string
		Want  bool
	}{
		"the label itself":                        {insert, "insert?coin", true},
		"a value in place of the field's name":    {insert, "insert?3", true},
		"a sent value in place of the sent field": {swap, "swap?5!2", true},
		"a field of the other direction":          {insert, "insert!3", false},
		"too few fields":                          {swap, "swap?5", false},
		"another channel":                         {insert, "inserted?3", false},
		"an event without fields":                 {tick, "tick", true},
		"stops at the channel's boundary":         {insert, "ins", false},
		"a field the event does not have":         {tick, "tick?1", false},
		"the channel alone":                       {insert, "insert", false},
		"a marker with no value":                  {insert, "insert?", false},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := tracechk.Matches(tc.Event, tc.Trace); got != tc.Want {
				t.Errorf("Matches(%s, %q) = %v, want %v", tc.Event.Label(), tc.Trace, got, tc.Want)
			}
		})
	}
}
