package proto_test

import (
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestReplayedLiftGivesTheClausesRecordingLiftRecordedWithTheirConjuncts(t *testing.T) {
	// Setup
	atom := func(text string) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text(text)}}}}
	}
	want := core.Lifted{Clause: atom("p"), Conjuncts: []core.Conjunct{{Read: atom("p"), Shown: atom("P")}}}
	recording, recorded := proto.RecordingLift(func(clause.And, core.Role, *core.Language) (core.Lifted, error) { return want, nil })
	if _, err := recording(atom("p"), core.RoleGuard, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := recorded()
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := proto.ReplayedLift(raw)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := replayed(atom("p"), core.RoleGuard, nil)

	// Assert
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("replayed %+v, %v; want %+v", got, err, want)
	}
}
