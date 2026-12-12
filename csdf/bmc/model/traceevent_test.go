package model_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestTraceEventWritesEachValueAsALiteralOfTheGoGlue(t *testing.T) {
	// Setup
	edges := []model.Edge{{Channel: "put", Fields: []model.Field{{Name: "n"}, {Name: "s", Send: true}}}}
	l := model.Labelled{Edge: 0, Values: []*value.Value{value.Int(1), value.String("1")}}

	// Execute
	got, err := model.TraceEvent(edges, l)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if want := `put?1!"1"`; got != want {
		t.Errorf("TraceEvent = %q, want %q", got, want)
	}
}

func TestTracedEventMatchesAPairByItsChannelTheDirectionsOfItsFieldsAndTheirValues(t *testing.T) {
	// Setup
	edges := []model.Edge{
		{Channel: "put", Fields: []model.Field{{Name: "n"}, {Name: "s", Send: true}}},
		{Channel: "tau"},
	}
	put := func(n int64, s string) model.Labelled {
		return model.Labelled{Edge: 0, Values: []*value.Value{value.Int(n), value.String(s)}}
	}
	tests := map[string]struct {
		text string
		l    model.Labelled
		want bool
	}{
		"equal values":               {`put?1!"a"`, put(1, "a"), true},
		"a value of another kind":    {`put?1!1`, put(1, "1"), false},
		"another value":              {`put?2!"a"`, put(1, "a"), false},
		"a name standing for any":    {`put?n!"a"`, put(7, "a"), true},
		"another direction":          {`put!1!"a"`, put(1, "a"), false},
		"another channel":            {`get?1!"a"`, put(1, "a"), false},
		"fewer fields":               {`put?1`, put(1, "a"), false},
		"✓ of an end":                {"✓", model.Labelled{Edge: -1}, true},
		"✓ of no end":                {"✓", put(1, "a"), false},
		"tau, never a trace's event": {"tau", model.Labelled{Edge: 1}, false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			e, err := model.ParseTracedEvent(tc.text)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := e.Matches(edges, tc.l)

			// Verify
			if got != tc.want {
				t.Errorf("Matches = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestParseTracedEventRefusesAFieldNeitherALiteralNorAName(t *testing.T) {
	if _, err := model.ParseTracedEvent("put?f(1)"); err == nil {
		t.Error("want an error")
	}
}
