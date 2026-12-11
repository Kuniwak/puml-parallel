package bmcir

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

func lampsDiagram(t *testing.T) *core.Diagram {
	t.Helper()
	d, err := core.ReadDiagram(strings.NewReader(lamps(t)))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSignatureIgnoresTheTransitions(t *testing.T) {
	d := lampsDiagram(t)
	before := Signature(d)
	d.Edges = d.Edges[:1]
	if after := Signature(d); after != before {
		t.Errorf("Signature changed on dropping edges: %s, then %s", before, after)
	}
}

func TestSignatureTellsTheSignaturesApart(t *testing.T) {
	cases := []struct {
		name   string
		change func(*core.Diagram)
	}{
		{"a field's type", func(d *core.Diagram) { d.Channels["make"] = []types.Type{types.Named("M")} }},
		{"a channel more", func(d *core.Diagram) { d.Channels["reset"] = nil }},
		{"a variable's type", func(d *core.Diagram) { d.Types["lamps"] = types.Named("N") }},
		{"a variable more", func(d *core.Diagram) {
			d.Vars["running"] = append(d.Vars["running"], "n")
			d.Types["n"] = types.Named("N")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := lampsDiagram(t)
			before := Signature(d)
			c.change(d)
			if after := Signature(d); after == before {
				t.Errorf("Signature is %s after changing %s", after, c.name)
			}
		})
	}
}
