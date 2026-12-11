package bmcir

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

func TestSignatureIgnoresTheTransitions(t *testing.T) {
	d := core.MustReadDiagramFile(lampsPath)
	before := Signature(d)
	d.Edges = d.Edges[:1]
	if after := Signature(d); after != before {
		t.Errorf("Signature changed on dropping edges: %s, then %s", before, after)
	}
}

func TestSignatureTellsTheSignaturesApart(t *testing.T) {
	cases := []struct {
		name, diagram string
		change        func(*core.Diagram)
	}{
		{"a field's type", lampsPath, func(d *core.Diagram) { d.Channels["make"] = []types.Type{types.Named("M")} }},
		{"a channel more", lampsPath, func(d *core.Diagram) { d.Channels["reset"] = nil }},
		{"a variable's type", lampsPath, func(d *core.Diagram) { d.Types["lamps"] = types.Named("N") }},
		{"a variable more", lampsPath, func(d *core.Diagram) {
			d.Vars["running"] = append(d.Vars["running"], "n")
			d.Types["n"] = types.Named("N")
		}},
		{"a channel no note declares", "testdata/stop.json", func(d *core.Diagram) {
			for i, e := range d.Edges {
				if e.Event.Channel == "stop" {
					d.Edges[i].Event.Channel = "halt"
				}
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := core.MustReadDiagramFile(c.diagram)
			before := Signature(d)
			c.change(d)
			if after := Signature(d); after == before {
				t.Errorf("Signature is %s after changing %s", after, c.name)
			}
		})
	}
}
