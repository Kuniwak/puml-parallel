package coreio_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// glued is d as the product writes it: its clauses written by the Go glue,
// since the tools write no construct themselves.
func glued(t *testing.T, d *core.Diagram) string {
	t.Helper()
	text, err := composition.Expansion{Read: d}.PUML(rendering.ComposingWith(markers.Glue{}))
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// unglued is text read back through the Go glue's lift, in any post mode.
func unglued(text string) (*core.Diagram, error) {
	tree, err := csdf.Parse("test.puml", strings.NewReader(text))
	if err != nil {
		return nil, err
	}
	return coreio.LowerAccepting("test.puml", tree, rendering.LiftWith(markers.Glue{}), core.AllPostModes)
}
