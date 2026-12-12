package checks

import (
	"encoding/json"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// domainWire is a Domain as a DOMAIN of the checks answer
// (docs/GLUE_PROTOCOL.md, The checks request), one key given.
type domainWire struct {
	Values         *[]json.RawMessage `json:"values,omitempty"`
	Sample         *sampleWire        `json:"sample,omitempty"`
	Record         *[]fieldWire       `json:"record,omitempty"`
	OnDemandRecord *[]fieldWire       `json:"on_demand_record,omitempty"`
	PartialMap     *partialMapWire    `json:"partial_map,omitempty"`
}

type sampleWire struct {
	Values []json.RawMessage `json:"values"`
	Beyond Domain            `json:"beyond"`
}

type fieldWire struct {
	Name   string `json:"name"`
	Domain Domain `json:"domain"`
}

type partialMapWire struct {
	Keys   Domain `json:"keys"`
	Values Domain `json:"values"`
	Size   *int   `json:"size"`
}

// MarshalJSON writes d as a DOMAIN, which ReadDomains reads back as d,
// its values in the evaluator protocol's encoding.
func (d Domain) MarshalJSON() ([]byte, error) {
	var w domainWire
	switch d.shape {
	case listed:
		vs, err := wired(d.values)
		if err != nil {
			return nil, err
		}
		w.Values = &vs
	case sample:
		vs, err := wired(d.parts[0].list())
		if err != nil {
			return nil, err
		}
		w.Sample = &sampleWire{Values: vs, Beyond: d.parts[1]}
	case record, onDemandRecord:
		fields := make([]fieldWire, len(d.fields))
		for i, f := range d.fields {
			fields[i] = fieldWire(f)
		}
		if d.shape == record {
			w.Record = &fields
		} else {
			w.OnDemandRecord = &fields
		}
	case partialMap:
		p := &partialMapWire{Keys: d.parts[0], Values: d.parts[1]}
		if d.maxSize >= 0 {
			size := d.maxSize
			p.Size = &size
		}
		w.PartialMap = p
	}
	return json.Marshal(w)
}

// wired are vs in the evaluator protocol's encoding.
func wired(vs []*value.Value) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, len(vs))
	for i, v := range vs {
		bs, err := value.ToWire(v)
		if err != nil {
			return nil, err
		}
		out[i] = bs
	}
	return out, nil
}
