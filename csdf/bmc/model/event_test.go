package model_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestEventIsTheChannelWithEachFieldAndItsValue(t *testing.T) {
	for _, c := range []struct {
		name   string
		fields []model.Field
		values []*value.Value
		want   string
	}{
		{"of no field, the channel alone", nil, nil, "inc"},
		{"of fields, each with its value as Python's str", []model.Field{{Name: "v"}, {Name: "s", Send: true}}, []*value.Value{value.Int(1), value.String("a")}, "inc(v=1, s=a)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got := model.Event("inc", c.fields, c.values)

			// Verify
			if got != c.want {
				t.Errorf("Event = %q, want %q", got, c.want)
			}
		})
	}
}
