package replweb

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestReadDiagramLiftsTheGoGluesMarkers(t *testing.T) {
	// Execute
	_, _, d, err := ReadDiagram(lifttest.Written(t, lifttest.GoMarkers))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d.InitPost.Conjuncts[0].(clause.Builtin); !ok {
		t.Errorf("want the start edge's post lifted to a builtin, got %#v", d.InitPost)
	}
}

func TestReadPageCarriesTheClausesLiftedByTheLiftGiven(t *testing.T) {
	// Setup
	lift := gomarkers.LiftRecorded(func(clause.And, core.Role, *core.Language) (clause.And, error) {
		return clause.And{}, errors.New("no glue")
	})

	// Execute
	page, _, err := ReadPage(lifttest.Written(t, lifttest.GoMarkers), lift)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := proto.ReplayedLift(page.Lifted)
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := animation.ReadDiagram(page.Diagram, nil, replayed)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d.InitPost.Conjuncts[0].(clause.Builtin); !ok {
		t.Errorf("want the start edge's post lifted to a builtin, got %#v", d.InitPost)
	}
}
