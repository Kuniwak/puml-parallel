package protocol_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

func TestDomainKeepsThePartsOfItsRecordsInTheOrderGiven(t *testing.T) {
	cases := map[string]string{
		"record":           `{"values": [], "record": {"b": {"values": [1]}, "a": {"values": [2]}}}`,
		"on_demand_record": `{"on_demand_record": {"b": {"values": [1]}, "a": {"values": [2]}}}`,
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			var d protocol.Domain
			if err := json.Unmarshal([]byte(doc), &d); err != nil {
				t.Fatal(err)
			}
			if want := []string{"b", "a"}; !slices.Equal(d.Parts, want) {
				t.Errorf("Parts = %v; want %v", d.Parts, want)
			}
		})
	}
}
