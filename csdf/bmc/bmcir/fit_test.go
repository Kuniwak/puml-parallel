package bmcir

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestFitTellsWhetherTheChecksFitTheDiagram(t *testing.T) {
	cases := []struct {
		name, diagram, updates, want string
	}{
		{"an update on a channel", lampsPath, `{"make": "f"}`, ""},
		{"an update on tau", lampsPath, `{"tau": "f"}`, ""},
		{"an update on a channel no note declares", "testdata/stop.json", `{"stop": "f"}`, ""},
		{"an update on no channel", lampsPath, `{"reset": "f"}`, "the update of the ghost g on reset: the diagram has no channel reset"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			d := core.MustReadDiagramFile(c.diagram)
			data, err := checks.ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "z", "updates": ` + c.updates + `}]}`))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = Fit(d, data)

			// Assert
			if c.want == "" && err != nil {
				t.Errorf("Fit = %v, want nil", err)
			}
			if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("Fit = %v, want an error naming %q", err, c.want)
			}
		})
	}
}
