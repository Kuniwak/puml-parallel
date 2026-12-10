package web

import (
	"bytes"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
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
	lift := gomarkers.LiftRecorded(core.LiftReading(func(clause.And, core.Role, *core.Language) (clause.And, error) {
		return clause.And{}, errors.New("no glue")
	}))

	// Execute
	page, _, err := ReadPage(lifttest.Written(t, lifttest.GoMarkers), lift, core.AsWritten)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := page.ReadDiagram()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d.InitPost.Conjuncts[0].(clause.Builtin); !ok {
		t.Errorf("want the start edge's post lifted to a builtin, got %#v", d.InitPost)
	}
}

func TestReadPageCarriesTheConjunctsLiftedAsTheirGlueWroteThemAndNoSpellOfThem(t *testing.T) {
	// Setup: a spell writing every clause back as one word.
	spell := func(clause.And, core.Role, *core.Language) (clause.And, error) {
		return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text("spelled")}}}}, nil
	}

	// Execute
	page, _, err := ReadPage(lifttest.Written(t, lifttest.GoMarkers), Lift, spell)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	replayedLift, err := proto.ReplayedLift(page.Lifted)
	if err != nil {
		t.Fatal(err)
	}
	replayedSpell, err := proto.ReplayedSpell(page.Spelled)
	if err != nil {
		t.Fatal(err)
	}
	lift, replayed := core.ShowingLifted(replayedLift, replayedSpell)
	d, _, err := animation.ReadDiagram(page.Path, bytes.NewReader(page.Diagram), coreio.SourcesIncluder(page.Includes), lift)
	if err != nil {
		t.Fatal(err)
	}
	display, err := animation.DisplayOf(d, replayed)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"csdfbuiltin.Eq($n', csdfbuiltin.Int(0))"}, display.InitPost.RestLines); diff != "" {
		t.Errorf("start post lines mismatch (-want +got):\n%s", diff)
	}
}
